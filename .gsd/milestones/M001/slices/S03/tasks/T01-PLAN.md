---
estimated_steps: 7
estimated_files: 5
---

# T01: DB layer — tasks, labels, FindProjectByName

**Slice:** S03 — Kanban v2 Backend
**Milestone:** M001

## Description

Build the entire DB contract for S03 before any server code touches it. Add `FindProjectByName` to `db/projects.go`, then write `db/tasks.go` and `db/labels.go` with full method sets and contract tests. Lock the API surface first — T02 depends on these exact signatures.

This task produces no HTTP routes. It is independently verifiable with `go test ./internal/db/...`.

## Steps

1. **Add `FindProjectByName` to `internal/db/projects.go`** — `QueryRow` returning the `Project` struct; return the raw error from `Scan` so callers can use `errors.Is(err, sql.ErrNoRows)`.

2. **Write `internal/db/tasks.go`** with:
   - `Task` struct: `ID int64`, `ProjectID int64`, `Title string`, `Description string`, `Status string`, `Position float64`, `AssigneeID *int64`, `DueDate *string`, `CreatedBy *int64`, `CreatedAt int64`, `UpdatedAt int64`
   - `CreateTask(projectID int64, title, description, status string, assigneeID *int64, dueDate *string, createdBy *int64) (Task, error)` — position = `COALESCE(MAX(position), 0) + 1000` scoped to `(project_id, status)`; returns full row via `GetTask`
   - `ListTasks(projectID int64) ([]Task, error)` — `ORDER BY position ASC`; does NOT load labels (that's the server's responsibility to merge)
   - `GetTask(id, projectID int64) (Task, error)` — scoped to project; returns `sql.ErrNoRows` on miss
   - `UpdateTask(id, projectID int64, title, description, status string, assigneeID *int64, dueDate *string) (Task, error)` — sets `updated_at = unixepoch()` explicitly; returns updated row
   - `DeleteTask(id, projectID int64) error` — scoped to project
   - `RepositionTask(id, projectID int64, beforeID, afterID *int64) error` — four cases: (a) both nil → append to max+1000; (b) beforeID only → position = afterID.position/2 (wait, correct: beforeID=nil means no card before, so prepend → position = target.position/2); (c) afterID only → position = beforeID.position + 1000; (d) both → midpoint of before.position and after.position. Sets `updated_at = unixepoch()`.
     - **Edge case naming**: `beforeID` is the card that comes before the target in the final order; `afterID` is the card that comes after. So: prepend (beforeID=nil, afterID set) → target.position = afterCard.position/2; append-after-specific (afterID=nil, beforeID set) → target.position = beforeCard.position + 1000; between (both set) → midpoint.
   - `SetTaskLabels(taskID int64, labelIDs []int64) error` — DELETE all from `task_labels WHERE task_id=?` then INSERT each `(task_id, label_id)` in a transaction
   - `GetTaskLabels(taskID int64) ([]Label, error)` — JOIN with labels table

3. **Write `internal/db/labels.go`** with:
   - `Label` struct: `ID int64`, `ProjectID int64`, `Name string`, `Color string`
   - `CreateLabel(projectID int64, name, color string) (Label, error)` — INSERT OR IGNORE + SELECT; if INSERT was a no-op (name already exists in project), the SELECT still returns the existing row. To detect duplicate for HTTP 409: check `sql.Result.RowsAffected()` after INSERT — if 0, return a sentinel error `ErrLabelExists`
   - `ListLabels(projectID int64) ([]Label, error)` — `ORDER BY id`
   - `DeleteLabel(id, projectID int64) error` — scoped to project; cascades to `task_labels` automatically via FK
   - `ListTaskLabels(projectIDs []int64) (map[int64][]Label, error)` — bulk load for the task list endpoint; query `task_labels JOIN labels` for all task IDs; build `map[taskID][]Label` in memory. Note: parameter is task IDs (not project IDs) — query is `WHERE task_id IN (...)`. Handle empty slice gracefully (return empty map, no query).

4. **Write `internal/db/tasks_test.go`** covering:
   - `TestCreateTask` — creates task, asserts all fields including auto-position 1000
   - `TestCreateTaskPosition` — two tasks in same column → positions 1000, 2000; two tasks in different columns → both start at 1000
   - `TestListTasks` — ordered by position
   - `TestGetTask_NotFound` — returns `sql.ErrNoRows`
   - `TestGetTask_WrongProject` — task exists but different project → `sql.ErrNoRows`
   - `TestUpdateTask` — mutates fields, checks `updated_at` changes
   - `TestDeleteTask` — task gone after delete; cascade clears `task_labels`
   - `TestRepositionTask` — tests all four edge cases
   - `TestSetTaskLabels` — replace labels atomically; calling again replaces, not appends
   - All tests use `openTestDB(t)` + create a project first (tasks have FK to projects)

5. **Write `internal/db/labels_test.go`** covering:
   - `TestCreateLabel` — happy path, correct fields
   - `TestCreateLabel_Duplicate` — second create with same name returns `ErrLabelExists`
   - `TestCreateLabel_DifferentProject` — same name in different project is allowed
   - `TestListLabels` — ordered by id
   - `TestDeleteLabel` — label gone; associated `task_labels` rows cascade-deleted
   - `TestListTaskLabels_Empty` — empty input returns empty map, no panic

6. **Add `TestFindProjectByName` to `internal/db/projects_test.go`** — hit and miss cases.

7. **Run tests:** `go test ./internal/db/... -v -count=1` — all pass including pre-existing 14 tests.

## Must-Haves

- [ ] `FindProjectByName` returns raw `sql.ErrNoRows` unwrapped enough for `errors.Is` to match
- [ ] `Task` struct uses `*int64` for `AssigneeID`, `CreatedBy` and `*string` for `DueDate` (nullable)
- [ ] `CreateTask` computes position as `COALESCE(MAX(position), 0) + 1000` scoped to `(project_id, status)` — not global max
- [ ] `RepositionTask` handles all four edge cases explicitly with correct midpoint math
- [ ] `SetTaskLabels` runs DELETE + INSERT in a transaction — no partial state
- [ ] `CreateLabel` returns `ErrLabelExists` sentinel (not a raw SQLite error) on duplicate name within project
- [ ] `ListTaskLabels` accepts task IDs (not project IDs), handles empty slice without querying
- [ ] `updated_at = unixepoch()` set in `UpdateTask` and `RepositionTask` via explicit SQL
- [ ] All tests use `openTestDB(t)` with real temp-file DBs (not `:memory:`)
- [ ] `go test ./internal/db/... -count=1` fully green (existing 14 + new tests)

## Verification

- `go test ./internal/db/... -v -count=1` — all tests pass, no skips
- `go test ./... -count=1` — no regressions in other packages

## Observability Impact

- Signals added: `ErrLabelExists` sentinel error exported from `internal/db` — handler in T02 uses `errors.Is(err, db.ErrLabelExists)` to emit HTTP 409 without inspecting SQLite error codes
- How a future agent inspects: `sqlite3 data.db 'SELECT * FROM tasks ORDER BY position'` and `sqlite3 data.db 'SELECT * FROM task_labels'`

## Inputs

- `internal/db/db.go` — `*DB` type, `openTestDB(t)` helper (package-private, available to same-package tests)
- `internal/db/schema.go` — all 5 tables already defined; `tasks` has `position REAL`, `assignee_id`, `due_date`, `created_by`; `task_labels` has `ON DELETE CASCADE`
- `internal/db/projects.go` — `FindOrCreateProject` for test setup; extend here with `FindProjectByName`
- S01 Forward Intelligence: `SetMaxOpenConns(1)` is intentional; `openTestDB` uses real temp files; `INSERT OR IGNORE + SELECT` is the canonical pattern

## Expected Output

- `internal/db/projects.go` — extended with `FindProjectByName(name string) (Project, error)`
- `internal/db/tasks.go` — new: `Task` struct + `CreateTask`, `ListTasks`, `GetTask`, `UpdateTask`, `DeleteTask`, `RepositionTask`, `SetTaskLabels`, `GetTaskLabels`
- `internal/db/labels.go` — new: `Label` struct + `ErrLabelExists` + `CreateLabel`, `ListLabels`, `DeleteLabel`, `ListTaskLabels`
- `internal/db/tasks_test.go` — new: 9+ test functions covering CRUD, position, labels
- `internal/db/labels_test.go` — new: 5+ test functions covering CRUD, duplicate, cascade
- All 14 pre-existing db tests still pass
