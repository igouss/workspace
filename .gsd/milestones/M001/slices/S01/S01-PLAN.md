# S01: SQLite Foundation + Auth

**Goal:** SQLite schema is live, user identity is auto-provisioned from the Tailscale-User-Login header on every request, and `go test ./...` passes with the new data layer. The server correctly attaches an authenticated user to every request context.
**Demo:** `go test ./...` passes including `internal/db` and `internal/auth` packages. The server starts, reads `Tailscale-User-Login`, calls `db.FindOrCreate`, and exposes the user via `auth.UserFromContext`. Existing tasks.json tasks are migrated into the SQLite "workspace" project on first startup.

## Must-Haves

- `db.Open(path)` opens a WAL-mode SQLite connection with foreign keys enforced
- Schema creates all 5 tables idempotently (`CREATE TABLE IF NOT EXISTS`)
- `db.FindOrCreate(login, name)` returns a consistent `User` row (same ID across calls)
- `db.List()` returns all users
- Auth middleware reads `Tailscale-User-Login` header; falls back to `dev@local` when absent
- `Tailscale-User-Name` used as the display name; derived from login when absent
- `auth.UserFromContext(ctx)` extracts the user attached by the middleware
- Context key is an unexported struct type — no string-based key forgery possible
- `MigrateFromJSON` imports existing tasks.json tasks into the "workspace" project (no-op if file absent)
- tasks.json renamed to tasks.json.migrated after successful migration (prevents re-run)
- `main.go` wires `db.Open` + `auth.Middleware` + `MigrateFromJSON` at startup
- `go test ./...` passes end-to-end — existing kanban and server tests unmodified and green

## Proof Level

- This slice proves: contract
- Real runtime required: no
- Human/UAT required: no

## Verification

- `go test ./internal/db/...` — all db tests pass: schema creation, WAL mode, FK enforcement, FindOrCreate idempotency, List, MigrateFromJSON (absent file + populated file)
- `go test ./internal/auth/...` — all auth middleware tests pass: Tailscale header, dev@local fallback, UserFromContext extraction, name derivation
- `go test ./...` — full suite passes; no existing test regresses

## Observability / Diagnostics

- Runtime signals: `db.Open` logs confirmed WAL mode with `log.Printf`; warns if WAL not applied. `MigrateFromJSON` logs migrated task count. Auth middleware is silent (context attachment is not a loggable event).
- Inspection surfaces: `sqlite3 ~/.local/share/workspace-manager/data.db 'SELECT * FROM users'`. `go test -v ./internal/db/...` for granular sub-test output.
- Failure visibility: `db.Open` returns error with path context. `FindOrCreate` returns the SQL error on constraint violation. `MigrateFromJSON` returns error on parse failure or DB write failure (migration is transactional — partial writes roll back). Auth middleware always succeeds (fallback guaranteed) — no error path to expose.
- Redaction constraints: Login names (Tailscale email addresses) are logged. No passwords, tokens, or sensitive payloads exist in this slice.

## Integration Closure

- Upstream surfaces consumed: nothing (first slice)
- New wiring introduced: `main.go` composes `db.Open(dataDir+"/data.db")` → `auth.Middleware(db)` wraps the existing `server.Server` handler → `MigrateFromJSON(db, jsonPath)` called after Open. The existing `kanban.Store` and `manager.Manager` are untouched.
- What remains before the milestone is truly usable end-to-end: S02 (project discovery + project-scoped session routes), S03 (task CRUD backed by SQLite), S04 (full frontend), S05 (SSE live updates)

## Tasks

- [x] **T01: Create package stubs and failing test suite** `est:30m`
  - Why: Establishes exported type signatures and verification targets before any real implementation. Tests compile but fail — that's the correct initial state for test-first development.
  - Files: `internal/db/db.go`, `internal/db/users.go`, `internal/auth/middleware.go`, `internal/db/db_test.go`, `internal/auth/middleware_test.go`
  - Do: Create `internal/db/` package with `DB` type, `User` type, and stub `Open`/`FindOrCreate`/`List` signatures. Create `internal/auth/` package with unexported `contextKey` and stub `Middleware`/`UserFromContext` signatures. Write test files with real assertions covering schema, WAL, FK, user CRUD, MigrateFromJSON, and auth middleware behaviors. Verify stubs compile; verify existing tests still pass.
  - Verify: `go build ./...` succeeds (stubs compile). `go test ./internal/kanban/... ./internal/server/...` passes. `go test ./internal/db/... ./internal/auth/...` fails with test failures (not compile errors) — expected.
  - Done when: All stub signatures compile cleanly, test files contain substantive assertions, existing test suite remains green.

- [x] **T02: Implement SQLite data layer** `est:45m`
  - Why: Delivers R009 (SQLite Persistence) and the user operations required by R004/R005. Makes the db package tests green.
  - Files: `internal/db/db.go`, `internal/db/schema.go`, `internal/db/users.go`
  - Do: Fill in `db.Open()` with DSN `file:path?_foreign_keys=on&_journal_mode=WAL`, `SetMaxOpenConns(1)`, WAL mode log confirmation. Create `internal/db/schema.go` with 5 `CREATE TABLE IF NOT EXISTS` statements per the researched schema. Implement `MigrateFromJSON()` — decode legacy tasks.json, begin transaction, FindOrCreate "workspace" project, insert tasks with `position = float64(i+1)*1000`, commit, rename file to `.migrated`. Implement `FindOrCreate()` via `INSERT OR IGNORE` + `SELECT`. Implement `List()` via `SELECT *`.
  - Verify: `go test -v ./internal/db/...` exits 0 — all sub-tests pass including WAL confirmation, FK enforcement, FindOrCreate idempotency, MigrateFromJSON no-op and migrate cases.
  - Done when: `go test ./internal/db/...` exits 0.

- [x] **T03: Implement auth middleware and wire into main** `est:30m`
  - Why: Delivers R004 and R005 at the HTTP boundary. Connects the db layer to every request. Completes the S01 boundary contract. `go test ./...` goes fully green.
  - Files: `internal/auth/middleware.go`, `main.go`
  - Do: Fill in `Middleware(db)` — extract `Tailscale-User-Login` (fallback `dev@local`), extract `Tailscale-User-Name` (fallback: strip `@domain` from login, or full login if no `@`), call `db.FindOrCreate`, attach `*db.User` via `context.WithValue` using unexported `contextKey{}`. Fill in `UserFromContext(ctx)` via type assertion on `contextKey{}`. In `main.go`: call `db.Open(dataDir+"/data.db")`, call `db.MigrateFromJSON(db, dataDir+"/tasks.json")`, wrap `srv` handler with `auth.Middleware(db)`. Run full test suite.
  - Verify: `go test ./...` exits 0 — all packages green including new auth package.
  - Done when: `go test ./...` exits 0 with zero failures, zero skips in new packages.

## Files Likely Touched

- `internal/db/db.go`
- `internal/db/schema.go`
- `internal/db/users.go`
- `internal/db/db_test.go`
- `internal/auth/middleware.go`
- `internal/auth/middleware_test.go`
- `main.go`
