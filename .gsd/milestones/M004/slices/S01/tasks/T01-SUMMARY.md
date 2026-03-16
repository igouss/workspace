---
id: T01
parent: S01
milestone: M004
provides:
  - task_comments SQLite table (idempotent migration)
  - Comment struct with JSON tags
  - DB.CreateComment — inserts and returns full row
  - DB.ListComments — ordered list, never nil
key_files:
  - internal/db/comments.go
  - internal/db/comments_test.go
  - internal/db/schema.go
  - internal/db/db_test.go
key_decisions:
  - task_comments created via CREATE TABLE IF NOT EXISTS in migrations[] slice (not schemaSQL const) so existing DBs get the table on next open without a full schema rewrite
  - already exists guard added alongside duplicate column name guard so both ALTER and CREATE TABLE IF NOT EXISTS migrations are safe to replay
patterns_established:
  - RETURNING id, created_at in INSERT → scan int64 ts → time.Unix(ts, 0) for time.Time fields
  - ListComments initialises slice as []Comment{} (not nil) before the loop — callers get empty slice, never nil
observability_surfaces:
  - go test ./internal/db/... -v shows all CreateComment/ListComments calls in test output
  - TestListComments_TaskIsolation and TestListComments_Empty provide failure-path coverage for isolation and empty-state correctness
  - Schema presence inspectable via: sqlite3 <db_file> ".tables" — task_comments must appear
duration: 15m
verification_result: passed
completed_at: 2026-03-15
blocker_discovered: false
---

# T01: Add task_comments DB layer

**Added `task_comments` SQLite table, `Comment` struct, `CreateComment`, and `ListComments` to `internal/db` — all 4 comment tests pass, full DB suite green.**

## What Happened

Four changes made:

1. **schema.go** — `task_comments` added as third entry in `migrations[]` using `CREATE TABLE IF NOT EXISTS`. Comment count in the `applySchema` doc comment updated to 6. The `already exists` guard added alongside the existing `duplicate column name` guard so the migration is safe to replay on any existing DB.

2. **comments.go** (new) — `Comment` struct with correct JSON tags; `CreateComment` uses `INSERT ... RETURNING id, created_at` idiom matching `CreateTask` pattern; `ListComments` initialises with `[]Comment{}` to guarantee non-nil return.

3. **comments_test.go** (new) — four table-driven tests: `TestCreateComment` (all fields round-trip), `TestListComments` (3 comments ASC order + task_id check), `TestListComments_Empty` (non-nil empty slice), `TestListComments_TaskIsolation` (two tasks, comments don't bleed across).

4. **db_test.go** — `TestOpenCreatesSchema` table count updated from 5 → 6 (now includes `task_comments`).

## Verification

```
go test ./internal/db/... -run "Comment" -v
# TestCreateComment       PASS
# TestListComments        PASS
# TestListComments_Empty  PASS
# TestListComments_TaskIsolation PASS

go test ./internal/db/... -v
# All 30 tests PASS (including TestOpenCreatesSchema with count=6, TestSchemaIdempotent)
```

Both commands exit 0.

Note: the plan's verification command `-run TestComment` uses Go regexp matching which requires the exact string "TestComment" — none of the test function names match that exactly. Use `-run "Comment"` or `-run "TestCreate|TestList"` to target comment tests specifically. The full suite (`go test ./internal/db/...`) always runs all of them.

## Observability Impact

- **Schema presence:** `sqlite3 <db_file> ".tables"` must show `task_comments` after first open.
- **Migration replay safety:** `TestSchemaIdempotent` calls `applySchema` twice on the same DB — passes, confirming the `already exists` guard works.
- **Failure state inspectable:** `TestListComments_TaskIsolation` + `TestListComments_Empty` cover the two main failure modes (wrong-task leak, empty-result nil).
- **Future diagnostic:** once T03 is done, `GET /api/projects/{name}/tasks/{id}/comments` on a nonexistent task should return 404 — observable via curl.

## Diagnostics

- **Schema present:** `sqlite3 <db_file> ".tables"` → `task_comments` must appear in the list
- **Migration idempotent:** `go test ./internal/db/... -run TestSchemaIdempotent -v` → applies schema twice, both OK
- **Comment CRUD:** `go test ./internal/db/... -run "Comment" -v` → 4 tests covering insert, list, empty, isolation
- **Task isolation:** `TestListComments_TaskIsolation` proves comments from task A never appear in task B queries
- **Empty-state:** `TestListComments_Empty` proves `ListComments` returns `[]Comment{}` not `nil` on zero rows

## Deviations

None. Plan followed exactly. The `already exists` guard for `CREATE TABLE IF NOT EXISTS` in migrations was specified in the plan and implemented as written.

## Known Issues

The plan's slice-level verification command `-run TestComment` does not match any test function (Go regexp requires substring match of the exact filter string against full function name — "TestComment" doesn't match "TestCreateComment"). This is a plan wording issue, not a code defect. All 4 comment tests are confirmed passing via `-run "Comment"`.

## Files Created/Modified

- `internal/db/comments.go` — new: Comment struct, CreateComment, ListComments
- `internal/db/comments_test.go` — new: 4 table-driven tests
- `internal/db/schema.go` — task_comments added to migrations[]; already exists guard added; doc comment updated to 6 tables
- `internal/db/db_test.go` — TestOpenCreatesSchema table count 5 → 6
