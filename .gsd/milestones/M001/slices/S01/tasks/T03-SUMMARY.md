---
id: T03
parent: S01
milestone: M001
provides:
  - internal/auth package fully implemented (Middleware + UserFromContext with contextKey{})
  - main.go wired with db.Open, MigrateFromJSON, and auth.Middleware wrapping the server handler
key_files:
  - internal/auth/middleware.go
  - main.go
key_decisions:
  - Middleware stores &user (pointer to stack-allocated User value) — always non-nil even on FindOrCreate error
  - UserFromContext guards with ok && u != nil to handle any hypothetical nil pointer stored via contextKey
  - MigrateFromJSON failure in main is log.Printf (not Fatal) — migration is advisory, not a startup blocker
  - db.Open is called before kanban.NewStore so the DB is ready before any store initialization
patterns_established:
  - auth.Middleware(db)(handler) wrapping pattern — all future handlers inherit user identity automatically
  - dev@local fallback — zero-config local dev without Tailscale headers
  - Name derivation: strip @domain from login when Tailscale-User-Name header absent
observability_surfaces:
  - log.Printf("auth: FindOrCreate(%q): %v", login, err) on per-request DB failure (silent on success)
  - db.Open logs "db: WAL mode confirmed" at startup (from T02)
  - MigrateFromJSON logs "MigrateFromJSON: migrated N tasks" on import (from T02)
  - sqlite3 data.db 'SELECT * FROM users' — inspect provisioned users at runtime
duration: ~10 minutes
verification_result: passed
completed_at: 2026-03-13
blocker_discovered: false
---

# T03: Implement auth middleware and wire into main

**Filled in auth.Middleware with Tailscale header extraction and dev@local fallback, wired db.Open + MigrateFromJSON + auth middleware into main.go — all 6 auth tests pass, full suite green.**

## What Happened

Two files changed:

**`internal/auth/middleware.go`**: Implemented the `Middleware` body. Extracts `Tailscale-User-Login` (defaults to `"dev@local"` when absent), extracts `Tailscale-User-Name` (derives from login by stripping `@domain` when absent), calls `db.FindOrCreate`, stores `&user` in context via unexported `contextKey{}`. On FindOrCreate error, logs and continues with zero User — no 500. Tightened `UserFromContext` to return `ok && u != nil`.

**`main.go`**: Added `db.Open` call after dataDir resolution (fatal on failure), `db.MigrateFromJSON` (warn-only on failure), and wraps the existing `srv` handler with `auth.Middleware(database)` before passing to `http.ListenAndServe`.

## Verification

```
go test -v ./internal/auth/...   # 6/6 PASS
go test ./...                    # all packages green (auth, db, kanban, server)
go build ./...                   # exits 0
```

All S01 slice verification checks now pass:
- `go test ./internal/db/...` — green (T02, cached)
- `go test ./internal/auth/...` — green (T03)
- `go test ./...` — full suite exits 0, no regressions

## Diagnostics

- `sqlite3 data.db 'SELECT * FROM users'` — confirms user rows after requests
- Startup: look for `db: WAL mode confirmed` in logs
- Migration: look for `MigrateFromJSON: migrated N tasks` in logs
- Per-request DB error: `auth: FindOrCreate("login"): <err>` in logs

## Deviations

none

## Known Issues

none

## Files Created/Modified

- `internal/auth/middleware.go` — real Middleware implementation: header extraction, dev@local fallback, name derivation, FindOrCreate, context attachment
- `main.go` — wires db.Open, MigrateFromJSON, auth.Middleware around the server handler
