---
id: S01
parent: M002
milestone: M002
provides:
  - Idempotent ALTER TABLE migrations for parent_id and archived columns in applySchema
  - Extended Task struct with ParentID *int64 and Archived bool
  - ListTasks(projectID int64, includeArchived bool) with conditional WHERE archived = 0
  - GetTask scanning parent_id and archived columns
  - UpdateTask with archived bool and parentID *int64 sentinel (nil/0/N)
  - CountChildren(parentID int64) single-count query
  - BulkCountChildren(taskIDs []int64) following ListTaskLabels bulk pattern exactly
  - taskJSON wire format with parent_id (int|null), archived (bool), child_count (int)
  - buildTaskJSON(t db.Task, assignee *userJSON, labels []db.Label, childCount int) signature
  - GET /tasks?include_archived=true query param support
  - PUT /tasks/{id} accepting Archived *bool and ParentID *int64 with nil-preservation
  - SSE task_updated events carry full taskJSON including archived/parent_id/child_count
requires: []
affects:
  - S03 (parent/child UI consumes parent_id, child_count wire format)
  - S05 (agent integration reads task status/id; task state machine defined here)
key_files:
  - internal/db/schema.go
  - internal/db/tasks.go
  - internal/db/tasks_test.go
  - internal/server/server.go
  - internal/server/server_test.go
key_decisions:
  - UpdateTask parentID sentinel: nil=no-change, 0=clear (NULL), N=set — handled via Go switch before SQL
  - PUT Archived nil-preservation: read existing task first, pass current value to UpdateTask when req.Archived==nil
  - include_archived param is exact case-sensitive string "true"
  - BulkCountChildren follows ListTaskLabels exactly — empty-slice early return, dynamic IN placeholders, GROUP BY, returns map
  - ALTER TABLE guards use strings.Contains(err.Error(), "duplicate column name") per modernc sqlite3 v1.46.1
patterns_established:
  - BulkCountChildren follows ListTaskLabels pattern: empty-slice early return, dynamic IN placeholders, GROUP BY parent_id, map result
  - GET handler: taskIDs slice built once for both ListTaskLabels and BulkCountChildren
  - POST always passes childCount=0 — new task cannot have children
  - PUT nil-merges Archived before UpdateTask — read-then-write pattern for nil-sentinel fields
observability_surfaces:
  - applySchema returns fmt.Errorf("applySchema migration: %w", err) on unexpected migration errors — surfaces at server startup
  - HTTP 500 log prefix "handleProjectTasks GET: BulkCountChildren:" on bulk count failure
  - HTTP 500 log prefix "handleProjectTask PUT: CountChildren:" on single count failure
  - HTTP 500 log prefix "handleProjectTask PUT: GetTask:" when archived read-before-write fails
  - Diagnostic: go test ./internal/db/... -count=1 -race -v -run TestSchemaIdempotent 2>&1 | grep -E 'PASS|FAIL|applySchema'
  - Diagnostic: sqlite3 <db_path> "PRAGMA table_info(tasks);" — confirms parent_id (nullable) and archived (NOT NULL DEFAULT 0)
  - Diagnostic: curl .../tasks | jq '.[].child_count' — all 0 on fresh DB
  - Diagnostic: curl .../tasks?include_archived=true | jq '[.[] | {id,archived}]'
drill_down_paths:
  - .gsd/milestones/M002/slices/S01/tasks/T01-SUMMARY.md
  - .gsd/milestones/M002/slices/S01/tasks/T02-SUMMARY.md
duration: 45m
verification_result: passed
completed_at: 2026-03-14
---

# S01: Task Data Model Evolution

**Added parent_id and archived to the tasks schema, wired them through the full DB→HTTP stack, and proved the contracts with 11 new tests — all green under race detector.**

## What Happened

Two tasks, both delivered clean.

**T01 (DB layer, 25m):** Extended `applySchema` with idempotent ALTER TABLE migrations for `parent_id` (nullable INTEGER FK to tasks) and `archived` (NOT NULL INTEGER DEFAULT 0). Both are guarded by the `duplicate column name` substring check from modernc sqlite3 v1.46.1 — a second `applySchema` call on an already-migrated DB returns nil. Extended the `Task` struct with `ParentID *int64` and `Archived bool`, updated both SELECT query paths (`ListTasks`, `GetTask`) to scan the new columns. Changed `ListTasks` to `ListTasks(projectID int64, includeArchived bool)` — appends `AND archived = 0` when false. Extended `UpdateTask` with a three-branch parentID switch (nil=no-change, 0=NULL, N=set). Added `CountChildren` and `BulkCountChildren` following the established `ListTaskLabels` bulk pattern exactly. Added 7 new DB tests. As a build-fix side effect, patched the two `server.go` call sites with stub arguments.

**T02 (Server layer, 20m):** Extended `taskJSON` with `ParentID *int64`, `Archived bool`, `ChildCount int`. Updated `buildTaskJSON` to accept a `childCount int` param (three call sites: GET loop, POST, PUT). Wired `BulkCountChildren` into the GET handler using the already-built `taskIDs` slice. Wired `CountChildren` into the PUT response. Added nil-preservation for `Archived` in PUT: when `req.Archived == nil`, reads existing task first to avoid accidentally clearing archived on unrelated updates. Wired `include_archived` query param into `ListTasks`. Added 4 HTTP contract tests covering new-task fields, archive round-trip, parent/child count, and SSE payload.

## Verification

All named slice-plan tests pass:

```
go test ./internal/db/... -count=1 -race -run "TestListTasks_IncludeArchived|TestCountChildren|TestBulkCountChildren|TestSchemaIdempotent"
# PASS: TestListTasks_IncludeArchived, TestCountChildren, TestBulkCountChildren, TestBulkCountChildren_Empty, TestSchemaIdempotent

go test ./internal/server/... -count=1 -race -run "TestProjectTasks_Archive|TestProjectTasks_ParentChild|TestProjectTasks_ArchiveSSE"
# PASS: TestProjectTasks_Archive, TestProjectTasks_ParentChild, TestProjectTasks_ArchiveSSE

go test ./... -count=1 -race
# 7 packages, 0 failures, race detector clean
```

Idempotency diagnostic: `grep -E 'PASS|FAIL|applySchema'` on `TestSchemaIdempotent` output shows only `PASS` — no error string.

## Requirements Advanced

- No new active requirements introduced. S01 is foundational infrastructure for S03 (parent/child UI) and S05 (agent integration).

## Requirements Validated

- None newly validated in S01 directly. S01 extends the data model to enable S03 and S05, which own their own requirement validations.

## New Requirements Surfaced

- none

## Requirements Invalidated or Re-scoped

- none

## Deviations

- `server.go` patched at two call sites (ListTasks, UpdateTask) in T01 to keep build clean. Not explicit in T01 plan but necessary — compiler errors would block `go build ./...` check. Resolved properly in T02.
- `TestProjectTasks_Create_NewFields` added as a new test rather than modifying `TestProjectTasks_Create` — avoids disrupting existing test while satisfying the new-fields must-have assertion.

## Known Limitations

- Archive toggle in the board UI is not yet implemented — S01 delivers only the API and wire format. Board UI changes land in S03.
- `parent_id` can be set via PUT but the UI to assign parents (picker in modal, child count badge on cards) is S03's job.
- No cascade behavior on parent deletion — deleting a parent task leaves children with a dangling `parent_id`. Acceptable for now; S03 will enforce UI constraints.

## Follow-ups

- S03: parent/child UI — child count badge, subtask list in modal, parent picker, "Add Subtask" button
- S05: agent integration reads `status` and `id` from the wire format to compute auto-advance target column

## Files Created/Modified

- `internal/db/schema.go` — added "strings" import and idempotent ALTER TABLE migration loop
- `internal/db/tasks.go` — extended Task struct, updated ListTasks/GetTask/UpdateTask, added CountChildren/BulkCountChildren
- `internal/db/tasks_test.go` — updated 2 existing call sites + 7 new tests
- `internal/server/server.go` — taskJSON extended; buildTaskJSON signature updated; GET/POST/PUT handlers wired; include_archived param
- `internal/server/server_test.go` — 4 new contract tests: Create_NewFields, Archive, ParentChild, ArchiveSSE

## Forward Intelligence

### What the next slice should know

- The `parent_id` / `archived` wire format is stable. S03 can consume `parent_id` (nullable int), `archived` (bool), `child_count` (int) directly from GET /tasks responses.
- `BulkCountChildren` is called in the GET handler — child counts are always present in the list response. S03 does not need a separate request to get counts.
- `PUT /tasks/{id}` with `{"parent_id": 0}` clears the parent (sets NULL). `{"parent_id": N}` sets it. Omitting `parent_id` (nil in JSON) leaves it unchanged. This sentinel is handled in `UpdateTask` before hitting SQL.
- `PUT /tasks/{id}` with `{"archived": true}` is idempotent. SSE `task_updated` fires on every PUT, including archive ops — board clients will receive the event and can filter accordingly.
- `include_archived=true` is case-sensitive. Any other value (including "True", "TRUE") is treated as false.

### What's fragile

- The parentID sentinel in `UpdateTask` depends on three separate `db.Exec` calls (one per branch of the switch). If the SQL in any branch drifts from the rest of the UPDATE statement, the archived/title/status columns will silently not update for that branch. The switch branches are not DRY — a future edit must update all three.
- `GetTask` is called in the PUT handler's nil-preservation path for `Archived`. If `GetTask` fails (task deleted between GET and PUT), the handler returns 500. This is a TOCTOU window — acceptable for now, but worth noting for S05's auto-advance path.

### Authoritative diagnostics

- `go test ./internal/db/... -count=1 -race -v -run TestSchemaIdempotent 2>&1 | grep -E 'PASS|FAIL|applySchema'` — absence of `applySchema migration:` string confirms clean migration path
- `sqlite3 <db_path> "PRAGMA table_info(tasks);"` — authoritative proof that columns exist in the live DB (not just in tests)
- `curl -s .../tasks | jq '.[0]'` — shows full wire format including parent_id/archived/child_count on a real running server

### What assumptions changed

- Original plan: UpdateTask parentID sentinel handled "via Go switch before SQL (3 cases)". Actual: 3 separate db.Exec calls (one per branch), not a single SQL with conditional fragments. This was necessary to avoid SQLite driver issues with dynamic SQL construction — the T01 summary documents this explicitly.
- Original plan called for updating `TestProjectTasks_Create`; actual implementation added a new `TestProjectTasks_Create_NewFields` test instead — existing test left intact.
