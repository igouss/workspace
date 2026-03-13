---
estimated_steps: 4
estimated_files: 2
---

# T03: Implement auth middleware and wire into main

**Slice:** S01 — SQLite Foundation + Auth
**Milestone:** M001

## Description

Fill in the `internal/auth` package and wire the new db + auth layers into `main.go`. After this task, `go test ./...` passes fully, the server auto-provisions users on every request, and the S01 boundary contract is complete.

This delivers the HTTP-layer half of R004 (Multi-User Support) and R005 (User Auto-Provisioning). The auth middleware is the seam that all future slices depend on for user identity.

## Steps

1. Fill in `internal/auth/middleware.go` — `Middleware(db *dbpkg.DB) func(http.Handler) http.Handler`:
   - Extract `login` from `r.Header.Get("Tailscale-User-Login")`; default to `"dev@local"` if empty
   - Extract `name` from `r.Header.Get("Tailscale-User-Name")`; if empty, derive from login:
     - If login contains `@`, use the part before `@`
     - Otherwise use the full login string
   - Call `db.FindOrCreate(login, name)` — on error, log and continue with zero User (do not 500)
   - `ctx := context.WithValue(r.Context(), contextKey{}, &user)` — store as `*dbpkg.User`
   - Call `next.ServeHTTP(w, r.WithContext(ctx))`

2. Fill in `internal/auth/middleware.go` — `UserFromContext(ctx context.Context) (*dbpkg.User, bool)`:
   - `u, ok := ctx.Value(contextKey{}).(*dbpkg.User)`
   - Return `u, ok && u != nil`

3. Wire `main.go`:
   - Import `workspace-manager/internal/db` and `workspace-manager/internal/auth`
   - After existing `*dataDir` resolution, call `db.Open(filepath.Join(*dataDir, "data.db"))` — `log.Fatal` on error
   - Call `db.MigrateFromJSON(database, filepath.Join(*dataDir, "tasks.json"))` — `log.Printf` warn on error but do not fatal (migration failure must not kill the server)
   - Wrap the `srv` handler: `handler := auth.Middleware(database)(srv)`
   - Pass `handler` to `http.ListenAndServe` instead of `srv` directly

4. Run `go test ./...` — all packages must be green:
   - `internal/db` — already green from T02
   - `internal/auth` — middleware tests now pass
   - `internal/kanban` — unaffected, still green
   - `internal/server` — unaffected, still green (server_test.go uses `server.New` directly without middleware)

## Must-Haves

- [ ] `Middleware` uses unexported `contextKey{}` — no string key, no exported key
- [ ] Login defaults to `"dev@local"` when `Tailscale-User-Login` header is absent
- [ ] Name is derived from login (strip @domain, or full login if no @) when `Tailscale-User-Name` header is absent
- [ ] `UserFromContext` returns `(nil, false)` on a plain `context.Background()`
- [ ] `UserFromContext` returns `(user, true)` after middleware runs
- [ ] `main.go` calls `db.Open` before `kanban.NewStore` / `manager.New` (db opens first)
- [ ] `MigrateFromJSON` failure in main is logged but does not `log.Fatal`
- [ ] `http.ListenAndServe` receives the middleware-wrapped handler
- [ ] `go test ./...` exits 0

## Verification

- `go test -v ./internal/auth/...` — all 6+ tests pass
- `go test ./...` — full suite exits 0, no regressions in kanban or server packages
- Compile check: `go build ./...` exits 0

## Observability Impact

- Signals added/changed: No new runtime logs from middleware itself (silent by design). `main.go` startup sequence now logs `"db: WAL mode confirmed"` (from T02's `Open`) and potentially `"MigrateFromJSON: migrated N tasks"`.
- How a future agent inspects this: After server starts, `sqlite3 data.db 'SELECT * FROM users'` confirms users are created. Test suite verifies middleware contract without needing a live server.
- Failure state exposed: If `db.Open` fails at startup, `log.Fatal` with the path makes the cause immediate. If `FindOrCreate` fails inside the middleware, the error is logged per-request (user gets zero-value User — not ideal but not fatal for S01; S02+ can harden this).

## Inputs

- `internal/auth/middleware.go` (T01 stub) — `contextKey`, `Middleware`, `UserFromContext` signatures defined; fill in bodies
- `internal/auth/middleware_test.go` (T01) — test suite already written; these tests define what "correct" means
- `internal/db/db.go` and `internal/db/users.go` (T02) — `DB`, `User`, `FindOrCreate`, `MigrateFromJSON` are real and tested
- `main.go` — existing wiring for kanban store and manager; add db and auth alongside

## Expected Output

- `internal/auth/middleware.go` — real `Middleware` + `UserFromContext` with `contextKey{}`, Tailscale header extraction, dev@local fallback, name derivation
- `main.go` — wires `db.Open`, `MigrateFromJSON`, `auth.Middleware` wrapping the existing server; all existing behavior preserved
- `go test ./...` — exits 0 across all 4 packages
