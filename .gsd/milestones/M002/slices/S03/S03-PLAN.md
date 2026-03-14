# S03: Parent/Child Task UI

**Goal:** Add archive UX and parent/child task relationships to the kanban board.
**Demo:** Done-status cards show an "Archive" button; the board header has a "Show Archived" toggle; parent cards show a child count badge; the card detail modal has a parent picker, a subtask list, and an "Add Subtask" button; clicking the parent link scrolls to and highlights the parent card on the board.

## Must-Haves

- `state.showArchived` bool drives `loadTasks()` to fetch `?include_archived=true`
- Archive button appears only on done-status cards; click calls PUT `{archived:true}` then reloads board
- Board header "Show Archived" toggle updates `state.showArchived` and reloads; archived tasks render visually distinct
- Child count badge on cards where `t.child_count > 0` (`"▸ N subtasks"`)
- Parent picker `<select id="modal-parent">` in modal; `saveModal()` sends the correct parent_id sentinel (null = no-change, 0 = clear, N = set) using `data-original` change detection
- Subtasks section in modal listing child tasks; each is a clickable link that opens the child modal
- "Add Subtask" button POSTs a new task with `parent_id` set, then reloads state and refreshes the modal
- Parent link in modal; click scrolls to + highlights parent card; graceful fallback when parent not in DOM
- `go test ./... -count=1 -race` stays green throughout — no regressions from frontend-only changes

## Proof Level

- This slice proves: operational (features work end-to-end in a real browser against a live server)
- Real runtime required: yes
- Human/UAT required: yes (badge, highlight animation, and picker layout require visual verification)

## Verification

- `go build ./...` exits 0 (sanity — no backend changes, confirm nothing broken)
- `go test ./... -count=1 -race` — 0 failures across all packages
- UAT checklist:
  - Archive a done task → card disappears from default view
  - Toggle "Show Archived" in board header → card reappears with a distinct style; toggle off → hidden
  - Create parent task, create child task via "Add Subtask" → parent card shows `"▸ 1 subtasks"` badge after reload
  - Open parent modal → subtask appears in subtasks section → click it → child modal opens
  - In child modal → "Parent: <title>" link visible → click → parent card scrolls into view and flashes highlight
  - Set parent via picker → save → badge updates; clear parent → save → badge gone

## Tasks

- [x] **T01: Archive UI — board header toggle and done-card button** `est:35m`
  - Why: S01 delivered the archive API and wire format but explicitly deferred all board UI to S03. Without this, archived tasks are inaccessible once created and done-column clutter never clears.
  - Files: `web/index.html`
  - Do: (1) Add `showArchived: false` to the `state` object. (2) In `loadTasks()`, conditionally append `?include_archived=true` to the fetch URL when `state.showArchived`. (3) Add archive toggle button to `#board-header` HTML: text "Show Archived" (unchecked) / "Hide Archived" (checked); click handler toggles `state.showArchived` and calls `loadTasks()`. (4) In `createTaskCard()`, add an "Archive" button in `task-card-actions` for `t.status === 'done'` cards only: click calls PUT `{archived: true}` then `loadTasks()`; must `e.stopPropagation()`. (5) When `t.archived` is true, add a CSS class `archived-card` to the card element so it renders visually distinct. (6) Add minimal CSS: `.archived-card` opacity/border, archive button style.
  - Verify: `go test ./... -count=1 -race` passes. Browser: archive a done task → disappears; toggle → reappears muted; toggle off → hidden again. Archive button absent on non-done cards.
  - Done when: archive button appears only on done cards, board header toggle wires correctly to `?include_archived=true`, archived tasks show visually distinct when revealed.

- [x] **T02: Child count badge, parent picker, subtask section** `est:55m`
  - Why: Closes the parent/child UX layer that S01's API was built for — hierarchy is invisible without badge, picker, and subtask list in the UI.
  - Files: `web/index.html`
  - Do: (1) **Badge:** In `createTaskCard()`, when `t.child_count > 0`, append a `<span class="child-count-badge">▸ N subtasks</span>` to the meta row. (2) **Modal HTML:** Add `<div id="modal-parent-row"><label>Parent<select id="modal-parent"></select></label></div>` inside `#modal-meta`. Add `<div id="modal-subtasks"><div id="modal-subtasks-title">Subtasks</div><div id="modal-subtasks-list"></div><button id="add-subtask-btn">+ Add Subtask</button></div>` below `#modal-meta`. Add `<div id="modal-parent-link"></div>` in `#modal-meta` to show parent title. (3) **`openModal()` extension:** Populate `#modal-parent` select with `<option value="">— No parent —</option>` followed by all tasks excluding: the current task itself, and tasks whose `parent_id === taskId` (direct children excluded to prevent A→B→A cycles). Set `select.dataset.original` to the task's current `parent_id` as a string (`""` if null). Set `select.value` to match. Populate `#modal-subtasks-list` with child tasks from `state.tasks` filtered by `t.parent_id === taskId` — each as a `<button class="subtask-link">` calling `openModal(child.id)` on click. Populate `#modal-parent-link`: if `task.parent_id` is set, find the parent in `state.tasks`; if found, show a clickable `<span>` with `"Parent: <title>"` that calls `scrollToParent(task.parent_id)`; if not found (archived/not loaded), show as non-interactive text. (4) **`saveModal()` extension:** Read `#modal-parent` select. Use change detection: if `select.value === select.dataset.original`, omit `parent_id` from PUT body. If `select.value === ""` and original was non-empty, send `parent_id: 0` (clear). If `select.value` is a number string, send `parent_id: parseInt(value, 10)`. (5) **Add Subtask:** Wire `#add-subtask-btn` click (one-time listener set in `openModal` via clone/replaceChild per D024): prompt for title using `window.prompt`; POST new task with `{title, status:'planning', parent_id: state.modalTaskId}`; on success call `loadTasks()` then `openModal(state.modalTaskId)` to refresh the open modal with the new child. (6) **`scrollToParent(parentId)`:** Find `div.task-card[data-id="${parentId}"]` in the DOM; if found, `scrollIntoView({behavior:'smooth', block:'center'})` and add class `task-card-highlight`; `setTimeout` 1500ms removes the class. If not found, no-op. (7) **CSS:** `.child-count-badge`, `#modal-parent-row`, `#modal-subtasks`, `.subtask-link`, `.task-card-highlight` (brief background flash via CSS transition or keyframe), `#modal-parent-link`.
  - Verify: `go test ./... -count=1 -race` passes. Browser UAT: badge shows on parent card; parent picker populates and excludes self/children; set parent → save → badge on parent card; clear parent → save → no badge; add subtask → appears in list; click subtask → child modal opens; click parent link → parent card highlighted. Scroll-to gracefully does nothing when parent archived and not visible.
  - Done when: badge on parent cards, parent picker reads/writes sentinel correctly, subtask list renders and links work, add-subtask creates pre-linked child, scroll+highlight works from parent link.

## Observability / Diagnostics

**Runtime signals:**
- Browser console: `loadTasks HTTP <status>` on fetch failure; `loadTasks error` on network error
- Browser console: `saveModal PUT failed <status>` / `saveModal error` on task update failures
- `state.showArchived` readable in browser devtools console at any time
- Archive PUT fires server-sent `task_updated` event — visible in Network tab → EventStream; SSE triggers `loadTasks()` re-fetch

**Inspection surfaces:**
- `GET /workspace/api/projects/<name>/tasks?include_archived=true` — raw JSON of all tasks including archived; compare with default (no param) to verify filter
- `state.tasks` in browser console shows current loaded task list; check `t.archived` field presence
- DOM: `document.querySelectorAll('.archived-card')` — count of visually-distinct archived cards currently rendered
- DOM: `document.getElementById('archive-toggle')` — check `textContent` to verify toggle state matches `state.showArchived`

**Failure visibility:**
- Archive PUT with non-`done` task: server returns 4xx (or 200 with no-op per nil-merge); card must not show button for non-done tasks
- SSE reconnect loop logged via `evtSource.onerror` → console silent but reconnects every 2s; network tab shows repeated `/events` requests
- If `archived-card` class missing: check `t.archived` value in `state.tasks` — backend must return field in every task response (S01 contract)

**Redaction:** No secrets in task data; all fields are developer-visible task metadata.

## Files Likely Touched

- `web/index.html`
