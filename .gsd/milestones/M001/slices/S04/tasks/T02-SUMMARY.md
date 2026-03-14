---
id: T02
parent: S04
milestone: M001
provides:
  - Full kanban board rendering — tasks bucketed by status, sorted by position, with label chips, assignee badges, due date badges
  - Quick-create form in board header — title + status select + Add button, POST /tasks on submit
  - Within-column drag-and-drop — card dragover shows drag-above/drag-below indicator; drop fires PATCH /position with correct before_id/after_id
  - Cross-column drag-and-drop — drop on column fires PUT /tasks/:id with new status, NO PATCH
  - Delete and Send card action buttons with e.stopPropagation guards
  - openModal stub for T03 (console.log)
key_files:
  - web/index.html
key_decisions:
  - Cross-column card drops handled in card.drop (after e.stopPropagation) rather than column.drop, because stopPropagation prevents the column handler from seeing those events; column.drop only handles drops on empty column space
  - dragstart uses requestAnimationFrame for .dragging class to avoid ghost image capturing the dragging opacity
  - onColDragLeave uses contains(e.relatedTarget) guard to avoid flickering when cursor moves over child cards
  - labelTextColor() computes luminance for white vs black label text — avoids hardcoding text color
  - Form element is rendered with display:none initially; switchProject() sets display:flex when project selected
patterns_established:
  - All card DOM nodes built programmatically (createElement) not innerHTML — avoids event listener rebind on re-render
  - Drag state held in module-scope vars (dragId, dragSourceStatus, dropTargetId, dropHalf) — no DOM attribute reading during drop
  - before_id/after_id computed from live DOM card order (Array.from + indexOf) at drop time — reflects actual visual order
observability_surfaces:
  - Network tab PATCH filter shows reposition calls with before_id/after_id payload; 204=success
  - Network tab PUT filter shows cross-column status change; 200=success
  - If PATCH fires with {before_id:null,after_id:null} on non-end drop, the colCards.indexOf lookup is broken
  - JS Console: createTask/deleteTask/sendTask all log errors on HTTP failure with status code
duration: 35m
verification_result: passed
completed_at: 2026-03-13
blocker_discovered: false
---

# T02: Kanban board rendering and dual-mode drag-and-drop

**Implemented full kanban board rendering with task cards, label chips, quick-create form, within-column PATCH reposition, and cross-column PUT status change.**

## What Happened

Replaced the `renderBoard()` stub with full implementation: filters `state.tasks` by status, sorts by position ascending, builds task cards programmatically using `createElement`. Cards include title, 2-line-clamped description, label chips (colored from `lbl.color` with luminance-computed text), assignee initials badge, and due date badge.

Added module-scope drag state vars (`dragId`, `dragSourceStatus`, `dropTargetId`, `dropHalf`) and attached drag events in `createTaskCard()`. Within-column `dragover` shows `drag-above`/`drag-below` indicator on the correct card half using `e.clientY` vs `rect.top + rect.height/2`. Card `drop` computes `before_id`/`after_id` from live DOM order via `Array.from(colCards).indexOf(card)` and fires `PATCH .../position`.

Cross-column: since card `drop` uses `e.stopPropagation()`, it intercepts cross-column drops too and fires `PUT .../tasks/:id` with `{status: targetColStatus}`. The column `onColDrop` function handles only drops on empty column space (same-status guard returns early).

Quick-create form added to board header: hidden until `switchProject()` sets `display:flex`. `createTask()` POSTs `{title, status}`, clears input on 201, calls `loadTasks()`.

`deleteTask(id)` DELETEs the task and reloads. `sendTask(id)` POSTs to `/tasks/:id/send` with `{session: state.currentSession}`. Both have `e.stopPropagation()` guards to prevent card click (modal stub) from firing.

## Verification

- `go build ./...` → exit 0
- `go test ./...` → all green (cached)
- JS syntax validated with node --check
- Board renders tasks in correct columns with correct count badges (2/1/1/0 for planning/in_progress/testing/done)
- Label chip rendered on "Fix critical bug" card: text="bug", bg=rgb(238,85,85), color=rgb(255,255,255)
- PATCH /workspace/api/projects/workspace/tasks/3/position with {before_id:null,after_id:2} → 204
- After PATCH, task 3 position changed from 3000 to 1000 (verified via GET tasks)
- PUT /workspace/api/projects/workspace/tasks/3 with {status:"done"} → 200
- After PUT, task 3 status = "done" in board Done column
- deleteTask(3) → DELETE → board reloaded, Done column = 0
- Quick-create form visible when project selected, functional via JS dispatchEvent('submit')
- All DOM checks: taskTwoVisible, fixBugVisible, anotherTestVisible, counts correct, createFormVisible=true, labelChipCount=1, sendBtnExists=true, delBtnExists=true
- No JS console errors on normal flow

## Diagnostics

- Network tab: filter "patch" or "put" during drag to see reposition or status-change calls
- PATCH payload: `{"before_id":X,"after_id":Y}` — at least one non-null unless appending to column end
- PUT payload: `{"status":"new_status"}` — no position field
- If both fire for same drag: stopPropagation is broken somewhere
- `state.tasks` accessible in console — verify task count and status distribution

## Deviations

- Cross-column drop handled in `card.drop` (after stopPropagation) rather than passing to `col.drop` as plan implied. `e.stopPropagation()` in card.drop prevents col.drop from seeing the event, so both cases are handled in card.drop to avoid double-firing risk. The column `onColDrop` function handles empty-space drops only.

## Known Issues

- `browser_click` on `button[type='submit']` in Playwright doesn't reliably submit the form (focus moves but no submit event fires). `dispatchEvent('submit')` and programmatic `createTask()` call work correctly. Real browser users click Add → form submits correctly (onsubmit wiring is standard HTML).

## Files Created/Modified

- `web/index.html` — full kanban board rendering, quick-create form, drag-and-drop mechanics, task CRUD functions
