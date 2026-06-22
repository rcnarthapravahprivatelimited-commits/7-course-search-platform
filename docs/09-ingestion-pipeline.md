# Ingestion Pipeline

The ingestion service is a **one-shot batch job** that populates all embedding tables.  
Source: `cmd/ingestion/`

---

## Overview

```
┌─────────────────────────────────────────────────────────────┐
│ Ingestion Service (one-shot container)                      │
│                                                             │
│  1. Connect to Postgres                                     │
│  2. Load seed data (courses, KB, learning paths)            │
│  3. Generate embeddings for courses + KB via Azure OpenAI   │
│  4. Scan DATA_DIR for .md / .txt files                      │
│  5. Chunk files → embed → store in file_embeddings          │
│  6. Build course_nodes + course_edges for Graph RAG         │
│  7. Exit 0                                                  │
└─────────────────────────────────────────────────────────────┘
        │                              │
        ▼                              ▼
  PostgreSQL                   Azure OpenAI
  (course_embeddings,          text-embedding-3-large
   kb_embeddings,              1536-dimensional vectors
   file_embeddings,            batch size: EMBEDDING_BATCH_SIZE
   course_nodes,
   course_edges)
```

---

## Chunking Algorithm

Source: `internal/ingestion/chunker.go`

```
ChunkText(text, chunkSize, overlap):
    chunks = []
    pos = 0
    while pos < len(text):
        end = min(pos + chunkSize, len(text))
        chunks.append(text[pos:end])
        pos += chunkSize - overlap    // slide forward by (chunkSize - overlap)
    return chunks
```

### Example with defaults (chunkSize=2048, overlap=200)

```
Chunk 1: chars   0 – 2047  (2048 chars)
Chunk 2: chars 1848 – 3895  (overlap 200 chars from chunk 1)
Chunk 3: chars 3696 – 5743  ...
```

The overlap ensures that sentences split at a boundary are still present in at least one complete chunk.

---

## Embedding Batching

Azure OpenAI charges per token and enforces rate limits. The pipeline batches texts before calling the API:

```go
for i := 0; i < len(chunks); i += batchSize {
    batch := chunks[i:min(i+batchSize, len(chunks))]
    embeddings, err := azureClient.CreateEmbeddings(ctx, batch)
    // exponential backoff on 429 / 5xx
}
```

**Retry logic:**
- Max 3 retries per batch
- Backoff: 1s → 2s → 4s (exponential)
- On permanent failure: logs error and skips batch (partial ingestion)

---

## What Gets Ingested

### 1. Course embeddings

For each course in the `courses` table:
- Concatenate: `title + " " + description + " " + tags`
- Chunk (rarely needed — most course descriptions are <2048 chars)
- Store in `course_embeddings` with metadata `{source: "course", course_id: N, title: "..."}`

### 2. Knowledge base embeddings

For each article in `knowledge_base`:
- Concatenate: `title + "\n\n" + content`
- Chunk if content > CHUNK_SIZE
- Store in `kb_embeddings`

### 3. File embeddings

Walk all files under `DATA_DIR` matching `*.md` or `*.txt`:
- Read full file content
- Chunk with overlap
- Store in `file_embeddings` with `{file_path: "...", chunk_index: N}`

Default `DATA_DIR=/data` maps to the `./data` directory mounted into the container.

### 4. Graph nodes and edges

For each course:
- Create a `course_nodes` row with the course embedding
- Parse `prerequisites` array from the `courses` table
- Insert `course_edges` with `relation='prerequisite'` for each prerequisite link

---

## Running Ingestion

### Automatic (on first `docker compose up`)

Ingestion runs automatically as part of `docker compose up`. It is decoupled from the MCP server — the MCP server starts independently and ingestion runs in parallel.

### Manual re-run

```bash
docker compose run --rm ingestion
```

This is safe to re-run:
- `courses`, `knowledge_base`, `learning_paths` use `INSERT ON CONFLICT DO NOTHING`
- `*_embeddings` tables are **truncated** before re-population

### Re-run with different chunk size

```bash
docker compose run --rm \
  -e CHUNK_SIZE=512 \
  -e CHUNK_OVERLAP=50 \
  ingestion
```

---

## Adding New Data Sources

### Option 1: Add files to `./data/`

Drop `.md` or `.txt` files into the `data/` directory and re-run ingestion:

```
data/
├── courses/
│   └── my-new-course.md
├── kb/
│   └── my-article.txt
└── workshops/
    └── workshop8-notes.md
```

```bash
docker compose run --rm ingestion
```

### Option 2: Add courses to the seed SQL

Edit `init-db/01_schema.sql`, add `INSERT INTO courses (...)`, then reset the volume:

```bash
docker compose down -v
docker compose up
```

### Option 3: Add courses via API (future)

Currently there is no admin API for adding courses at runtime. This would require:
1. A `POST /api/admin/courses` endpoint (backend + auth middleware checking `role='admin'`)
2. A trigger or webhook to queue re-ingestion after insert

---

## Memory Usage

The ingestion service embeds all content in a single run. Memory usage scales with:
- Number of files × average chunks per file × embedding dimension (1536 float32 = 6KB/vector)
- In-flight HTTP response buffers from Azure OpenAI

The Docker Compose config sets `deploy.resources.limits.memory: 512M` which is sufficient for the workshop dataset (~50 courses, ~20 KB articles, ~10 files).

For larger datasets (>10,000 chunks), consider:
- Reducing `EMBEDDING_BATCH_SIZE` to 5 to reduce peak buffer usage
- Processing sources in separate runs (courses only, then files, etc.)

---

## Startup Sequence Note

```yaml
# docker-compose.yml
mcp-server:
  depends_on:
    postgres:
      condition: service_healthy
    # NOTE: ingestion is NOT a dependency of mcp-server
    # It runs in parallel; mcp-server works with partial data
```

This design means the MCP server is available before ingestion finishes.  
During the ingestion window (typically 1–3 minutes), vector search queries may return fewer results than expected. This is normal.
