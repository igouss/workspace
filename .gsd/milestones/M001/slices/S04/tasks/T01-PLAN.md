---
estimated_steps: 13
estimated_files: 1
---

# T01: Layout scaffold, project switcher, and session panel

**Slice:** S04 — Frontend v2
**Milestone:** M001

## Description

Complete rewrite of `web/index.html` — establishes the full page skeleton (280px sidebar + flex-1 main), the URL-based active-project state machine, project list rendering, session CRUD panel with ttyd iframe integration, SSE stub, and 4-column kanban board placeholder. All downstream tasks (T02, T03) build on top of this structure without restructuring it. The project switcher is the foundational interaction — every other feature in S04 depends on knowing which project is active.

## Steps

1. Replace the entire `<style>` block with the new dark-theme CSS. Variables: `#1a1a1a` body background, `#252525` sidebar, `#2d2d2d` cards, `#333` borders, `#5a9` accent, `#e0e0e0` text. Layout: `body { display: flex; flex-direction: row; height: 100vh; }`. Sidebar: `280px` fixed width, flex column, border-right. Inside sidebar: `#project-list` (flex-grow, overflow-y: auto) above `#session-panel` (fixed-height bottom section, `max-height: 300px; overflow-y: auto`). Main area: flex-1, flex column. Board area: flex-1. Terminal area: collapsible, border-top. Add all component styles: `.project-item` (hover + `.active` state), `.session-card` (same structure as existing), `.kanban-col`, `.kanban-col-header` (color-coded top borders per status), `.kanban-cards`, `.task-card` stubs, modal overlay stub.

2. Replace the `<body>` HTML. Sidebar structure:
   ```html
   <div id="sidebar">
     <div id="sidebar-header"><span id="app-title">Workspace</span></div>
     <div id="project-list"></div>
     <div id="session-panel">
       <div id="session-panel-header">Sessions</div>
       <form id="session-create-form">...</form>
       <div id="session-list"></div>
     </div>
   </div>
   <div id="main">
     <div id="kanban-area">
       <div id="board-header">...</div>
       <div id="kanban-board">
         <div class="kanban-col" data-status="planning">...</div>
         <div class="kanban-col" data-status="in_progress">...</div>
         <div class="kanban-col" data-status="testing">...</div>
         <div class="kanban-col" data-status="done">...</div>
       </div>
     </div>
     <div id="terminal-area" class="collapsed">
       <div id="terminal-bar">...</div>
       <div id="terminal-wrap"><iframe id="terminal" src=""></iframe></div>
     </div>
   </div>
   <div id="modal-overlay" style="display:none"></div>
   ```

3. Write JS state object at top of `<script>`:
   ```js
   const state = {
     activeProject: null,
     projects: [],
     tasks: [],
     labels: [],
     users: [],
     sessions: [],
     currentSession: null,
   };
   ```

4. Implement `slug(s)` — `s.toLowerCase().replace(/[^a-z0-9]+/g, '_')`. Implement `escapeHtml(s)` — replace `&`, `<`, `>`, `"`, `'` with HTML entities. These are pure utility functions with no side effects.

5. Implement `loadProjects()`: fetch `GET /workspace/api/projects?active={state.activeProject||''}`. On success: `state.projects = data`. Call `renderProjectList()`. `renderProjectList()` builds project-item divs — each with `data-name`, click handler calls `switchProject(name)`, `.active` class when `p.name === state.activeProject`. Show "No projects found" if empty array.

6. Implement `switchProject(name)`: set `state.activeProject = name`. Update URL: `const u = new URL(location.href); u.searchParams.set('project', name); history.pushState({}, '', u)`. Update project list highlight (call `renderProjectList()`). Update board header title. Then call: `loadTasks()` (stub that renders empty columns for now — T02 will fill this in), `loadLabels()`, `loadSessions()`, `connectSSE(name)`.

7. Implement `loadSessions()`: fetch `GET /workspace/api/projects/{name}/sessions`. On success: `state.sessions = data`. Call `renderSessionPanel()`. `renderSessionPanel()` builds session cards — each shows session name, attached/detached dot, delete button. Clicking a session card: set `state.currentSession = session.name`, update active styling, open ttyd iframe. If no project is active, render empty state.

8. Implement session create: form `onsubmit` → POST `{name: inputValue}` to `/workspace/api/projects/{name}/sessions`; on 201 clear input, call `loadSessions()`.

9. Implement session delete: DELETE `/workspace/api/projects/{name}/sessions/{shortName}` → on 204 call `loadSessions()`.

10. Implement ttyd open: `openSession(shortName)` → build full name: `slug(state.activeProject) + '_' + shortName`; set `document.getElementById('terminal').src = '/ttyd/?arg=' + encodeURIComponent(fullName)`; expand terminal area (remove `.collapsed`); update `state.currentSession = shortName`.

11. Implement `connectSSE(projectName)`:
    ```js
    let evtSource = null;
    function connectSSE(projectName) {
      if (evtSource) evtSource.close();
      evtSource = new EventSource(`/workspace/api/projects/${encodeURIComponent(projectName)}/events`);
      evtSource.onmessage = (e) => {
        const evt = JSON.parse(e.data);
        if (evt.type === 'task_created' || evt.type === 'task_updated' || evt.type === 'task_deleted') {
          loadTasks(projectName);
        }
      };
      evtSource.onerror = () => { evtSource.close(); evtSource = null; };
    }
    ```

12. Implement `init()` on DOMContentLoaded: read `?project=` from `location.search`. If present, set `state.activeProject`. Call `loadProjects()`. If project set, also call `loadUsers()` (stub for now: `state.users = []`) and `switchProject(state.activeProject)`. Add blank state div in kanban-board: "← select a project" visible when `state.activeProject` is null. Wire terminal bar toggle click.

13. Implement `loadTasks()` and `loadLabels()` as stubs that will be filled in T02/T03: `loadTasks()` fetches the tasks endpoint and stores in `state.tasks` but only calls a stub `renderBoard()` that does nothing yet; `loadLabels()` fetches labels, stores in `state.labels`.

## Must-Haves

- [ ] CSS layout: sidebar 280px fixed, main flex-1, session panel at bottom of sidebar with max-height + overflow-y: auto
- [ ] `slug(s)` matches server's `serverSlug()`: lowercase + `[^a-z0-9]+` → `_`
- [ ] Project list renders from API, click switches project + updates `?project=` URL param
- [ ] Session create/delete work against project-scoped API routes
- [ ] ttyd iframe URL uses FULL session name: `slug(projectName) + '_' + shortSessionName`
- [ ] SSE stub silently closes on error (no reconnect loop)
- [ ] Terminal collapse/expand works
- [ ] 4 kanban column divs present in DOM with correct `data-status` values

## Verification

- `go build ./...` exits 0
- Open browser at `http://localhost:8080/workspace/` → sidebar renders with project list
- Click a project → URL changes to `?project={name}`; board header updates; session panel appears
- Create a session → appears in session list; click it → ttyd iframe `src` attribute contains `slug(projectName) + '_' + sessionName` (inspect in DevTools Elements)
- Delete a session → removed from list
- No JS console errors on any of the above interactions
- Network tab: all API calls use project-scoped URLs (no calls to legacy `/workspace/api/sessions`)

## Observability Impact

- Signals added/changed: all API calls visible in Network tab; JS errors in Console
- How a future agent inspects this: DevTools Network filter for `/workspace/api/` shows all calls with status; DevTools Elements → `#terminal[src]` shows full ttyd session name
- Failure state exposed: 404 on session calls = wrong project name in URL; ttyd wrong session = slug mismatch

## Inputs

- `web/index.html` — existing file to be replaced; keep CSS color variables and existing drag/card styles as reference for color palette only
- `internal/server/server.go` — `serverSlug()` logic to replicate as `slug()` in JS
- S04-RESEARCH.md — layout structure, SSE stub code, ttyd full-name reconstruction pattern, `?active=name` vs `?project=name` distinction

## Expected Output

- `web/index.html` — complete rewrite with working project switcher, session panel, SSE stub, 4-column board skeleton; all layout CSS in place for T02/T03 to build on
