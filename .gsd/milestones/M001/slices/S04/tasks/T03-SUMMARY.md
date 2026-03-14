---
id: T03
parent: S04
milestone: M001
provides:
  - Card detail modal (R006) — title, status, assignee, due date, description, labels, save, delete
  - Inline markdown renderer — bold, italic, headers (h1/h2/h3), unordered lists, inline code, code blocks; XSS-safe via escapeHtml-first
  - Live markdown preview pane in modal — updates on input event
  - Label management (R008) — checkbox chips for existing labels, create new label with color picker, 409 duplicate handled inline
  - openModal() stub in T02 replaced with full implementation; card click wired correctly
  - Modal close on Escape key and overlay background click
key_files:
  - web/index.html
key_decisions:
  - listener deduplication: textarea input event listener is registered by cloning the element (replaceChild) on each openModal call — avoids stacking multiple listeners from repeated opens
  - renderModalLabelChips() extracted as standalone function called by both openModal and createLabel — keeps label section refresh isolated from other field population
  - label_ids always sent as array (never null) in PUT body — [] clears all labels per D018; nil/absent would be treated as "skip" by Go server
  - go:embed binary must be rebuilt after web/index.html changes; browser was serving old HTML until server restart
patterns_established:
  - escapeHtml runs FIRST in renderMarkdown before any regex — prevents XSS via malicious markdown input
  - Modal field restoration on createLabel: only re-render chips, don't re-populate title/status/desc/assignee
observability_surfaces:
  - Network tab PUT filter on /tasks/:id shows modal save calls with full payload including label_ids array
  - Network tab POST filter on /labels shows label creation; 201=success, 409=duplicate
  - Network tab DELETE filter on /tasks/:id shows delete from modal; 204=success
  - state.modalTaskId in console shows which task is currently open (null when closed)
  - state.labels in console shows all labels including newly created ones
  - JS console errors on PUT/DELETE failure with status code
duration: 45m
verification_result: passed
completed_at: 2026-03-13
blocker_discovered: false
---

# T03: Card detail modal, markdown renderer, and label management

**Implemented full card detail modal with XSS-safe live markdown preview, assignee select, label chips with creation, save/delete, and Escape/overlay-click close.**

## What Happened

Replaced the `openModal` stub with full implementation. Added modal HTML into `#modal-overlay`: header with title input + close button, meta row (status/assignee/due-date), side-by-side description textarea + preview pane, labels section with chips and new-label form, footer with Delete/Save buttons.

Implemented `renderMarkdown(md)`: escapeHtml runs first on raw input (XSS safety), then regex transforms for code blocks, inline code, h1/h2/h3, bold/italic, unordered lists, paragraphs. Verified against `<script>alert("xss")</script>**bold**` — script escaped, bold rendered, no raw `<script>` in output.

`openModal(taskId)` populates all fields from `state.tasks`, rebuilds assignee select from `state.users`, renders label chips via `renderModalLabelChips()`, wires live preview via cloned textarea listener, shows overlay.

`saveModal()` collects all fields, always sends `label_ids` as array ([] clears labels per D018), PUTs to `/tasks/:id`, calls `loadTasks()` + `closeModal()` on 200.

`deleteFromModal()` DELETEs task, reloads board, closes modal.

`createLabel()` POSTs to `/labels`, handles 201 (clears input, reloads labels, re-renders chips without touching other modal fields), 409 (inline error shown 3s), other errors (console).

`closeModal()` hides overlay, nulls `state.modalTaskId`. Escape keydown and overlay-click handlers registered in DOMContentLoaded.

Card click handler updated from T02's `console.log` stub to `openModal(t.id)` with `e.target.closest('button')` guard so Send/Delete buttons don't trigger modal open.

Server restart required: `web/index.html` is `//go:embed` at build time; rebuilt binary and restarted before browser verification.

## Verification

- `go test ./...` → all 6 packages green
- JS syntax → `node --check /tmp/check.js` → OK
- Modal opens on card click; title/status/description/labels/assignee/due-date all populated correctly
- Markdown preview: `**bold** and *italic*`, `# Header`, `- list item`, `` `code` `` → all render in preview pane; screenshot confirmed
- XSS test: `<script>` input → `&lt;script&gt;` in output, no raw script tags
- Save changed title → card shows new title on board
- Assignee set to "dev" → assignee badge shows "D"; re-open modal → assignee select shows user 1
- Label "bug" checked → save → card shows "bug" chip; due date "2026-04-01" → card shows orange badge
- Uncheck all labels → save → re-open → 0 labels checked; task.labels = [] confirmed
- Create "feature" label → chip count goes from 1 to 2; title/status preserved during chip re-render
- Duplicate label "bug" → inline error "label already exists" shown with display:inline
- Delete temp task from modal → task gone from board, modal closed, modalTaskId null
- Escape key → modal closes; overlay-click programmatic test → modal closes
- Zero JS console errors throughout session

## Diagnostics

- Network tab PUT `/tasks/:id` shows full modal save payload; 200=success
- Network tab DELETE `/tasks/:id` shows delete; 204=success
- Network tab POST `/labels` shows label create; 201=success, 409=duplicate
- `state.modalTaskId` in console → current open task id (null when closed)
- `state.labels` → full label list including newly created
- `document.getElementById('modal-overlay').style.display` → 'flex' when open, 'none' when closed
- Rebuild + restart required after HTML change: `go build -o workspace-manager . && kill <pid> && ./workspace-manager -port 7690`

## Deviations

- Server restart required: go:embed means the binary must be rebuilt before browser verification. Added this as a diagnostic note; not a plan deviation but worth flagging for future tasks.

## Known Issues

None.

## Files Created/Modified

- `web/index.html` — full modal implementation, markdown renderer, label management, card click wired to openModal
