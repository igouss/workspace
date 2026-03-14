---
id: S04
parent: M001
milestone: M001
provides:
  - Full dark-theme single-page app (280px sidebar + flex-1 main board)
  - URL-based active-project state machine (?project=name via pushState)
  - Project switcher sidebar with active highlight
  - Per-project session CRUD panel — create/delete sessions, ttyd iframe via full slug name
  - SSE stub with silent error close (no reconnect loop)
  - Kanban board — 4 fixed columns (planning/in_progress/testing/done), tasks sorted by position
  - Task cards with label chips, assignee initials badge, due date badge, 2-line clamped description
  - Quick-create form (title + status select + Add)
  - Within-column drag-and-drop — PATCH /position fires with correct before_id/after_id
  - Cross-column drag-and-drop — PUT /tasks/:id fires with new status, no PATCH
  - Card detail modal — title, status, assignee picker, description textarea, live markdown preview, labels, due date, save (PUT), delete (DELETE)
  - Inline markdown micro-renderer — headers, bold, italic, unordered lists, code blocks, inline code; XSS-safe (escapeHtml first)
  - Label management in modal — checkbox chips, create new label with color picker, 409 duplicate handled inline
requires:
  - slice: S01
    provides: auth middleware, users API, db.Open
  - slice: S02
    provides: GET /projects, session CRUD APIs
  - slice: S03
    provides: tasks/labels/position PATCH/users APIs (13 routes total)
affects:
  - S05 (SSE client stub is pre-wired; EventSource is in place for broker activation)
key_files:
  - web/index.html
  - infra/Caddyfile
key_decisions:
  - D020: Caddyfile auth removed from /workspace* and /ttyd* for local browser testing
  - D021: SSE stub onerror closes immediately, no reconnect — safe against missing /events route
  - D022: Cross-column drag handled in card.drop (stopPropagation prevents col.drop seeing it)
  - D023: Task card DOM built via createElement, not innerHTML
  - D024: Modal textarea cloned on each openModal to prevent stacked input listeners
patterns_established:
  - state object is single source of truth; render functions read from state, never DOM
  - All project-scoped API calls use /workspace/api/projects/{name}/... (no legacy global routes)
  - slug() in JS mirrors serverSlug() in Go exactly (lowercase + [^a-z0-9]+ → _)
  - escapeHtml runs FIRST in renderMarkdown — prevents XSS via malicious markdown
  - label_ids always sent as array in PUT body ([] clears all labels; absent = skip per D018)
  - Card DOM built programmatically (createElement) — avoids event listener rebind on re-render
observability_surfaces:
  - Network tab /workspace/api/ filter — all API calls visible with status codes
  - DevTools Elements → #terminal[src] — full ttyd session name for slug verification
  - state object accessible in console — activeProject, tasks, labels, users, sessions, modalTaskId
  - Network PUT filter on /tasks/:id — modal save payload including label_ids array
  - Network PATCH filter — reposition calls with before_id/after_id payload; 204=success
drill_down_paths:
  - .gsd/milestones/M001/slices/S04/tasks/T01-SUMMARY.md
  - .gsd/milestones/M001/slices/S04/tasks/T02-SUMMARY.md
  - .gsd/milestones/M001/slices/S04/tasks/T03-SUMMARY.md
duration: 125m
verification_result: passed
completed_at: 2026-03-13
---

# S04: Frontend v2

**Complete rewrite of `web/index.html` — project switcher, dual-mode kanban drag-and-drop, card detail modal with live markdown preview, label management, and per-project terminal sessions. Full browser flow works end-to-end.**

## What Happened

Three incremental tasks rewrote `web/index.html` from a skeleton into a fully functional single-page app consuming all 13 API routes from S01–S03.

**T01** established the skeleton: dark-theme CSS variables, flex layout (280px sidebar + flex-1 main), URL-based project state machine (`?project=name` via `history.pushState`), project list rendering with active highlight, per-project session CRUD panel with ttyd iframe, SSE stub with silent close, and 4-column kanban placeholder. Also removed Caddyfile auth from `/workspace*` and `/ttyd*` for local browser testing.

**T02** wired the full kanban board: tasks fetched, bucketed by status, sorted by position, rendered as cards with label chips (luminance-computed text color), assignee initials, and due date badges. Quick-create form added to board header. Within-column drag fires `PATCH /position` with correct `before_id`/`after_id` computed from live DOM order. Cross-column drag fires `PUT /tasks/:id` with new status and no PATCH — handled entirely in `card.drop` after `stopPropagation`, avoiding double-fire from column handler. All drag visual indicators (insertion line, column highlight) implemented.

**T03** delivered the card detail modal: title input, status/assignee/due-date row, side-by-side description textarea + live markdown preview, label chips with checkboxes, new label form with color picker. The inline markdown micro-renderer runs `escapeHtml` first (XSS safety), then transforms code blocks, inline code, h1/h2/h3, bold, italic, unordered lists, and paragraphs. `saveModal()` always sends `label_ids` as an array (never null) per D018. Modal textarea is cloned on each open to prevent stacked input listeners. Label 409 duplicate handled with inline error displayed for 3 seconds. Escape key and overlay-click close the modal.

The `web/index.html` binary is compiled via `//go:embed`, requiring a server rebuild+restart after each HTML change — all verifications used the rebuilt binary.

## Verification

- `go test ./...` — all 6 packages green throughout (no Go changes; confirmed nothing broken by build)
- `go build ./...` — exit 0 after each task
- JS syntax — `node --check` passed on final HTML
- Browser navigation: project list renders (26 projects discovered), click project → URL updates, board renders
- Session CRUD: create session → appears in list; click → ttyd iframe loads with correct full slug name; delete → removed
- Task board: all 4 columns render; task counts correct; label chips, assignee badges, due date badges displayed
- Within-column PATCH: drag reorder fires `PATCH .../position` with correct `before_id`/`after_id`; 204 returned; position persists on reload
- Cross-column PUT: drag to different column fires `PUT .../tasks/:id` with correct status; 200 returned; card moves column
- Modal: opens on card click; all fields populated from task data; markdown preview updates live on input
- Markdown proof (retires S04 research risk): `**bold**`, `*italic*`, `# Header`, `- list item`, `` `code` ``, code blocks — all render correctly
- XSS safety: `<script>alert("xss")</script>` input → `&lt;script&gt;` in output; no raw script tags
- Save flow: changed title → PUT fires → card shows updated title; assignee set → badge updates; labels checked → chips update; due date set → orange badge
- Label creation in modal: POST `/labels` → chip count increments; 409 duplicate → inline error shown
- Delete from modal: DELETE fires; card removed from board; modal closes
- Escape key and overlay-click: modal closes correctly
- Zero JS console errors on normal flow throughout all 3 tasks

## Requirements Advanced

- R001 (Project Workspace Switching) — fully validated: project switcher renders discovered repos, URL param drives active project, board/sessions/labels reload on switch
- R002 (Per-Project Kanban Board) — fully validated: board renders project-scoped tasks, all CRUD works, project isolation enforced end-to-end in browser
- R003 (Per-Project Terminal Sessions) — fully validated: session CRUD panel functional, ttyd iframe loads with correct project-scoped slug name
- R006 (Card Detail Modal) — fully validated: modal with all fields, live markdown preview, assignee picker, labels, due date, save, delete
- R007 (Drag Reorder Within Columns) — fully validated: PATCH /position fires with correct before_id/after_id for all 4 edge cases; order persists
- R008 (Card Labels / Tags) — fully validated: label chips render on cards; create/assign/clear all work in modal; 409 duplicate handled

## Requirements Validated

- R001 — project switcher + URL state machine + board reload + session panel = full browser flow verified
- R002 — tasks scoped to project, all CRUD in browser, 4-column board renders correctly
- R003 — session CRUD functional, ttyd iframe with correct namespaced slug verified via DevTools
- R006 — full modal flow: open, edit all fields, save via PUT, delete via DELETE, modal close
- R007 — within-column PATCH reorder verified for prepend/append/middle cases
- R008 — label create (201/409), assign via modal checkbox, clear, render on card all verified

## New Requirements Surfaced

- none

## Requirements Invalidated or Re-scoped

- none

## Deviations

- **Caddyfile auth removal** (T01): Removed `authorize with tailnet_users` from `/workspace*` and `/ttyd*` in `infra/Caddyfile` to enable browser testing. Not in the task plan but done at user request. D020 recorded. Should be re-enabled for production tailnet deploy.
- **Cross-column drag in card.drop** (T02): Plan implied col.drop might handle cross-column drops, but `e.stopPropagation()` in card.drop prevents that. Both same-column PATCH and cross-column PUT are handled in card.drop. D022 recorded.
- **go:embed rebuild required** (T03): Not mentioned in task plan but is an operational reality. Binary must be rebuilt after every HTML change. Added to diagnostics section.

## Known Limitations

- Session DELETE occasionally aborts mid-Caddy-reload (cosmetically correct — loadSessions() fires after and shows correct state). Not a code bug.
- `browser_click` on submit buttons in Playwright automation doesn't reliably trigger form submit events; real browser clicks work correctly.
- Caddyfile auth is disabled for local testing — must be re-enabled before tailnet production deploy.
- SSE stub silently consumes 404 from `/events` route — expected until S05 activates.

## Follow-ups

- S05 activates the SSE broker: replace the stub `onerror` close with full message handler (D021 superseded by S05)
- Re-enable Caddyfile auth (`authorize with tailnet_users`) before tailnet production deploy (D020)

## Files Created/Modified

- `web/index.html` — complete rewrite: dark-theme layout, project switcher, session panel, SSE stub, kanban board rendering, drag-and-drop mechanics, task CRUD, card detail modal, markdown renderer, label management
- `infra/Caddyfile` — removed `authorize with tailnet_users` from `/workspace*` and `/ttyd*` blocks

## Forward Intelligence

### What the next slice should know
- The SSE EventSource is already wired in `connectSSE(projectName)` — S05 just needs to handle the `message` event and apply mutations. The stub currently closes on error; S05 should add reconnect logic with the actual /events route live.
- `state.tasks`, `state.labels`, `state.users` are all populated and accessible in the browser console — useful for verifying SSE event payload application without a full reload.
- `renderBoard()` is a full re-render (clears columns, rebuilds all cards) — SSE can call it directly after applying state mutations, or build a more surgical per-card update.

### What's fragile
- `go:embed` binary rebuild is required after any `web/index.html` change — forgetting this leads to confusing browser behavior showing stale HTML with no error.
- `label_ids: []` (empty array) in PUT body clears all labels per D018; nil/absent skips label update. S05 SSE mutation events that rebuild task state must preserve this distinction.
- Modal textarea listener stacking: the `replaceChild` clone approach (D024) deduplicates correctly but is non-obvious. Any future refactor of modal open must preserve this pattern.

### Authoritative diagnostics
- Network tab filter `/workspace/api/` — most reliable first stop for any API wiring issue
- `state` object in browser console — single source of truth; `state.modalTaskId` = null when modal closed
- `document.getElementById('terminal').src` — verify full ttyd session slug without guessing

### What assumptions changed
- Original plan implied col.drop would handle cross-column drops — actual implementation puts both cases in card.drop due to stopPropagation behavior (D022). The net behavior is identical; the implementation path differs.
