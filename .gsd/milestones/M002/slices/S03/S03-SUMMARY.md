---
id: S03
parent: M002
milestone: M002
provides:
  - state.showArchived bool driving loadTasks() ?include_archived=true filter
  - Archive toggle button in board header (#archive-toggle)
  - Archive button on done-status non-archived cards (.task-archive-btn)
  - archived-card CSS class for visually distinct archived task rendering
  - Child count badge on parent cards (.child-count-badge) — "▸ N subtask(s)"
  - Parent picker select (#modal-parent) with self/child-cycle exclusion guards
  - data-original sentinel pattern for parent_id change detection in saveModal()
  - Subtask list (#modal-subtasks-list) in modal — clickable buttons opening child modals
  - Add Subtask button (#add-subtask-btn) — POST+PUT two-step, refreshes modal
  - Parent link in modal showing parent title with click-to-scroll behavior
  - scrollToParent(parentId) — scrollIntoView + task-card-highlight flash animation
requires:
  - slice: S01
    provides: parent_id/archived schema, child_count in wire format, PUT accepts parent_id+archived, ?include_archived=true query param
affects: []
key_files:
  - web/index.html
key_decisions:
  - D032: parent picker uses data-original for sentinel detection (omit/0/N three-branch)
  - D033: Archive PUT includes existing title/status/description to avoid silent field zeroing
  - D034: web/index.html is go:embed'd — server restart required for changes to take effect
  - D035: Add Subtask uses POST+PUT two-step (POST /tasks doesn't accept parent_id)
patterns_established:
  - Board-level filter state (showArchived) lives in shared `state`; loadTasks() reads it on every call
  - PUT requests that only intend to flip one field must include all unconditionally-overwritten fields (D033)
  - Closure capture: `const capturedTaskId = taskId` in openModal() for race-safe async handlers
  - go:embed means no live reload: frontend edits require `go run .` restart to take effect
observability_surfaces:
  - state.showArchived in browser console; #archive-toggle.textContent mirrors current state
  - document.querySelectorAll('.archived-card').length — count of currently-visible archived cards
  - document.getElementById('modal-parent').value + .dataset.original — current/original parent picker state
  - document.getElementById('modal-subtasks-list').children.length — subtask entries in open modal
  - state.tasks.filter(t => t.parent_id) — all tasks with a parent; state.tasks.find(t => t.id === N).child_count
  - Network: POST /tasks then PUT /tasks/:id on Add Subtask (two-step visible in DevTools)
drill_down_paths:
  - .gsd/milestones/M002/slices/S03/tasks/T01-SUMMARY.md
  - .gsd/milestones/M002/slices/S03/tasks/T02-SUMMARY.md
duration: ~135min (T01: 45m, T02: ~90m)
verification_result: passed
completed_at: 2026-03-14
---

# S03: Parent/Child Task UI

**Archive UX and parent/child task hierarchy fully wired into the kanban board — badges, parent picker, subtask list, Add Subtask, and scroll-to-parent with flash animation.**

## What Happened

S03 is a pure frontend slice — no backend changes. All work landed in `web/index.html` against the API surface delivered by S01.

**T01 (Archive UI):** Added `showArchived: false` to `state`, conditional `?include_archived=true` URL construction in `loadTasks()`, a "Show/Hide Archived" toggle button in `#board-header`, and a per-card "Archive" button on done-status non-archived cards. Archived tasks receive the `archived-card` CSS class (opacity 0.55, dashed border). A critical deviation was discovered immediately: the server's `UpdateTask` always overwrites `title`/`description`/`status` — bare `{archived:true}` silently zeroed those fields. Fix: include existing task values from the card closure in the archive PUT body (D033).

**T02 (Parent/Child UI):** Implemented all seven steps. Child count badges appear on cards where `child_count > 0`. The modal gained a `#modal-parent` select (with self and direct-child exclusion guards), a `#modal-parent-link` div, and a `#modal-subtasks` section. The parent picker uses `dataset.original` for three-branch sentinel detection: omit when unchanged, send `0` to clear, send `N` to set (D032). The Add Subtask button performs a POST+PUT two-step because the POST `/tasks` endpoint wasn't extended to accept `parent_id` in S01 (D035). A closure capture pattern (`const capturedTaskId = taskId`) makes the async handler race-safe. `scrollToParent()` uses `querySelector(.task-card[data-id="N"])` → `scrollIntoView` → adds `task-card-highlight` → removes after 1500ms.

The main debugging time sink in T02 was discovering that `web/index.html` is compiled into the binary via `//go:embed` — browser reloads alone served the old binary, making all instrumentation invisible. Restart of `go run .` is required after every frontend edit (D034).

## Verification

- `go build ./...` → exits 0
- `go test ./... -count=1 -race` → 7 packages, 0 failures, no race conditions
- Browser UAT (full flow against live server on both tasks):
  - Archive button appears only on done-status non-archived cards ✓
  - Archive PUT preserves title/status/description (D033 fix verified) ✓
  - Archived card disappears from default view; reappears with `archived-card` class when toggle active ✓
  - Toggle text flips "Show Archived" ↔ "Hide Archived" in sync with `state.showArchived` ✓
  - Child count badge "▸ N subtask(s)" visible on parent cards ✓
  - Parent picker excludes self and direct children (cycle guard) ✓
  - `dataset.original` sentinel correctly omits / sends 0 / sends N ✓
  - Add Subtask: POST creates, PUT links, modal refreshes with new child ✓
  - Subtask link in modal → child modal opens ✓
  - Parent link → `scrollToParent()` → card flash animation → removed after 1500ms ✓
  - Setting parent via picker → save → badge updates on parent card after reload ✓
  - Clearing parent via picker → save → badge removed ✓

## Requirements Advanced

- None (S03 is a pure frontend UX slice; S01 already advanced all relevant backend requirements)

## Requirements Validated

- None (R001–R010 already validated in M001; parent/child and archive are M002 features not mapped to R001–R010)

## New Requirements Surfaced

- None

## Requirements Invalidated or Re-scoped

- None

## Deviations

**D033 — Archive PUT payload must include existing fields:** Plan specified `fetch(PUT, {archived:true})`. Changed to include `title`, `description`, `status` from the task closure. The server's `UpdateTask` unconditionally overwrites string fields with whatever is in the request body — nil-merge is only implemented for `archived` and `parent_id`. This is a backend design gap; the frontend workaround is correct for now.

**D034 — go:embed discovery:** `web/index.html` is embedded at compile time. No live-reload path exists. ~30 minutes lost in T02 before discovering this. All frontend development requires `go run .` restart after edits.

**D035 — Add Subtask: POST+PUT two-step:** Plan assumed `POST /tasks {title, status, parent_id}` would work. The POST handler request struct doesn't include `parent_id`. Two-step (POST to create, PUT to set parent) is the correct workaround; adding `parent_id` to the POST struct is a trivial follow-up.

## Known Limitations

- POST `/tasks` still doesn't accept `parent_id` in the request body — two-step workaround adds one round-trip.
- No protection against deep nesting (grandchild chains) — the cycle guard only blocks direct A→B→A, not A→B→C→A.
- Scroll-to-parent silently does nothing when the parent is archived and not in the current DOM — correct UX but there's no feedback to the user that the parent exists but isn't visible.
- Test database has orphan tasks (ids 12, 14, 16, 18–22) from T02 debugging before D034 was discovered — harmless pre-production data.

## Follow-ups

- Add `parent_id` to the POST `/tasks` request struct (trivial, removes the two-step workaround).
- Add `air` or a file-watch hot-reload dev mode so `go:embed` doesn't burn debug time.
- Backend: use pointer fields for `title`/`description`/`status` in `UpdateTask` to enable true nil-preservation (D033 revisable flag).
- Consider depth limit or full ancestry check for the cycle guard.

## Files Created/Modified

- `web/index.html` — all S03 changes: archive toggle, archive button, archived-card class, child count badge, modal parent picker + subtask section + parent link, saveModal sentinel, scrollToParent(), CSS additions
- `.gsd/DECISIONS.md` — appended D032, D033, D034, D035
- `.gsd/milestones/M002/slices/S03/tasks/T01-SUMMARY.md` — task artifact
- `.gsd/milestones/M002/slices/S03/tasks/T02-SUMMARY.md` — task artifact

## Forward Intelligence

### What the next slice should know
- S05 (GSD Agent Integration) reads `state.tasks` for task status/id — the state object is stable and well-understood; SSE `task_updated` events trigger `loadTasks()` which re-fetches all tasks cleanly.
- The `saveModal()` function is the authoritative PUT path for task field updates; S05's auto-advance should use the same PUT endpoint directly (not saveModal), scoping only to `status`.
- `state.modalTaskId` is set when a modal is open — check this before auto-advancing a task that the user has open in the modal (would cause stale modal content).

### What's fragile
- `web/index.html` go:embed compilation — any S05 frontend work must account for this; no visible changes without server restart.
- Archive PUT payload pattern (D033) — every PUT must consciously include all non-nil-merging fields. This will bite S05 if it does a bare `{status: next}` PUT and a task has a non-empty description.

### Authoritative diagnostics
- `state.tasks` in browser devtools console — single source of truth for all board state; `child_count`, `parent_id`, `archived` all present per task.
- Network tab EventStream — SSE `task_updated` events confirm server-side mutations; fires on archive/unarchive and parent_id changes.
- `go test ./... -count=1 -race` — non-negotiable; 7 packages, 0 failures is the baseline.

### What assumptions changed
- Assumed POST `/tasks` accepted `parent_id` — it doesn't; two-step workaround required.
- Assumed browser reload would pick up `index.html` edits — it doesn't (go:embed compiles it in); restart required.
- Assumed `{archived:true}` alone would work for the archive PUT — it doesn't (string fields zeroed); must include all existing field values.
