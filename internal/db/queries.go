package db

import (
	"context"
	"fmt"

	pgvector "github.com/pgvector/pgvector-go"
)

// ─── Domain Types ─────────────────────────────────────────────────────────────

type Course struct {
	ID            int      `json:"id"`
	Title         string   `json:"title"`
	Description   string   `json:"description"`
	Category      string   `json:"category"`
	Difficulty    string   `json:"difficulty"`
	DurationHours float64  `json:"duration_hours"`
	Instructor    string   `json:"instructor"`
	Tags          []string `json:"tags"`
	Prerequisites []int    `json:"prerequisites"`
}

type LearningPath struct {
	ID          int      `json:"id"`
	Title       string   `json:"title"`
	Description string   `json:"description"`
	CourseIDs   []int    `json:"course_ids"`
	TotalHours  float64  `json:"total_hours"`
	Difficulty  string   `json:"difficulty"`
}

type KBArticle struct {
	ID       int    `json:"id"`
	Title    string `json:"title"`
	Content  string `json:"content"`
	Category string `json:"category"`
	Source   string `json:"source"`
}

type SearchResult struct {
	ID         int     `json:"id"`
	Title      string  `json:"title"`
	Content    string  `json:"content"`
	Source     string  `json:"source"`
	Score      float64 `json:"score"`
}

type GraphNode struct {
	CourseID    int    `json:"course_id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Depth       int    `json:"depth"`
	Relation    string `json:"relation"`
}

// ─── Course Queries ───────────────────────────────────────────────────────────

func (p *Pool) SearchCourses(ctx context.Context, query string, limit int) ([]Course, error) {
	rows, err := p.Query(ctx, `
		SELECT id, title, description, category, difficulty,
		       duration_hours, instructor, tags, prerequisites
		FROM courses
		WHERE title ILIKE '%' || $1 || '%'
		   OR description ILIKE '%' || $1 || '%'
		   OR $1 = ANY(tags)
		ORDER BY similarity(title, $1) DESC
		LIMIT $2`,
		query, limit)
	if err != nil {
		return nil, fmt.Errorf("search courses: %w", err)
	}
	defer rows.Close()

	var courses []Course
	for rows.Next() {
		var c Course
		if err := rows.Scan(&c.ID, &c.Title, &c.Description, &c.Category,
			&c.Difficulty, &c.DurationHours, &c.Instructor, &c.Tags, &c.Prerequisites); err != nil {
			return nil, err
		}
		courses = append(courses, c)
	}
	return courses, rows.Err()
}

func (p *Pool) ListCourses(ctx context.Context, limit, offset int) ([]Course, error) {
	rows, err := p.Query(ctx, `
		SELECT id, title, description, category, difficulty,
		       duration_hours, instructor, tags, prerequisites
		FROM courses ORDER BY id LIMIT $1 OFFSET $2`, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var courses []Course
	for rows.Next() {
		var c Course
		if err := rows.Scan(&c.ID, &c.Title, &c.Description, &c.Category,
			&c.Difficulty, &c.DurationHours, &c.Instructor, &c.Tags, &c.Prerequisites); err != nil {
			return nil, err
		}
		courses = append(courses, c)
	}
	return courses, rows.Err()
}

func (p *Pool) GetCourse(ctx context.Context, id int) (*Course, error) {
	var c Course
	err := p.QueryRow(ctx, `
		SELECT id, title, description, category, difficulty,
		       duration_hours, instructor, tags, prerequisites
		FROM courses WHERE id = $1`, id).
		Scan(&c.ID, &c.Title, &c.Description, &c.Category,
			&c.Difficulty, &c.DurationHours, &c.Instructor, &c.Tags, &c.Prerequisites)
	if err != nil {
		return nil, err
	}
	return &c, nil
}

// ─── Learning Path Queries ────────────────────────────────────────────────────

func (p *Pool) SearchLearningPaths(ctx context.Context, query string, limit int) ([]LearningPath, error) {
	rows, err := p.Query(ctx, `
		SELECT id, title, description, course_ids, total_hours, difficulty
		FROM learning_paths
		WHERE title ILIKE '%' || $1 || '%'
		   OR description ILIKE '%' || $1 || '%'
		ORDER BY similarity(title, $1) DESC
		LIMIT $2`,
		query, limit)
	if err != nil {
		return nil, fmt.Errorf("search learning paths: %w", err)
	}
	defer rows.Close()

	var paths []LearningPath
	for rows.Next() {
		var lp LearningPath
		if err := rows.Scan(&lp.ID, &lp.Title, &lp.Description,
			&lp.CourseIDs, &lp.TotalHours, &lp.Difficulty); err != nil {
			return nil, err
		}
		paths = append(paths, lp)
	}
	return paths, rows.Err()
}

func (p *Pool) ListLearningPaths(ctx context.Context) ([]LearningPath, error) {
	rows, err := p.Query(ctx, `
		SELECT id, title, description, course_ids, total_hours, difficulty
		FROM learning_paths ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var paths []LearningPath
	for rows.Next() {
		var lp LearningPath
		if err := rows.Scan(&lp.ID, &lp.Title, &lp.Description,
			&lp.CourseIDs, &lp.TotalHours, &lp.Difficulty); err != nil {
			return nil, err
		}
		paths = append(paths, lp)
	}
	return paths, rows.Err()
}

// ─── Knowledge Base Queries ───────────────────────────────────────────────────

func (p *Pool) SearchKB(ctx context.Context, query string, limit int) ([]KBArticle, error) {
	rows, err := p.Query(ctx, `
		SELECT id, title, content, category, source
		FROM knowledge_base
		WHERE title ILIKE '%' || $1 || '%'
		   OR content ILIKE '%' || $1 || '%'
		ORDER BY similarity(title, $1) DESC
		LIMIT $2`,
		query, limit)
	if err != nil {
		return nil, fmt.Errorf("search kb: %w", err)
	}
	defer rows.Close()

	var articles []KBArticle
	for rows.Next() {
		var a KBArticle
		if err := rows.Scan(&a.ID, &a.Title, &a.Content, &a.Category, &a.Source); err != nil {
			return nil, err
		}
		articles = append(articles, a)
	}
	return articles, rows.Err()
}

func (p *Pool) ListKBArticles(ctx context.Context) ([]KBArticle, error) {
	rows, err := p.Query(ctx, `SELECT id, title, content, category, source FROM knowledge_base ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var articles []KBArticle
	for rows.Next() {
		var a KBArticle
		if err := rows.Scan(&a.ID, &a.Title, &a.Content, &a.Category, &a.Source); err != nil {
			return nil, err
		}
		articles = append(articles, a)
	}
	return articles, rows.Err()
}

// ─── Vector / RAG Queries ─────────────────────────────────────────────────────

// VectorSearchCourses returns courses ranked by embedding cosine similarity.
func (p *Pool) VectorSearchCourses(ctx context.Context, queryEmb []float32, limit int) ([]SearchResult, error) {
	qv := pgvector.NewVector(queryEmb)
	rows, err := p.Query(ctx, `
		SELECT ce.id, c.title,
		       ce.content,
		       'course' AS source,
		       1 - (ce.embedding <=> $1) AS score
		FROM course_embeddings ce
		JOIN courses c ON c.id = ce.course_id
		ORDER BY ce.embedding <=> $1
		LIMIT $2`,
		qv, limit)
	if err != nil {
		return nil, fmt.Errorf("vector search courses: %w", err)
	}
	defer rows.Close()

	return scanSearchResults(rows)
}

// VectorSearchKB returns KB articles ranked by embedding cosine similarity.
func (p *Pool) VectorSearchKB(ctx context.Context, queryEmb []float32, limit int) ([]SearchResult, error) {
	qv := pgvector.NewVector(queryEmb)
	rows, err := p.Query(ctx, `
		SELECT ke.id, kb.title,
		       ke.content,
		       'knowledge_base' AS source,
		       1 - (ke.embedding <=> $1) AS score
		FROM kb_embeddings ke
		JOIN knowledge_base kb ON kb.id = ke.kb_id
		ORDER BY ke.embedding <=> $1
		LIMIT $2`,
		qv, limit)
	if err != nil {
		return nil, fmt.Errorf("vector search kb: %w", err)
	}
	defer rows.Close()

	return scanSearchResults(rows)
}

// VectorSearchFiles returns file chunks ranked by embedding cosine similarity.
func (p *Pool) VectorSearchFiles(ctx context.Context, queryEmb []float32, limit int) ([]SearchResult, error) {
	qv := pgvector.NewVector(queryEmb)
	rows, err := p.Query(ctx, `
		SELECT id, file_path AS title,
		       content,
		       'file' AS source,
		       1 - (embedding <=> $1) AS score
		FROM file_embeddings
		ORDER BY embedding <=> $1
		LIMIT $2`,
		qv, limit)
	if err != nil {
		return nil, fmt.Errorf("vector search files: %w", err)
	}
	defer rows.Close()

	return scanSearchResults(rows)
}

// GraphRAGSearch: vector seeds + recursive CTE graph traversal.
func (p *Pool) GraphRAGSearch(ctx context.Context, queryEmb []float32, seedLimit, depthLimit int) ([]GraphNode, error) {
	qv := pgvector.NewVector(queryEmb)

	rows, err := p.Query(ctx, `
		WITH seed_courses AS (
		    -- Step 1: find top-k semantically similar courses
		    SELECT ce.course_id
		    FROM course_embeddings ce
		    ORDER BY ce.embedding <=> $1
		    LIMIT $2
		),
		graph_traversal AS (
		    -- Step 2: seed nodes at depth 0
		    SELECT cn.id AS node_id, cn.course_id, 0 AS depth,
		           'seed'::text AS relation,
		           ARRAY[cn.id] AS visited
		    FROM course_nodes cn
		    WHERE cn.course_id IN (SELECT course_id FROM seed_courses)

		    UNION ALL

		    -- Step 3: traverse edges up to depthLimit
		    SELECT cn.id, cn.course_id, gt.depth + 1,
		           ce.relationship,
		           gt.visited || cn.id
		    FROM graph_traversal gt
		    JOIN course_edges ce ON ce.from_node = gt.node_id
		    JOIN course_nodes cn ON cn.id = ce.to_node
		    WHERE gt.depth < $3
		      AND NOT (cn.id = ANY(gt.visited))
		)
		SELECT DISTINCT ON (c.id)
		       c.id AS course_id, c.title, c.description,
		       gt.depth, gt.relation
		FROM graph_traversal gt
		JOIN courses c ON c.id = gt.course_id
		ORDER BY c.id, gt.depth`,
		qv, seedLimit, depthLimit)
	if err != nil {
		return nil, fmt.Errorf("graph rag search: %w", err)
	}
	defer rows.Close()

	var nodes []GraphNode
	for rows.Next() {
		var n GraphNode
		if err := rows.Scan(&n.CourseID, &n.Title, &n.Description, &n.Depth, &n.Relation); err != nil {
			return nil, err
		}
		nodes = append(nodes, n)
	}
	return nodes, rows.Err()
}

// ─── Ingestion Support ────────────────────────────────────────────────────────

func (p *Pool) UpsertCourseEmbedding(ctx context.Context, courseID int, content string, emb []float32) error {
	_, err := p.Exec(ctx, `
		INSERT INTO course_embeddings (course_id, content, embedding)
		VALUES ($1, $2, $3)
		ON CONFLICT DO NOTHING`,
		courseID, content, pgvector.NewVector(emb))
	return err
}

func (p *Pool) UpsertKBEmbedding(ctx context.Context, kbID, chunkIdx int, content string, emb []float32) error {
	_, err := p.Exec(ctx, `
		INSERT INTO kb_embeddings (kb_id, chunk_index, content, embedding)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT DO NOTHING`,
		kbID, chunkIdx, content, pgvector.NewVector(emb))
	return err
}

func (p *Pool) UpsertFileEmbedding(ctx context.Context, filePath string, chunkIdx int, content string, emb []float32) error {
	_, err := p.Exec(ctx, `
		INSERT INTO file_embeddings (file_path, chunk_index, content, embedding)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT DO NOTHING`,
		filePath, chunkIdx, content, pgvector.NewVector(emb))
	return err
}

func (p *Pool) LogIngestionRun(ctx context.Context, source, status string, records int) error {
	_, err := p.Exec(ctx, `
		INSERT INTO ingestion_runs (source, status, records, ended_at)
		VALUES ($1, $2, $3, NOW())`,
		source, status, records)
	return err
}

// ─── Auth Queries ─────────────────────────────────────────────────────────────

type UserRecord struct {
	ID           int
	Username     string
	PasswordHash string
	Role         string
}

func (p *Pool) GetUserByUsername(ctx context.Context, username string) (*UserRecord, error) {
	var u UserRecord
	err := p.QueryRow(ctx,
		`SELECT id, username, password_hash, role FROM users WHERE username = $1`, username).
		Scan(&u.ID, &u.Username, &u.PasswordHash, &u.Role)
	if err != nil {
		return nil, err
	}
	return &u, nil
}

// ─── Helpers ──────────────────────────────────────────────────────────────────

func scanSearchResults(rows interface {
	Next() bool
	Scan(...interface{}) error
	Err() error
}) ([]SearchResult, error) {
	var results []SearchResult
	for rows.Next() {
		var r SearchResult
		if err := rows.Scan(&r.ID, &r.Title, &r.Content, &r.Source, &r.Score); err != nil {
			return nil, err
		}
		results = append(results, r)
	}
	return results, rows.Err()
}
