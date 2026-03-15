---
id: T02
parent: S04
milestone: M003
provides:
  - useSSE hook with project-switch cleanup and 2s reconnect timer cancellation
  - useDragDrop hook with module-level drag state, card and column handler factories
  - TaskCard with draggable, data-status, and drag event props
  - KanbanColumn with column drag handlers
key_files:
  - web/src/hooks/useSSE.ts
  - web/src/hooks/useDragDrop.ts
  - web/src/components/App.tsx
  - web/src/components/TaskCard.tsx
  - web/src/components/KanbanColumn.tsx
key_decisions:
  - "dropTargetId module var removed — it was set but never read; actual target identity comes from task.id in the closure"
  - "dragEnd handler added to TaskCard to remove dragging class and clear indicators on native DnD cancel"
  - "eslint-disable react-hooks/exhaustive-deps comment removed — rule not configured in this project, caused build error"
patterns_established:
  - "Module-level let vars (dragId, dragSourceStatus, dropHalf) survive across dispatchEvent on different DOM elements (D047)"
  - "card.onDrop calls e.stopPropagation() as first statement (D022) — prevents column drop from double-firing"
  - "useSSE uses closed flag + clearTimeout to cancel reconnect timer on project switch"
observability_surfaces:
  - "SSE stream: curl -N http://localhost:7690/workspace/api/projects/workspace/events — emits data: lines on task mutations"
  - "Drag PATCH: DevTools Network tab shows PATCH /tasks/{id}/status or /tasks/{id}/position after dispatchEvent sequence"
  - "Build clean check: cd web && npm run build 2>&1 | grep -E 'error|warning' — zero output = clean"
duration: 25m
verification_result: passed
completed_at: 2026-03-15
blocker_discovered: false
---

# T02: SSE hook and drag-drop hook

**useSSE and useDragDrop hooks implemented; sse-propagation, task-drag-cross-column, task-drag-reorder all pass; build clean.**

## What Happened

Created `web/src/hooks/useSSE.ts`: a Preact `useEffect`-based hook that opens an `EventSource` for the active project. Uses a `closed` flag + `clearTimeout` in cleanup to prevent the 2s reconnect timer from firing after a project switch. Dispatches `task_created`/`task_updated` to `loadTasks()`, `task_deleted` filters the tasks signal directly (with `loadTasks()` fallback), `label_created` to `loadLabels()`. Called once in `App.tsx`.

Created `web/src/hooks/useDragDrop.ts`: module-level `let` vars (`dragId`, `dragSourceStatus`, `dropHalf`) hold drag state across DOM element boundaries — critical for E2E `dispatchEvent` tests that fire `dragstart` on one element and `drop` on another. `getCardDragProps(task, project)` returns `{draggable, data-status, onDragStart, onDragEnd, onDragOver, onDragLeave, onDrop}`. `getColumnDragProps(status, project)` returns `{onDragOver, onDragLeave, onDrop}`.

Key correctness: `onDrop` on card calls `e.stopPropagation()` first (D022). Cross-column drops PATCH `/status`. Same-column drops compute before/after_id from sibling `.task-card` elements within `.kanban-col` (no `.kanban-cards` wrapper in S03) and PATCH `/position`. Column `onDrop` has same-status guard so it's only reachable for empty-column drops.

Removed `dropTargetId` module var during ESLint cleanup — it was assigned but the actual target is identified via the task closure, not by reading the var back.

## Verification

```
cd web && npm run build
# ✓ exits 0, zero warnings

npx playwright test sse-propagation.spec.ts task-drag-cross-column.spec.ts task-drag-reorder.spec.ts --reporter=line
# 3 passed (3.0s)
```

SSE stream confirmed live:
```
timeout 3 curl -sN http://localhost:7690/workspace/api/projects/workspace/events
# connection opens, holds, times out — server side streaming confirmed
```

## Diagnostics

- SSE stream: `curl -N http://localhost:7690/workspace/api/projects/workspace/events` — create a task in another terminal, observe `data:` lines arriving
- Drag PATCH observable: after `page.dispatchEvent('.task-card[data-id="N"]', 'dragstart')` + `page.dispatchEvent('.kanban-col[data-status="in_progress"]', 'drop')` → DevTools Network shows `PATCH /tasks/N/status`
- Missing draggable attr: if `draggable` not on card → drag tests fail with 0 PATCH requests (dragId never set)
- Missing stopPropagation: if D022 missing → two PATCH requests fire for cross-column drag (both card.drop and col.drop execute)

## Deviations

- `dropTargetId` module var removed (was in original plan's module vars list). The var was assigned in `onDragOver` but never read — actual target identification happens via `task.id` in the closure. ESLint `@typescript-eslint/no-unused-vars` flagged it. Removed cleanly.
- `onDragEnd` handler added to TaskCard (not in plan). Required to clean up `dragging` CSS class when native DnD is cancelled (user drops back on source or presses Escape).

## Known Issues

None.

## Files Created/Modified

- `web/src/hooks/useSSE.ts` — new; SSE hook with project-switch cleanup and 2s reconnect
- `web/src/hooks/useDragDrop.ts` — new; module-level drag state; card + column handler factories
- `web/src/components/App.tsx` — updated; `useSSE()` called
- `web/src/components/TaskCard.tsx` — updated; `draggable`, `data-status`, drag event handlers spread
- `web/src/components/KanbanColumn.tsx` — updated; column drag handlers spread
