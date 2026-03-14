# S04: Frontend v2

**Goal:** Complete rewrite of `web/index.html` — project switcher, full kanban board with dual-mode drag-and-drop, card detail modal (markdown + assignee + labels + due date), and per-project terminal sessions. The app behaves like a real product.

**Demo:** Open the app in a browser. Select a project from the sidebar. Create a task, drag it within a column to reorder (PATCH /position fires), drag it to another column (status changes via PUT). Open a card — edit the title, write markdown in the description, assign a user, add a label, set a due date, save. Close the modal. All changes persist. Session panel at the bottom of the sidebar shows project-scoped sessions with working ttyd iframes.

## Must-Haves

- Project switcher sidebar: lists discovered git repos, click to switch, updates URL `?project=name`
- Per-project session panel: create/delete sessions, click to open ttyd iframe using full slug name
- Kanban board: 4 fixed columns (planning, in_progress, testing, done), tasks bucketed by status
- Within-column drag reorder: `PATCH /position` fires with correct `before_id`/`after_id`
- Cross-column drag: status change via `PUT /tasks/:id`, no position PATCH
- Card detail modal: title input, description textarea + live markdown preview, status select, assignee picker, label chips, due date input, save (PUT), delete (DELETE + close)
- Markdown micro-renderer: ~80 lines inline, handles headers/bold/italic/lists/code blocks/inline code; `escapeHtml` runs first (XSS safe)
- SSE stub: `EventSource` on `/workspace/api/projects/:name/events` wired with silent close on 404/error
- No polling: all state driven by explicit user actions + SSE stub
- All API calls use project-scoped routes (no legacy `/workspace/api/sessions` or `/workspace/api/tasks`)

## Proof Level

- This slice proves: final-assembly (full browser flow end-to-end)
- Real runtime required: yes (browser + live Go server)
- Human/UAT required: yes (drag-and-drop, modal, markdown preview require visual verification)

## Verification

- `go test ./...` still green after S04 (no Go changes, but confirm nothing broken)
- Browser: navigate to `http://localhost:8080/workspace/?project=workspace` — board renders, no JS errors in console
- Browser: create a task → card appears in Planning column
- Browser: drag card within column → `PATCH .../position` returns 204, order changes
- Browser: drag card to different column → `PUT .../tasks/:id` fires, status updates
- Browser: open card modal → markdown preview renders bold text; save → card title updates on board
- Browser: create a session in session panel → session appears; click → ttyd iframe loads with correct full session name
- S04-RESEARCH.md risk retired: "Markdown rendering → bold, italic, lists, code blocks rendered in-browser"

## Observability / Diagnostics

- Runtime signals: browser DevTools Network tab — all API calls visible with status codes; Console tab — zero errors on normal flow
- Inspection surfaces: `GET /workspace/api/projects/:name/tasks` returns task array (curl or DevTools); `GET /workspace/api/projects` confirms project list
- Failure visibility: JS errors in console pinpoint broken handler; 4xx/5xx in Network tab localize API wiring bugs
- Redaction constraints: none

## Integration Closure

- Upstream surfaces consumed: all 13 API routes from S01–S03 (projects, tasks, labels, users, sessions, position PATCH, send, delete)
- New wiring introduced: `web/index.html` complete rewrite — consumes entire S01–S03 API surface; SSE stub wired for S05 activation
- What remains before milestone is usable end-to-end: S05 SSE broker (live multi-tab updates)

## Tasks

- [x] **T01: Layout scaffold, project switcher, and session panel** `est:90m`
  - Why: Establishes the page skeleton (sidebar + main), URL-based project state machine, project list rendering, session CRUD panel, and SSE stub. Everything downstream depends on the active-project state machine being correct.
  - Files: `web/index.html`
  - Do: Full rewrite of the HTML file. Sections in order: (1) CSS — dark theme variables (`#1a1a1a` bg, `#2d2d2d` cards, `#5a9` accent), flex layout (280px sidebar + flex-1 main), project-item styles, session-card styles, kanban column/card stubs, modal overlay stub; (2) JS state object (`activeProject`, `projects`, `tasks`, `labels`, `users`, `sessions`, `currentSession`); (3) `slug(s)` function (lowercase + `[^a-z0-9]+` → `_`); (4) `escapeHtml(s)` utility; (5) `loadProjects()` → GET `/workspace/api/projects?active={name}`, render sidebar project list with active highlight, call `switchProject(name)` on click; (6) `switchProject(name)` → update `?project=name` URL param, update state, call `loadTasks()` + `loadLabels()` + `loadSessions()` + `connectSSE()`; (7) `loadSessions()` → GET sessions, render session panel (create form + list with delete buttons + click-to-open-iframe); (8) session create: POST, reload list; (9) session delete: DELETE, reload list; (10) session click: build full ttyd URL as `/ttyd/?arg={slug(activeProject)}_{shortName}`, load in `<iframe id="terminal">`; (11) `connectSSE(projectName)` with silent-close error handler per research spec; (12) kanban board placeholder (`<div id="kanban-board">`) with 4 column divs; (13) `init()` on DOMContentLoaded: read `?project=` from URL, `loadProjects()`, if project set call `loadUsers()` + `switchProject()`; blank state div "← select a project" when no project.
  - Verify: `go build ./...` exits 0. Open browser at `http://localhost:8080/workspace/` — sidebar shows project list; click a project → URL updates to `?project=name`; session panel renders; creating a session shows it in the list; ttyd iframe loads on session click (inspect Network tab for correct full session name in URL).
  - Done when: Project switcher navigates between projects updating URL; session CRUD functional; board area shows 4 empty columns; no JS console errors on normal flow.

- [x] **T02: Kanban board rendering and dual-mode drag-and-drop** `est:90m`
  - Why: Core product interaction — board renders tasks bucketed by status, within-column reorder fires PATCH /position with correct before_id/after_id, cross-column drop fires PUT for status change.
  - Files: `web/index.html`
  - Do: (1) `loadTasks()` → GET `/workspace/api/projects/{name}/tasks`, store in `state.tasks`, call `renderBoard()`; (2) `renderBoard()` — bucket tasks by status, sort each bucket by `position`, render `.task-card` elements with title, truncated description (2 lines), label color chips, assignee initials if set, due date badge if set; each card has `draggable="true"`, `data-id`, `data-status`; (3) quick-create form in board header: title input + status select + Add button → POST task, reload; (4) drag-and-drop state vars: `dragId`, `dragSourceStatus`; (5) `dragstart` on card: set `dragId`, `dragSourceStatus`, add `.dragging` class; `dragend`: remove class, clear vars; (6) **Cross-column drop**: `dragover` on `.kanban-cards` container → `preventDefault()`, add `.drag-over` to column; `dragleave` → remove class; `drop` on `.kanban-col` container — if `dragSourceStatus !== targetStatus`: PUT `/tasks/:id` with `{status: targetStatus}`, reload board. No PATCH. (7) **Within-column reorder**: `dragover` on individual `.task-card` elements — compute upper/lower half using `e.clientY` vs `card.getBoundingClientRect()` midpoint; toggle class `drag-above` / `drag-below` on card; store `dropTargetId` and `dropHalf`; (8) `drop` on `.task-card` — if `dragSourceStatus === targetColStatus`: compute `before_id`/`after_id` from DOM order (get sorted cards in column, find drop position); PATCH `/tasks/:id/position` with `{before_id, after_id}`, reload board; (9) CSS for `.drag-above` (2px top border, accent color) and `.drag-below` (2px bottom border); `.drag-over` column outline; (10) card click → `openModal(taskId)` stub (wired in T03); (11) card delete button: DELETE, reload; (12) card send button: POST `/tasks/:id/send` with `{session: state.currentSession}` — disabled/hidden if no session selected.
  - Verify: Reload board in browser with tasks loaded. Drag a card to a different column — Network tab shows `PUT .../tasks/:id` with correct status, card appears in new column after reload. Drag a card within a column — Network tab shows `PATCH .../tasks/:id/position` with non-null `before_id` or `after_id`, position persists on reload. No console errors.
  - Done when: All 4 columns render tasks correctly; within-column PATCH fires with correct before_id/after_id for all 4 reposition cases (prepend, append, middle, both-null); cross-column PUT fires with correct status; drag visual indicators (insertion line, column highlight) appear correctly.

- [x] **T03: Card detail modal, markdown renderer, label management** `est:90m`
  - Why: Closes R006 (card detail modal) and R008 (label UI). The backend for all of this exists since S03; this task wires the full modal form to PUT/DELETE and builds the markdown micro-renderer.
  - Files: `web/index.html`
  - Do: (1) `renderMarkdown(md)` — per research spec: `escapeHtml` first, then code blocks, inline code, headers (h3→h1), bold, italic, unordered lists with `<ul>` wrap, double-newline → `</p><p>`, wrap in `<p>`; (2) modal HTML: fixed overlay `#modal-overlay` (hidden by default), inner `#modal` div with: title `<input>`, status `<select>` (4 options), assignee `<select>` (populated from `state.users`, "Unassigned" option), description `<textarea>` + `#md-preview` div side-by-side, due date `<input type="date">`, labels section (chip list with checkboxes, "New label" form with name input + color `<input type="color">` + Add button), Save button, Delete button, close `×`; (3) `openModal(taskId)` — find task in `state.tasks`, populate all fields; populate assignee select from `state.users`; populate label checkboxes from `state.labels` with task's current labels pre-checked; wire textarea `input` event → `renderMarkdown()` → update preview; (4) `saveModal()` — collect all field values; build PUT body: `{title, description, status, assignee_id: id|null, due_date: str|null, label_ids: [selected ids]}`; PUT `/tasks/:id`; reload tasks; close modal; (5) `deleteFromModal()` — DELETE `/tasks/:id`; reload; close; (6) "New label" form in modal: POST `/projects/:name/labels` with `{name, color}`; on 409 show inline error "label already exists"; on 201 reload `state.labels`, re-render label chips in modal with new label; (7) `loadUsers()` — GET `/workspace/api/users`, store in `state.users` (call once on init); `loadLabels()` — GET `/workspace/api/projects/:name/labels`, store in `state.labels`; (8) modal CSS: overlay backdrop `rgba(0,0,0,0.7)`, modal panel max-width 720px, description + preview in flex row each 50%, label chip styles (colored dot + name, checkbox hidden), color swatch in label list; (9) close modal on overlay click or Escape key; (10) verify markdown proof: render a description with `**bold**`, `*italic*`, `- list item`, `` `code` ``, `# header` — all render correctly in preview.
  - Verify: Open modal for a card — all fields populate from task data. Type `**bold**` in description — preview shows `<strong>bold</strong>` rendered. Set assignee, add a label, set due date, save — PUT fires with correct body, card on board shows updated title and label chips. Create a new label in modal — label appears in chip list immediately. Delete a task from modal — card disappears from board. Markdown proof: bold, italic, lists, code blocks all render (retires S04 proof risk from roadmap).
  - Done when: Full modal flow works end-to-end; markdown renders all 6 patterns; label create/assign/clear all work; `label_ids: []` (not null) sent on save; PUT body never sends `label_ids: null`; `go test ./...` still green.

## Files Likely Touched

- `web/index.html` — complete rewrite (all 3 tasks modify this file incrementally)
