---
id: T03
parent: S03
milestone: M003
provides:
  - "web/src/components/KanbanBoard.tsx — renders 4 KanbanColumn instances filtered by status/showArchived"
  - "web/src/components/KanbanColumn.tsx — .kanban-col[data-status], .kanban-col-header, .col-count"
  - "web/src/components/TaskCard.tsx — .task-card[data-id], .task-card-title, .label-chip, .child-count-badge, .task-archive-btn, archived-card"
  - "web/src/components/App.tsx — updated with KanbanBoard + #modal-overlay stub wired to modalTask signal"
  - "web/src/state.ts — modalTask Signal<Task|null> added"
  - "All 8 S03 E2E tests pass green"
key_files:
  - web/src/components/KanbanBoard.tsx
  - web/src/components/KanbanColumn.tsx
  - web/src/components/TaskCard.tsx
  - web/src/components/App.tsx
  - web/src/state.ts
key_decisions:
  - "KanbanBoard owns archive filter logic (showArchived.value) rather than pushing it into KanbanColumn — cleaner separation"
  - "modalTask signal exported from state.ts (module-level) for cross-component access, consistent with other shared signals"
patterns_established:
  - "TaskCard receives onClick prop; modal opening handled by App via modalTask.value = t"
  - "handleArchive stops event propagation before calling updateTask + loadTasks to avoid triggering modal open"
observability_surfaces:
  - "modalTask signal: browser console — import('./state').then(m => console.log(m.modalTask.value))"
  - "Archive flow: PUT /workspace/api/projects/{project}/tasks/{id} — visible in Network tab; loadTasks re-fetch follows immediately"
duration: ~20m
verification_result: passed
completed_at: 2026-03-15
blocker_discovered: false
---

# T03: Kanban board, TaskCard, modal stub — E2E green

**Built KanbanBoard → KanbanColumn → TaskCard render tree + App modal stub; all 8 S03 E2E tests pass green in 3.8s.**

## What Happened

- Wrote `KanbanColumn.tsx`: wraps `<div class="kanban-col" data-status={status}>` with flex layout; hidden when no active project via inline style; renders header + col-count + TaskCard list.
- Wrote `TaskCard.tsx`: renders `.task-card[data-id]`, title, label chips with `labelTextColor()`, assignee/due-date badges, `.child-count-badge` (when `child_count > 0`), `.task-archive-btn` (done + non-archived only). Archive handler stops propagation, calls `updateTask` with `{title, description, status, archived:true}`, then `loadTasks()`. `archived-card` class added when `task.archived`.
- Wrote `KanbanBoard.tsx`: 4-column config array; filters `tasks.value` per status; respects `showArchived.value` to include/exclude archived tasks.
- Added `modalTask = signal<Task | null>(null)` to `state.ts`.
- Updated `App.tsx`: imports KanbanBoard, passes `openModal` as `onCardClick`; renders `#modal-overlay` (display flex/none driven by `modalTask.value`) with `#modal-title` (readOnly input), `#modal-save`, `#modal-close`.
- `loadTasks()` already used `showArchived.value` (T01 wired it); no change needed.

## Verification

```
npm run build         → exits 0, zero warnings, 18 modules
npx playwright test kanban-columns project-list project-switch
                      session-create-delete task-quick-create
                      archive-toggle subtask-badge task-modal-open
                    → 8 passed (3.8s)
```

All E2E selectors matched on first run — no fixups required.

## Diagnostics

- `modalTask` signal: `import('./state').then(m => console.log(m.modalTask.value))` in browser console
- Archive PUT: visible in DevTools Network as `PUT /workspace/api/projects/workspace/tasks/{id}`; followed by GET tasks reload
- Column visibility: `document.querySelectorAll('.kanban-col[data-status]').length` → 4 when project active
- Playwright HTML report: `web/playwright-report/index.html` — screenshots at failure point if tests re-run with failures

## Deviations

none

## Known Issues

none

## Files Created/Modified

- `web/src/components/TaskCard.tsx` — new; task card with labels, badges, archive button
- `web/src/components/KanbanColumn.tsx` — new; single column with header + task list
- `web/src/components/KanbanBoard.tsx` — new; 4-column board filtered by status/showArchived
- `web/src/components/App.tsx` — updated; wired KanbanBoard + #modal-overlay stub
- `web/src/state.ts` — updated; added `modalTask` signal export
