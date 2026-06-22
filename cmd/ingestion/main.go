// cmd/ingestion/main.go
//
// Ingestion Pipeline for the Course Search Platform
//
// Architecture (producer-consumer with Go channels):
//
//   Sources (goroutines)
//     ├── Course records (PostgreSQL)
//     ├── KB articles   (PostgreSQL)
//     └── Files         (filesystem .md/.txt)
//              │
//              ▼ chan Document
//   Chunker (goroutine)
//     └── Splits documents into overlapping text chunks
//              │
//              ▼ chan Chunk
//   Embedder (goroutine, batched API calls)
//     └── Azure OpenAI text-embedding-3-large
//              │
//              ▼ chan EmbeddedChunk
//   Storage (goroutine)
//     └── pgvector upsert into {course,kb,file}_embeddings
//
// After embedding: Graph Builder
//     └── Ensures course_nodes + course_edges are populated
//
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/workshop/course-search-platform/internal/config"
	"github.com/workshop/course-search-platform/internal/db"
	"github.com/workshop/course-search-platform/internal/embeddings"
)

// ─── Pipeline Types ───────────────────────────────────────────────────────────

type Document struct {
	ID       string // "<type>:<db_id or filepath>"
	DBIntID  int    // For course / KB records
	Content  string
	Source   string // "course" | "kb" | "file"
	FilePath string // populated for file source
}

type Chunk struct {
	Doc        Document
	ChunkIndex int
	Content    string
}

type EmbeddedChunk struct {
	Chunk
	Embedding []float32
}

func main() {
	start := time.Now()
	log.Println("=== Course Search Platform — Ingestion Pipeline Starting ===")

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	ctx := context.Background()

	pool, err := db.New(ctx, cfg)
	if err != nil {
		log.Fatalf("database: %v", err)
	}
	defer pool.Close()

	embClient := embeddings.New(cfg)

	// ── Stage channels ────────────────────────────────────────────────────────
	docCh := make(chan Document, 100)
	chunkCh := make(chan Chunk, 500)
	embCh := make(chan EmbeddedChunk, 200)

	var wg sync.WaitGroup

	// ── Stage 1: Producers ────────────────────────────────────────────────────
	wg.Add(3)
	go func() { defer wg.Done(); produceCourses(ctx, pool, docCh) }()
	go func() { defer wg.Done(); produceKBArticles(ctx, pool, docCh) }()
	go func() { defer wg.Done(); produceFiles(ctx, cfg.DataDir, docCh) }()

	// Close docCh after all producers finish
	go func() {
		wg.Wait()
		close(docCh)
		log.Println("[ingestion] all sources drained")
	}()

	// ── Stage 2: Chunker ──────────────────────────────────────────────────────
	var chunkerWg sync.WaitGroup
	chunkerWg.Add(1)
	go func() {
		defer chunkerWg.Done()
		defer close(chunkCh)
		chunkDocuments(docCh, chunkCh, cfg.ChunkSize, cfg.ChunkOverlap)
	}()

	// ── Stage 3: Embedder (batched) ───────────────────────────────────────────
	var embedderWg sync.WaitGroup
	embedderWg.Add(1)
	go func() {
		defer embedderWg.Done()
		defer close(embCh)
		embedChunks(ctx, embClient, chunkCh, embCh, cfg.EmbeddingBatchSize)
	}()

	// ── Stage 4: Storage ──────────────────────────────────────────────────────
	total := storeEmbeddings(ctx, pool, embCh)

	log.Printf("[ingestion] stored %d embedded chunks", total)

	// ── Log ingestion run ─────────────────────────────────────────────────────
	if err := pool.LogIngestionRun(ctx, "all", "completed", total); err != nil {
		log.Printf("[ingestion] warn: failed to log run: %v", err)
	}

	log.Printf("=== Ingestion complete in %v ===", time.Since(start))
}

// ─── Stage 1: Producers ───────────────────────────────────────────────────────

func produceCourses(ctx context.Context, pool *db.Pool, out chan<- Document) {
	courses, err := pool.ListCourses(ctx, 1000, 0)
	if err != nil {
		log.Printf("[producer:courses] error: %v", err)
		return
	}
	log.Printf("[producer:courses] %d courses loaded", len(courses))

	for _, c := range courses {
		content := fmt.Sprintf("Course: %s\nCategory: %s\nDifficulty: %s\nDuration: %.0f hours\nInstructor: %s\nTags: %s\n\n%s",
			c.Title, c.Category, c.Difficulty, c.DurationHours,
			c.Instructor, strings.Join(c.Tags, ", "), c.Description)

		out <- Document{
			ID:      fmt.Sprintf("course:%d", c.ID),
			DBIntID: c.ID,
			Content: content,
			Source:  "course",
		}
	}
}

func produceKBArticles(ctx context.Context, pool *db.Pool, out chan<- Document) {
	articles, err := pool.ListKBArticles(ctx)
	if err != nil {
		log.Printf("[producer:kb] error: %v", err)
		return
	}
	log.Printf("[producer:kb] %d articles loaded", len(articles))

	for _, a := range articles {
		out <- Document{
			ID:      fmt.Sprintf("kb:%d", a.ID),
			DBIntID: a.ID,
			Content: fmt.Sprintf("Article: %s\nCategory: %s\n\n%s", a.Title, a.Category, a.Content),
			Source:  "kb",
		}
	}
}

func produceFiles(ctx context.Context, dataDir string, out chan<- Document) {
	if _, err := os.Stat(dataDir); os.IsNotExist(err) {
		log.Printf("[producer:files] data dir %s not found, skipping", dataDir)
		return
	}

	count := 0
	err := filepath.WalkDir(dataDir, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		ext := strings.ToLower(filepath.Ext(path))
		if ext != ".md" && ext != ".txt" {
			return nil
		}
		data, readErr := os.ReadFile(path)
		if readErr != nil {
			log.Printf("[producer:files] warn: cannot read %s: %v", path, readErr)
			return nil
		}
		out <- Document{
			ID:       fmt.Sprintf("file:%s", path),
			Content:  string(data),
			Source:   "file",
			FilePath: path,
		}
		count++
		return nil
	})
	if err != nil {
		log.Printf("[producer:files] walk error: %v", err)
	}
	log.Printf("[producer:files] %d files loaded", count)
}

// ─── Stage 2: Chunker ─────────────────────────────────────────────────────────

func chunkDocuments(in <-chan Document, out chan<- Chunk, chunkSize, overlap int) {
	total := 0
	for doc := range in {
		chunks := chunkText(doc.Content, chunkSize, overlap)
		for i, text := range chunks {
			out <- Chunk{Doc: doc, ChunkIndex: i, Content: text}
			total++
		}
	}
	log.Printf("[chunker] produced %d chunks", total)
}

// chunkText splits text into overlapping chunks of ~chunkSize characters.
func chunkText(text string, size, overlap int) []string {
	if len(text) <= size {
		return []string{text}
	}

	var chunks []string
	start := 0
	for start < len(text) {
		end := start + size
		if end > len(text) {
			end = len(text)
		}
		// Try to break at a paragraph or sentence boundary
		if end < len(text) {
			if idx := strings.LastIndex(text[start:end], "\n\n"); idx > size/2 {
				end = start + idx + 2
			} else if idx := strings.LastIndex(text[start:end], ". "); idx > size/2 {
				end = start + idx + 2
			}
		}
		chunks = append(chunks, strings.TrimSpace(text[start:end]))
		start = end - overlap
		if start < 0 {
			start = 0
		}
	}
	return chunks
}

// ─── Stage 3: Embedder ────────────────────────────────────────────────────────

func embedChunks(ctx context.Context, client *embeddings.Client, in <-chan Chunk, out chan<- EmbeddedChunk, batchSize int) {
	var batch []Chunk
	total := 0

	flush := func() {
		if len(batch) == 0 {
			return
		}
		texts := make([]string, len(batch))
		for i, c := range batch {
			texts[i] = c.Content
		}

		// Retry with exponential backoff (rate limiting)
		var vecs [][]float32
		var err error
		for attempt := 0; attempt < 3; attempt++ {
			vecs, err = client.Embed(ctx, texts)
			if err == nil {
				break
			}
			wait := time.Duration(1<<uint(attempt)) * time.Second
			log.Printf("[embedder] attempt %d failed: %v — retrying in %v", attempt+1, err, wait)
			time.Sleep(wait)
		}
		if err != nil {
			log.Printf("[embedder] ERROR: dropping batch of %d after 3 retries: %v", len(batch), err)
			batch = batch[:0]
			return
		}

		for i, chunk := range batch {
			out <- EmbeddedChunk{Chunk: chunk, Embedding: vecs[i]}
			total++
		}
		batch = batch[:0]
	}

	for chunk := range in {
		batch = append(batch, chunk)
		if len(batch) >= batchSize {
			flush()
		}
	}
	flush() // final partial batch

	log.Printf("[embedder] generated %d embeddings", total)
}

// ─── Stage 4: Storage ─────────────────────────────────────────────────────────

func storeEmbeddings(ctx context.Context, pool *db.Pool, in <-chan EmbeddedChunk) int {
	stored := 0
	for ec := range in {
		var err error
		switch ec.Doc.Source {
		case "course":
			err = pool.UpsertCourseEmbedding(ctx, ec.Doc.DBIntID, ec.Content, ec.Embedding)
		case "kb":
			err = pool.UpsertKBEmbedding(ctx, ec.Doc.DBIntID, ec.ChunkIndex, ec.Content, ec.Embedding)
		case "file":
			err = pool.UpsertFileEmbedding(ctx, ec.Doc.FilePath, ec.ChunkIndex, ec.Content, ec.Embedding)
		}
		if err != nil {
			log.Printf("[storage] warn: upsert failed for %s chunk %d: %v", ec.Doc.ID, ec.ChunkIndex, err)
			continue
		}
		stored++
	}
	log.Printf("[storage] persisted %d embeddings", stored)
	return stored
}
