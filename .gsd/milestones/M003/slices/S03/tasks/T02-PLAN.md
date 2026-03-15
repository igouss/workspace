---
estimated_steps: 5
estimated_files: 5
---

# T02: Sidebar shell — App, Sidebar, SessionPanel, BoardHeader

**Slice:** S03 — Core Layout Components
**Milestone:** M003

## Description

Build the App layout shell and the left-side components: Sidebar (project list + tabs), SessionPanel (session CRUD), and BoardHeader (project title, quick-create form, archive toggle). These are all DOM nodes above the kanban board — independently buildable and directly tested by the project-list, project-switch, session-create-delete, and task-quick-create E2E tests.

## Steps

1. Create `web/src/components/` directory.

2. Write `web/src/components/Sidebar.tsx`:
   - Renders `<aside id="sidebar">` with `#sidebar-header` (containing `#app-title` "Workspace Manager") and a tab bar (two buttons: "Board" sets `showGSD.value = false`, "GSD" sets `showGSD.value = true`)
   - `#project-list` div: maps `projects.value` to `<div class="project-item" data-name={p.name} onClick={() => switchProject(p.name)}>`. Active item gets `active` class when `p.name === activeProject.value`. Show `.project-empty` text if `projects.value.length === 0`.
   - Renders `<SessionPanel />` at the bottom of the sidebar (inside `#sidebar`)
   - Imports: `activeProject`, `projects`, `showGSD`, `switchProject` from `../state`

3. Write `web/src/components/SessionPanel.tsx`:
   - Renders `<div id="session-panel">` with `#session-panel-header` label and `#session-create-form` (form element with `#session-name-input` input and a submit button)
   - On form submit: calls `createSession(activeProject.value!, name)` then `loadSessions()`; clears the input via `useState` local state
   - `#session-list`: maps `sessions.value` to `.session-card` items, each containing `.session-name-label` (session.name) and `.session-del-btn` button
   - Delete handler: calls `deleteSession(activeProject.value!, session.name)` then `loadSessions()`
   - Session name is a link to `ttyd` iframe: `href="/ttyd/${slug}_${session.name}"` (use the same slug logic as the monolith — lowercase + replace `[^a-z0-9]+` with `_`)
   - Hides panel (or returns null) when `activeProject.value === null`
   - Uses `useState` for the session name input value

4. Write `web/src/components/BoardHeader.tsx`:
   - Renders `<div id="board-header">` (only when `activeProject.value !== null`)
   - `<h2 id="board-project-title">{activeProject.value}</h2>`
   - `<form id="task-create-form" onSubmit={handleCreate}>` containing `<input id="task-title-input" />` and a submit button
   - Submit handler: calls `createTask(activeProject.value!, titleInput, 'planning')` then `loadTasks()`; clears input via `useState`
   - `<button id="archive-toggle" onClick={handleToggle}>` — toggles `showArchived.value` and calls `loadTasks()`; button text changes between "Show Archived" / "Hide Archived"
   - Uses `useState` for the title input value

5. Update `web/src/App.tsx` (layout shell, no modal yet):
   - Calls `loadProjects()` and `loadUsers()` in `useEffect` on mount (empty dep array)
   - Renders `<div id="app">` with `<Sidebar />` and `<main id="main">` containing `<BoardHeader />` and a `<div id="kanban-area">` placeholder (kanban components added in T03)
   - Imports from `preact/hooks`: `useEffect`
   - Imports `loadProjects`, `loadUsers` from `../state`

## Must-Haves

- [ ] `Sidebar.tsx` renders `#project-list` with `.project-item[data-name]` items; active item has `active` class
- [ ] `SessionPanel.tsx` renders `#session-name-input`, `#session-list`, `.session-card`, `.session-name-label`, `.session-del-btn`
- [ ] `BoardHeader.tsx` renders `#board-project-title`, `#task-create-form`, `#task-title-input`, `#archive-toggle`
- [ ] `App.tsx` calls `loadProjects()` on mount
- [ ] `npm run build` exits 0 after all changes — no TypeScript errors, no lint warnings

## Observability Impact

**What signals change:** After this task, the following runtime signals become observable:
- `projects.value` populates on mount when `loadProjects()` fires — inspect via `window.__state.projects` pattern or DevTools
- `activeProject.value` changes when a `.project-item` is clicked — confirms `switchProject()` wired correctly
- `sessions.value` updates when session is created/deleted via `SessionPanel` form/buttons
- `showArchived.value` flips when `#archive-toggle` is clicked — triggers `loadTasks()` re-fetch

**How a future agent inspects this task:**
- `curl -s http://localhost:7690/workspace | grep -E 'id="project-list"|id="session-panel"|id="board-header"'` — confirms rendered HTML IDs in the served Vite bundle
- `curl -s http://localhost:7690/workspace | grep 'id="app"'` — confirms App renders outer `#app` container
- Browser DevTools → Console: `document.querySelectorAll('.project-item')` shows populated project list
- Browser DevTools → Console: `document.querySelectorAll('.session-card')` shows sessions after project select

**Visible failure states:**
- `npm run build` TypeScript errors — means import paths wrong or state.ts exports missing
- `#project-list` empty at runtime — means `loadProjects()` not called on mount or API at `:7690` unreachable
- `#session-panel` not rendered — means `activeProject.value === null` (expected before project selected)
- `createSession` / `deleteSession` throws in console — means API error surfaced from `req<T>()`


# exits 0

# Start server and check rendered HTML:
# curl http://localhost:7690/workspace?project=workspace | grep 'project-list'
# (or run partial E2E to verify — full E2E pass is T03's done condition)
```

## Inputs

- `web/src/state.ts` (T01) — `activeProject`, `projects`, `sessions`, `showGSD`, `showArchived`, `switchProject`, `loadProjects`, `loadSessions`, `loadTasks`, `loadUsers`
- `web/src/api.ts` (T01) — `createSession`, `deleteSession`, `createTask`
- `web/src/types.ts` (T01) — `Project`, `Session` types
- Monolith HTML structure (`git show 1c13e67:web/index.html` lines 649–900) — for #sidebar, #session-panel, #board-header DOM structure reference

## Expected Output

- `web/src/components/Sidebar.tsx` — ~60 lines
- `web/src/components/SessionPanel.tsx` — ~70 lines
- `web/src/components/BoardHeader.tsx` — ~60 lines
- `web/src/components/App.tsx` — ~40 lines (shell; will be extended in T03)
