---
id: T02
parent: S01
milestone: M002
provides:
  - taskJSON extended with ParentID *int64, Archived bool, ChildCount int
  - buildTaskJSON(t db.Task, assignee *userJSON, labels []db.Label, childCount int) signature
  - GET /tasks handler wires include_archived query param and BulkCountChildren
  - POST /tasks handler returns child_count:0 for new tasks
  - PUT /tasks/{id} handler accepts Archived *bool (nil=preserve) and ParentID *int64 (nil=no-change, 0=clear)
  - PUT /tasks/{id} handler calls CountChildren for response child_count
  - SSE task_updated events carry full taskJSON including archived/parent_id/child_count
  - 4 new HTTP contract tests: TestProjectTasks_Create_NewFields, TestProjectTasks_Archive, TestProjectTasks_ParentChild, TestProjectTasks_ArchiveSSE
key_files:
  - internal/server/server.go
  - internal/server/server_test.go
key_decisions:
  - PUT Archived nil-preservation: when req.Archived == nil, call GetTask first to read existing value before UpdateTask — avoids accidentally clearing archived on unrelated title/status updates
  - include_archived param is exact case-sensitive string "true" (documented in handler comment)
  - CountChildren called per PUT (one extra query) — acceptable cost for a single-task response path
patterns_established:
  - GET handler: taskIDs slice built once for both ListTaskLabels and BulkCountChildren — no extra loop
  - POST always passes childCount=0 — new task cannot have children yet
  - PUT nil-merges Archived before calling UpdateTask — same read-then-write pattern used for other nil-sentinel fields
observability_surfaces:
  - HTTP 500 with log prefix "handleProjectTasks GET: BulkCountChildren:" on bulk count failure
  - HTTP 500 with log prefix "handleProjectTask PUT: CountChildren:" on single count failure
  - HTTP 500 with log prefix "handleProjectTask PUT: GetTask:" when existing-archived read fails
  - SSE task_updated payload now carries parent_id/archived/child_count — inspect with curl + jq
  - Diagnostic: curl .../tasks | jq '.[].child_count' — all 0 on fresh DB
  - Diagnostic: curl .../tasks?include_archived=true | jq '[.[] | {id,archived}]' — shows filter behavior
duration: 20m
verification_result: passed
completed_at: 2026-03-14
blocker_discovered: false
---

# T02: Server layer — wire format, handlers, and HTTP contract tests

**Wired T01 DB changes into the HTTP layer: extended taskJSON with parent_id/archived/child_count, added include_archived query param, BulkCountChildren in GET, CountChildren in PUT, nil-safe Archived preservation on PUT, and 4 contract tests verifying archive round-trip and parent-child counts.**

## What Happened

Implemented all 5 steps of the task plan:

1. **taskJSON struct**: Added `ParentID *int64`, `Archived bool`, `ChildCount int` with JSON tags.

2. **buildTaskJSON**: Signature extended with `childCount int`. Sets `ParentID: t.ParentID`, `Archived: t.Archived`, `ChildCount: childCount` in the returned struct. Comment updated to document the childCount convention.

3. **GET handler**: Changed `ListTasks(proj.ID, false)` → `ListTasks(proj.ID, r.URL.Query().Get("include_archived") == "true")` with inline comment documenting case-sensitivity. Added `BulkCountChildren(taskIDs)` call after `ListTaskLabels` using the same `taskIDs` slice. Updated `buildTaskJSON` call in loop to pass `childCountMap[t.ID]`.

4. **POST handler**: Updated `buildTaskJSON` call to pass `0` (new task always has 0 children).

5. **PUT handler**: Added `Archived *bool` and `ParentID *int64` to request struct. Implemented nil-preservation for Archived: when `req.Archived == nil`, calls `GetTask` to read existing value then passes it to `UpdateTask` — avoids silently clearing archived status on unrelated updates. `req.ParentID` passed directly (nil=no-change, &0=clear, &N=set — UpdateTask handles sentinel). After `UpdateTask`, calls `CountChildren(task.ID)` for response. Updated `buildTaskJSON` call to pass `childCount`.

6. **Tests**: Added `TestProjectTasks_Create_NewFields`, `TestProjectTasks_Archive` (4-step round-trip), `TestProjectTasks_ParentChild` (parent_id + child_count via GET list), `TestProjectTasks_ArchiveSSE` (SSE task_updated event carries archived:true).

## Verification

```
go test ./internal/server/... -count=1 -race -v -run "TestProjectTasks_Archive$|TestProjectTasks_ParentChild$|TestProjectTasks_ArchiveSSE$|TestProjectTasks_Create_NewFields$"
```
All 4 new tests PASS.

```
go test ./... -count=1 -race
```
All 7 packages PASS, race detector clean:
- workspace-manager/internal/auth — ok
- workspace-manager/internal/db — ok (26 tests including T01 additions)
- workspace-manager/internal/kanban — ok
- workspace-manager/internal/manager — ok
- workspace-manager/internal/projects — ok
- workspace-manager/internal/server — ok
- workspace-manager/internal/sse — ok

## Diagnostics

- `handleProjectTasks GET: BulkCountChildren:` — HTTP 500 log prefix on bulk count failure
- `handleProjectTask PUT: CountChildren:` — HTTP 500 log prefix on single count failure
- `handleProjectTask PUT: GetTask:` — HTTP 500 log prefix when archived read-before-write fails
- `curl .../tasks | jq '.[].child_count'` — all 0 on fresh DB; increments after child assigned via PUT
- `curl .../tasks?include_archived=true | jq '[.[] | {id,archived}]'` — shows archived tasks included

## Deviations

- Added `TestProjectTasks_Create_NewFields` (not explicitly named in plan but required by must-have "assert response body contains archived:false, parent_id:null, child_count:0"). Plan called it "update TestProjectTasks_Create" — added a new test instead to avoid disrupting existing test.

## Known Issues

- none

## Files Created/Modified

- `internal/server/server.go` — taskJSON struct extended; buildTaskJSON signature + body updated; GET/POST/PUT handlers updated; all 3 call sites wired
- `internal/server/server_test.go` — 4 new tests appended
- `.gsd/milestones/M002/slices/S01/tasks/T02-PLAN.md` — added Observability Impact section (pre-flight fix)
