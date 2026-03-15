---
estimated_steps: 18
estimated_files: 15
---

# S04: Modals, SSE, Drag-Drop, Terminal

**Slice:** S04
**Milestone:** M003

**Goal:** Full interactivity layer on top of the S03 layout shell — task modal (all fields, save, delete), live SSE updates, drag-drop reorder and cross-column move, terminal toggle/maximize, GSD file browser, and agent panel. All 16 E2E tests pass; build is clean.

**Demo:** Navigate to `/workspace?project=workspace`: open a card → modal shows all editable fields; edit title → Save → card title updates; drag a card to another column → status changes via PATCH; terminal toggle collapses/expands; GSD tab reveals `#gsd-panel`; create a task via API in a second browser tab → appears on first tab via SSE without reload.

## Must-Haves

- `TaskModal` replaces the readOnly stub: editable title (no `readOnly`), status select, assignee picker, description textarea with live markdown preview, label chip toggle, due date, Save (PUT) + Delete (DELETE) + Close (Escape); `#modal-overlay` stays in DOM (never conditionally rendered — E2E uses `toBeHidden()`)
- `LabelManager` inside modal: create label (POST) with color picker, delete label, 409 inline error on duplicate
- `SubtaskPanel` inside modal: subtask list with links, parent picker (cycle guard: excludes self + direct children), Add Subtask (POST + PUT two-step, D035)
- `useSSE` hook: opens `EventSource` for active project; dispatches `task_created`/`task_updated`/`task_deleted`/`label_created` to state signals; closes old connection on project change; 2s reconnect on error with `clearTimeout` on cleanup
- `useDragDrop` hook: module-level `let` vars (`dragId`, `dragSourceStatus`, `dropTargetId`, `dropHalf`); `dragstart` on TaskCard sets vars; `dragover` calls `e.preventDefault()` + sets dropHalf from clientY midpoint; `drop` on card calls `e.stopPropagation()` (D022) then either PATCH `/position` (same column) or PATCH `/status` (cross-column); column `drop` fires only on empty-column drops (same-status guard)
- `TaskCard` gains `draggable="true"` and `data-status={task.status}` + drag event props
- `KanbanColumn` gains `onDragOver`/`onDragLeave`/`onDrop` for empty-column drop
- `QuakeTerminal`: `#terminal-area` renders initially with class `expanded`; `#terminal-toggle` toggles `collapsed`/`expanded` classes; maximize overlays with `position:fixed`
- `GSDViewer`: file tree (expand/collapse dirs), structure panel (✓/○ per slice), markdown viewer with `← Board`; `lib/markdown.ts` XSS-safe renderer
- `AgentPanel`: ▶ Run / ⟳ Running / Abort wired to `agentRunning` signal; log lines from `agent_log` SSE events; teal card border when running
- `#gsd-panel` div added to `Sidebar.tsx`; shown when `showGSD.value`, project list hidden
- `getGSDFile` in `api.ts` fixed to `.json()` returning `.content` field
- `startAgent` and `abortAgent` added to `api.ts`; `agentRunning` and `agentLogLines` signals added to `state.ts`
- `npm run build` exits 0, zero warnings, zero TypeScript errors
- All 16 E2E tests pass

## Proof Level

- This slice proves: integration
- Real runtime required: yes (E2E tests run against the live Go server)
- Human/UAT required: no

## Verification

```bash
# Clean build
cd web && npm run build
# ✓ exits 0, zero warnings

# Full E2E suite — must be 16/16
cd web && npx playwright test --reporter=line

# Per-task checkpoints:
# T01: npx playwright test task-modal-edit.spec.ts task-delete.spec.ts label-create.spec.ts
# T02: npx playwright test sse-propagation.spec.ts task-drag-cross-column.spec.ts task-drag-reorder.spec.ts
# T03: npx playwright test terminal-toggle.spec.ts gsd-tab.spec.ts
```

## Observability / Diagnostics

- SSE stream: `curl -N http://localhost:7690/workspace/api/projects/workspace/events` — emits `data:` lines on task mutations; confirms server side is live
- Modal state: `document.getElementById('modal-overlay').style.display` in DevTools — `flex` = open, `none` = closed
- Terminal state: `document.getElementById('terminal-area').className` — must start as `expanded`
- Drag state: after dispatchEvent('dragstart') confirm PATCH fires via DevTools Network tab (module-level `let` not inspectable on `window`)
- Build diagnostics: `npm run build 2>&1 | grep -E 'error|warning'` — zero output = clean
- **Failure-path diagnostics**: `npx playwright test --reporter=line 2>&1 | grep -E 'failed|Error|✘'` shows which tests fail; modal failures surface as `locator.toBeHidden()` timeout if `#modal-overlay` not in DOM or `#modal-title` has `readOnly`; label test fails as `locator.toBeVisible()` timeout if `#label-chips` missing; drag test fails as network request not fired if `draggable` attribute absent

## Integration Closure

- Upstream consumed: `web/src/api.ts`, `web/src/state.ts`, `web/src/components/App.tsx`, `web/src/components/TaskCard.tsx`, `web/src/components/KanbanColumn.tsx`, `web/src/components/Sidebar.tsx`
- New wiring: `useSSE` called in `App.tsx` `useEffect`; drag hook props mounted on `TaskCard` + `KanbanColumn`; `TaskModal` replaces inline stub in `App.tsx`; `QuakeTerminal` + `GSDViewer` rendered as siblings to `KanbanBoard` in `App.tsx`; `AgentPanel` rendered inside `TaskModal`
- Remaining after S04: S05 full E2E green + lint clean confirmation; no features remain unimplemented

## Tasks

- [x] **T01: Full TaskModal, LabelManager, SubtaskPanel, and API/state fixes** `est:90m`
  - Why: `task-modal-edit`, `task-delete`, `label-create` all fail because the modal stub has a readOnly title, no save/delete logic, and no label UI. This task implements the full modal, replaces the stub in App.tsx, and patches the `getGSDFile` bug + adds agent API/state that T03 needs.
  - Files: `web/src/components/TaskModal.tsx` (new), `web/src/components/LabelManager.tsx` (new), `web/src/components/SubtaskPanel.tsx` (new), `web/src/components/App.tsx` (wire TaskModal), `web/src/api.ts` (fix getGSDFile, add startAgent/abortAgent), `web/src/state.ts` (add agentRunning/agentLogLines)
  - Do: See T01-PLAN.md
  - Verify: `npx playwright test task-modal-edit.spec.ts task-delete.spec.ts label-create.spec.ts` — 3 passed; `npm run build` exits 0
  - Done when: 3 E2E tests pass, build clean

- [x] **T02: SSE hook and drag-drop hook** `est:90m`
  - Why: `sse-propagation` fails because no EventSource opens. `task-drag-cross-column` and `task-drag-reorder` fail because TaskCard has no `draggable` attribute or drag handlers. Hook must use module-level `let` vars so `dispatchEvent` on different DOM elements shares the same drag state (D047). D022 `stopPropagation` is load-bearing.
  - Files: `web/src/hooks/useSSE.ts` (new), `web/src/hooks/useDragDrop.ts` (new), `web/src/components/App.tsx` (wire useSSE), `web/src/components/TaskCard.tsx` (draggable + data-status + drag props), `web/src/components/KanbanColumn.tsx` (col drag handlers)
  - Do: See T02-PLAN.md
  - Verify: `npx playwright test sse-propagation.spec.ts task-drag-cross-column.spec.ts task-drag-reorder.spec.ts` — 3 passed; `npm run build` exits 0
  - Done when: 3 E2E tests pass, build clean

- [x] **T03: QuakeTerminal, GSDViewer, AgentPanel, markdown renderer, and Sidebar #gsd-panel** `est:90m`
  - Why: `terminal-toggle` fails because `#terminal-area` doesn't exist. `gsd-tab` fails because `#gsd-panel` isn't in `Sidebar.tsx`. AgentPanel completes R017 (no dedicated E2E but required). GSDViewer needs `lib/markdown.ts`. This task closes out all remaining S04 deliverables and runs the full 16-test suite.
  - Files: `web/src/lib/markdown.ts` (new), `web/src/components/QuakeTerminal.tsx` (new), `web/src/components/GSDViewer.tsx` (new), `web/src/components/AgentPanel.tsx` (new), `web/src/components/Sidebar.tsx` (add #gsd-panel), `web/src/components/App.tsx` (wire QuakeTerminal + GSDViewer)
  - Do: See T03-PLAN.md
  - Verify: `npx playwright test terminal-toggle.spec.ts gsd-tab.spec.ts` — 2 passed; `npx playwright test` — 16 passed; `npm run build` exits 0
  - Done when: All 16 E2E tests pass, build is clean with zero warnings

## Files Likely Touched

- `web/src/components/TaskModal.tsx` — new
- `web/src/components/LabelManager.tsx` — new
- `web/src/components/SubtaskPanel.tsx` — new
- `web/src/components/AgentPanel.tsx` — new
- `web/src/components/GSDViewer.tsx` — new
- `web/src/components/QuakeTerminal.tsx` — new
- `web/src/hooks/useSSE.ts` — new
- `web/src/hooks/useDragDrop.ts` — new
- `web/src/lib/markdown.ts` — new
- `web/src/components/App.tsx` — updated (replace modal stub, wire all new components)
- `web/src/components/TaskCard.tsx` — updated (draggable, data-status, drag handlers)
- `web/src/components/KanbanColumn.tsx` — updated (col drag handlers)
- `web/src/components/Sidebar.tsx` — updated (#gsd-panel added)
- `web/src/api.ts` — updated (getGSDFile fix, startAgent, abortAgent)
- `web/src/state.ts` — updated (agentRunning, agentLogLines signals)
