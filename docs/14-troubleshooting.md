# Troubleshooting

---

## Quick Diagnostics

```bash
# Check all container states
docker compose ps

# Health check all services
for port in 8081 8082 8083 8180; do
  result=$(curl -sf http://localhost:$port/health 2>&1)
  echo "Port $port: $result"
done

# View logs for all services (last 50 lines each)
docker compose logs --tail=50

# View logs for a specific service
docker compose logs -f agent
```

---

## Common Problems

### 1. Login returns 401 "invalid credentials"

**Symptom:** `POST /api/auth/login` returns 401 even with correct password.

**Cause A: PostgreSQL volume initialised before users were seeded**

Check if users exist:
```bash
docker compose exec postgres psql -U postgres course_search \
  -c "SELECT id, username, role, length(password_hash) FROM users;"
```
Expected: 2 rows with `length(password_hash) = 60`.

Fix — insert users directly:
```bash
docker compose exec postgres psql -U postgres course_search -c "
INSERT INTO users (username, password_hash, role) VALUES
('admin',   '\$2b\$10\$d1X1IAADxA45dTfwIaeFOeJWl8HQWhvkR76S4LxVWOMdvwKipMpR2', 'admin'),
('student', '\$2b\$10\$d1X1IAADxA45dTfwIaeFOeJWl8HQWhvkR76S4LxVWOMdvwKipMpR2', 'student')
ON CONFLICT (username) DO NOTHING;"
```

**Cause B: Truncated bcrypt hash in schema (59 chars instead of 60)**

If `length(password_hash) = 59`, the hash is truncated. Update it:
```bash
docker compose exec postgres psql -U postgres course_search -c "
UPDATE users SET password_hash = '\$2b\$10\$d1X1IAADxA45dTfwIaeFOeJWl8HQWhvkR76S4LxVWOMdvwKipMpR2'
WHERE username IN ('admin','student');"
```

---

### 2. Ingestion exits with code 137 (OOM kill)

**Symptom:** `docker compose ps` shows ingestion as `Exited (137)`.

**Cause:** Docker killed the process due to memory pressure, OR `stop_grace_period` was too short (default 10s) causing the Azure OpenAI HTTP call to be killed mid-flight.

**Fix A: Check docker-compose.yml has these settings:**
```yaml
ingestion:
  stop_grace_period: 5m
  deploy:
    resources:
      limits:
        memory: 512M
```

**Fix B: The ingestion service should NOT be a dependency of mcp-server:**
```yaml
mcp-server:
  depends_on:
    postgres:
      condition: service_healthy
    # ingestion should NOT be listed here
```

**Fix C: Reduce batch size to lower peak memory:**
```bash
docker compose run --rm -e EMBEDDING_BATCH_SIZE=5 ingestion
```

---

### 3. MCP server not ready / agent keeps retrying

**Symptom:** Agent logs show `"create mcp client: dial tcp: connection refused"`.

**Cause A: MCP server still starting up**

The agent retries on startup. Wait 10–20 seconds after `docker compose up`.

Check MCP health (sidecar on port 8180):
```bash
curl http://localhost:8180/health
```

**Cause B: MCP server crashed**

```bash
docker compose logs mcp-server
```

Common causes: missing `AZURE_OPENAI_ENDPOINT`, database not yet ready.

---

### 4. Chat returns empty or generic answer

**Symptom:** Chat responds with "I don't have information about that" or similar.

**Cause A: Ingestion hasn't completed yet**

Check if embedding tables are populated:
```bash
docker compose exec postgres psql -U postgres course_search \
  -c "SELECT 'course_embeddings' as t, COUNT(*) FROM course_embeddings
      UNION ALL SELECT 'kb_embeddings', COUNT(*) FROM kb_embeddings
      UNION ALL SELECT 'file_embeddings', COUNT(*) FROM file_embeddings;"
```

Wait for ingestion to finish, or re-run: `make ingest`

**Cause B: Azure OpenAI deployment name mismatch**

Verify your deployment names match what's in `.env` / `docker-compose.yml`:
```bash
curl -s http://localhost:3000/api/chat \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"query":"test"}' | jq .
```

If you see `model not found` in the agent logs, check `AZURE_OPENAI_CHAT_DEPLOYMENT`.

---

### 5. JWT expired mid-session

**Symptom:** API calls start returning 401 after ~24 hours. Frontend redirects to login.

**Cause:** JWT default expiry is 24 hours.

**Fix:** Log in again. Token is refreshed on each login.

To increase expiry for long workshops:
```yaml
# docker-compose.yml
auth-server:
  environment:
    - JWT_EXPIRY_HOURS=72
```

Then restart: `docker compose restart auth-server`

---

### 6. PostgreSQL fails to start / init scripts not running

**Symptom:** `docker compose ps` shows postgres unhealthy or restarting.

**Cause A: Volume already initialised (init scripts only run once)**

If you added tables/data to `init-db/` but the volume already exists, the new scripts won't run.

Fix:
```bash
docker compose down -v   # WARNING: destroys all data
docker compose up
```

**Cause B: SQL syntax error in init scripts**

```bash
docker compose logs postgres | grep ERROR
```

---

### 7. Frontend shows blank page or 404

**Symptom:** `http://localhost:3000` shows blank page or 404.

**Cause A: nginx container not running**

```bash
docker compose ps frontend
docker compose logs frontend
```

**Cause B: React build failed**

```bash
docker compose logs --no-color frontend | grep -i error
```

Rebuild:
```bash
docker compose up --build frontend
```

---

### 8. `go mod tidy` fails with network error

**Symptom:** `go: cannot find module...` during Docker build.

**Fix:** Run tidy locally first and commit the updated `go.sum`:
```bash
go mod tidy
git add go.mod go.sum
git commit -m "chore: update go.sum"
```

---

## Debug Tips

### Inspect a running container

```bash
docker compose exec backend sh
# Inside container:
wget -O- http://localhost:8083/health
```

### Check PostgreSQL directly

```bash
docker compose exec postgres psql -U postgres course_search
\dt          # list tables
\d courses   # describe table
```

### Watch agent reasoning in real time

```bash
docker compose logs -f agent
```

The agent logs each ReAct iteration with tool name and result summary.

### Force-rebuild a service without cache

```bash
docker compose build --no-cache agent
docker compose up -d agent
```
