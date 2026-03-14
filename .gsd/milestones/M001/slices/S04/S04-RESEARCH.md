# S04 Frontend v2 — Research

**Date:** 2026-03-13

## Summary

S04 is a complete rewrite of `web/index.html`. The backend is fully built (S01–S03 done, all 57 tests green). This slice is pure frontend work — no Go changes needed. The constraint is severe: one HTML file, no npm, no CDN, embedded at build time. The old frontend is a serviceable reference for drag-and-drop mechanics and terminal embedding, but its API calls are all wrong (global vs. project-scoped).

The main complexity comes from three things: (1) within-column drag reorder that computes `before_id`/`after_id` from DOM position and calls PATCH /position, (2) the card detail modal with markdown preview + assignee picker + label chips + due date all wired to the PUT endpoint, and (3) the split-sidebar layout (project list + per-project sessions) coordinated via a URL `?project=name` state machine. Everything else is mechanical API wiring.

The S05 SSE hookup should be stubbed in — wire up an `EventSource` on `GET /workspace/api/projects/:name/events` but don't rely on it working (the broker doesn't exist yet). S05 will activate it.

## Recommendation

Write the new `web/index.html` as a self-contained vanilla JS + CSS file with three conceptual sections: (1) layout + CSS variables for theming, (2) the markdown micro-renderer (inline, ~80 lines), (3) application state machine. No framework, no reactive library. Manage state as a plain JS object and re-render imperatively on change. This matches the existing code style and avoids the complexity of a virtual DOM in a monolith file.

Use the `frontend-design` skill for production-quality CSS — the existing dark theme (`#1a1a1a` background) is the right aesthetic; extend it.

## Don't Hand-Roll

| Problem | Existing Solution | Why Use It |
|---------|------------------|------------|
| Within-column drag indicator | Native HTML5 dragover on card elements | Already used for cross-column; extend with `dragover` listener on each card to show insertion line |
| Terminal embedding | Existing `<iframe src="/ttyd/?arg=...">` pattern | Already proven; just reconstruct full session name with JS slug function |
| Task wire format | Already defined in server.go (`buildTaskJSON`) | Don't invent; match exactly |
| CSS dark theme | Existing `#1a1a1a`/`#2d2d2d`/`#5a9` palette | Reuse; extend for new components |

## Existing Code and Patterns

- `web/index.html` — existing dark theme CSS, drag-and-drop scaffolding, `escapeHtml()` utility, and ttyd iframe pattern. Use as CSS/structure reference; the JS API calls are all wrong and must be replaced.
- `internal/server/server.go` — canonical task JSON shape (`buildTaskJSON`), label shape, user shape. The frontend must match these exactly. Key: `labels` is always `[]`, never null; `assignee` is `{id,login,name}` or `null`.
- `internal/manager/manager.go` — `slug()` function logic: `s.toLower().replace(/[^a-z0-9]+/g, '_')`. The frontend must replicate this in JS to construct full tmux session names for ttyd iframes.
- `internal/server/server.go:handleProjectTaskSend` — session name in POST body must be the SHORT name (no prefix); server adds `serverSlug(projectName)+"_"` internally.

## API Contract (S04 must consume all of these)

```
GET  /workspace/api/projects?active=:name         → [{name, path, active}]
GET  /workspace/api/projects/:name/tasks          → [{id, project_id, title, description,
                                                       status, position, due_date, created_by,
                                                       created_at, updated_at,
                                                       assignee: {id,login,name}|null,
                                                       labels: [{id,name,color}]}]
POST /workspace/api/projects/:name/tasks          → 201 task
PUT  /workspace/api/projects/:name/tasks/:id      → 200 task (label_ids: null=skip, []=clear)
DELETE /workspace/api/projects/:name/tasks/:id    → 204
PATCH /workspace/api/projects/:name/tasks/:id/position → 204 (body: {before_id, after_id})
POST /workspace/api/projects/:name/tasks/:id/send → 204 (body: {session: shortName})
GET  /workspace/api/projects/:name/labels         → [{id, project_id, name, color}]
POST /workspace/api/projects/:name/labels         → 201 label | 409 on duplicate
DELETE /workspace/api/projects/:name/labels/:id   → 204
GET  /workspace/api/users                         → [{id, login, name}]
GET  /workspace/api/projects/:name/sessions       → [{name, created, attached}]
POST /workspace/api/projects/:name/sessions       → 201 session (body: {name, cwd?})
DELETE /workspace/api/projects/:name/sessions/:session → 204
```

**Do not call the old `/workspace/api/sessions` or `/workspace/api/tasks` routes.** Those are legacy and still exist on the server but are single-project only.

## Constraints

- **Single HTML file** — no npm, no webpack, no CDN. Inline all JS and CSS. Embedded via `//go:embed web/index.html` in main.go.
- **Offline/homelab** — zero external requests. Markdown renderer, drag-and-drop, everything must be inline.
- **Active project in URL** — `?project=name`. State lives in the URL, not server-side. The projects API returns `active: true` when you pass `?active=name` to it.
- **ttyd session name reconstruction** — `ListForProject` strips the `{slug}_` prefix before returning sessions. The frontend must reconstruct the full name for the ttyd iframe: `slug(projectName) + "_" + shortSessionName`. JS slug: `s.toLowerCase().replace(/[^a-z0-9]+/g, '_')`.
- **No SSE broker yet** — stub an `EventSource` on `/workspace/api/projects/:name/events` with a reconnect guard, but wrap it so S05 can activate it by adding the server-side route. Don't let a missing `/events` endpoint break the UI.
- **No polling** — the old setInterval every 5s is gone. Drive updates from explicit user actions + SSE (stub). Manual refresh button is acceptable if SSE stub isn't ready.

## Drag-and-Drop Architecture

The old implementation only handles cross-column drops (status change via PUT). S04 must handle **both**:

### Cross-column drop (status change)
- `dragover` on column container → visual indicator
- `drop` on column → call `PUT /tasks/:id` with new status; no position change needed (card appends to end of new column's visual order since position is preserved globally and the column just filters by status)

### Within-column reorder (position change)
- `dragover` on **individual card** elements → show insertion line above/below
- On `drop` over a card: compute `before_id` (card before insertion point) and `after_id` (card after insertion point)
  - If dropped above card X: `before_id = card_before_X.id || null`, `after_id = X.id`
  - If dropped below card X: `before_id = X.id`, `after_id = card_after_X.id || null`
- Call `PATCH /tasks/:id/position` with `{before_id, after_id}`
- **Don't call this for cross-column drops** — it would mess up global ordering

Recommendation: use a CSS class `drag-above` / `drag-below` on hovered cards, determined by whether the drag Y coordinate is in the upper or lower half of the card. Show a 2px colored insertion line.

## Card Detail Modal

The modal must wire to `PUT /projects/:name/tasks/:id`. Fields:
- **Title**: `<input>` — always required
- **Description**: `<textarea>` + live markdown preview panel side-by-side (or toggle)
- **Status**: `<select>` with 4 fixed options
- **Assignee**: `<select>` populated from `GET /users` — option value = user.id, include "Unassigned" option
- **Labels**: checkbox-style chip list populated from `GET /projects/:name/labels` — selected = task's current labels; also a "New label" form (name + color picker)
- **Due date**: `<input type="date">` — value is the due_date string or empty
- **Save**: PUT with all fields; `label_ids: [selected ids]` (explicit empty array clears all labels)
- **Delete**: DELETE then close modal + remove card from board

Important: when the modal opens, fetch fresh task data (`GET /projects/:name/tasks` or cache from last board render). Users array and labels array must be pre-loaded once per project switch.

## Markdown Micro-Renderer

Inline, no CDN. Handles the common cases:

```js
function renderMarkdown(md) {
  if (!md) return '';
  let html = escapeHtml(md);
  // Code blocks (before inline code)
  html = html.replace(/```[\s\S]*?```/g, m => '<pre><code>' + m.slice(3,-3).trim() + '</code></pre>');
  // Inline code
  html = html.replace(/`([^`]+)`/g, '<code>$1</code>');
  // Headers
  html = html.replace(/^### (.+)$/gm, '<h3>$1</h3>');
  html = html.replace(/^## (.+)$/gm, '<h2>$1</h2>');
  html = html.replace(/^# (.+)$/gm, '<h1>$1</h1>');
  // Bold/italic
  html = html.replace(/\*\*(.+?)\*\*/g, '<strong>$1</strong>');
  html = html.replace(/\*(.+?)\*/g, '<em>$1</em>');
  // Unordered lists (simple)
  html = html.replace(/^- (.+)$/gm, '<li>$1</li>');
  html = html.replace(/(<li>.*<\/li>)/s, '<ul>$1</ul>');
  // Paragraphs
  html = html.replace(/\n\n+/g, '</p><p>');
  return '<p>' + html + '</p>';
}
```

Note: `escapeHtml` must run FIRST on the raw markdown text before regex substitutions. Otherwise XSS via `<script>` in descriptions is possible.

## Layout Structure

```
body: flex row
├── #sidebar (280px fixed)
│   ├── #project-list (scrollable, top)
│   │   └── .project-item (click → switch project, active highlighted)
│   └── #session-panel (fixed height at bottom)
│       ├── session create form
│       └── session list (scoped to active project)
└── #main (flex-1)
    ├── #kanban-area (flex-1)
    │   ├── #board-header (project name + "Add task" quick form or button)
    │   └── #kanban-board (4 columns)
    │       └── .kanban-col → .kanban-cards → .task-card
    └── #terminal-area (collapsible, same as before)
        └── <iframe src="/ttyd/?arg={slug(project)}_{session}">
```

## State Machine

```js
const state = {
  activeProject: null,  // string name, from URL ?project=
  projects: [],
  tasks: [],            // all tasks for activeProject
  labels: [],           // all labels for activeProject  
  users: [],            // all users (global)
  sessions: [],         // sessions for activeProject
  currentSession: null, // short session name
};
```

On project switch: update URL param, load tasks+labels+sessions, re-render board + session panel.
On users: load once on init (or on first project switch), cache globally.

## SSE Stub

```js
let evtSource = null;
function connectSSE(projectName) {
  if (evtSource) evtSource.close();
  evtSource = new EventSource(`/workspace/api/projects/${encodeURIComponent(projectName)}/events`);
  evtSource.onmessage = (e) => {
    // S05 will activate this — parse event and refresh board
    const evt = JSON.parse(e.data);
    if (evt.type === 'task_created' || evt.type === 'task_updated' || evt.type === 'task_deleted') {
      loadTasks(projectName);
    }
  };
  evtSource.onerror = () => {
    // /events route doesn't exist yet — silently close, don't spam console
    evtSource.close();
    evtSource = null;
  };
}
```

**Critical**: the `onerror` handler must close and null the source so it doesn't reconnect in a tight loop. The `/events` endpoint will 404 until S05 is done.

## Common Pitfalls

- **ttyd full session name** — `ListForProject` returns the SHORT name (prefix stripped). The iframe src needs the FULL name: `slug(project) + "_" + shortName`. Missing this = ttyd opens wrong/nonexistent session.
- **`label_ids: null` vs `[]`** — in PUT task request, omitting `label_ids` (or `null`) means "leave labels alone". Sending `[]` clears all labels (D018). The modal must explicitly send the selected ID array, never null.
- **escapeHtml before markdown** — run `escapeHtml` on raw markdown before regex substitution. Code block content especially can contain `<` and `>`.
- **DragEvent coordinate system** — `e.clientY` vs `e.offsetY`. Use `e.clientY` and compare against `card.getBoundingClientRect()` for reliable upper/lower half detection.
- **Position PATCH after cross-column drop** — don't call PATCH /position when dragging cross-column. The PUT status change is sufficient; the card's position is preserved and it will appear at the relative position within the new column (which may be unexpected, but is correct behavior per D008 design).
- **EventSource 404 loop** — if `onerror` doesn't close the EventSource, the browser will retry every 3 seconds indefinitely. Always call `.close()` in the error handler for the stub.
- **`?active=name` vs `?project=name`** — page URL uses `?project=name`; the projects API uses `?active=name` as its own query param. Don't mix these up.

## Open Risks

- Within-column drag UX: insertion line between cards requires precise `dragover` coordinate math. Easy to get off-by-one on the upper/lower half boundary. Test with actual cards.
- Modal label picker: creating a new label and immediately seeing it in the list requires either a full labels reload after POST or optimistic UI update. Reload is simpler and correct.
- No project → blank state: if `?project=` is missing or the project doesn't exist yet (not yet discovered), the board should show a "select a project" empty state rather than 404ing.
- Session panel height: if a project has many sessions, the session list could overflow the sidebar. Needs `overflow-y: auto` with a `max-height`.
- The old kanban `handleTasks`/`handleTask` routes still exist on the server and will respond to the old API paths. This is fine since the new frontend won't call them, but it means the app serves two parallel task APIs. Not a risk for S04 but worth noting for eventual cleanup.

## Skills Discovered

| Technology | Skill | Status |
|------------|-------|--------|
| Frontend design / UI | `frontend-design` (available in system) | installed — use for CSS quality guidance |
| Vanilla HTML/JS | none needed | n/a — no framework |
| HTML5 Drag and Drop | none needed | native browser API |

## Sources

- `web/index.html` — existing drag-and-drop scaffolding, CSS palette, ttyd iframe pattern (source: codebase)
- `internal/server/server.go` — canonical API shapes for all endpoints (source: codebase)
- `internal/db/tasks.go` — RepositionTask before_id/after_id semantics (source: codebase)
- `internal/manager/manager.go` — slug() implementation to replicate in JS (source: codebase)
- S03-SUMMARY.md Forward Intelligence — buildTaskJSON shape, label_ids nil/[] semantics (source: preloaded context)
- D005, D007, D008, D009 in DECISIONS.md — URL state, fixed columns, float positions, embedded renderer (source: preloaded context)
