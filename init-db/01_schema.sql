-- ============================================================
-- 01_schema.sql  –  Course Search Platform DB Schema
-- PostgreSQL 16 + pgvector
-- ============================================================

-- Enable vector extension
CREATE EXTENSION IF NOT EXISTS vector;
CREATE EXTENSION IF NOT EXISTS pg_trgm;   -- for fuzzy text search

-- ─── Core Tables ──────────────────────────────────────────────────────────────

CREATE TABLE IF NOT EXISTS users (
    id            SERIAL PRIMARY KEY,
    username      TEXT UNIQUE NOT NULL,
    password_hash TEXT NOT NULL,
    email         TEXT,
    role          TEXT NOT NULL DEFAULT 'student',   -- student | admin
    created_at    TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS courses (
    id             SERIAL PRIMARY KEY,
    title          TEXT NOT NULL,
    description    TEXT,
    category       TEXT,
    difficulty     TEXT CHECK (difficulty IN ('beginner','intermediate','advanced')),
    duration_hours FLOAT,
    instructor     TEXT,
    tags           TEXT[]   DEFAULT '{}',
    prerequisites  INTEGER[] DEFAULT '{}',   -- course IDs
    created_at     TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS learning_paths (
    id             SERIAL PRIMARY KEY,
    title          TEXT NOT NULL,
    description    TEXT,
    course_ids     INTEGER[] DEFAULT '{}',
    total_hours    FLOAT,
    difficulty     TEXT CHECK (difficulty IN ('beginner','intermediate','advanced')),
    created_at     TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS knowledge_base (
    id         SERIAL PRIMARY KEY,
    title      TEXT NOT NULL,
    content    TEXT NOT NULL,
    category   TEXT,
    source     TEXT,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

-- ─── Graph Tables (for Graph RAG) ─────────────────────────────────────────────

CREATE TABLE IF NOT EXISTS course_nodes (
    id         SERIAL PRIMARY KEY,
    course_id  INTEGER REFERENCES courses(id) ON DELETE CASCADE,
    node_type  TEXT NOT NULL DEFAULT 'course',
    properties JSONB DEFAULT '{}'
);

CREATE TABLE IF NOT EXISTS course_edges (
    id           SERIAL PRIMARY KEY,
    from_node    INTEGER REFERENCES course_nodes(id) ON DELETE CASCADE,
    to_node      INTEGER REFERENCES course_nodes(id) ON DELETE CASCADE,
    relationship TEXT NOT NULL,   -- prerequisite | related | part_of | leads_to
    weight       FLOAT DEFAULT 1.0,
    UNIQUE(from_node, to_node, relationship)
);

-- ─── Embedding Tables (pgvector, dim=3072 for text-embedding-3-large) ─────────

CREATE TABLE IF NOT EXISTS course_embeddings (
    id         SERIAL PRIMARY KEY,
    course_id  INTEGER REFERENCES courses(id) ON DELETE CASCADE,
    content    TEXT NOT NULL,
    embedding  vector(3072),
    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS kb_embeddings (
    id         SERIAL PRIMARY KEY,
    kb_id      INTEGER REFERENCES knowledge_base(id) ON DELETE CASCADE,
    chunk_index INTEGER NOT NULL DEFAULT 0,
    content    TEXT NOT NULL,
    embedding  vector(3072),
    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS file_embeddings (
    id          SERIAL PRIMARY KEY,
    file_path   TEXT NOT NULL,
    chunk_index INTEGER NOT NULL,
    content     TEXT NOT NULL,
    embedding   vector(3072),
    created_at  TIMESTAMPTZ DEFAULT NOW()
);

-- ─── Ingestion Tracking ───────────────────────────────────────────────────────

CREATE TABLE IF NOT EXISTS ingestion_runs (
    id         SERIAL PRIMARY KEY,
    source     TEXT NOT NULL,   -- courses | kb | files
    status     TEXT NOT NULL DEFAULT 'pending',
    records    INTEGER DEFAULT 0,
    started_at TIMESTAMPTZ DEFAULT NOW(),
    ended_at   TIMESTAMPTZ
);

-- ─── Indexes ──────────────────────────────────────────────────────────────────

-- Text search
CREATE INDEX IF NOT EXISTS idx_courses_title_trgm    ON courses    USING gin (title gin_trgm_ops);
CREATE INDEX IF NOT EXISTS idx_courses_description_trgm ON courses USING gin (description gin_trgm_ops);
CREATE INDEX IF NOT EXISTS idx_courses_tags          ON courses    USING gin (tags);
CREATE INDEX IF NOT EXISTS idx_kb_content_trgm       ON knowledge_base USING gin (content gin_trgm_ops);

-- Vector similarity (HNSW – best for approximate nearest neighbour)
CREATE INDEX IF NOT EXISTS idx_course_emb_vector ON course_embeddings
    USING hnsw (embedding vector_cosine_ops) WITH (m=16, ef_construction=64);

CREATE INDEX IF NOT EXISTS idx_kb_emb_vector ON kb_embeddings
    USING hnsw (embedding vector_cosine_ops) WITH (m=16, ef_construction=64);

CREATE INDEX IF NOT EXISTS idx_file_emb_vector ON file_embeddings
    USING hnsw (embedding vector_cosine_ops) WITH (m=16, ef_construction=64);

-- Graph traversal
CREATE INDEX IF NOT EXISTS idx_edges_from  ON course_edges (from_node);
CREATE INDEX IF NOT EXISTS idx_edges_to    ON course_edges (to_node);
CREATE INDEX IF NOT EXISTS idx_nodes_course ON course_nodes (course_id);

-- ─── Default users (password: admin123 – bcrypt cost=10) ────────────────────────
INSERT INTO users (username, password_hash, email, role)
VALUES (
    'admin',
    '$2b$10$d1X1IAADxA45dTfwIaeFOeJWl8HQWhvkR76S4LxVWOMdvwKipMpR2',
    'admin@example.com',
    'admin'
) ON CONFLICT (username) DO NOTHING;

INSERT INTO users (username, password_hash, email, role)
VALUES (
    'student',
    '$2b$10$d1X1IAADxA45dTfwIaeFOeJWl8HQWhvkR76S4LxVWOMdvwKipMpR2',
    'student@example.com',
    'student'
) ON CONFLICT (username) DO NOTHING;
