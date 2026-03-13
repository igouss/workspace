---
estimated_steps: 5
estimated_files: 5
---

# T01: Create package stubs and failing test suite

**Slice:** S01 — SQLite Foundation + Auth
**Milestone:** M001

## Description

Establish the exported API surface for `internal/db` and `internal/auth` before any real implementation. Create minimal stub files so the packages compile, then write the full test suite that will drive T02 and T03. Tests must compile cleanly but fail — that is the correct initial state.

The stubs define the exact types and function signatures that downstream slices will consume. Getting these right now means T02 and T03 are pure fills-in, not design sessions.

## Steps

1. Create `internal/db/db.go` with:
   - package declaration and imports (`database/sql`, `_ "modernc.org/sqlite"`)
   - `DB` struct wrapping `*sql.DB`
   - `User` struct: `ID int64`, `Login string`, `Name string`, `CreatedAt int64`
   - `Open(path string) (*DB, error)` stub — return `nil, fmt.Errorf("not implemented")`

2. Create `internal/db/users.go` with:
   - `func (db *DB) FindOrCreate(login, name string) (User, error)` stub
   - `func (db *DB) List() ([]User, error)` stub
   - `func MigrateFromJSON(db *DB, jsonPath string) error` stub (note: file-level function, not method)

3. Create `internal/auth/middleware.go` with:
   - `package auth` and imports
   - `type contextKey struct{}` (unexported)
   - `func Middleware(db interface{ FindOrCreate(login, name string) (dbUser, error) }) func(http.Handler) http.Handler` — actually: import db package and use `*db.DB` directly, or define the interface inline. Use `*dbpkg.DB` — import as `dbpkg "workspace-manager/internal/db"`.
   - `func UserFromContext(ctx context.Context) (*dbpkg.User, bool)` stub

4. Create `internal/db/db_test.go` with test functions (all should fail with T01 stubs):
   - `TestOpenCreatesSchema` — Open succeeds, then verify 5 tables exist via `sqlite_master`
   - `TestWALModeEnabled` — `PRAGMA journal_mode` returns `"wal"`
   - `TestForeignKeysEnforced` — insert task with invalid project_id → error
   - `TestFindOrCreateNewUser` — FindOrCreate returns user with non-zero ID
   - `TestFindOrCreateIdempotent` — two calls with same login return same ID
   - `TestFindOrCreateNameFallback` — empty name still creates user
   - `TestUserList` — List returns all created users
   - `TestMigrateFromJSONAbsent` — MigrateFromJSON on non-existent path returns nil
   - `TestMigrateFromJSONMigrates` — MigrateFromJSON on valid tasks.json: 2 tasks in DB, project "workspace" created, original file renamed to `.migrated`

5. Create `internal/auth/middleware_test.go` with test functions:
   - `TestMiddlewareTailscaleHeader` — Tailscale-User-Login header used as login
   - `TestMiddlewareDevLocalFallback` — no header → login is "dev@local"
   - `TestMiddlewareUserAttachedToContext` — handler receives non-nil user from UserFromContext
   - `TestUserFromContextMissing` — UserFromContext on plain context returns false
   - `TestMiddlewareNameFromHeader` — Tailscale-User-Name used when present
   - `TestMiddlewareNameDerivedFromLogin` — name derived by stripping @domain when Name header absent

## Must-Haves

- [ ] `internal/db/db.go` compiles with correct `DB` and `User` types exported
- [ ] `internal/db/users.go` compiles with correct `FindOrCreate`, `List`, `MigrateFromJSON` signatures
- [ ] `internal/auth/middleware.go` compiles with correct `Middleware`, `UserFromContext` signatures and unexported `contextKey`
- [ ] `internal/db/db_test.go` exists with ≥9 test functions covering schema, WAL, FK, user CRUD, and migration
- [ ] `internal/auth/middleware_test.go` exists with ≥6 test functions covering header extraction, fallback, context attach/extract, and name derivation
- [ ] `go build ./...` exits 0 (stubs compile)
- [ ] `go test ./internal/kanban/... ./internal/server/...` exits 0 (existing tests unaffected)
- [ ] `go test ./internal/db/... ./internal/auth/...` exits non-zero (tests fail — expected)

## Verification

- `go build ./...` — must succeed
- `go test ./internal/kanban/... ./internal/server/...` — must pass (existing tests not broken)
- `go test ./internal/db/...` — must compile and fail (not panic or have compile errors)
- `go test ./internal/auth/...` — must compile and fail (not panic or have compile errors)

## Observability Impact

- Signals added/changed: None yet (stubs)
- How a future agent inspects this: `go test -v ./internal/db/... ./internal/auth/...` shows which assertions are failing and what the stubs return
- Failure state exposed: Test failure messages identify exactly which contract requirements are unmet — serves as living spec for T02 and T03

## Inputs

- `internal/kanban/store.go` — `Task` struct shape (id, title, description, status, created_at, updated_at) used to design the MigrateFromJSON test fixture
- S01-RESEARCH.md — exact schema SQL, function signatures, and auth middleware spec
- `.gsd/DECISIONS.md` — D001 (modernc.org/sqlite), D002 (Tailscale header)

## Expected Output

- `internal/db/db.go` — compiling stub with `DB`, `User` types and `Open` signature
- `internal/db/users.go` — compiling stub with `FindOrCreate`, `List`, `MigrateFromJSON` signatures
- `internal/auth/middleware.go` — compiling stub with `contextKey`, `Middleware`, `UserFromContext` signatures
- `internal/db/db_test.go` — 9+ test functions asserting full db package contract
- `internal/auth/middleware_test.go` — 6+ test functions asserting full auth middleware contract
