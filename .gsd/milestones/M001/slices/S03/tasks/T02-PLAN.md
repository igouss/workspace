---
estimated_steps: 5
estimated_files: 2
---

# T02: Server wiring — 10 routes + handlers + integration tests

**Slice:** S03 — Kanban v2 Backend
**Milestone:** M001

## Description

Register all 10 new routes in `server.go` using Go 1.22 method+pattern syntax and implement their handlers. Add integration tests via httptest. The DB layer from T01 is the only dependency — no new DB code in this task.

Old routes (`/workspace/api/tasks`, `handleTasks`, `handleTask`, `handleTaskSend`, `kanban.Store`) are not touched.

## Steps

1. **Register 10 routes in `server.New()`** — add after existing project/session routes:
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

2. **Implement handlers** — all follow the same project-lookup-first pattern:
   - **`handleUsers`** (GET): calls `s.db.List()`, returns `[{id, login, name}]`
   - **`handleProjectTasks`** (GET/POST dispatcher):
     - GET: call `FindProjectByName` → 404 on `sql.ErrNoRows`; `ListTasks(projectID)`; bulk-load labels via `ListTaskLabels(taskIDs)`; merge into response; return `[taskJSON]`
     - POST: decode body `{title, description?, status?, assignee_id?, due_date?, label_ids?}`; `FindProjectByName` → 404; `userFromContext` → `createdBy = nil` if `user.ID == 0`; `CreateTask`; if `label_ids` non-empty, `SetTaskLabels`; return 201 + full task JSON (load labels for response)
   - **`handleProjectTask`** (PUT/DELETE dispatcher by `r.Method`):
     - PUT: decode body; `FindProjectByName` → 404; `UpdateTask` → 404 on `sql.ErrNoRows`; if `label_ids` in body, `SetTaskLabels`; return updated task JSON with labels
     - DELETE: `FindProjectByName` → 404; `DeleteTask` → 404 on miss; return 204
   - **`handleProjectTaskPosition`** (PATCH): decode `{before_id *int64, after_id *int64}`; `FindProjectByName` → 404; `RepositionTask` → 404 on task miss; return 204
   - **`handleProjectTaskSend`** (POST): decode `{session string}`; `FindProjectByName` → 404; `GetTask` → 404 on miss; `mgr.SendKeys(slug(name)+"_"+req.Session, task.Title)` — use the existing `slug` function from `internal/manager` (it's unexported; either inline the same regex or re-export it). Simplest: inline `strings.ToLower + regexp` directly in server.go since manager's `slug()` is package-private.
   - **`handleProjectLabels`** (GET/POST):
     - GET: `FindProjectByName` → 404; `ListLabels`; return `[{id, project_id, name, color}]`
     - POST: decode `{name, color?}`; default color to `"#808080"` if empty; `FindProjectByName` → 404; `CreateLabel`; on `errors.Is(err, db.ErrLabelExists)` → 409; return 201 + label JSON
   - **`handleProjectLabel`** (DELETE): `FindProjectByName` → 404; `DeleteLabel` → no error if already gone (idempotent DELETE); return 204

   **Task JSON shape** (GET/POST/PUT response):
   ```json
   {
     "id": 1, "project_id": 2, "title": "...", "description": "...",
     "status": "planning", "position": 1000.0,
     "assignee": {"id": 3, "login": "alice@example.com", "name": "Alice"} | null,
     "due_date": "2026-03-15" | null,
     "created_by": 3 | null,
     "created_at": 1710000000, "updated_at": 1710000000,
     "labels": [{"id": 1, "name": "bug", "color": "#ff0000"}]
   }
   ```
   Assignee field: if `task.AssigneeID` is non-nil, look up the user (from the pre-loaded users map or a `db.GetUser` — simplest is to load all users once and build a `map[int64]db.User` in the list handler). For POST/PUT responses, fetch the single assignee user row if `AssigneeID` != nil.

3. **Add `GetUser(id int64) (User, error)` to `internal/db/users.go`** — needed for fetching the assignee in task create/update responses. Simple `QueryRow` by ID.

4. **Add integration tests to `internal/server/server_test.go`**:
   - `TestGetUsers` — returns JSON array
   - `TestProjectTasks_Empty` — new project returns `[]`
   - `TestProjectTasks_Create` — POST creates task; response has `labels: []`
   - `TestProjectTasks_CreateWithLabel` — POST with `label_ids`; response has `labels` populated
   - `TestProjectTasks_Update` — PUT changes title/status
   - `TestProjectTasks_Delete` — DELETE returns 204; subsequent GET omits it
   - `TestProjectTasks_Position` — create two tasks, PATCH position of second before first, GET confirms order
   - `TestProjectLabels_CRUD` — create, list, delete
   - `TestProjectLabels_Duplicate` — POST same name twice returns 409
   - `TestProjectTasks_NotFound` — task route with unknown project returns 404
   - `TestProjectLabels_NotFound` — label route with unknown project returns 404
   - Tests create projects in DB directly via `s.db.FindOrCreateProject(...)` (testServer helper exposes `db`)

5. **Run full suite:** `go test ./... -count=1` — all green.

## Must-Haves

- [ ] All 10 routes registered with Go 1.22 `METHOD /path/{param}` syntax — not dispatched through `handleWorkspace`
- [ ] Every handler calls `FindProjectByName` first; `errors.Is(err, sql.ErrNoRows)` → HTTP 404
- [ ] Task list uses two-query + map merge for labels (no N+1 loop)
- [ ] Label duplicate → `errors.Is(err, db.ErrLabelExists)` → HTTP 409
- [ ] Task position PATCH handles `*int64` null/non-null body fields correctly
- [ ] Send handler uses `slug(projectName)+"_"+sessionName` — not bare session name
- [ ] Task JSON response embeds `assignee` object (not just `assignee_id`) or `null`
- [ ] Task JSON response always includes `labels` array (never omitted, may be empty `[]`)
- [ ] Old `/workspace/api/tasks` routes and `kanban.Store` untouched — existing 15 server tests still pass
- [ ] `go test ./... -count=1` fully green

## Verification

- `go test ./internal/server/... -v -count=1` — new + existing tests pass
- `go test ./... -count=1` — full suite green

## Inputs

- T01 output: `db.FindProjectByName`, `db.Task`, `db.Label`, `db.ErrLabelExists`, all CRUD methods, `db.ListTaskLabels`
- `internal/server/server.go` — existing `Server` struct with `db *db.DB` and `mgr *manager.Manager` already present
- `internal/server/server_test.go` — `newTestServer` returns `(*httptest.Server, string)` with temp DB; `newTestServer` creates two fake git repos in `t.TempDir()`
- `internal/auth/middleware.go` — `auth.UserFromContext(r.Context())` returns `(*db.User, bool)`
- `internal/manager/manager.go` — `slug()` is unexported; inline equivalent regex in server.go for the send handler
- S03 Research: position PATCH body field names are `before_id` / `after_id` (snake_case JSON)

## Expected Output

- `internal/db/users.go` — extended with `GetUser(id int64) (User, error)`
- `internal/server/server.go` — 10 new routes + 7 new handler functions; existing code untouched
- `internal/server/server_test.go` — 11+ new test functions; existing 15 tests unchanged
- `go test ./...` exits 0

## Observability Impact

**Runtime signals added by this task:**
- All new handlers emit `log.Printf` on error paths before returning HTTP error codes. Pattern: `log.Printf("handleX: operation: %v", err)` → visible in server logs.
- `FindProjectByName` miss → HTTP 404 with body `"project not found\n"` — visible in request logs / client errors.
- `CreateLabel` duplicate → HTTP 409 with body `"label already exists\n"` — visible in client errors.
- `RepositionTask` / `UpdateTask` / `GetTask` miss → HTTP 404.

**Inspection surfaces for a running server:**
- `GET /workspace/api/users` — verify user list is live
- `GET /workspace/api/projects/{name}/tasks` — verify task list with labels embedded
- `GET /workspace/api/projects/{name}/labels` — verify label list
- `sqlite3 data.db 'SELECT id, project_id, title, status, position FROM tasks ORDER BY position'` — task ordering
- `sqlite3 data.db 'SELECT * FROM labels'` — label state
- `sqlite3 data.db 'SELECT * FROM task_labels'` — label-task assignments

**Failure visibility:**
- `go test ./internal/server/... -v -count=1 -run TestProject` — isolate new route tests
- `go test ./internal/server/... -v -count=1 -run TestGetUsers` — verify users endpoint
- HTTP 404 on project routes = `FindProjectByName` returned `sql.ErrNoRows` (project not in DB yet — call `GET /workspace/api/projects` first to upsert)
- HTTP 409 on label POST = duplicate name in same project
