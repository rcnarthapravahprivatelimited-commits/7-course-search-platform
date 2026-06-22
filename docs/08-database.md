# Database Design

PostgreSQL 16 with **pgvector** and **pg_trgm** extensions.  
Schema source: `init-db/01_schema.sql`

---

## Extensions

```sql
CREATE EXTENSION IF NOT EXISTS vector;    -- pgvector: HNSW cosine similarity
CREATE EXTENSION IF NOT EXISTS pg_trgm;   -- trigram indexes for ILIKE search
```

---

## Entity Relationship

```
courses ──────────────────────────────────────────────
  id, title, description, category,                  │
  difficulty, duration_hours, instructor,             │
  tags[], prerequisites[]                             │
        │                                              │
        │  course_nodes (vector graph)                 │
        ▼                                              │
  course_nodes.course_id ───────────────────────────► │
        │                                              │
        ├──────────────────────────────────────────────
        │
  course_edges (prerequisite graph)
        from_node → to_node (course_nodes.id)
        relation: text

learning_paths
  id, title, description, course_ids[],
  total_hours, difficulty

knowledge_base
  id, title, content, category, source

users
  id, username, password_hash, role, created_at
```

---

## Tables

### `courses`

Seed data loaded by `init-db/01_schema.sql`.

| Column | Type | Notes |
|--------|------|-------|
| `id` | SERIAL PK | |
| `title` | TEXT NOT NULL | |
| `description` | TEXT | |
| `category` | TEXT | |
| `difficulty` | TEXT | `beginner` / `intermediate` / `advanced` |
| `duration_hours` | FLOAT | |
| `instructor` | TEXT | |
| `tags` | TEXT[] | Searchable via `pg_trgm` and array contains |
| `prerequisites` | INTEGER[] | Course IDs (denormalised for fast API reads) |
| `created_at` | TIMESTAMPTZ | DEFAULT NOW() |

**Indexes:**
```sql
CREATE INDEX idx_courses_title_trgm ON courses USING GIN (title gin_trgm_ops);
CREATE INDEX idx_courses_description_trgm ON courses USING GIN (description gin_trgm_ops);
```

---

### `learning_paths`

| Column | Type | Notes |
|--------|------|-------|
| `id` | SERIAL PK | |
| `title` | TEXT NOT NULL | |
| `description` | TEXT | |
| `course_ids` | INTEGER[] | Ordered list of course IDs |
| `total_hours` | FLOAT | |
| `difficulty` | TEXT | |
| `created_at` | TIMESTAMPTZ | |

---

### `knowledge_base`

| Column | Type | Notes |
|--------|------|-------|
| `id` | SERIAL PK | |
| `title` | TEXT | |
| `content` | TEXT | Full article text |
| `category` | TEXT | |
| `source` | TEXT | `internal` / filename |
| `created_at` | TIMESTAMPTZ | |

---

### `users`

| Column | Type | Notes |
|--------|------|-------|
| `id` | SERIAL PK | |
| `username` | TEXT UNIQUE NOT NULL | |
| `password_hash` | TEXT NOT NULL | bcrypt cost=10, 60-char hash |
| `role` | TEXT NOT NULL | `admin` / `student` |
| `created_at` | TIMESTAMPTZ | |

**Seed accounts:**
```sql
-- admin / admin123
INSERT INTO users (username, password_hash, role) VALUES
  ('admin',   '$2b$10$d1X1IAADxA45dTfwIaeFOeJWl8HQWhvkR76S4LxVWOMdvwKipMpR2', 'admin'),
  ('student', '$2b$10$d1X1IAADxA45dTfwIaeFOeJWl8HQWhvkR76S4LxVWOMdvwKipMpR2', 'student');
```
Both accounts use the same password (`admin123`) for workshop convenience.

---

### Embedding Tables (populated by ingestion)

#### `course_embeddings`

| Column | Type | Notes |
|--------|------|-------|
| `id` | SERIAL PK | |
| `course_id` | INTEGER | FK → courses.id |
| `content` | TEXT | Chunk text |
| `embedding` | vector(1536) | `text-embedding-3-large` output |
| `metadata` | JSONB | `{source, chunk_index, title}` |
| `created_at` | TIMESTAMPTZ | |

#### `kb_embeddings`

Same structure as `course_embeddings` but with `kb_id` pointing to `knowledge_base.id`.

#### `file_embeddings`

| Column | Type | Notes |
|--------|------|-------|
| `id` | SERIAL PK | |
| `file_path` | TEXT | Relative path under `/data` |
| `content` | TEXT | Chunk text |
| `embedding` | vector(1536) | |
| `metadata` | JSONB | `{chunk_index, file_name}` |
| `created_at` | TIMESTAMPTZ | |

**HNSW indexes on all embedding tables:**
```sql
CREATE INDEX idx_course_embeddings_hnsw ON course_embeddings
  USING hnsw (embedding vector_cosine_ops)
  WITH (m = 16, ef_construction = 64);
```

| HNSW param | Value | Meaning |
|-----------|-------|---------|
| `m` | 16 | Connections per node (higher = better recall, more memory) |
| `ef_construction` | 64 | Build-time search depth (higher = slower build, better index quality) |
| `ef_search` | default 40 | Query-time search depth (override with `SET hnsw.ef_search = 80`) |

---

### Graph Tables

#### `course_nodes`

| Column | Type | Notes |
|--------|------|-------|
| `id` | SERIAL PK | |
| `course_id` | INTEGER UNIQUE | FK → courses.id |
| `title` | TEXT | Denormalised for graph traversal |
| `description` | TEXT | |
| `embedding` | vector(1536) | Seed vector for graph RAG entry point |
| `metadata` | JSONB | |
| `created_at` | TIMESTAMPTZ | |

#### `course_edges`

| Column | Type | Notes |
|--------|------|-------|
| `id` | SERIAL PK | |
| `from_node` | INTEGER | FK → course_nodes.id |
| `to_node` | INTEGER | FK → course_nodes.id |
| `relation` | TEXT | `prerequisite` / `next_step` / `related` |
| `weight` | FLOAT | Relevance weight (0.0–1.0) |
| `created_at` | TIMESTAMPTZ | |

---

## Query Patterns

### Trigram search (pg_trgm)

```sql
SELECT * FROM courses
WHERE title ILIKE '%machine learning%'
   OR description ILIKE '%machine learning%'
LIMIT 5;
```

pg_trgm enables fast GIN index scans for ILIKE patterns of 3+ characters. Short queries (1–2 chars) fall back to sequential scan.

### Vector similarity search

```sql
SELECT content, 1 - (embedding <=> $1::vector) AS score
FROM course_embeddings
ORDER BY embedding <=> $1::vector
LIMIT 5;
```

The `<=>` operator is cosine distance; `1 - distance = cosine similarity`.

### Increase HNSW recall at query time

```sql
SET hnsw.ef_search = 80;  -- default 40; increase for better recall at cost of speed
```

---

## Volume & Data Persistence

The `postgres_data` named volume persists all data across `docker compose down` (without `-v`).  
The init scripts in `init-db/` run only once (when the volume is first created).

**To reset the database completely:**
```bash
docker compose down -v          # removes postgres_data volume
docker compose up               # runs init scripts fresh
docker compose run --rm ingestion  # re-populates embeddings
```

**To re-run ingestion without resetting DB:**
```bash
docker compose run --rm ingestion
```
Ingestion uses `INSERT ... ON CONFLICT DO NOTHING` for seed data tables, so it is safe to re-run. Embedding tables are truncated and repopulated on each run.
