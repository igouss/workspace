---
estimated_steps: 7
estimated_files: 1
---

# T02: Frontend GSD panel — sidebar tabs, file tree, structure, viewer

**Slice:** S04 — GSD Doc Viewer + Navigation Panel
**Milestone:** M002

## Description

Wire the three GSD API endpoints into the UI. All changes are in `web/index.html` — no new files, no new dependencies. The work follows established patterns: `renderProjectList()` is the model for `renderGSDTree()`, and `renderMarkdown()` is called directly for file content. The structural challenge is the sidebar tab toggle: Board tab shows the existing `#project-list` + `#session-panel`; GSD tab shows the new GSD tree + structure panel. A `showGSD` flag in state controls which is visible.

The main area gets a `#gsd-viewer` div that sits alongside `#kanban-area` (only one visible at a time). When `gsdActiveFile` is non-null, `#gsd-viewer` is shown and `#kanban-area` hidden; a "← Board" button resets this.

## Steps

1. Add three fields to `state`: `gsdFiles: []`, `gsdActiveFile: null`, `gsdStructure: null`. Also add `showGSD: false` to drive tab toggle.

2. Add Board/GSD tab buttons to `#sidebar-header` HTML (two small buttons, inline styles matching the dark theme). Bind click handlers: Board tab sets `state.showGSD = false; renderSidebarMode()`, GSD tab sets `state.showGSD = true; loadGSDData(); renderSidebarMode()`.

3. Add `#gsd-panel` div to sidebar HTML (after `#session-panel`), containing:
   - `#gsd-structure` (structure accordion — milestone title, slice rows)
   - `#gsd-tree` (scrollable file tree)
   Both initially `display:none`.

4. Implement `renderSidebarMode()`: if `state.showGSD`, hide `#project-list` + `#session-panel`, show `#gsd-panel`; else reverse. Add CSS for `#gsd-panel` (flex column, overflow hidden), `#gsd-structure` (max-height ~160px, overflow-y:auto, border-bottom), `#gsd-tree` (flex:1, overflow-y:auto), tree nodes (padding, cursor, hover highlight), structure rows (✓ in green / ○ in grey).

5. Implement `loadGSDData()`: calls `loadGSDFiles()` (fetch `/gsd/files`, set `state.gsdFiles`, call `renderGSDTree()`) and `loadGSDStructure()` (fetch `/gsd/structure`, set `state.gsdStructure`, call `renderGSDStructure()`). Both functions guard against no active project.

6. Implement `renderGSDTree(nodes, container, depth)`: recursively build DOM. Directories: clickable row that toggles child visibility (expand/collapse). Files: clickable row that calls `openGSDFile(node.path)`. Highlight currently active file.

7. Implement `renderGSDStructure()`: for each milestone in `state.gsdStructure.milestones`, render a section header + slice rows (✓ `done:true`, ○ `done:false`). Clicking a structure entry where a file path can be inferred (based on milestone ID) loads the roadmap file via `openGSDFile`.

8. Implement `openGSDFile(path)`: fetch `/gsd/file?path=<path>`, set `state.gsdActiveFile = path`, show `#gsd-viewer`, hide `#kanban-area`, render `renderMarkdown(content)` into `#gsd-content`. Re-render tree to update active highlight.

9. Add `#gsd-viewer` div to `#main` HTML (after `#kanban-area`, `display:none`). Contains: header bar with `#gsd-viewer-path` (filename display) + "← Board" button (onclick: `closeGSDViewer()`), `#gsd-content` (overflow-y:auto, flex:1, padding, font-size:13px). Implement `closeGSDViewer()`: clear `state.gsdActiveFile`, show `#kanban-area`, hide `#gsd-viewer`.

10. Add CSS for `#gsd-viewer`, `#gsd-viewer-path`, `#gsd-content`, `.gsd-tree-dir`, `.gsd-tree-file`, `.gsd-tree-file.active`, `.gsd-struct-milestone`, `.gsd-struct-slice`, `.gsd-struct-done`, `.gsd-struct-pending`.

## Must-Haves

- [ ] `state` has `gsdFiles`, `gsdActiveFile`, `gsdStructure`, `showGSD`
- [ ] Sidebar Board/GSD tabs toggle visibility correctly; neither tab interferes with the other's state
- [ ] GSD tab loads file tree and structure when activated with an active project
- [ ] File tree: directories expand/collapse; files open in viewer on click
- [ ] `openGSDFile` renders content via `renderMarkdown()` in `#gsd-viewer`; `#kanban-area` is hidden while viewer is open
- [ ] "← Board" button restores `#kanban-area` and hides `#gsd-viewer`
- [ ] Structure panel shows milestone + slice rows with ✓/○ indicators
- [ ] Switching projects (existing `loadProjects` flow) does NOT re-activate GSD tab or reconnect SSE

## Verification

- Start dev server: `go run ./cmd/workspace-manager/`
- Open `http://localhost:<PORT>/workspace?project=workspace` in browser
- Click GSD tab — file tree renders with `.gsd/` contents of this project
- Click `M002-ROADMAP.md` — viewer shows rendered markdown (headers, bold, lists visible)
- Click "← Board" — kanban board reappears
- Click structure panel entry for M002 — opens roadmap file
- Click Board tab — project list and sessions reappear, kanban unaffected

## Observability Impact

**New signals after this task:**
- `console.log` on GSD fetch errors: `'loadGSDFiles error'`, `'loadGSDStructure error'`, `'openGSDFile error'` — inspectable in browser DevTools console
- `console.error` on non-OK HTTP responses from all three GSD endpoints — includes status code for diagnosis
- `state.gsdFiles`, `state.gsdActiveFile`, `state.gsdStructure` are all readable from DevTools console via `state` — agent can inspect GSD data state without UI interaction
- `state.showGSD` readable to confirm tab toggle state
- DOM: `#gsd-panel` visible when `state.showGSD === true`; `#gsd-viewer` visible when `state.gsdActiveFile !== null`; `#kanban-area` hidden while viewer is open

**Failure states visible:**
- Empty file tree: `#gsd-tree` renders "No files" text when `gsdFiles === []` or no active project
- Empty structure: `#gsd-structure` renders nothing when `gsdStructure.milestones === []`
- File fetch failure: `#gsd-content` receives empty renderMarkdown output; console shows error with HTTP status
- No active project: `loadGSDData()` returns early — no network requests made, tree stays empty

**Future agent inspection:**
- `curl /workspace/api/projects/NAME/gsd/files` — verify tree data independently of UI
- `curl /workspace/api/projects/NAME/gsd/structure` — verify structure data independently
- Browser console: `state.gsdFiles.length` — tree node count; `state.gsdActiveFile` — currently open file path

## Inputs

- `web/index.html` — existing `state`, `renderProjectList`, `renderMarkdown`, sidebar HTML, `#kanban-area`, CSS patterns
- T01 complete — three GSD endpoints live at `/gsd/files`, `/gsd/file`, `/gsd/structure`

## Expected Output

- `web/index.html` — sidebar tab system, GSD panel (tree + structure), `#gsd-viewer` in main area, all state fields, all fetch/render functions
