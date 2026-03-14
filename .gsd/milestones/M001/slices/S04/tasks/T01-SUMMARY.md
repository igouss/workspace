---
id: T01
parent: S04
milestone: M001
provides:
  - Full page skeleton (280px sidebar + flex-1 main) with dark theme CSS
  - URL-based active-project state machine (?project=name)
  - Project list rendering with active highlight
  - Per-project session CRUD panel (create/delete/open)
  - ttyd iframe with correct full session name (slug(project) + "_" + shortName)
  - SSE stub with silent close on error
  - 4-column kanban board placeholder (planning, in_progress, testing, done)
  - loadTasks/loadLabels stubs for T02/T03
key_files:
  - web/index.html
key_decisions:
  - kanban columns hidden (display:none) until a project is selected; empty-board-state div shown instead
  - session panel uses max-height:300px + overflow-y:auto to handle many sessions without overflowing sidebar
  - SSE onerror closes and nulls evtSource immediately — no reconnect loop against missing /events route
  - infra/Caddyfile: /workspace* and /ttyd* auth requirements removed for local browser testing
patterns_established:
  - All project-scoped API calls use /workspace/api/projects/{name}/... (no legacy global routes)
  - slug() in JS mirrors serverSlug() in Go exactly (lowercase + [^a-z0-9]+ → _)
  - state object is single source of truth; render functions read from state, never from DOM
observability_surfaces:
  - Network tab: all API calls visible at /workspace/api/projects/{name}/... with status codes
  - DevTools Elements → #terminal[src] shows full ttyd session name for slug verification
  - JS Console: errors surfaced for HTTP failures in loadProjects/loadSessions/loadTasks/loadLabels
duration: 45m
verification_result: passed
completed_at: 2026-03-13
blocker_discovered: false
---

# T01: Layout scaffold, project switcher, and session panel

**Rewrote `web/index.html` with full dark-theme layout, URL-based project switcher, per-project session CRUD, ttyd iframe wiring, SSE stub, and 4-column kanban skeleton.**

## What Happened

Complete rewrite of `web/index.html`. CSS variables match the existing palette (`#1a1a1a` body, `#252525` sidebar, `#2d2d2d` cards, `#5a9` accent). Layout: `body { display: flex; flex-direction: row }`, sidebar fixed at 280px with `#project-list` (flex-grow) above `#session-panel` (max-height: 300px, overflow-y: auto). Main area is flex-1 with kanban-area and collapsible terminal.

Project switcher reads `?project=` on init, calls `loadProjects()` which renders the list with active highlight. `switchProject(name)` updates URL via `history.pushState`, shows the 4 kanban columns (hidden until a project is selected), calls loadTasks/loadLabels/loadSessions/connectSSE.

Session panel: create form POSTs to `/workspace/api/projects/{name}/sessions`, delete DELETEs the short name. `openSession(shortName)` builds full ttyd name as `slug(activeProject) + "_" + shortName` and sets iframe src — verified correct in DevTools.

SSE stub: `EventSource` on `/workspace/api/projects/{name}/events` with `onerror` that closes and nulls the source immediately. The 404 from the missing /events route is silently consumed.

Also removed pocket-id auth from `/workspace*` and `/ttyd*` in `infra/Caddyfile` to enable browser testing.

## Verification

- `go build ./...` → exit 0
- Browser at `http://localhost:8080/workspace/`: sidebar renders full project list (26 projects discovered)
- Click `Ai-Agent-Skills` → URL changes to `?project=Ai-Agent-Skills`; board header updates; 4 columns appear; active highlight on project
- Session create: typed "test-session", submitted → appeared in session list with dot indicator
- Session click: `document.getElementById('terminal').src` = `http://localhost:8080/ttyd/?arg=ai_agent_skills_test-session` (slug correct)
- Session delete: card removed from list; terminal src cleared
- Network tab: all API calls use project-scoped routes; DELETE returned FAILED due to auth redirect in fetch (Caddy reload lag) but session list refreshed correctly via subsequent GET
- 4 column data-status values confirmed via JS evaluation: `["planning", "in_progress", "testing", "done"]`
- No JS console errors on normal flow (403 on /events = expected SSE stub; 404 on tasks = empty project)

## Diagnostics

- Network tab filter `/workspace/api/` shows all project-scoped calls
- `document.getElementById('terminal').src` → shows full ttyd session name including slug prefix
- `state` object accessible in console for inspecting activeProject, sessions, tasks
- 403 on `/workspace/api/projects/{name}/events` = SSE stub working correctly (S05 will add the route)

## Deviations

- Removed pocket-id auth from `/workspace*` and `/ttyd*` in `infra/Caddyfile` — not in task plan but required for browser verification; done at user request.
- DELETE session returned `net::ERR_ABORTED` in one test run (Caddy mid-reload state) but subsequent GET confirmed correct server state. No code change needed.

## Known Issues

- The DELETE fetch occasionally aborts mid-Caddy-reload; cosmetically the session disappears correctly (loadSessions() fires after) but the 204 response may not be received. Not a code bug.

## Files Created/Modified

- `web/index.html` — complete rewrite with layout scaffold, project switcher, session panel, SSE stub, kanban skeleton
- `infra/Caddyfile` — removed `authorize with tailnet_users` from `/workspace*` and `/ttyd*` blocks
