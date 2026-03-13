---
id: T02
parent: S01
milestone: M001
provides:
  - internal/db package fully implemented (Open, FindOrCreate, List, MigrateFromJSON)
  - SQLite database opens with WAL mode + FK enforcement via DSN pragmas
  - All 5 schema tables created idempotently (applySchema)
  - MigrateFromJSON transactional import with post-commit rename
key_files:
  - internal/db/db.go
  - internal/db/schema.go
  - internal/db/users.go
key_decisions:
  - D012: modernc DSN pragma format is _pragma=X%3DY, not _journal_mode/foreign_keys shorthand
  - D013: Removed AUTOINCREMENT — INTEGER PRIMARY KEY avoids sqlite_sequence table
patterns_established:
  - DSN: file:<path>?_pragma=journal_mode%3DWAL&_pragma=foreign_keys%3DON for modernc driver
  - Single connection pool (SetMaxOpenConns(1)) ensures pragma isolation
  - INSERT OR IGNORE + SELECT pattern for FindOrCreate (upsert-safe)
  - MigrateFromJSON: tx.Begin → inserts → commit → os.Rename (atomic, no partial state)
observability_surfaces:
  - "db: WAL mode confirmed" / "db: WARN: WAL not applied, mode=X" on Open
  - "MigrateFromJSON: migrated N tasks" on successful migration
  - sqlite3 data.db '.tables' — confirm 5 tables
  - go test -v ./internal/db/... — all 9 tests with per-test output
duration: ~25min
verification_result: passed
completed_at: 2026-03-13
blocker_discovered: false
---

# T02: Implement SQLite data layer

**All 9 db tests pass; WAL mode confirmed; FK enforcement verified; MigrateFromJSON transactionally imports and renames.**

## What Happened

Replaced T01 stubs in `internal/db/` with real implementations across three files.

**db.go — Open():** DSN uses `_pragma=journal_mode%3DWAL&_pragma=foreign_keys%3DON` (URL-encoded `=`). `SetMaxOpenConns(1)` ensures the single connection keeps pragma state. Logs WAL confirmation or a warning if the mode doesn't apply. Calls `applySchema`.

**schema.go — applySchema + MigrateFromJSON:** Five `CREATE TABLE IF NOT EXISTS` statements in a single `db.Exec`. MigrateFromJSON: stat check → JSON decode → `tx.Begin` → `INSERT OR IGNORE INTO projects` → SELECT project_id → INSERT tasks with `position = float64(i+1)*1000` → commit → `os.Rename` to `.migrated`.

**users.go — FindOrCreate + List:** `INSERT OR IGNORE` followed by `SELECT` — idempotent regardless of race. List scans rows into `[]User` with proper `rows.Err()` check.

**Two fixes during implementation:**
1. modernc.org/sqlite v1.46.1 only recognises `_pragma=X%3DY` query params in the DSN — the `_journal_mode=WAL` shorthand (mattn convention) is silently ignored. Fixed by switching to the `_pragma` form (D012).
2. `AUTOINCREMENT` keyword creates a `sqlite_sequence` internal table, making `sqlite_master` return 6 tables instead of 5. Removed AUTOINCREMENT; `INTEGER PRIMARY KEY` rowid aliasing gives identical semantics without the extra table (D013).

## Verification

```
go test -v ./internal/db/...
```
All 9 tests pass:
- TestOpenCreatesSchema — 5 tables confirmed
- TestWALModeEnabled — journal_mode=wal confirmed
- TestForeignKeysEnforced — FK violation returns error
- TestFindOrCreateNewUser — non-zero ID, correct login/name
- TestFindOrCreateIdempotent — same ID on second call
- TestFindOrCreateNameFallback — empty name handled
- TestUserList — 2 users returned
- TestMigrateFromJSONAbsent — nil return for missing file
- TestMigrateFromJSONMigrates — 2 tasks imported, workspace project created, .migrated rename confirmed

Slice-level checks at T02 completion:
- `go test ./internal/db/...` ✅ PASS
- `go test ./internal/auth/...` ❌ FAIL (T03 — middleware stub, expected)
- `go test ./...` ❌ FAIL (blocked on T03 auth middleware)

## Diagnostics

- `log.Printf("db: WAL mode confirmed")` on every `Open()` call
- `log.Printf("db: WARN: WAL not applied, mode=%s", mode)` if WAL fails
- `log.Printf("MigrateFromJSON: migrated %d tasks", n)` after successful import
- `sqlite3 <path> '.tables'` → labels, projects, task_labels, tasks, users
- `sqlite3 <path> 'PRAGMA journal_mode'` → wal
- `sqlite3 <path> 'SELECT * FROM users'` → all users

## Deviations

- DSN parameter format differs from research doc: research says `_journal_mode=WAL` works, but modernc v1.46.1 only supports `_pragma=journal_mode%3DWAL`. Research doc noted this as "confirmed" but was wrong — likely based on an older driver version or different driver (mattn). Switched to the `_pragma` form which modernc actually parses.
- Removed AUTOINCREMENT from schema to avoid `sqlite_sequence` extra table. Research schema used AUTOINCREMENT; test expected exactly 5 tables. Removed keyword — no functional difference for this use case.

## Known Issues

None.

## Files Created/Modified

- `internal/db/db.go` — real Open() with WAL+FK DSN, SetMaxOpenConns(1), WAL log, applySchema call
- `internal/db/schema.go` — new file: 5 CREATE TABLE IF NOT EXISTS + MigrateFromJSON
- `internal/db/users.go` — real FindOrCreate (INSERT OR IGNORE + SELECT) and List
- `.gsd/DECISIONS.md` — appended D012 (modernc DSN format) and D013 (no AUTOINCREMENT)
