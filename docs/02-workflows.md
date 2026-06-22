# Workflow Diagrams

Three key workflows: Authentication, Chat/ReAct loop, and Docker startup sequence.

---

## 1. Authentication Workflow

```mermaid
sequenceDiagram
    actor U as User
    participant FE as React SPA
    participant BE as Backend :8083
    participant AS as Auth Server :8081
    participant DB as PostgreSQL

    Note over U,FE: Login
    U->>FE: username + password → Sign In
    FE->>BE: POST /api/auth/login { username, password }
    BE->>AS: POST /auth/login { username, password }
    AS->>DB: SELECT id, username, password_hash, role
    DB-->>AS: user record

    AS->>AS: bcrypt.CompareHashAndPassword()

    alt valid credentials
        AS->>AS: jwt.Sign(claims, HS256, secret, 24h)
        AS-->>BE: { token, username, role, expires_in }
        BE-->>FE: { token, username, role }
        FE->>FE: localStorage.setItem("token", ...)
        FE-->>U: Redirect → Chat page
    else invalid credentials
        AS-->>BE: 401 { error: "invalid credentials" }
        BE-->>FE: 401
        FE-->>U: Show error alert
    end

    Note over U,DB: Protected Request (POST /api/chat)
    U->>FE: Submit chat query
    FE->>BE: POST /api/chat + Authorization: Bearer eyJ...
    BE->>BE: jwt.ParseWithClaims() — verify sig + expiry

    alt token valid
        BE->>BE: extract user claims → forward to Agent
    else expired / invalid
        BE-->>FE: 401 Unauthorized
        FE->>FE: localStorage.clear() → /login
    end
```

**Key points:**
- Passwords hashed with bcrypt (cost 12) — never stored in plain text
- JWT: HS256 algorithm, 24-hour expiry, shared secret between auth-server and backend
- Token stored in `localStorage`; axios interceptor attaches it automatically
- 401 response → automatic redirect to login page

---

## 2. Chat / ReAct Agent Workflow

```mermaid
flowchart TD
    A([User types query in Chat UI]) --> B[React sends POST /api/chat + Bearer JWT]
    B --> C{JWT valid?}
    C -->|No| D[401 → Redirect /login]
    C -->|Yes| E[Backend → POST /chat to Agent :8082]

    E --> F[Orchestrator: detectIntent]
    F -->|roadmap / path / career path| G[Learning Path Agent]
    F -->|all other queries| H[Course Agent]

    G & H --> I["messages[] = [system_prompt, user_msg]"]
    I --> J{ReAct Loop\niteration ≤ 8}

    J --> K["GPT-4o ChatCompletion\n+ 6 tool definitions"]
    K --> L{finish_reason?}
    L -->|stop — no tool calls| M["✅ Final Answer extracted"]
    L -->|tool_calls| N[Dispatch each tool call]

    N --> O{Tool selected by GPT}
    O -->|search_course| P1["SQL: pg_trgm ILIKE + tags"]
    O -->|search_learning_path| P2["SQL: pg_trgm ILIKE"]
    O -->|search_db_kb| P3["SQL: pg_trgm ILIKE"]
    O -->|search_file_kb| P4["WalkDir /data\ncount term matches\nreturn excerpt"]
    O -->|search_rag| P5["1. Embed query\n2. pgvector cosine search\n3. GPT synthesis"]
    O -->|search_graph_rag| P6["1. Embed query\n2. Seed courses\n3. Recursive CTE\n4. GPT synthesis"]

    P1 & P2 & P3 & P4 & P5 & P6 --> Q["Tool result JSON appended\nas 'tool' role message"]
    Q --> J

    M --> R["{ answer, intent } → Backend"]
    R --> S["Backend returns JSON to React"]
    S --> T(["ReactMarkdown renders answer"])
```

**ReAct Loop Details:**
| Iteration | Action |
|-----------|--------|
| 1 | GPT reasons about what tool to call |
| 2–7 | Tool called → result appended → GPT reasons again |
| 8 (max) | If not resolved, returns "max iterations" message |

---

## 3. Docker Compose Startup Sequence

```mermaid
sequenceDiagram
    participant DC as docker compose
    participant PG as postgres
    participant ING as ingestion
    participant AS as auth-server
    participant MCP as mcp-server
    participant AG as agent
    participant BE as backend
    participant FE as frontend

    DC->>PG: start container
    PG->>PG: init scripts 01_schema.sql + 02_seed_data.sql
    PG-->>DC: pg_isready ✅ (healthcheck passes)

    par parallel
        DC->>ING: start (depends: postgres healthy)
        DC->>AS: start (depends: postgres healthy)
    end

    ING->>PG: embed 20 courses + 10 KB + files
    ING-->>DC: exit 0 ✅ (service_completed_successfully)

    AS-->>DC: GET /health → 200 ✅

    DC->>MCP: start (depends: ingestion completed)
    MCP-->>DC: GET /health → 200 ✅

    DC->>AG: start (depends: mcp-server healthy)
    AG->>MCP: SSE connect → initialize → tools/list
    MCP-->>AG: 6 tools registered
    AG-->>DC: GET /health → 200 ✅

    DC->>BE: start (depends: postgres + agent + auth-server healthy)
    BE-->>DC: GET /health → 200 ✅

    DC->>FE: start (depends: backend healthy)
    FE-->>DC: nginx ready ✅

    Note over DC,FE: 🚀 http://localhost:3000 is live
```

**Health check summary:**

| Service | Health check command | Interval |
|---------|---------------------|---------|
| postgres | `pg_isready -U postgres -d course_search` | 10s |
| auth-server | `wget -qO- http://localhost:8081/health` | 15s |
| mcp-server | `wget -qO- http://localhost:8080/health` | 15s |
| agent | `wget -qO- http://localhost:8082/health` | 15s |
| backend | `wget -qO- http://localhost:8083/health` | 15s |
