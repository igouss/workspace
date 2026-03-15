---
id: S04
milestone: M003
written: 2026-03-15
---

# S04: Modals, SSE, Drag-Drop, Terminal — UAT

**Milestone:** M003
**Written:** 2026-03-15

## UAT Type

- UAT mode: live-runtime
- Why this mode is sufficient: All test cases run against the real Go server at `:7690` via the Playwright E2E suite. Behavioral parity is enforced by the 16-test suite. Human inspection of terminal maximize and agent UI requires direct browser interaction but is covered by observability diagnostics.

## Preconditions

1. Go server running at `:7690` with a seeded SQLite database (`~/.local/share/workspace-manager/data.db`)
2. Frontend built and embedded: `cd web && npm run build` (or server started via `go run .` which triggers the build)
3. `workspace` project exists in `~/IdeaProjects/workspace` (has `.git` dir)
4. Browser pointed at `http://localhost:7690/workspace?project=workspace`

## Smoke Test

Navigate to `http://localhost:7690/workspace?project=workspace`. Confirm:
- 4 kanban columns render (Planning, In Progress, Testing, Done)
- `#terminal-area` has class `expanded` (terminal visible at bottom)
- `#tab-gsd` button is present in sidebar

If these three pass, the slice shell is functional. Proceed to full test cases.

---

## Test Cases

### 1. TaskModal — open and edit title

1. Create a task via the quick-create form or API: `POST /workspace/api/projects/workspace/tasks` with `{"title":"UAT Task","status":"planning"}`
2. Click the task card on the board
3. **Expected:** `#modal-overlay` is visible (`display: flex`); `#modal-title` input shows the task title and is NOT `readOnly`
4. Clear `#modal-title` and type `UAT Task Updated`
5. Click the Save button
6. **Expected:** Modal closes; the card on the board now shows `UAT Task Updated`; network log shows `PUT /workspace/api/projects/workspace/tasks/{id}` with status 200

### 2. TaskModal — delete task

1. Open the modal for any existing task
2. Click the Delete button
3. **Expected:** Modal closes; the card is removed from the board; network log shows `DELETE /workspace/api/projects/workspace/tasks/{id}` with status 204

### 3. TaskModal — Escape closes modal

1. Open the modal for any task
2. Press `Escape`
3. **Expected:** `#modal-overlay` style.display returns to `none`; modal is hidden. No save or delete was fired.

### 4. TaskModal — description textarea with live markdown preview

1. Open a task modal
2. Type `**bold text**` into the description textarea
3. **Expected:** The markdown preview pane shows `<strong>bold text</strong>` rendered visually — bold text visible without HTML tags

### 5. LabelManager — create label and assign to card

1. Open a task modal
2. In the label section, enter a label name (e.g. `bugfix`) and select a color
3. Click Create (or equivalent)
4. **Expected:** The new label chip appears in the label list with a checkbox; no error message
5. Check the checkbox for the new label
6. Click Save
7. **Expected:** The task card on the board shows the colored `bugfix` chip

### 6. LabelManager — duplicate label shows 409 error

1. Open a task modal
2. Attempt to create a label with a name that already exists in this project
3. **Expected:** `#label-error` element appears (visible for ~3s) with a duplicate label message; no second label created

### 7. SubtaskPanel — add subtask

1. Open the modal for a task (call it Task A)
2. In the subtask section, enter a title and click Add Subtask
3. **Expected:** A new subtask entry appears in the subtask list; network log shows `POST /workspace/api/projects/workspace/tasks` then `PUT .../tasks/{newId}` to set `parent_id`

### 8. SubtaskPanel — parent picker cycle guard

1. Open the modal for Task A which has at least one child (Task B)
2. Inspect the parent picker dropdown
3. **Expected:** Task A itself is not in the picker; Task B (direct child) is not in the picker; other tasks are available

### 9. SSE propagation — new task appears without reload

1. Open the board in a browser tab (context A)
2. In a second terminal, create a task via API: `curl -s -X POST .../tasks -H 'Content-Type: application/json' -d '{"title":"SSE Test","status":"planning"}'`
3. **Expected:** Within ~1 second, the `SSE Test` card appears in the Planning column of context A without any page reload

### 10. SSE propagation — task deletion propagates

1. Open the board in a browser tab
2. Note the ID of an existing task
3. Delete it via API: `DELETE /workspace/api/projects/workspace/tasks/{id}`
4. **Expected:** The card disappears from the board within ~1 second without reload

### 11. Drag-drop — cross-column move changes status

1. Ensure a task card exists in the Planning column
2. Drag the card to the In Progress column and drop it
3. **Expected:** Card appears in the In Progress column; network log shows `PATCH /workspace/api/projects/workspace/tasks/{id}/status` with body `{"status":"in_progress","project":"workspace"}`; on reload the card is still in In Progress

### 12. Drag-drop — within-column reorder

1. Ensure at least 2 cards exist in the same column (e.g. Planning)
2. Drag the second card above the first
3. **Expected:** Card order changes visually; network log shows `PATCH /workspace/api/projects/workspace/tasks/{id}/position` with `before_id` or `after_id`; on reload the order is preserved

### 13. Terminal toggle — collapse and expand

1. Confirm `#terminal-area` has class `expanded` on load
2. Click `#terminal-toggle`
3. **Expected:** `#terminal-area` class changes to `collapsed`; terminal panel visually collapses
4. Click `#terminal-toggle` again
5. **Expected:** `#terminal-area` class returns to `expanded`

### 14. Terminal maximize overlay

1. Confirm terminal is in `expanded` state
2. Click the maximize button (separate from toggle)
3. **Expected:** `#terminal-area` gets an additional `maximized` class; the terminal fills the full viewport (position:fixed;inset:0); modal would render on top (z-index:1000 > terminal z-index:950)
4. Click maximize again to restore
5. **Expected:** `maximized` class removed; terminal returns to previous size

### 15. GSD tab — shows #gsd-panel, hides project list

1. Click `#tab-gsd` in the sidebar
2. **Expected:** `#gsd-panel` is visible (`display: block`); `#project-list` is hidden (`display: none`); the GSD file tree is shown
3. Click `#tab-board` (or equivalent Board tab)
4. **Expected:** `#gsd-panel` is hidden; `#project-list` is visible; kanban board is in view

### 16. GSD file viewer — click file renders markdown

1. Click `#tab-gsd` to open the GSD panel
2. Click any `.gsd` file in the file tree (e.g. `M003-ROADMAP.md`)
3. **Expected:** The main content area shows `#gsd-viewer` with rendered markdown content from the file; headers render as `<h1>`/`<h2>`, bullets as `<ul><li>`, bold as `<strong>`
4. Click `← Board`
5. **Expected:** `showGSD.value` returns to false; kanban board is visible again in `#main`

### 17. AgentPanel — Run button visible in modal

1. Open any task modal
2. Scroll to the AgentPanel section
3. **Expected:** A Run (▶) button is visible; it is not in a "running" state on initial load
4. (Optional, requires `gsd` in PATH) Click Run
5. **Expected:** Button changes to ⟳ Running; Abort button appears; the task card gains a teal `card--running` border; log lines stream into the log panel

---

## Edge Cases

### Modal stays hidden when no task is selected

1. Load the board without clicking any card
2. Inspect `document.getElementById('modal-overlay').style.display`
3. **Expected:** `'none'` — element is in DOM but not visible (not `undefined`, not `null`)

### SSE reconnects after server restart

1. Open the board
2. Restart the Go server
3. **Expected:** After ~2 seconds, the EventSource reconnects; the board stays functional without page reload

### Drag to same column (no status change)

1. Drag a card and drop it back onto the same card (no movement)
2. **Expected:** No PATCH request fired; card position unchanged

### Empty column drop

1. Ensure a column is empty (e.g. Testing has no tasks)
2. Drag a card from Planning and drop it onto the Testing column header area
3. **Expected:** PATCH `/status` fires with `{"status":"testing"}`; card moves to Testing column

### Label chip toggle — deselect and save

1. Open a task that already has a label assigned
2. Uncheck the label chip
3. Click Save
4. **Expected:** PUT fired with empty or reduced `label_ids`; label chip no longer appears on the card

---

## Failure Signals

- `#modal-overlay` missing from DOM: `document.getElementById('modal-overlay')` returns `null` → TaskModal not rendered in App.tsx
- `#modal-title` has `readOnly` attribute: `document.getElementById('modal-title').readOnly === true` → stub not replaced
- No PATCH on drag: check `draggable` attribute on `.task-card` elements; if absent, `dragstart` never fires and `dragId` is never set
- Double PATCH on cross-column drag: `e.stopPropagation()` missing in card.onDrop (D022 not preserved)
- `#terminal-area` absent or starts collapsed: QuakeTerminal not rendered in App.tsx, or initial state is `collapsed` instead of `expanded`
- `#gsd-panel` absent: GSDPanel not rendered in Sidebar.tsx or `showGSD` signal not wired to display
- SSE events not propagating: check `curl -N http://localhost:7690/workspace/api/projects/workspace/events` — if connection closes immediately, server SSE route broken; if open but no events, `loadTasks()` / signal dispatch not wired in useSSE
- Build warnings: `cd web && npm run build 2>&1 | grep -E 'error|warning'` — any output = failure

---

## Requirements Proved By This UAT

- R006 — TaskModal full CRUD: edit all fields, save via PUT, delete via DELETE, markdown preview
- R007 — within-column drag reorder: PATCH /position with midpoint before_id/after_id, persists on reload
- R008 — LabelManager: create, assign, deselect; 409 duplicate inline error
- R010 — useSSE: task_created/task_deleted propagate to second context within ~1s
- R012 — SubtaskPanel: add subtask POST+PUT two-step; parent picker cycle guard
- R013 — QuakeTerminal #terminal-area: initial expanded, toggle collapses/expands
- R014 — QuakeTerminal maximize: position:fixed overlay; restore on second click
- R015 — GSDPanel file tree + GSDViewer markdown pane; lib/markdown.ts XSS-safe renderer
- R016 — GSDPanel structure accordion with ✓/○ per slice
- R017 — AgentPanel UI wired to signals (full agent execution requires real gsd binary, validated in M002/S05 Go tests)

## Not Proven By This UAT

- Agent execution end-to-end (requires `gsd` binary in PATH; proven by M002/S05 Go tests not by E2E)
- SSE reconnect on network interruption (2s timer logic proven by code review + unit inspection, not E2E)
- Terminal iframe content (ttyd must be running; iframe src is set correctly but actual terminal interaction requires live ttyd process)
- Nested markdown rendering (complex nesting, tables — not in renderMarkdown scope)
- Deep parent cycle detection (A→B→C→A chains — only direct A→B→A is guarded)

## Notes for Tester

- The automated Playwright E2E suite (`npx playwright test --reporter=line`) covers test cases 1, 2, 3, 5, 9, 11, 12, 13, 15 directly. Manual testing is only needed for: terminal maximize (case 14), GSD file viewer rendering (case 16), and AgentPanel with live gsd binary (case 17).
- `document.getElementById('terminal-area').className` in DevTools console is the fastest way to verify terminal state without a screenshot.
- If drag tests fail in manual testing but pass in E2E, check whether the browser is dispatching native HTML5 drag events — some browser extensions intercept drag events.
- The GSD file tree shows `.gsd/` directory for the active project. If `.gsd/` does not exist for the project, the tree is empty (not an error — per R015 notes).
