# Configuration Reference

All configuration is injected via environment variables. No config files are parsed at runtime.  
Source: `internal/config/config.go`

---

## Required Variables

These **must** be set in `docker-compose.yml` or your host environment, or the services will fail to start.

| Variable | Service(s) | Description |
|----------|-----------|-------------|
| `AZURE_OPENAI_ENDPOINT` | ingestion, mcp-server, agent | Azure OpenAI endpoint URL. E.g. `https://lcp-llm-non-prod.openai.azure.com/` |
| `AZURE_OPENAI_API_KEY` | ingestion, mcp-server, agent | Azure OpenAI API key |
| `JWT_SECRET` | auth-server, backend | HS256 signing key. Must be identical across both services. |

> The values for these are read from the **`.env` file** at the root of the project. Docker Compose loads `.env` automatically.

### `.env` example
```bash
AZURE_OPENAI_ENDPOINT=https://lcp-llm-non-prod.openai.azure.com/
AZURE_OPENAI_API_KEY=<your-api-key>
JWT_SECRET=<random-secret-minimum-32-chars>
```

---

## Full Environment Variable Reference

### Azure OpenAI

| Variable | Default | Description |
|----------|---------|-------------|
| `AZURE_OPENAI_ENDPOINT` | `""` (**required**) | Service endpoint URL |
| `AZURE_OPENAI_API_KEY` | `""` (**required**) | API key |
| `AZURE_OPENAI_API_VERSION` | `2025-01-01-preview` | API version |
| `AZURE_OPENAI_CHAT_DEPLOYMENT` | `""` | Deployment name for chat (GPT-4o). E.g. `llm-non-prod-gpt-4o` |
| `AZURE_OPENAI_EMBEDDING_DEPLOYMENT` | `""` | Deployment name for embeddings. E.g. `text-embedding-3-large` |

### PostgreSQL

| Variable | Default | Description |
|----------|---------|-------------|
| `POSTGRES_HOST` | `localhost` | Hostname. Use `postgres` inside Docker network. |
| `POSTGRES_PORT` | `5432` | Port number |
| `POSTGRES_DB` | `course_search` | Database name |
| `POSTGRES_USER` | `postgres` | Username |
| `POSTGRES_PASSWORD` | `postgres123` | Password |

### Auth & JWT

| Variable | Default | Description |
|----------|---------|-------------|
| `JWT_SECRET` | `""` (**required**) | HMAC-SHA256 signing key |
| `JWT_EXPIRY_HOURS` | `24` | Token lifetime in hours |
| `AUTH_SERVER_URL` | `http://auth-server:8081` | Auth server base URL (used by backend proxy) |

### Service Ports

| Variable | Default | Service |
|----------|---------|---------|
| `AUTH_SERVER_PORT` | `8081` | auth-server listen port |
| `MCP_SERVER_PORT` | `8080` | mcp-server SSE port (health: MCPServerPort+100 = 8180) |
| `AGENT_PORT` | `8082` | agent listen port |
| `BACKEND_PORT` | `8083` | backend listen port |

### Service Discovery (agent → mcp, backend → agent/auth)

| Variable | Default | Description |
|----------|---------|-------------|
| `MCP_SERVER_URL` | `http://localhost:8080` | Agent connects to MCP SSE here |
| `AGENT_URL` | `http://localhost:8082` | Backend proxies chat requests here |

> Inside Docker: use service names. E.g. `MCP_SERVER_URL=http://mcp-server:8080`

### Ingestion Pipeline

| Variable | Default | Description |
|----------|---------|-------------|
| `DATA_DIR` | `./data` | Path scanned for `.md`/`.txt` files |
| `CHUNK_SIZE` | `2048` | Max characters per embedding chunk |
| `CHUNK_OVERLAP` | `200` | Overlap between consecutive chunks |
| `EMBEDDING_BATCH_SIZE` | `10` | Texts per Azure OpenAI embedding request |

---

## Tuning Guidance

### `CHUNK_SIZE` and `CHUNK_OVERLAP`

These control how files are split before embedding.

| Setting | Effect |
|---------|--------|
| Smaller `CHUNK_SIZE` (e.g. 512) | More precise retrieval, more DB rows, higher ingestion cost |
| Larger `CHUNK_SIZE` (e.g. 4096) | Broader context per chunk, less precision |
| `CHUNK_OVERLAP = 0` | Clean boundaries, may split sentences mid-thought |
| `CHUNK_OVERLAP` ~10% of `CHUNK_SIZE` | Recommended: preserves context at boundaries |

Current defaults (2048/200) are well-suited for workshop markdown files averaging 2–5KB.

### `EMBEDDING_BATCH_SIZE`

Azure OpenAI accepts up to 2048 strings per embedding request (with `text-embedding-3-large`).  
Default of 10 is conservative for safety. Increase to 50–100 for faster ingestion of large datasets.

```bash
EMBEDDING_BATCH_SIZE=50
```

### `JWT_EXPIRY_HOURS`

24 hours is standard for development. For production, consider:
- Short-lived access tokens (1h) + refresh token flow
- Or reduce to 8h (one working day)

---

## docker-compose.yml service environment blocks

```yaml
# auth-server
environment:
  - POSTGRES_HOST=postgres
  - JWT_SECRET=${JWT_SECRET}
  - JWT_EXPIRY_HOURS=24

# mcp-server
environment:
  - POSTGRES_HOST=postgres
  - AZURE_OPENAI_ENDPOINT=${AZURE_OPENAI_ENDPOINT}
  - AZURE_OPENAI_API_KEY=${AZURE_OPENAI_API_KEY}
  - AZURE_OPENAI_CHAT_DEPLOYMENT=llm-non-prod-gpt-4o
  - AZURE_OPENAI_EMBEDDING_DEPLOYMENT=text-embedding-3-large

# agent
environment:
  - MCP_SERVER_URL=http://mcp-server:8080
  - AZURE_OPENAI_ENDPOINT=${AZURE_OPENAI_ENDPOINT}
  - AZURE_OPENAI_API_KEY=${AZURE_OPENAI_API_KEY}
  - AZURE_OPENAI_CHAT_DEPLOYMENT=llm-non-prod-gpt-4o

# backend
environment:
  - POSTGRES_HOST=postgres
  - JWT_SECRET=${JWT_SECRET}
  - AUTH_SERVER_URL=http://auth-server:8081
  - AGENT_URL=http://agent:8082

# ingestion
environment:
  - POSTGRES_HOST=postgres
  - AZURE_OPENAI_ENDPOINT=${AZURE_OPENAI_ENDPOINT}
  - AZURE_OPENAI_API_KEY=${AZURE_OPENAI_API_KEY}
  - AZURE_OPENAI_EMBEDDING_DEPLOYMENT=text-embedding-3-large
  - DATA_DIR=/data
  - CHUNK_SIZE=2048
  - CHUNK_OVERLAP=200
  - EMBEDDING_BATCH_SIZE=10
```
