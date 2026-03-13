# S02: Project System

**Goal:** `GET /workspace/api/projects` returns git repos from `~/IdeaProjects/`. Terminal session APIs are namespaced per project using `{slug}_{session}` naming. Switching projects via URL param changes which sessions are visible.
**Demo:** `go test ./...` is fully green. `GET /workspace/api/projects` returns a JSON array of discovered git repos. `POST /workspace/api/projects/{name}/sessions` creates a tmux session named `{slug}_{session}`. `DELETE /workspace/api/projects/{name}/sessions/{session}` kills it.

## Must-Haves

- `internal/projects/discovery.go` — `Discover(root string) ([]Project, error)` scans for `.git` dirs
- `internal/db/projects.go` — `db.Project{ID, Name, Path, CreatedAt}`, `FindOrCreate`, `List`
- `manager.go` — `slug()`, `ListForProject()`, `CreateForProject()`, `DeleteForProject()` helpers
- `GET /workspace/api/projects` — JSON `[{name, path, active}]`, `active` from `?active=name` param
- `GET /workspace/api/projects/{name}/sessions` — sessions with `{slug}_` prefix stripped
- `POST /workspace/api/projects/{name}/sessions` — creates `{slug}_{session}` tmux session at project path
- `DELETE /workspace/api/projects/{name}/sessions/{session}` — kills `{slug}_{session}`
- `server.New()` accepts `*db.DB` and `projectsRoot string`; `newTestServer` updated; `main.go` updated
- D014 added to `DECISIONS.md` superseding D004

## Proof Level

- This slice proves: contract + integration
- Real runtime required: no (all verified via `go test ./...` and `go build ./...`)
- Human/UAT required: no

## Verification

- `go test ./internal/projects/...` — Discover returns fake repos from t.TempDir(), ignores non-.git dirs
- `go test ./internal/db/...` — Project FindOrCreate idempotency, List order
- `go test ./internal/server/...` — GET /workspace/api/projects returns JSON, session routes return correct status codes
- `go test ./...` — full suite green (all pre-existing tests still pass)
- `go build ./...` — exits 0

## Observability / Diagnostics

- Runtime signals: `"projects: discovered N git repos in <root>"` logged in `Discover()`
- Inspection surfaces: `sqlite3 data.db 'SELECT * FROM projects'` — see auto-provisioned project rows
- Failure visibility: `Discover()` returns error on unreadable root; `FindOrCreate` errors logged by handler (400/500 response)

## Integration Closure

- Upstream surfaces consumed: `db.Open()` / `db.DB` (S01), `auth.Middleware` already wrapping all handlers
- New wiring introduced: `server.New()` gains `*db.DB` + `projectsRoot` params; project discovery called per-request in `handleProjects`; manager slug helpers called by session handlers
- What remains before milestone is truly usable end-to-end: S03 (task CRUD), S04 (frontend), S05 (SSE)

## Tasks

- [x] **T01: Discovery package, DB projects layer, and manager slug helpers** `est:45m`
  - Why: Establishes three non-server components with full test coverage before server wiring; all testable in isolation without tmux exec
  - Files: `internal/projects/discovery.go`, `internal/projects/discovery_test.go`, `internal/db/projects.go`, `internal/db/projects_test.go`, `internal/manager/manager.go`, `.gsd/DECISIONS.md`
  - Do: Add D014 to DECISIONS.md; create `Discover()` with `os.ReadDir` + `.git` check; test with fake dirs; add `db.Project` type + `FindOrCreate`/`List` following INSERT OR IGNORE + SELECT pattern; test idempotency; add `slug()` (lowercase + `[^a-z0-9]+`→`_`), `ListForProject()`, `CreateForProject()`, `DeleteForProject()` to manager.go; test `slug()` with table test
  - Verify: `go test ./internal/projects/... ./internal/db/...` all pass; `go build ./...` clean
  - Done when: discovery, DB projects, and manager helpers all tested and green with no regressions
- [x] **T02: Server wiring — inject DB, add project routes, update tests and main.go** `est:35m`
  - Why: Exposes the project and session APIs; fixes broken `newTestServer` (missing DB param); updates main.go; completes the slice
  - Files: `internal/server/server.go`, `internal/server/server_test.go`, `main.go`
  - Do: Add `db *db.DB` and `projectsRoot string` to `Server` struct; update `New()` signature; register `"GET /workspace/api/projects"`, `"GET /workspace/api/projects/{name}/sessions"`, `"POST /workspace/api/projects/{name}/sessions"`, `"DELETE /workspace/api/projects/{name}/sessions/{session}"` as pattern routes in `New()`; implement handlers (Discover → FindOrCreate each → marshal JSON with `active` flag; ListForProject/CreateForProject/DeleteForProject delegation); update `newTestServer` to open temp DB and pass t.TempDir() as root; add server tests for project routes; update `main.go` to pass `database` and expanded `~/IdeaProjects/` root
  - Verify: `go test ./...` fully green; `go build ./...` exits 0
  - Done when: all tests pass, binary builds, project and session endpoints respond correctly

## Files Likely Touched

- `internal/projects/discovery.go` (new)
- `internal/projects/discovery_test.go` (new)
- `internal/db/projects.go` (new)
- `internal/db/projects_test.go` (new)
- `internal/manager/manager.go`
- `internal/server/server.go`
- `internal/server/server_test.go`
- `main.go`
- `.gsd/DECISIONS.md`
