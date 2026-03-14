---
id: T01
parent: S03
milestone: M002
provides:
  - Archive toggle button in board header (id=archive-toggle)
  - Archive button on done-status non-archived task cards (.task-archive-btn)
  - archived-card CSS class for visually distinct archived task rendering
  - state.showArchived boolean driving loadTasks() ?include_archived=true param
key_files:
  - web/index.html
key_decisions:
  - D033: Archive PUT includes existing title/status/description alongside {archived:true} to work around server not nil-merging those fields
patterns_established:
  - Board-level filter state (showArchived) lives in the shared `state` object; loadTasks() reads it on every call
  - PUT requests that only intend to flip one field must include all fields that the server overwrites unconditionally
observability_surfaces:
  - state.showArchived in browser console; #archive-toggle.textContent mirrors current state
  - document.querySelectorAll('.archived-card').length — count of currently-visible archived cards
  - Network tab: loadTasks fetches with ?include_archived=true when toggle is active
  - PUT /tasks/{id} with archived:true fires SSE task_updated, triggering loadTasks re-fetch
duration: 45m
verification_result: passed
completed_at: 2026-03-14
blocker_discovered: false
---

# T01: Archive UI — board header toggle and done-card button

**Added archive UX to the kanban board: "Show Archived" header toggle and per-card "Archive" button on done-status cards.**

## What Happened

Added all six steps as specified:
1. `showArchived: false` added to the `state` object before `showGSD`.
2. `loadTasks()` now constructs the URL conditionally: appends `?include_archived=true` (exact case-sensitive string) when `state.showArchived === true`.
3. Archive toggle button (`id="archive-toggle"`) added between `#board-project-title` and `#task-create-form` in `#board-header`. Click handler toggles `state.showArchived`, updates button text, and calls `loadTasks()`.
4. `createTaskCard()` now conditionally renders an "Archive" button (`class="task-archive-btn"`) when `t.status === 'done' && !t.archived`. Click handler does `e.stopPropagation()` and calls PUT with `{title, description, status, archived: true}` (see Deviations), reloads on success.
5. `archived-card` CSS class added to card element when `t.archived === true`.
6. CSS added for `#archive-toggle`, `.task-archive-btn:hover`, `.archived-card` (opacity 0.55, dashed border).

**D033 deviation discovered**: the server's `UpdateTask` always overwrites `title`/`description`/`status` — nil-merge is only implemented for `archived` and `parent_id`. Sending bare `{archived:true}` silently cleared those fields. Fix: include existing task values from the `t` closure in the archive PUT body. Decision logged as D033.

## Verification

- `go build ./...` → BUILD OK
- `go test ./... -count=1 -race` → 0 failures across all 7 packages (7 `ok` lines)
- Browser UAT (full flow against live server):
  - Done-status card shows Archive button; planning/in_progress/testing cards show none ✓
  - Clicked Archive → card disappeared from default board view ✓
  - Verified archived task retains title/status in API: `id=9 title='UAT-done-card' status='done' archived=True` ✓
  - Clicked "Show Archived" → card reappeared, `archived-card` class confirmed (`opacity: 0.55`, `borderStyle: dashed`), button text changed to "Hide Archived", `state.showArchived === true` ✓
  - Clicked "Hide Archived" → card hidden again, `state.showArchived === false`, 0 `.archived-card` elements ✓
  - Non-done columns: 0 archive buttons in planning/in_progress/testing ✓

## Diagnostics

- `document.querySelectorAll('.archived-card').length` — count of archived cards currently visible
- `document.getElementById('archive-toggle').textContent` — reflects current `state.showArchived`
- `state.showArchived` in devtools console
- Network tab: on toggle, loadTasks fires with/without `?include_archived=true`
- `curl http://localhost:7690/workspace/api/projects/<name>/tasks?include_archived=true` — raw archived task list

## Deviations

**Archive PUT payload**: Task plan specified `fetch(PUT, {archived:true})`. Changed to also include `title`, `description`, `status` from the task closure. Reason: the server's `UpdateTask` does not nil-merge string fields — omitting them sends empty strings which overwrites the DB values. The D026 documentation was aspirational; the implementation only nil-merges `archived` and `parent_id`. Sending existing values preserves the task's data while setting `archived: true`. Logged as D033.

## Known Issues

- Task 7 and 8 in the workspace project have empty title/status because they were archived before this fix. Pre-existing data corruption from the development UAT process; not a production concern.

## Files Created/Modified

- `web/index.html` — added `showArchived` state, conditional `loadTasks()` URL, archive toggle in board header, archive button in `createTaskCard()`, `archived-card` CSS class, new CSS rules
- `.gsd/milestones/M002/slices/S03/S03-PLAN.md` — added `## Observability / Diagnostics` section (pre-flight fix)
- `.gsd/milestones/M002/slices/S03/tasks/T01-PLAN.md` — added `## Observability Impact` section (pre-flight fix)
- `.gsd/DECISIONS.md` — appended D033
