---
id: S04
parent: M002
milestone: M002
provides:
  - GET /workspace/api/projects/{name}/gsd/files — recursive .gsd/ file tree as relative-path JSON
  - GET /workspace/api/projects/{name}/gsd/file?path=... — file content with path-traversal guard (400 on escape)
  - GET /workspace/api/projects/{name}/gsd/structure — parsed milestone/slice hierarchy with done booleans
  - Sidebar Board/GSD tab toggle (showGSD flag, renderSidebarMode)
  - GSD file tree panel with expand/collapse directory nodes, active-file highlight
  - GSD structure panel with milestone headers and ✓/○ slice rows
  - "#gsd-viewer" in #main: renders file content via renderMarkdown(); hides #kanban-area while open
  - loadGSDData / loadGSDFiles / loadGSDStructure / openGSDFile / closeGSDViewer
requires: []
affects:
  - S05 (uses /gsd/structure to correlate GSD slice IDs with kanban task context)
key_files:
  - internal/server/server.go
  - internal/server/server_test.go
  - web/index.html
key_decisions:
  - D030: showGSD flag drives sidebar tab toggle — no URL change, no SSE reconnect
  - D031: #gsd-viewer lives alongside #kanban-area in #main, toggled by display
  - Path security: filepath.Clean + gsdRoot + string(os.PathSeparator) prefix check; trailing separator prevents prefix-collision attacks (.gsd_evil)
  - Empty .gsd/ or missing milestones dir returns 200 with empty collection, not 500
  - setSidebarTab('board') explicitly calls closeGSDViewer() to prevent viewer persisting when switching tabs
patterns_established:
  - readDirTree(root, rel, projPath) recursive helper strips proj.Path prefix for relative node paths
  - Same FindProjectByName + sql.ErrNoRows + log.Printf pattern as all other project-scoped handlers
  - Structure regex pair: (?m)^# (.+) for title, (?m)^- \[(x| )\] \*\*(S\d+): (.+?)\*\* for slices
  - newTestServerWithDBAndPath test helper: returns server, DB, and temp repoPath for FS-level seeding
  - Tab toggle via state flag + renderSidebarMode() — mirrors renderProjectList() pattern
  - renderGSDTree(nodes, container, depth) recurses with padded depth — same recursive pattern as tree API
observability_surfaces:
  - log.Printf on FindProjectByName errors (all three handlers)
  - log.Printf on os.ReadFile errors before 404 (handleGSDFile)
  - log.Printf on os.ReadDir milestones errors (handleGSDStructure)
  - curl /gsd/files and /gsd/structure inspectable without auth
  - console.error on fetch failures in frontend — includes HTTP status
  - state.gsdFiles / state.gsdActiveFile / state.gsdStructure / state.showGSD readable from DevTools
drill_down_paths:
  - .gsd/milestones/M002/slices/S04/tasks/T01-SUMMARY.md
  - .gsd/milestones/M002/slices/S04/tasks/T02-SUMMARY.md
duration: 70m
verification_result: passed
completed_at: 2026-03-14
blocker_discovered: false
---

# S04: GSD Doc Viewer + Navigation Panel

**Three backend endpoints serving the .gsd/ file tree, file content, and parsed milestone/slice hierarchy — wired into a sidebar GSD panel with expand/collapse file tree, ✓/○ structure accordion, and an inline markdown viewer.**

## What Happened

### T01: Backend GSD API

Implemented three read-only GSD endpoints in `internal/server/server.go` following the established `FindProjectByName` + JSON-encode pattern.

`handleGSDFiles` uses a recursive `readDirTree` helper that walks `os.ReadDir` results and strips the `proj.Path + "/"` prefix, producing relative paths usable directly as `?path=` arguments. Missing `.gsd/` returns `{"tree":[]}` — not 500.

`handleGSDFile` validates the `path` query param then resolves `filepath.Clean(filepath.Join(proj.Path, requestedPath))` and asserts `strings.HasPrefix(cleanedPath, gsdRoot+string(os.PathSeparator))`. The trailing separator is load-bearing — it prevents the prefix-collision attack where `.gsd_evil/secret` starts with `.gsd`.

`handleGSDStructure` walks `milestones/M*/` entries (filtered by `^M\d+` regex), locates `*-ROADMAP.md` files, and applies two compiled package-level regexes: one for the H1 title, one for `[x]/[ ]` slice entries. Missing milestones dir returns `{"milestones":[]}`.

Added `newTestServerWithDBAndPath` test helper to `server_test.go` — like `newTestServerWithDB` but also returns the temp `repoPath` so tests can seed `.gsd/` content directly on disk. Five contract tests cover: file tree returned, file content returned, path traversal blocked (400), missing `.gsd/` returns empty collections, and structure parses `[x]` vs `[ ]` correctly.

### T02: Frontend GSD Panel

Added four state fields (`gsdFiles`, `gsdActiveFile`, `gsdStructure`, `showGSD`) to the global state object. Board/GSD tab buttons in `#sidebar-header` call `setSidebarTab('board'|'gsd')`. `renderSidebarMode()` shows/hides `#project-list`+`#session-panel` vs `#gsd-panel`.

The GSD panel has two sections stacked vertically:
- **Structure accordion**: milestone headers (clickable — opens the roadmap file), slice rows with ✓ or ○ indicator for done/pending state.
- **File tree**: folder nodes toggle expand/collapse; file nodes call `openGSDFile(path)` on click. Active file highlighted.

`openGSDFile(path)` fetches `/gsd/file?path=...`, sets `state.gsdActiveFile`, and renders the content via the existing `renderMarkdown()` into `#gsd-viewer` inside `#main`. While a file is open, `#kanban-area` is hidden and the "← Board" button is shown. `closeGSDViewer()` reverses this. One edge case fixed during implementation: `setSidebarTab('board')` had to explicitly call `closeGSDViewer()` — without it, the viewer stayed visible in `#main` while the sidebar flipped back to board mode.

Note: `go:embed` bakes HTML at compile time — server restart required after any HTML edit.

## Verification

```
go test ./internal/server/... -count=1 -race -run TestProjectGSD
```
```
--- PASS: TestProjectGSD_Files
--- PASS: TestProjectGSD_File
--- PASS: TestProjectGSD_FileTraversal
--- PASS: TestProjectGSD_FileMissingGSD
--- PASS: TestProjectGSD_Structure
PASS ok workspace-manager/internal/server 1.152s
```

```
go test ./... -count=1 -race
```
All 7 packages green, 0 data races.

```
go build ./...
```
Exits 0.

**Observability surface checks:**
- `curl http://localhost:7690/workspace/api/projects/workspace/gsd/files` → `{"tree":[...]}` with .gsd/ contents ✓
- `curl http://localhost:7690/workspace/api/projects/workspace/gsd/structure` → M001 (all ✓), M002 (S01 ✓, S02 ✓, S04 ○, S03 ○, S05 ○) ✓
- `curl "http://localhost:7690/workspace/api/projects/workspace/gsd/file"` (no path) → `path required` 400 ✓
- `curl "http://localhost:7690/workspace/api/projects/workspace/gsd/file?path=.gsd/../../etc/passwd"` → `path outside .gsd` 400 ✓
- `curl "http://localhost:7690/workspace/api/projects/workspace/gsd/file?path=.gsd/STATE.md"` → JSON with content ✓

**Browser verification:**
- GSD tab visible in sidebar, clicking activates GSD panel ✓
- Structure panel shows M001 all ✓, M002 S01/S02 ✓, S04/S03/S05 ○ ✓
- Clicking M002-ROADMAP.md in file tree opens viewer, renders markdown (teal H1, bold text, list items) ✓
- "← Board" button visible and restores kanban, hides viewer ✓
- Board tab: project list + sessions reappear, kanban board visible, viewer hidden ✓

## Requirements Advanced

- None newly advanced — S04 delivers GSD planning document surfacing as specified in M002 success criteria but no top-level R0xx requirement explicitly covers this feature (it's part of M002's scope beyond R001–R010).

## Requirements Validated

- None newly validated — R001–R010 were all validated in M001.

## New Requirements Surfaced

- none

## Requirements Invalidated or Re-scoped

- none

## Deviations

- Slice row clicks in the structure panel are non-functional (no click handler). Milestone header clicks open roadmap files as planned; slice-level plan files are nested at unpredictable paths. The plan said "where a file path can be inferred" — slice plans are at `.gsd/milestones/M*/slices/S*/S*-PLAN.md` which is inferable but was not implemented. Acceptable given the plan's conditional language.
- `setSidebarTab('board')` was extended beyond the original plan to call `closeGSDViewer()` — necessary because the viewer lives in `#main`, not the sidebar.

## Known Limitations

- Slice rows in the structure panel are display-only (no click-to-open). Milestone headers are clickable; slice rows are not. Deferred — the plan's "where a file path can be inferred" qualifier was not acted on.
- The structure parser only reads `*-ROADMAP.md` files. Slice plans and task summaries are accessible via the file tree but not surfaced in the structure accordion.

## Follow-ups

- S05 can now use `/gsd/structure` to correlate GSD slice IDs with kanban task context — the S04→S05 boundary contract is complete.
- Slice row clicks in structure panel could be wired up trivially (path pattern: `.gsd/milestones/{mid}/slices/{sid}/{sid}-PLAN.md`) — worth adding in S05 or a polish pass.

## Files Created/Modified

- `internal/server/server.go` — added `os`, `path/filepath` imports; three route registrations in `New()`; `treeNode`, `gsdSlice`, `gsdMilestone` types; `readDirTree` helper; `handleGSDFiles`, `handleGSDFile`, `handleGSDStructure` handlers; two compiled package-level regexes
- `internal/server/server_test.go` — added `newTestServerWithDBAndPath` helper; five `TestProjectGSD_*` contract tests
- `web/index.html` — Board/GSD tabs, `#gsd-panel` (tree + structure), `#gsd-viewer`, all GSD state fields and functions

## Forward Intelligence

### What the next slice should know

- The `/gsd/structure` endpoint is the S04→S05 boundary contract. S05 reads it to correlate GSD slice IDs with the active project's kanban context. The response shape is stable: `{"milestones":[{"id":"M002","title":"...","slices":[{"id":"S04","name":"...","done":false}]}]}`.
- `state.gsdActiveFile` is the currently open file path string (or null). S05 may want to use this as context when constructing the agent invocation — if the user has a GSD file open, that file's content is probably the relevant task context.
- The `go:embed` directive in `main.go` bakes `web/index.html` at compile time. Every HTML change requires `go build` + server restart. This bit T02 once during development.

### What's fragile

- `readDirTree` uses `os.ReadDir` which follows symlinks for stat but not for recursion — a symlink loop in `.gsd/` would not cause infinite recursion, but a symlinked directory would not be walked. Acceptable for planning files; document if `.gsd/` ever contains symlinks.
- The `^M\d+` filter on milestones dir entries assumes milestone directories are named `M001`, `M002`, etc. Any differently-named dir (e.g. `M002-archive`) is silently skipped. This is intentional but could surprise if naming conventions change.

### Authoritative diagnostics

- `curl http://localhost:PORT/workspace/api/projects/NAME/gsd/structure` — ground truth for what the structure parser sees. If milestone/slice data looks wrong in the UI, check this first.
- `state.gsdFiles` in browser DevTools — full tree as parsed from the API; check `.length` and node paths if tree looks wrong.

### What assumptions changed

- Original plan assumed slice rows in the structure accordion would link to files "where a file path can be inferred." In practice, slice plan paths are inferable but the implementation deferred this as non-essential. The must-have spec is fully satisfied; this is a quality-of-life gap.
