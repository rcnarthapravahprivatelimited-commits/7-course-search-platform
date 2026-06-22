# Deployment Guide

---

## Docker Compose (Workshop / Local)

### Services and Ports

| Service | Internal Port | Exposed Port | Health Check |
|---------|--------------|--------------|-------------|
| postgres | 5432 | — (internal) | `pg_isready` |
| auth-server | 8081 | — (internal) | `GET /health` |
| mcp-server | 8080 | — (internal) | `GET :8180/health` |
| agent | 8082 | — (internal) | `GET /health` |
| backend | 8083 | — (internal) | `GET /health` |
| frontend (nginx) | 80 | **3000:80** | HTTP 200 |
| ingestion | — | — | one-shot job |

Only the frontend is externally accessible: **http://localhost:3000**

### Resource Limits

```yaml
ingestion:
  deploy:
    resources:
      limits:
        memory: 512M
```

No limits are set on other services for workshop use. For production, add limits to all services.

### Data Volume

```yaml
volumes:
  postgres_data:  # named volume, persists across restarts
```

Data directory is bind-mounted into mcp-server and ingestion:
```yaml
volumes:
  - ./data:/data:ro  # read-only in mcp-server, read-write in ingestion
```

---

## Build & Start Commands

```bash
# Full start (build + run)
make up

# Start detached
make up-d

# View logs
make logs

# Logs for one service
make logs-agent

# Rebuild one service only
make restart-agent

# Run ingestion manually
make ingest

# Stop all
make down

# Stop and destroy DB volume
make down-clean
```

---

## Image Strategy

All 5 Go services follow the same multi-stage Dockerfile pattern:

```dockerfile
FROM golang:1.23-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -o /service ./cmd/<service-name>

FROM alpine:3.19
COPY --from=builder /service /service
ENTRYPOINT ["/service"]
```

Benefits:
- Final image is ~15MB (no Go toolchain)
- Layer caching: `go mod download` only re-runs when `go.mod`/`go.sum` change

---

## Production Considerations

### Kubernetes Migration

The Docker Compose topology maps cleanly to Kubernetes:

| Docker Compose | Kubernetes |
|----------------|-----------|
| Service | Deployment + Service |
| Named volume | PersistentVolumeClaim |
| `.env` | Secret |
| `depends_on: healthy` | readinessProbe + init containers |
| `deploy.resources.limits` | resources.limits |

**Key K8s notes:**
- Ingestion should be a `Job` (not a `Deployment`)
- PostgreSQL should use a StatefulSet with a proper StorageClass
- Use a Kubernetes `Secret` for `AZURE_OPENAI_API_KEY` and `JWT_SECRET`
- Add `readinessProbe` to all services pointing at their `/health` endpoints

### Database

For production, replace the Docker PostgreSQL with a managed service:
- Azure Database for PostgreSQL Flexible Server
- Ensure pgvector extension is enabled (Azure supports it)
- Enable SSL: set `POSTGRES_SSL=require` in config

### Azure OpenAI

- Use Managed Identity instead of API keys where possible
- Set up throughput (TPM) limits on your Azure OpenAI deployment to avoid unexpected costs
- Monitor token usage via Azure Monitor

### Observability

Currently the services log to stdout only. For production:

1. **Structured logging** — switch from `log.Printf` to `slog` (Go 1.21+) with JSON output
2. **Distributed tracing** — add OpenTelemetry with Azure Monitor exporter
3. **Metrics** — expose Prometheus metrics; scrape with Azure Managed Prometheus
4. **Log aggregation** — Azure Log Analytics or Grafana Loki

### Connection Pooling

PostgreSQL connections are managed by `pgxpool` with default settings:
- Max connections: 10 (pgxpool default)
- Min connections: 0

For high load, tune:
```go
config.MaxConns = 25
config.MinConns = 5
config.MaxConnLifetime = 30 * time.Minute
```

### Horizontal Scaling

Stateless services (backend, agent, auth-server, mcp-server) can be scaled horizontally.  
All state is in PostgreSQL. JWT tokens are stateless (no server-side session).

```yaml
deploy:
  replicas: 3
```

Load balance with a Layer-7 proxy (nginx, Traefik, or Azure Application Gateway).
