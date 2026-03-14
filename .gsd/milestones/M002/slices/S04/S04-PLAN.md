# S04: GSD Doc Viewer + Navigation Panel

**Goal:** A GSD tab in the workspace sidebar lets the user browse `.gsd/` planning files for the active project, read any file rendered as markdown, and see a parsed milestone/slice hierarchy with done/pending indicators.
**Demo:** Open the workspace for this project. Click the GSD tab in the sidebar. The `.gsd/` file tree appears. Click `M002-ROADMAP.md`. The roadmap renders as markdown in the main area. The structure panel shows M002 with S01 ✓, S02 ✓, S04 pending.

## Must-Haves

- `GET /workspace/api/projects/{name}/gsd/files` returns the `.gsd/` file tree as nested JSON
- `GET /workspace/api/projects/{name}/gsd/file?path=...` returns file content; path traversal returns 400
- `GET /workspace/api/projects/{name}/gsd/structure` returns parsed milestone/slice hierarchy with `done` booleans
- Missing `.gsd/` dir returns `{"tree":[]}` / `{"milestones":[]}` — not 500
- Sidebar has Board/GSD tab toggle; GSD tab shows file tree and structure panel
- Clicking a tree file loads and renders it as markdown via existing `renderMarkdown()`
- State fields `gsdFiles`, `gsdActiveFile`, `gsdStructure` added to global state object

## Observability / Diagnostics

- **Structured logs:** handlers emit `log.Printf` on `FindProjectByName` errors (same pattern as other project-scoped handlers); `os.ReadFile` errors logged before 404; `os.ReadDir` errors on milestones dir logged before returning empty structure
- **Inspectable surfaces:** `curl http://localhost:PORT/workspace/api/projects/NAME/gsd/files` — returns JSON tree or `{"tree":[]}`; `curl http://localhost:PORT/workspace/api/projects/NAME/gsd/structure` — returns parsed milestone hierarchy or `{"milestones":[]}`
- **Failure visibility:** 404 when project not in DB; 400 on path traversal attempt (path outside `.gsd`); 400 on missing `path` query param; 500 only on unrecoverable fs errors
- **Redaction:** no sensitive data in responses — all paths are relative to project root; file content returned verbatim (`.gsd/` files are planning docs, not secrets)

## Verification

- `go test ./internal/server/... -count=1 -race` — all GSD contract tests pass
- `go build ./...` — exits 0
- Browser: load active project, click GSD tab, click a `.gsd/` file, confirm markdown renders
- Failure path: `curl http://localhost:PORT/workspace/api/projects/NAME/gsd/file` (no path param) returns 400 with `path required` body

## Integration Closure

- New wiring: three `HandleFunc` registrations in `server.New()`; sidebar tab logic added to `web/index.html`
- What remains before S05: S05 uses the `/gsd/structure` endpoint to correlate GSD slice IDs with kanban tasks — endpoint is ready after T01

## Tasks

- [x] **T01: Backend GSD API — three handlers and contract tests** `est:45m`
  - Why: Produces the S04→S05 boundary contract (file tree, file content, structure endpoints); independently verifiable before any frontend work
  - Files: `internal/server/server.go`, `internal/server/server_test.go`
  - Do: Register three GET routes in `New()`. Implement `handleGSDFiles` (recursive `os.ReadDir`, relative path stripping, `os.IsNotExist` → empty tree). Implement `handleGSDFile` (query param `path`, `filepath.Clean` + `strings.HasPrefix(cleanedPath, gsdRoot+"/")` traversal check, 400 on escape). Implement `handleGSDStructure` (walk `<gsdRoot>/milestones/M*/`, read `*-ROADMAP.md`, extract title via `^# (.+)$` and slices via `(?m)^- \[(x| )\] \*\*(S\d+): (.+?)\*\*` regex, return JSON). Write contract tests covering: files returns tree, file returns content, path traversal returns 400, missing `.gsd/` returns empty tree/milestones, structure parses `[x]` as done and `[ ]` as pending
  - Verify: `go test ./internal/server/... -count=1 -race -run TestProjectGSD`
  - Done when: all new GSD tests pass; `go test ./... -count=1 -race` still green

- [x] **T02: Frontend GSD panel — sidebar tabs, file tree, structure, viewer** `est:45m`
  - Why: Wires the three backend endpoints into the UI; closes the slice demo
  - Files: `web/index.html`
  - Do: Add `gsdFiles: []`, `gsdActiveFile: null`, `gsdStructure: null` to `state`. Add Board/GSD tab buttons in `#sidebar-header` (inline style, no new CSS file). Replace `#project-list` + `#session-panel` visibility toggle with tab state (`showGSD` bool). GSD panel: top half = structure accordion (milestone title, slice rows with ✓/○ indicator, click → load file); bottom half = scrollable file tree (folder nodes toggle expand, file nodes load on click). Add `#gsd-viewer` div inside `#main` (hidden by default, `display:flex;flex-direction:column`; shown when `gsdActiveFile !== null`, hides `#kanban-area`). `loadGSDFiles(project)` fetches `/gsd/files`, sets `state.gsdFiles`, calls `renderGSDTree()`. `loadGSDStructure(project)` fetches `/gsd/structure`, sets `state.gsdStructure`, calls `renderGSDStructure()`. `openGSDFile(path)` fetches `/gsd/file?path=...`, sets `state.gsdActiveFile`, renders content via `renderMarkdown()` into `#gsd-viewer`. Both loads triggered when GSD tab activated with an active project. A "← Board" button in `#gsd-viewer` header clears `gsdActiveFile` and returns to kanban
  - Verify: Start server, open browser at `/workspace?project=workspace`, click GSD tab, click `M002-ROADMAP.md`, confirm markdown renders with headers and bold text; confirm structure panel shows milestone with ✓/○ slice indicators
  - Done when: GSD tab visible, file tree loads, clicking a file renders markdown, structure panel shows real milestone data from this project's `.gsd/`

## Files Likely Touched

- `internal/server/server.go`
- `internal/server/server_test.go`
- `web/index.html`
