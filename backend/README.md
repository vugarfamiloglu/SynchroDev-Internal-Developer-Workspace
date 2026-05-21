# SynchroDev Backend

Go 1.22 + Gin + SQLite + JWT. Access-key auth, role-based access control, GitHub integration behind a clean interface.

## Run

```bash
cp .env.example .env
go mod download
go run ./cmd/server
```

Listens on `http://localhost:6000`. **On the first boot**, if no admin exists, the server prints a bootstrap admin email + Access Key to stdout. Copy the key — it's the only time the plaintext is shown.

## Auth flow

1. Admin uses the bootstrap key (or any later-issued key) on the sign-in page.
2. Client POSTs `{ access_key }` to `/api/auth/key-exchange`.
3. Server looks up the key by prefix, bcrypt-verifies the plaintext.
4. Returns a JWT (default TTL 7 days) + the user object.
5. All subsequent requests carry `Authorization: Bearer <jwt>`.

The Access Key plaintext never leaves the server again. Revoking a key flips `revoked_at` — subsequent key-exchange attempts fail. JWTs already in flight remain valid until they expire; rotate `JWT_SECRET` to invalidate everyone at once if needed.

## RBAC

- Every route under `/api/admin/*` is wrapped in two middlewares:
  1. `auth.Required` — valid JWT, claims stashed in context.
  2. `auth.AdminOnly` — role must be `admin`; otherwise returns **404 not found** (hides existence).
- Developer routes (`/api/dev/*`) only require step 1.

## GitHub integration

Two implementations behind one interface (`internal/github/client.go`):

- **MockClient** (default, `GITHUB_MODE=mock`) — deterministic seeded fake data. Same repo always returns the same shape so refreshes don't shuffle.
- **RealClient** (stub, `GITHUB_MODE=real`) — placeholder. Fill the methods in using `github.com/google/go-github` + `github.com/bradleyfalzon/ghinstallation` when you have a GitHub App. Set `GITHUB_APP_ID`, `GITHUB_APP_PRIVATE_KEY_PATH`, `GITHUB_INSTALLATION_ID`.

Swapping is a 1-line change in `cmd/server/main.go`.

## Data model

```
users               — admin or developer; has color for charts
access_keys         — bcrypt-hashed; per-user; can expire or be revoked
projects            — name, status, color, start/end dates
repositories        — many per project; "owner/name"
project_members    — m2m users <-> projects
tasks               — kanban statuses; assigned to a user; due date + estimate
time_entries        — start/stop; nullable task_id (open-ended workday clock)
```

## Endpoints

### Public
- `POST /api/auth/key-exchange`

### Auth (any role)
- `GET /api/me`
- `GET /api/dev/dashboard`
- `GET /api/dev/workspace`
- `GET /api/dev/tasks`
- `PATCH /api/dev/tasks/:id/status`
- `GET /api/dev/time-entries`
- `POST /api/dev/time-entries/start`
- `POST /api/dev/time-entries/:id/stop`

### Admin only
- `GET/POST/DELETE /api/admin/developers`
- `POST /api/admin/developers/:id/keys`
- `GET/DELETE /api/admin/keys`
- `GET/POST/PATCH/DELETE /api/admin/projects`
- `GET/POST/PATCH/DELETE /api/admin/tasks`
- `GET /api/admin/monitoring/workspaces`
- `GET /api/admin/analytics/gantt`
- `GET /api/admin/analytics/performance`

## Build

```bash
go build -o synchrodev ./cmd/server
```
