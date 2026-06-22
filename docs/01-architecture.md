# Architecture Overview

## System Architecture

```mermaid
graph TB
    subgraph Browser["🌐 Browser"]
        FE["React SPA<br/>Vite + axios<br/>:3000 (nginx)"]
    end

    subgraph Services["🐳 Docker Services"]
        BE["Backend<br/>Gin HTTP API<br/>:8083"]
        AS["Auth Server<br/>Gin + bcrypt + JWT<br/>:8081"]
        AG["AI Agent<br/>Orchestrator + ReAct<br/>:8082"]
        MCP["MCP Server<br/>SSE transport<br/>:8080"]
    end

    subgraph Data["💾 Data Layer"]
        PG[("PostgreSQL 16<br/>+ pgvector<br/>:5432")]
        ING["Ingestion Pipeline<br/>(one-shot)"]
        AZ["Azure OpenAI<br/>GPT-4o + text-embedding-3-large"]
    end

    FE -- "POST /api/auth/login" --> BE
    FE -- "POST /api/chat<br/>Bearer JWT" --> BE
    FE -- "GET /api/courses<br/>GET /api/paths" --> BE

    BE -- "POST /auth/login<br/>POST /auth/verify" --> AS
    BE -- "POST /chat" --> AG
    BE -- "query" --> PG

    AS -- "SELECT users" --> PG

    AG -- "SSE + JSON-RPC 2.0<br/>tools/call" --> MCP
    AG -- "ChatCompletion<br/>+ function calling" --> AZ

    MCP -- "SQL search" --> PG
    MCP -- "EmbedOne + ChatCompletion" --> AZ

    ING -- "INSERT embeddings" --> PG
    ING -- "CreateEmbeddings" --> AZ
```

---

## Service Responsibilities

| Service | Image | Port | Responsibility |
|---------|-------|------|----------------|
| **postgres** | `pgvector/pgvector:pg16` | 5432 | Stores courses, KB articles, embeddings, users, graph nodes/edges |
| **ingestion** | `7-course-search-platform-ingestion` | — | One-shot pipeline: chunk → embed → store in pgvector |
| **auth-server** | `7-course-search-platform-auth-server` | 8081 | bcrypt password verification, HS256 JWT issuance |
| **mcp-server** | `7-course-search-platform-mcp-server` | 8080 | MCP SSE server exposing 6 search tools |
| **agent** | `7-course-search-platform-agent` | 8082 | ReAct loop: GPT-4o + MCP tool dispatch + intent routing |
| **backend** | `7-course-search-platform-backend` | 8083 | REST API gateway — auth, chat proxy, course/path endpoints |
| **frontend** | `7-course-search-platform-frontend` | 3000 | React SPA served via nginx with API proxy |

---

## Technology Stack

```mermaid
graph LR
    subgraph Frontend
        R[React 18] --> V[Vite]
        R --> AX[axios]
        R --> RM[react-markdown]
        V --> NG[nginx]
    end

    subgraph Backend["Backend (Go 1.23)"]
        GIN[Gin] --> PGX[pgx v5]
        GIN --> JWT[golang-jwt v5]
        GIN --> BCR[bcrypt]
        GIN --> OAI[go-openai v1]
        OAI --> MG[mcp-go v0.8]
    end

    subgraph Database
        PG16[PostgreSQL 16] --> PGV[pgvector]
        PG16 --> TRGM[pg_trgm]
    end
```

### Key Libraries

| Package | Version | Purpose |
|---------|---------|---------|
| `github.com/gin-gonic/gin` | v1.9 | HTTP router for auth-server, agent, backend |
| `github.com/jackc/pgx/v5` | v5 | PostgreSQL driver with pgvector type support |
| `github.com/mark3labs/mcp-go` | v0.8.5 | MCP server (SSE transport) + client |
| `github.com/sashabaranov/go-openai` | v1.22 | Azure OpenAI SDK (embeddings + chat) |
| `github.com/golang-jwt/jwt/v5` | v5 | JWT issuance and verification |
| `github.com/pgvector/pgvector-go` | v0.2 | pgvector type marshalling for pgx |
| `golang.org/x/crypto` | latest | bcrypt password hashing |

---

## Database Schema

```mermaid
erDiagram
    COURSES {
        int id PK
        string title
        string description
        string category
        string difficulty
        float durationHours
        string instructor
        string tags
        string prerequisites
    }
    LEARNING_PATHS {
        int id PK
        string title
        string description
        string courseIds
        float totalHours
        string difficulty
    }
    KNOWLEDGE_BASE {
        int id PK
        string title
        string content
        string category
        string source
    }
    USERS {
        int id PK
        string username
        string passwordHash
        string email
        string role
    }
    COURSE_EMBEDDINGS {
        int id PK
        int courseId FK
        string content
        float embedding
    }
    KB_EMBEDDINGS {
        int id PK
        int kbId FK
        int chunkIndex
        string content
        float embedding
    }
    FILE_EMBEDDINGS {
        int id PK
        string filePath
        int chunkIndex
        string content
        float embedding
    }
    COURSE_NODES {
        int id PK
        int courseId FK
        string title
        string description
    }
    COURSE_EDGES {
        int id PK
        int fromNode FK
        int toNode FK
        string relation
        float weight
    }
    INGESTION_RUNS {
        int id PK
        string source
        string status
        int records
        string endedAt
    }

    COURSES ||--o{ COURSE_EMBEDDINGS : embeds
    KNOWLEDGE_BASE ||--o{ KB_EMBEDDINGS : embeds
    COURSE_NODES ||--o{ COURSE_EDGES : from
    COURSE_NODES ||--o{ COURSE_EDGES : to
    COURSES ||--|| COURSE_NODES : represents
```

---

## MCP Tools Exposed

The MCP server exposes 6 tools, all callable via JSON-RPC 2.0 over SSE:

| Tool | Description |
|------|-------------|
| `search_course` | Keyword search on courses (`pg_trgm` ILIKE + tags) |
| `search_learning_path` | Keyword search on learning paths |
| `search_db_kb` | Keyword search on knowledge base articles |
| `search_file_kb` | Full-text scan of files in `/data` directory |
| `search_rag` | Semantic vector search (embed → cosine → GPT synthesis) |
| `search_graph_rag` | Graph-augmented RAG (embed → seed nodes → recursive CTE traversal → GPT synthesis) |

---

## Security Model

```mermaid
graph LR
    U[User] -->|"username + password"| AS[Auth Server]
    AS -->|"bcrypt compare"| DB[(DB)]
    AS -->|"HS256 JWT"| U
    U -->|"Authorization: Bearer JWT"| BE[Backend]
    BE -->|"jwt.ParseWithClaims"| BE
    BE -->|"internal only (Docker network)"| AG[Agent]
    AG -->|"internal only"| MCP[MCP Server]
```

- **Passwords**: bcrypt cost=10, never stored in plain text
- **Tokens**: HS256 JWT, 24-hour expiry, verified on every backend request
- **Internal services**: Agent and MCP server are not exposed to the public network — only accessible within the `csp_net` Docker bridge network
- **Frontend → Backend**: nginx proxies `/api/*` to the backend, preventing direct service exposure
