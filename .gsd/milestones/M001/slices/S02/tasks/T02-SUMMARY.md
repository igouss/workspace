---
id: T02
parent: S02
milestone: M001
provides:
  - server.New() updated with *db.DB and projectsRoot string parameters
  - Four Go 1.22 pattern routes registered: GET/POST /workspace/api/projects/{name}/sessions, DELETE /workspace/api/projects/{name}/sessions/{session}, GET /workspace/api/projects
  - handleProjects, handleProjectSessions, handleProjectSession handlers
  - main.go wired with database and ~/IdeaProjects projectsRoot
key_files:
  - internal/server/server.go
  - internal/server/server_test.go
  - main.go
key_decisions:
  - none new — all patterns follow T01 conventions
patterns_established:
  - handleProjects uses warn-and-continue on FindOrCreateProject error (log.Printf, not 500)
  - handleProjectSessions POST auto-discovers cwd via Discover() when req.Cwd is empty
  - newTestServer now returns (*httptest.Server, string) — callers use _ for unused projectsRoot
observability_surfaces:
  - "projects: FindOrCreateProject <name>: <err>" logged in handleProjects on DB error (warn-and-continue)
  - "projects: discovered N git repos in <root>" logged by Discover() on every handleProjects call
duration: 10m
verification_result: passed
completed_at: 2026-03-13
blocker_discovered: false
---

# T02: Server wiring — inject DB, add project routes, update tests and main.go

**Wired `*db.DB` and `projectsRoot` into `server.New()`, registered four Go 1.22 pattern routes, and added project route tests — all green.**

## What Happened

Extended the HTTP server with three new components:

1. **`server.go` struct + `New()`**: Added `db *db.DB` and `projectsRoot string` to `Server`. Updated `New()` signature to `(mgr, indexHTML, store, database, projectsRoot)`. Registered four named routes using Go 1.22 method+pattern syntax so `r.PathValue()` works cleanly.

2. **Handlers**:
   - `handleProjects`: calls `projects.Discover(s.projectsRoot)`, upserts each via `s.db.FindOrCreateProject`, logs errors and continues (never 500s on DB failure), returns `[]{name, path, active}` with `active = p.Name == r.URL.Query().Get("active")`.
   - `handleProjectSessions`: GET calls `s.mgr.ListForProject(name)`; POST decodes body, auto-fills `cwd` from Discover if empty, calls `s.mgr.CreateForProject`, returns 201.
   - `handleProjectSession`: DELETE only — calls `s.mgr.DeleteForProject`, returns 204.

3. **`server_test.go`**: Updated `newTestServer` to return `(*httptest.Server, string)`, open a temp DB, and create two fake git repos (`alpha`, `beta`). All existing test call sites updated to use `ts, _ := newTestServer(t)`. Added `TestProjectsList`, `TestProjectsListActiveParam`, `TestProjectSessionsNotFound`. POST/DELETE session tests stubbed with `t.Skip("requires tmux")`.

4. **`main.go`**: Resolved `~/IdeaProjects` via a second `os.UserHomeDir()` call (the first is scoped inside the `if *dataDir == ""` block, so no collision). Passed `database` and `projectsRoot` to `server.New()`.

## Verification

```
go build ./...                          # exits 0
go test ./internal/server/... -v        # 15 PASS, 2 SKIP (tmux-requiring tests)
go test ./internal/projects/... -v      # 4 PASS
go test ./internal/db/... -v            # 14 PASS
go test ./...                           # 6 packages, all ok
```

Slice-level checks:
- `go test ./internal/projects/...` ✅ — Discover returns fake repos, ignores non-.git dirs
- `go test ./internal/db/...` ✅ — FindOrCreateProject idempotency, ListProjects order
- `go test ./internal/server/...` ✅ — GET /workspace/api/projects returns JSON, session routes return correct status codes
- `go test ./...` ✅ — full suite green
- `go build ./...` ✅ — exits 0

## Diagnostics

- `grep "projects: discovered" <log>` — every GET /workspace/api/projects call logs discovery count
- `grep "projects: FindOrCreateProject" <log>` — surfaces any DB upsert failures (non-fatal)
- `sqlite3 data.db 'SELECT * FROM projects'` — shows auto-provisioned project rows after first request

## Deviations

- `newTestServer` signature changed from `func(t) *httptest.Server` to `func(t) (*httptest.Server, string)` to expose `projectsRoot` to tests that might need it. All existing callers updated to `ts, _ := newTestServer(t)`.

## Known Issues

none

## Files Created/Modified

- `internal/server/server.go` — modified: added db/projectsRoot fields, updated New() signature, registered 4 pattern routes, implemented handleProjects/handleProjectSessions/handleProjectSession
- `internal/server/server_test.go` — modified: updated newTestServer (temp DB + fake repos), all existing callers updated, added 3 new project route tests + 2 tmux-skip stubs
- `main.go` — modified: added projectsRoot resolution, updated server.New() call with database and projectsRoot
