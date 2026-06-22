# API Reference

All endpoints are served by the **Backend** service on port **8083**, proxied through nginx at `/api/*`.

Base URL (Docker): `http://localhost:3000/api`  
Base URL (direct): `http://localhost:8083/api`

---

## Authentication

### POST `/api/auth/login`

Issues a JWT for valid credentials. This is the only public endpoint — no token required.

**Request**
```json
{ "username": "student", "password": "admin123" }
```

**Response 200**
```json
{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "username": "student",
  "role": "student",
  "expires_in": 86400
}
```

**Response 400** — missing fields
```json
{ "error": "username and password required" }
```

**Response 401** — wrong credentials
```json
{ "error": "invalid credentials" }
```

**Response 502** — auth-server unreachable
```json
{ "error": "auth service unavailable" }
```

---

## Protected Endpoints

All endpoints below require `Authorization: Bearer <token>` header.  
The backend verifies the JWT signature and expiry on every request.  
**401** is returned for missing, invalid, or expired tokens.

---

### POST `/api/chat`

Sends a query to the AI agent and returns a natural language answer.

**Request**
```json
{ "query": "What Python courses are available for beginners?" }
```

**Response 200**
```json
{
  "answer": "Here are the Python courses available for beginners...",
  "intent": "course_search"
}
```

`intent` values: `course_search` | `learning_path`

**Response 400**
```json
{ "error": "query is required" }
```

**Response 500** — agent unreachable or processing failed
```json
{ "error": "agent unavailable" }
```

**curl example**
```bash
TOKEN=$(curl -s -X POST http://localhost:3000/api/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"username":"student","password":"admin123"}' | jq -r .token)

curl -X POST http://localhost:3000/api/chat \
  -H "Authorization: Bearer $TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{"query":"What courses cover RAG?"}'
```

---

### GET `/api/courses`

Returns up to 50 courses from the catalogue.

**Response 200**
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
      "prerequisites": []
    }
  ]
}
```

---

### GET `/api/courses/:id`

Returns a single course by integer ID.

**Response 200** — course object (same schema as above)

**Response 400**
```json
{ "error": "invalid id" }
```

**Response 404**
```json
{ "error": "course not found" }
```

---

### GET `/api/learning-paths`

Returns all learning paths.

**Response 200**
```json
{
  "paths": [
    {
      "id": 1,
      "title": "AI Engineer Roadmap",
      "description": "...",
      "course_ids": [1, 3, 7, 12],
      "total_hours": 42.0,
      "difficulty": "intermediate"
    }
  ]
}
```

---

### GET `/api/kb`

Returns all knowledge base articles.

**Response 200**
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
  ]
}
```

---

## Agent Internal API

The Agent service (**:8082**) is an internal service not exposed outside the Docker network. The backend proxies `/api/chat` to it. Documented here for development/debugging.

### GET `http://localhost:8082/health`

```json
{ "status": "ok", "service": "agent" }
```

### POST `http://localhost:8082/chat`

```json
// Request
{ "query": "...", "user_id": 1, "username": "student" }

// Response
{ "answer": "...", "intent": "course_search" }
```

---

## Auth Server Internal API

The Auth Server (**:8081**) is also internal. The backend proxies login to it, and can call verify for token introspection.

### POST `http://localhost:8081/auth/login`

Same request/response as `/api/auth/login` above.

### POST `http://localhost:8081/auth/verify`

```json
// Request
{ "token": "eyJ..." }

// Response 200
{ "valid": true, "user_id": 1, "username": "student", "role": "student" }

// Response 401
{ "valid": false, "error": "invalid token: ..." }
```

---

## Error Codes Summary

| Code | Meaning | Typical cause |
|------|---------|---------------|
| 400 | Bad Request | Missing required fields |
| 401 | Unauthorized | Missing/invalid/expired JWT, wrong password |
| 404 | Not Found | Course ID doesn't exist |
| 500 | Internal Server Error | Agent/DB error |
| 502 | Bad Gateway | Auth service or agent unreachable |
