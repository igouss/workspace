# S03: Parent/Child Task UI — UAT

**Milestone:** M002
**Written:** 2026-03-14

## UAT Type

- UAT mode: live-runtime + human-experience
- Why this mode is sufficient: S03 is pure frontend UX — badge rendering, picker population, animation timing, and scroll behavior all require visual verification against a live server with real data. Contract tests cover the API layer; only the browser confirms the UI wires correctly.

## Preconditions

1. Server running: `go run .` from `/home/elendal/IdeaProjects/workspace` (required — go:embed, no live reload)
2. Browser open at `http://localhost:7690/?project=workspace` (or deployed host)
3. Active project has at least one task in **done** status (to test archive button)
4. DevTools console open (for diagnostic JS snippets)
5. Network tab open with "EventStream" filter visible (to confirm SSE events)

## Smoke Test

Open the board. Confirm: (a) "Show Archived" button visible in the board header, (b) no Archive button on any non-done card, (c) `state.showArchived === false` in console.

---

## Test Cases

### 1. Archive button — done-card only

1. Scan all columns. Identify a **done**-status card and a **planning** or **in_progress** card.
2. Inspect the done card — confirm an "Archive" button is present in its action area.
3. Inspect the non-done card — confirm **no** Archive button.
4. **Expected:** Archive button present exclusively on done-status, non-archived cards.

---

### 2. Archive a task — disappears from default view

1. Click the "Archive" button on a done-status card.
2. **Expected:** The card immediately disappears from the board (no page reload needed — SSE `task_updated` triggers `loadTasks()`).
3. Confirm in console: `state.tasks.find(t => t.id === <archived-id>)` — task should be absent (filtered out by default `loadTasks()`).
4. **Expected:** Task not present in `state.tasks` after archive.

---

### 3. Archived card data integrity — title and status preserved

1. After archiving a task (Test Case 2), run in console:
   ```
   fetch('/workspace/api/projects/workspace/tasks?include_archived=true').then(r=>r.json()).then(d=>console.log(d.find(t=>t.id===<id>)))
   ```
2. **Expected:** Task record shows original `title`, `status: "done"`, `archived: true` — no empty/zeroed fields (D033 validation).

---

### 4. "Show Archived" toggle — reveals archived cards with distinct style

1. Click "Show Archived" in the board header.
2. **Expected:**
   - Button text changes to "Hide Archived"
   - `state.showArchived === true` in console
   - The previously-archived card reappears in the done column
   - Card has visually distinct style: reduced opacity (~0.55) and dashed border
3. Confirm in console: `document.querySelectorAll('.archived-card').length` returns ≥ 1.

---

### 5. "Hide Archived" toggle — hides archived cards again

1. (Continuing from Test Case 4 with toggle active) Click "Hide Archived".
2. **Expected:**
   - Button text reverts to "Show Archived"
   - `state.showArchived === false` in console
   - Archived card disappears from the board again
   - `document.querySelectorAll('.archived-card').length` returns 0

---

### 6. Child count badge — visible on parent card

1. Create a "Parent Task" via the quick-create form (planning column).
2. Open the parent task's modal. Click "+ Add Subtask", enter "Child One" in the prompt.
3. Close the modal. **Expected:** Parent card shows badge `"▸ 1 subtask(s)"` after the board reloads.
4. Open parent modal again, add another subtask "Child Two".
5. **Expected:** Badge updates to `"▸ 2 subtask(s)"`.
6. Confirm: `state.tasks.find(t=>t.title==='Parent Task').child_count` returns 2.

---

### 7. Subtask list in modal — lists children, clickable

1. Open the parent task's modal (from Test Case 6).
2. **Expected:** "Subtasks" section visible with two entries: "Child One" and "Child Two" as clickable buttons.
3. Click "Child One".
4. **Expected:** The parent modal closes (or is replaced) and the child task's modal opens showing "Child One" as the title.

---

### 8. Parent link in modal — scroll and highlight

1. Open "Child One"'s modal.
2. **Expected:** A "Parent: Parent Task" link is visible in the modal.
3. Click the parent link.
4. **Expected:**
   - Modal closes (or stays open)
   - Board scrolls so the "Parent Task" card is visible in the viewport
   - "Parent Task" card briefly flashes (background color animation via `task-card-highlight`)
   - Flash animation completes and card returns to normal after ~1500ms

---

### 9. Parent picker — populate and exclude self/children

1. Open any task's modal that is **not** a parent or child (fresh task).
2. Inspect `#modal-parent` select options.
3. **Expected:** Select contains "— No parent —" plus all other tasks **excluding** the current task itself.
4. Open the parent task's modal (from Test Case 6, which has 2 children).
5. Inspect `#modal-parent` select options.
6. **Expected:** "Child One" and "Child Two" are **absent** from the picker options (direct-child cycle guard).
7. Confirm in console: `document.getElementById('modal-parent').options` — verify self and children are not listed.

---

### 10. Set parent via picker — badge appears on new parent

1. Open a task that currently has no parent (verify `dataset.original === ""`).
2. In the `#modal-parent` select, choose "Parent Task".
3. Click Save.
4. **Expected:**
   - PUT is sent with `parent_id: <parentTaskId>` in body
   - After board reload, the "Parent Task" badge count increments by 1
5. Re-open the child modal. **Expected:** `#modal-parent` shows "Parent Task" selected; `dataset.original` matches parent task id.

---

### 11. Clear parent via picker — badge decrements

1. Open the task set as child in Test Case 10.
2. In `#modal-parent` select, choose "— No parent —".
3. Click Save.
4. **Expected:**
   - PUT is sent with `parent_id: 0` (clear sentinel)
   - After board reload, "Parent Task" badge count decrements by 1
5. Verify `#modal-parent-link` in the modal is empty (no parent link shown).

---

### 12. Parent picker — no-change sentinel (no PUT modification)

1. Open a task that already has a parent set.
2. Do NOT change the `#modal-parent` select. Change some other field (e.g., description).
3. Click Save.
4. **Expected:** PUT body does **not** contain `parent_id` field (omit sentinel — value equals `dataset.original`).
5. Verify in Network tab: PUT request body for the save does not include `parent_id`.

---

## Edge Cases

### Scroll-to-parent when parent is archived and not in DOM

1. Archive the parent task of a child task (parent must be in done column and archived).
2. Open the child task's modal.
3. Confirm the parent link shows as non-interactive text (no click handler) since `state.tasks` won't contain an archived parent unless `showArchived` is active.
4. If parent link is still interactive: click it.
5. **Expected:** No crash, no error in console — `scrollToParent()` silently does nothing when `querySelector` returns null.

### Add Subtask with no title (empty prompt)

1. Open any task's modal. Click "+ Add Subtask".
2. In the browser prompt, enter nothing or click Cancel.
3. **Expected:** No POST is sent; no error; modal remains open and unchanged.

### Archive button absent on in-progress card

1. Find a task in the **in_progress** or **testing** column.
2. Confirm zero Archive buttons on those cards.
3. Move a task to **done** via drag-drop or modal status change.
4. **Expected:** Archive button appears on the newly-done card after board reload.

### Cycle guard — child cannot select its parent as grandparent

1. Make a three-task chain: A (parent) → B (child) → open B's modal.
2. In B's parent picker, confirm A is present (B can select A as parent — that's correct).
3. Open A's modal. Confirm B is excluded from A's parent picker (direct child guard).
4. **Expected:** Picker prevents A from setting B as its parent.

---

## Failure Signals

- Archive button appears on a non-done card → `createTaskCard()` condition broken
- Archiving a task zeroes its title or status → D033 fix not applied; archive PUT not including existing fields
- "Show Archived" toggle has no effect → `state.showArchived` not being read in `loadTasks()`; check URL in Network tab
- `archived-card` class missing on revealed archived tasks → `t.archived` field missing from wire format or JS condition wrong
- Child count badge absent after Add Subtask → `child_count` not returned by server after PUT; check `state.tasks.find(t=>t.id===N).child_count`
- Parent picker includes self → self-exclusion guard broken in picker population loop
- Parent picker includes direct children → cycle-guard condition broken
- Add Subtask creates task but doesn't link parent → PUT step failed; check console for `'add-subtask PUT parent failed'`
- Flash animation doesn't fire → `task-card-highlight` class not being added or CSS keyframe missing
- Flash animation doesn't stop → `setTimeout` not clearing the class; card permanently highlighted
- saveModal sends `parent_id` when picker unchanged → `dataset.original` not set in `openModal()`; sentinel logic broken

---

## Requirements Proved By This UAT

- None of R001–R010 (all validated in M001). S03 implements M002 UX features not yet mapped to REQUIREMENTS.md.

## Not Proven By This UAT

- Backend data model (parent_id FK, archived column, child_count query) — proved by S01 contract tests
- SSE event propagation for task_updated — proved by M001/S05 contract tests
- Data persistence across server restart — proved by S01 schema migration tests; archive/parent_id survive restart by construction

## Notes for Tester

- **Server restart required** after any `web/index.html` edit — `go:embed` compiles it in at build time. Browser reload alone serves the old binary. This is the most common confusion point.
- The `state` object and all functions (`loadTasks`, `scrollToParent`, `openModal`, `saveModal`) are accessible from browser devtools console — use them freely for diagnostic verification.
- Test database may have orphan tasks (ids 12, 14, 16, 18–22) from T02 development — ignore them, they're harmless.
- The archive PUT sentinel (D033) is load-bearing: if you see tasks losing their title after archive, the fix has regressed.
- The Add Subtask two-step (D035) shows as two sequential Network requests: POST /tasks then PUT /tasks/:id — both should return 200.
