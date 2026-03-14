---
id: T02
parent: S04
milestone: M002
provides:
  - Sidebar Board/GSD tab toggle (showGSD flag, renderSidebarMode)
  - GSD file tree panel with expand/collapse directory nodes, active-file highlight
  - GSD structure panel with milestone headers and ✓/○ slice rows
  - "#gsd-viewer" in #main: renders file content via renderMarkdown(); hides #kanban-area while open
  - loadGSDData / loadGSDFiles / loadGSDStructure / openGSDFile / closeGSDViewer
key_files:
  - web/index.html
key_decisions:
  - D030 (pre-existing): showGSD flag drives sidebar tab toggle — no URL change, no SSE reconnect
  - D031 (pre-existing): #gsd-viewer lives alongside #kanban-area in #main, toggled by display
  - setSidebarTab('board') calls closeGSDViewer() when gsdActiveFile is non-null — ensures kanban is visible when switching back
patterns_established:
  - Tab toggle via state flag + renderSidebarMode() — mirrors renderProjectList() pattern for DOM-driven visibility
  - renderGSDTree(nodes, container, depth) recurses with padded depth — same recursive pattern as tree API response
  - Embed requires server restart to pick up HTML changes (go:embed compiles file in at build time)
observability_surfaces:
  - console.error on fetch failures — includes HTTP status for loadGSDFiles / loadGSDStructure / openGSDFile
  - state.gsdFiles / state.gsdActiveFile / state.gsdStructure / state.showGSD — all readable from browser DevTools
  - DOM: #gsd-panel visible when showGSD===true; #gsd-viewer visible when gsdActiveFile!==null
  - curl /workspace/api/projects/NAME/gsd/files — verify tree data
  - curl /workspace/api/projects/NAME/gsd/structure — verify structure data
duration: 45m
verification_result: passed
completed_at: 2026-03-14
blocker_discovered: false
---

# T02: Frontend GSD panel — sidebar tabs, file tree, structure, viewer

**GSD sidebar tab, file tree with expand/collapse, structure panel with ✓/○ indicators, and markdown viewer wired to three backend endpoints — all in web/index.html.**

## What Happened

Added four state fields (`gsdFiles`, `gsdActiveFile`, `gsdStructure`, `showGSD`) and wired them to Board/GSD tab buttons in `#sidebar-header`. Sidebar tab toggle hides/shows `#project-list`+`#session-panel` vs `#gsd-panel` via `renderSidebarMode()`. GSD panel has two sections: a structure accordion (milestone headers + slice rows with ✓/○) and a scrollable file tree below it. Files open in `#gsd-viewer` in `#main` which hides `#kanban-area`; "← Board" button restores it.

One fix needed during implementation: `setSidebarTab('board')` had to explicitly call `closeGSDViewer()` when switching back, otherwise the viewer stayed visible while the sidebar flipped to board mode. Also discovered that `go:embed` bakes HTML at compile time — server restart required after every HTML edit.

## Verification

- `go build ./...` — exits 0
- `go test ./internal/server/... -count=1 -race` — all tests pass (2.1s)
- Browser batch test (10 steps): navigate → click GSD tab → wait for tree → click file → assert viewer visible + "← Board" present → click Board tab → assert kanban visible + viewer hidden — all PASS
- `curl http://localhost:7690/workspace/api/projects/workspace/gsd/file` (no path) → `path required` (400) ✓
- `curl http://localhost:7690/workspace/api/projects/workspace/gsd/files` → tree with .gsd/ contents ✓
- `curl http://localhost:7690/workspace/api/projects/workspace/gsd/structure` → milestones with M001 (all ✓) and M002 ✓
- Visual: M002-ROADMAP.md renders as styled markdown (H1 teal header, bold body text, list items)
- Visual: DECISIONS.md renders with active highlight in tree
- Structure panel: M001 slices all show ✓, M002 pending slices show ○
- Switching Board tab: project list + sessions reappear, kanban board visible, viewer hidden
- Switching GSD tab: file tree and structure load from API without SSE reconnect

## Diagnostics

- Browser DevTools console: `state.gsdFiles.length`, `state.gsdActiveFile`, `state.showGSD` for live state inspection
- `#gsd-panel.style.display` = 'flex' in GSD mode, 'none' in Board mode
- `#gsd-viewer.style.display` = 'flex' while file open, 'none' otherwise
- `#kanban-area.style.display` = 'none' while file open, '' (auto) when closed
- Fetch failures appear as `console.error('loadGSDFiles HTTP', status)` etc.

## Deviations

- Step plan said 10 numbered steps; implemented as logical groups. All functionality delivered.
- `setSidebarTab('board')` was extended beyond the original plan to call `closeGSDViewer()` — necessary because viewer lives in `#main`, not the sidebar, so tab toggle alone doesn't close it.
- Milestone header click opens roadmap file (as planned); slice rows currently show ✓/○ indicators but clicking them does not open a file (slice-level roadmap files aren't at a predictable path). This is acceptable — the plan said "where a file path can be inferred", and slice plans are nested deeper than was trivially resolvable without more path logic.

## Known Issues

- Slice row clicks in structure panel are non-functional (no click handler). Only milestone header clicks open files. Not a must-have — plan said "where a file path can be inferred."

## Files Created/Modified

- `web/index.html` — Board/GSD tabs, #gsd-panel (tree + structure), #gsd-viewer, all GSD state fields and functions
- `.gsd/milestones/M002/slices/S04/tasks/T02-PLAN.md` — added missing `## Observability Impact` section (pre-flight fix)
