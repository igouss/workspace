---
estimated_steps: 6
estimated_files: 1
---

# T01: Archive UI — board header toggle and done-card button

**Slice:** S03 — Parent/Child Task UI
**Milestone:** M002

## Description

S01 delivered the archive API (`PUT /tasks/{id}` with `{archived:true}`, `GET /tasks?include_archived=true`, and `archived`/`child_count` fields in every task response) but explicitly deferred all board UI to S03. This task adds the two entry points: an "Archive" button on done-status cards, and a "Show Archived" toggle in the board header. No backend changes — pure `web/index.html`.

## Steps

1. Add `showArchived: false` to the `state` object (alongside existing `termMode`, `showGSD`, etc.).
2. Update `loadTasks()` to append `?include_archived=true` to the fetch URL when `state.showArchived === true`.
3. In `#board-header` HTML, add an archive toggle button (before or after the task-create-form, inline-block). Initial text `"Show Archived"`; click handler: `state.showArchived = !state.showArchived; this.textContent = state.showArchived ? 'Hide Archived' : 'Show Archived'; loadTasks();`. Give it `id="archive-toggle"`.
4. In `createTaskCard(t)`, inside the action buttons block, add an `"Archive"` button conditional on `t.status === 'done'` AND `!t.archived`. Click handler: `e.stopPropagation(); fetch(PUT, {archived:true}).then(r => r.ok && loadTasks())`. Give it `class="task-archive-btn"`.
5. In `createTaskCard(t)`, when `t.archived === true`, add CSS class `archived-card` to the card element so it renders visually distinct (muted opacity, dashed border).
6. Add CSS for `#archive-toggle` (small secondary button style), `.task-archive-btn` (similar to delete button), and `.archived-card` (e.g., `opacity: 0.55; border-style: dashed`).

## Must-Haves

- [ ] `state.showArchived` exists and defaults to `false`
- [ ] `loadTasks()` appends `?include_archived=true` (exact case-sensitive string) when `state.showArchived` is true
- [ ] Archive toggle button in board header changes text on click and triggers `loadTasks()`
- [ ] Archive button appears only on `done`-status, non-archived cards in `createTaskCard()`
- [ ] Archive button click calls `PUT /tasks/{id}` with `{archived: true}` and reloads board on success
- [ ] `e.stopPropagation()` on archive button click (prevents opening modal)
- [ ] Archived cards get `archived-card` CSS class when `t.archived === true`
- [ ] No archive button visible on planning/in_progress/testing cards

## Verification

- `go test ./... -count=1 -race` — 0 failures (no backend changes, just regression gate)
- `go build ./...` exits 0
- Browser UAT:
  - Move a task to "done" column → "Archive" button appears on the card
  - Click "Archive" → card disappears from default board view
  - Click "Show Archived" toggle in board header → archived card reappears with muted/dashed style, button text changes to "Hide Archived"
  - Click "Hide Archived" → archived card hidden again
  - Non-done cards (planning, in_progress, testing) show no archive button

## Inputs

- `web/index.html` — current state with `createTaskCard()`, `loadTasks()`, `renderBoard()`, `state` object, and `#board-header` HTML
- S01-SUMMARY.md Forward Intelligence: `GET /tasks?include_archived=true` is case-sensitive; `PUT /tasks/{id}` with `{archived:true}` is idempotent and fires SSE `task_updated`; archived field is in every task response
- D026: nil-preservation — `PUT /tasks/{id}` with only `{archived:true}` won't affect title/status/parent because the server nil-merges unset fields

## Observability Impact

**Signals added by this task:**
- `state.showArchived` — readable in browser devtools (`state.showArchived`); toggles `loadTasks()` query parameter
- `loadTasks()` appends `?include_archived=true` when true — visible in Network tab as query param change on each board reload
- Archive PUT: `PUT /tasks/{id}` with `{archived:true}` — visible in Network tab; server responds with updated task JSON; fires SSE `task_updated` which triggers automatic re-fetch
- `.archived-card` DOM class — inspect with `document.querySelectorAll('.archived-card').length` to count visible archived cards
- `#archive-toggle` button `textContent` reflects current `state.showArchived` state

**Failure state inspection:**
- If archive button appears on non-done card: check `createTaskCard()` conditional — requires `t.status === 'done' && !t.archived`
- If board doesn't filter archived: verify `?include_archived=true` appears in Network tab request URL when `state.showArchived === true`
- If card doesn't get dashed style: verify `t.archived === true` (boolean, not truthy string) in `state.tasks`

## Expected Output

- `web/index.html` — modified with: `showArchived` in state, `loadTasks()` conditional param, board header toggle button, archive button in `createTaskCard()` for done cards, archived-card CSS class, new CSS rules for archive UI elements
