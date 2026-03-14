---
estimated_steps: 7
estimated_files: 1
---

# T02: Child count badge, parent picker, subtask section

**Slice:** S03 — Parent/Child Task UI
**Milestone:** M002

## Description

Closes the parent/child UX layer. S01's API already sends `parent_id`, `child_count`, and the GET/PUT parent sentinel logic. This task wires all of it into the visible UI: a badge on cards, a parent picker in the modal meta row, a subtask list in the modal, an "Add Subtask" button, and a scroll-to/highlight affordance when clicking the parent link. All changes are in `web/index.html`.

## Steps

1. **Child count badge in `createTaskCard(t)`:** After the meta row is populated (labels/assignee/due), when `t.child_count > 0`, append `<span class="child-count-badge">▸ {t.child_count} subtask{t.child_count !== 1 ? 's' : ''}</span>` to `meta`. Add CSS: `.child-count-badge { font-size:10px; color:#aaa; background:#2a2a3a; border-radius:3px; padding:1px 5px; }`.

2. **Modal HTML additions:** In `#modal-meta`, add `<label id="modal-parent-row">Parent<select id="modal-parent"><option value="">— No parent —</option></select></label>`. Add `<div id="modal-parent-link"></div>` to show the parent title. Below `#modal-meta`, add `<div id="modal-subtasks"><div class="modal-section-title">Subtasks</div><div id="modal-subtasks-list"></div><button id="add-subtask-btn">+ Add Subtask</button></div>`.

3. **`openModal()` — parent picker population:** After existing field population, populate `#modal-parent`: clear to just `<option value="">— No parent —</option>`, then append one `<option>` per task in `state.tasks` excluding: the task being opened (self-reference guard), and any task whose `parent_id === taskId` (direct-child guard to prevent A→B→A cycles). Set `select.dataset.original` to `task.parent_id ? String(task.parent_id) : ""`. Set `select.value` to match. Populate `#modal-parent-link`: if `task.parent_id` is set, find the parent in `state.tasks`; if found, set `innerHTML` to a clickable `<span class="parent-link">Parent: <u>${escapeHtml(parent.title)}</u></span>` with `onclick="scrollToParent(${task.parent_id})"` and `style="cursor:pointer;color:#5a9;font-size:11px;"`; if not found (archived and not loaded), set to `<span style="color:#666;font-size:11px;">Parent: (archived or not loaded)</span>`; if no parent, clear `#modal-parent-link`.

4. **`openModal()` — subtask list:** Populate `#modal-subtasks-list`: filter `state.tasks` where `t.parent_id === taskId` → for each, create a `<button class="subtask-link">` with `textContent = child.title` and `onclick="openModal(${child.id})"`. Prepend status badge. If no children, show `<span style="color:#666;font-size:11px;">No subtasks</span>`. Wire `#add-subtask-btn` click listener using clone/replaceChild (per D024) — on click: prompt for title via `const title = prompt('Subtask title:'); if (!title) return;`; POST to `/workspace/api/projects/{name}/tasks` with `{title, status:'planning', parent_id: state.modalTaskId}`; on success, call `loadTasks().then(() => openModal(state.modalTaskId))` to refresh the modal with the new child.

5. **`saveModal()` extension — parent_id sentinel:** After reading existing fields, read `const parentSel = document.getElementById('modal-parent')`. Apply change detection: `const origParent = parentSel.dataset.original; const newParent = parentSel.value;`. Build `body` object as before; if `newParent !== origParent`, add `parent_id` to body: `newParent === '' ? 0 : parseInt(newParent, 10)`. This correctly sends: nothing (omit) when unchanged, `0` to clear, or `N` to set.

6. **`scrollToParent(parentId)` function:** `function scrollToParent(parentId) { const card = document.querySelector(\`.task-card[data-id="${parentId}"]\`); if (!card) return; card.scrollIntoView({behavior:'smooth', block:'center'}); card.classList.add('task-card-highlight'); setTimeout(() => card.classList.remove('task-card-highlight'), 1500); }`.

7. **CSS additions:** `.task-card-highlight { animation: card-flash 1.5s ease-out forwards; } @keyframes card-flash { 0% { box-shadow: 0 0 0 2px #5a9; } 100% { box-shadow: none; } }`. `.subtask-link { display:block; width:100%; text-align:left; background:none; border:none; color:#ccc; cursor:pointer; padding:3px 6px; border-radius:3px; font-size:12px; } .subtask-link:hover { background:#2a2a3a; }`. `#modal-subtasks { padding:8px 0; }`. `.modal-section-title { font-size:11px; color:#666; text-transform:uppercase; letter-spacing:0.5px; margin-bottom:4px; }`.

## Must-Haves

- [ ] Child count badge appears on cards where `t.child_count > 0`; absent when 0
- [ ] `#modal-parent` select populated in `openModal()` excluding self and direct children
- [ ] `select.dataset.original` set to task's current parent_id string during `openModal()`
- [ ] `saveModal()` sends `parent_id: 0` to clear, `parent_id: N` to set, omits when unchanged
- [ ] Subtask list in modal shows child tasks from `state.tasks`; each is clickable and opens child modal
- [ ] "Add Subtask" button creates a child task via POST with `parent_id` set, then refreshes modal
- [ ] D024 listener dedup: `#add-subtask-btn` wired via `cloneNode/replaceChild` or equivalent in `openModal()`
- [ ] `scrollToParent()` scrolls to and highlights the parent card; no-op when card not in DOM
- [ ] Parent link in modal shows parent title; non-interactive when parent is not in `state.tasks`
- [ ] `go test ./... -count=1 -race` passes — no regressions

## Verification

- `go test ./... -count=1 -race` — 0 failures
- `go build ./...` exits 0
- Browser UAT:
  - Create task A, open modal for A, set parent = task B, save → badge `"▸ 1 subtask"` appears on task B's card
  - Open task A modal → "Parent: B-title" link visible; click → task B card scrolls into view and flashes highlight border
  - Open task B modal → subtasks section lists task A; click → task A modal opens
  - Click "Add Subtask" in task B modal → prompt for title → after submit, subtask appears in list, task B card shows `"▸ 2 subtasks"`
  - Clear parent picker on task A → save → badge on task B decrements (after `loadTasks`)
  - Parent picker excludes task A itself and task A's own children

## Inputs

- `web/index.html` — post-T01 state (with `showArchived`, archive toggle, archive button)
- S01-SUMMARY.md: `child_count` is always in GET task list response; `PUT /tasks/{id}` parent_id sentinel: nil=no-change, 0=clear, N=set
- D023: card DOM built via `createElement`, no innerHTML — badge must use `createElement` or `document.createElement('span')` pattern
- D024: modal textarea cloned to dedup listeners — apply same pattern to `#add-subtask-btn`
- D025: UpdateTask parentID sentinel — three-branch Go switch; UI must send exactly `0` to clear (not `null`)
- Research constraint: self-reference guard (exclude task itself) and direct-child guard (exclude tasks with parent_id === current) in parent picker

## Observability Impact

**Runtime signals added by this task:**
- Browser console: `add-subtask POST failed <status>` — when the POST to create a subtask returns non-2xx
- Browser console: `add-subtask error <err>` — when the POST throws a network error
- `state.tasks` in devtools console: each task exposes `parent_id` and `child_count` fields; verify hierarchy by inspecting these

**Inspection surfaces:**
- DOM: `document.querySelectorAll('.child-count-badge')` — count of cards currently showing a badge; each textContent is `"▸ N subtask(s)"`
- DOM: `document.getElementById('modal-parent').value` and `.dataset.original` — current/original parent selection in open modal; equality means no sentinel will be sent on save
- DOM: `document.getElementById('modal-subtasks-list').children.length` — number of subtask entries rendered in open modal
- `state.tasks.filter(t => t.parent_id)` — all tasks that have a parent set; `t.child_count` on parent tasks shows server-computed count
- Network tab: on "Add Subtask" submit, a POST to `/workspace/api/projects/<name>/tasks` should appear with `parent_id` in the body; on save after changing parent, PUT body should contain `parent_id: 0` (clear) or `parent_id: N` (set)

**Failure visibility:**
- If badge absent on a known parent: check `state.tasks.find(t => t.id === N).child_count` — if 0 or missing, server didn't return the field; if > 0, check `createTaskCard` DOM path
- If parent picker shows wrong options (includes self or children): check `openModal()` filter guards — `t.id === taskId` and `t.parent_id === taskId`
- If `saveModal()` sends wrong sentinel: open modal, change picker, check Network tab PUT body for `parent_id` field; `0` = clear, integer = set, absent = unchanged
- If scroll-to-parent no-ops: the parent card may be archived/hidden — verify with `document.querySelector('.task-card[data-id="${parentId}"]')` in console

## Expected Output

- `web/index.html` — modified with: child count badge in `createTaskCard()`, modal HTML additions (`#modal-parent-row`, `#modal-subtasks`, `#modal-parent-link`), `openModal()` extended with picker/subtask/parent-link population, `saveModal()` extended with parent_id sentinel logic, `scrollToParent()` function, new CSS rules for badge/subtask/highlight
