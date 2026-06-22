# MCP Tools Reference

The MCP server exposes 6 tools over SSE + JSON-RPC 2.0 at `http://localhost:8080/sse`.  
Source: `internal/tools/`

---

## Tool Selection Guide

```
User query
    │
    ├── Exact keyword match needed?     → search_course / search_learning_path / search_db_kb
    │
    ├── Searching files / markdown docs? → search_file_kb
    │
    ├── Conceptual / semantic question? → search_rag
    │
    └── Prerequisites / what-next?      → search_graph_rag
```

| Tool | Method | Speed | Best for |
|------|--------|-------|----------|
| `search_course` | SQL trigram | Fast | Known course names, topics, tags |
| `search_learning_path` | SQL trigram | Fast | Pre-built path titles |
| `search_db_kb` | SQL trigram | Fast | Platform documentation |
| `search_file_kb` | File scan | Moderate | Markdown/text files in `/data` |
| `search_rag` | Embed + cosine + GPT | Slower | Conceptual/semantic queries |
| `search_graph_rag` | Embed + CTE + GPT | Slowest | Relationships, prerequisites, sequencing |

---

## `search_course`

**Source:** `internal/tools/search_course.go`

Searches the `courses` table using PostgreSQL `pg_trgm` ILIKE matching on title, description, and tags array.

### Parameters

| Name | Type | Required | Default | Max | Description |
|------|------|----------|---------|-----|-------------|
| `query` | string | ✅ | — | — | Keyword or topic (e.g. `"machine learning"`) |
| `limit` | number | — | 5 | 20 | Max results to return |

### Response
```json
{
  "courses": [
    {
      "id": 1,
      "title": "Introduction to MCP",
      "description": "...",
      "category": "AI/ML",
      "difficulty": "beginner",
      "duration_hours": 4.5,
      "instructor": "Dr. Smith",
      "tags": ["mcp", "ai", "tools"],
      "prerequisites": [2, 3]
    }
  ],
  "count": 1,
  "query": "mcp"
}
```

Empty result:
```json
{ "courses": [], "message": "No courses found matching your query." }
```

---

## `search_learning_path`

**Source:** `internal/tools/search_learning_path.go`

Searches the `learning_paths` table using `pg_trgm` ILIKE on title and description.

### Parameters

| Name | Type | Required | Default | Max | Description |
|------|------|----------|---------|-----|-------------|
| `query` | string | ✅ | — | — | Path title or topic |
| `limit` | number | — | 5 | 20 | Max results |

### Response
```json
{
  "paths": [
    {
      "id": 1,
      "title": "AI Engineer Roadmap",
      "description": "...",
      "course_ids": [1, 3, 7],
      "total_hours": 42.0,
      "difficulty": "intermediate"
    }
  ],
  "count": 1,
  "query": "engineer"
}
```

---

## `search_db_kb`

**Source:** `internal/tools/search_db_kb.go`

Searches the `knowledge_base` table using `pg_trgm` ILIKE on title and content.

### Parameters

| Name | Type | Required | Default | Max | Description |
|------|------|----------|---------|-----|-------------|
| `query` | string | ✅ | — | — | Documentation keyword or phrase |
| `limit` | number | — | 5 | 20 | Max results |

### Response
```json
{
  "articles": [
    {
      "id": 1,
      "title": "Getting Started with MCP",
      "content": "...",
      "category": "documentation",
      "source": "internal"
    }
  ],
  "count": 1,
  "query": "getting started"
}
```

---

## `search_file_kb`

**Source:** `internal/tools/search_file_kb.go`

Performs a lexical (keyword frequency) scan of all `.md` and `.txt` files in the `/data` directory mounted into the MCP server container.

**Algorithm:** For each file, counts occurrences of each term from the query. Files are ranked by total term frequency. Returns a 500-character excerpt centred on the best match.

### Parameters

| Name | Type | Required | Default | Max | Description |
|------|------|----------|---------|-----|-------------|
| `query` | string | ✅ | — | — | Keyword or phrase to scan for |
| `limit` | number | — | 5 | 20 | Max file snippets to return |

### Response
```json
{
  "results": [
    {
      "file_path": "/data/courses/intro-to-mcp.md",
      "excerpt": "...MCP (Model Context Protocol) enables...",
      "score": 7
    }
  ],
  "count": 1,
  "query": "mcp protocol"
}
```

> **Note:** `search_file_kb` provides lexical fallback. For semantic matching of the same files, use `search_rag` with `source="files"`.

---

## `search_rag`

**Source:** `internal/tools/search_rag.go`

Three-step semantic search:
1. Embed query using Azure OpenAI `text-embedding-3-large`
2. Cosine similarity search across all embedding tables (UNION ALL)
3. Synthesise answer from top-k chunks using GPT-4o

### Parameters

| Name | Type | Required | Default | Max | Description |
|------|------|----------|---------|-----|-------------|
| `query` | string | ✅ | — | — | Natural language question |
| `source` | string | — | `"all"` | — | Filter: `"courses"` \| `"kb"` \| `"files"` \| `"all"` |
| `top_k` | number | — | 5 | 15 | Chunks to retrieve before synthesis |

### Response
```json
{
  "answer": "Tool calling in MCP works by...",
  "sources": [
    {
      "content": "...chunk text...",
      "source": "file",
      "score": 0.91
    }
  ]
}
```

### SQL executed (simplified)
```sql
SELECT content, 'course' AS source, 1-(embedding <=> $query_vec) AS score
FROM course_embeddings
UNION ALL
SELECT content, 'kb',   1-(embedding <=> $query_vec) FROM kb_embeddings
UNION ALL
SELECT content, 'file', 1-(embedding <=> $query_vec) FROM file_embeddings
ORDER BY score DESC
LIMIT $top_k
```

---

## `search_graph_rag`

**Source:** `internal/tools/search_graph_rag.go`

Four-step graph-augmented RAG:
1. Embed query → cosine search → seed course IDs
2. Recursive CTE traversal of `course_edges` up to `depth` hops
3. Build narrative context from all traversed nodes
4. Synthesise answer with GPT-4o

### Parameters

| Name | Type | Required | Default | Max | Description |
|------|------|----------|---------|-----|-------------|
| `query` | string | ✅ | — | — | Question about course relationships |
| `seed_limit` | number | — | 3 | 10 | Seed courses from vector search |
| `depth` | number | — | 2 | 3 | Graph traversal hops (1=direct, 2=neighbours-of-neighbours) |

### Response
```json
{
  "answer": "To learn Advanced MCP Patterns, you should first complete...",
  "graph": [
    {
      "course_id": 5,
      "title": "Python Fundamentals",
      "description": "...",
      "depth": 0,
      "relation": "seed"
    },
    {
      "course_id": 8,
      "title": "Intro to MCP",
      "description": "...",
      "depth": 1,
      "relation": "prerequisite"
    }
  ]
}
```

### Recursive CTE (simplified)
```sql
WITH RECURSIVE graph AS (
    -- Seed: courses matching vector search
    SELECT cn.*, 0 AS depth, 'seed' AS relation
    FROM course_nodes cn
    WHERE cn.course_id = ANY($seed_ids)
  UNION ALL
    -- Expand: follow edges outward
    SELECT cn.*, g.depth + 1, ce.relation
    FROM course_nodes cn
    JOIN course_edges ce ON ce.to_node = cn.id
    JOIN graph g ON g.id = ce.from_node
    WHERE g.depth < $depth
)
SELECT DISTINCT ON (course_id) * FROM graph ORDER BY course_id, depth
```

### Edge relation types

| Relation | Meaning |
|----------|---------|
| `prerequisite` | This course must be completed first |
| `next_step` | Natural progression after the seed course |
| `related` | Covers related topics |
