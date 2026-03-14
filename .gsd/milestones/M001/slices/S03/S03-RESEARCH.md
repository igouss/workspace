# S03: Kanban v2 Backend — Research

**Date:** 2026-03-13

## Summary

The heavy lifting for S03 is already done. The `tasks` and `labels` tables are fully defined in `internal/db/schema.go` with every required field — including `position REAL`, `assignee_id`, `due_date`, `created_by`, and the `task_labels` join table with `ON DELETE CASCADE`. No schema changes are needed. S03 is pure Go implementation work: two new db packages (`tasks.go`, `labels.go`), a `FindProjectByName` helper in `projects.go`, and 9 new route handlers in `server.go`.

The codebase has strong, consistent patterns established in S01/S02 — `INSERT OR IGNORE + SELECT`, `openTestDB(t)` for tests, error wrapping, Go 1.22 method+pattern routing. Every new piece of S03 should follow these patterns exactly.

The one structural gap is that `handleWorkspace` (the legacy catch-all) still handles `/workspace/api/tasks` for the old JSON store. The new project-scoped routes go through explicit Go 1.22 patterns and are more specific, so there's no routing conflict. Leave the old routes untouched — `server_test.go` depends on them and they're used by the frontend until S04.

## Recommendation

Build in two tasks:
1. **T01 — DB layer**: `db/tasks.go`, `db/labels.go`, `db/tasks_test.go`, `db/labels_test.go`, plus `FindProjectByName` in `db/projects.go`. Lock the API surface and contract-test everything before touching the server.
2. **T02 — Server wiring**: Register all 9-10 routes in `server.go`, add handler functions, add integration tests to `server_test.go`.

Contract-test the DB layer independently first — this is how S01 and S02 were built and it works. Don't interleave DB and server work.

## Don't Hand-Roll

| Problem | Existing Solution | Why Use It |
|---------|------------------|------------|
| Project lookup by name | Add `FindProjectByName` to `db/projects.go` — same `QueryRow` pattern as `FindOrCreate` | 1 line; consistent with every other db query; avoids `ListProjects()` + linear scan |
| Idempotent label creation | `INSERT OR IGNORE + SELECT` — already on labels via `UNIQUE(project_id, name)` | Exact same pattern as users/projects; safe for concurrent callers |
| User identity in handlers | `auth.UserFromContext(r.Context())` — already exported from `internal/auth` | Auth middleware already attaches the user on every request |
| Label cascade cleanup | Schema already has `ON DELETE CASCADE` on both `task_labels` FKs | Deleting a task or label automatically removes join rows — no manual cleanup |
| Position for new tasks | `SELECT COALESCE(MAX(position), 0) + 1000 FROM tasks WHERE project_id=? AND status=?` | Appends to tail of the column; consistent with D008 gap convention |

## Existing Code and Patterns

- `internal/db/schema.go` — all 5 tables fully defined; **no schema changes needed**. `tasks` has `position REAL NOT NULL DEFAULT 0`, `assignee_id INTEGER REFERENCES users(id)`, `due_date TEXT`, `created_by INTEGER REFERENCES users(id)`. `task_labels` has `ON DELETE CASCADE` on both FKs.
- `internal/db/users.go` — canonical pattern: `INSERT OR IGNORE INTO ... VALUES (?, ?)` then `SELECT ... WHERE login = ?`. Clone this for labels.
- `internal/db/projects.go` — `FindOrCreateProject` and `ListProjects` to reference. Add `FindProjectByName(name string) (Project, error)` here — just a `QueryRow` returning `sql.ErrNoRows` on miss.
- `internal/db/db_test.go` — `openTestDB(t)` helper returns `*DB` with temp file and `t.Cleanup` for close. Copy this into `tasks_test.go` and `labels_test.go` (it's package-private in `db`, so it's directly available).
- `internal/server/server.go` — Go 1.22 `s.mux.HandleFunc("METHOD /path/{param}", handler)` pattern established in S02. New task/label routes follow the same form. `r.PathValue("name")` and `r.PathValue("id")` extract params. **Do not route through `handleWorkspace`.**
- `internal/auth/middleware.go` — `UserFromContext(r.Context())` returns `(*db.User, bool)`. Check the bool; zero user has `ID == 0` and the schema allows `NULL` for `created_by`/`assignee_id`.
- `internal/manager/manager.go` — `SendKeys(session, text string) error`. The project-scoped send handler uses `m.mgr.SendKeys(slug(projectName)+"_"+sessionName, taskTitle)`. Note: the full tmux session name includes the project slug prefix; the API caller passes just the session short name.

## Constraints

- `SetMaxOpenConns(1)` is intentional — single connection, no pool. All DB ops are already serialized. Don't add goroutine-level concurrency inside handlers.
- `internal/db` is package-private for `db` field (`d.db *sql.DB`). All queries must be methods on `*DB`. No raw SQL outside the `db` package.
- DSN already configures `foreign_keys=ON` — FK violations on bad `project_id`, `assignee_id`, etc. will return errors. Task create must verify the project exists before inserting (or catch the FK error). Prefer explicit 404 over catching a SQLite constraint error.
- Old `/workspace/api/tasks` endpoint and `handleTasks`/`handleTask` handlers stay. They're tested and used. Don't touch them. S04 will switch the frontend to the new scoped endpoints.
- `kanban.Store` is still passed to `server.New()`. That's fine — it's used by the old routes. Don't remove it in S03.
- `due_date TEXT` — store as ISO 8601 string (`"2026-03-15"`). No date type in SQLite. Frontend sends and receives strings. No parsing needed server-side.
- Label `color TEXT NOT NULL DEFAULT '#808080'` — accept hex color string from client, no validation required (frontend owns color picker).

## Common Pitfalls

- **`sql.ErrNoRows` on `FindProjectByName`** — callers must check for this specifically to return HTTP 404. Use `errors.Is(err, sql.ErrNoRows)`. Don't return a generic 500 on project-not-found.
- **N+1 for task list with labels** — `GET /workspace/api/projects/{name}/tasks` must return `labels[]` per task. Do NOT query labels inside a task loop. Use two queries: (1) all tasks for project, (2) all labels+task_ids for project. Build a `map[int64][]LabelJSON` in memory, then merge. This avoids N+1 and stays on a single connection.
- **`updated_at` on task update** — every PUT/PATCH handler must set `updated_at = unixepoch()` explicitly. The schema default only applies at INSERT time.
- **Position PATCH `{before_id, after_id}` edge cases** — four cases: (a) both nil → append after max; (b) before=nil only → prepend (position = after.position / 2); (c) after=nil only → append (position = before.position + 1000); (d) both non-nil → midpoint. Handle all four explicitly.
- **`created_by` zero user ID** — auth middleware attaches zero `User{}` on DB error. Before inserting a task, if `user.ID == 0`, pass `nil` for `created_by` (column is nullable). Do NOT insert `0` — that would be a FK violation since no user with ID=0 exists.
- **Label `UNIQUE(project_id, name)` constraint** — if client tries to create a duplicate label name in the same project, the DB returns a constraint error. Return HTTP 409 Conflict, not 500.
- **`r.PathValue("id")` returns a string** — parse with `strconv.ParseInt(r.PathValue("id"), 10, 64)`. Use `int64` for task and label IDs (matches `db.Task.ID` and `db.Label.ID` types). The old kanban code uses `int` — don't mix.
- **Go 1.22 routing specificity** — `PATCH /workspace/api/projects/{name}/tasks/{id}/position` must be registered as a separate explicit route (not handled inside a shared `handleTask` dispatcher). Go 1.22 resolves method+pattern routes correctly by specificity, but you must register every method+path combination explicitly.
- **`handleProjectSession` send route** — the existing `POST /workspace/api/projects/{name}/tasks/{id}/send` sends to a tmux session. The `session` field in the request body is the **short name** (without project prefix). The handler must prepend the project slug: `slug(projectName) + "_" + req.Session`. See `manager.SendKeys` — it takes the full tmux session name.

## Open Risks

- **Position float degeneration** — repeated midpoint bisection between two adjacent positions converges toward the same value. After ~50 reorders between the same two cards, positions become indistinguishable. Acceptable for a homelab tool; not worth fixing in S03. Note in limitations.
- **Assignee from different project** — the API allows setting `assignee_id` to any valid user ID, even users who've never touched the project. Users are global (not project-scoped) by design (D010, shared board). This is correct behavior, not a bug.
- **`db.List()` for users** — `GET /workspace/api/users` just calls `db.List()`, which is already implemented. The only question is the JSON shape: `[{id, login, name}]`. No new DB code needed — just a new handler that calls the existing method.
- **`manager.SendKeys` with project prefix** — the `handleTaskSend` handler in `handleWorkspace` uses the old pattern (bare session name, no project). The new project-scoped version needs the full `slug(project)+"_"+session` name. Easy to get wrong if copy-pasting from the old handler.

## Skills Discovered

| Technology | Skill | Status |
|------------|-------|--------|
| Go / standard library | none needed | — |
| SQLite (modernc) | none needed — S01 fully established patterns | — |

No new technologies. Pure Go + SQLite. No skill install needed.

## What Exists vs. What's Missing

### Already exists (no work needed)
- Schema: `tasks`, `labels`, `task_labels` tables with all required fields ✓
- `db.DB.Open()`, `db.DB.List()` (users), `db.DB.FindOrCreate()` ✓
- `db.DB.FindOrCreateProject()`, `db.DB.ListProjects()` ✓
- `auth.UserFromContext()` ✓
- `manager.SendKeys()`, `manager.ListForProject()`, etc. ✓
- Go 1.22 routing in `server.go` ✓

### Missing (must be created in S03)

**`internal/db/projects.go` (extend)**
- `FindProjectByName(name string) (Project, error)` — returns `sql.ErrNoRows` on miss

**`internal/db/tasks.go` (new)**
- `db.Task` struct with all fields (ID, ProjectID, Title, Description, Status, Position, AssigneeID *int64, DueDate *string, CreatedBy *int64, CreatedAt, UpdatedAt)
- `CreateTask(projectID int64, title, description, status string, assigneeID *int64, dueDate *string, createdBy *int64) (Task, error)`
- `ListTasks(projectID int64) ([]Task, error)` — ordered by `position ASC`
- `GetTask(id, projectID int64) (Task, error)` — scoped to project
- `UpdateTask(id, projectID int64, title, description, status string, assigneeID *int64, dueDate *string) (Task, error)` — sets `updated_at = unixepoch()`
- `DeleteTask(id, projectID int64) error`
- `RepositionTask(id, projectID int64, beforeID, afterID *int64) error` — midpoint algorithm
- `SetTaskLabels(taskID int64, labelIDs []int64) error` — replace all labels for a task
- `GetTaskLabels(taskID int64) ([]Label, error)`

**`internal/db/labels.go` (new)**
- `db.Label` struct: `{ID, ProjectID, Name, Color}`
- `CreateLabel(projectID int64, name, color string) (Label, error)` — INSERT OR IGNORE + SELECT; return 409 signal on duplicate
- `ListLabels(projectID int64) ([]Label, error)`
- `DeleteLabel(id, projectID int64) error`
- `ListTaskLabels(projectIDs []int64) (map[int64][]Label, error)` — bulk load for list endpoint

**`internal/server/server.go` (extend)**
New routes (Go 1.22 method+pattern):
```
GET    /workspace/api/users
GET    /workspace/api/projects/{name}/tasks
POST   /workspace/api/projects/{name}/tasks
PUT    /workspace/api/projects/{name}/tasks/{id}
DELETE /workspace/api/projects/{name}/tasks/{id}
PATCH  /workspace/api/projects/{name}/tasks/{id}/position
POST   /workspace/api/projects/{name}/tasks/{id}/send
GET    /workspace/api/projects/{name}/labels
POST   /workspace/api/projects/{name}/labels
DELETE /workspace/api/projects/{name}/labels/{id}
```

Handler JSON shapes:
- Task GET/POST/PUT response: `{id, project_id, title, description, status, position, assignee: {id,login,name}|null, due_date: string|null, created_by: int|null, created_at, updated_at, labels: [{id,name,color}]}`
- Label response: `{id, project_id, name, color}`
- Users response: `[{id, login, name}]`
- Position PATCH body: `{before_id: int|null, after_id: int|null}`
- Task POST body: `{title, description?, status?, assignee_id?: int, due_date?: string, label_ids?: []int}`
- Task PUT body: same as POST
- Send POST body: `{session: string}` (short name, handler prepends project slug)

**Test files (new)**
- `internal/db/tasks_test.go` — CRUD, position reorder, label attachment, project scoping, FK rejection
- `internal/db/labels_test.go` — CRUD, duplicate name rejection, cascade delete
- New test cases in `internal/server/server_test.go` — task list empty, task create, task update, task delete, label CRUD, position reorder, users endpoint

## Sources

- Schema: `internal/db/schema.go` — full tasks/labels/task_labels definition already present
- Patterns: `internal/db/users.go`, `internal/db/projects.go` — INSERT OR IGNORE + SELECT
- Routing: `internal/server/server.go` — Go 1.22 method+pattern registration
- Auth: `internal/auth/middleware.go` — `UserFromContext` + zero-user-on-error behavior
- Manager: `internal/manager/manager.go` — `SendKeys`, slug function
- Decisions: D008 (float position + midpoint), D007 (fixed 4 columns), D010 (shared board), D014 (session slug prefix)
- S01 forward intelligence: validate `createdBy` user ID before insert; don't silently store 0
- S02 forward intelligence: 404 if project not found by name; warn-and-continue is only for listing
