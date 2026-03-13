---
id: T01
parent: S01
milestone: M001
provides:
  - internal/db package stub (DB, User types; Open, Close, FindOrCreate, List, MigrateFromJSON signatures)
  - internal/auth package stub (contextKey, Middleware, UserFromContext signatures)
  - 9-test db suite (schema, WAL, FK, user CRUD, migration — all failing, all compiling)
  - 6-test auth middleware suite (header extraction, fallback, context, name derivation — 5 failing + 1 passing)
key_files:
  - internal/db/db.go
  - internal/db/users.go
  - internal/db/db_test.go
  - internal/auth/middleware.go
  - internal/auth/middleware_test.go
key_decisions:
  - UserFromContext is fully implemented in the stub (pure type assertion — no DB needed); TestUserFromContextMissing passes in T01
  - DB.Close() exported on the stub so test helpers can register cleanup without exposing internal *sql.DB
  - Tests use temp file DBs (not :memory:) so WAL mode tests are valid in T02 (WAL requires a real file)
  - db_test.go uses package db (whitebox) to access d.db *sql.DB for PRAGMA and sqlite_master queries
patterns_established:
  - openTestDB(t) helper pattern used in both db and auth test files — Open(filepath.Join(t.TempDir(), "test.db"))
  - All db tests and 5/6 auth tests fail on "Open: not implemented" — clean failure message, no panics
observability_surfaces:
  - "go test -v ./internal/db/... ./internal/auth/..." shows exactly which contracts are unmet (living spec for T02/T03)
duration: ~15m
verification_result: passed
completed_at: 2026-03-13
blocker_discovered: false
---

# T01: Create package stubs and failing test suite

**Exported API surface locked for internal/db and internal/auth; 15 test functions compile and fail cleanly on "not implemented".**

## What Happened

Created three stub files and two test files. The stubs define every type and function signature that T02 and T03 will fill in — no design decisions deferred to later tasks.

`internal/db/db.go`: `DB` struct (wraps `*sql.DB`), `User` struct (ID/Login/Name/CreatedAt), `Open` stub, `Close` method. `Close` is exported so test cleanup can call it without accessing the unexported `db.db` field.

`internal/db/users.go`: `FindOrCreate`, `List`, `MigrateFromJSON` stubs — all return `"not implemented"`.

`internal/auth/middleware.go`: unexported `contextKey` struct, `Middleware` stub (passes through to next handler without attaching a user), `UserFromContext` fully implemented (type assertion on context — correct behavior, no DB needed).

`internal/db/db_test.go`: 9 tests in `package db` (whitebox) so they can access `d.db` for raw PRAGMA and `sqlite_master` queries. Tests use `openTestDB(t)` helper with `t.TempDir()` temp files (not `:memory:`) so WAL mode tests work correctly in T02.

`internal/auth/middleware_test.go`: 6 tests in `package auth_test`. Uses same `openTestDB` pattern. `TestUserFromContextMissing` passes immediately (pure function, no DB dependency).

## Verification

```
go build ./...           → exit 0 (all stubs compile)
go test ./internal/kanban/... ./internal/server/...  → exit 0, 18 tests pass
go test ./internal/db/... → exit 1, 9 FAIL (Open: not implemented) ✓ expected
go test ./internal/auth/... → exit 1, 5 FAIL (db.Open: not implemented), 1 PASS (TestUserFromContextMissing) ✓ expected
```

## Diagnostics

Run `go test -v ./internal/db/... ./internal/auth/...` to see which contracts are unmet. Each failing test maps 1:1 to a T02/T03 requirement. The error message "not implemented" identifies exactly which stub needs filling.

## Deviations

- Added `DB.Close() error` method to `db.go` (not in T01 plan). Required so `auth_test` can register cleanup without importing internals. Zero cost — T02 will implement it as a trivial `d.db.Close()` pass-through.
- `TestUserFromContextMissing` passes in T01 because `UserFromContext` is already correct (type-asserts context value — no DB involvement). This is correct behavior, not a deviation: the test suite exits non-zero overall.

## Known Issues

None. The "not implemented" returns are intentional stubs.

## Files Created/Modified

- `internal/db/db.go` — DB/User types, Open stub, Close stub
- `internal/db/users.go` — FindOrCreate, List, MigrateFromJSON stubs
- `internal/db/db_test.go` — 9-test suite (whitebox, temp-file DBs)
- `internal/auth/middleware.go` — contextKey, Middleware stub, UserFromContext implementation
- `internal/auth/middleware_test.go` — 6-test suite (blackbox, temp-file DBs)
