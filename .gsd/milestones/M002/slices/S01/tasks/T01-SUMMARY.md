---
id: T01
parent: S01
milestone: M002
provides:
  - Idempotent ALTER TABLE migrations for parent_id and archived columns in applySchema
  - Extended Task struct with ParentID *int64 and Archived bool
  - Updated ListTasks(projectID int64, includeArchived bool) with conditional WHERE
  - Updated GetTask scanning parent_id and archived columns
  - Updated UpdateTask with archived bool and parentID *int64 sentinel (nil/0/N)
  - New CountChildren(parentID int64) function
  - New BulkCountChildren(taskIDs []int64) following ListTaskLabels bulk pattern
  - 7 new DB tests covering all new contracts
key_files:
  - internal/db/schema.go
  - internal/db/tasks.go
  - internal/db/tasks_test.go
  - internal/server/server.go
key_decisions:
  - UpdateTask parentID sentinel handled via Go switch before SQL (3 cases: nil=no-change, 0=NULL, N=set) to avoid SQLite driver issues with conditional SQL fragments
  - Used 3 separate db.Exec calls in UpdateTask switch rather than string-concatenated SQL to keep query readable and avoid injection risk
patterns_established:
  - BulkCountChildren follows ListTaskLabels exactly: early return on empty, dynamic IN placeholders, map result
  - ALTER TABLE migrations guarded by strings.Contains(err.Error(), "duplicate column name") — exact string per modernc sqlite3 v1.46.1
observability_surfaces:
  - applySchema returns fmt.Errorf("applySchema migration: %w", err) on unexpected migration errors — surfaces at server startup
  - Diagnostic: go test ./internal/db/... -count=1 -race -v -run TestSchemaIdempotent 2>&1 | grep -E 'PASS|FAIL|applySchema'
  - Diagnostic: sqlite3 <db_path> "PRAGMA table_info(tasks);" — confirms parent_id and archived columns present
duration: 25m
verification_result: passed
completed_at: 2026-03-14
blocker_discovered: false
---

# T01: DB layer — schema migration, struct, and query functions

**Added parent_id and archived columns via idempotent migrations, extended Task struct and all query paths, and added CountChildren/BulkCountChildren with full test coverage.**

## What Happened

Implemented all 6 steps of the task plan:

1. **schema.go**: Added `"strings"` import and idempotent migration loop after `db.Exec(schemaSQL)`. Two `ALTER TABLE` statements guarded by `duplicate column name` substring check. `applySchema` now returns `fmt.Errorf("applySchema migration: %w", err)` on unexpected errors.

2. **tasks.go struct**: Added `ParentID *int64` and `Archived bool` to `Task`. Updated both `ListTasks` and `GetTask` SELECT queries to include `parent_id, archived` and added those fields to every `Scan` call.

3. **tasks.go ListTasks**: Signature changed to `ListTasks(projectID int64, includeArchived bool)`. When `!includeArchived`, appends `AND archived = 0` to WHERE clause.

4. **tasks.go UpdateTask**: New signature `UpdateTask(..., archived bool, parentID *int64)`. Three-branch switch handles nil (no-change keeps `parent_id = parent_id`), `*parentID == 0` (sets `parent_id = NULL`), and nonzero (sets `parent_id = ?`).

5. **tasks.go new functions**: `CountChildren` — single COUNT query. `BulkCountChildren` — follows `ListTaskLabels` pattern exactly: empty-slice early return, dynamic IN placeholders, GROUP BY parent_id, returns `map[int64]int`.

6. **tasks_test.go**: Updated `d.ListTasks(p.ID)` → `d.ListTasks(p.ID, false)` and `UpdateTask(...nil, nil)` → `UpdateTask(...nil, nil, false, nil)` at existing call sites. Added 7 new tests: `TestListTasks_IncludeArchived`, `TestUpdateTask_Archived`, `TestUpdateTask_ParentID`, `TestCountChildren`, `TestBulkCountChildren`, `TestBulkCountChildren_Empty`, `TestSchemaIdempotent`.

**server.go**: Minimally patched both call sites (`ListTasks` and `UpdateTask`) to compile with new signatures. Full server wiring is T02's job.

## Verification

```
go test ./internal/db/... -count=1 -race -v
```
All 26 tests pass (19 existing + 7 new). Race detector clean.

Spot-checks:
- `TestSchemaIdempotent` — PASS: second applySchema call on populated DB returns nil
- `TestBulkCountChildren` — PASS: map[parent.ID]==2, map[child.ID] absent (==0)
- `TestBulkCountChildren_Empty` — PASS: nil input returns non-nil empty map, no error

```
go build ./...
```
BUILD OK — server.go compiles with minimal call-site patches.

## Diagnostics

- `applySchema migration:` prefix on error — visible in server startup log on unexpected migration failure
- `go test ./internal/db/... -count=1 -race -v -run TestSchemaIdempotent 2>&1 | grep -E 'PASS|FAIL|applySchema'` — confirms idempotency or shows error string
- `sqlite3 <db_path> "PRAGMA table_info(tasks);"` — shows parent_id (col 11, nullable) and archived (col 12, NOT NULL DEFAULT 0)

## Deviations

- server.go patched at two call sites (ListTasks, UpdateTask) with `false, nil` stubs to keep build clean. Not in T01 plan explicitly, but necessary to avoid breaking the build.

## Known Issues

- none

## Files Created/Modified

- `internal/db/schema.go` — added "strings" import and idempotent ALTER TABLE migration loop
- `internal/db/tasks.go` — complete rewrite with new struct fields, updated functions, CountChildren, BulkCountChildren
- `internal/db/tasks_test.go` — updated 2 call sites + 7 new tests
- `internal/server/server.go` — minimal call-site patches (ListTasks + UpdateTask) to maintain build
