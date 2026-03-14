---
estimated_steps: 12
estimated_files: 1
---

# T02: Kanban board rendering and dual-mode drag-and-drop

**Slice:** S04 — Frontend v2
**Milestone:** M001

## Description

Implements the full kanban board: task rendering bucketed by status, quick-create form, and both drag modes. Within-column drag fires `PATCH /position` with correct `before_id`/`after_id`; cross-column drag fires `PUT /tasks/:id` for status change without a position PATCH. This is the highest-complexity mechanical work in S04 — the drag coordinate math and the before_id/after_id computation from DOM order are the two places where bugs hide.

## Steps

1. Implement `loadTasks()` for real: fetch `GET /workspace/api/projects/{name}/tasks`. On success: `state.tasks = data`. Call `renderBoard()`. On error: log, don't crash.

2. Implement `renderBoard()`: For each of the 4 status values (`planning`, `in_progress`, `testing`, `done`), filter `state.tasks` where `t.status === status`, sort ascending by `t.position`. Get the `.kanban-cards` container for that column. Clear it. Render each task card as a DOM element (not innerHTML string for the card itself — build elements programmatically to avoid event listener rebind issues). Each card: `div.task-card` with `draggable="true"`, `data-id={t.id}`, `data-status={t.status}`, `data-position={t.position}`. Contents: title div, description div (2-line clamp), label chips (colored `span` per label using `t.labels`), assignee badge (initials or login from `t.assignee`), due date badge if `t.due_date` set. Two action buttons: "Send" (disabled if `!state.currentSession`) and "Delete". Update column header task count badge.

3. Implement quick-create form in `#board-header`: title input + status select (4 options) + "Add" button. `onsubmit`: POST `{title, status}` to `/workspace/api/projects/{name}/tasks`, on 201 call `loadTasks()`.

4. Set up drag state vars at module scope: `let dragId = null; let dragSourceStatus = null; let dropTargetId = null; let dropHalf = null;`

5. Attach drag event listeners to cards in `renderBoard()` after creating each card element:
   - `dragstart`: `dragId = t.id.toString(); dragSourceStatus = t.status; card.classList.add('dragging');`
   - `dragend`: `card.classList.remove('dragging'); clearDragIndicators();`

6. Attach `dragover` on each `.task-card` (within-column indicator logic):
   ```js
   card.addEventListener('dragover', (e) => {
     e.preventDefault();
     const rect = card.getBoundingClientRect();
     const half = e.clientY < rect.top + rect.height / 2 ? 'above' : 'below';
     clearDragIndicators();
     card.classList.add(half === 'above' ? 'drag-above' : 'drag-below');
     dropTargetId = card.dataset.id;
     dropHalf = half;
   });
   ```
   `clearDragIndicators()` removes `drag-above`/`drag-below` from all cards.

7. Attach `drop` on each `.task-card` (within-column reorder):
   ```js
   card.addEventListener('drop', (e) => {
     e.preventDefault();
     e.stopPropagation(); // prevent column drop handler firing
     const targetColStatus = card.dataset.status;
     if (dragSourceStatus !== targetColStatus) return; // cross-column handled by column handler
     // compute before_id / after_id from sorted DOM cards in this column
     const colCards = Array.from(card.closest('.kanban-cards').querySelectorAll('.task-card'));
     const targetIdx = colCards.indexOf(card);
     let before_id = null, after_id = null;
     if (dropHalf === 'above') {
       // insert before card: before = card before target, after = target
       before_id = targetIdx > 0 ? parseInt(colCards[targetIdx - 1].dataset.id) : null;
       after_id = parseInt(card.dataset.id);
     } else {
       // insert after card: before = target, after = card after target
       before_id = parseInt(card.dataset.id);
       after_id = targetIdx < colCards.length - 1 ? parseInt(colCards[targetIdx + 1].dataset.id) : null;
     }
     clearDragIndicators();
     fetch(`/workspace/api/projects/${encodeURIComponent(state.activeProject)}/tasks/${dragId}/position`, {
       method: 'PATCH', headers: {'Content-Type':'application/json'},
       body: JSON.stringify({before_id, after_id})
     }).then(r => { if (r.ok) loadTasks(); });
   });
   ```

8. Attach `dragover` on each `.kanban-col` container (cross-column indicator):
   - `e.preventDefault()` (required for drop to fire)
   - Add `.drag-over` class to column div; target column identified by `data-status`

9. Attach `dragleave` on each `.kanban-col`: remove `.drag-over`.

10. Attach `drop` on each `.kanban-col` container (cross-column status change):
    ```js
    col.addEventListener('drop', (e) => {
      e.preventDefault();
      col.classList.remove('drag-over');
      const targetStatus = col.dataset.status;
      if (dragSourceStatus === targetStatus) return; // within-column handled by card handler
      fetch(`/workspace/api/projects/${encodeURIComponent(state.activeProject)}/tasks/${dragId}`, {
        method: 'PUT', headers: {'Content-Type':'application/json'},
        body: JSON.stringify({status: targetStatus})
      }).then(r => { if (r.ok) loadTasks(); });
    });
    ```

11. Add CSS for drag indicators: `.drag-above { border-top: 2px solid #5a9; }`, `.drag-below { border-bottom: 2px solid #5a9; }`, `.drag-over { outline: 2px dashed #5a9; outline-offset: -2px; }`, `.task-card.dragging { opacity: 0.4; cursor: grabbing; }`.

12. Wire card action buttons: "Delete" button calls `deleteTask(id)` — DELETE, call `loadTasks()`. "Send" button calls `sendTask(id)` — POST `/tasks/:id/send` with `{session: state.currentSession}`. Card div click (not on buttons) calls `openModal(id)` stub (T03 will implement, for now just `console.log('open modal', id)`).

## Must-Haves

- [ ] Board renders all tasks bucketed by status, sorted by position ascending
- [ ] Column card count badge updates correctly
- [ ] Label color chips visible on cards
- [ ] Assignee badge visible on cards when assigned
- [ ] Quick-create fires POST and reloads board
- [ ] Within-column `dragover` shows `drag-above`/`drag-below` indicator on correct card half
- [ ] Within-column `drop` fires PATCH with correct `before_id`/`after_id` — NOT null/null unless appending to end
- [ ] Cross-column `drop` fires PUT with new status, does NOT fire PATCH
- [ ] `e.stopPropagation()` on card drop prevents double-firing with column handler
- [ ] Delete and Send buttons work

## Verification

- Board renders existing tasks in correct columns on page load
- Drag card within a column: Network tab shows `PATCH .../position` (not PUT) with `{"before_id":X,"after_id":Y}` where at least one is non-null (unless dragging to end)
- Drag card to different column: Network tab shows `PUT .../tasks/:id` with `{"status":"new_status"}` and NO PATCH request
- Insertion line appears above card when dragging to upper half, below when lower half
- Column outline appears when dragging over a column
- `go build ./...` still exits 0
- No JS console errors on drag operations

## Observability Impact

- Signals added/changed: drag operations produce PATCH or PUT in Network tab (never both for the same drag); 204 = success, non-2xx = bug
- How a future agent inspects this: Network tab filter "patch" or "put" during drag; inspect `before_id`/`after_id` values against current card DOM order
- Failure state exposed: if PATCH fires with `{before_id:null,after_id:null}` on a non-end-of-column drop, the `colCards.indexOf(card)` lookup is broken

## Inputs

- `web/index.html` from T01 — state object, `slug()`, `escapeHtml()`, `loadTasks()`/`renderBoard()` stubs to replace
- `internal/server/server.go` `buildTaskJSON` shape — `{id, status, position, assignee: {id,login,name}|null, labels: [{id,name,color}]}`
- S04-RESEARCH.md drag-and-drop architecture section — `e.clientY` vs `e.offsetY`, `before_id`/`after_id` computation rules, `e.stopPropagation()` guard

## Expected Output

- `web/index.html` — board renders and all drag-and-drop mechanics work; PATCH fires for within-column reorder, PUT fires for cross-column status change
