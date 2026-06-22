# Workshop 7: Course Search Platform

An intelligent course search system powered by **Model Context Protocol (MCP)** and **Azure OpenAI**, demonstrating 6 MCP tools, a dual-agent ReAct architecture, OAuth 2.0 authentication, vector + graph RAG, and a full ingestion pipeline.

## Architecture

```
React UI (port 3000)
    │  JWT Auth
    ▼
Backend API (port 8083)  ←→  Auth Server (port 8081)
    │  internal
    ▼
AI Agent Orchestrator (port 8082)
  ├── Course Agent (ReAct)
  └── Learning Path Agent (ReAct)
         │  MCP SSE protocol
         ▼
MCP Server (port 8080)
  ├── search_course         → PostgreSQL (pg_trgm)
  ├── search_learning_path  → PostgreSQL (pg_trgm)
  ├── search_db_kb          → PostgreSQL (pg_trgm)
  ├── search_file_kb        → File System (/data)
  ├── search_rag            → pgvector HNSW + GPT-4o
  └── search_graph_rag      → pgvector + Recursive CTE + GPT-4o
         │
         ▼
PostgreSQL + pgvector
  ├── courses, learning_paths, knowledge_base
  ├── course_embeddings, kb_embeddings, file_embeddings  (vector(3072))
  └── course_nodes, course_edges  (graph)
```

## Ingestion Pipeline

```
Sources (parallel goroutines)
  ├── Course records (PostgreSQL)   ─┐
  ├── KB articles   (PostgreSQL)    ─┤──► chan Document
  └── Files         (/data/*.md)   ─┘
                                       │
                                       ▼
                              Chunker (goroutine)
                              Overlapping text chunks (2048 chars / 200 overlap)
                                       │
                                       ▼
                           Embedder (goroutine, batched)
                           Azure OpenAI text-embedding-3-large
                                       │
                                       ▼
                              Storage (goroutine)
                              pgvector upsert
```

## Tech Stack

| Layer | Technology |
|-------|-----------|
| Language | Go 1.22 |
| MCP SDK | mark3labs/mcp-go |
| Web framework | Gin |
| Database | PostgreSQL 16 + pgvector |
| Vector index | HNSW (cosine similarity) |
| LLM | Azure OpenAI GPT-4o |
| Embeddings | Azure OpenAI text-embedding-3-large (3072 dim) |
| Auth | JWT (HS256) |
| Frontend | React 18 + Vite |
| Container | Docker Compose |

## Quick Start

### Prerequisites
- Docker + Docker Compose
- Azure OpenAI access (GPT-4o + text-embedding-3-large deployments)

### 1. Configure environment
```bash
cp .env.example .env
# Edit .env with your Azure OpenAI credentials
```

### 2. Launch
```bash
docker compose up --build
# or: make up
```

Docker Compose startup order:
1. **postgres** — DB initialised with schema + 20 seed courses
2. **ingestion** — Embeds all content into pgvector (one-shot, exits)
3. **auth-server** — JWT token service
4. **mcp-server** — MCP SSE server (6 tools)
5. **agent** — AI agent connects to MCP server
6. **backend** — REST API
7. **frontend** — React UI served via nginx

### 3. Access
- UI: http://localhost:3000
- Backend API: http://localhost:8083
- MCP Server SSE: http://localhost:8080/sse
- Auth Server: http://localhost:8081

### Default Credentials
| Username | Password | Role |
|----------|----------|------|
| student | admin123 | student |
| admin | admin123 | admin |

## MCP Tools

| Tool | Description | Backend |
|------|-------------|---------|
| `search_course` | Keyword/fuzzy search over 20 courses | pg_trgm |
| `search_learning_path` | Search 5 structured learning paths | pg_trgm |
| `search_db_kb` | Search 10 KB articles | pg_trgm |
| `search_file_kb` | Grep across /data markdown/text files | File system |
| `search_rag` | Semantic search + GPT-4o synthesis | pgvector HNSW |
| `search_graph_rag` | Graph traversal RAG (prerequisites + related) | pgvector + recursive CTE |

## Example Queries

```
"What Python courses are available for beginners?"
→ search_course → returns beginner Python courses

"I want to become an AI engineer — what path should I follow?"
→ search_learning_path → "AI/ML Engineer Path" (7 courses, 96h)

"What should I learn before Advanced MCP Patterns?"
→ search_graph_rag → prerequisite chain traversal

"How does vector search work?"
→ search_rag → synthesised answer from KB + course embeddings

"Show me all courses tagged with kubernetes"
→ search_course → courses with kubernetes tag
```

## Key Concepts Demonstrated

1. **MCP Protocol** — JSON-RPC 2.0 over SSE transport, tool registration
2. **ReAct Pattern** — Thought → Action (MCP tool) → Observation loop
3. **Multi-Agent** — Orchestrator routes to specialised Course / Learning Path agents
4. **OAuth 2.0** — Bearer JWT auth, shared secret validation
5. **Vector RAG** — pgvector HNSW cosine similarity + GPT synthesis
6. **Graph RAG** — Recursive CTE graph traversal seeded by vector search
7. **Ingestion Pipeline** — Producer-consumer pattern with Go channels, batched embeddings

## Service Commands

```bash
make logs              # Follow all logs
make logs-agent        # Follow agent logs
make restart-mcp-server # Rebuild + restart MCP server only
make ingest            # Re-run ingestion pipeline
make tidy              # go mod tidy
```
