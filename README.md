# SynchroDev — Internal Developer Workspace + Admin Command Centre

> A self-hosted, opinionated platform for an engineering team. Developers get a personal workspace integrated with their repos; the team lead gets a single pane of glass over everyone's work — tasks, time, commits, and progress.

SynchroDev is built for companies that want **everything in one place** without sending data to third parties. Each developer signs in with a company-issued **Access Key** (no public registration). The admin issues, revokes, and rotates keys, assigns tasks, links GitHub repos to projects, and watches the whole team's pulse from one dashboard.

---

## Two panels, one product

### Admin panel (team lead)
- **Developer management** — invite developers by generating one-time Access Keys; revoke any key instantly.
- **Workspace monitoring** — see who's on what project, latest GitHub activity per developer.
- **Project + repository management** — link company repos to projects; assign developers to projects.
- **Task assignment** — create tasks with deadlines and priorities, assign to developers.
- **Timeline & progress** — Gantt-style project burn-down + per-developer performance analytics.
- **Full audit trail** — every key issued, every task moved, every time entry logged.

### Developer panel
- **Daily dashboard** — today's tasks, upcoming deadlines, time logged.
- **Workspace** — your assigned projects with live GitHub view: branches, recent commits, open PRs.
- **Tasks** — kanban board (To Do · In Progress · Review · Done) with drag-and-drop.
- **Time tracking** — start/stop per task, or open-ended workday clock-in.

---

## Stack

| Layer | Technology | Why |
|---|---|---|
| **Backend** | Go 1.22 · Gin · [modernc.org/sqlite](https://pkg.go.dev/modernc.org/sqlite) (pure Go) | One binary, one DB file, runs anywhere |
| **Frontend** | Next.js 14 · TypeScript · Tailwind CSS · Recharts | Fast iteration, polished dashboards |
| **Auth** | Company-issued **Access Keys** (32-byte random, bcrypt-hashed) → JWT after exchange | Closed system — no open registration |
| **RBAC** | Server-side role check on every admin endpoint | Developer requests to `/api/admin/*` fail hard |
| **GitHub integration** | Mock client behind a clean interface (real GitHub App stubbed for swap-in) | Self-hosted first; production org integration is a one-file change |

---

## Security posture

- **Access Keys** are stored only as bcrypt hashes. The plaintext is shown to the admin **once**, at generation, and never again.
- Keys can have an **expiry date** (admin's choice — leave blank for non-expiring).
- A revoked key fails authentication before any DB lookup.
- After a successful key exchange, the client gets a short-lived **JWT** (default 7 days). The key itself is never sent on subsequent requests.
- **RBAC** is enforced at the route group level — admin endpoints live under `/api/admin/*` and reject any token whose `role != "admin"`.
- The GitHub integration uses **app-scoped tokens**, never developer personal tokens. The mock client is clearly labelled so it can't be mistaken for live data.

---

## Project layout

```
SynchroDev Project/
├── backend/
│   ├── cmd/server/main.go
│   └── internal/
│       ├── api/               # Gin handlers (auth, admin/*, developer/*)
│       ├── auth/              # Access keys, JWT, RBAC middleware
│       ├── config/            # env loader
│       ├── db/                # SQLite + migrations
│       ├── github/            # Interface + mock + real (stub)
│       └── models/            # User, AccessKey, Project, Task, TimeEntry, …
│
├── frontend/
│   ├── app/
│   │   ├── (public)/          # landing, access-key sign-in
│   │   ├── (admin)/admin/     # admin panel
│   │   └── (developer)/dashboard/  # developer panel
│   ├── components/
│   └── lib/
│
├── docker-compose.yml
└── README.md
```

---

## Quick start

### 1. Backend

```bash
cd backend
cp .env.example .env
go mod download
go run ./cmd/server
```

Listens on `http://localhost:6000`. On first boot, prints the **bootstrap admin Access Key** to the console — copy it.

### 2. Frontend

```bash
cd frontend
cp .env.local.example .env.local
npm install --legacy-peer-deps
npm run dev
```

Open `http://localhost:3000`. Paste your bootstrap Access Key on the sign-in screen. You land in the admin panel — generate Access Keys for your developers from **Developers → New developer**.

---

## API surface (high level)

### Sign-in
- `POST /api/auth/key-exchange` → `{ access_key }` → returns JWT + user
- `GET  /api/me` (auth)

### Admin (`role=admin`)
- `GET/POST    /api/admin/developers`            — list / create
- `DELETE      /api/admin/developers/:id`        — deactivate
- `POST        /api/admin/developers/:id/keys`   — generate new Access Key
- `DELETE      /api/admin/keys/:id`              — revoke
- `GET/POST/PATCH/DELETE /api/admin/projects`    — project CRUD + repo links
- `GET/POST/PATCH/DELETE /api/admin/tasks`       — task CRUD + assignment
- `GET        /api/admin/monitoring/workspaces`  — per-developer live view
- `GET        /api/admin/analytics/gantt`        — project burn-down rows
- `GET        /api/admin/analytics/performance`  — per-developer metrics

### Developer
- `GET  /api/dev/dashboard`                      — my today + upcoming + recent
- `GET  /api/dev/workspace`                      — my projects with GitHub data
- `GET  /api/dev/tasks`                          — my tasks
- `PATCH /api/dev/tasks/:id/status`              — move on kanban
- `POST /api/dev/time-entries/start`             — start clock
- `POST /api/dev/time-entries/:id/stop`          — stop clock

---

## License

MIT — your data, your server.
