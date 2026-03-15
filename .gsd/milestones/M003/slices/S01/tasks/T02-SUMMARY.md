---
id: T02
parent: S01
milestone: M003
provides:
  - web/e2e/project-list.spec.ts — test 1 (project list renders)
  - web/e2e/project-switch.spec.ts — test 2 (project switch + 4 columns)
  - web/e2e/kanban-columns.spec.ts — test 3 (4 columns with correct labels)
  - web/e2e/task-quick-create.spec.ts — test 4 (quick-create form → card appears)
  - web/e2e/task-modal-open.spec.ts — test 5 (card click → modal with title)
  - web/e2e/task-modal-edit.spec.ts — test 6 (edit title in modal → card updates)
  - web/e2e/task-delete.spec.ts — test 7 (modal delete → card gone)
  - web/e2e/task-drag-cross-column.spec.ts — test 8 (drag planning → in_progress)
key_files:
  - web/e2e/project-list.spec.ts
  - web/e2e/project-switch.spec.ts
  - web/e2e/kanban-columns.spec.ts
  - web/e2e/task-quick-create.spec.ts
  - web/e2e/task-modal-open.spec.ts
  - web/e2e/task-modal-edit.spec.ts
  - web/e2e/task-delete.spec.ts
  - web/e2e/task-drag-cross-column.spec.ts
key_decisions:
  - D047: dispatchEvent('dragstart') on source card to set script-scope dragId; page.dragAndDrop() does not work because dragId is let-scoped
patterns_established:
  - API task creation via request fixture (POST before test, DELETE in afterEach) — used in tests 5, 6, 7, 8
  - navigate to /workspace?project=workspace in every test; await task-create-form visibility before filling
  - afterEach cleanup: module-level let taskId captured in test body, deleted in afterEach
  - drag tests: dispatchEvent('dragstart') on source → dispatchEvent('drop') on target column; waitForResponse(PATCH /status) to confirm handler fired; PATCH /status returns 204
observability_surfaces:
  - npm run e2e -- --grep "<spec-name>" --reporter=list to isolate any single test
  - web/test-results/ contains per-test screenshots and traces for failures
  - afterEach DELETE failures appear as afterEach errors in the Playwright HTML report (data leakage signal)
duration: 45m
verification_result: passed
completed_at: 2026-03-14
blocker_discovered: false
---

# T02: Core board tests — project list, switch, columns, task CRUD, cross-column drag (tests 1–8)

**8 spec files written and all 8 tests green in 3.1s against the live server at :7690.**

## What Happened

Wrote all 8 spec files covering the primary kanban interaction loop. Tests 1–7 were straightforward. Test 8 (drag) required investigation of why `page.dragAndDrop()` wasn't working.

Root cause of drag test failure: `dragId` in the app script is declared with `let` — it is NOT accessible via `window.dragId`. `page.dragAndDrop()` uses CDP synthetic drag events which did not reliably trigger the `addEventListener('dragstart', ...)` handler. Setting `window.dragId` via `page.evaluate()` had no effect because `onColDrop` reads the closure-scoped `dragId`, not `window.dragId`.

Fix: dispatch `dragstart` on the source card via `page.dispatchEvent()`, which triggers the registered `addEventListener('dragstart', ...)` handler and sets the script-scope `dragId` and `dragSourceStatus`. Then dispatch `drop` on the target column. Use `waitForResponse` to assert the PATCH /status request fired and returned 2xx (actual: 204 No Content, not 200).

Additional finding: the `PATCH /tasks/{id}/status` endpoint returns 204, not 200. The app code correctly uses `r.ok` (covers 2xx range), so this was never a functional issue — only the test assertion needed adjustment.

## Verification

```
cd web && npm run e2e -- --grep "project-list|project-switch|kanban-columns|quick-create|modal|drag-cross" --reporter=list
```
Output: **8 passed (3.1s)**

Individual test results:
- ✓ kanban-columns.spec.ts — 4 columns with correct labels
- ✓ project-switch.spec.ts — URL, title, 4 columns visible
- ✓ project-list.spec.ts — project list loads, "workspace" present
- ✓ task-delete.spec.ts — modal delete removes card
- ✓ task-drag-cross-column.spec.ts — drag fires PATCH, card moves columns
- ✓ task-modal-open.spec.ts — card click opens modal with correct title
- ✓ task-modal-edit.spec.ts — title edit + save updates card
- ✓ task-quick-create.spec.ts — form submit creates card in planning column

## Diagnostics

- `npm run e2e -- --grep "drag-cross" --reporter=list` — isolate drag test
- `npm run e2e -- --grep "modal" --reporter=list` — isolate modal tests
- Drag test uses `page.waitForResponse` for the PATCH /status call — if this times out, it means `dragstart` didn't set script-scope `dragId`
- `web/test-results/` — screenshots + traces for any failing test

## Deviations

- **Drag test approach**: Plan specified `page.dragAndDrop()`. Changed to `page.dispatchEvent('dragstart')` + `page.dispatchEvent('drop')` after root-cause analysis proved `dragId` is `let`-scoped and invisible to window. Decision recorded in D047.
- **PATCH status code**: The `/tasks/{id}/status` PATCH returns 204 (not 200 as assumed). Changed `expect(resp.status()).toBe(200)` to `expect(resp.ok()).toBe(true)`.

## Known Issues

None.

## Files Created/Modified

- `web/e2e/project-list.spec.ts` — test 1: project list renders with "workspace" visible
- `web/e2e/project-switch.spec.ts` — test 2: URL, board title, 4 columns visible
- `web/e2e/kanban-columns.spec.ts` — test 3: 4 columns with Planning/In Progress/Testing/Done headers
- `web/e2e/task-quick-create.spec.ts` — test 4: quick-create form → card in planning; afterEach DELETE
- `web/e2e/task-modal-open.spec.ts` — test 5: API POST, card click → modal with title; afterEach DELETE
- `web/e2e/task-modal-edit.spec.ts` — test 6: API POST, open modal, edit title, save → card updated; afterEach DELETE
- `web/e2e/task-delete.spec.ts` — test 7: API POST, modal delete → card gone (no afterEach needed)
- `web/e2e/task-drag-cross-column.spec.ts` — test 8: API POST, dispatchEvent drag, PATCH fires, card in in_progress; afterEach DELETE
- `.gsd/DECISIONS.md` — appended D047 (drag test dispatchEvent pattern)
