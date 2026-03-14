# M001: Full Multi-Project Workspace

**Vision:** Transform the single-user, single-project prototype into a fully-featured multi-project workspace manager with shared Kanban boards, multi-user identity, full card detail, and real-time live updates — all in a single homelab binary.

## Success Criteria

- User can switch between git repos in ~/IdeaProjects/ as the active project
- Each project has its own Kanban board with full card detail (markdown, assignee, labels, due date)
- Cards can be reordered within columns by drag-and-drop, order persisted
- Identity auto-provisioned from Tailscale-User-Login on first visit — no login flow
- Multiple browser tabs see board changes in ~1 second without a page reload
- Terminal sessions are scoped to the active project's directory
- Service survives restart with all data intact (SQLite)

## Key Risks / Unknowns

- SQLite driver choice (modernc vs mattn/cgo) — must be confirmed buildable before S02 can proceed
- tmux session prefix naming convention (`project:session`) — colon is valid in tmux session names, but must be verified
- Markdown rendering without CDN — micro-renderer must handle the most common patterns without ballooning the HTML

## Proof Strategy

- SQLite driver choice → retire in S01/T01 by `go get` + compile + test pass
- tmux session prefix → retire in S02/T02 by creating a session named `workspace:test` and listing it
- Markdown rendering → retire in S04/T02 by rendering bold, italic, lists, code blocks in-browser

## Verification Classes

- Contract verification: `go test ./...` must pass at every slice completion
- Integration verification: full browser flow (project switch → create card → drag → modal → assign → label → due date) exercised in S04
- Operational verification: `cmake --build .` succeeds and service restarts cleanly in each slice
- UAT / human verification: second browser tab observes SSE update in ~1s (S05)

## Milestone Definition of Done

This milestone is complete only when all are true:

- All 5 slices are complete with passing tests
- Full browser integration flow exercised end-to-end
- SSE live update observed between two browser tabs
- Service survives `cmake --build .` + restart with data intact
- All active requirements (R001–R010) validated

## Requirement Coverage

- Covers: R001, R002, R003, R004, R005, R006, R007, R008, R009, R010
- Partially covers: none
- Leaves for later: R011 (custom columns), R012 (activity/comments)
- Orphan risks: none

## Slices

- [x] **S01: SQLite Foundation + Auth** `risk:medium` `depends:[]`
  > After this: SQLite schema is live, user identity is auto-provisioned from the Tailscale header on every request, and `go test ./...` passes with the new data layer. The server correctly attaches an authenticated user to every request context.

- [x] **S02: Project System** `risk:low` `depends:[S01]`
  > After this: GET /workspace/api/projects lists git repos from ~/IdeaProjects/. Terminal sessions are namespaced per project. Switching project URL param changes which sessions are visible in the API.

- [x] **S03: Kanban v2 Backend** `risk:low` `depends:[S01,S02]`
  > After this: Full task API is live — tasks scoped to project, full fields (assignee, labels, due_date, position), labels CRUD, position-based reorder all returning correct JSON. Tests pass.

- [x] **S04: Frontend v2** `risk:medium` `depends:[S01,S02,S03]`
  > After this: Full browser flow works end-to-end — project switcher, card modal with markdown+assignee+labels+due date, drag reorder within columns, per-project terminal sessions. The app looks and behaves like a real product.

- [ ] **S05: Real-Time SSE** `risk:low` `depends:[S03,S04]`
  > After this: Two browser tabs on the same project board see each other's card changes within ~1 second. No polling — SSE stream drives live updates.

## Boundary Map

### S01 → all downstream

Produces:
- `internal/db/db.go` — `Open(path) (*DB, error)`, WAL mode SQLite connection, schema migrations
- `internal/db/schema.go` — tables: `users`, `projects`, `tasks`, `labels`, `task_labels`
- `internal/db/users.go` — `FindOrCreate(login string) (User, error)`, `List() ([]User, error)`
- `internal/auth/middleware.go` — `Middleware(db) func(http.Handler) http.Handler`; reads `Tailscale-User-Login` header, auto-creates user, attaches `*db.User` to `context.Context` via typed key
- `auth.UserFromContext(ctx) (*db.User, bool)` — extract user from request context
- Types: `db.User{ID, Login, Name, CreatedAt}`

Consumes: nothing (first slice)

### S02 → S03, S04

Produces:
- `internal/projects/discovery.go` — `Discover(root string) ([]Project, error)`; scans ~/IdeaProjects/ for dirs with `.git`, returns `Project{Name, Path}` list
- `internal/db/projects.go` — `FindOrCreate(name, path string) (Project, error)`, `List() ([]Project, error)`
- `GET /workspace/api/projects` — JSON array of `{name, path, active}` for all discovered projects
- `GET /workspace/api/projects/:name/sessions` — tmux sessions with prefix `{name}:` stripped from display names
- `POST /workspace/api/projects/:name/sessions` — create tmux session named `{project}:{session}` with cwd = project path
- `DELETE /workspace/api/projects/:name/sessions/:session` — kill session `{project}:{session}`
- Types: `db.Project{ID, Name, Path, CreatedAt}`

Consumes from S01:
- `db.Open()`, `db.FindOrCreate` (users), auth middleware

### S03 → S04, S05

Produces:
- `internal/db/tasks.go` — full task CRUD with `project_id`, `assignee_id`, `due_date`, `position` fields
- `internal/db/labels.go` — label CRUD, `task_labels` join table operations
- `GET /workspace/api/projects/:name/tasks` — tasks for project, includes `labels[]`, `assignee`
- `POST /workspace/api/projects/:name/tasks` — create task; `created_by` set from auth context
- `PUT /workspace/api/projects/:name/tasks/:id` — full update
- `DELETE /workspace/api/projects/:name/tasks/:id`
- `PATCH /workspace/api/projects/:name/tasks/:id/position` — reorder `{before_id, after_id}`
- `GET /workspace/api/projects/:name/labels` — list labels
- `POST /workspace/api/projects/:name/labels` — create label `{name, color}`
- `DELETE /workspace/api/projects/:name/labels/:id`
- `GET /workspace/api/users` — list all users (for assignee picker)
- `POST /workspace/api/projects/:name/tasks/:id/send` — send task to tmux session (project-scoped)
- Types: `db.Task{ID, ProjectID, Title, Description, Status, Position, AssigneeID, DueDate, CreatedBy, CreatedAt, UpdatedAt}`, `db.Label{ID, ProjectID, Name, Color}`

Consumes from S01:
- `db.Open()`, auth context user

Consumes from S02:
- `db.Project` (project lookup by name for scoping)

### S04 → S05

Produces:
- `web/index.html` (complete rewrite) — project switcher sidebar, kanban board with drag reorder, card detail modal (markdown desc + assignee + labels + due date), per-project session list
- Frontend polls nothing — drives all state from API calls + SSE (S05 wires SSE)

Consumes from S01:
- Auth middleware (user identity available, `GET /workspace/api/users`)

Consumes from S02:
- `GET /workspace/api/projects`, session APIs

Consumes from S03:
- All task + label APIs

### S05 (terminal)

Produces:
- `internal/sse/broker.go` — `Broker` with `Subscribe(projectName) <-chan Event`, `Publish(projectName, Event)`
- `GET /workspace/api/projects/:name/events` — SSE stream; sends `data: {type, payload}` on any task/label mutation for this project
- Frontend `EventSource` wired to project events stream; applies mutations without full board reload

Consumes from S03:
- All task/label mutation handlers call `broker.Publish(...)` after successful DB write

Consumes from S04:
- Frontend SSE client hookup
