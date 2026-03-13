# S01: SQLite Foundation + Auth — UAT

**Milestone:** M001
**Written:** 2026-03-13

## UAT Type

- UAT mode: artifact-driven
- Why this mode is sufficient: S01 is a data layer + middleware slice with no UI changes. All contracts are fully provable via `go test` — the test suite exercises every specified behavior including edge cases. No runtime or human interaction is required at this proof level.

## Preconditions

- Go toolchain installed and `go build ./...` exits 0
- Working directory: `/home/elendal/IdeaProjects/workspace`
- No existing `data.db` file in the test working directory (tests use `t.TempDir()` for isolation)
- `modernc.org/sqlite` dependency present in `go.mod` (pure Go, no CGO needed)

## Smoke Test

```bash
go test ./... 
```
**Expected:** All packages exit 0. No failures, no skips in `internal/db` or `internal/auth`. Output includes `ok workspace-manager/internal/db` and `ok workspace-manager/internal/auth`.

---

## Test Cases

### 1. SQLite opens with WAL mode confirmed

```bash
go test -v -run TestWALModeEnabled ./internal/db/...
```

1. Test opens a real-file DB via `db.Open(filepath.Join(t.TempDir(), "test.db"))`
2. Issues `PRAGMA journal_mode` via raw `*sql.DB` query
3. **Expected:** Test passes. Log output contains `"db: WAL mode confirmed"`. PRAGMA returns `"wal"`.

### 2. Foreign key enforcement is active

```bash
go test -v -run TestForeignKeysEnforced ./internal/db/...
```

1. Test opens DB, then attempts to INSERT a task row with a non-existent `project_id` FK reference
2. **Expected:** Test passes. The INSERT returns a foreign key constraint error. SQLite does not silently accept the orphaned row.

### 3. Schema creates exactly 5 tables idempotently

```bash
go test -v -run TestOpenCreatesSchema ./internal/db/...
```

1. Test opens DB (which calls `applySchema` internally)
2. Queries `sqlite_master` for `type='table'`
3. **Expected:** Exactly 5 tables: `users`, `projects`, `tasks`, `labels`, `task_labels`. No `sqlite_sequence` table (AUTOINCREMENT is absent from schema).
4. Re-open the same DB path — `applySchema` runs again via `CREATE TABLE IF NOT EXISTS`
5. **Expected:** Same 5 tables, no error, no duplicates.

### 4. FindOrCreate is idempotent — same ID on repeated calls

```bash
go test -v -run TestFindOrCreateIdempotent ./internal/db/...
```

1. Call `db.FindOrCreate("alice@example.com", "Alice")` on a fresh DB
2. Record the returned `User.ID`
3. Call `db.FindOrCreate("alice@example.com", "Alice")` again
4. **Expected:** Both calls return the same non-zero `User.ID`. No error on either call. Only one row exists in `users` table.

### 5. FindOrCreate creates a new user with correct fields

```bash
go test -v -run TestFindOrCreateNewUser ./internal/db/...
```

1. Call `db.FindOrCreate("bob@example.com", "Bob")` on a fresh DB
2. **Expected:** Returns `User` with non-zero `ID`, `Login == "bob@example.com"`, `Name == "Bob"`, non-zero `CreatedAt`.

### 6. FindOrCreate handles empty display name (fallback to login)

```bash
go test -v -run TestFindOrCreateNameFallback ./internal/db/...
```

1. Call `db.FindOrCreate("carol@example.com", "")` — empty name
2. **Expected:** Test passes. User is created without error. (Name field stored as-is; name derivation is the auth middleware's responsibility, not db layer's.)

### 7. List returns all users

```bash
go test -v -run TestUserList ./internal/db/...
```

1. Create 2 users via `FindOrCreate`
2. Call `db.List()`
3. **Expected:** Returns slice of length 2 containing both users. No error.

### 8. MigrateFromJSON — absent file is a no-op

```bash
go test -v -run TestMigrateFromJSONAbsent ./internal/db/...
```

1. Call `db.MigrateFromJSON(d, "/nonexistent/path/tasks.json")`
2. **Expected:** Returns `nil`. No error. No rows inserted. No file created. Log does not contain "MigrateFromJSON: migrated".

### 9. MigrateFromJSON — migrates tasks and renames file

```bash
go test -v -run TestMigrateFromJSONMigrates ./internal/db/...
```

1. Test writes a valid tasks.json fixture with 2 tasks to `t.TempDir()`
2. Calls `db.MigrateFromJSON(d, tmpFile)`
3. **Expected:**
   - Returns `nil`
   - Log output contains `"MigrateFromJSON: migrated 2 tasks"`
   - A "workspace" project row exists in the `projects` table
   - 2 task rows exist in `tasks`, each with `project_id` pointing to the workspace project
   - Tasks have `position` values `1000.0` and `2000.0` (float64 * 1000)
   - Source file renamed to `tasks.json.migrated` — original path no longer exists
4. Call `MigrateFromJSON` again with the `.migrated` path
5. **Expected:** File-not-found returns nil (no double-migration possible)

### 10. Auth middleware extracts Tailscale-User-Login header

```bash
go test -v -run TestMiddlewareTailscaleHeader ./internal/auth/...
```

1. Build a test HTTP handler wrapped with `auth.Middleware(db)`
2. Send request with header `Tailscale-User-Login: user@tailscale.com`
3. Inside the handler, call `auth.UserFromContext(r.Context())`
4. **Expected:** Test passes. Returns `(*db.User, true)` where `User.Login == "user@tailscale.com"`. User row exists in DB.

### 11. Auth middleware falls back to dev@local when header absent

```bash
go test -v -run TestMiddlewareDevLocalFallback ./internal/auth/...
```

1. Send request with NO `Tailscale-User-Login` header
2. Retrieve user from context inside handler
3. **Expected:** Test passes. `User.Login == "dev@local"`. No 500 or panic.

### 12. Auth middleware derives display name from header

```bash
go test -v -run TestMiddlewareNameFromHeader ./internal/auth/...
```

1. Send request with `Tailscale-User-Login: user@tailscale.com` AND `Tailscale-User-Name: User Name`
2. **Expected:** `User.Name == "User Name"` (header value used as-is).

### 13. Auth middleware derives name from login when Name header absent

```bash
go test -v -run TestMiddlewareNameDerivedFromLogin ./internal/auth/...
```

1. Send request with `Tailscale-User-Login: charlie@example.com`, NO `Tailscale-User-Name` header
2. **Expected:** `User.Name == "charlie"` (portion before `@` stripped from login).

### 14. UserFromContext returns false when no user in context

```bash
go test -v -run TestUserFromContextMissing ./internal/auth/...
```

1. Call `auth.UserFromContext(context.Background())` — plain context with nothing stored
2. **Expected:** Returns `(nil, false)`. No panic.

### 15. Full suite passes with no regressions

```bash
go test ./...
```

1. Run full test suite including `internal/kanban` and `internal/server` (pre-existing tests)
2. **Expected:** All packages exit 0. Pre-existing 18 tests in kanban/server remain green. No new failures introduced by S01 changes to `main.go`.

---

## Edge Cases

### Context key is unexported — no string-based forgery

1. In any package that does NOT import `internal/auth`, attempt to read the user from a context using a string key `"user"` or `"contextKey"` or any other value
2. **Expected:** Retrieval fails — returns nil. The unexported `contextKey{}` struct type is the only valid key; it cannot be referenced from outside the `auth` package.

### FindOrCreate under concurrent calls (WAL mode)

1. WAL mode is enabled (verified by `TestWALModeEnabled`)
2. Multiple concurrent `FindOrCreate` calls with the same login would use `INSERT OR IGNORE` — the INSERT is a no-op if the row already exists, then SELECT returns the existing row
3. **Expected behavior (design-time):** Idempotent. Single row per login. No duplicate key errors.
4. **Note:** Not explicitly tested in the suite, but `INSERT OR IGNORE` + `SELECT` is the standard SQLite upsert pattern — WAL mode provides the isolation needed.

### MigrateFromJSON parse failure rolls back

1. Write a malformed JSON file (not valid tasks.json structure) to temp path
2. Call `MigrateFromJSON` with that path
3. **Expected:** Returns a parse error. No rows written to DB. Source file NOT renamed (rename only happens on success). Caller receives the error.

### Migration file already renamed — second startup is a no-op

1. First startup: `tasks.json` exists → migration runs → file renamed to `tasks.json.migrated`
2. Second startup: `tasks.json` is gone (renamed) → `MigrateFromJSON("tasks.json")` finds no file → returns nil immediately
3. **Expected:** No double-migration. Data.db unchanged on second run.

---

## Failure Signals

- `go test ./internal/db/...` exits non-zero — any of the 9 db tests failing
- `go test ./internal/auth/...` exits non-zero — any of the 6 auth tests failing
- `go build ./...` exits non-zero — type or signature mismatch in stubs
- Log output contains `"db: WARN: WAL not applied"` — DSN pragma not being applied (check `_pragma=journal_mode%3DWAL` format)
- `sqlite_master` returns 6 tables (includes `sqlite_sequence`) — AUTOINCREMENT crept back into schema
- Auth test panics with nil pointer — `UserFromContext` guard (`ok && u != nil`) removed
- Pre-existing kanban/server tests regress — `main.go` changes broke existing integration

---

## Requirements Proved By This UAT

- **R004** (Multi-User Support) — `FindOrCreate` idempotency + WAL mode proven; user record created per identity
- **R005** (User Auto-Provisioning) — Tailscale header extraction, `dev@local` fallback, and name derivation all proven in auth test suite
- **R009** (SQLite Persistence) — WAL mode, FK enforcement, 5-table schema, atomic migration proven in db test suite

---

## Not Proven By This UAT

- Real HTTP request from a Tailscale-gated Caddy proxy (requires live network + Caddy config) — deferred to operational verification
- Concurrent multi-user write safety under actual load — WAL mode is configured and correct, but load testing is out of scope for this slice
- tasks.json migration in production (actual `~/.local/share/workspace-manager/tasks.json`) — proven in test with fixture file; production path verified only on first production deploy
- S02/S03/S04/S05 behaviors — all downstream slices depend on S01 contracts but are not tested here

---

## Notes for Tester

- All tests use isolated `t.TempDir()` databases — they cannot interfere with any production `data.db` file
- The test suite does NOT require Tailscale to be running — the middleware is tested directly via HTTP headers in synthetic requests
- `go test -v` shows WAL confirmation log lines — seeing `"db: WAL mode confirmed"` is the fastest way to verify the DSN is correct
- If any test fails with "not implemented", a stub was not filled in — check T02 (db) and T03 (auth) implementations
- If `TestOpenCreatesSchema` fails with "expected 5 tables, got 6", AUTOINCREMENT crept back into the schema
- The `dev@local` fallback is intentional and correct for local development — don't "fix" it by requiring the Tailscale header
