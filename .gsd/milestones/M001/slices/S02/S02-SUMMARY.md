---
id: S02
parent: M001
milestone: M001
provides:
  - internal/projects/discovery.go — Discover(root) scanning .git dirs
  - internal/db/projects.go — FindOrCreateProject, ListProjects, db.Project type
  - manager slug helpers — slug(), ListForProject(), CreateForProject(), DeleteForProject()
  - GET /workspace/api/projects — JSON array with active flag
  - GET /workspace/api/projects/{name}/sessions — project-scoped session list
  - POST /workspace/api/projects/{name}/sessions — create session namespaced to project
  - DELETE /workspace/api/projects/{name}/sessions/{session} — kill project session
  - server.New() updated with *db.DB and projectsRoot parameters
  - main.go wired with ~/IdeaProjects projectsRoot
requires:
  - slice: S01
    provides: db.Open(), db.DB, auth middleware
affects:
  - S03
  - S04
key_files:
  - internal/projects/discovery.go
  - internal/projects/discovery_test.go
  - internal/db/projects.go
  - internal/db/projects_test.go
  - internal/manager/manager.go
  - internal/manager/slug_test.go
  - internal/server/server.go
  - internal/server/server_test.go
  - main.go
key_decisions:
  - D014: tmux session naming uses {slug}_{session_name} — colon is part of tmux target syntax and silently mangled
patterns_established:
  - FindOrCreateProject follows INSERT OR IGNORE + SELECT (same as users)
  - slug() = strings.ToLower + regexp [^a-z0-9]+ → _ (package-level compiled regexp)
  - handleProjects warn-and-continue on DB error (log.Printf, not 500)
  - newTestServer returns (*httptest.Server, string) — callers use _ for unused root
observability_surfaces:
  - "projects: discovered N git repos in <root>" — logged on every Discover() call
  - "projects: FindOrCreateProject <name>: <err>" — logged on DB upsert failure (non-fatal)
  - sqlite3 data.db 'SELECT * FROM projects' — shows auto-provisioned rows after first request
drill_down_paths:
  - .gsd/milestones/M001/slices/S02/tasks/T01-SUMMARY.md
  - .gsd/milestones/M001/slices/S02/tasks/T02-SUMMARY.md
duration: 25m
verification_result: passed
completed_at: 2026-03-13
---

# S02: Project System

**Project discovery, DB-backed project registry, and tmux session namespacing — fully wired from `~/IdeaProjects/` scan to HTTP API.**

## What Happened

Built in two clean tasks with no regressions:

**T01 — Three standalone components, fully tested in isolation:**

- `internal/projects/discovery.go`: `Discover(root)` uses `os.ReadDir` + `os.Stat` to find directories containing `.git`. Silently skips non-dirs and non-git dirs. Logs discovered count. Returns alphabetically-stable `[]Project{Name, Path}`.

- `internal/db/projects.go`: `db.Project{ID, Name, Path, CreatedAt}` with `FindOrCreateProject` (INSERT OR IGNORE + SELECT, same pattern as users) and `ListProjects` (ORDER BY id). 5 new tests — idempotency, distinct IDs, list order.

- `internal/manager/manager.go`: Added `slug()` (lowercase + `[^a-z0-9]+` → `_`, package-level compiled regexp) and `ListForProject` / `CreateForProject` / `DeleteForProject` methods. All three prepend `slug(projectName)+"_"` to tmux session names. `ListForProject` strips the prefix from returned sessions. Table-driven slug tests.

D014 was already recorded in DECISIONS.md from the research phase — no append needed.

**T02 — Server wiring and main.go:**

- `server.go`: Added `db *db.DB` and `projectsRoot string` to `Server` struct. Updated `New()` signature. Registered four Go 1.22 method+pattern routes so `r.PathValue()` works cleanly.

- `handleProjects`: calls `Discover(s.projectsRoot)`, upserts each project via `FindOrCreateProject`, logs errors and continues (never 500s on DB failure), returns `[]{name, path, active}` with `active = p.Name == r.URL.Query().Get("active")`.

- `handleProjectSessions`: GET calls `ListForProject`; POST decodes body, auto-fills `cwd` from `Discover` if empty, calls `CreateForProject`, returns 201.

- `handleProjectSession`: DELETE only — calls `DeleteForProject`, returns 204.

- `server_test.go`: `newTestServer` updated to return `(*httptest.Server, string)`, opens temp DB, creates two fake git repos. All existing callers use `ts, _ := newTestServer(t)`. Added `TestProjectsList`, `TestProjectsListActiveParam`, `TestProjectSessionsNotFound`. POST/DELETE session tests skipped with `t.Skip("requires tmux")`.

- `main.go`: Resolved `~/IdeaProjects` via `os.UserHomeDir()`. Passed `database` and `projectsRoot` to `server.New()`.

## Verification

```
go test ./internal/projects/...   # 4 PASS
go test ./internal/db/...         # 14 PASS (9 pre-existing + 5 new)
go test ./internal/manager/...    # slug tests PASS
go test ./internal/server/...     # 15 PASS, 2 SKIP (tmux tests)
go test ./...                     # 6 packages, all ok
go build ./...                    # exits 0
```

Observability signals confirmed in test output:
- `"projects: discovered N git repos in <root>"` — appears per test in projects + server suites
- `"db: WAL mode confirmed"` — every server test confirms DB open correctly

## Requirements Advanced

- R001 (Project Workspace Switching) — `GET /workspace/api/projects` returns discovered git repos; `?active=name` param marks the active project. Discovery + DB persistence live.
- R003 (Per-Project Terminal Sessions) — Sessions namespaced via `{slug}_{session}`. `ListForProject`, `CreateForProject`, `DeleteForProject` all wired to HTTP routes. cwd defaults to project path.

## Requirements Validated

- none new (R001 and R003 advance to "mapped" but need frontend to be fully validated)

## New Requirements Surfaced

- none

## Requirements Invalidated or Re-scoped

- none

## Deviations

- D014 was already in DECISIONS.md before T01 ran (recorded during planning). No append was needed.
- `newTestServer` signature changed to return `(*httptest.Server, string)` — all existing callers updated to `ts, _ := newTestServer(t)`.
- POST/DELETE session tests are `t.Skip("requires tmux")` rather than mock-based — tmux subprocess is not mockable at the manager level without interface extraction; skipping is the correct choice until S04 adds a real integration path.

## Known Limitations

- Session POST/DELETE tests skipped (require live tmux). Functional correctness depends on manager unit tests.
- `handleProjectSessions` auto-fill of `cwd` via `Discover()` means a project not found in `~/IdeaProjects/` (e.g. moved directory) will create a session with an empty cwd. Not harmful but produces a tmux session in `$HOME`.
- `handleProjects` warn-and-continue on `FindOrCreateProject` error means a project can appear in the JSON response without a DB row (uses `db.Project{}` zero value). Downstream S03 must not assume all listed projects have valid DB IDs.

## Follow-ups

- S03 will need to look up projects by name from DB — the warn-and-continue pattern in `handleProjects` is fine for listing but S03's task handlers must 404 if the project row doesn't exist.
- Manager interface extraction (for testable session mocking) should be considered in S04 if integration tests are wanted for session POST/DELETE.

## Files Created/Modified

- `internal/projects/discovery.go` — new: Project type + Discover() implementation
- `internal/projects/discovery_test.go` — new: 4 tests (happy path, exclusions, empty root, alphabetical order)
- `internal/db/projects.go` — new: db.Project type + FindOrCreateProject + ListProjects
- `internal/db/projects_test.go` — new: 5 tests (idempotency, distinct IDs, list order)
- `internal/manager/manager.go` — modified: added slug(), ListForProject(), CreateForProject(), DeleteForProject()
- `internal/manager/slug_test.go` — new: table-driven slug() tests
- `internal/server/server.go` — modified: db/projectsRoot fields, New() signature, 4 pattern routes, 3 handlers
- `internal/server/server_test.go` — modified: newTestServer updated, all callers updated, 3 new project tests + 2 tmux skips
- `main.go` — modified: projectsRoot resolution, server.New() updated

## Forward Intelligence

### What the next slice should know
- Projects are looked up by **name** throughout. S03 task handlers should call `db.ListProjects()` (or a new `FindProjectByName()`) and return 404 if the name doesn't match — the warn-and-continue in `handleProjects` is safe for listing but not for scoped writes.
- `slug()` is package-private in `internal/manager`. If S03/S04 need the slug anywhere outside manager (e.g. for URL construction), extract it to `internal/projects` or make it exported.
- The `active` flag is purely computed from the `?active=name` query param — it is **not** persisted. S04 must own active-project state in the frontend URL.

### What's fragile
- `handleProjectSessions` POST cwd auto-fill via `Discover()` — if project path moved, session gets empty cwd. Low risk in practice but worth noting.
- `newTestServer` fake git repos created in `t.TempDir()` — if any test forgets to initialize `.git` dir correctly, project discovery will return 0 repos and silently break the test.

### Authoritative diagnostics
- `go test ./... -count=1 -v | grep "projects: discovered"` — confirms Discover is running and repo count per test
- `sqlite3 data.db 'SELECT * FROM projects'` — source of truth for auto-provisioned project rows after first real request
- `go test ./internal/server/... -run TestProjectsList -v` — fastest smoke test for the full API path

### What assumptions changed
- D004 (colon separator for tmux sessions) superseded by D014 — tmux 3.5a silently converts `:` to `_`, so underscore is now the canonical separator.
