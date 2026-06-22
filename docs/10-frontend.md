# Frontend Architecture

React 18 SPA built with Vite, served by nginx in Docker.  
Source: `frontend/src/`

---

## Component Tree

```
App.jsx  (AuthContext provider + BrowserRouter)
│
├── /login ──────────────────────────── Login.jsx
│
└── /* (PrivateRoute — requires token)
       │
       ├── Navbar.jsx  (top nav: links + logout)
       │
       └── <main>
             ├── /         ──────────── Chat.jsx
             ├── /courses  ──────────── Courses.jsx
             └── /paths    ──────────── LearningPaths.jsx
```

---

## State Management

### Auth State (`App.jsx`)

State is held in `App` component and shared via `AuthContext`.

```jsx
export const AuthContext = createContext(null)
export function useAuth() { return useContext(AuthContext) }
```

**Context shape:**
| Property | Type | Description |
|----------|------|-------------|
| `token` | string \| null | JWT from localStorage |
| `user` | `{username, role}` \| null | Parsed user object |
| `login(token, user)` | function | Sets state + localStorage |
| `logout()` | function | Clears state + localStorage |

**Persistence:** Both `token` and `user` are initialised from `localStorage` on first render:
```js
const [token, setToken] = useState(() => localStorage.getItem('token'))
const [user, setUser] = useState(() => {
  const u = localStorage.getItem('user')
  return u ? JSON.parse(u) : null
})
```

### Route Protection

`PrivateRoute` wraps all authenticated routes:
```jsx
function PrivateRoute({ children }) {
  const { token } = useAuth()
  return token ? children : <Navigate to="/login" replace />
}
```

Unauthenticated visits to any route (including `/`) redirect to `/login`. After login, the user is sent to `/` (Chat page).

---

## Component Details

### `Login.jsx`

- Form with `username` and `password` fields
- Calls `authAPI.login(username, password)` (plain axios, no interceptor)
- On success: calls `auth.login(token, {username, role})` then `navigate('/')`
- On failure: displays error message from response body

### `Chat.jsx`

- Input field + submit button
- Maintains a local `messages` array (not persisted between page refreshes)
- Calls `chatAPI.send(query)` → displays `response.data.answer`
- Shows `intent` badge (`course_search` / `learning_path`)
- Loading spinner while waiting for agent response

### `Courses.jsx`

- On mount: calls `coursesAPI.list()` → displays course cards
- Each card shows: title, difficulty badge, duration, instructor, category, tags
- Click a card: calls `coursesAPI.get(id)` → shows expanded detail panel
- Tags rendered as chips

### `LearningPaths.jsx`

- On mount: calls `pathsAPI.list()`
- Shows path cards with: title, description, difficulty, total_hours, number of courses
- Expandable course list within each path

### `Navbar.jsx`

- Links: **Chat** (`/`), **Courses** (`/courses`), **Learning Paths** (`/paths`)
- Shows logged-in `username` and `role`
- Logout button → calls `auth.logout()` → redirect to `/login`

---

## API Integration (`frontend/src/services/api.js`)

### Axios Instance

```js
const api = axios.create({ baseURL: '/api' })
```

All API calls use relative paths — no hardcoded hostname. nginx handles routing.

### Request Interceptor (attach JWT)

```js
api.interceptors.request.use((config) => {
  const token = localStorage.getItem('token')
  if (token) {
    config.headers.Authorization = `Bearer ${token}`
  }
  return config
})
```

### Response Interceptor (handle 401)

```js
api.interceptors.response.use(
  (res) => res,
  (err) => {
    if (err.response?.status === 401) {
      localStorage.removeItem('token')
      localStorage.removeItem('user')
      window.location.href = '/login'
    }
    return Promise.reject(err)
  }
)
```

On any 401 response (expired or invalid token), the user is immediately redirected to `/login` and local storage is cleared.

> **Note:** `authAPI.login()` uses plain `axios` (not the intercepted instance) to avoid a redirect loop on failed login.

### API methods

| Export | Method | Endpoint | Notes |
|--------|--------|----------|-------|
| `authAPI.login(u, p)` | POST | `/api/auth/login` | Unintercepted |
| `chatAPI.send(query)` | POST | `/api/chat` | Adds user from interceptor |
| `coursesAPI.list()` | GET | `/api/courses` | |
| `coursesAPI.get(id)` | GET | `/api/courses/:id` | |
| `pathsAPI.list()` | GET | `/api/learning-paths` | |
| `kbAPI.list()` | GET | `/api/kb` | Not yet shown in UI |

---

## nginx Configuration

Source: `frontend/nginx.conf`

```nginx
location /api/ {
    proxy_pass http://backend:8083;
    proxy_set_header Host $host;
    proxy_set_header X-Real-IP $remote_addr;
}

location / {
    root /usr/share/nginx/html;
    try_files $uri $uri/ /index.html;   # SPA fallback
}
```

All `/api/*` traffic is proxied to the backend service. Everything else serves the React bundle, with SPA fallback for client-side routing.

---

## Development

### Hot reload (local dev)

```bash
cd frontend
npm install
npm run dev          # Vite dev server on http://localhost:5173
```

Vite's `vite.config.js` proxies `/api` to `http://localhost:8083` for local development:
```js
server: {
  proxy: {
    '/api': 'http://localhost:8083'
  }
}
```

### Rebuild frontend in Docker

```bash
make restart-frontend
# or
docker compose up --build -d frontend
```

### Add a new page

1. Create `frontend/src/components/MyPage.jsx`
2. Add a route in `App.jsx`: `<Route path="/mypage" element={<MyPage />} />`
3. Add a link in `Navbar.jsx`
4. Export an API helper in `services/api.js` if needed
