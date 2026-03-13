# S02: Project System — UAT

**Milestone:** M001
**Written:** 2026-03-13

## UAT Type

- UAT mode: artifact-driven
- Why this mode is sufficient: S02 has no live-runtime requirement per the slice plan. All correctness proofs are via `go test ./...` and `go build ./...`. tmux integration (POST/DELETE sessions) is excluded from automated tests (`t.Skip("requires tmux")`) and requires a live environment — those cases are documented as manual-only below.

## Preconditions

- Go toolchain available (`go version` ≥ 1.22)
- `~/IdeaProjects/` exists and contains at least one directory with a `.git` subdirectory (for live server tests)
- SQLite DB at `~/.local/share/workspace-manager/data.db` (or a fresh one created by the server on startup)
- For live/manual tests: tmux installed and on PATH; server running on `:7690`

## Smoke Test

```
cd /home/elendal/IdeaProjects/workspace
go test ./... && go build ./... && echo "S02 PASS"
```

Expected: `6 packages, all ok`, then `BUILD OK`, then `S02 PASS`.

---

## Test Cases (Automated — `go test`)

### 1. Discovery: returns only git repos, alphabetically sorted

**File:** `internal/projects/discovery_test.go`

1. Run `go test ./internal/projects/... -v -run TestDiscover`
2. Test creates a temp dir with subdirs `alpha/.git`, `beta/.git`, `gamma` (no .git), and a file `notadir`
3. Calls `Discover(root)`
4. **Expected:** returns `[{alpha, ...}, {beta, ...}]` — exactly 2 entries, `gamma` and `notadir` excluded, alphabetical order guaranteed

### 2. Discovery: empty root returns empty slice, not error

1. Run `go test ./internal/projects/... -v -run TestDiscoverEmpty`
2. Test calls `Discover` on an empty temp dir
3. **Expected:** returns `([], nil)` — no error, zero entries

### 3. Discovery: logs discovered count

1. Run `go test ./internal/projects/... -v 2>&1 | grep "discovered"`
2. **Expected:** output contains lines like `projects: discovered 2 git repos in /tmp/...`

### 4. DB: FindOrCreateProject is idempotent

**File:** `internal/db/projects_test.go`

1. Run `go test ./internal/db/... -v -run TestFindOrCreateProject`
2. Test calls `db.FindOrCreateProject("myproject", "/path/to/myproject")` twice on same DB
3. **Expected:** both calls return the same `ID` — no duplicate row created

### 5. DB: FindOrCreateProject assigns distinct IDs to distinct projects

1. Run `go test ./internal/db/... -v -run TestFindOrCreateProjectDistinctIDs`
2. Test creates two projects with different names
3. **Expected:** returned `ID` values are different

### 6. DB: ListProjects returns rows in insertion order

1. Run `go test ./internal/db/... -v -run TestListProjects`
2. Test inserts projects A, B, C and calls `ListProjects`
3. **Expected:** returned slice is `[A, B, C]` (ORDER BY id)

### 7. Manager: slug() normalisation

**File:** `internal/manager/slug_test.go`

1. Run `go test ./internal/manager/... -v -run TestSlug`
2. Table-driven test covers: `"My Project"` → `"my_project"`, `"workspace"` → `"workspace"`, `"Foo--Bar"` → `"foo__bar"` (or similar collapse depending on implementation), pure alphanumeric passthrough
3. **Expected:** all table cases pass

### 8. Server: GET /workspace/api/projects returns JSON array

**File:** `internal/server/server_test.go` — `TestProjectsList`

1. Run `go test ./internal/server/... -v -run TestProjectsList`
2. `newTestServer` creates two fake repos `alpha` and `beta` in temp dir
3. GET `/workspace/api/projects`
4. **Expected:** HTTP 200, Content-Type `application/json`, response body is a JSON array with exactly 2 objects, each having `name`, `path`, and `active` fields

### 9. Server: ?active param sets active flag correctly

**File:** `internal/server/server_test.go` — `TestProjectsListActiveParam`

1. Run `go test ./internal/server/... -v -run TestProjectsListActiveParam`
2. GET `/workspace/api/projects?active=alpha`
3. **Expected:** the object with `name:"alpha"` has `active:true`; the object with `name:"beta"` has `active:false`

### 10. Server: GET sessions for unknown project returns 404

**File:** `internal/server/server_test.go` — `TestProjectSessionsNotFound`

1. Run `go test ./internal/server/... -v -run TestProjectSessionsNotFound`
2. GET `/workspace/api/projects/nonexistent/sessions`
3. **Expected:** HTTP 404

### 11. Full suite: no regressions

1. Run `go test ./...`
2. **Expected:** all 6 packages pass, 2 tmux tests are `SKIP` (not `FAIL`)

### 12. Binary builds clean

1. Run `go build ./...`
2. **Expected:** exits 0, no output

---

## Test Cases (Manual — requires live server + tmux)

### 13. GET /workspace/api/projects on live server

1. Start server: `./workspace-manager` (or via systemd)
2. `curl http://localhost:7690/workspace/api/projects | jq .`
3. **Expected:** JSON array of git repos from `~/IdeaProjects/`. Each entry has `name`, `path`, `active` (all false without `?active=` param). Count matches `ls ~/IdeaProjects/ | xargs -I{} test -d ~/IdeaProjects/{}/.git && echo {}` output.

### 14. GET /workspace/api/projects?active=workspace marks correct project active

1. `curl "http://localhost:7690/workspace/api/projects?active=workspace" | jq '.[] | select(.active)'`
2. **Expected:** exactly one result: `{name: "workspace", path: "...", active: true}`

### 15. POST /workspace/api/projects/{name}/sessions creates namespaced tmux session

1. `curl -X POST http://localhost:7690/workspace/api/projects/workspace/sessions -d '{"name":"test"}' -H "Content-Type: application/json"`
2. **Expected:** HTTP 201
3. Verify: `tmux list-sessions | grep workspace_test`
4. **Expected:** line contains `workspace_test`

### 16. GET /workspace/api/projects/workspace/sessions returns session with prefix stripped

1. (After test 15) `curl http://localhost:7690/workspace/api/projects/workspace/sessions | jq .`
2. **Expected:** JSON array includes an entry with `name:"test"` (NOT `workspace_test` — prefix stripped)

### 17. DELETE /workspace/api/projects/{name}/sessions/{session} kills session

1. `curl -X DELETE http://localhost:7690/workspace/api/projects/workspace/sessions/test`
2. **Expected:** HTTP 204
3. Verify: `tmux list-sessions | grep workspace_test`
4. **Expected:** no output (session gone)

### 18. GET sessions for project with no sessions returns empty array

1. Create a project with no sessions, or after test 17
2. `curl http://localhost:7690/workspace/api/projects/workspace/sessions | jq .`
3. **Expected:** `[]` (empty JSON array, not 404 or 500)

---

## Edge Cases

### Non-git directories in ~/IdeaProjects/ are ignored

1. `mkdir ~/IdeaProjects/_notarepo` (no .git inside)
2. `curl http://localhost:7690/workspace/api/projects | jq '.[].name'`
3. **Expected:** `_notarepo` does NOT appear in the list

### Repeated GET /workspace/api/projects doesn't duplicate DB rows

1. Call `GET /workspace/api/projects` three times
2. `sqlite3 ~/.local/share/workspace-manager/data.db 'SELECT COUNT(*) FROM projects WHERE name="workspace"'`
3. **Expected:** `1` (FindOrCreateProject is idempotent)

### Project name with spaces or special chars is slugged correctly

1. If `~/IdeaProjects/my project/` exists (with .git), GET /workspace/api/projects will include it
2. `curl -X POST "http://localhost:7690/workspace/api/projects/my project/sessions" -d '{"name":"dev"}' -H "Content-Type: application/json"`
3. **Expected:** HTTP 201; `tmux list-sessions` shows `my_project_dev`

---

## Failure Signals

- `go test ./...` exits non-zero → regression introduced; check specific failing package
- GET /workspace/api/projects returns `[]` when repos exist → Discover() not finding `.git` dirs; check `projectsRoot` passed to server
- GET /workspace/api/projects returns 500 → DB open failed; check `data.db` permissions
- tmux session created without slug prefix → manager slug helpers not wired; check `CreateForProject` implementation
- `tmux list-sessions` shows `workspace:test` instead of `workspace_test` → D004 (colon) re-introduced; verify D014 is in effect

## Requirements Proved By This UAT

- R001 (Project Workspace Switching) — `GET /workspace/api/projects` returns discovered git repos with `active` flag driven by URL param
- R003 (Per-Project Terminal Sessions) — Sessions namespaced as `{slug}_{session}` at the tmux level; API strips prefix for display; cwd defaults to project path

## Not Proven By This UAT

- R001 full validation — requires S04 frontend to complete the switch-project interaction in-browser
- R003 full validation — POST/DELETE session tests are tmux-only (no mock); full integration path requires S04
- R002, R004–R010 — owned by other slices; no regression risk from S02

## Notes for Tester

- The 2 `SKIP` results in `go test ./internal/server/...` are expected and intentional (`TestProjectSessionsPost`, `TestProjectSessionDelete`). They are not failures.
- `newTestServer` creates fake git repos in `t.TempDir()` — these are cleaned up automatically; no filesystem side effects.
- For live tests (13–18), the `Tailscale-User-Login` header is not required when running on localhost (auth middleware uses `dev@local` fallback).
- `sqlite3 data.db 'SELECT * FROM projects'` is the most reliable diagnostic for confirming auto-provisioning worked after a real GET.
