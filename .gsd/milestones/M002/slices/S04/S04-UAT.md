# S04: GSD Doc Viewer + Navigation Panel — UAT

**Milestone:** M002
**Written:** 2026-03-14

## UAT Type

- UAT mode: live-runtime
- Why this mode is sufficient: S04 delivers three backend API endpoints plus frontend panel wiring. The functionality is inherently live (file system reads, HTTP endpoints, browser rendering). Contract tests cover the backend; live-runtime browser checks confirm the frontend integration and the demo scenario specified in the slice plan.

## Preconditions

1. Server running at `http://localhost:7690` (or whichever port is active — `go build && ./workspace-manager` from repo root, or `systemctl --user status workspace-manager`)
2. Project `workspace` exists in the DB and its path points to `~/IdeaProjects/workspace` (the workspace project auto-provisions on first request)
3. The workspace project has a `.gsd/` directory with at least `milestones/M002/M002-ROADMAP.md` present (it does — this repo is its own GSD project)
4. A modern browser is open at `http://localhost:7690/workspace?project=workspace`

## Smoke Test

Click the **GSD** tab in the sidebar. The structure panel should appear within 1 second showing "M001" and "M002" milestone headers with ✓/○ slice indicators. If the structure panel is empty or the tab doesn't respond, the slice is broken.

## Test Cases

### 1. GSD tab activates the GSD panel

1. Load `http://localhost:7690/workspace?project=workspace`
2. Confirm the sidebar shows **Board** and **GSD** tab buttons
3. Click **GSD**
4. **Expected:** The project list and session panel disappear. A GSD panel appears with two sections: a structure accordion at top and a file tree below. No page reload, no URL change.

### 2. Structure panel shows correct milestone/slice hierarchy

1. With the GSD tab active (from TC1)
2. Observe the structure accordion at the top of the GSD panel
3. **Expected:**
   - "M001: Full Multi-Project Workspace" appears as a clickable milestone header
   - Under M001: S01, S02, S03, S04, S05 all show ✓ (all done)
   - "M002: Enhanced Workspace — Task Hierarchy, Terminal UX, and GSD Integration" appears
   - Under M002: S01 shows ✓, S02 shows ✓, S04 shows ○ (not done yet — this is the slice being UAT'd), S03 shows ○, S05 shows ○

### 3. File tree loads and shows .gsd/ contents

1. With the GSD tab active
2. Observe the file tree below the structure panel
3. **Expected:**
   - Top-level files visible: `DECISIONS.md`, `PREFERENCES.md`, `PROJECT.md`, `REQUIREMENTS.md`, `STATE.md`
   - Folder nodes visible: `milestones`, `activity`, and any others present in `.gsd/`
   - Folder nodes show a ▶ expand arrow

### 4. Directory nodes expand and collapse

1. With the GSD tab active
2. Click the `▶ milestones` folder node in the file tree
3. **Expected:** The folder expands, showing child entries (`M001`, `M002` subdirs or files inside milestones). The arrow changes to ▼.
4. Click the same node again
5. **Expected:** The folder collapses back to a single ▶ row.

### 5. Clicking a file opens the markdown viewer

1. Navigate to `milestones → M002` in the file tree (expand `milestones`, then `M002`)
2. Click `M002-ROADMAP.md`
3. **Expected:**
   - The kanban board disappears from `#main`
   - A viewer panel appears showing:
     - A header bar with `← Board` button and the file path (`.gsd/milestones/M002/M002-ROADMAP.md`)
     - The rendered markdown content of M002-ROADMAP.md
   - H1 heading "M002: Enhanced Workspace — Task Hierarchy, Terminal UX, and GSD Integration" renders with a teal/styled color (not plain text)
   - Bold text renders as **bold** (not as `**text**` literal)
   - Bullet list items render as list items, not raw `- text`
   - The active file is highlighted in the file tree

### 6. Milestone header in structure panel opens the roadmap file

1. With the GSD tab active and no file open
2. Click the M002 milestone header in the structure accordion
3. **Expected:** `M002-ROADMAP.md` opens in the viewer (same result as TC5 path 2, but triggered from the structure panel, not the tree)

### 7. "← Board" button returns to kanban

1. With a file open in the viewer (from TC5 or TC6)
2. Click **← Board**
3. **Expected:**
   - The GSD viewer disappears
   - The kanban board reappears in `#main`
   - The sidebar still shows GSD tab as active (switching back to kanban doesn't reset the sidebar tab)

### 8. Board tab closes the viewer and shows the kanban

1. With a file open in the viewer
2. Click the **Board** tab in the sidebar
3. **Expected:**
   - The GSD viewer closes (hidden)
   - The kanban board becomes visible
   - The sidebar shows the project list and session panel

### 9. Top-level file opens directly from tree

1. With the GSD tab active
2. Click `STATE.md` in the top-level file tree (no folder expand needed)
3. **Expected:** Viewer opens with the contents of `.gsd/STATE.md` rendered as markdown. The "Active Milestone: M002" line should be visible.

---

## Edge Cases

### EC1: Missing `path` query param returns 400

1. In a terminal: `curl -s -w "\nHTTP %{http_code}" "http://localhost:7690/workspace/api/projects/workspace/gsd/file"`
2. **Expected:** Response body `path required`, HTTP 400

### EC2: Path traversal attempt returns 400

1. In a terminal: `curl -s -w "\nHTTP %{http_code}" "http://localhost:7690/workspace/api/projects/workspace/gsd/file?path=.gsd/../../etc/passwd"`
2. **Expected:** Response body `path outside .gsd`, HTTP 400

### EC3: Unknown project returns 404

1. In a terminal: `curl -s -w "\nHTTP %{http_code}" "http://localhost:7690/workspace/api/projects/DOESNOTEXIST/gsd/files"`
2. **Expected:** HTTP 404

### EC4: Switching projects reloads GSD data

1. With GSD tab active for project `workspace`
2. Switch to a different project in the sidebar (click another project in the project list after clicking Board tab first to see it)
3. Click GSD tab again
4. **Expected:** File tree and structure reflect the new project's `.gsd/` directory. If the new project has no `.gsd/`, both panels are empty (not an error).

### EC5: Project with no `.gsd/` directory returns empty collections

1. In a terminal: pick a project name that has no `.gsd/` dir
2. `curl -s http://localhost:7690/workspace/api/projects/THATPROJECT/gsd/files`
3. **Expected:** `{"tree":[]}` — not 500
4. `curl -s http://localhost:7690/workspace/api/projects/THATPROJECT/gsd/structure`
5. **Expected:** `{"milestones":[]}` — not 500

---

## Failure Signals

- **GSD tab not present:** `button#tab-gsd` does not exist in the DOM — frontend HTML was not compiled into the binary (server not restarted after HTML change)
- **Structure panel empty on valid project:** `/gsd/structure` returning 500 or `{"milestones":[]}` for a project with `milestones/M*/M*-ROADMAP.md` files — check server logs for `os.ReadDir` error
- **File tree empty on valid project:** `/gsd/files` returning 500 or `{"tree":[]}` for a project with a `.gsd/` dir — check server logs; likely a `proj.Path` misconfiguration
- **Viewer shows raw markdown (not rendered):** `renderMarkdown()` not being called in `openGSDFile()`, or the content being set as textContent instead of innerHTML
- **Kanban still visible when file is open:** `#kanban-area` `display` not being set to `none` in `openGSDFile()` — check `closeGSDViewer`/`openGSDFile` logic
- **Path traversal not blocked:** `/gsd/file?path=.gsd/../../etc/passwd` returns 200 — the `strings.HasPrefix` check in `handleGSDFile` is broken

## Requirements Proved By This UAT

- M002 success criterion: "The workspace sidebar has a GSD panel. User can browse `.gsd/` planning files for the active project, click any file, and read it rendered as markdown using the existing micro-renderer." — proved by TC5 + TC9
- M002 success criterion: "The GSD panel also shows the parsed milestone/slice hierarchy for the active project — milestone and slice names with done/pending indicators." — proved by TC2
- S04→S05 boundary contract: `/gsd/files`, `/gsd/file`, `/gsd/structure` endpoints available and returning correct shape — proved by EC1/EC2/EC3 and implicitly by TC2/TC3/TC5

## Not Proven By This UAT

- Slice row click navigation in the structure panel — not implemented (known limitation); only milestone header clicks open files
- Behavior under concurrent access (two users both browsing GSD files simultaneously) — read-only endpoints; SQLite WAL mode provides concurrent read safety, but multi-user UAT not scripted
- Performance with very large `.gsd/` trees (hundreds of files) — `readDirTree` is O(n) but untested at scale

## Notes for Tester

- The structure panel will show S04 as **○** (pending) during the UAT — that is correct. S04 is being marked done by the system after this UAT, but the structure panel reads the roadmap file on disk, which still has `[ ]` for S04 until the roadmap is updated.
- After the milestone roadmap is updated (S04 marked `[x]`), reloading the GSD tab will show S04 as ✓. This is a good final sanity check: reload the GSD tab after the roadmap update and confirm S04 flips to ✓.
- Folder expand/collapse is visual-only — there's no network request on expand; the full tree is fetched once when the GSD tab is activated.
- The file tree may take a moment to render on first activation (one network round-trip for `/gsd/files`). If it's empty after 2 seconds, check the browser console for fetch errors.
