---
estimated_steps: 28
estimated_files: 14
---

# S03: Core Layout Components

**Slice:** S03 — Core Layout Components
**Milestone:** M003

**Goal:** Replace the Preact placeholder (`<h1>Workspace Manager</h1>`) with the full app layout: sidebar project list, project switching, session panel, kanban columns with task cards, board header with quick-create form. The 8 E2E tests targeting these features pass green.

**Demo:** `npm run e2e` exits 0 with kanban-columns, project-list, project-switch, session-create-delete, task-quick-create, archive-toggle, subtask-badge, and task-modal-open all green. `npm run build` exits 0 with zero lint warnings.

## Must-Haves

- [x] `@preact/signals` installed and `npm run build` still exits 0
- [x] `web/src/types.ts` — TypeScript interfaces for all API shapes (Task, Project, Session, Label, User, TreeNode, GSDStructure)
- [x] `web/src/api.ts` — typed fetch wrappers for all endpoints; `labelTextColor()` utility
- [x] `web/src/state.ts` — module-level signals: `activeProject`, `projects`, `tasks`, `sessions`, `labels`, `users`, `showArchived`, `showGSD`; URL-based init from `?project=` param; `switchProject()` with `history.pushState`
- [x] `web/src/styles.css` — full CSS ported verbatim from monolith; imported globally in `main.tsx`
- [x] `Sidebar.tsx` — project list with `.project-item[data-name]` and `.active` class on selected; tab bar (Board/GSD)
- [x] `SessionPanel.tsx` — `#session-name-input`, `#session-list`, `.session-card`, `.session-name-label`, `.session-del-btn`
- [x] `BoardHeader.tsx` — `#board-project-title`, `#task-create-form`, `#task-title-input`, `#archive-toggle`
- [x] `KanbanBoard.tsx` — renders 4 `KanbanColumn` instances; hidden when no active project
- [x] `KanbanColumn.tsx` — `.kanban-col[data-status="..."]`, `.kanban-col-header`, `.col-count`
- [x] `TaskCard.tsx` — `.task-card[data-id]`, `.task-card-title`, `.child-count-badge` (when `child_count > 0`), `.task-archive-btn` (done + non-archived only), `.label-chip`; card click shows modal stub
- [x] Modal stub in `App.tsx` — `#modal-overlay` (hidden by default) with `#modal-title` input and `#modal-save` button; card click sets `modalTask.value` and shows it
- [x] All 8 targeted E2E tests pass green

## Proof Level

- This slice proves: integration
- Real runtime required: yes (E2E tests run against live Go server at `:7690`)
- Human/UAT required: no

## Verification

```bash
cd web && npm run build              # exits 0, zero lint warnings
cd web && npx playwright test \
  kanban-columns.spec.ts \
  project-list.spec.ts \
  project-switch.spec.ts \
  session-create-delete.spec.ts \
  task-quick-create.spec.ts \
  archive-toggle.spec.ts \
  subtask-badge.spec.ts \
  task-modal-open.spec.ts           # all pass

# Failure-path diagnostics: if E2E tests fail, inspect structured error surfaces:
curl -s http://localhost:7690/workspace/api/projects | python3 -m json.tool  # verify server responds
ls web/playwright-report/index.html && echo "HTML report available"          # screenshot at failure point
grep -r '"error"\|"status":4\|"status":5' /tmp/playwright-results/ 2>/dev/null | head -20

# Structured failure state — check these on any E2E failure:
# 1. Component render: curl -s http://localhost:7690/workspace | grep -E 'project-list|session-panel|board-header'
# 2. Vite build errors: cd web && npm run build 2>&1 | grep -E 'error|warning'
# 3. Signal state inspection: in browser console — window._state = { projects, activeProject, sessions, tasks }
# 4. Playwright HTML report with screenshots: open web/playwright-report/index.html after test run
# 5. API health check: curl -s http://localhost:7690/workspace/api/projects/workspace/tasks | python3 -m json.tool
```

## Observability / Diagnostics

- Runtime signals: Preact signals auto-subscribe components; signal updates visible in browser DevTools React tab (with Preact devtools) or via `signal.value` reads in console
- Inspection surfaces: `curl http://localhost:7690/workspace/api/projects` — project list; `curl http://localhost:7690/workspace/api/projects/workspace/tasks` — task list
- Failure visibility: Network tab shows API fetch failures; Playwright HTML report shows which selector failed and page screenshot at failure point
- Redaction constraints: none

## Integration Closure

- Upstream surfaces consumed: `web/package.json` (adds `@preact/signals`); `web/src/main.tsx` (adds CSS import); `internal/server/server.go` API endpoints (unchanged)
- New wiring introduced: `state.ts` initializes from URL on module load; `App.tsx` calls `loadProjects()` on mount; `switchProject()` loads tasks/sessions/labels on project select
- What remains before milestone is usable end-to-end: S04 (drag-drop, modal save/delete, SSE live updates, terminal toggle, agent panel); S05 (GSD viewer + all E2E green)

## Tasks

- [x] **T01: Foundation — signals install, CSS port, types/api/state** `est:45m`
  - Why: All components depend on typed API shapes, fetch wrappers, and global signal state. CSS must be in place before any component renders so the E2E selector contracts hold visually. `@preact/signals` must be installed first — everything else follows.
  - Files: `web/package.json`, `web/src/styles.css`, `web/src/types.ts`, `web/src/api.ts`, `web/src/state.ts`, `web/src/main.tsx`
  - Do: (1) `cd web && npm install @preact/signals` — verify `npm run build` still exits 0. (2) Extract CSS lines 7–648 from `git show 1c13e67:web/index.html` into `web/src/styles.css` verbatim. (3) Add `import './styles.css'` to `web/src/main.tsx` before the `render()` call. (4) Write `types.ts` with `Task`, `Project`, `Session`, `Label`, `User`, `TreeNode`, `GSDStructure` interfaces matching the wire format from server.go. (5) Write `api.ts` with typed `fetch` wrappers for all endpoints (`getProjects`, `getSessions`, `createSession`, `deleteSession`, `getTasks`, `createTask`, `updateTask`, `deleteTask`, `repositionTask`, `getLabels`, `createLabel`, `deleteLabel`, `setTaskLabels`, `getUsers`) — all using `/workspace/api/...` paths. Include `labelTextColor()` luminance utility. No `console.log`. (6) Write `state.ts` with module-level signals (`activeProject`, `projects`, `tasks`, `sessions`, `labels`, `users`, `showArchived`, `showGSD`) and `switchProject()` / `loadProjects()` / helper functions. Initialize `activeProject` from `new URLSearchParams(window.location.search).get('project')`. `switchProject()` calls `history.pushState`.
  - Verify: `cd web && npm run build` exits 0. `grep '@preact/signals' web/package.json` → version present.
  - Done when: `npm run build` exits 0 with zero warnings; `@preact/signals` in `node_modules`; `types.ts`, `api.ts`, `state.ts`, `styles.css` all exist in `web/src/`.

- [x] **T02: Sidebar shell — App, Sidebar, SessionPanel, BoardHeader** `est:45m`
  - Why: The left side of the app (project list, session panel) and the board header are self-contained; they can be built and verified before the kanban board. The E2E tests for project-list, project-switch, session-create-delete, and task-quick-create exercise these components directly.
  - Files: `web/src/components/App.tsx`, `web/src/components/Sidebar.tsx`, `web/src/components/SessionPanel.tsx`, `web/src/components/BoardHeader.tsx`
  - Do: (1) Create `web/src/components/` directory. (2) Write `Sidebar.tsx`: renders `#sidebar` div containing `#sidebar-header` (app title), tab bar (Board/GSD toggle setting `showGSD.value`), `#project-list` with `.project-item[data-name]` items (`.active` class when `p.name === activeProject.value`), click handler calls `switchProject(p.name)`; and `<SessionPanel />` at bottom. (3) Write `SessionPanel.tsx`: renders `#session-panel` with `#session-create-form` containing `#session-name-input` input + submit button; `#session-list` with `.session-card` items each containing `.session-name-label` and `.session-del-btn`; form submit calls `createSession()` then reloads sessions; delete button calls `deleteSession()` then reloads; uses `useState` for the input value. (4) Write `BoardHeader.tsx`: renders `#board-header` with `#board-project-title` (shows `activeProject.value`), `#task-create-form` (visible when activeProject set) containing `#task-title-input` + submit button (calls `createTask()` then `loadTasks()`), and `#archive-toggle` button (toggles `showArchived.value` and calls `loadTasks()`). (5) Write `App.tsx` (layout shell only — modal stub added in T03): renders `<Sidebar />` + `<main>` containing `<BoardHeader />` + kanban area placeholder. App calls `loadProjects()` in `useEffect([], [])` on mount.
  - Verify: `cd web && npm run build` exits 0. Start server and `curl http://localhost:7690/workspace | grep 'project-list'` — confirms component rendered. Running `npx playwright test project-list.spec.ts project-switch.spec.ts` passes (or both can be checked after T03 when the board renders too).
  - Done when: `npm run build` exits 0; all 4 component files exist in `web/src/components/`; no TypeScript errors.

- [x] **T03: Kanban board, TaskCard, modal stub — E2E green** `est:60m`
  - Why: The board (KanbanBoard → KanbanColumn → TaskCard) is the final render layer. The modal stub satisfies the `task-modal-open` E2E selector contract. After this task all 8 targeted E2E tests must pass.
  - Files: `web/src/components/KanbanBoard.tsx`, `web/src/components/KanbanColumn.tsx`, `web/src/components/TaskCard.tsx`, `web/src/components/App.tsx` (update to wire modal stub)
  - Do: (1) Write `KanbanColumn.tsx`: renders `<div class="kanban-col" data-status={status}>` with `.kanban-col-header` (column label: Planning/In Progress/Testing/Done) and `.col-count` badge; lists `TaskCard` for each task in that column; hidden (`display:none` style) when `activeProject.value === null`. (2) Write `TaskCard.tsx`: renders `<div class="task-card" data-id={String(t.id)}>` with `.task-card-title`; `.label-chip` for each label (background-color from label.color, text color from `labelTextColor()`); assignee badge if `t.assignee`; due date badge if `t.due_date`; `.child-count-badge` with `▸ {t.child_count} subtask(s)` when `t.child_count > 0`; `.task-archive-btn` button only when `t.status === 'done' && !t.archived` (archive handler PUTs task with `archived: true` and existing title/status/description per D033); adds `archived-card` CSS class when `t.archived`; no drag events (S04). Card click calls `openModal(t)` (function defined in App, passed as prop or via a signal). (3) Write `KanbanBoard.tsx`: renders `<div id="kanban-area">` with `<KanbanColumn>` for each of `['planning', 'in_progress', 'testing', 'done']`; passes filtered tasks by status from `tasks.value`. (4) Update `App.tsx`: add `modalTask` signal (type `Task | null`, init `null`); render `<KanbanBoard />` in main area; add modal stub: `<div id="modal-overlay" style={{display: modalTask.value ? 'flex' : 'none'}}><div id="modal"><input id="modal-title" value={modalTask.value?.title ?? ''} /><button id="modal-save">Save</button><button id="modal-close" onClick={() => { modalTask.value = null; }}>✕</button></div></div>`; wire `openModal` to set `modalTask.value`. Pass `openModal` to `TaskCard` via `KanbanColumn` or export via a module-level signal. (5) Wire `loadTasks()` in `state.ts` to also respect `showArchived.value` (append `?include_archived=true` when true).
  - Verify: `cd web && npm run build` exits 0. Then: `npx playwright test kanban-columns.spec.ts project-list.spec.ts project-switch.spec.ts session-create-delete.spec.ts task-quick-create.spec.ts archive-toggle.spec.ts subtask-badge.spec.ts task-modal-open.spec.ts` — all pass.
  - Done when: All 8 E2E tests pass green; `npm run build` exits 0 with zero lint warnings.

## Files Likely Touched

- `web/package.json`
- `web/src/main.tsx`
- `web/src/styles.css` (new)
- `web/src/types.ts` (new)
- `web/src/api.ts` (new)
- `web/src/state.ts` (new)
- `web/src/components/App.tsx` (rewrite)
- `web/src/components/Sidebar.tsx` (new)
- `web/src/components/SessionPanel.tsx` (new)
- `web/src/components/BoardHeader.tsx` (new)
- `web/src/components/KanbanBoard.tsx` (new)
- `web/src/components/KanbanColumn.tsx` (new)
- `web/src/components/TaskCard.tsx` (new)
