# Getting Started with the Course Search Platform

## Overview

This platform uses **Model Context Protocol (MCP)** to power an intelligent course search system. An AI agent uses 6 specialised MCP tools to search courses, learning paths, a knowledge base, files, and RAG-based semantic search — including graph-traversal RAG.

## Services Architecture

| Service | Port | Responsibility |
|---------|------|---------------|
| PostgreSQL + pgvector | 5432 | Data store + vector index |
| Auth Server | 8081 | JWT token issuance + validation |
| MCP Server | 8080 | 6 MCP tools over SSE transport |
| Agent | 8082 | ReAct loop + MCP client |
| Backend API | 8083 | REST API for the React UI |
| React Frontend | 3000 | Chat UI + course browser |

## Authentication Flow

```
1. User submits username/password to POST /api/auth/login
2. Backend proxies to Auth Server → validates credentials
3. Auth Server issues a signed JWT (HS256, 24h expiry)
4. React stores token in localStorage
5. All subsequent requests include: Authorization: Bearer <token>
6. Backend validates JWT using shared secret before forwarding to Agent
```

**Default credentials:**
- Username: `student` | Password: `admin123`
- Username: `admin`   | Password: `admin123`

## API Reference

### Authentication
```
POST /api/auth/login
Body: {"username": "student", "password": "admin123"}
Response: {"token": "eyJ...", "username": "student", "role": "student"}
```

### Chat (requires JWT)
```
POST /api/chat
Headers: Authorization: Bearer <token>
Body: {"query": "What courses are available for learning Go?"}
Response: {"answer": "...", "intent": "course_search"}
```

### Browse Courses
```
GET /api/courses               → list all courses
GET /api/courses/:id           → get course by ID
GET /api/learning-paths        → list all learning paths
GET /api/kb                    → list knowledge base articles
```

## MCP Tools Reference

### `search_course`
Keyword/fuzzy search over the course catalogue.
```json
{"query": "machine learning", "limit": 5}
```

### `search_learning_path`  
Search pre-built learning paths by topic or goal.
```json
{"query": "become an AI engineer", "limit": 3}
```

### `search_db_kb`
Query structured knowledge base articles (FAQ, docs).
```json
{"query": "what is pgvector HNSW?", "limit": 5}
```

### `search_file_kb`
Grep-based lexical search over `/data/**/*.md` and `.txt` files.
```json
{"query": "ReAct pattern", "limit": 5}
```

### `search_rag`
Semantic vector search with AI-synthesised answer.
```json
{"query": "how to build a course recommendation system", "source": "all", "top_k": 5}
```

### `search_graph_rag`
Graph-traversal RAG — finds prerequisite chains and related topics.
```json
{"query": "prerequisites for advanced MCP development", "seed_limit": 3, "depth": 2}
```

## Example Queries to Try

| Query | Expected Behaviour |
|-------|--------------------|
| "Show me Python courses for beginners" | `search_course` → lists beginner Python courses |
| "I want to become an AI engineer" | `search_learning_path` → AI/ML Engineer Path |
| "What is Graph RAG?" | `search_db_kb` or `search_rag` → KB article |
| "What should I learn before Advanced MCP?" | `search_graph_rag` → prerequisite chain |
| "How do I deploy Go services to Kubernetes?" | `search_rag` → synthesised answer |

## Troubleshooting

**Ingestion container exits immediately**: This is expected — it's a one-shot job. Check logs:
```bash
docker compose logs ingestion
```

**Chat returns "agent unavailable"**: The agent depends on the MCP server. Check:
```bash
docker compose logs mcp-server
docker compose logs agent
```

**Empty search results**: The ingestion pipeline may not have run yet. Trigger manually:
```bash
docker compose run --rm ingestion
```
