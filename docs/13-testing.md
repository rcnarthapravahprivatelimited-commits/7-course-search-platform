# Testing Guide

---

## Go Unit Tests

### Running Tests

```bash
# All tests
go test ./...

# Single package
go test ./internal/agents/...

# With coverage
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

### Test Structure

Tests live alongside their source files:

```
internal/
  agents/
    react_agent.go
    react_agent_test.go
  tools/
    search_course.go
    search_course_test.go
  auth/
    jwt.go
    jwt_test.go
```

---

## Testing the Auth Package

### JWT Sign/Verify

```go
func TestJWT(t *testing.T) {
    secret := "test-secret-min-32-characters-long"
    token, err := auth.GenerateToken(1, "alice", "student", secret, 1)
    require.NoError(t, err)

    claims, err := auth.ValidateToken(token, secret)
    require.NoError(t, err)
    assert.Equal(t, "alice", claims.Username)
    assert.Equal(t, "student", claims.Role)
}
```

### Expired Token

```go
func TestExpiredJWT(t *testing.T) {
    token, _ := auth.GenerateToken(1, "alice", "student", "secret", -1) // -1 hour = already expired
    _, err := auth.ValidateToken(token, "secret")
    assert.ErrorContains(t, err, "expired")
}
```

---

## Testing MCP Tools

MCP tools depend on a real database connection. Use test containers for integration tests.

### testcontainers-go Example

```go
import (
    "github.com/testcontainers/testcontainers-go"
    "github.com/testcontainers/testcontainers-go/modules/postgres"
)

func TestSearchCourse(t *testing.T) {
    ctx := context.Background()
    pg, err := postgres.RunContainer(ctx,
        testcontainers.WithImage("pgvector/pgvector:pg16"),
        postgres.WithDatabase("course_search"),
    )
    require.NoError(t, err)
    defer pg.Terminate(ctx)

    connStr, _ := pg.ConnectionString(ctx, "sslmode=disable")
    pool := setupTestDB(t, connStr)

    // Seed test data
    seedTestCourses(t, pool)

    // Run tool
    result, err := tools.SearchCourse(ctx, pool, "machine learning", 5)
    require.NoError(t, err)
    assert.Greater(t, len(result.Courses), 0)
}
```

### Mocking the Database (unit tests)

For pure unit tests, inject an interface:

```go
type CourseStore interface {
    SearchCourses(ctx context.Context, query string, limit int) ([]Course, error)
}

// In tests:
type mockStore struct{}
func (m *mockStore) SearchCourses(_ context.Context, q string, limit int) ([]Course, error) {
    return []Course{{ID: 1, Title: "Mock Course"}}, nil
}
```

---

## Testing the ReAct Agent

The `ReActAgent` makes real calls to both MCP and Azure OpenAI. For unit tests, inject interfaces:

```go
type ChatClient interface {
    ChatWithTools(ctx context.Context, msgs []openai.ChatCompletionMessage, tools []openai.Tool) (*openai.ChatCompletionResponse, error)
}

type MCPToolCaller interface {
    CallTool(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error)
}
```

For integration tests, use the real stack and verify:
- Agent returns a non-empty answer
- Answer references courses (not hallucinated content)
- Intent is correctly classified

---

## Testing the REST API

Use the standard `net/http/httptest` package:

```go
func TestLoginEndpoint(t *testing.T) {
    router := setupRouter(testDB, testAuthClient)
    
    body := `{"username":"student","password":"admin123"}`
    req := httptest.NewRequest("POST", "/api/auth/login", strings.NewReader(body))
    req.Header.Set("Content-Type", "application/json")
    
    w := httptest.NewRecorder()
    router.ServeHTTP(w, req)
    
    assert.Equal(t, 200, w.Code)
    
    var resp map[string]interface{}
    json.Unmarshal(w.Body.Bytes(), &resp)
    assert.NotEmpty(t, resp["token"])
}
```

---

## Frontend Tests

### Vitest + React Testing Library

```bash
cd frontend
npm test
```

### Example: Login Component

```jsx
import { render, screen, fireEvent, waitFor } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import Login from './Login'

test('shows error on failed login', async () => {
  render(<MemoryRouter><Login /></MemoryRouter>)
  
  fireEvent.change(screen.getByLabelText(/username/i), { target: { value: 'bad' } })
  fireEvent.change(screen.getByLabelText(/password/i), { target: { value: 'wrong' } })
  fireEvent.click(screen.getByRole('button', { name: /login/i }))
  
  await waitFor(() => {
    expect(screen.getByText(/invalid credentials/i)).toBeInTheDocument()
  })
})
```

### Mocking the API

```js
// vitest.config.js: enable jsdom environment
// In test file:
vi.mock('../services/api', () => ({
  authAPI: {
    login: vi.fn().mockRejectedValue({ response: { data: { error: 'invalid credentials' } } })
  }
}))
```

---

## End-to-End Tests (Manual)

### Smoke test sequence

```bash
# 1. Login
TOKEN=$(curl -s -X POST http://localhost:3000/api/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"username":"student","password":"admin123"}' | jq -r .token)
echo "Token: ${TOKEN:0:20}..."

# 2. Chat
curl -s -X POST http://localhost:3000/api/chat \
  -H "Authorization: Bearer $TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{"query":"What Python courses are available?"}' | jq .answer

# 3. Courses list
curl -s http://localhost:3000/api/courses \
  -H "Authorization: Bearer $TOKEN" | jq '.courses | length'

# 4. Learning paths
curl -s http://localhost:3000/api/learning-paths \
  -H "Authorization: Bearer $TOKEN" | jq '.paths | length'

# 5. Auth rejection
curl -s http://localhost:3000/api/courses | jq .error
# Expected: "authorization header required"
```

### Health check all services

```bash
for port in 8081 8082 8083 8180; do
  echo "Port $port: $(curl -sf http://localhost:$port/health | jq -r .status)"
done
```
