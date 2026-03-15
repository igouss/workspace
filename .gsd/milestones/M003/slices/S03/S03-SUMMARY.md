---
id: S03
parent: M003
milestone: M003
provides:
  - "web/src/types.ts — 7 TypeScript interfaces for all API wire shapes"
  - "web/src/api.ts — 14 typed fetch wrappers + labelTextColor() utility"
  - "web/src/state.ts — 8 module-level signals + modalTask + loadProjects/switchProject/load* helpers"
  - "web/src/styles.css — 640-line verbatim CSS port from monolith"
  - "web/src/components/App.tsx — layout shell with modal stub wired to modalTask signal"
  - "web/src/components/Sidebar.tsx — project list with .project-item[data-name] + tab bar"
  - "web/src/components/SessionPanel.tsx — session CRUD with #session-name-input, #session-list, .session-card, .session-del-btn"
  - "web/src/components/BoardHeader.tsx — #board-project-title, #task-create-form, #task-title-input, #archive-toggle"
  - "web/src/components/KanbanBoard.tsx — 4-column board filtered by status and showArchived"
  - "web/src/components/KanbanColumn.tsx — .kanban-col[data-status], .kanban-col-header, .col-count"
  - "web/src/components/TaskCard.tsx — .task-card[data-id], label chips, badges, .child-count-badge, .task-archive-btn, archived-card CSS"
  - "All 8 S03 E2E tests pass green"
requires:
  - slice: S02
    provides: "Vite + Preact scaffold, TypeScript strict config, ESLint flat config, CMake frontend-build target"
affects:
  - S04
  - S05
key_files:
  - web/src/types.ts
  - web/src/api.ts
  - web/src/state.ts
  - web/src/styles.css
  - web/src/components/App.tsx
  - web/src/components/Sidebar.tsx
  - web/src/components/SessionPanel.tsx
  - web/src/components/BoardHeader.tsx
  - web/src/components/KanbanBoard.tsx
  - web/src/components/KanbanColumn.tsx
  - web/src/components/TaskCard.tsx
key_decisions:
  - "App.tsx lives at web/src/components/App.tsx (not root web/src/); old placeholder web/src/App.tsx deleted; main.tsx updated to ./components/App"
  - "slug() defined locally in SessionPanel.tsx to avoid cross-module dep on a one-liner"
  - "modalTask Signal<Task|null> exported from state.ts for cross-component access — consistent with all other shared signals"
  - "handleArchive calls e.stopPropagation() before updateTask+loadTasks to prevent modal open on archive click"
  - "KanbanBoard owns showArchived filter logic; KanbanColumn receives pre-filtered tasks"
  - "@preact/signals 2.x requires ESNext.Disposable in tsconfig.json lib array (D056)"
  - "labelTextColor threshold is 140 + returns '#111' — ported from monolith, not from task plan description (D057)"
patterns_established:
  - "Components read signals directly (activeProject.value) — auto-subscribe; no prop drilling for global state"
  - "Local form state via useState; shared app state via signals"
  - "Async handlers: await API call → await load* reload — UI always reflects server state"
  - "Components return null when activeProject.value === null — hide before project is selected"
  - "All API functions use a single req<T>() helper that throws on non-OK with status+body"
observability_surfaces:
  - "curl http://localhost:7690/workspace/api/projects — project list health check"
  - "curl http://localhost:7690/workspace/api/projects/workspace/tasks — task list health check"
  - "Browser console: document.querySelectorAll('.kanban-col[data-status]').length → 4 when project active"
  - "Browser console: import('./state').then(m => console.log(m.modalTask.value)) — inspect modal signal"
  - "DevTools Network: PUT /workspace/api/projects/{p}/tasks/{id} — archive action visible"
drill_down_paths:
  - ".gsd/milestones/M003/slices/S03/tasks/T01-SUMMARY.md"
  - ".gsd/milestones/M003/slices/S03/tasks/T02-SUMMARY.md"
  - ".gsd/milestones/M003/slices/S03/tasks/T03-SUMMARY.md"
duration: ~65m total (T01: 25m, T02: 20m, T03: ~20m)
verification_result: passed
completed_at: 2026-03-15
---

# S03: Core Layout Components

**Full app layout — sidebar, session panel, board header, 4-column kanban with task cards and modal stub — renders from Preact; all 8 E2E tests pass green in 3.4s; npm run build exits 0 with zero warnings.**

## What Happened

Three tasks executed sequentially, each building on the prior.

**T01 (Foundation):** Installed `@preact/signals`, ported 640-line CSS from monolith into `styles.css` and imported it in `main.tsx`. Wrote `types.ts` (7 interfaces: Task, Project, Session, Label, User, TreeNode, GSDStructure), `api.ts` (14 typed fetch wrappers via a shared `req<T>()` helper + `labelTextColor()` luminance utility), and `state.ts` (8 module-level signals, `loadProjects()`/`switchProject()` and four `load*()` helpers). Fixed `tsconfig.json` to add `ESNext.Disposable` — required by `@preact/signals-core` 2.x type declarations. `npm run build` passed clean on first try after that fix.

**T02 (Sidebar shell):** Created `web/src/components/` directory. Deleted the placeholder `web/src/App.tsx` and wrote the full layout shell at `web/src/components/App.tsx`; updated `main.tsx` import accordingly. `Sidebar.tsx` renders `#sidebar` with app title, Board/GSD tab bar, `#project-list` (`.project-item[data-name]`, `.active` class on selected), and hosts `<SessionPanel />`. `SessionPanel.tsx` renders session CRUD — form with `#session-name-input`, list of `.session-card` items each with `.session-name-label` (ttyd link) and `.session-del-btn`; returns null when no active project. `BoardHeader.tsx` renders `#board-header` with `#board-project-title`, `#task-create-form`/`#task-title-input`, and `#archive-toggle`; returns null when no active project. App calls `loadProjects()` and `loadUsers()` on mount. Two E2E specs (project-list, session-create-delete) passed immediately after T02.

**T03 (Kanban + modal stub):** Wrote `KanbanColumn.tsx` — wraps `<div class="kanban-col" data-status={status}>` with header, col-count badge, and TaskCard list; hides when no active project. Wrote `TaskCard.tsx` — `.task-card[data-id]`, title, `.label-chip` per label (background-color + `labelTextColor()`), assignee/due-date badges, `.child-count-badge` (`▸ N subtask(s)` when `child_count > 0`), `.task-archive-btn` (done + non-archived only; handler calls `e.stopPropagation()` then PUT + reload), `archived-card` CSS class when archived. Wrote `KanbanBoard.tsx` — 4-column config array; filters `tasks.value` per status; respects `showArchived.value`. Added `modalTask = signal<Task | null>(null)` to `state.ts`. Updated `App.tsx`: wired `<KanbanBoard>` with `openModal` callback; added `#modal-overlay` stub (flex/none driven by `modalTask.value`) with `#modal-title` (readOnly input), `#modal-save`, `#modal-close`. All 8 E2E tests passed on first run.

## Verification

```
cd web && npm run build
# ✓ 18 modules transformed; 27.96 kB JS, 13.31 kB CSS; exits 0, zero warnings

npx playwright test \
  kanban-columns.spec.ts project-list.spec.ts project-switch.spec.ts \
  session-create-delete.spec.ts task-quick-create.spec.ts \
  archive-toggle.spec.ts subtask-badge.spec.ts task-modal-open.spec.ts
# 8 passed (3.4s)
```

## Requirements Advanced

- R025 (Preact Component Architecture) — component tree built: App → Sidebar → SessionPanel + BoardHeader + KanbanBoard → KanbanColumn → TaskCard; all components single-responsibility, zero exceed ~200 lines; TypeScript interfaces for all API shapes; global state via Preact signals

## Requirements Validated

- R025 (Preact Component Architecture) — architecture pattern proven in place: App, Sidebar, SessionPanel, BoardHeader, KanbanBoard, KanbanColumn, TaskCard all built and functional; no component exceeds ~200 lines; signal-based state management confirmed; S04 adds more components into this same architecture without changing the pattern

## New Requirements Surfaced

none

## Requirements Invalidated or Re-scoped

none

## Deviations

- **labelTextColor threshold**: Task plan said 128; monolith uses 140. Used 140 per "port exactly" instruction (D057).
- **labelTextColor dark return**: Task plan said `'#000'`; monolith returns `'#111'`. Used `'#111'` (D057).
- **tsconfig.json ESNext.Disposable**: Not in task plan; required for `@preact/signals-core` 2.x to typecheck (D056).
- **App.tsx location**: Plan implied `web/src/components/App.tsx`; confirmed by executing and deleting the placeholder `web/src/App.tsx`. Not explicitly stated in T02 plan but consistent with slice Files Likely Touched list.

## Known Limitations

- Modal is a read-only stub: `#modal-title` is `readOnly`, `#modal-save` does nothing — full modal implementation is S04.
- No drag-drop events on TaskCard: `dragstart`/`dragover`/`drop` intentionally deferred to S04.
- No SSE live updates: `EventSource` intentionally deferred to S04.
- Archive button only on `done` + non-archived cards; no unarchive UI — matches monolith design; unarchive is via toggle showing archived cards and editing in modal (S04).

## Follow-ups

- S04 must wire `#modal-save` → `updateTask()` PUT and `#modal-delete` → `deleteTask()` DELETE
- S04 must replace the `readOnly` modal title input with a full editable form (all fields)
- S04 must add `dragstart`/`dragover`/`drop` handlers to TaskCard and KanbanColumn
- S04 must open `EventSource` in `App` or a `useSSE` hook
- Consider adding `parent_id` to POST /tasks struct to eliminate the two-step create+PUT in SubtaskPanel (D035 follow-up)

## Files Created/Modified

- `web/src/types.ts` — new; 7 TypeScript interfaces for all API wire shapes
- `web/src/api.ts` — new; 14 typed fetch wrappers + req<T>() helper + labelTextColor()
- `web/src/state.ts` — new + updated in T03; 9 signals (including modalTask), all load helpers
- `web/src/styles.css` — new; 640-line verbatim CSS port from monolith
- `web/src/main.tsx` — updated; added CSS import + updated App import path
- `web/tsconfig.json` — updated; added ESNext.Disposable to lib array
- `web/src/components/App.tsx` — new (replaced web/src/App.tsx placeholder); layout shell + modal stub
- `web/src/components/Sidebar.tsx` — new; project list, tab bar, SessionPanel host
- `web/src/components/SessionPanel.tsx` — new; session CRUD with form/list + ttyd links
- `web/src/components/BoardHeader.tsx` — new; project title, quick-create form, archive toggle
- `web/src/components/KanbanBoard.tsx` — new; 4-column board filtered by status/showArchived
- `web/src/components/KanbanColumn.tsx` — new; single column with header + task list
- `web/src/components/TaskCard.tsx` — new; card with labels, badges, archive button
- `web/src/App.tsx` — deleted (placeholder superseded by components/App.tsx)

## Forward Intelligence

### What the next slice should know
- The modal stub in `App.tsx` has `#modal-overlay`, `#modal-title` (readOnly), `#modal-save`, `#modal-close` — S04 must expand this to a full form with status select, assignee picker, description textarea, label toggle chips, due date input, and delete button
- `modalTask.value` is the signal driving modal visibility and content — S04 should read `modalTask.value` directly in the modal component; no prop drilling needed
- `loadTasks()` already handles `showArchived.value` — no change needed for the archive toggle chain
- `TaskCard`'s `onClick` prop pattern is established — S04 drag events should be added as additional props or inlined handlers without breaking the existing click flow; `e.stopPropagation()` in the archive button is critical (must not be removed)
- `switchProject()` in state.ts is synchronous (sets signal + pushState) then fires async loads without await — SSE hook in S04 should watch `activeProject` signal to reconnect on project change
- `slug()` is currently duplicated in SessionPanel.tsx — if S04 adds another slug call, extract to a shared `lib/slug.ts`

### What's fragile
- Archive handler in `TaskCard.tsx` relies on `e.stopPropagation()` to prevent modal from opening — if S04 refactors event handling, this must be preserved or the archive click will also open the modal
- `#modal-overlay` display is controlled by `modalTask.value ? 'flex' : 'none'` — if S04 replaces this with a conditional render (`{modalTask.value && <Modal />}`), the `#modal-overlay` selector must still exist in the DOM for any E2E tests that check it
- `req<T>()` throws on non-OK responses; all async event handlers catch errors silently (no user-facing error display) — S04 should add error notification or at minimum console.error for user feedback
- The `styles.css` port is verbatim from the monolith — any S04 component added must use the existing CSS classes; do not add inline styles or new class names without checking the monolith first

### Authoritative diagnostics
- `npm run build 2>&1 | grep -E 'error|warning'` — zero output = clean; any output = fail (most trustworthy signal)
- `npx playwright test --reporter=line` — 8 tests pass in ~3.5s; failures show selector + screenshot at `web/playwright-report/index.html`
- DevTools Network tab during project switch — should see GET `/workspace/api/projects/{name}/tasks`, GET `.../sessions`, GET `.../labels`, GET `/workspace/api/users` all returning 200
- `document.querySelectorAll('.task-card[data-id]').length` in browser console — confirms task cards rendered

### What assumptions changed
- S02 delivered `@preact/signals` already installed — T01 assumed it needed installing; it was already present in package.json from S02 work
- `web/src/styles.css` was also already present from prior work — T01 only needed to add the import to main.tsx and write the three new modules
- The `ESNext.Disposable` tsconfig requirement was not anticipated in either the task plan or S02 work — discovered during first build of T01; required for @preact/signals 2.x type declarations
