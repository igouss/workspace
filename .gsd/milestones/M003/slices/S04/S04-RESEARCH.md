# S04: Modals, SSE, Drag-Drop, Terminal — Research

**Date:** 2026-03-15

## Summary

S04 completes the full-interactivity layer on top of the S03 layout shell. Six self-contained
deliverables: TaskModal (full edit form), SSE hook (live updates), drag-drop hook (reorder +
cross-column), QuakeTerminal (toggle/maximize), GSDViewer (file browser + structure panel), and
AgentPanel (▶ Run / Abort / log streaming). The monolith implementation of every one of these
exists in git at `e39df8e:web/index.html` — reading it is the primary implementation source, not
guessing. The E2E test suite from S01 defines the selector contracts; every component must match
those IDs and class names exactly.

The hard part is drag-drop: the monolith's `card.drop` handler uses `e.stopPropagation()` so
`col.drop` never fires for card-on-card drops (D022). Porting this to Preact requires keeping the
exact same stop-propagation logic because the E2E tests `dispatchEvent('dragstart')` +
`dispatchEvent('drop')` on specific DOM elements and assert PATCH responses — the behavioral
contract is exact. SSE cleanup on project switch is the other risk: `activeProject` signal change
must close the old `EventSource` before opening a new one or ghost updates accumulate silently.

The `getGSDFile` function in `api.ts` returns `r.text()` but the server returns
`{"path": ..., "content": ...}` JSON. GSDViewer must call `.json()` and extract `.content`, or
`api.ts` must be fixed. This is a pre-existing bug from S03 that S04 must handle.

## Recommendation

Implement S04 as four tasks in this order:
1. **TaskModal** — highest E2E coverage, closes most open test failures, unblocks SSE verification
2. **SSE + useDragDrop hooks** — wires live updates and drag; all drag E2E tests depend on this
3. **QuakeTerminal + GSDViewer** — terminal toggle E2E + GSD tab E2E
4. **AgentPanel** — no E2E tests exist; implement for completeness; wire into TaskModal

Each task should run `npm run build` and the relevant E2E specs before moving on.

## Don't Hand-Roll

| Problem | Existing Solution | Why Use It |
|---------|------------------|------------|
| Markdown rendering | `renderMarkdown()` in `e39df8e:web/index.html` lines 1546–1567 | XSS-safe, exactly the patterns in use; just port to `web/src/lib/markdown.ts` |
| Drag state tracking | Module-level `let` vars in monolith (dragId, dragSourceStatus, dropTargetId, dropHalf) | In Preact hook, module-level `let` vars work identically — no React refs needed |
| SSE reconnect | `evtSource.onerror` with `setTimeout(() => connectSSE(name), 2000)` in monolith | Port exactly; already proven correct pattern |
| Label duplicate 409 | Monolith `createLabel()` shows inline `label-error` for 3s on 409 | Same logic needed; the E2E label-create test asserts `#label-chips input` visibility after POST 201 |
| Parent picker cycle guard | Monolith `openModal` excludes `t.id === taskId` and `t.parent_id === taskId` | Port exactly; D032 documents the `data-original` sentinel diff |

## Existing Code and Patterns

- `web/src/components/App.tsx` — has `#modal-overlay` stub with `#modal-title` (readOnly), `#modal-save`, `#modal-close`; S04 must **replace** this stub with a full form while keeping `#modal-overlay` in the DOM (E2E tests check `toBeHidden()` / `toBeVisible()` on it)
- `web/src/state.ts` — exports `modalTask = signal<Task | null>(null)`; modal reads this directly; no prop drilling needed; also needs `agentRunning = signal<Set<number>>(new Set())` and `agentLogLines = signal<Record<number, string[]>>({})` added for agent state
- `web/src/api.ts` — all API wrappers exist; **missing**: `startAgent(project, taskId)` → POST `.../tasks/{id}/agent`; `abortAgent(project, taskId)` → DELETE same URL; also `getGSDFile` returns `r.text()` but server returns JSON `{path, content}` — must fix to `.json()` and return `.content`
- `web/src/components/TaskCard.tsx` — currently has no `draggable` attribute, no `dragstart`/`dragover`/`drop` handlers, no `data-status`; S04 adds all three; `e.stopPropagation()` in archive button must not be removed
- `web/src/components/KanbanColumn.tsx` — currently has no `dragover`/`dragleave`/`drop` handlers; S04 adds them for empty-column drop (cross-column when no card is the target)
- `web/src/components/KanbanBoard.tsx` — renders `<div id="kanban-area">`; S04 needs to add `<GSDViewer>` as sibling (show/hide via `showGSDViewer` state or a signal)
- `web/src/components/Sidebar.tsx` — `#gsd-panel` div is missing entirely; monolith has `<div id="gsd-panel">` inside `#sidebar`; S04 must add this conditional panel to `Sidebar.tsx`
- `e39df8e:web/index.html` lines 1358–1495 — **complete drag implementation**; card drag events, column drag events, `onColDrop`, before_id/after_id midpoint logic
- `e39df8e:web/index.html` lines 1081–1144 — **complete SSE implementation**; `connectSSE`, all event types, 2s reconnect on error
- `e39df8e:web/index.html` lines 1595–1822 — **complete modal implementation**; `openModal`, `saveModal`, `deleteFromModal`, `renderModalLabelChips`, parent picker with D032 sentinel

## Constraints

- **CSS already in `styles.css`**: drag classes (`.task-card.dragging`, `.drag-above`, `.drag-below`, `.kanban-col.drag-over`), terminal classes (`#terminal-area.expanded/collapsed/maximized`), modal classes (`#modal-overlay`, `#modal`, `#modal-header`, etc.), agent classes (`.card--running`, `.card-btn--agent`), GSD classes (`.gsd-panel`, `.gsd-tree-dir`, `.gsd-tree-file`, `.gsd-struct-*`) — all ported from monolith in S03; use exactly these class names
- **E2E selector contracts**: `#modal-overlay`, `#modal-title`, `#modal-save`, `#modal-close`, `#modal-delete`, `#modal-status`, `#modal-assignee`, `#modal-due-date`, `#modal-desc`, `#modal-preview`, `#label-chips input[value="N"]`, `#new-label-name`, `#new-label-form button`, `#label-error`, `#terminal-area`, `#terminal-toggle`, `#gsd-panel`, `#project-list`, `#tab-gsd`, `#tab-board` — all must exist exactly as named
- **Drag event dispatch**: E2E cross-column test uses `page.dispatchEvent('.task-card[data-id="N"]', 'dragstart')` then `page.dispatchEvent('.kanban-col[data-status="in_progress"]', 'drop')`. The card's `dragstart` handler must set module-level `dragId` and `dragSourceStatus` — these are closure/module vars, not window properties. The Preact version must use module-level `let` in the hook file, not component state (component state is per-render, not mutable by event handlers on different elements)
- **`data-status` on cards**: Monolith card has `card.dataset.status = t.status` — needed by `card.drop` to detect cross-column. Preact `TaskCard` must add `data-status={task.status}`. Also `draggable="true"` on the card root div
- **`.kanban-cards` wrapper**: Monolith has `<div class="kanban-cards">` inside `.kanban-col`. The reorder logic does `card.closest('.kanban-cards').querySelectorAll('.task-card')`. In S03 Preact `KanbanColumn`, cards are direct children of `.kanban-col` — no `.kanban-cards` wrapper. The hook must use `card.closest('.kanban-col').querySelectorAll('.task-card')` instead. The E2E reorder test uses `document.querySelectorAll('.kanban-col[data-status="planning"] .task-card')` — works either way
- **`getGSDFile` bug**: `api.ts` `getGSDFile` calls `r.text()` but the server `/gsd/file` endpoint returns `{"path":"...","content":"..."}` JSON. `GSDViewer` must parse as JSON and use `.content`, OR fix `api.ts` to `r.json().then(d => d.content)` — fix it in api.ts for clean typing
- **Modal is currently a stub in `App.tsx`**: S04 should extract the modal to `TaskModal.tsx` component and import it in `App.tsx`. The `#modal-overlay` div must stay in the rendered DOM (not conditionally rendered) because E2E tests use `toBeHidden()` which requires the element to exist but be hidden — `display: none` is correct, conditional render (removing from DOM) would break `toBeHidden()`
- **Agent API functions missing**: `api.ts` needs `startAgent` and `abortAgent`; these call `POST/DELETE /workspace/api/projects/{p}/tasks/{id}/agent`
- **No agent E2E tests in the suite**: The 16 Playwright tests don't include agent-related specs. Agent panel must be implemented for completeness but won't block E2E green

## Common Pitfalls

- **`e.stopPropagation()` in card.drop is load-bearing (D022)** — if you omit it, both `card.drop` and `col.drop` fire for the same event; cross-column logic runs twice; you get a double-PATCH. The E2E cross-column test will fail with two requests. Do not remove it
- **SSE reconnect must not fire on project change** — the `useSSE` hook closes the EventSource on project change; the onerror timer (`setTimeout(..., 2000)`) must be cancelled on cleanup. Store the timer ID and call `clearTimeout` in the cleanup function, or the old reconnect fires after project switch against the old project URL
- **Modal `#modal-title` must not be `readOnly` in S04** — S03 set it `readOnly` as a stub. The task-modal-edit E2E test calls `page.fill('#modal-title', NEW_TITLE)`. Playwright `fill()` only works on non-readonly inputs. Remove `readOnly` in S04
- **`modalTask.value` vs `modalTaskId`** — S03 uses `modalTask = signal<Task | null>(null)`. The full modal in S04 should read `modalTask.value` directly. On `saveModal()`, call `updateTask()` with `modalTask.value.id`. Do NOT add a separate `modalTaskId` signal — that duplicates state
- **Parent picker `data-original` sentinel (D032)** — `select.dataset.original` stores the current `parent_id` as string on modal open. On save, diff against it: unchanged = omit `parent_id`, `''` = send `parent_id: 0` (clear), `'N'` = send `parent_id: N`. If you skip this, every save sends `parent_id: 0` and clears all parent relationships
- **Textarea listener deduplication (D024)** — the description textarea must be cloned via `replaceChild` on each modal open (or use a different approach in Preact: since Preact re-renders, the `onInput` handler is replaced on each render — Preact's virtual DOM handles deduplication naturally; no manual clone needed unlike vanilla JS)
- **`dragover` must call `e.preventDefault()`** — without it the browser won't fire `drop`. Easy to miss
- **GSD panel not in S03 Sidebar** — `Sidebar.tsx` from S03 shows/hides `#project-list` based on `showGSD.value` but has no `#gsd-panel` div. The GSD tab E2E test (`gsd-tab.spec.ts`) asserts `#gsd-panel` is visible after clicking `#tab-gsd`. S04 must add `<div id="gsd-panel">` to `Sidebar.tsx`
- **`showGSD` signal is in state.ts but not wired to GSDPanel load** — when `showGSD.value` becomes `true`, the GSD panel should call `loadGSDFiles()` and `loadGSDStructure()`. In Preact, use a `useEffect` that watches `showGSD` signal, or use `effect()` from `@preact/signals`
- **Terminal must render initially as `expanded`** — the terminal-toggle E2E test checks `expect(termArea).toHaveClass(/expanded/)` before any click. `QuakeTerminal` must render `<div id="terminal-area" class="expanded">` as the initial DOM state

## Open Risks

- **`useEffect` dependency on signal value** — `@preact/signals` 2.x integrates with Preact hooks. A `useEffect(() => { /* SSE setup */ }, [activeProject.value])` re-runs when `activeProject.value` changes. But signal `.value` reads inside `useEffect` don't auto-subscribe the effect. The correct pattern is to read `activeProject.value` in the effect body (Preact signals auto-track reads inside computed/effect). Alternatively, use `effect(() => { ... })` from `@preact/signals` which is signal-reactive. **Recommended**: use Preact's `useEffect` with `[activeProject.value]` as dep array — Preact will re-run when the signal value changes if the component re-renders (signals trigger re-renders). Alternatively use `useSignal` or subscribe manually. Test this carefully — stale EventSource is silent and hard to detect
- **GSDViewer in `#main` vs separate component** — monolith has `#gsd-viewer` as sibling to `#kanban-area` in `#main`. S04 should follow D031: `<GSDViewer>` inside `<main>`, sibling to `<KanbanBoard>`, toggled by a `gsdViewerActive` signal. This means `App.tsx` renders both and uses display/visibility to show one at a time
- **Agent running state as `Set` inside a signal** — Preact signals compare by reference for re-render. A `signal<Set<number>>(new Set())` won't trigger re-renders when you `.add()` to the Set (same reference). Pattern: replace the entire Set on mutation: `agentRunning.value = new Set([...agentRunning.value, taskId])`. Same for `agentLogLines` Map

## Skills Discovered

| Technology | Skill | Status |
|------------|-------|--------|
| Preact | No dedicated skill found | none found |
| Playwright | No dedicated skill found | none found |

## Sources

- `e39df8e:web/index.html` — the monolith being ported; complete implementations of all S04 features at lines 1040–2145
- `web/e2e/*.spec.ts` — E2E test files defining the exact selector contracts S04 must satisfy
- `web/src/components/*.tsx`, `web/src/state.ts`, `web/src/api.ts` — S03 artifacts consumed by S04
- `internal/server/server.go` — confirms PATCH `.../status` (cross-column), PATCH `.../position` (reorder), POST/DELETE `.../agent`, GET `.../gsd/file` (returns JSON `{path, content}`) endpoints
- `.gsd/DECISIONS.md` — D022 (stopPropagation), D023 (createElement vs innerHTML — moot in Preact), D024 (textarea clone → moot in Preact), D025 (parent_id sentinel), D030 (showGSD flag), D031 (gsd-viewer in #main), D032 (data-original), D035 (add-subtask two-step), D046 (terminal button-only toggle), D047 (drag dispatchEvent pattern), D049 (within-column drag waitForFunction)
