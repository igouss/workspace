---
estimated_steps: 7
estimated_files: 5
---

# T02: SSE hook and drag-drop hook

**Slice:** S04 — Modals, SSE, Drag-Drop, Terminal
**Milestone:** M003

## Description

Implement two hooks that wire live state and interactivity into the existing component tree.

**`useSSE`:** Opens an `EventSource` for the active project's events endpoint. Dispatches `task_created` and `task_updated` events to `loadTasks()`, `task_deleted` to remove from tasks signal directly, `label_created` to `loadLabels()`. The hook must close the old connection before opening a new one when `activeProject.value` changes — stale listeners cause ghost updates from the wrong project (a silent bug). The 2s reconnect timer on error must be cancelled (`clearTimeout`) in the cleanup function so it doesn't fire after project switch.

**`useDragDrop`:** Implements native HTML5 drag-and-drop using module-level `let` variables for drag state. This is critical: the E2E tests use `page.dispatchEvent('.task-card[data-id="N"]', 'dragstart')` and then `page.dispatchEvent('.kanban-col[data-status="in_progress"]', 'drop')` — these are different DOM elements, and the drag state must survive across them. Module-level `let` vars (not component state, not window properties) are the only correct approach (D047).

Key correctness constraints:
- `dragstart` on TaskCard: set `dragId`, `dragSourceStatus` module vars; add `dragging` CSS class
- `dragover` on TaskCard: `e.preventDefault()` (required for `drop` to fire); compute `dropHalf` from `e.clientY` vs card midpoint; set `drag-above`/`drag-below` CSS class
- `dragover` on KanbanColumn: `e.preventDefault()`; add `drag-over` CSS class
- `drop` on TaskCard: `e.stopPropagation()` FIRST (D022 — prevents col.drop from also firing); then either PATCH `/position` (same column, midpoint before_id/after_id) or PATCH `/status` (cross-column); then `loadTasks()`
- `drop` on KanbanColumn: only reaches here for empty-column drops (stopPropagation in card.drop prevents this for card-on-card); same-status guard: if `dragSourceStatus === col.status` return early; otherwise PATCH `/status`
- Midpoint reorder logic: get all `.task-card` siblings in the parent `.kanban-col` (not `.kanban-cards` — S03 doesn't use that wrapper; use `card.closest('.kanban-col').querySelectorAll('.task-card')`); find drop position; `before_id` = id of card before drop position (or null), `after_id` = id of card after (or null)

The hook exports two functions: `getCardDragProps(task)` and `getColumnDragProps(status)` that return the event handler objects to spread onto TaskCard and KanbanColumn respectively.

## Steps

1. **Create `web/src/hooks/useSSE.ts`**: module exports a single `useSSE()` function (called once in `App.tsx`). Inside: `useEffect(() => { ... }, [activeProject.value])` pattern — reads `activeProject.value` to get the project name; if null, returns cleanup no-op. Opens `new EventSource('/workspace/api/projects/{name}/events')`. Registers handlers: `onmessage`/`addEventListener` for `task_created` → `loadTasks()`, `task_updated` → `loadTasks()`, `task_deleted` → filter tasks signal, `label_created` → `loadLabels()`. `onerror`: close the source, `const t = setTimeout(() => reconnect(), 2000)` — store timer id. Cleanup function: `evtSource.close(); clearTimeout(timerId)`. The reconnect must not fire after project switch.

2. **Wire `useSSE` in `App.tsx`**: import `useSSE` from `'../hooks/useSSE'`; call `useSSE()` inside the `App` function body (alongside the existing `useEffect` for `loadProjects`). No props needed — hook reads `activeProject` signal directly.

3. **Create `web/src/hooks/useDragDrop.ts`**: module-level `let` vars at top of file (outside any function):
   ```ts
   let dragId: number | null = null;
   let dragSourceStatus: string | null = null;
   let dropTargetId: number | null = null;
   let dropHalf: 'above' | 'below' = 'above';
   ```
   Export `getCardDragProps(task: Task, project: string)` returning `{ draggable: true, 'data-status': task.status, onDragStart, onDragOver, onDragLeave, onDrop }` handler object.
   Export `getColumnDragProps(status: string, project: string)` returning `{ onDragOver, onDragLeave, onDrop }` handler object.

4. **Implement card drag handlers** in `useDragDrop.ts`:
   - `onDragStart(e)`: set `dragId = task.id`, `dragSourceStatus = task.status`; add `dragging` class to target
   - `onDragOver(e)`: `e.preventDefault()`; compute `dropHalf` from `e.clientY` vs `el.getBoundingClientRect().top + el.offsetHeight/2`; toggle `drag-above`/`drag-below` on target; set `dropTargetId = task.id`
   - `onDragLeave(e)`: remove `drag-above`/`drag-below` from target
   - `onDrop(e)`: `e.stopPropagation()` (D022 — critical); remove CSS classes from target; if `dragId === null` return; if `dragSourceStatus !== task.status` → PATCH `/status` via `fetch`; else → compute position via midpoint logic, call `repositionTask(project, dragId, beforeId, afterId)`; call `loadTasks()`; reset module vars

5. **Implement column drag handlers** in `useDragDrop.ts`:
   - `onDragOver(e)`: `e.preventDefault()`; add `drag-over` class to column
   - `onDragLeave(e)`: remove `drag-over` class
   - `onDrop(e)`: if `dragId === null` return; if `dragSourceStatus === status` return early (same-column, card.drop handles it); PATCH `/status` to `status`; `loadTasks()`; reset module vars

6. **Update `TaskCard.tsx`**: spread `getCardDragProps(task, project)` onto the card div. Import `useDragDrop` from `'../hooks/useDragDrop'`. The existing `onClick` handler and archive button `stopPropagation` must not be disturbed.

7. **Update `KanbanColumn.tsx`**: spread `getColumnDragProps(status, project)` onto the `.kanban-col` div. Import `getColumnDragProps` from `'../hooks/useDragDrop'`.

   Then run: `npm run build` (exits 0) + `npx playwright test sse-propagation.spec.ts task-drag-cross-column.spec.ts task-drag-reorder.spec.ts` (3 passed).

## Must-Haves

- [ ] `useSSE` opens EventSource and calls `loadTasks()` on `task_created`/`task_updated`
- [ ] `useSSE` closes old EventSource before opening new one on project change
- [ ] `clearTimeout` called in cleanup — reconnect timer cancelled on project switch
- [ ] Module-level `let` vars in `useDragDrop.ts` (NOT component state or `window` properties)
- [ ] `dragstart` sets `dragId` and `dragSourceStatus` module vars
- [ ] `dragover` calls `e.preventDefault()` on both card and column
- [ ] `drop` on card calls `e.stopPropagation()` before any other logic (D022)
- [ ] Cross-column drop → PATCH `/status`; same-column drop → PATCH `/position`
- [ ] Column `drop` only fires for empty-column (same-status guard + card.drop stopPropagation)
- [ ] `TaskCard` has `draggable={true}` and `data-status={task.status}` in rendered HTML
- [ ] `npm run build` exits 0, zero warnings
- [ ] `sse-propagation.spec.ts`, `task-drag-cross-column.spec.ts`, `task-drag-reorder.spec.ts` all pass

## Verification

```bash
cd web && npm run build
# exits 0

npx playwright test sse-propagation.spec.ts task-drag-cross-column.spec.ts task-drag-reorder.spec.ts --reporter=line
# 3 passed

# Cross-column drag sanity check in browser:
# page.dispatchEvent('.task-card[data-id="N"]', 'dragstart')
# page.dispatchEvent('.kanban-col[data-status="in_progress"]', 'drop')
# → network tab shows PATCH /tasks/N/status
```

## Observability Impact

- SSE stream observable: `curl -N http://localhost:7690/workspace/api/projects/workspace/events` — create a task in another terminal and observe `data:` lines arriving
- Failure state: if stopPropagation is missing → two PATCH requests fire for cross-column drag (visible in DevTools Network); if module vars not used → dispatchEvent tests pass 0 PATCH (dragId is null)

## Inputs

- `web/src/state.ts` — `activeProject`, `tasks`, `labels` signals; `loadTasks()`, `loadLabels()`
- `web/src/api.ts` — `repositionTask()`, `updateTask()` (for status change)
- `web/src/components/TaskCard.tsx` — existing card props interface
- `web/src/components/KanbanColumn.tsx` — existing column props interface
- `web/src/components/App.tsx` — location to call `useSSE()`
- Monolith reference: `e39df8e:web/index.html` lines 1081–1144 (SSE), 1358–1495 (drag)
- D022 (stopPropagation), D047 (dispatchEvent pattern), D049 (within-column waitForFunction)

## Expected Output

- `web/src/hooks/useSSE.ts` — new; SSE hook with project-switch cleanup and 2s reconnect
- `web/src/hooks/useDragDrop.ts` — new; module-level drag state; card + column handler factories
- `web/src/components/App.tsx` — updated; `useSSE()` called
- `web/src/components/TaskCard.tsx` — updated; `draggable`, `data-status`, drag event handlers
- `web/src/components/KanbanColumn.tsx` — updated; col drag event handlers
