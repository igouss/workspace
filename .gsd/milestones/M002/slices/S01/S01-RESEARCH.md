# S01: Task Data Model Evolution — Research

**Date:** 2026-03-14

## Summary

S01 adds `parent_id` and `archived` columns to the `tasks` table, wires them through the Go
struct, DB layer, wire format, and HTTP handlers, and exposes `?include_archived=true` on the
list endpoint. The work is foundational — S03 (parent/child UI) and S05 (agent integration)
both read from the wire format S01 defines.

The existing schema is in `internal/db/schema.go` (5 tables, `CREATE TABLE IF NOT EXISTS`).
Adding the two columns requires `ALTER TABLE ... ADD COLUMN` run idempotently inside
`applySchema` — the roadmap specifies the exact guard: `strings.Contains(err.Error(),
"duplicate column name")` (confirmed empirically: modernc.org/sqlite v1.46.1 returns
`"SQL logic error: duplicate column name: archived (1)"`). The migration strategy is locked by
D025; do NOT recreate the schema.

All 86 existing tests pass (`go test ./... -count=1`). The test `TestOpenCreatesSchema` asserts
exactly 5 tables — `ALTER TABLE ADD COLUMN` does not create tables, so it is safe. WAL mode
and FK enforcement are per-connection, not schema-level, so they survive the migration without
any special handling.

Three code layers need surgery: `internal/db/` (struct, queries, new functions),
`internal/server/server.go` (`taskJSON`, `buildTaskJSON`, `handleProjectTasks` GET/POST,
`handleProjectTask` PUT), and `internal/db/tasks_test.go` + `internal/server/server_test.go`
for updated contract tests. There is exactly one call site for `UpdateTask` in server.go and
one in the DB test — the blast radius is contained.

## Recommendation

**Extend `applySchema` with idempotent `ALTER TABLE`**, then extend `db.Task`, `UpdateTask`,
`ListTasks`, and `buildTaskJSON` in one coherent PR-sized commit. Add `BulkCountChildren` for
efficient child counts in the list handler (avoids N+1 given the existing bulk-label pattern).

For `parent_id` in the PUT request body use `*int64` (nil = not provided/no change, 0 = clear
parent, N = set parent) — this matches the roadmap spec exactly and requires no custom JSON
types. For `archived`, use a pointer-to-bool `*bool` so callers that omit the field don't
accidentally unarchive tasks (consistent with D018 nil-vs-zero distinction for label_ids).

## Don't Hand-Roll

| Problem | Existing Solution | Why Use It |
|---------|------------------|------------|
| Duplicate-column guard | `strings.Contains(err.Error(), "duplicate column name")` | Exact string confirmed with modernc v1.46.1; don't parse SQLite error codes |
| Bulk label load pattern | `db.ListTaskLabels(taskIDs []int64)` → `map[int64][]Label` | Follow the same pattern for `BulkCountChildren(taskIDs []int64) map[int64]int` |
| WAL DSN | `_pragma=journal_mode%3DWAL&_pragma=foreign_keys%3DON` | D012 — don't use `_journal_mode` shorthand (mattn-only) |
| SSE for archive events | `broker.Publish(name, sse.Event{Type:"task_updated", Payload:taskResult})` | Roadmap: reuse `task_updated` event type; no new SSE event needed |

## Existing Code and Patterns

- `internal/db/schema.go` — `applySchema(db *sql.DB)` runs the full `schemaSQL` block; add the
  two `ALTER TABLE` calls **after** `db.Exec(schemaSQL)` returns, guarded by
  `strings.Contains`. The existing schema is `CREATE TABLE IF NOT EXISTS` — safe to re-run.
- `internal/db/tasks.go` — `db.Task` struct (add `ParentID *int64`, `Archived bool`); all
  `Scan` calls in `ListTasks` / `GetTask` need the two new columns added; `UpdateTask` SQL
  needs `archived = ?, parent_id = CASE WHEN ? = 0 THEN NULL WHEN ? IS NULL THEN parent_id
  ELSE ? END` or cleaner Go-side logic.
- `internal/db/labels.go` → `ListTaskLabels(taskIDs []int64)` — exact pattern to replicate
  for `BulkCountChildren`. Uses a variadic `?` placeholder built dynamically.
- `internal/server/server.go` line 489 → `buildTaskJSON(t db.Task, assignee *userJSON, labels
  []db.Label)` — add `childCount int` param; update `taskJSON` struct; update every call site
  (two: `handleProjectTasks` GET loop and `handleProjectTasks` POST response).
- `internal/server/server.go` line 562 → `s.db.ListTasks(proj.ID)` — becomes
  `s.db.ListTasks(proj.ID, r.URL.Query().Get("include_archived") == "true")`.
- `internal/server/server.go` line 715 → `s.db.UpdateTask(...)` — extend call with new params.

## Constraints

- `TestOpenCreatesSchema` checks `len(tables) == 5` — `ALTER TABLE ADD COLUMN` doesn't change
  table count; test remains green without modification.
- `tasks_test.go:TestListTasks` calls `d.ListTasks(p.ID)` — adding `includeArchived bool`
  param breaks compilation; update all call sites to `d.ListTasks(p.ID, false)`.
- `tasks_test.go:TestUpdateTask` calls `d.UpdateTask(task.ID, p.ID, "Updated", "new desc",
  "in_progress", nil, nil)` — must be updated when signature changes.
- `modernc.org/sqlite` v1.46.1 (locked in go.mod) — no `_journal_mode` shorthand (D012);
  `AUTOINCREMENT` must not appear in schema (D013); `INTEGER PRIMARY KEY` is the rowid alias.
- SQLite FK self-referential constraint: `parent_id INTEGER REFERENCES tasks(id)` — SQLite
  allows NULL FK without error (nulls always satisfy FK constraints); the constraint only fires
  on non-null values pointing to non-existent rows. Circular parent references are NOT prevented
  by DB constraints — S01 does not need to handle them (that's S03 UI concern).
- `SetMaxOpenConns(1)` — single connection, so no concurrent ALTER TABLE hazard.
- The `LabelIDs []int64` nil-vs-empty pattern (D018) is the model for `*bool Archived` and
  `*int64 ParentID` in the PUT request struct.

## Common Pitfalls

- **Scanning new columns in existing Scan calls** — `ListTasks` and `GetTask` both have
  explicit `Scan(...)` calls that list every column by name; forgetting to add `&t.ParentID`
  and `&t.Archived` to the scan list will compile but return zero-values silently.
- **`archived INTEGER NOT NULL DEFAULT 0`** — the `NOT NULL DEFAULT 0` is required; SQLite
  would otherwise require non-null for all existing rows but have none to default to during
  `ALTER TABLE`. Without `DEFAULT 0`, the ALTER TABLE statement itself will fail on a populated
  DB.
- **`parent_id` null vs zero in UpdateTask SQL** — Go nil pointer maps to SQL NULL; int64
  value 0 maps to integer 0 (a valid task ID would never be 0 since SQLite rowid starts at 1).
  Using 0 as "clear parent" sentinel works because task IDs are always ≥ 1. The SQL update
  for parent_id: `CASE WHEN ? = 0 THEN NULL ELSE ? END` where the param is the int64 value
  (0 → NULL, nonzero → set). But this requires the Go layer to dereference the pointer first
  and pass the int value. Alternatively, handle it in Go before the SQL call.
- **`buildTaskJSON` call sites** — there are exactly two: the GET list loop (line ~601) and
  the POST response (line ~668). Both must be updated when `childCount int` is added as a param.
  Also watch for `handleProjectTask` PUT (line ~742) — it calls `buildTaskJSON` too.
  **Three call sites total**, not two.
- **`TestOpenCreatesSchema` brittleness** — if `applySchema` mistakenly creates a new table
  (e.g., for child counts), the test fails with "expected 5 tables, got 6". Keep all changes
  as `ALTER TABLE ADD COLUMN`, not new tables.
- **Race detector** — `go test -race` is required by the roadmap. The single-connection setup
  (`SetMaxOpenConns(1)`) eliminates DB-level races; ensure no new goroutines are spawned in
  S01 code (none expected — this is purely synchronous DB + HTTP handler work).

## Open Risks

- **`BulkCountChildren` with empty taskIDs slice** — `ListTaskLabels` already handles the
  empty-slice case (returns empty map, no query). `BulkCountChildren` must do the same, or the
  `WHERE task_id IN ()` SQL will error. Check the existing pattern and replicate the early-
  return guard.
- **`parent_id` FK on archived parent** — if a parent task is archived, child tasks still
  reference it. S01 does not need to handle this (archiving a parent doesn't cascade to
  children per spec), but the coder should be aware the DB won't prevent it.
- **`ListTasks` signature change ripple** — grep confirms two call sites:
  `internal/server/server.go:562` and `internal/db/tasks_test.go:103`. Both must be updated.
  Missing one will fail compilation, not silently.
- **`?include_archived=true` case-sensitivity** — using `r.URL.Query().Get("include_archived")
  == "true"` is case-sensitive. String "True" or "1" won't enable it. This is acceptable for
  an internal API (frontend controls the exact string), but document it.

## Implementation Plan (for coder)

### 1. `internal/db/schema.go` — `applySchema`

After `db.Exec(schemaSQL)`, add idempotent migrations:

```go
migrations := []string{
    `ALTER TABLE tasks ADD COLUMN parent_id INTEGER REFERENCES tasks(id)`,
    `ALTER TABLE tasks ADD COLUMN archived  INTEGER NOT NULL DEFAULT 0`,
}
for _, m := range migrations {
    if _, err := db.Exec(m); err != nil {
        if strings.Contains(err.Error(), "duplicate column name") {
            continue // idempotent — column already exists
        }
        return fmt.Errorf("applySchema migration: %w", err)
    }
}
```

Add `"strings"` to the import in `schema.go`.

### 2. `internal/db/tasks.go` — struct + queries

**`db.Task`**: add two fields:
```go
ParentID  *int64
Archived  bool
```

**`ListTasks`**: change signature to `ListTasks(projectID int64, includeArchived bool)`.
Add `WHERE archived = 0` clause when `!includeArchived`.
Add `parent_id, archived` to SELECT column list and Scan.

**`GetTask`**: Add `parent_id, archived` to SELECT and Scan.

**`UpdateTask`**: Change signature to add `archived bool, parentID *int64`. In SQL:
- `archived = ?` — straightforward bool param
- `parent_id = CASE WHEN ? = 0 THEN NULL WHEN ? IS NULL THEN parent_id ELSE ? END`
  — or handle the sentinel logic in Go before the query.

**New: `CountChildren(parentID int64) (int, error)`**: Simple count query.

**New: `BulkCountChildren(taskIDs []int64) (map[int64]int, error)`**: One query with
`GROUP BY parent_id` filtered to the given task IDs, returning a map. Follow
`ListTaskLabels` pattern exactly (early return on empty slice, dynamic `IN (?,?,...)`).

### 3. `internal/server/server.go` — wire format + handlers

**`taskJSON`**: add:
```go
ParentID   *int64 `json:"parent_id"`
Archived   bool   `json:"archived"`
ChildCount int    `json:"child_count"`
```

**`buildTaskJSON`**: add `childCount int` param; set `ChildCount: childCount` in return.

**`handleProjectTasks GET`**: 
- Change `ListTasks` call to pass `includeArchived` flag from query param.
- Add `BulkCountChildren` call after `ListTaskLabels`.
- Update `buildTaskJSON` call with `childCountMap[t.ID]`.

**`handleProjectTasks POST`**: 
- `buildTaskJSON` call: `childCount` is always 0 for a new task.

**`handleProjectTask PUT`**: 
- Add `Archived *bool` and `ParentID *int64` to request struct.
- Update `UpdateTask` call with new params (dereference with nil-safe defaults).
- `buildTaskJSON` call: child count of an existing task needs `CountChildren(task.ID)`.
  (Single task, single query — acceptable for PUT response.)

**`handleProjectTask PUT` `task_updated` event**: already reused for archive operations per
spec — no change needed to the SSE publish call.

### 4. Tests to add/update

**`internal/db/tasks_test.go`**:
- Update `TestListTasks` call: `d.ListTasks(p.ID, false)`
- Update `TestUpdateTask` call: add `false, nil` params
- New `TestListTasks_IncludeArchived`: create tasks, archive one, verify filter
- New `TestCountChildren`: create parent + 2 children, assert count
- New `TestBulkCountChildren`: create parent + children, assert map values
- New `TestSchemaIdempotent`: call `Open` on a DB that already has the columns; verify no error

**`internal/server/server_test.go`**:
- `TestProjectTasks_Create`: assert `archived == false`, `parent_id == null`,
  `child_count == 0` in response
- New `TestProjectTasks_Archive`: POST task, PUT `{"archived":true}`, GET without
  `?include_archived=true` → task absent; GET with `?include_archived=true` → task present
- New `TestProjectTasks_ArchiveSSE`: PUT archive → SSE delivers `task_updated`
- New `TestProjectTasks_ParentChild`: POST parent, POST child with `parent_id`, GET list
  → parent has `child_count: 1`

## Skills Discovered

| Technology | Skill | Status |
|------------|-------|--------|
| Go / SQLite | none needed | n/a — pure Go stdlib patterns |
| modernc.org/sqlite | none needed | D012 conventions already established |

## Sources

- Empirical `strings.Contains` error verification: `go run /tmp/test_schema.go` on live DB
- `ListTaskLabels` bulk pattern: `internal/db/labels.go:88–130`
- D025 decision: `.gsd/DECISIONS.md` — ALTER TABLE strategy locked
- D013 (second entry): `.gsd/DECISIONS.md` — AUTOINCREMENT removal, 5-table count contract
- D012: `.gsd/DECISIONS.md` — modernc DSN pragma format
- Boundary map: `M002-ROADMAP.md` S01→S03 and S01→S05 sections
