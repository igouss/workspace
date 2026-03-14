---
estimated_steps: 5
estimated_files: 2
---

# T02: Server layer — wire format, handlers, and HTTP contract tests

**Slice:** S01 — Task Data Model Evolution
**Milestone:** M002

## Description

Wire the DB changes from T01 into the HTTP layer. Extend `taskJSON` and `buildTaskJSON` with
`parent_id`, `archived`, `child_count`. Update all three `buildTaskJSON` call sites. Wire
`BulkCountChildren` into the GET list handler, `CountChildren` into the PUT response. Add
`include_archived` query param. Extend the PUT request struct with `Archived *bool` and
`ParentID *int64`. Add HTTP contract tests proving the archive round-trip and child count.

## Steps

1. **`internal/server/server.go`** — extend wire format:
   - Add to `taskJSON` struct:
     ```go
     ParentID   *int64 `json:"parent_id"`
     Archived   bool   `json:"archived"`
     ChildCount int    `json:"child_count"`
     ```
   - Change `buildTaskJSON` signature: `buildTaskJSON(t db.Task, assignee *userJSON, labels []db.Label, childCount int) taskJSON`
   - Set `ParentID: t.ParentID`, `Archived: t.Archived`, `ChildCount: childCount` in the returned struct

2. **`internal/server/server.go`** — update `handleProjectTasks GET`:
   - Change `s.db.ListTasks(proj.ID)` → `s.db.ListTasks(proj.ID, r.URL.Query().Get("include_archived") == "true")`
   - After `ListTaskLabels`, add `BulkCountChildren` call:
     ```go
     childCountMap, err := s.db.BulkCountChildren(taskIDs)
     if err != nil { ... 500 ... }
     ```
   - Update `buildTaskJSON` call in the loop: `buildTaskJSON(t, assignee, labelsMap[t.ID], childCountMap[t.ID])`

3. **`internal/server/server.go`** — update `handleProjectTasks POST`:
   - `buildTaskJSON(task, assignee, labels, 0)` — new task always has 0 children

4. **`internal/server/server.go`** — update `handleProjectTask PUT`:
   - Add to PUT request struct:
     ```go
     Archived *bool  `json:"archived"`
     ParentID *int64 `json:"parent_id"`
     ```
   - Pass new params to `UpdateTask`: dereference `Archived` with nil-safe default (if nil, read existing value from task first or pass false — simplest: read existing task first via `GetTask`, then merge), and `ParentID` as-is (nil = no change, 0 = clear)
   - After `UpdateTask`, call `CountChildren(task.ID)` for the response child count:
     ```go
     childCount, err := s.db.CountChildren(task.ID)
     if err != nil { ... 500 ... }
     ```
   - `buildTaskJSON(task, assignee, labels, childCount)`

5. **`internal/server/server_test.go`** — update existing + add new tests:
   - Update `TestProjectTasks_Create` (or equivalent): assert response body contains `"archived":false`, `"parent_id":null`, `"child_count":0`
   - Add `TestProjectTasks_Archive`:
     1. POST a task → get ID
     2. PUT `{"title":..., "description":..., "status":..., "archived":true}` → 200, body has `"archived":true`
     3. GET tasks (no param) → 200, task NOT in list
     4. GET tasks `?include_archived=true` → 200, task IS in list with `"archived":true`
   - Add `TestProjectTasks_ParentChild`:
     1. POST parent task → get parentID
     2. POST child task with `"parent_id": parentID` ... wait, POST doesn't accept parent_id yet — child's parent_id is set via PUT after creation. POST child, then PUT child with `"parent_id": parentID`
     3. GET tasks → parent has `"child_count": 1`; child has `"child_count": 0`, `"parent_id": parentID`
   - Add `TestProjectTasks_ArchiveSSE`: PUT archive → SSE stream receives `task_updated` event with `"archived":true` in payload (reuse existing SSE test helpers if present)

## Must-Haves

- [ ] All three `buildTaskJSON` call sites updated: GET loop, POST response, PUT response — missing one causes compilation failure
- [ ] `include_archived` param is exact string `"true"` (case-sensitive) — document in comment
- [ ] PUT `Archived *bool` — nil means omitted (preserve existing value); avoid accidentally clearing archived status on unrelated updates
- [ ] PUT `ParentID *int64` — nil means not provided (no change); explicit 0 means clear parent (→ NULL in DB)
- [ ] `BulkCountChildren` called with `taskIDs` (same slice built for `ListTaskLabels`) — no new loop needed
- [ ] `CountChildren` called in PUT path — one extra query is acceptable for a single-task response
- [ ] SSE `task_updated` event still fires on archive (existing `broker.Publish` call, no change needed — just verify it carries updated archived field)
- [ ] `go test ./... -count=1 -race` passes — no regressions in server or DB packages

## Verification

- `go test ./internal/server/... -count=1 -race -v -run TestProjectTasks_Archive` — PASS, archive round-trip verified
- `go test ./internal/server/... -count=1 -race -v -run TestProjectTasks_ParentChild` — PASS, child_count:1 on parent
- `go test ./... -count=1 -race` — full suite green, 0 failures

## Inputs

- T01 output: `internal/db/tasks.go` with `ListTasks(projectID, includeArchived)`, `UpdateTask(... archived, parentID)`, `CountChildren`, `BulkCountChildren`, `Task.ParentID`, `Task.Archived`
- `internal/server/server.go` — current `taskJSON`, `buildTaskJSON`, three handler functions
- `internal/server/server_test.go` — existing test helpers (`newTestServer`, etc.) to reuse for new tests

## Expected Output

- `internal/server/server.go` — `taskJSON` with 3 new fields; `buildTaskJSON` with `childCount int` param; all 3 call sites updated; GET handler wires `include_archived` and `BulkCountChildren`; PUT handler accepts `Archived *bool`, `ParentID *int64`, calls `CountChildren`
- `internal/server/server_test.go` — new tests `TestProjectTasks_Archive`, `TestProjectTasks_ParentChild`, `TestProjectTasks_ArchiveSSE`; existing tests updated for new response fields
- `go test ./... -count=1 -race` exits 0

## Observability Impact

- **New response fields** (`parent_id`, `archived`, `child_count`) appear in all task JSON responses immediately after deploy — any client logging task payloads will see these fields.
- **`include_archived` query param**: absence = hidden archived tasks; `?include_archived=true` = all. Mismatch between expected and actual list length is a visible signal.
- **Failure surfaces**:
  - `BulkCountChildren` or `CountChildren` errors → HTTP 500 with logged `handleProjectTasks GET: BulkCountChildren:` or `handleProjectTask PUT: CountChildren:` prefix.
  - PUT with `archived`/`parent_id` omitted must NOT change those fields — regression visible via GET response field mismatch.
  - SSE `task_updated` payload now carries `archived`/`parent_id`/`child_count` — SSE consumers can inspect these fields.
- **Inspection**: `curl .../tasks | jq '.[].child_count'` — all zeros on fresh DB; `curl .../tasks?include_archived=true | jq '.[].archived'` — shows archived flags.
- **Race detector**: `go test ./... -count=1 -race` is the definitive pass/fail signal; any data race in handler goroutines surfaces here.
