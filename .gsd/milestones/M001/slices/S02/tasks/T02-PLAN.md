---
estimated_steps: 5
estimated_files: 3
---

# T02: Server wiring — inject DB, add project routes, update tests and main.go

**Slice:** S02 — Project System
**Milestone:** M001

## Description

Wire everything built in T01 into the HTTP server. `server.New()` gains `*db.DB` and `projectsRoot string` parameters. Four project/session routes are registered as Go 1.22 pattern routes (not string-matching dispatch). The existing `newTestServer` helper is updated to pass a temp DB. `main.go` is updated to pass the real DB and expanded `~/IdeaProjects/` root. Server tests for the new routes are added.

## Steps

1. **`internal/server/server.go`** — add `db *db.DB` and `projectsRoot string` to `Server` struct; update `New()` to accept `(mgr *manager.Manager, indexHTML []byte, store *kanban.Store, database *db.DB, projectsRoot string)`; import `workspace-manager/internal/db` and `workspace-manager/internal/projects`; register four pattern routes in `New()`:
   - `s.mux.HandleFunc("GET /workspace/api/projects", s.handleProjects)`
   - `s.mux.HandleFunc("GET /workspace/api/projects/{name}/sessions", s.handleProjectSessions)`
   - `s.mux.HandleFunc("POST /workspace/api/projects/{name}/sessions", s.handleProjectSessions)`
   - `s.mux.HandleFunc("DELETE /workspace/api/projects/{name}/sessions/{session}", s.handleProjectSession)`

   Implement `handleProjects`: call `projects.Discover(s.projectsRoot)`, for each result call `s.db.FindOrCreate(p.Name, p.Path)` (ignore error — log and continue), marshal `[]{Name, Path string, Active bool}` where `Active = p.Name == r.URL.Query().Get("active")`.

   Implement `handleProjectSessions`: extract `name := r.PathValue("name")`; GET → `s.mgr.ListForProject(name)`, encode JSON; POST → decode `{name, cwd string}` body (cwd defaults to discovered project path if empty — look up from Discover or just pass empty), call `s.mgr.CreateForProject(name, req.Name, cwd)`, 201 + JSON.

   Implement `handleProjectSession`: extract `name` and `session` from path; DELETE only → call `s.mgr.DeleteForProject(name, session)`, 204 on success.

2. **`internal/server/server_test.go`** — update `newTestServer` to: open temp DB (`db.Open(filepath.Join(t.TempDir(), "test.db"))`), create a temp `projectsRoot` dir with two fake `.git` repos, pass both to `server.New()`; add `TestProjectsList` (GET /workspace/api/projects → 200, JSON array with name/path/active fields); add `TestProjectsListActiveParam` (GET with `?active=myrepo` → correct active flag set); add `TestProjectSessionsNotFound` (GET /workspace/api/projects/missing/sessions → empty list or 200, verifying handler doesn't 500); note: POST/DELETE session tests would require real tmux — skip or use build tag, document with `t.Skip("requires tmux")`.

3. **`main.go`** — `db` is already opened (`db.Open(...)`); resolve `~/IdeaProjects/` via `os.UserHomeDir()` + `filepath.Join(home, "IdeaProjects")`; pass both to `server.New(mgr, indexHTML, store, database, projectsRoot)`.

## Must-Haves

- [ ] `server.New()` signature updated — takes `*db.DB` and `projectsRoot string`
- [ ] All four S02 routes registered as Go 1.22 pattern routes (not string-match dispatch)
- [ ] `handleProjects` calls `Discover` and `FindOrCreate` per result; returns `{name, path, active}` JSON
- [ ] `active` field set correctly from `?active=name` query param; false when param absent
- [ ] `handleProjectSessions` GET returns sessions with prefix stripped; POST creates session
- [ ] `handleProjectSession` DELETE kills the namespaced session
- [ ] `newTestServer` passes a temp DB — no compilation error
- [ ] `TestProjectsList` and `TestProjectsListActiveParam` pass
- [ ] `main.go` compiles and passes correct args to `server.New()`
- [ ] `go test ./...` fully green (pre-existing tests not broken)
- [ ] `go build ./...` exits 0

## Verification

- `go test ./internal/server/...` — all server tests pass including new project route tests
- `go test ./...` — full suite green
- `go build ./...` — exits 0

## Observability Impact

- Signals added: project handler logs `FindOrCreate` errors per repo (warn-and-continue, not 500) — a future agent can detect discovery failures without crashing requests

## Inputs

- T01 output: `internal/projects/discovery.go`, `internal/db/projects.go`, manager slug helpers
- `internal/db/db_test.go` — `db.Open()` call pattern for temp file DB in tests
- `internal/server/server.go` (current) — existing `Server` struct and `New()` to extend
- `internal/server/server_test.go` (current) — `newTestServer` to update
- `main.go` (current) — already has `database` variable; just needs it passed through

## Expected Output

- `internal/server/server.go` — updated `Server` struct, `New()` signature, four new handlers
- `internal/server/server_test.go` — updated `newTestServer` + 2–3 new project route tests
- `main.go` — updated `server.New()` call with `database` and `projectsRoot`
