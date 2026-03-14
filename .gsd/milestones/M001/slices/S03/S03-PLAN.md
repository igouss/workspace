# S03: Kanban v2 Backend

**Goal:** Full task and label API live — tasks scoped to project with all fields (assignee, labels, due_date, position), labels CRUD, position-based reorder, and correct JSON on every route. `go test ./...` passes.

**Demo:** `go test ./...` is fully green. `GET /workspace/api/projects/workspace/tasks` returns a JSON array with `labels[]` and `assignee` embedded per task. `POST /workspace/api/projects/workspace/labels` creates a label. `PATCH .../tasks/{id}/position` reorders a card. All 10 new routes respond correctly.

## Must-Haves

- `FindProjectByName(name)` in `db/projects.go` returns `sql.ErrNoRows` on miss; all task/label handlers 404 on project-not-found
- Full task CRUD: list (ordered by position), create, update, delete — all project-scoped
- `RepositionTask` handles all four edge cases: both nil (append), before-only (prepend), after-only (append after), both set (midpoint)
- `SetTaskLabels(taskID, labelIDs)` replaces all labels for a task atomically
- Label list for tasks is bulk-loaded (two queries + in-memory merge) — no N+1
- `CreateLabel` returns a 409-signal error on `UNIQUE(project_id, name)` violation; handler returns HTTP 409
- `updated_at = unixepoch()` set explicitly in every UPDATE (PUT tasks, PATCH position)
- `created_by` passed as `nil` when `user.ID == 0`; never inserts literal 0
- `GET /workspace/api/users` returns all users from existing `db.List()`
- `POST .../tasks/{id}/send` prepends `slug(projectName)+"_"` before calling `mgr.SendKeys`
- All 10 routes registered with Go 1.22 `METHOD /path/{param}` syntax; no routing through `handleWorkspace`
- Old `/workspace/api/tasks` routes and `kanban.Store` untouched
- `go test ./...` fully green (all packages)

## Proof Level

- This slice proves: contract (DB layer) + integration (server routes via httptest)
- Real runtime required: no
- Human/UAT required: no

## Verification

- `go test ./internal/db/... -v` — DB contract tests: CRUD, position edge cases, label duplicate, cascade, N+1-prevention bulk load
- `go test ./internal/server/... -v` — route integration tests via httptest: task list empty, create, update, delete, label CRUD, position reorder, users endpoint, project-not-found 404s
- `go test ./... -count=1` — full suite green with no regressions
- **Failure diagnostics:** `go test ./internal/db/... -v -run TestRepositionTask 2>&1 | head -50` — isolate position edge-case failures; `go test ./internal/db/... -v -run TestCreateLabel_Duplicate 2>&1` — verify `ErrLabelExists` sentinel fires; on schema mismatch, `sqlite3 /tmp/<testdb> '.schema tasks'` reveals column drift

## Observability / Diagnostics

- Runtime signals: `db.FindProjectByName` returns wrapped `sql.ErrNoRows` — callers check `errors.Is(err, sql.ErrNoRows)` and emit HTTP 404; constraint violations on label duplicate return `sqlite3.ErrConstraint` — handler returns 409
- Inspection surfaces: `sqlite3 data.db 'SELECT * FROM tasks'`, `sqlite3 data.db 'SELECT * FROM labels'`, `sqlite3 data.db 'SELECT * FROM task_labels'`
- Failure visibility: test output with `-v` shows which subtest failed; handler errors logged via `log.Printf` before returning HTTP error status

## Integration Closure

- Upstream surfaces consumed: `db.Open()`, `db.DB` (S01); `db.FindOrCreateProject`, `db.Project` (S02); `auth.UserFromContext` (S01); `manager.SendKeys`, `slug()` convention (S02)
- New wiring introduced: 10 new routes registered in `server.New()`; `db *db.DB` already on `Server` struct — no signature changes needed
- What remains before milestone is usable end-to-end: S04 (frontend rewrite) and S05 (SSE)

## Tasks

- [x] **T01: DB layer — tasks, labels, FindProjectByName** `est:45m`
  - Why: Locks the data contract before any server code touches it. Independently testable. All server handlers in T02 depend on these signatures.
  - Files: `internal/db/projects.go`, `internal/db/tasks.go`, `internal/db/labels.go`, `internal/db/tasks_test.go`, `internal/db/labels_test.go`
  - Do: Add `FindProjectByName` to projects.go (QueryRow, return `sql.ErrNoRows` on miss). Write `tasks.go` with `Task` struct and all 8 methods. Write `labels.go` with `Label` struct and 4 methods. Follow INSERT OR IGNORE + SELECT for idempotent label creation. Bulk-load label helper: two-query + map merge. Position midpoint: all four edge cases explicit. `updated_at = unixepoch()` in every UPDATE. Pass `nil` for `created_by` when `userID == 0`. Use `openTestDB(t)` from the package for all test helpers.
  - Verify: `go test ./internal/db/... -v -count=1`
  - Done when: all db tests pass; no regressions in existing 14 db tests

- [x] **T02: Server wiring — 10 routes + handlers + integration tests** `est:45m`
  - Why: Composes the DB layer into HTTP handlers and proves the full API contract via httptest integration tests.
  - Files: `internal/server/server.go`, `internal/server/server_test.go`
  - Do: Register all 10 routes using Go 1.22 `METHOD /path/{param}` syntax in `New()`. Implement handlers: `handleProjectTasks` (GET/POST), `handleProjectTask` (PUT/DELETE), `handleProjectTaskPosition` (PATCH), `handleProjectTaskSend` (POST), `handleProjectLabels` (GET/POST), `handleProjectLabel` (DELETE), `handleUsers` (GET). On project-not-found: `errors.Is(err, sql.ErrNoRows)` → 404. On label duplicate: 409. Task GET response embeds `assignee` object or null and `labels[]`. Position PATCH body: `{before_id, after_id}` as `*int64`. Send handler prepends `slug(projectName)+"_"` to session name. Add integration tests for: task list empty, task create, task update, task delete, label CRUD, label duplicate 409, position reorder, users list, project-not-found 404. Do NOT touch `handleWorkspace`, `handleTasks`, `handleTask`, `handleTaskSend`, or `kanban.Store`.
  - Verify: `go test ./internal/server/... -v -count=1` then `go test ./... -count=1`
  - Done when: all server tests pass (existing 15 + new), full suite green

## Files Likely Touched

- `internal/db/projects.go` — add `FindProjectByName`
- `internal/db/tasks.go` — new: Task struct + 8 methods
- `internal/db/labels.go` — new: Label struct + 4 methods
- `internal/db/tasks_test.go` — new: contract tests
- `internal/db/labels_test.go` — new: contract tests
- `internal/server/server.go` — register 10 routes + implement handlers
- `internal/server/server_test.go` — add integration tests for all new routes
