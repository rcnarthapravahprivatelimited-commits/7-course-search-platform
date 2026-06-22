# Developer Workflow

---

## Day-to-Day Commands

```bash
# Start everything
make up-d

# Watch all logs
make logs

# Watch one service
make logs-agent

# Rebuild and restart one service after code changes
make restart-agent
make restart-mcp-server
make restart-backend
make restart-auth-server
make restart-frontend

# Run ingestion manually
make ingest

# Stop everything (keeps DB data)
make down

# Stop and reset DB
make down-clean
```

---

## Modifying Agent System Prompts

1. Edit the prompt constant in:
   - `internal/agents/course_agent.go` (CourseAgent)
   - `internal/agents/learning_path_agent.go` (LearningPathAgent)

2. Rebuild and restart the agent:
   ```bash
   make restart-agent
   ```

3. Test via curl:
   ```bash
   TOKEN=$(curl -s -X POST http://localhost:3000/api/auth/login \
     -H 'Content-Type: application/json' \
     -d '{"username":"student","password":"admin123"}' | jq -r .token)
   
   curl -X POST http://localhost:3000/api/chat \
     -H "Authorization: Bearer $TOKEN" \
     -H 'Content-Type: application/json' \
     -d '{"query":"What courses should I take to learn RAG?"}'
   ```

No database migration needed for prompt changes.

---

## Adding a New MCP Tool

1. **Create the tool handler** in `internal/tools/search_<name>.go`:

   ```go
   package tools

   import (
       "context"
       "github.com/mark3labs/mcp-go/mcp"
       "github.com/mark3labs/mcp-go/server"
   )

   func RegisterSearchMyTool(s *server.MCPServer, db *pgxpool.Pool) {
       tool := mcp.NewTool("search_my_tool",
           mcp.WithDescription("What this tool does"),
           mcp.WithString("query",
               mcp.Required(),
               mcp.Description("What to search for"),
           ),
           mcp.WithNumber("limit",
               mcp.Description("Max results"),
               mcp.DefaultNumber(5),
           ),
       )

       s.AddTool(tool, func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
           query := req.Params.Arguments["query"].(string)
           // ... query logic ...
           result := map[string]interface{}{"items": items, "count": len(items)}
           json, _ := json.Marshal(result)
           return mcp.NewToolResultText(string(json)), nil
       })
   }
   ```

2. **Register it** in `cmd/mcp-server/main.go`:

   ```go
   tools.RegisterSearchMyTool(s, pool)
   ```

3. **Rebuild MCP server:**
   ```bash
   make restart-mcp-server
   ```

4. **Agent auto-discovers** the new tool on next restart:
   ```bash
   make restart-agent
   ```
   Check agent logs for: `"[CourseAgent] discovered N MCP tools"` — N should increase by 1.

---

## Adding Intent Detection

1. Edit `detectIntent()` in `internal/agents/orchestrator.go`:

   ```go
   const IntentMyNew = "my_new_intent"

   func detectIntent(query string) string {
       lower := strings.ToLower(query)
       
       // ... existing checks ...

       // Add before the default return:
       myKeywords := []string{"compare", "versus", "which is better"}
       for _, kw := range myKeywords {
           if strings.Contains(lower, kw) {
               return IntentMyNew
           }
       }

       return IntentCourseSearch
   }
   ```

2. Handle the new intent in `Chat()`:

   ```go
   case IntentMyNew:
       agent := NewReActAgent("ComparisonAgent", comparisonSystemPrompt, ...)
       answer, err = agent.Run(ctx, query)
   ```

3. Rebuild: `make restart-agent`

---

## Changing the Chunking Strategy

Edit `internal/ingestion/chunker.go`, then re-run ingestion:

```bash
# Environment override — no code change needed for size/overlap
docker compose run --rm \
  -e CHUNK_SIZE=512 \
  -e CHUNK_OVERLAP=50 \
  ingestion
```

For a different chunking strategy (sentence splitting, semantic chunking), replace the `ChunkText` function implementation.

---

## Hot Reload for Go Services

Go doesn't support hot reload natively, but you can use `air` for development:

```bash
go install github.com/air-verse/air@latest
air -c .air.toml
```

Example `.air.toml`:
```toml
root = "."
[build]
  cmd = "go build -o ./bin/agent ./cmd/agent"
  bin = "./bin/agent"
  include_ext = ["go"]
  exclude_dir = ["vendor", "frontend"]
```

For Docker-based development, `make restart-<service>` is usually fast enough (~5s rebuild with layer caching).

---

## Updating Dependencies

```bash
# Check for outdated modules
go list -u -m all

# Update a specific module
go get github.com/mark3labs/mcp-go@latest

# Update all
go get -u ./...

# Tidy and commit
go mod tidy
git add go.mod go.sum
git commit -m "chore: update dependencies"
```

---

## Useful One-Liners

```bash
# Count embedding rows
docker compose exec postgres psql -U postgres course_search \
  -c "SELECT schemaname, relname, n_live_tup FROM pg_stat_user_tables ORDER BY relname;"

# Test MCP SSE connection
curl -N http://localhost:8080/sse

# Verify JWT (decode — not verify signature)
echo $TOKEN | cut -d. -f2 | base64 -d 2>/dev/null | jq .

# Watch resource usage
docker stats

# Remove all stopped containers and dangling images
docker system prune
```
