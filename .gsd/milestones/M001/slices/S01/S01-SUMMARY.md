---
id: S01
parent: M001
milestone: M001
provides:
  - internal/db package (DB/User types, Open with WAL+FK, FindOrCreate, List, MigrateFromJSON)
  - internal/db/schema.go (5 tables: users, projects, tasks, labels, task_labels — idempotent CREATE)
  - internal/auth package (unexported contextKey, Middleware with Tailscale header + dev@local fallback, UserFromContext)
  - main.go wired with db.Open, MigrateFromJSON, auth.Middleware wrapping all handlers
requires: []
affects:
  - S02
  - S03
  - S04
  - S05
key_files:
  - internal/db/db.go
  - internal/db/schema.go
  - internal/db/users.go
  - internal/db/db_test.go
  - internal/auth/middleware.go
  - internal/auth/middleware_test.go
  - main.go
key_decisions:
  - D012: modernc DSN pragma format — `_pragma=journal_mode%3DWAL` not `_journal_mode=WAL`
  - D013: No AUTOINCREMENT — INTEGER PRIMARY KEY avoids sqlite_sequence table
  - Middleware stores &user pointer — non-nil even on FindOrCreate error
  - MigrateFromJSON failure is warn-only at startup (migration is advisory, not blocking)
patterns_established:
  - openTestDB(t) helper with t.TempDir() temp files (not :memory:) — required for WAL tests
  - DSN: file:<path>?_pragma=journal_mode%3DWAL&_pragma=foreign_keys%3DON
  - SetMaxOpenConns(1) — pragma isolation on single connection
  - INSERT OR IGNORE + SELECT for idempotent FindOrCreate
  - MigrateFromJSON: tx → inserts → commit → os.Rename (atomic, no partial state)
  - auth.Middleware(db)(handler) wrapping — all handlers inherit user identity
  - dev@local fallback — zero-config local dev without Tailscale headers
observability_surfaces:
  - "db: WAL mode confirmed" logged on every Open() call
  - "db: WARN: WAL not applied, mode=X" if WAL pragma fails
  - "MigrateFromJSON: migrated N tasks" after successful import
  - "auth: FindOrCreate(%q): %v" on per-request DB failure
  - sqlite3 data.db 'SELECT * FROM users' — inspect provisioned users
  - sqlite3 data.db 'PRAGMA journal_mode' → wal
  - go test -v ./internal/db/... ./internal/auth/... — granular per-test output
drill_down_paths:
  - .gsd/milestones/M001/slices/S01/tasks/T01-SUMMARY.md
  - .gsd/milestones/M001/slices/S01/tasks/T02-SUMMARY.md
  - .gsd/milestones/M001/slices/S01/tasks/T03-SUMMARY.md
duration: ~50min total (T01: 15m, T02: 25m, T03: 10m)
verification_result: passed
completed_at: 2026-03-13
---

# S01: SQLite Foundation + Auth

**SQLite opens in WAL mode with FK enforcement, 5-table schema is live, user identity auto-provisions from Tailscale headers on every request, existing tasks.json migrates atomically — `go test ./...` is fully green.**

## What Happened

Three tasks executed sequentially over ~50 minutes, each building on the previous.

**T01 — Stubs + tests (15m):** Locked the exported API surface before any implementation. `internal/db` got `DB`/`User` types and stub signatures for `Open`/`FindOrCreate`/`List`/`MigrateFromJSON`. `internal/auth` got the unexported `contextKey` type, a pass-through `Middleware` stub, and a fully-implemented `UserFromContext` (pure type assertion, no DB needed). Two test files — 9 db tests, 6 auth tests — all compiling but failing on "not implemented". Existing kanban and server tests stayed green throughout. Tests use `t.TempDir()` real-file DBs (not `:memory:`) so WAL mode is testable in T02.

**T02 — SQLite data layer (25m):** Filled in real implementations. Two driver-specific issues discovered and resolved: (1) modernc.org/sqlite v1.46.1 only accepts `_pragma=X%3DY` DSN format — not the `_journal_mode=WAL` shorthand that mattn/go-sqlite3 uses (D012). (2) `AUTOINCREMENT` creates a hidden `sqlite_sequence` table, bloating the table count to 6 and breaking `TestOpenCreatesSchema` — removed it since `INTEGER PRIMARY KEY` gives identical semantics (D013). `MigrateFromJSON` wraps all inserts in a transaction, commits, then renames the source file to `.migrated` — atomic, no partial state possible. All 9 db tests green.

**T03 — Auth middleware + main.go wiring (10m):** Implemented `Middleware`: reads `Tailscale-User-Login` (falls back to `dev@local`), reads `Tailscale-User-Name` (derives from login by stripping `@domain` when absent), calls `db.FindOrCreate`, stores `&user` in context via `contextKey{}`. On `FindOrCreate` error, logs and continues — request proceeds with zero `User`, never 500s. `main.go` wired: `db.Open` (fatal on failure) → `db.MigrateFromJSON` (warn-only) → `auth.Middleware(database)` wrapping the entire server handler. All 6 auth tests green, full suite green.

## Verification

```
go test -v ./internal/db/...   # 9/9 PASS
go test -v ./internal/auth/... # 6/6 PASS
go test ./...                  # all packages green (auth, db, kanban, server)
go build ./...                 # exits 0
```

Observability confirmed working:
- `"db: WAL mode confirmed"` appears in every test run that calls `Open`
- `"MigrateFromJSON: migrated 2 tasks"` appears in `TestMigrateFromJSONMigrates`

## Requirements Advanced

- **R004** (Multi-User Support) — auth middleware attaches a unique user record to every request; concurrent access safe via WAL mode
- **R005** (User Auto-Provisioning) — `FindOrCreate` idempotently provisions users from `Tailscale-User-Login` on first request; `dev@local` fallback for local dev
- **R009** (SQLite Persistence) — WAL-mode SQLite with FK enforcement replaces flat JSON; 5-table schema live

## Requirements Validated

- **R004** — contract-validated: `FindOrCreate` idempotency proven in `TestFindOrCreateIdempotent`; concurrent-safe WAL mode confirmed in `TestWALModeEnabled`
- **R005** — contract-validated: header extraction, `dev@local` fallback, name derivation all proven in auth test suite
- **R009** — contract-validated: WAL mode, FK enforcement, schema creation, migration all proven in db test suite

## New Requirements Surfaced

- none

## Requirements Invalidated or Re-scoped

- none

## Deviations

- **modernc DSN format (D012):** Research doc stated `_journal_mode=WAL` works with modernc — incorrect for v1.46.1. Actual working format is `_pragma=journal_mode%3DWAL`. No functional impact, but any downstream code constructing DSNs for modernc must use the URL-encoded `_pragma` form.
- **AUTOINCREMENT removed (D013):** Schema research included `AUTOINCREMENT`. Removed because it creates `sqlite_sequence` extra table. `INTEGER PRIMARY KEY` is functionally equivalent for this use case.
- **`DB.Close()` added to stub (T01 deviation):** Not in T01 plan. Required so auth test cleanup can call it without accessing unexported `d.db`. Zero cost.

## Known Limitations

- Auth middleware silently continues with zero `User{}` on `FindOrCreate` error — downstream handlers that assume a non-zero user ID will silently store `user_id = 0`. Acceptable for the prototype; S03 task creation should validate the user ID before inserting.
- `MigrateFromJSON` only migrates tasks from the tasks.json schema — no labels, no assignees. These fields didn't exist in the JSON store.
- No schema migration versioning — `applySchema` is idempotent but doesn't handle ALTER TABLE for future column additions. S03 may need to extend this.

## Follow-ups

- S03 task creation: validate `createdBy` user ID before insert — don't silently store 0
- Future schema changes: consider adding a `schema_version` table or simple migration runner before S03 adds new columns

## Files Created/Modified

- `internal/db/db.go` — DB/User types, real Open() with WAL+FK DSN, SetMaxOpenConns(1), WAL log, applySchema call, Close()
- `internal/db/schema.go` — new: 5 CREATE TABLE IF NOT EXISTS statements + MigrateFromJSON transactional import
- `internal/db/users.go` — real FindOrCreate (INSERT OR IGNORE + SELECT) and List
- `internal/db/db_test.go` — new: 9-test whitebox suite (temp-file DBs, WAL/FK/user CRUD/migration)
- `internal/auth/middleware.go` — contextKey, real Middleware (header extraction, dev@local, FindOrCreate, context attach), UserFromContext
- `internal/auth/middleware_test.go` — new: 6-test blackbox suite (Tailscale header, fallback, context, name derivation)
- `main.go` — wires db.Open, MigrateFromJSON, auth.Middleware around server handler

## Forward Intelligence

### What the next slice should know
- modernc.org/sqlite DSN params: use `_pragma=X%3DY` form only — the `_journal_mode` and `_foreign_keys` shorthands are silently ignored. DSN in db.go is the authoritative reference.
- `db.FindOrCreate` signature is `FindOrCreate(login, name string) (User, error)` — takes both login and display name. S02/S03 don't need FindOrCreate for users (only auth middleware calls it), but the signature matters if you're reading the interface.
- `SetMaxOpenConns(1)` is intentional — not a bug. Single connection preserves PRAGMA state. Don't "fix" this.
- The auth middleware stores `&user` (pointer to stack value) in context. `UserFromContext` returns `(*db.User, bool)`. Always check the bool before using the pointer.
- `MigrateFromJSON` is safe to call even if tasks.json doesn't exist — returns nil immediately.

### What's fragile
- WAL mode tests require real files (not `:memory:`) — if any future test helper switches to in-memory DBs, WAL/FK tests will silently become invalid. The `openTestDB` helper in both test files enforces this correctly.
- `applySchema` runs all 5 CREATE statements in a single `db.Exec` call — any SQL syntax error in any table will fail the whole schema silently. Worth splitting if schema grows complex.

### Authoritative diagnostics
- `go test -v ./internal/db/... ./internal/auth/...` — per-test output with WAL confirmation logs; trust this over grep
- `sqlite3 <data.db> 'PRAGMA journal_mode'` → must return `wal` (not `delete`) — if it returns `delete`, the DSN pragma isn't being applied
- `sqlite3 <data.db> '.tables'` → must return exactly: `labels  projects  task_labels  tasks  users`

### What assumptions changed
- Research assumed `_journal_mode=WAL` works with modernc — it doesn't in v1.46.1. Use `_pragma=journal_mode%3DWAL`.
- Research assumed AUTOINCREMENT is needed for auto-increment behavior — it isn't. INTEGER PRIMARY KEY is sufficient and cleaner.
