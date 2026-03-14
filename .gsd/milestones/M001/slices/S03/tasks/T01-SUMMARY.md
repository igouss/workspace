---
id: T01
parent: S03
milestone: M001
provides:
  - db.FindProjectByName — returns raw sql.ErrNoRows for errors.Is callers
  - db.Task struct + 8 methods (CreateTask, ListTasks, GetTask, UpdateTask, DeleteTask, RepositionTask, SetTaskLabels, GetTaskLabels)
  - db.Label struct + ErrLabelExists sentinel + 4 methods (CreateLabel, ListLabels, DeleteLabel, ListTaskLabels)
key_files:
  - internal/db/projects.go
  - internal/db/tasks.go
  - internal/db/labels.go
  - internal/db/tasks_test.go
  - internal/db/labels_test.go
  - internal/db/projects_test.go
key_decisions:
  - ErrLabelExists sentinel exported from internal/db — T02 uses errors.Is(err, db.ErrLabelExists) for HTTP 409
  - ListTaskLabels accepts task IDs (not project IDs); empty slice returns empty map without querying
  - RepositionTask all four edge cases explicit in switch statement with correct midpoint math
  - SetTaskLabels uses BEGIN/COMMIT transaction — DELETE all then INSERT each, no partial state
  - CreateTask position scoped to (project_id, status) via subquery COALESCE(MAX(position), 0)+1000
patterns_established:
  - INSERT OR IGNORE + RowsAffected() check → sentinel error (no raw SQLite codes in callers)
  - Raw sql.ErrNoRows returned unwrapped from QueryRow.Scan for errors.Is compatibility
  - updated_at = unixepoch() set explicitly in SQL UPDATE (not via Go time.Now())
  - Bulk label load: single JOIN query + in-memory map[taskID][]Label merge (no N+1)
observability_surfaces:
  - "go test ./internal/db/... -v -run TestRepositionTask 2>&1 — isolate position edge-case failures"
  - "go test ./internal/db/... -v -run TestCreateLabel_Duplicate 2>&1 — verify ErrLabelExists sentinel"
  - "sqlite3 <dbpath> 'SELECT * FROM tasks ORDER BY position' — inspect task ordering"
  - "sqlite3 <dbpath> 'SELECT * FROM task_labels' — inspect label assignments"
duration: ~15m
verification_result: passed
completed_at: 2026-03-13
blocker_discovered: false
---

# T01: DB layer — tasks, labels, FindProjectByName

**Shipped complete DB contract for S03: 8 task methods + 4 label methods + FindProjectByName — 30/30 tests pass including all 14 pre-existing.**

## What Happened

Added `FindProjectByName` to `projects.go` (single QueryRow, raw error returned so callers get `sql.ErrNoRows` directly for `errors.Is`).

Created `tasks.go` with `Task` struct (all nullable fields as pointer types: `*int64` for AssigneeID/CreatedBy, `*string` for DueDate). Position computed as `COALESCE(MAX(position), 0) + 1000` scoped to `(project_id, status)` via inline subquery — correctly independent per column. `RepositionTask` handles all four edge cases in a switch: both-nil (append to global max+1000), beforeID-nil (prepend: afterCard.position/2), afterID-nil (append-after: beforeCard.position+1000), both-set (midpoint). `SetTaskLabels` wraps DELETE+INSERT in a transaction.

Created `labels.go` with `ErrLabelExists` sentinel (plain `errors.New`). `CreateLabel` uses INSERT OR IGNORE + `RowsAffected()` check — if 0, returns sentinel without touching SQLite error codes. `ListTaskLabels` builds an IN clause dynamically; empty/nil slice returns empty map immediately without querying.

All test files use `openTestDB(t)` with real temp-file DBs. `createTestProject` helper defined in `tasks_test.go` is visible to `labels_test.go` since both are `package db`.

## Verification

```
go test ./internal/db/... -v -count=1   # 30/30 PASS
go test ./... -count=1                   # all packages green, no regressions
```

Test breakdown:
- 9 pre-existing db_test.go tests: PASS
- 6 pre-existing projects_test.go tests + 1 new (TestFindProjectByName): PASS
- 10 tasks_test.go tests (CreateTask, CreateTaskPosition, ListTasks, GetTask_NotFound, GetTask_WrongProject, UpdateTask, DeleteTask, RepositionTask, SetTaskLabels): PASS
- 6 labels_test.go tests (CreateLabel, CreateLabel_Duplicate, CreateLabel_DifferentProject, ListLabels, DeleteLabel, ListTaskLabels_Empty): PASS

## Diagnostics

- `go test ./internal/db/... -v -run TestRepositionTask` — verifies all four position edge cases
- `go test ./internal/db/... -v -run TestCreateLabel_Duplicate` — confirms ErrLabelExists sentinel fires (not raw SQLite error)
- `sqlite3 <dbpath> 'SELECT id, status, position FROM tasks ORDER BY position'` — inspect ordering
- `sqlite3 <dbpath> 'SELECT * FROM task_labels'` — inspect label assignments post-SetTaskLabels

## Deviations

None. Implementation matched the plan exactly.

## Known Issues

None.

## Files Created/Modified

- `internal/db/projects.go` — appended `FindProjectByName(name string) (Project, error)`
- `internal/db/tasks.go` — new: `Task` struct + 8 methods
- `internal/db/labels.go` — new: `Label` struct + `ErrLabelExists` + 4 methods
- `internal/db/tasks_test.go` — new: 10 contract tests
- `internal/db/labels_test.go` — new: 6 contract tests
- `internal/db/projects_test.go` — added `database/sql`/`errors` imports + `TestFindProjectByName`
