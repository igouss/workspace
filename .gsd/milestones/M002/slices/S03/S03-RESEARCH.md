# S03: Parent/Child Task UI — Research

**Date:** 2026-03-14

## Summary

S03 is a pure-frontend slice. The entire API surface it needs was delivered by S01: `parent_id`, `archived`, and `child_count` are already in the wire format on every task response, and the PUT endpoint already handles the parent sentinel (nil/0/N). There is zero backend work. All changes are in `web/index.html`.

There's one important boundary clarification: **S01's summary explicitly deferred archive UI to S03** ("Archive toggle in the board UI is not yet implemented — S01 delivers only the API and wire format. Board UI changes land in S03."). So S03 owns both the archive board UX *and* the parent/child UI described in the roadmap. These naturally pair into two tasks.

The complexity is low but requires care in three places: (1) the parent picker must handle the nil/0/N sentinel correctly in the PUT body, (2) the modal must not accidentally clear a parent via `saveModal()` when the user doesn't touch the parent field, and (3) the scroll-to-parent feature breaks silently if the parent is archived and not currently visible.

## Recommendation

Two tasks:
- **T01 (Archive UI):** Add `state.showArchived` bool, archive button on done-status cards, and the board header toggle. Wire `loadTasks()` to pass `?include_archived=true` when the toggle is on. SSE reload already handles the rest.
- **T02 (Parent/Child UI):** Child count badge on cards, parent picker `<select>` in modal meta row, subtasks section in modal listing child tasks, "Add Subtask" button, and scroll-to/highlight parent card logic.

No server changes. No new API routes. No new DB functions.

## Don't Hand-Roll

| Problem | Existing Solution | Why Use It |
|---------|------------------|------------|
| Bulk child counts on task list | `BulkCountChildren` already called in GET handler; `child_count` in every task JSON | Zero additional requests needed |
| Archive filter | `GET /tasks?include_archived=true` already wired | Just change the `loadTasks()` fetch URL |
| Parent update | `PUT /tasks/{id}` with `parent_id` (nil=no-change, 0=clear, N=set) | Already validated by `TestProjectTasks_ParentChild` |
| SSE board refresh | `task_updated` event already triggers `loadTasks()` | Archive/parent changes auto-refresh the board |
| Markdown render | `renderMarkdown()` exists in index.html | Use for any rich modal description rendering |
| Card DOM construction | `createTaskCard(t)` uses `createElement` pattern (D023) | Extend in-place — no innerHTML, no event rebind issues |

## Existing Code and Patterns

- `web/index.html: createTaskCard(t)` — builds card DOM via `createElement`. Append the child count badge here when `t.child_count > 0`. The badge should appear in the meta row alongside labels/assignee/due. Follow same chip pattern as `label-chip`.
- `web/index.html: openModal(taskId)` — populates modal fields. This is where the parent picker `<select>` and the subtasks section must be added. The parent picker should be added to `#modal-meta` alongside Status/Assignee/Due Date.
- `web/index.html: saveModal()` — sends PUT. Currently omits `parent_id` entirely. Must be extended to read the parent picker value and send `parent_id: 0` (clear) or `parent_id: N` (set). If the picker is unchanged from what it loaded (i.e., user didn't touch it), we can still send the current value — this is idempotent.
- `web/index.html: loadTasks()` — currently hardcodes no include_archived param. Must conditionally append `?include_archived=true` when `state.showArchived` is true.
- `web/index.html: renderBoard()` — renders all 4 columns. The archive button needs to be added inside `createTaskCard()` for done-status cards, not in `renderBoard()` — keeps card logic together.
- `web/index.html: state` object — add `showArchived: false`. The rest of the wire fields (`parent_id`, `child_count`, `archived`) are already being loaded and available on `state.tasks` after loadTasks.
- `web/index.html: renderSidebarMode()` — not relevant to S03, but board header toggle for archived tasks goes in `#board-header` (already has the project title + quick-create form).
- `internal/server/server.go: handleProjectTasks GET` — already calls `BulkCountChildren`; `child_count` is in every response item. No change.
- `internal/server/server.go: handleProjectTask PUT` — accepts `Archived *bool` and `ParentID *int64`. `nil` = no change; explicit `false`/`0` = clear. No change.
- `internal/server/server_test.go: TestProjectTasks_ParentChild` — the contract test proving parent_id and child_count work end-to-end. S03 does not need new server tests; it rides on these.

## Constraints

- **No backend changes.** The API is complete. Any attempt to add routes or DB functions for S03 is wasted work.
- **`saveModal()` parent_id JSON encoding:** Go JSON decodes omitted fields and `null` both as `(*int64)(nil)` = no-change. The frontend must send `0` explicitly to clear a parent, and must send the numeric ID to set one. A select with `value=""` (no parent) should translate to omitting the field (or sending null) — not sending `0`. A select with `value="0"` doesn't exist; instead use a special "Clear parent" option that sets a flag to send `0`.
- **Self-reference guard:** The parent picker must exclude the task being edited from the list of possible parents. Setting `parent_id = task.id` is valid SQL but logically broken. Simple client-side filter in `openModal`.
- **Circular reference guard:** Not enforced server-side. The UI should only show tasks that are not themselves children of the current task as possible parents (avoid A→B→A cycles). For simplicity, just exclude direct children from the parent picker — full cycle detection is overkill for this risk level.
- **Scroll-to-parent when parent is archived:** If `state.showArchived` is false, the parent card won't be in the DOM. The parent link in the modal should gracefully handle this — show the parent title as text, and only provide the scroll action when the parent card is actually rendered.
- **Archive button scope:** Per S01 outcome description, the archive button appears only on "done" status tasks. Don't show it on planning/in_progress/testing cards — that's intentional scope, not a limitation.
- **`include_archived` is case-sensitive:** The server checks for exact string `"true"`. This is documented in S01. The fetch URL must use exactly `?include_archived=true`.
- **Textarea listener dedup (D024):** `openModal` already uses `replaceChild` on the textarea to avoid stacking listeners. Any new listeners added to modal elements in `openModal` must follow the same pattern or use one-time setup outside `openModal`.
- **Card DOM is cleared and rebuilt on every `renderBoard()` call** (`container.innerHTML = ''`). Event listeners attached in `createTaskCard` survive because each card is a new element. This is fine for S03's additions.

## Common Pitfalls

- **Sending `parent_id: null` vs omitting it** — Both mean "no change" to the server. But if you send `parent_id: 0`, that clears the parent. The UI state must distinguish "user cleared the picker" from "picker shows no parent because task has no parent (unchanged)". Simplest approach: always send `parent_id` in the PUT body — `null` if no parent selected (no-change), `0` if user explicitly chose "None" from the picker, or the numeric ID if a parent is selected. Better: use a `data-original-parent` attribute on the picker set during `openModal` so `saveModal` can detect actual changes.
- **Forgetting to refresh modal after "Add Subtask"** — After POSTing a new subtask, the parent's `child_count` won't update in `state.tasks` until `loadTasks()` runs. Since the SSE handler calls `loadTasks()` on `task_created`, the board auto-refreshes. But the modal for the parent task is still open with stale subtask list — must call `renderSubtasks()` after the new task is created, or close and reopen the modal.
- **Archive toggle not wired through SSE reload** — When another user archives a task, SSE fires `task_updated`, `loadTasks()` runs, and the task disappears (default filter) or stays (if showArchived). This is correct behavior. No additional wiring needed.
- **Parent picker populated before `state.tasks` loads** — `openModal` is called after `loadTasks()` completes (board render implies tasks are loaded). But if called from "Add Subtask" flow, the new child task must be in `state.tasks` first. Always call `loadTasks()` before (re)opening a modal.
- **`child_count` badge on archived parents** — If `showArchived` is true and a parent is shown, its `child_count` includes children from the DB query regardless of archived status of children. This is correct behavior (count is accurate).
- **`saveModal()` status change losing parent** — Currently `saveModal()` doesn't send `parent_id`. If a user opens a card, changes status, and saves — the parent is preserved because the server nil-preserves it. But if `saveModal()` starts sending `parent_id`, it must send the correct value, not always `null`.

## Open Risks

- **Subtask modal opens on top of parent modal** — If user clicks a subtask in the parent's modal, we'd want to close the parent and open the subtask. But `openModal` doesn't close the existing modal first — it just overwrites the state. This is actually fine (same overlay, new task shown), but `state.modalTaskId` will be the child task after the swap. The "back" journey (closing child modal to see parent) has no native path — the user loses their place. Acceptable for risk:low but worth noting.
- **Scroll-to-parent card animation** — A CSS class highlight (e.g., `task-card-highlight` with a brief background flash) requires either a setTimeout or CSS animation. If the card is off-screen vertically, `scrollIntoView()` handles it. Edge case: card in a collapsed terminal view (not relevant here since terminal is below kanban).
- **Large task lists in parent picker** — If a project has 200 tasks, the parent picker select element will have 200 options. No virtual scrolling. Acceptable for this tool's scale (homelab, small teams).

## Skills Discovered

| Technology | Skill | Status |
|------------|-------|--------|
| Vanilla JS DOM | n/a | none needed — existing patterns sufficient |
| Go net/http | n/a | none needed — no backend changes |

## Sources

- S01-SUMMARY.md Forward Intelligence: "The `parent_id` / `archived` wire format is stable. S03 can consume `parent_id` (nullable int), `archived` (bool), `child_count` (int) directly from GET /tasks responses." (source: preloaded context)
- S01-SUMMARY.md Known Limitations: "Archive toggle in the board UI is not yet implemented — S01 delivers only the API and wire format. Board UI changes land in S03." (source: preloaded context)
- D023: "All card nodes built programmatically, not innerHTML" — confirms approach for badge addition (source: DECISIONS.md)
- D024: "Textarea cloned via replaceChild on each openModal call" — constraint on listener wiring in modal (source: DECISIONS.md)
- D025: "UpdateTask parentID sentinel — 3 separate Exec calls" — explains nil=no-change, 0=clear, N=set behavior (source: DECISIONS.md)
- D026: "PUT Archived nil-preservation" — confirms parent not cleared on unrelated saves (source: DECISIONS.md)
- `web/index.html` full read — confirmed current state: no archive UI, no child count badge, no parent picker, no subtasks section (source: codebase)
- `internal/server/server.go handleProjectTasks GET` — confirmed BulkCountChildren already wired; child_count in response (source: codebase)
- `go test ./... -count=1` — all 7 packages green, 0 failures; baseline confirmed (source: direct execution)
