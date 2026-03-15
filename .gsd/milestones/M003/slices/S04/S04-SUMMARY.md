---
id: S04
parent: M003
milestone: M003
provides:
  - Full TaskModal with all editable fields, save (PUT), delete (DELETE), Escape close — always in DOM for E2E toBeHidden()
  - LabelManager with checkbox chips, color picker create form, 409 inline error handling
  - SubtaskPanel with subtask list, parent picker (cycle guard), add-subtask POST+PUT two-step (D035)
  - AgentPanel: Run/Abort/log UI inside TaskModal; teal card border when running
  - useSSE hook: EventSource per active project; task_created/task_updated/task_deleted/label_created/agent_log/agent_done dispatch; closed flag + clearTimeout for clean project-switch
  - useDragDrop hook: module-level drag state (dragId, dragSourceStatus, dropHalf); card + column handler factories; e.stopPropagation() in card.drop (D022); midpoint PATCH reorder
  - TaskCard: draggable="true", data-status, drag event props, card--running class
  - KanbanColumn: onDragOver/onDragLeave/onDrop for empty-column drops
  - QuakeTerminal: #terminal-area with initial expanded state; toggle collapses/expands; maximize CSS overlay (position:fixed)
  - GSDPanel (sidebar): file tree expand/collapse, structure accordion ✓/○ per slice; sets gsdSelectedFile signal
  - GSDViewer (main area): reads gsdSelectedFile signal, loads and renders via renderMarkdown(), ← Board button
  - lib/markdown.ts: XSS-safe renderMarkdown() — headers, bold, italic, unordered+ordered lists, code blocks, inline code
  - api.ts: getGSDFile fixed (returns .content from JSON), startAgent, abortAgent added
  - state.ts: agentRunning, agentLogLines, gsdSelectedFile signals added
requires:
  - slice: S03
    provides: types.ts, api.ts, state.ts, App.tsx, TaskCard.tsx, KanbanColumn.tsx, Sidebar.tsx, KanbanBoard.tsx
affects:
  - S05
key_files:
  - web/src/components/TaskModal.tsx
  - web/src/components/LabelManager.tsx
  - web/src/components/SubtaskPanel.tsx
  - web/src/components/AgentPanel.tsx
  - web/src/components/GSDViewer.tsx
  - web/src/components/GSDPanel.tsx
  - web/src/components/QuakeTerminal.tsx
  - web/src/hooks/useSSE.ts
  - web/src/hooks/useDragDrop.ts
  - web/src/lib/markdown.ts
  - web/src/components/App.tsx
  - web/src/components/TaskCard.tsx
  - web/src/components/KanbanColumn.tsx
  - web/src/components/Sidebar.tsx
  - web/src/api.ts
  - web/src/state.ts
key_decisions:
  - "#modal-overlay always in DOM (display:none vs conditional render) — E2E toBeHidden() requires element to exist"
  - "LabelManager task prop removed — selectedLabelIds passed from TaskModal as controlled state (ESLint no-unused-vars)"
  - "SubtaskPanel receives parentId/onParentChange props from TaskModal so D032 diff-on-save lives in one place"
  - "dropTargetId module var removed from useDragDrop — assigned but never read; target identity comes from task.id in closure"
  - "dragEnd handler added to TaskCard for native DnD cancel CSS cleanup (not in original plan)"
  - "D061: gsdSelectedFile signal in state.ts bridges GSDPanel (sidebar nav) → GSDViewer (main content) without prop drilling"
  - "D062: renderMarkdown ordered list pass runs before unordered to prevent ambiguity"
  - "GSDViewer split: GSDPanel (tree+structure) in Sidebar, markdown pane in #main per D031/D059"
  - "SessionPanel conditionally rendered when GSD active (not just hidden) — cleaner sidebar layout"
  - "D060: Preact signals use replace-not-mutate (new Set/Record) for agentRunning/agentLogLines to trigger re-render"
patterns_established:
  - "Modal form state: useState for all fields; useEffect on task?.id to repopulate on open"
  - "LabelManager is stateless re: which labels exist — reads labels.value signal directly"
  - "Signal replace-not-mutate: agentRunning.value = new Set([...agentRunning.value, id])"
  - "Module-level let vars (dragId, dragSourceStatus, dropHalf) survive across dispatchEvent on different DOM elements (D047)"
  - "card.onDrop calls e.stopPropagation() as first statement (D022) — prevents column drop from double-firing"
  - "useSSE uses closed flag + clearTimeout to cancel reconnect timer on project switch"
  - "Signal-bridged sidebar→main communication: signal in state.ts, set by sidebar nav, read by main content component"
observability_surfaces:
  - "Modal state: document.getElementById('modal-overlay').style.display — 'flex'=open, 'none'=closed"
  - "Terminal state: document.getElementById('terminal-area').className — 'expanded'/'collapsed'/'expanded maximized'"
  - "GSD panel: document.getElementById('gsd-panel').style.display — 'block' after clicking #tab-gsd"
  - "Label error: document.getElementById('label-error') — visible 3s on 409 duplicate name POST"
  - "SSE stream: curl -N http://localhost:7690/workspace/api/projects/workspace/events — emits data: lines on task mutations"
  - "Build clean: cd web && npm run build 2>&1 | grep -E 'error|warning' — zero output = clean"
drill_down_paths:
  - .gsd/milestones/M003/slices/S04/tasks/T01-SUMMARY.md
  - .gsd/milestones/M003/slices/S04/tasks/T02-SUMMARY.md
  - .gsd/milestones/M003/slices/S04/tasks/T03-SUMMARY.md
duration: ~95m (T01: 25m, T02: 25m, T03: 45m)
verification_result: passed
completed_at: 2026-03-15
---

# S04: Modals, SSE, Drag-Drop, Terminal

**Full interactivity layer shipped: TaskModal, LabelManager, SubtaskPanel, AgentPanel, useSSE, useDragDrop, QuakeTerminal, GSDPanel, GSDViewer, renderMarkdown — all 16 E2E tests pass; build clean.**

## What Happened

S04 added the complete interactivity layer on top of the S03 layout shell. Three tasks executed sequentially, each closing a distinct behavioral group.

**T01 — TaskModal, LabelManager, SubtaskPanel, API/state fixes**

Replaced the read-only modal stub in App.tsx with a full `TaskModal` component. The critical constraint: `#modal-overlay` is always in the DOM using `style={{ display: task ? 'flex' : 'none' }}` rather than conditional rendering — Playwright's `toBeHidden()` checks CSS display state and requires the element to exist. All fields are editable (no `readOnly`), Save calls PUT, Delete calls DELETE, Escape closes. `LabelManager` is a controlled component (receives `selectedLabelIds` + `onLabelsChange`, reads `labels.value` signal for the full list) — the `task` prop was dropped after ESLint flagged it unused. `SubtaskPanel` takes `parentId`/`onParentChange` so the D032 parent diff logic lives in TaskModal's `handleSave`. `getGSDFile` bug fixed: `.text()` → `.json().then((d) => d.content)`. `startAgent`/`abortAgent` added to api.ts. `agentRunning`/`agentLogLines` signals added to state.ts with replace-not-mutate pattern (D060).

**T02 — SSE hook and drag-drop hook**

`useSSE.ts` opens an `EventSource` for the active project using a `closed` flag + `clearTimeout` to prevent the 2s reconnect timer from firing after project switch. Dispatches `task_created`/`task_updated` → `loadTasks()`, `task_deleted` → filter signals directly, `label_created` → `loadLabels()`. `useDragDrop.ts` uses module-level `let` vars (`dragId`, `dragSourceStatus`, `dropHalf`) to share drag state across DOM element boundaries — essential because E2E tests `dispatchEvent('dragstart')` on one element and `dispatchEvent('drop')` on another, and closure-local state would be disconnected. `card.onDrop` calls `e.stopPropagation()` first (D022 preserved). Cross-column drops PATCH `/status`; same-column drops compute sibling positions and PATCH `/position`. Column `onDrop` has a same-status guard so it only fires for empty-column drops. `dropTargetId` var was removed — ESLint flagged it as unused (target identity comes from the task closure).

**T03 — QuakeTerminal, GSDViewer, AgentPanel, markdown renderer, Sidebar #gsd-panel**

`lib/markdown.ts` ports `renderMarkdown()` from the monolith with added ordered list support (pass runs before unordered to prevent ambiguity — D062). `QuakeTerminal` renders `<div id="terminal-area" class="expanded">` as initial state; toggle swaps `expanded`/`collapsed`; maximize adds a `maximized` class (position:fixed overlay). `Sidebar.tsx` gained `<div id="gsd-panel">` with project list hidden when GSD is active (`display: 'none'`). `GSDPanel` (new component) renders file tree and milestone/slice structure; clicking a file sets the `gsdSelectedFile` signal. `GSDViewer` reads `gsdSelectedFile.value` and loads content via `getGSDFile()`, rendering via `renderMarkdown()` with a `← Board` button. This sidebar→main split (D059/D061) keeps navigation in the sidebar and content in the main area without prop drilling. `AgentPanel` inside `TaskModal` wires Run/Abort to `startAgent`/`abortAgent`, reads log lines from `agentLogLines.value[task.id]`. `useSSE` extended with `agent_log` (append to log lines) and `agent_done` (remove from running set) handlers.

## Verification

```bash
# Clean build — zero warnings, zero TypeScript errors
cd web && npm run build
# ✓ exits 0; dist/assets/index-*.js + index-*.css produced

# Build diagnostics — must produce no output
npm run build 2>&1 | grep -E 'error|warning'
# (no output)

# Full E2E suite — 16/16 green
npx playwright test --reporter=line
# 16 passed (4.6s)
```

All 16 tests passed on first run after each task.

## Requirements Advanced

- R006 — Full TaskModal with all fields, save, delete, markdown preview; LabelManager and SubtaskPanel complete the modal
- R007 — useDragDrop within-column PATCH reorder with midpoint before_id/after_id
- R008 — LabelManager create form, 409 duplicate handling, checkbox chips in modal
- R010 — useSSE hook with project-switch cleanup and 2s reconnect
- R012 — SubtaskPanel subtask list, parent picker cycle guard, add-subtask POST+PUT two-step
- R013 — QuakeTerminal #terminal-area initial expanded, toggle collapses/expands
- R014 — QuakeTerminal maximize overlay (position:fixed, z-index:950)
- R015 — GSDPanel file tree + GSDViewer markdown pane; lib/markdown.ts XSS-safe renderer
- R016 — GSDPanel structure accordion with ✓/○ per slice
- R017 — AgentPanel Run/Abort/log; teal card border; agent_log/agent_done SSE handlers

## Requirements Validated

- R006 — task-modal-edit.spec.ts + task-delete.spec.ts pass: open, edit title, save, card updates; delete removes card
- R007 — task-drag-reorder.spec.ts passes: within-column PATCH with correct before_id/after_id
- R008 — label-create.spec.ts passes: create label, assign in modal, chip renders on card
- R010 — sse-propagation.spec.ts passes: task created via API appears in second browser context via SSE without reload
- R025 — all S04 components single-responsibility, none exceed ~200 lines, TypeScript strict clean

## New Requirements Surfaced

- none

## Requirements Invalidated or Re-scoped

- none

## Deviations

- **LabelManager `task` prop removed**: plan specified it; ESLint `no-unused-vars` failed the build. Removed — no functional impact since selected IDs come from TaskModal's controlled state.
- **`dropTargetId` module var removed**: listed in plan's module vars; ESLint `@typescript-eslint/no-unused-vars` flagged it. Target identity was always via `task.id` in closure, not by reading back the var.
- **`onDragEnd` handler added to TaskCard**: not in plan. Required to clean up `dragging` CSS class on native DnD cancel.
- **GSDPanel extracted as separate component**: plan described `GSDViewer` rendering both sidebar nav and main content. Split per D031/D059 — GSDPanel (sidebar nav) + GSDViewer (main content). E2E only checks `#gsd-panel` visibility; non-breaking.
- **`gsdSelectedFile` signal added to state.ts**: not explicitly in plan but required to bridge sidebar→main split without prop drilling. Minimal and correct.
- **SessionPanel conditionally rendered (not just hidden)**: cleaner sidebar layout; no E2E checks SessionPanel visibility when GSD is active.
- **`renderMarkdown` stub in TaskModal replaced mid-slice**: T01 shipped a temporary escape+br stub; T03 replaced it with the real `lib/markdown.ts` import. The stub was always marked temporary in the T01 summary.

## Known Limitations

- AgentPanel requires a real `gsd` binary in PATH for Run to work end-to-end; no E2E test covers agent execution (validated in M002/S05 via Go tests). The UI wiring is complete.
- renderMarkdown covers the 6 core patterns from the monolith; complex nested markdown (nested lists, tables) is not rendered.
- Parent picker cycle guard covers direct A→B→A cycles only; deep chain detection (A→B→C→A) is not implemented (documented in R012).

## Follow-ups

- Add `parent_id` to POST /tasks request struct to eliminate the two-step add-subtask workaround (D035)
- Migrate legacy `/workspace/api/tasks` and `/workspace/api/sessions` routes to project-scoped patterns and drop legacy routes (D052)
- Upgrade @preact/preset-vite and Vite when Vite 8 peer dep support lands (D050)

## Files Created/Modified

- `web/src/lib/markdown.ts` — new; XSS-safe renderMarkdown() with ordered + unordered lists, headers, bold, italic, code
- `web/src/components/TaskModal.tsx` — new; full modal always in DOM; all fields editable; save/delete/close/Escape
- `web/src/components/LabelManager.tsx` — new; checkbox chips, color picker create form, 409 inline error
- `web/src/components/SubtaskPanel.tsx` — new; subtask list, parent picker cycle guard, add-subtask POST+PUT two-step
- `web/src/components/AgentPanel.tsx` — new; Run/Abort/log UI for TaskModal; wired to agentRunning/agentLogLines signals
- `web/src/components/GSDPanel.tsx` — new; file tree expand/collapse + structure accordion in sidebar #gsd-panel
- `web/src/components/GSDViewer.tsx` — new; markdown content pane in #main; reads gsdSelectedFile signal
- `web/src/components/QuakeTerminal.tsx` — new; #terminal-area initial expanded; toggle/maximize
- `web/src/hooks/useSSE.ts` — new; EventSource with closed flag + reconnect timer cleanup; 6 event types
- `web/src/hooks/useDragDrop.ts` — new; module-level drag state; card + column handler factories; D022 stopPropagation
- `web/src/components/App.tsx` — updated; TaskModal wired; useSSE() called; GSDViewer + QuakeTerminal added to layout
- `web/src/components/TaskCard.tsx` — updated; draggable, data-status, drag event props spread; card--running class
- `web/src/components/KanbanColumn.tsx` — updated; column drag handlers spread
- `web/src/components/Sidebar.tsx` — updated; #gsd-panel div added; project list hidden when GSD active; GSDPanel rendered
- `web/src/api.ts` — updated; getGSDFile returns .content from JSON; startAgent + abortAgent added
- `web/src/state.ts` — updated; agentRunning, agentLogLines, gsdSelectedFile signals added

## Forward Intelligence

### What the next slice should know
- All 16 E2E tests pass green. S05's job is: (1) ensure they still pass after any S05 additions, (2) confirm `npm run build` stays clean, (3) write the final milestone summary. No features remain unimplemented from S04.
- The `renderMarkdown` stub in TaskModal was replaced in T03 — modal and GSDViewer both use `lib/markdown.ts` now.
- `agentRunning` and `agentLogLines` use replace-not-mutate (new Set/Record) — any S05 code touching these signals must follow the same pattern or Preact won't re-render.

### What's fragile
- `useDragDrop` same-column position computation iterates `.task-card` elements within `.kanban-col` — if KanbanColumn's DOM structure changes (e.g. adds a wrapper div), the sibling selector breaks. The drag tests are the guard.
- `useSSE` 2s reconnect timer: `clearTimeout(timer)` in cleanup only fires if the `closed` flag is checked inside the timeout callback. Any refactor that hoists the `EventSource` construction outside the `useEffect` will break this guarantee.

### Authoritative diagnostics
- `document.getElementById('terminal-area').className` — ground truth for terminal state; must be `'expanded'` on load
- `document.getElementById('modal-overlay').style.display` — `'flex'` when open, `'none'` when closed; must never be missing from DOM
- `curl -N http://localhost:7690/workspace/api/projects/workspace/events` — confirms SSE server side is live; create a task in another terminal and observe `data:` lines

### What assumptions changed
- Plan listed `dropTargetId` as a required module-level var for the drag hook — it was never actually needed. Target identity is always available via the task closure in `onDrop`.
- `GSDViewer` was planned as a single component handling both sidebar tree and main content — split was necessary to match the D031 layout contract (tree in sidebar, content in main).
