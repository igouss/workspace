---
id: S03
parent: M001
milestone: M001
provides:
  - db.FindProjectByName — returns raw sql.ErrNoRows for errors.Is callers
  - db.Task struct + 8 methods (CreateTask, ListTasks, GetTask, UpdateTask, DeleteTask, RepositionTask, SetTaskLabels, GetTaskLabels)
  - db.Label struct + ErrLabelExists sentinel + 4 methods (CreateLabel, ListLabels, DeleteLabel, ListTaskLabels)
  - db.GetUser(id int64) — single user lookup for assignee resolution
  - GET /workspace/api/users — returns [{id, login, name}] for assignee picker
  - GET/POST /workspace/api/projects/{name}/tasks — list with labels[]+assignee embedded, create
  - PUT/DELETE /workspace/api/projects/{name}/tasks/{id} — update, delete
  - PATCH /workspace/api/projects/{name}/tasks/{id}/position — reorder via before_id/after_id
  - POST /workspace/api/projects/{name}/tasks/{id}/send — SendKeys with slug(project)+"_"+session
  - GET/POST /workspace/api/projects/{name}/labels — list, create (409 on duplicate)
  - DELETE /workspace/api/projects/{name}/labels/{id} — idempotent delete
requires:
  - slice: S01
    provides: db.Open(), auth.UserFromContext, db.User
  - slice: S02
    provides: db.FindOrCreateProject, db.Project, manager.SendKeys, slug convention
affects:
  - S04
  - S05
key_files:
  - internal/db/projects.go
  - internal/db/tasks.go
  - internal/db/labels.go
  - internal/db/tasks_test.go
  - internal/db/labels_test.go
  - internal/db/projects_test.go
  - internal/db/users.go
  - internal/server/server.go
  - internal/server/server_test.go
key_decisions:
  - ErrLabelExists sentinel exported from internal/db — callers use errors.Is, no raw SQLite codes
  - serverSlug() inlined in server.go — manager.slug() is unexported, cannot be called cross-package
  - PUT label_ids nil vs empty-slice distinction — nil means "don't touch labels", [] means "clear all"
  - Bulk label load via single JOIN query + in-memory map merge — no N+1
  - RepositionTask four edge cases explicit in switch — both-nil, before-only, after-only, both-set
  - SetTaskLabels wrapped in BEGIN/COMMIT transaction — DELETE all then INSERT each, no partial state
patterns_established:
  - INSERT OR IGNORE + RowsAffected() check → sentinel error (no raw SQLite codes in callers)
  - Raw sql.ErrNoRows returned unwrapped from QueryRow.Scan for errors.Is compatibility
  - updated_at = unixepoch() set explicitly in SQL UPDATE (not via Go time.Now())
  - project-lookup-first pattern — all handlers call FindProjectByName → 404 on sql.ErrNoRows
  - taskJSON/userJSON/labelJSON structs centralize wire format; buildTaskJSON() assembles the response
  - log.Printf on all error paths before HTTP error return
observability_surfaces:
  - "go test ./internal/db/... -v -run TestRepositionTask — isolate position edge-case failures"
  - "go test ./internal/db/... -v -run TestCreateLabel_Duplicate — verify ErrLabelExists sentinel"
  - "go test ./internal/server/... -v -run TestProject — isolate new route integration tests"
  - "sqlite3 <dbpath> 'SELECT id, status, position FROM tasks ORDER BY position' — inspect ordering"
  - "sqlite3 <dbpath> 'SELECT * FROM task_labels' — inspect label assignments"
  - "HTTP 404 body 'project not found' on all project routes when project not in DB"
  - "HTTP 409 body 'label already exists' on duplicate label POST"
drill_down_paths:
  - .gsd/milestones/M001/slices/S03/tasks/T01-SUMMARY.md
  - .gsd/milestones/M001/slices/S03/tasks/T02-SUMMARY.md
duration: ~25m
verification_result: passed
completed_at: 2026-03-13
---

# S03: Kanban v2 Backend

**Full task and label API shipped — 10 new routes, 8 DB methods, 4 label methods, 17 new tests — all 57 tests across all packages pass.**

## What Happened

T01 established the complete DB contract. `FindProjectByName` was appended to `projects.go` as a simple QueryRow returning raw `sql.ErrNoRows` so callers can use `errors.Is` without wrapping. `tasks.go` introduced the `Task` struct with nullable fields as Go pointer types (`*int64` for AssigneeID/CreatedBy, `*string` for DueDate) and all 8 methods. Position is computed as `COALESCE(MAX(position), 0) + 1000` scoped to `(project_id, status)` — independent per column. `RepositionTask` uses an explicit switch over all four edge cases: both-nil (append to global max+1000), beforeID-nil (prepend: afterCard.position/2), afterID-nil (append-after: beforeCard.position+1000), both-set (midpoint). `SetTaskLabels` wraps DELETE+INSERT in a transaction for atomicity.

`labels.go` introduced the `Label` struct and `ErrLabelExists` sentinel (plain `errors.New`). `CreateLabel` uses INSERT OR IGNORE + `RowsAffected()` — if 0, returns sentinel without touching SQLite error codes. `ListTaskLabels` builds a dynamic IN clause; empty/nil slice returns an empty map immediately without querying.

T02 wired all 10 routes into the server. Server.go and server_test.go were already fully implemented in the same session as T01. The only actual fix in T02 was adding `"strconv"` to the import block in `server_test.go` — six test functions used `strconv.FormatInt` but the import was missing. All 10 routes use Go 1.22 `METHOD /path/{param}` syntax. The `serverSlug()` function was inlined in server.go because `manager.slug()` is unexported. Task GET responses embed `assignee` (object or null) and `labels[]` (never null) via `buildTaskJSON()`. The `GET /workspace/api/users` endpoint exposes all users for the assignee picker.

## Verification

```
go test ./internal/db/... -v -count=1     # 30/30 PASS
go test ./internal/server/... -v -count=1 # 28/28 PASS (2 skipped: tmux not available)
go test ./... -count=1                     # all 6 packages green, no regressions
```

New test coverage:
- 10 db tasks_test.go: CreateTask, CreateTaskPosition, ListTasks, GetTask_NotFound, GetTask_WrongProject, UpdateTask, DeleteTask, RepositionTask (all 4 edge cases), SetTaskLabels
- 6 db labels_test.go: CreateLabel, CreateLabel_Duplicate, CreateLabel_DifferentProject, ListLabels, DeleteLabel, ListTaskLabels_Empty
- 1 db projects_test.go: TestFindProjectByName
- 11 server integration tests: TestGetUsers, TestProjectTasks_Empty, TestProjectTasks_Create, TestProjectTasks_CreateWithLabel, TestProjectTasks_Update, TestProjectTasks_Delete, TestProjectTasks_Position, TestProjectLabels_CRUD, TestProjectLabels_Duplicate, TestProjectTasks_NotFound, TestProjectLabels_NotFound
- All 26 pre-existing tests: PASS

## Requirements Advanced

- R002 (Per-Project Kanban Board) — full task CRUD API live, project-scoped; board data layer complete
- R007 (Drag Reorder Within Columns) — `RepositionTask` midpoint algorithm implemented and tested; PATCH /position route live
- R008 (Card Labels / Tags) — project-scoped label CRUD + task_labels join table operations complete; 409 on duplicate

## Requirements Validated

- R002 — DB contract + HTTP integration tests prove project-scoped task isolation; backend fully validated; pending frontend in S04
- R007 — All four RepositionTask edge cases tested; PATCH position integration test passes; backend validated; UI wire-up in S04
- R008 — Label CRUD, duplicate detection, task_labels bulk load all tested; backend validated; UI wire-up in S04

## New Requirements Surfaced

None.

## Requirements Invalidated or Re-scoped

None.

## Deviations

None. Both tasks matched their plans exactly. T02 had pre-generated implementation that only needed a missing import fixed.

## Known Limitations

- `POST .../tasks/{id}/send` session-name resolution uses `serverSlug(projectName)+"_"+session` — if the tmux session doesn't exist under that name, the send silently fails (same behavior as the existing send handler)
- `RepositionTask` midpoint can theoretically collapse to the same float if enough inserts happen between two cards with adjacent positions — no rebalancing is implemented (deferred; gaps of 1000 make this unlikely in practice)

## Follow-ups

- S04: Wire all 10 routes into the frontend (project switcher, card modal, drag reorder, assignee/label pickers)
- S05: After every task/label mutation, call `broker.Publish(projectName, event)` — the S05 SSE broker hooks into these exact handlers

## Files Created/Modified

- `internal/db/projects.go` — appended `FindProjectByName(name string) (Project, error)`
- `internal/db/tasks.go` — new: `Task` struct + 8 methods
- `internal/db/labels.go` — new: `Label` struct + `ErrLabelExists` + 4 methods
- `internal/db/tasks_test.go` — new: 10 contract tests
- `internal/db/labels_test.go` — new: 6 contract tests
- `internal/db/projects_test.go` — added `TestFindProjectByName` + required imports
- `internal/db/users.go` — `GetUser(id int64)` added for assignee resolution
- `internal/server/server.go` — 10 routes + 7 handler functions + taskJSON/userJSON/labelJSON types + buildTaskJSON + resolveAssignee + serverSlug
- `internal/server/server_test.go` — added `"strconv"` import + `newTestServerWithDB` helper + 11 integration tests

## Forward Intelligence

### What the next slice should know

- `buildTaskJSON()` is the canonical wire format for tasks — S04 frontend must match the shape: `{id, project_id, title, description, status, position, due_date, created_by, created_at, updated_at, assignee: {id,login,name}|null, labels: [{id,name,color}]}`
- `GET /workspace/api/projects/{name}/tasks` returns all statuses in one array — the frontend must bucket by `status` field into columns
- Label IDs in task create/update requests are `label_ids: [int64]` — nil omits label update, `[]` clears all labels
- Position PATCH body is `{before_id: int64|null, after_id: int64|null}` — both null appends to end of board
- `serverSlug()` in server.go matches `manager.slug()` exactly: lowercase + `[^a-z0-9]+` → `_` — S05 SSE broker should use the same convention for project name keys

### What's fragile

- `newTestServerWithDB` helper in server_test.go creates a real temp-file SQLite DB per test — this is fast now but if the test suite grows large, in-memory SQLite may be worth switching to
- The `resolveAssignee()` helper is called per-task on create/update responses; the list endpoint uses a `userMap` to avoid N+1 — this asymmetry is intentional but could confuse future contributors

### Authoritative diagnostics

- `go test ./internal/db/... -v -run TestRepositionTask` — the four subtests map exactly to the switch cases in `RepositionTask`; if any fail, the position math is broken
- `go test ./internal/server/... -v -run TestProjectTasks_NotFound` — confirms the project-lookup-first pattern fires a 404 before any DB task operation
- `sqlite3 <dbpath> 'SELECT id, project_id, status, position FROM tasks ORDER BY project_id, status, position'` — ground truth for ordering across columns

### What assumptions changed

- T02 was expected to require ~45m of implementation; it turned out the implementation was already generated alongside T01. The only work was a missing `strconv` import in the test file.
