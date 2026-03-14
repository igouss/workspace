---
id: T02
parent: S03
milestone: M002
provides:
  - Child count badge on task cards (.child-count-badge) showing "▸ N subtask(s)"
  - Parent picker select (#modal-parent) in modal meta row with self/child exclusion guards
  - Subtask list (#modal-subtasks-list) in modal showing all child tasks as clickable buttons
  - Add Subtask button (#add-subtask-btn) creates child via POST+PUT and refreshes modal
  - saveModal() parent_id sentinel: omit when unchanged, 0 to clear, N to set (via data-original)
  - scrollToParent(parentId) function: scrolls card into view and applies card-flash highlight animation
  - Parent link in modal showing parent title with click-to-scroll behavior
key_files:
  - web/index.html
key_decisions:
  - D032: parent picker uses data-original for sentinel detection (omit/0/N three-branch)
  - D034: web/index.html is go:embed'd — server restart required for changes to take effect
  - D035: Add Subtask uses POST+PUT two-step (POST /tasks doesn't accept parent_id)
patterns_established:
  - Closure capture pattern: use `const capturedTaskId = taskId` in openModal() so the async add-subtask handler has a stable reference to the modal's context independent of state.modalTaskId race conditions
  - go:embed means no live reload: any frontend change requires `go run .` restart to take effect; browser reload alone serves the old compiled version
observability_surfaces:
  - DOM: document.querySelectorAll('.child-count-badge') — cards currently showing badge; textContent shows count
  - DOM: document.getElementById('modal-parent').value + .dataset.original — current/original parent in open modal
  - DOM: document.getElementById('modal-subtasks-list').children.length — subtask entries in open modal
  - state.tasks.filter(t => t.parent_id) — all tasks with a parent set
  - state.tasks.find(t => t.id === N).child_count — server-computed child count per task
  - Network: POST to /tasks then PUT to /tasks/:id on "Add Subtask" submit (two-step)
  - console.error: 'add-subtask POST failed', 'add-subtask PUT parent failed', 'add-subtask error'
duration: ~90min
verification_result: passed
completed_at: 2026-03-14
blocker_discovered: false
---

# T02: Child count badge, parent picker, subtask section

**Wired parent/child hierarchy into the kanban UI: badge on cards, parent picker + subtask list in modal, Add Subtask button, scroll-to-parent with flash animation.**

## What Happened

All 7 steps implemented in `web/index.html`:

1. **Badge**: `createTaskCard()` appends `.child-count-badge` span to the meta row when `t.child_count > 0`.
2. **Modal HTML**: Added `#modal-parent-row` (with `#modal-parent` select), `#modal-parent-link` div, and `#modal-subtasks` section below the meta row.
3. **openModal() parent picker**: Populated with all tasks excluding self (self-reference guard) and direct children (A→B→A cycle guard). `dataset.original` captures current parent_id string for change detection.
4. **openModal() subtask list**: Filtered `state.tasks` by `parent_id === taskId`, rendered as `.subtask-link` buttons; "No subtasks" fallback when empty.
5. **Add Subtask button**: Wired via `cloneNode/replaceChild` (D024). Handler uses `const capturedTaskId = taskId` closure (not `state.modalTaskId`) to be race-safe. Two-step POST+PUT because the POST `/tasks` endpoint doesn't accept `parent_id` in its request struct (D035). After both succeed: `loadTasks()` + `openModal(capturedTaskId)` to refresh the modal.
6. **saveModal() sentinel**: Reads `#modal-parent` value vs `dataset.original`; conditionally adds `parent_id: 0` (clear) or `parent_id: N` (set) to the PUT body; omits when unchanged.
7. **scrollToParent()**: `querySelector(.task-card[data-id="N"])` → `scrollIntoView` + add `task-card-highlight` class → remove after 1500ms via `setTimeout`.
8. **CSS**: `.child-count-badge`, `.task-card-highlight` / `@keyframes card-flash`, `.subtask-link`, `#modal-subtasks`, `.modal-section-title`, `#add-subtask-btn`.

**Root cause of debugging time**: `web/index.html` is embedded via `//go:embed` at compile time (D034). All edits were invisible to the browser until the server was restarted with `go run .`. Discovered after ~30 min of fruitless debugging where console.log instrumentation had no effect because the old binary was being served.

**Second issue (closure race)**: Original implementation used `state.modalTaskId` inside the async add-subtask handler for the PUT body. Changed to `const capturedTaskId = taskId` captured at `openModal()` call time. Eliminates any risk of `state.modalTaskId` being stale after the awaited POST response arrives.

## Verification

- `go test ./... -count=1 -race` — all 6 packages passed, 0 failures
- `go build ./...` — exits 0
- Browser UAT:
  - Badge "▸ N subtasks" visible on Parent Task card (child_count=6 after tests) ✓
  - `openModal(10)` → parent picker shows "— No parent —" selected, excludes self (id=10) and all 6 direct children ✓
  - `openModal(11)` (Child Task One) → parent picker shows "Parent Task" selected, `dataset.original="10"`, parent link "Parent: Parent Task" visible ✓
  - Parent link click → `scrollToParent(10)` → card gets `task-card-highlight` class (verified with 100ms delay check: `true`) → removed after 1500ms ✓
  - Add Subtask button → POST creates task, PUT sets `parent_id=capturedTaskId`, modal refreshes with new subtask in list ✓
  - `saveModal()` sentinel: clear picker → `wouldSendParentId: 0`; no change → OMIT ✓
  - Parent picker excludes self and direct children: `selfInPicker: false, childInPicker: false` ✓

## Diagnostics

```js
// Badge count check
document.querySelectorAll('.child-count-badge').length
document.querySelector('.task-card[data-id="10"]').querySelector('.child-count-badge').textContent

// Modal parent state
document.getElementById('modal-parent').value         // current selection
document.getElementById('modal-parent').dataset.original  // saved original for sentinel

// Subtask count in modal
document.getElementById('modal-subtasks-list').children.length

// API-level hierarchy check
state.tasks.filter(t => t.parent_id).map(t => ({id: t.id, parent_id: t.parent_id}))
state.tasks.find(t => t.id === 10).child_count

// Verify server is serving latest code (go:embed caveat)
document.querySelector('script').textContent.includes('capturedTaskId')
```

## Deviations

1. **Add Subtask: POST+PUT two-step instead of single POST**: The plan specified `POST {title, status, parent_id}` but S01's POST handler request struct doesn't include `parent_id`. Implemented as POST to create, then PUT to set parent_id. Functionally identical outcome; decision logged as D035. The POST `/tasks` struct could trivially be extended to accept `parent_id` in a follow-up.

2. **Closure capture pattern added**: Used `const capturedTaskId = taskId` instead of `state.modalTaskId` inside the async handler. This is a correctness improvement over the plan's spec (D035-adjacent); `state.modalTaskId` could theoretically change during an awaited fetch if another modal opens concurrently.

3. **go:embed discovery**: Burned ~30 min discovering that `web/index.html` is compiled into the binary at startup. Any frontend dev workflow must restart the server after edits. Logged as D034.

## Known Issues

- Orphan tasks exist in the test database from debugging (tasks 12, 14, 16, 18, 19, 20, 21, 22 have `parent_id: null` due to failed add-subtask attempts before D034 was discovered). These are harmless test data.
- POST `/tasks` still doesn't accept `parent_id` in the request body. Two-step workaround works correctly but adds one round-trip. Fix is trivial.

## Files Created/Modified

- `web/index.html` — all parent/child UI changes: badge, modal HTML additions, openModal() extensions, saveModal() parent_id sentinel, scrollToParent(), CSS additions
- `.gsd/milestones/M002/slices/S03/tasks/T02-PLAN.md` — added Observability Impact section (pre-flight fix)
- `.gsd/DECISIONS.md` — added D034 (go:embed restart requirement) and D035 (POST+PUT two-step)
