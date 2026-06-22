# Security Model

---

## Authentication

### Password Storage

Passwords are hashed with **bcrypt at cost factor 10**.

```go
// internal/auth/password.go
hash, err := bcrypt.GenerateFromPassword([]byte(password), 10)
```

| Setting | Value | Rationale |
|---------|-------|-----------|
| Algorithm | bcrypt | Adaptive; resistant to GPU brute force |
| Cost factor | 10 | ~80ms on modern hardware; OWASP minimum recommendation |
| Hash format | `$2b$10$...` | 60 characters exactly |

> **Workshop note:** Both seed accounts (`admin` and `student`) share the same password `admin123`. This is intentional for classroom convenience. Production deployments must use unique strong passwords.

### JWT Design

```go
// internal/auth/jwt.go
type Claims struct {
    UserID   int    `json:"user_id"`
    Username string `json:"username"`
    Role     string `json:"role"`
    jwt.RegisteredClaims
    // Issuer: "course-search-platform"
    // IssuedAt, ExpiresAt: auto-set
}
```

| Property | Value |
|----------|-------|
| Algorithm | HS256 (HMAC-SHA256) |
| Expiry | 24 hours (configurable via `JWT_EXPIRY_HOURS`) |
| Issuer | `course-search-platform` |
| Secret | `JWT_SECRET` env var (shared between auth-server and backend) |

**Token lifecycle:**
1. Client sends credentials → `POST /api/auth/login`
2. Auth server validates bcrypt hash → issues signed JWT
3. Client stores token in `localStorage`
4. Every subsequent API call: `Authorization: Bearer <token>` header
5. Backend verifies signature and expiry on every request (no session state)
6. On 401: frontend clears localStorage and redirects to `/login`

---

## Authorisation

Currently **role-based** at a coarse level:

| Role | Access |
|------|--------|
| `student` | Chat, Courses, Learning Paths, KB |
| `admin` | Same as student (admin-only endpoints not yet implemented) |

The `role` claim is included in the JWT and available to all backend services. Future admin endpoints can check `claims.Role == "admin"` before executing privileged operations.

---

## Transport Security

| Layer | Status | Notes |
|-------|--------|-------|
| Browser → nginx | HTTP (port 3000) | ⚠️ No TLS in workshop config |
| nginx → backend | Docker bridge (HTTP) | Internal only |
| backend → auth-server | Docker bridge (HTTP) | Internal only |
| backend → agent | Docker bridge (HTTP) | Internal only |
| Services → Azure OpenAI | HTTPS | Enforced by Azure SDK |
| Services → PostgreSQL | Unencrypted | Docker internal only |

**Production requirement:** Add TLS termination at nginx (or a load balancer in front). Use Let's Encrypt or Azure Application Gateway.

---

## CORS Configuration

The backend currently allows all origins:

```go
// cmd/backend/main.go
c.Header("Access-Control-Allow-Origin", "*")
c.Header("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
c.Header("Access-Control-Allow-Headers", "Authorization, Content-Type")
```

⚠️ **Workshop only.** For production, restrict to your domain:

```go
c.Header("Access-Control-Allow-Origin", "https://yourdomain.com")
```

---

## Input Validation

| Endpoint | Validation |
|----------|-----------|
| `POST /api/auth/login` | Checks `username` and `password` non-empty |
| `POST /api/chat` | Checks `query` non-empty |
| `GET /api/courses/:id` | Validates integer parsing |

The agent's `userQuery` is passed directly to GPT-4o. There is no content filtering applied beyond what Azure OpenAI enforces natively. GPT-4o system prompts constrain the agent to course-related tasks only.

---

## Secret Management

All secrets are loaded from the `.env` file by Docker Compose. The `.env` file is listed in `.gitignore` and should never be committed.

```
# .gitignore
.env
*.env
```

| Secret | Where used |
|--------|-----------|
| `AZURE_OPENAI_API_KEY` | All services calling Azure OpenAI |
| `JWT_SECRET` | auth-server (sign) + backend (verify) |
| `POSTGRES_PASSWORD` | All services connecting to PostgreSQL |

**Production hardening:**
- Use Docker secrets or a secrets manager (Azure Key Vault, HashiCorp Vault)
- Rotate `JWT_SECRET` periodically (invalidates all existing tokens)
- Use a managed identity for Azure OpenAI instead of API keys

---

## Production Hardening Checklist

- [ ] Add TLS to nginx (Let's Encrypt / reverse proxy)
- [ ] Restrict CORS to specific origin(s)
- [ ] Set `JWT_EXPIRY_HOURS` to 1 and implement token refresh
- [ ] Move secrets to a secrets manager
- [ ] Add rate limiting to `/api/auth/login` (prevent brute force)
- [ ] Add request size limits to prevent large payload DoS
- [ ] Enable PostgreSQL SSL mode (`sslmode=require`)
- [ ] Add structured logging with request IDs for audit trail
- [ ] Set up alerting on repeated 401s (possible credential stuffing)
- [ ] Review OWASP API Security Top 10 before going live
