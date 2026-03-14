# S01: Task Data Model Evolution

**Goal:** Add `parent_id` and `archived` columns to the `tasks` table, wire them through the DB layer, wire format, and HTTP handlers, and expose `?include_archived=true` on the list endpoint.
**Demo:** `curl -X PUT .../tasks/1 -d '{"archived":true}'` removes a task from the default board list; `GET .../tasks?include_archived=true` returns it. POST/GET responses include `parent_id`, `archived`, and `child_count` fields. Verified by contract tests passing under `-race`.

## Must-Haves

- `applySchema` runs idempotently — calling it on a DB that already has the columns succeeds without error
- `db.Task` has `ParentID *int64` and `Archived bool` fields; both are scanned from all query paths
- `ListTasks(projectID int64, includeArchived bool)` — filters `archived = 0` when false
- `CountChildren(parentID int64)` and `BulkCountChildren(taskIDs []int64)` implemented following `ListTaskLabels` bulk pattern
- `UpdateTask` accepts `archived bool` and `parentID *int64`; parent sentinel: 0 → NULL, nil → no change, N → set
- Wire format includes `"parent_id": int|null`, `"archived": bool`, `"child_count": int` on all task responses
- `GET .../tasks?include_archived=true` returns archived tasks; default omits them
- `PUT .../tasks/{id}` with `{"archived":true}` publishes `task_updated` SSE event with updated task JSON
- `go test ./... -count=1 -race` passes — all packages green, 0 failures

## Proof Level

- This slice proves: contract
- Real runtime required: no
- Human/UAT required: no

## Verification

- `go test ./internal/db/... -count=1 -race -run TestListTasks_IncludeArchived` — archived filter works at DB layer
- `go test ./internal/db/... -count=1 -race -run TestCountChildren` — child count query correct
- `go test ./internal/db/... -count=1 -race -run TestBulkCountChildren` — bulk map correct, empty-slice early return
- `go test ./internal/db/... -count=1 -race -run TestSchemaIdempotent` — double-open on populated DB succeeds
- `go test ./internal/server/... -count=1 -race -run TestProjectTasks_Archive` — archive round-trip: PUT archive, GET list omits, GET with include_archived returns
- `go test ./internal/server/... -count=1 -race -run TestProjectTasks_ParentChild` — parent has child_count:1 after child created
- `go test ./... -count=1 -race` — full suite green
- **Failure path:** `go test ./internal/db/... -count=1 -race -v -run TestSchemaIdempotent 2>&1 | grep -E 'PASS|FAIL|applySchema'` — on regression, `applySchema migration:` error string is visible; absence of this string confirms clean path

## Observability / Diagnostics

- Runtime signals: existing `log.Printf` in handler error paths covers migration failures; `applySchema` wraps migration errors with `fmt.Errorf("applySchema migration: %w", err)`
- Inspection surfaces: `sqlite3 ~/.local/share/workspace-manager/data.db ".schema tasks"` — confirms columns present; `go test ./... -v -run TestSchema` — migration path trace
- Failure visibility: migration error surfaced at server startup (wrapped in `applySchema`); scan-column mismatch panics immediately on first query (not silently wrong)

## Integration Closure

- Upstream surfaces consumed: existing `internal/db/schema.go`, `tasks.go`, `labels.go` (bulk pattern), `internal/server/server.go`
- New wiring introduced in this slice: `BulkCountChildren` wired into GET list handler; `CountChildren` wired into PUT response; `include_archived` query param wired into `ListTasks` call
- What remains before milestone is truly usable end-to-end: S03 (parent/child UI), S05 (agent integration reads task status/id) — both consume the wire format defined here

## Tasks

- [x] **T01: DB layer — schema migration, struct, and query functions** `est:1h`
  - Why: Foundation for everything. The two new columns must exist and be readable before any server-layer work can proceed. DB tests prove the migration is idempotent and the query contracts are correct.
  - Files: `internal/db/schema.go`, `internal/db/tasks.go`, `internal/db/tasks_test.go`
  - Do: Add idempotent `ALTER TABLE` migrations in `applySchema` with `duplicate column name` guard. Add `ParentID *int64`, `Archived bool` to `Task` struct and all `Scan` calls. Change `ListTasks` signature to `(projectID int64, includeArchived bool)` with conditional WHERE. Extend `UpdateTask` signature and SQL. Add `CountChildren` and `BulkCountChildren` following `ListTaskLabels` pattern exactly (empty-slice early return guard). Update all existing test call sites. Add new tests: `TestListTasks_IncludeArchived`, `TestCountChildren`, `TestBulkCountChildren`, `TestSchemaIdempotent`, `TestUpdateTask_Archived`, `TestUpdateTask_ParentID`.
  - Verify: `go test ./internal/db/... -count=1 -race`
  - Done when: all DB tests pass under race detector; new tests cover archived filter, child counts, and idempotent migration

- [x] **T02: Server layer — wire format, handlers, and HTTP contract tests** `est:1h`
  - Why: Exposes the DB changes over HTTP. Adds `parent_id`, `archived`, `child_count` to the wire format. Wires `include_archived` query param. Publishes `task_updated` SSE on archive. HTTP tests prove the full round-trip contract.
  - Files: `internal/server/server.go`, `internal/server/server_test.go`
  - Do: Add `ParentID *int64`, `Archived bool`, `ChildCount int` to `taskJSON`. Add `childCount int` param to `buildTaskJSON` (three call sites: GET loop, POST response, PUT response). Wire `BulkCountChildren` into GET handler after `ListTaskLabels`. Wire `CountChildren` into PUT response. Add `Archived *bool` and `ParentID *int64` to PUT request struct; update `UpdateTask` call. Add `include_archived` flag to `ListTasks` call in GET handler. Update existing test assertions to include new fields. Add `TestProjectTasks_Archive` (PUT archive, GET omits, GET with param returns), `TestProjectTasks_ParentChild` (POST parent + child, GET shows child_count:1), `TestProjectTasks_Create_NewFields` (new task has archived:false, parent_id:null, child_count:0).
  - Verify: `go test ./... -count=1 -race`
  - Done when: full suite green; archive round-trip and child count verified via HTTP test assertions

## Files Likely Touched

- `internal/db/schema.go`
- `internal/db/tasks.go`
- `internal/db/tasks_test.go`
- `internal/server/server.go`
- `internal/server/server_test.go`
