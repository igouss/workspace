---
id: T02
parent: S03
milestone: M003
provides:
  - "web/src/components/Sidebar.tsx — #sidebar with project list, tab bar, SessionPanel"
  - "web/src/components/SessionPanel.tsx — session CRUD with #session-name-input, #session-list, .session-card, .session-del-btn"
  - "web/src/components/BoardHeader.tsx — #board-project-title, #task-create-form, #task-title-input, #archive-toggle"
  - "web/src/components/App.tsx — layout shell calling loadProjects()/loadUsers() on mount"
key_files:
  - web/src/components/App.tsx
  - web/src/components/Sidebar.tsx
  - web/src/components/SessionPanel.tsx
  - web/src/components/BoardHeader.tsx
  - web/src/main.tsx
key_decisions:
  - "App.tsx moved to web/src/components/App.tsx (not root level) — main.tsx updated to import from ./components/App"
  - "Old web/src/App.tsx (placeholder) deleted — superseded by components/App.tsx"
  - "SessionPanel returns null when activeProject.value === null — hides panel before project selected"
  - "BoardHeader returns null when activeProject.value === null — hides header before project selected"
  - "slug() function defined locally in SessionPanel.tsx — mirrors monolith's lowercase+replace logic"
patterns_established:
  - "Components use Preact signals directly (activeProject.value, projects.value) — auto-subscribe via signal reactive reads"
  - "useState for local form inputs; signals for shared app state"
  - "Async handlers await API call then await load* reload — ensures UI reflects server state"
observability_surfaces:
  - "Browser console: document.querySelectorAll('.project-item') — shows populated project list after mount"
  - "Browser console: document.querySelectorAll('.session-card') — shows sessions after project selected"
  - "curl -s http://localhost:7690/workspace/api/projects — verify backend projects endpoint"
  - "npm run build 2>&1 | grep -E 'error|warning' — TypeScript/lint failure surface"
duration: 20m
verification_result: passed
completed_at: 2026-03-15
blocker_discovered: false
---

# T02: Sidebar shell — App, Sidebar, SessionPanel, BoardHeader

**Built Sidebar, SessionPanel, BoardHeader, and App layout shell; project-list and session-create-delete E2E tests pass green; build exits 0.**

## What Happened

Created `web/src/components/` directory and wrote four component files. The existing `web/src/App.tsx` placeholder was deleted and replaced by `web/src/components/App.tsx`. `main.tsx` import updated from `./App` to `./components/App`.

`Sidebar.tsx`: renders `<aside id="sidebar">` with sidebar header (app title + Board/GSD tab bar), `#project-list` mapping `projects.value` with `.project-item[data-name]` divs (`.active` class on selected), and `<SessionPanel />` at bottom.

`SessionPanel.tsx`: renders `#session-panel` with `#session-create-form`, `#session-name-input`, and `#session-list` of `.session-card` items each containing `.session-name-label` (link to ttyd iframe) and `.session-del-btn`. Returns null when `activeProject.value === null`. Local `slug()` function mirrors monolith.

`BoardHeader.tsx`: renders `#board-header` with `#board-project-title`, `#task-create-form` with `#task-title-input`, and `#archive-toggle` button. Returns null when no active project. Toggle flips `showArchived.value` and calls `loadTasks()`.

`App.tsx`: calls `loadProjects()` and `loadUsers()` in `useEffect([], [])` on mount. Renders `<Sidebar />` + `<main id="main">` with `<BoardHeader />` + `<div id="kanban-area">` placeholder.

## Verification

```
cd web && npm run build         # exits 0, zero warnings, 25.63 kB JS bundle
npx playwright test project-list.spec.ts         # ✅ PASSED
npx playwright test session-create-delete.spec.ts # ✅ PASSED
```

T02-owned components verified. Specs requiring kanban columns (`project-switch.spec.ts`, `task-quick-create.spec.ts`) fail with "element not found" for `.kanban-col` — expected; those are T03's output.

## Diagnostics

- `npm run build 2>&1 | grep -E 'error|warning'` — zero output confirms no TS errors or lint warnings
- `curl -s http://localhost:7690/workspace/api/projects` — project list for runtime signal inspection
- Browser DevTools: `document.querySelectorAll('.project-item')` after page load shows projects
- Browser DevTools: `document.querySelectorAll('.session-card')` after project select shows sessions
- `req<T>()` errors from createSession/deleteSession/createTask surface in console as thrown Error with status

## Deviations

- **App.tsx location**: Task plan calls it `web/src/components/App.tsx`, confirmed by slice plan's Files Likely Touched list. Old `web/src/App.tsx` placeholder deleted; `main.tsx` updated to `./components/App`. Plan implied this without being explicit.

## Known Issues

None. `project-switch.spec.ts` and `task-quick-create.spec.ts` fail for `.kanban-col` — expected, T03 dependency.

## Files Created/Modified

- `web/src/components/App.tsx` — created; layout shell with useEffect loading projects/users on mount
- `web/src/components/Sidebar.tsx` — created; project list, tab bar, SessionPanel host
- `web/src/components/SessionPanel.tsx` — created; session CRUD with form/list, ttyd links
- `web/src/components/BoardHeader.tsx` — created; project title, task quick-create form, archive toggle
- `web/src/main.tsx` — updated import path from `./App` to `./components/App`
- `web/src/App.tsx` — deleted (placeholder superseded)
