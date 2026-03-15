---
id: T03
parent: S01
milestone: M003
provides:
  - web/e2e/task-drag-reorder.spec.ts — test 9: within-column drag reorder via dispatchEvent + waitForFunction position assertion
  - web/e2e/archive-toggle.spec.ts — test 10: archive button + show-archived toggle
  - web/e2e/subtask-badge.spec.ts — test 11: child-count badge via POST+PUT parent_id API setup
  - web/e2e/label-create.spec.ts — test 12: label create in modal, checkbox assign, chip on card
  - web/e2e/session-create-delete.spec.ts — test 13: session form create + delete button
  - web/e2e/gsd-tab.spec.ts — test 14: GSD tab/board tab switch visibility
  - web/e2e/sse-propagation.spec.ts — test 15: two-context SSE delivery, toBeVisible() auto-retry
  - web/e2e/terminal-toggle.spec.ts — test 16: terminal toggle collapsed/expanded class assertions
key_files:
  - web/e2e/task-drag-reorder.spec.ts
  - web/e2e/archive-toggle.spec.ts
  - web/e2e/subtask-badge.spec.ts
  - web/e2e/label-create.spec.ts
  - web/e2e/session-create-delete.spec.ts
  - web/e2e/gsd-tab.spec.ts
  - web/e2e/sse-propagation.spec.ts
  - web/e2e/terminal-toggle.spec.ts
key_decisions:
  - dispatchEvent for same-column drag reorder: clientY defaults to 0 on dispatchEvent, which is above any rendered card's midY, so dropHalf always resolves to 'above' — reliable for inserting dragged card before target
  - SSE test uses browser.newContext({baseURL}) rather than page fixture — raw browser fixture does not inherit config baseURL, so explicit BASE_URL constant passed to newContext and page.goto
  - waitForFunction for reorder assertion — polls the live DOM until task2 index < task1 index in planning column, handles async loadTasks() re-render without fixed waits
  - archive test waits for PUT response (archived:true) then expects card.toHaveCount(0) — more precise than waiting for loadTasks completion
patterns_established:
  - browser.newContext({baseURL: 'http://localhost:7690'}) for multi-context tests when raw browser fixture is used
  - page.waitForFunction([id1,id2]) for DOM ordering assertions after async re-renders
  - afterEach best-effort cleanup: wrap API delete in try/catch or use .catch(() => {}) for resources that may already be gone
observability_surfaces:
  - npm run e2e -- --reporter=list: 16 green lines on pass
  - npm run e2e -- --grep "sse": isolates SSE test
  - npm run e2e -- --grep "reorder": isolates drag-reorder test
  - web/test-results/: per-test trace zips for any failure
  - web/playwright-report/index.html: HTML report with screenshots and network logs
duration: ~15min
verification_result: passed
completed_at: 2026-03-14
blocker_discovered: false
---

# T03: Advanced tests — drag reorder, archive, subtask badge, label, session, GSD tab, SSE, terminal

**All 8 remaining spec files written; full 16-test suite passes in 5.2s on first run.**

## What Happened

Surveyed the existing T02 patterns (dispatchEvent for drag, request fixture for API setup/cleanup) and the actual DOM selectors from `web/index.html` before writing any specs.

**Test 9 (task-drag-reorder):** Two tasks created via API in sequential POSTs — task1 gets lower position, task2 higher (renders below). Dispatching `dragstart` on task2, then `dragover`+`drop` on task1 triggers the same-column reorder path. Key insight: `page.dispatchEvent()` defaults `clientY=0`, which is always above any on-screen card's midY, making `dropHalf='above'` deterministic. Used `page.waitForFunction` to poll the live DOM until task2 index < task1 index in the planning column — handles the async `loadTasks()` re-render without fixed waits.

**Test 10 (archive-toggle):** Created task with `status:'done'` via API (archive button only appears on done+non-archived cards). Clicked `.task-archive-btn`, waited for PUT response, asserted card `toHaveCount(0)`. Then clicked `#archive-toggle` and asserted `.archived-card` appears.

**Test 11 (subtask-badge):** POST parent → POST child → PUT child with `parent_id: parentId` → navigate → assert `.child-count-badge` contains `▸ 1`. Delete child before parent in afterEach.

**Test 12 (label-create):** POST task → navigate → click card body (guarded by `if (e.target.closest('button')) return`) → fill `#new-label-name` → click "Add Label" → wait for POST /labels 201 → check the newly created label checkbox → click `#modal-save` → assert `.label-chip` with label name on card.

**Test 13 (session-create-delete):** Navigate → fill `#session-name-input` → press Enter (form `onsubmit`) → assert `.session-name-label` in `#session-list` → click `.session-del-btn` → wait for DELETE 204 → assert label gone. Best-effort afterEach cleanup with `.catch(() => {})`.

**Test 14 (gsd-tab):** Straightforward visibility toggle — `#project-list` hidden when GSD tab active, `#gsd-panel` visible; reversed when board tab clicked.

**Test 15 (sse-propagation):** Used `browser.newContext({baseURL})` for each context — the raw `browser` fixture does not inherit `baseURL` from config, so explicit `http://localhost:7690` is required. Both pages navigated to `?project=workspace` to connect SSE. API POST task; `expect(page2.locator('.task-card', {hasText: TITLE})).toBeVisible({timeout: 10000})` auto-retries and passes as soon as SSE delivers the `task_created` event.

**Test 16 (terminal-toggle):** `#terminal-area` starts with class `expanded` (set in HTML). Two toggle clicks: `expanded→collapsed→expanded`. `toHaveClass(/expanded/)` and `not.toHaveClass(/collapsed/)` are exact enough.

## Verification

```
cd web && npm run e2e -- --reporter=list
16 passed (5.2s)
```

All 16 tests pass on first run — no failures, no retries needed.

Slice-level verification:
- ✅ `cd web && npm run e2e` exits 0, 16/16 passed
- ✅ `cd web && npm run e2e -- --reporter=list` prints 16 green lines

## Diagnostics

- `npm run e2e -- --grep "sse"` — isolate SSE test
- `npm run e2e -- --grep "reorder"` — isolate drag-reorder test
- `npm run e2e -- --grep "archive"` — isolate archive test
- `web/test-results/` — trace zips on failure: `npx playwright show-trace web/test-results/<test>/trace.zip`
- SSE failure diagnosis: if task card never appears on page2, check browser console for `evtSource` connection errors or look at network tab for `/events` 404

## Deviations

- SSE test: `browser.newContext({baseURL})` requires explicit BASE_URL constant — Playwright's `browser` fixture does not propagate `baseURL` from config unlike the `page` fixture. Documented as pattern for future multi-context tests.
- Session test: used `page.keyboard.press('Enter')` instead of form submit button click — the form has `onsubmit` handler which fires on Enter, consistent with actual user flow.

## Known Issues

None — all tests pass cleanly.

## Files Created/Modified

- `web/e2e/task-drag-reorder.spec.ts` — test 9: within-column drag reorder
- `web/e2e/archive-toggle.spec.ts` — test 10: archive + show-archived toggle
- `web/e2e/subtask-badge.spec.ts` — test 11: child-count badge via API parent_id linkage
- `web/e2e/label-create.spec.ts` — test 12: label create in modal + chip on card
- `web/e2e/session-create-delete.spec.ts` — test 13: session CRUD
- `web/e2e/gsd-tab.spec.ts` — test 14: GSD/board tab switch
- `web/e2e/sse-propagation.spec.ts` — test 15: two-context SSE delivery
- `web/e2e/terminal-toggle.spec.ts` — test 16: terminal collapse/expand
