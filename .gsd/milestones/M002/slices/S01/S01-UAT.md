# S01: Task Data Model Evolution — UAT

**Milestone:** M002
**Written:** 2026-03-14

## UAT Type

- UAT mode: artifact-driven
- Why this mode is sufficient: S01 is a pure backend data model slice — schema migration, DB functions, and HTTP handlers. No UI was built. Contract tests exercise the full HTTP round-trip including SSE payloads. The "Proof Level" in the slice plan is explicitly "contract" and "no human/UAT required" — but this script documents the verifiable evidence for each must-have for future auditors and for downstream slices (S03, S05) that consume this wire format.

## Preconditions

- Go toolchain available (`go version` returns 1.25+)
- No live server required — all tests use `httptest`
- SQLite DB at `~/.local/share/workspace-manager/data.db` for live-server diagnostics (optional)
- Run from project root: `/home/elendal/IdeaProjects/workspace`

## Smoke Test

```bash
go test ./... -count=1 -race
```

Expected: all 7 packages PASS, race detector clean, no output containing "FAIL".

## Test Cases

### 1. Schema Idempotency — double applySchema on populated DB

```bash
go test ./internal/db/... -count=1 -race -v -run TestSchemaIdempotent
```

1. Test opens a fresh in-memory SQLite DB and calls `applySchema` — creates schema with original columns.
2. Inserts a project and task row (populates the DB so it's not empty).
3. Calls `applySchema` again on the same open DB.
4. **Expected:** second call returns nil (no error). No `applySchema migration:` string in output. The `parent_id` and `archived` columns exist in the schema.

Diagnostic: `go test ./internal/db/... -count=1 -race -v -run TestSchemaIdempotent 2>&1 | grep -E 'PASS|FAIL|applySchema'` — must show only `PASS`, no error string.

### 2. Archived Filter — default list omits archived tasks

```bash
go test ./internal/db/... -count=1 -race -v -run TestListTasks_IncludeArchived
```

1. Create two tasks. Archive task A via `UpdateTask(..., archived=true, parentID=nil)`.
2. Call `ListTasks(projectID, false)` — include_archived = false.
3. **Expected:** result contains only task B. Task A (archived=true) is absent.
4. Call `ListTasks(projectID, true)` — include_archived = true.
5. **Expected:** result contains both task A and task B.

### 3. Archive Round-Trip — HTTP PUT archive, GET omits, GET with param returns

```bash
go test ./internal/server/... -count=1 -race -v -run TestProjectTasks_Archive
```

1. POST `/workspace/api/projects/test/tasks` — create task "Alpha".
2. GET `/workspace/api/projects/test/tasks` — task present, `archived: false`.
3. PUT `/workspace/api/projects/test/tasks/{id}` with body `{"archived": true}`.
4. **Expected:** PUT response status 200, body contains `"archived": true`, `"child_count": 0`.
5. GET `/workspace/api/projects/test/tasks` (no query param).
6. **Expected:** response is `[]` — archived task omitted from default list.
7. GET `/workspace/api/projects/test/tasks?include_archived=true`.
8. **Expected:** task appears in list with `"archived": true`.

### 4. Archive SSE — task_updated event carries archived:true

```bash
go test ./internal/server/... -count=1 -race -v -run TestProjectTasks_ArchiveSSE
```

1. Subscribe to SSE stream: GET `/workspace/api/projects/test/events` with `Accept: text/event-stream`.
2. POST a task to create it.
3. PUT with `{"archived": true}` on the created task.
4. **Expected:** SSE stream receives a `task_updated` event. The event data parses as JSON with `"archived": true` and `"child_count": 0`.

### 5. New Task Fields — POST response includes archived:false, parent_id:null, child_count:0

```bash
go test ./internal/server/... -count=1 -race -v -run TestProjectTasks_Create_NewFields
```

1. POST `/workspace/api/projects/test/tasks` with `{"title": "New Task", "status": "planning"}`.
2. **Expected:** response body JSON contains:
   - `"archived": false`
   - `"parent_id": null`
   - `"child_count": 0`
3. GET `/workspace/api/projects/test/tasks`.
4. **Expected:** the task in the list also has `archived: false`, `parent_id: null`, `child_count: 0`.

### 6. Child Count — GET list shows child_count:1 after child created

```bash
go test ./internal/server/... -count=1 -race -v -run TestProjectTasks_ParentChild
```

1. POST task "Parent" — receive parent task ID.
2. POST task "Child" — receive child task ID.
3. PUT `/workspace/api/projects/test/tasks/{childID}` with body `{"parent_id": <parentID>}`.
4. **Expected:** PUT response has `"parent_id": <parentID>`.
5. GET `/workspace/api/projects/test/tasks`.
6. **Expected:** the parent task entry has `"child_count": 1`. The child task has `"parent_id": <parentID>`, `"child_count": 0`.

### 7. CountChildren — DB layer single and bulk counts correct

```bash
go test ./internal/db/... -count=1 -race -v -run "TestCountChildren|TestBulkCountChildren"
```

1. `TestCountChildren`: create parent + 2 children. Call `CountChildren(parentID)`.
   - **Expected:** returns 2, nil.
2. `TestBulkCountChildren`: create parent + 2 children. Call `BulkCountChildren([]int64{parentID, childID1, childID2})`.
   - **Expected:** map contains `map[parentID] == 2`. `childID1` and `childID2` absent from map (zero children). No error.
3. `TestBulkCountChildren_Empty`: call `BulkCountChildren(nil)`.
   - **Expected:** returns non-nil empty map (not nil), no error.

### 8. UpdateTask ParentID Sentinel — nil/0/N behavior

```bash
go test ./internal/db/... -count=1 -race -v -run TestUpdateTask_ParentID
```

1. Create parent and child tasks.
2. Set child's parent: `UpdateTask(child.ID, ..., parentID=&parentID)`.
   - **Expected:** GetTask returns child with `ParentID == &parentID`.
3. Clear child's parent: `UpdateTask(child.ID, ..., parentID=&zero)` where zero = 0.
   - **Expected:** GetTask returns child with `ParentID == nil`.
4. Set parent again; then call `UpdateTask(child.ID, ..., parentID=nil)` (nil pointer, not &0).
   - **Expected:** GetTask still returns child with the previously set `ParentID` — nil means no change.

### 9. UpdateTask Archived — toggle preserved on unrelated update

```bash
go test ./internal/db/... -count=1 -race -v -run TestUpdateTask_Archived
```

1. Create a task; call `UpdateTask(..., archived=true, parentID=nil)`.
   - **Expected:** GetTask returns `Archived == true`.
2. Call `UpdateTask(..., archived=false, parentID=nil)` (unarchive).
   - **Expected:** GetTask returns `Archived == false`.

## Edge Cases

### include_archived case sensitivity

1. GET `/workspace/api/projects/test/tasks?include_archived=True` (capital T).
2. **Expected:** archived tasks are NOT included — param check is exact case-sensitive "true" match.

### PUT with only title update — archived not clobbered

1. Archive a task via PUT `{"archived": true}`.
2. PUT the same task with body `{"title": "New Title"}` (no `archived` field — nil in JSON).
3. **Expected:** GET shows task with `archived: true` still set. Title updated to "New Title". Archived was not cleared.

### BulkCountChildren empty input — no query panic

1. Call `BulkCountChildren([]int64{})` (empty non-nil slice) or `BulkCountChildren(nil)`.
2. **Expected:** returns `map[int64]int{}`, nil. No panic, no SQL error from empty IN clause.

### Parent set to non-existent task ID

1. PUT `/workspace/api/projects/test/tasks/{id}` with body `{"parent_id": 99999}` (nonexistent ID).
2. **Expected:** SQLite FK constraint not enforced at this layer (FK is defined but SQLite FK enforcement depends on PRAGMA foreign_keys=ON and the driver config). Document observed behavior — this edge case is covered by S03 UI constraints, not the API layer.

## Failure Signals

- `FAIL workspace-manager/internal/db` — schema migration broken or query scan mismatch
- `FAIL workspace-manager/internal/server` — wire format or handler regression
- `race: DATA RACE` in test output — concurrent DB access not properly serialized
- `applySchema migration:` in test output — unexpected error during idempotent migration
- `child_count` missing from GET list response — BulkCountChildren not wired into handler
- archived task appearing in GET list without `?include_archived=true` — filter WHERE clause missing
- `parent_id` field absent from JSON response — taskJSON struct or buildTaskJSON not wired

## Requirements Proved By This UAT

- None directly (S01 is foundational infrastructure). The data contracts proved here are prerequisites for:
  - S03 (parent/child UI) — consumes `parent_id`, `child_count` wire format
  - S05 (agent integration) — reads `status`, `id` wire format for auto-advance logic

## Not Proven By This UAT

- Board UI archive toggle (visual board interaction) — S03's responsibility
- Parent/child badge rendering on kanban cards — S03's responsibility
- Agent auto-advance using task status — S05's responsibility
- Live-server restart with migrated schema (operational verification) — can be checked manually via `sqlite3 <db_path> "PRAGMA table_info(tasks);"` after server restart

## Notes for Tester

- All tests run against in-memory SQLite (`file::memory:?cache=shared` or equivalent) — no live server needed.
- The `TestProjectTasks_ArchiveSSE` test uses `httptest.NewServer` (not `ResponseRecorder`) because SSE requires a real HTTP connection with Flush support — this is documented in D013.
- The parentID sentinel behavior (nil=no-change, 0=clear, N=set) is the most subtle part of the implementation. `TestUpdateTask_ParentID` covers all three branches but the HTTP layer passes raw `*int64` — a PUT body with `"parent_id": 0` clears the parent, omitting `parent_id` preserves it.
- `include_archived` is case-sensitive. Don't test with "TRUE" or "True" and expect archived items — they'll be filtered out silently.
