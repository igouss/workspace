# S02: Project System — Research

**Date:** 2026-03-13

## Summary

S02 is low-risk on paper but has one critical gotcha that invalidates an architectural decision made in planning: **tmux 3.5a silently converts `:` to `_` in session names**. D004 specified `{project}:{session}` as the naming convention, but `tmux new-session -d -s "workspace:test"` actually creates a session named `workspace_test`. Colon is part of tmux's target syntax (`session:window.pane`) and is stripped/reinterpreted — it is not a valid separator for session names in this tmux version. This must be superseded with `{project_slug}_{session_name}` before any implementation.

The rest of S02 is straightforward: Go 1.22's built-in ServeMux handles `{name}` path parameters cleanly, `os.ReadDir` with `.git` detection covers discovery, and `db.Project` type just needs to be added alongside a `db/projects.go` CRUD file. There are 60 git repos in `~/IdeaProjects/` including dirs with uppercase, hyphens, and dots — the `os.old` dir has a dot which works fine in Go mux path params but needs `_` in the tmux slug.

The server needs `*db.DB` injected (currently only takes `*manager.Manager`, `[]byte`, `*kanban.Store`) and the existing server tests will need their `newTestServer` helper updated. Migration from old flat-path routing to Go 1.22 pattern routes is clean — both styles coexist in the same mux without conflict.

## Recommendation

Use `{project_slug}_{session_name}` for tmux session names where `slug(s)` = lowercase + replace `[^a-z0-9]` with `_`. Keep the directory name as the canonical project name in the API (no slugification in URL paths). Inject `*db.DB` into `server.Server` at construction. Use Go 1.22 pattern routes (`"GET /workspace/api/projects/{name}/sessions"`) for all new endpoints registered directly in `server.New()` — don't extend the brittle `handleWorkspace` string-matching dispatch.

## Don't Hand-Roll

| Problem | Existing Solution | Why Use It |
|---------|------------------|------------|
| Path parameter extraction | `r.PathValue("name")` (Go 1.22 stdlib) | Zero deps; already on Go 1.24; works today |
| Directory scanning | `os.ReadDir` + stat `.git` | One stdlib call; no `filepath.Walk` overhead needed |
| tmux session listing with prefix filter | `tmux list-sessions -F "#{session_name}"` + Go `strings.HasPrefix` | Existing `manager.go` already does the exec pattern; extend it |

## Existing Code and Patterns

- `internal/manager/manager.go` — `Manager.List()`, `Manager.Create(name, cwd)`, `Manager.Delete(name)` all exec tmux commands. **Extend** this file with `ListForProject(slug)` and `CreateForProject(projectName, sessionName, cwd)` helpers — don't duplicate the exec pattern. The `List()` format string is `"#{session_name}:#{session_created}:#{session_attached}"` parsed with `strings.SplitN(line, ":", 3)`. This still works because tmux session names won't contain colons once the separator is `_`.
- `internal/db/db.go` — `DB` struct, `Open(path)`, `Close()`. S02 adds `db.Project` type and `internal/db/projects.go`. Follow the same INSERT OR IGNORE + SELECT pattern as `users.go`.
- `internal/db/schema.go` — `projects` table already exists (`id, name, path, created_at`). No schema changes needed for S02.
- `internal/server/server.go` — currently takes `(mgr, indexHTML, store)`. Needs `*db.DB` added to `Server` struct and `New()` signature. Existing server tests construct `server.New(mgr, indexHTML, store)` — the test helper `newTestServer` must be updated to pass a temp DB. The manual `handleWorkspace` dispatch stays for existing routes; new S02 routes register as pattern routes in `New()`.
- `internal/auth/middleware.go` — `UserFromContext(ctx)` pattern to follow for extracting user in handlers.
- `internal/db/db_test.go` `openTestDB(t)` helper — copy this pattern for any new test files in `internal/projects/` and `internal/db/`.

## Constraints

- **tmux 3.5a converts `:` to `_`** — D004 must be superseded. Session naming convention is `{slug}_{session_name}` not `{project}:{session}`. `slug(s)` = `strings.ToLower` + replace `[^a-z0-9]+` with `_`. Confirmed: `tmux new-session -d -s "workspace:test"` creates `workspace_test`.
- **Go 1.22 mux patterns** — `r.PathValue("name")` works. Old-style and new-style routes coexist in same mux without conflict. Method prefix (`"GET /path/{name}/..."`) gives free method dispatch — use it for all S02 routes.
- **60 git repos in `~/IdeaProjects/`** with mixed case, hyphens, and dots. Directory names are used as project names in the API verbatim (dots work fine in Go mux path params). Slug generation is only needed for tmux prefixes. `os.old` has a dot → slug `os_old`.
- **`db.Project` type doesn't exist yet** — must define in `internal/db/projects.go`. Schema already has the table. Type: `Project{ID int64, Name string, Path string, CreatedAt int64}`.
- **`server.New()` signature must change** — add `*db.DB` parameter. This is a breaking change for `server_test.go`'s `newTestServer` helper which must be updated. Use a temp DB from `t.TempDir()` in tests.
- **Active project state is client-side** (D005: URL param `?project=name`). The `GET /workspace/api/projects` endpoint can optionally accept `?active=name` to mark one project in the response, but this is cosmetic — the frontend drives the active state from the URL. Keep the server dumb here.
- **`SetMaxOpenConns(1)` stays** — don't "fix" it (see S01 forward intelligence).
- **WAL tests need real files** — any new `openTestDB` helper in S02 tests must use `t.TempDir()`, not `:memory:`.

## Common Pitfalls

- **Using `:` in tmux session names** — it silently becomes `_`. Don't test with session names that don't contain your separator. Always verify via `tmux list-sessions -F "#{session_name}"` after creating. If you create `"proj:main"` and then try to delete `"proj:main"`, tmux interprets it as `session=proj, window=main` and gives "can't find pane: main" — a confusing error.
- **Forgetting the slug for tmux but using name for the URL** — the project directory name is the API name (`os.old` in the URL path), but `os_old_` is the tmux prefix. These must be consistently computed by the same `slug()` function.
- **slug collision risk** — `"ai-code-review"` → `"ai_code_review"` and `"ai_code_review"` (if it existed as a dir name) would both slug to `"ai_code_review"`. In practice there are no such collisions in the current `~/IdeaProjects/` (verified). Log a warning on collision detection but don't fail.
- **handleWorkspace dispatch** — the existing server.go manual path dispatch in `handleWorkspace` is brittle. Don't extend it with more `strings.HasPrefix` nesting. Register new S02 routes directly as pattern routes in `New()` and let Go's mux do the dispatch.
- **`active` field in projects JSON** — the boundary map specifies `{name, path, active}`. The "active" bool should be derived from an optional `?active=name` query param in the GET request, defaulting to `false` for all projects when the param is absent.
- **Project ordering** — `Discover()` returns projects in `os.ReadDir` order (alphabetical by filename). `List()` from DB returns in insertion order. These will drift. For S02 just return discovery order. Don't over-engineer this.

## Open Risks

- **D004 supersession** — this research establishes that the colon convention is broken. A new decision row must be added to `DECISIONS.md` before implementation. If downstream docs (S03/S04) reference `{project}:{session}` they need updating too — but neither slice is implemented yet.
- **session_name SplitN in manager.go** — current `List()` uses `strings.SplitN(line, ":", 3)` to parse `tmux list-sessions` format output. Since session names won't contain colons (tmux converts them), this parsing is safe. But if any legacy sessions were created with colons in older tmux versions, they could parse incorrectly. Low risk for a homelab.
- **Project discovery root hardcoded** — `Discover(root string)` takes the root as a parameter, but the root is `~/IdeaProjects/` which must be expanded at call time via `os.UserHomeDir()`. Discovery should accept the already-expanded path, not do its own expansion.
- **Test isolation for session tests** — `manager.Manager` tests would create real tmux sessions. Either mock the exec or use a "real tmux available" build tag. S01 chose to have no tests for `internal/manager`. S02 should test the project-scoped listing logic in isolation by writing a helper that filters a known session list rather than creating real tmux sessions.

## Decision to Add to DECISIONS.md

**D014 (supersedes D004):** tmux session naming uses `{slug}_{session_name}` where `slug(s)` = lowercase + `[^a-z0-9]` → `_`. Reason: tmux 3.5a converts `:` to `_` silently (verified empirically). Colon is part of tmux target syntax (`session:window.pane`) and cannot be used as a separator in session names.

## New Files to Create

```
internal/projects/discovery.go         # Discover(root string) ([]Project, error)
internal/projects/discovery_test.go    # Tests using t.TempDir() fake git repos
internal/db/projects.go                # db.Project type, FindOrCreate, List
```

## Files to Modify

```
internal/server/server.go              # inject *db.DB; add new pattern routes for S02 endpoints
internal/server/server_test.go         # update newTestServer to pass temp DB
main.go                                # pass db to server.New()
.gsd/DECISIONS.md                      # add D014 superseding D004
```

## Skills Discovered

| Technology | Skill | Status |
|------------|-------|--------|
| Go stdlib (net/http, os, exec) | — | No skill needed — this is standard Go |

## Sources

- tmux colon behavior: verified empirically on tmux 3.5a (this system) — `new-session -s "a:b"` creates `a_b`
- Go 1.22 ServeMux patterns: verified with `/tmp/muxtest` — `r.PathValue("name")` works, old/new routes coexist
- `~/IdeaProjects/` scan: `ls | while .git check` — 60 git repos, one with dot (`os.old`), no colons
- Existing code review: `internal/manager/manager.go`, `internal/server/server.go`, `internal/db/db.go`, `internal/auth/middleware.go`
