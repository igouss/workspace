---
estimated_steps: 6
estimated_files: 3
---

# T01: DB layer — schema migration, struct, and query functions

**Slice:** S01 — Task Data Model Evolution
**Milestone:** M002

## Description

Add `parent_id INTEGER REFERENCES tasks(id)` and `archived INTEGER NOT NULL DEFAULT 0` to the
`tasks` table via idempotent `ALTER TABLE` migrations in `applySchema`. Extend `db.Task`,
`ListTasks`, `GetTask`, `UpdateTask`, and add `CountChildren`/`BulkCountChildren`. Update
existing tests to compile and add new tests proving the new contracts.

## Steps

1. **`internal/db/schema.go`** — after `db.Exec(schemaSQL)`, add migrations slice and loop:
   ```go
   migrations := []string{
       `ALTER TABLE tasks ADD COLUMN parent_id INTEGER REFERENCES tasks(id)`,
       `ALTER TABLE tasks ADD COLUMN archived  INTEGER NOT NULL DEFAULT 0`,
   }
   for _, m := range migrations {
       if _, err := db.Exec(m); err != nil {
           if strings.Contains(err.Error(), "duplicate column name") {
               continue
           }
           return fmt.Errorf("applySchema migration: %w", err)
       }
   }
   ```
   Add `"strings"` to imports.

2. **`internal/db/tasks.go`** — struct and scans:
   - Add `ParentID *int64` and `Archived bool` to `Task` struct
   - Add `parent_id, archived` to SELECT in `ListTasks` and `GetTask`; add `&t.ParentID, &t.Archived` to every `Scan` call
   - Change `ListTasks` signature to `ListTasks(projectID int64, includeArchived bool)`; add `AND archived = 0` to WHERE when `!includeArchived`

3. **`internal/db/tasks.go`** — extend `UpdateTask`:
   - New signature: `UpdateTask(id, projectID int64, title, description, status string, assigneeID *int64, dueDate *string, archived bool, parentID *int64) (Task, error)`
   - SQL for `parent_id`: handle sentinel in Go before query — if `parentID == nil`, keep existing `parent_id` (`parent_id = parent_id`); if `*parentID == 0`, set NULL; else set `*parentID`
   - Add `archived = ?` to SET clause

4. **`internal/db/tasks.go`** — add new functions:
   ```go
   func (db *DB) CountChildren(parentID int64) (int, error)
   func (db *DB) BulkCountChildren(taskIDs []int64) (map[int64]int, error)
   ```
   `BulkCountChildren`: follow `ListTaskLabels` exactly — early return on empty slice, dynamic `IN (?,?...)` placeholders, `GROUP BY parent_id` query returning `map[int64]int`.

5. **`internal/db/tasks_test.go`** — update existing call sites:
   - `d.ListTasks(p.ID)` → `d.ListTasks(p.ID, false)` (all existing call sites)
   - `d.UpdateTask(task.ID, p.ID, "Updated", "new desc", "in_progress", nil, nil)` → add `false, nil` params

6. **`internal/db/tasks_test.go`** — add new tests:
   - `TestListTasks_IncludeArchived`: create 2 tasks, archive one via direct DB exec, verify ListTasks(p.ID, false) returns 1, ListTasks(p.ID, true) returns 2
   - `TestUpdateTask_Archived`: create task, update with archived=true, verify Archived==true in returned struct
   - `TestUpdateTask_ParentID`: create parent + child tasks, update child with parentID=&parent.ID, verify ParentID set; update with parentID=&zero (0), verify ParentID nil
   - `TestCountChildren`: create parent, create 2 children with parent_id set via UpdateTask, assert CountChildren(parent.ID)==2
   - `TestBulkCountChildren`: create parent with 2 children, call BulkCountChildren([]int64{parent.ID, child.ID}), assert map[parent.ID]==2, map[child.ID]==0 (or absent)
   - `TestBulkCountChildren_Empty`: call BulkCountChildren(nil), assert empty map, no error
   - `TestSchemaIdempotent`: open DB, call applySchema a second time directly, verify no error

## Must-Haves

- [ ] `ALTER TABLE` migrations guarded by `strings.Contains(err.Error(), "duplicate column name")` — exact string match per modernc v1.46.1
- [ ] `archived INTEGER NOT NULL DEFAULT 0` — NOT NULL + DEFAULT required for ALTER TABLE on populated DB
- [ ] Both new columns in SELECT and Scan for `ListTasks` AND `GetTask` — omitting either causes silent zero-values
- [ ] `ListTasks` `includeArchived=false` adds `AND archived = 0` to WHERE; `includeArchived=true` returns all
- [ ] `BulkCountChildren` returns empty map (not nil, not error) on empty input — matches `ListTaskLabels` contract
- [ ] `UpdateTask` parentID sentinel: nil = no change, 0 = clear (→ NULL), nonzero = set — handled in Go before SQL
- [ ] `TestOpenCreatesSchema` still passes (table count still 5 — ALTER TABLE does not create tables)
- [ ] All existing tests compile and pass after signature changes

## Verification

- `go test ./internal/db/... -count=1 -race` — full DB package, all tests green
- Spot-check: `go test ./internal/db/... -count=1 -race -v -run TestSchemaIdempotent` — prints PASS, no error
- Spot-check: `go test ./internal/db/... -count=1 -race -v -run TestBulkCountChildren` — correct map values

## Observability Impact

- Signals added/changed: `applySchema` now returns `fmt.Errorf("applySchema migration: %w", err)` on unexpected migration errors — visible at server startup
- How a future agent inspects this: `sqlite3 <db_path> "PRAGMA table_info(tasks);"` — shows parent_id and archived columns; `go test ./internal/db/... -v -run TestSchema` traces migration path
- Failure state exposed: non-duplicate-column migration error surfaces immediately at startup (not silently deferred)

## Inputs

- `internal/db/schema.go` — current `applySchema` function; add migration loop after `db.Exec(schemaSQL)`
- `internal/db/tasks.go` — current `Task` struct, `ListTasks`, `GetTask`, `UpdateTask`; all need column additions
- `internal/db/labels.go` — `ListTaskLabels` function; exact pattern to replicate for `BulkCountChildren`
- `internal/db/tasks_test.go` — existing tests that call `ListTasks` and `UpdateTask`; update call sites

## Expected Output

- `internal/db/schema.go` — `applySchema` with idempotent migration loop; `"strings"` import added
- `internal/db/tasks.go` — `Task` struct with `ParentID`, `Archived`; updated `ListTasks`, `GetTask`, `UpdateTask`; new `CountChildren`, `BulkCountChildren`
- `internal/db/tasks_test.go` — updated call sites + 7 new tests covering all new contracts
- `go test ./internal/db/... -count=1 -race` exits 0
