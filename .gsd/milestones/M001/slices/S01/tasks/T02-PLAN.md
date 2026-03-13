---
estimated_steps: 5
estimated_files: 3
---

# T02: Implement SQLite data layer

**Slice:** S01 — SQLite Foundation + Auth
**Milestone:** M001

## Description

Replace the T01 stubs in `internal/db/` with real implementations. After this task, `go test ./internal/db/...` passes completely: the database opens in WAL mode with foreign keys enforced, all 5 schema tables exist idempotently, `FindOrCreate` is correctly upsert-safe, and `MigrateFromJSON` imports legacy tasks transactionally and renames the source file.

This task delivers R009 (SQLite Persistence) and the user data operations that underpin R004 (Multi-User Support) and R005 (User Auto-Provisioning).

## Steps

1. Fill in `internal/db/db.go` — real `Open()` implementation:
   - Build DSN: `fmt.Sprintf("file:%s?_foreign_keys=on&_journal_mode=WAL", path)`
   - `os.MkdirAll(filepath.Dir(path), 0755)` before `sql.Open`
   - `sql.Open("sqlite", dsn)` — driver name is `"sqlite"` for modernc
   - `db.SetMaxOpenConns(1)` — avoid connection pool complications with pragmas
   - Verify WAL: `db.QueryRow("PRAGMA journal_mode").Scan(&mode)` — `log.Printf` confirming mode; `log.Printf("WARN: WAL not applied, mode=%s", mode)` if mode != "wal"
   - Call `applySchema(db)` — unexported function defined in schema.go
   - Return `&DB{db}`, nil

2. Create `internal/db/schema.go` — schema constants and application:
   - Unexported `applySchema(db *sql.DB) error` that executes all 5 `CREATE TABLE IF NOT EXISTS` statements in a single `db.Exec` call (or sequentially — both are fine)
   - Schema exactly as specified in S01-RESEARCH.md: `users`, `projects`, `tasks`, `labels`, `task_labels`
   - `MigrateFromJSON(db *DB, jsonPath string) error` implementation:
     - If `os.Stat(jsonPath)` returns `os.IsNotExist` → return nil
     - Decode `jsonPath` into `[]legacyTask` (unexported struct: `ID int`, `Title string`, `Description string`, `Status string`)
     - Begin transaction
     - `INSERT OR IGNORE INTO projects (name, path) VALUES ("workspace", expandedHomePath)` — use `os.UserHomeDir()` to build `~/IdeaProjects/workspace`
     - `SELECT id FROM projects WHERE name = "workspace"` for the project_id
     - For each legacy task: `INSERT INTO tasks (project_id, title, description, status, position) VALUES (...)` with `position = float64(i+1) * 1000`
     - Commit
     - `os.Rename(jsonPath, jsonPath+".migrated")`
     - `log.Printf("MigrateFromJSON: migrated %d tasks", len(tasks))`

3. Fill in `internal/db/users.go` — `FindOrCreate`:
   - `INSERT OR IGNORE INTO users (login, name) VALUES (?, ?)`
   - `SELECT id, login, name, created_at FROM users WHERE login = ?`
   - Return populated `User`

4. Fill in `internal/db/users.go` — `List`:
   - `SELECT id, login, name, created_at FROM users ORDER BY id`
   - Scan rows into `[]User`, return

5. Run `go test -v ./internal/db/...` — verify all tests pass including WAL, FK, FindOrCreate idempotency, MigrateFromJSON absent + populated cases

## Must-Haves

- [ ] `db.Open()` uses DSN with `_foreign_keys=on&_journal_mode=WAL` (not separate PRAGMA calls)
- [ ] `db.Open()` calls `SetMaxOpenConns(1)`
- [ ] `db.Open()` logs WAL mode confirmation (or warning if not "wal")
- [ ] `applySchema` creates all 5 tables; safe to call on existing DB
- [ ] `MigrateFromJSON` is a no-op (returns nil) when `jsonPath` does not exist
- [ ] `MigrateFromJSON` runs in a transaction — partial failure rolls back
- [ ] `MigrateFromJSON` renames `jsonPath` to `jsonPath+".migrated"` after commit
- [ ] `FindOrCreate` with the same login twice returns the same `User.ID`
- [ ] `go test ./internal/db/...` exits 0

## Verification

- `go test -v ./internal/db/...` — all 9+ tests pass
- Spot-check: `TestWALModeEnabled` confirms `PRAGMA journal_mode` returns `"wal"`
- Spot-check: `TestForeignKeysEnforced` confirms FK violation returns an error
- Spot-check: `TestMigrateFromJSONMigrates` confirms `.migrated` rename and task count in DB

## Observability Impact

- Signals added/changed: `log.Printf("db: WAL mode confirmed")` or warn on mismatch. `log.Printf("MigrateFromJSON: migrated %d tasks", n)` on startup.
- How a future agent inspects this: `sqlite3 data.db '.tables'` confirms schema. `sqlite3 data.db 'SELECT * FROM users'` confirms users. `go test -v ./internal/db/...` shows per-test results.
- Failure state exposed: `Open()` error message includes path. `MigrateFromJSON` logs the exact step that failed. FK violation errors from `database/sql` include the constraint name.

## Inputs

- `internal/db/db.go` (T01 stub) — `DB` and `User` types already defined; fill in `Open()`
- `internal/db/users.go` (T01 stub) — function signatures defined; fill in bodies
- `internal/db/db_test.go` (T01) — test suite already written; these tests define what "correct" means
- S01-RESEARCH.md — exact schema SQL, DSN format, modernc driver name `"sqlite"`, MigrateFromJSON algorithm
- `~/.local/share/workspace-manager/tasks.json` — real legacy file with 2 tasks (IDs 2, 3); tests use a temp copy

## Expected Output

- `internal/db/db.go` — real `Open()` with WAL+FK via DSN, `SetMaxOpenConns(1)`, WAL log, `applySchema` call
- `internal/db/schema.go` — 5 `CREATE TABLE IF NOT EXISTS` statements + transactional `MigrateFromJSON`
- `internal/db/users.go` — real `FindOrCreate` (INSERT OR IGNORE + SELECT) and `List` (SELECT *)
- `go test ./internal/db/...` — exits 0
