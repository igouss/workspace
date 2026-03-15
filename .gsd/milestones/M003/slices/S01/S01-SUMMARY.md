---
id: S01
parent: M003
milestone: M003
provides:
  - web/package.json with e2e script and @playwright/test@1.58.2 devDependency
  - web/playwright.config.ts with baseURL:7690, reuseExistingServer:!CI, chromium-only
  - web/.gitignore excluding node_modules/, playwright-report/, test-results/, dist/
  - web/e2e/ — 16 spec files covering all critical paths of the vanilla JS app
  - Verified: `cd web && npm run e2e` exits 0, 16/16 passed in 4.8s
requires:
  - slice: none (first slice — runs against existing vanilla JS app at :7690)
affects:
  - S02: Vite scaffold inherits package.json; expands it with build/dev/lint scripts
  - S05: E2E suite re-run against Preact app proves migration parity
key_files:
  - web/package.json
  - web/playwright.config.ts
  - web/.gitignore
  - web/e2e/project-list.spec.ts
  - web/e2e/project-switch.spec.ts
  - web/e2e/kanban-columns.spec.ts
  - web/e2e/task-quick-create.spec.ts
  - web/e2e/task-modal-open.spec.ts
  - web/e2e/task-modal-edit.spec.ts
  - web/e2e/task-delete.spec.ts
  - web/e2e/task-drag-cross-column.spec.ts
  - web/e2e/task-drag-reorder.spec.ts
  - web/e2e/archive-toggle.spec.ts
  - web/e2e/subtask-badge.spec.ts
  - web/e2e/label-create.spec.ts
  - web/e2e/session-create-delete.spec.ts
  - web/e2e/gsd-tab.spec.ts
  - web/e2e/sse-propagation.spec.ts
  - web/e2e/terminal-toggle.spec.ts
key_decisions:
  - D047: dispatchEvent('dragstart') on source card — dragId is let-scoped, invisible to window; page.dragAndDrop() does not work
  - D048: browser.newContext({baseURL}) required for multi-context tests — raw browser fixture doesn't inherit config baseURL
  - D049: waitForFunction for reorder ordering assertion — handles async loadTasks() re-render without fixed delays
patterns_established:
  - API task creation via request fixture (POST before test, DELETE in afterEach) — used in 11 of 16 tests
  - Navigate to /workspace?project=workspace in every test; await task-create-form visibility before interacting
  - afterEach cleanup: module-level let taskId captured in test body, deleted in afterEach with .catch(() => {}) for idempotency
  - Drag tests: page.dispatchEvent('dragstart') on source → page.dispatchEvent('drop') on target → waitForResponse or waitForFunction to confirm handler fired
  - browser.newContext({baseURL: 'http://localhost:7690'}) for multi-context SSE tests
  - page.waitForFunction([id1, id2]) for DOM ordering assertions after async re-renders
observability_surfaces:
  - npm run e2e -- --reporter=list: 16 green lines on pass; each line shows test name for CI readability
  - npm run e2e -- --grep "<name>": isolate single spec group
  - web/playwright-report/index.html: HTML report with screenshots, network logs, traces for failures
  - web/test-results/: per-test trace zips; inspect via npx playwright show-trace web/test-results/<test>/trace.zip
  - afterEach DELETE failures in Playwright HTML report signal test data leakage
drill_down_paths:
  - .gsd/milestones/M003/slices/S01/tasks/T01-SUMMARY.md
  - .gsd/milestones/M003/slices/S01/tasks/T02-SUMMARY.md
  - .gsd/milestones/M003/slices/S01/tasks/T03-SUMMARY.md
duration: ~75min across 3 tasks
verification_result: passed
completed_at: 2026-03-14
---

# S01: Playwright E2E Test Suite

**16-test Playwright suite passes in 4.8s against the vanilla JS app — the migration safety net exists before any Preact code is written.**

## What Happened

Three tasks built the complete E2E safety net sequentially.

**T01 (scaffold):** Created `web/package.json` (minimal — Playwright devDependency only, `e2e` script), `web/playwright.config.ts` (baseURL `:7690`, Chromium only, `reuseExistingServer: !process.env.CI`, webServer pointing at `go run .` from `../`), and `web/.gitignore`. Installed `@playwright/test@1.58.2`. Chromium 1208 was already cached. Config validated cleanly via `npx playwright test --list` (output: "Total: 0 tests in 0 files" — the expected non-error state when no specs exist yet). Note: Playwright 1.58.2 exits code 1 on "no tests found" — this is intentional, not a config error.

**T02 (core board tests, tests 1–8):** Wrote 8 spec files covering the primary kanban loop — project list render, project switching, 4-column layout, quick-create, modal open/edit/delete, and cross-column drag. Tests 1–7 were straightforward using the `request` fixture for API setup/teardown and `page.waitForSelector` for DOM confirmation. Test 8 (cross-column drag) revealed that `page.dragAndDrop()` doesn't work here: `dragId` in the app script is `let`-scoped, invisible to `window`, so CDP synthetic drag events can't set it. Fix: `page.dispatchEvent('dragstart')` on the source card triggers the registered `addEventListener` handler, setting `dragId` correctly. Then `page.dispatchEvent('drop')` on the target column. `waitForResponse` on the PATCH /status confirms the handler fired (response is 204, not 200 as assumed). All 8 passed in 3.1s on first run. Decision recorded as D047.

**T03 (advanced tests, tests 9–16 + full suite verification):** Wrote the remaining 8 spec files. Key challenges and solutions:
- *Within-column drag reorder (test 9):* `dispatchEvent` sets clientY=0, which is always above any rendered card's midY, making `dropHalf='above'` deterministic. Used `page.waitForFunction([id1, id2])` to poll the live DOM for ordering — handles async `loadTasks()` re-render cleanly. (D049)
- *Archive toggle (test 10):* Created task with `status:'done'` (archive button only appears on done+non-archived cards). Awaited the PUT response before asserting `toHaveCount(0)`.
- *Subtask badge (test 11):* POST parent → POST child → PUT child with `parent_id` → navigate → assert `.child-count-badge` contains `▸ 1`. Delete child before parent in afterEach.
- *Label assign (test 12):* POST task → navigate → click card body (guarded region) → create label → check checkbox → save → assert `.label-chip` on card.
- *Session CRUD (test 13):* Fill `#session-name-input`, press Enter (form `onsubmit`), assert `.session-name-label`, click delete, await DELETE 204.
- *SSE two-context (test 15):* `browser.newContext({baseURL: 'http://localhost:7690'})` — raw `browser` fixture doesn't inherit config baseURL unlike `page`. Both contexts navigate to `?project=workspace`. POST task via API; `toBeVisible({timeout:10000})` on page2 auto-retries and passes as soon as SSE delivers `task_created`. (D048)

Full suite: **16 passed in 4.8s** — no failures, no retries, no test data leaking between runs.

## Verification

```
cd web && npm run e2e -- --reporter=list
16 passed (4.8s)
```

All 16 tests green in a single run:
- ✓ project-list.spec.ts — project list renders with "workspace"
- ✓ project-switch.spec.ts — URL, title, 4 columns visible
- ✓ kanban-columns.spec.ts — 4 columns with Planning/In Progress/Testing/Done headers
- ✓ task-quick-create.spec.ts — quick-create form → card in planning column
- ✓ task-modal-open.spec.ts — card click → modal with matching title
- ✓ task-modal-edit.spec.ts — title edit + save → card updated
- ✓ task-delete.spec.ts — modal delete → card gone
- ✓ task-drag-cross-column.spec.ts — drag fires PATCH, card moves to in_progress
- ✓ task-drag-reorder.spec.ts — within-column drag inserts card above target
- ✓ archive-toggle.spec.ts — archive hides card; toggle reveals archived-card
- ✓ subtask-badge.spec.ts — child-count badge shows ▸ 1 after parent_id link
- ✓ label-create.spec.ts — label create + assign → chip on card
- ✓ session-create-delete.spec.ts — session form create + delete
- ✓ gsd-tab.spec.ts — board/GSD tab visibility toggle
- ✓ sse-propagation.spec.ts — task created in context A appears in context B via SSE
- ✓ terminal-toggle.spec.ts — toggle button cycles expanded↔collapsed CSS class

## Requirements Advanced

- R024 — Playwright E2E test suite now exists; 16 tests cover all specified critical paths; baseline green against vanilla JS app

## Requirements Validated

- R024 — Validated: `npm run e2e` exits 0, 16/16 passed against vanilla JS app; migration safety net confirmed; HTML report at `web/playwright-report/index.html` confirms all green

## New Requirements Surfaced

- none

## Requirements Invalidated or Re-scoped

- none

## Deviations

- **Drag test approach (T02):** Plan specified `page.dragAndDrop()`. Changed to `dispatchEvent('dragstart')` + `dispatchEvent('drop')` after root-cause analysis — `dragId` is `let`-scoped, not on `window`. Decision D047.
- **PATCH status endpoint returns 204 not 200 (T02):** `waitForResponse` assertion adjusted to `resp.ok()` (covers 2xx range) rather than `expect(status).toBe(200)`.
- **SSE test requires explicit baseURL in newContext (T03):** `browser.newContext()` does not inherit config `baseURL`. Explicit constant required. Decision D048.
- **Session test uses keyboard.press('Enter') not button click (T03):** Session form uses `onsubmit` handler which fires on Enter; consistent with actual user flow.

## Known Limitations

- Tests run in Chromium only — cross-browser drag-drop reliability issues were the deciding factor (per S01-RESEARCH.md). WebKit and Firefox not covered.
- `page.dragAndDrop()` does not work for this app's drag implementation due to `let`-scoped `dragId`. If the Preact migration changes drag to use a ref or signal (not a closure variable), the dispatchEvent approach may need revisiting.
- The PATCH /tasks/{id}/status endpoint returns 204 — if this changes in a future API refactor, `waitForResponse` assertions using `resp.ok()` will still pass; explicit status code checks would not.

## Follow-ups

- S05 will re-run this exact suite against the Preact app to prove behavioral parity — that is the primary purpose of this safety net.
- If the Preact migration changes any DOM selectors, update corresponding spec files in S03/S04 tasks (not here — the vanilla JS baseline should remain untouched until S05).

## Files Created/Modified

- `web/package.json` — minimal package: name, private, e2e script, @playwright/test@1.58.2 devDependency
- `web/playwright.config.ts` — testDir ./e2e, baseURL :7690, chromium only, reuseExistingServer, webServer
- `web/.gitignore` — node_modules/, playwright-report/, test-results/, dist/
- `web/e2e/project-list.spec.ts` — test 1: project list renders with "workspace"
- `web/e2e/project-switch.spec.ts` — test 2: URL, board title, 4 columns visible
- `web/e2e/kanban-columns.spec.ts` — test 3: 4 columns with correct status labels
- `web/e2e/task-quick-create.spec.ts` — test 4: quick-create form → card in planning
- `web/e2e/task-modal-open.spec.ts` — test 5: card click → modal with matching title
- `web/e2e/task-modal-edit.spec.ts` — test 6: edit title in modal + save → card updated
- `web/e2e/task-delete.spec.ts` — test 7: modal delete → card gone
- `web/e2e/task-drag-cross-column.spec.ts` — test 8: drag fires PATCH, card moves columns
- `web/e2e/task-drag-reorder.spec.ts` — test 9: within-column drag reorders above target
- `web/e2e/archive-toggle.spec.ts` — test 10: archive hides card; toggle reveals archived-card
- `web/e2e/subtask-badge.spec.ts` — test 11: child-count badge after parent_id link
- `web/e2e/label-create.spec.ts` — test 12: label create in modal + chip on card
- `web/e2e/session-create-delete.spec.ts` — test 13: session form create + delete
- `web/e2e/gsd-tab.spec.ts` — test 14: board/GSD tab visibility toggle
- `web/e2e/sse-propagation.spec.ts` — test 15: two-context SSE delivery
- `web/e2e/terminal-toggle.spec.ts` — test 16: terminal collapse/expand class assertion
- `.gsd/DECISIONS.md` — appended D047 (drag dispatchEvent), D048 (SSE newContext baseURL), D049 (waitForFunction reorder)

## Forward Intelligence

### What the next slice should know
- `web/package.json` is intentionally minimal — S02 adds `build`, `dev`, `lint` scripts and the Vite/Preact/TypeScript devDependencies. Don't overwrite the `e2e` script or the `@playwright/test` dependency.
- The Playwright `webServer` config points at `go run . -port 7690` from `../`. If the Go server startup command changes in S02, update `playwright.config.ts` accordingly.
- The `reuseExistingServer: !process.env.CI` pattern means local dev runs reuse the running server at `:7690` — no restart needed. CI starts fresh. This is intentional.
- All 16 tests navigate with `?project=workspace` — they depend on the "workspace" project existing in the DB. This is a real git repo in `~/IdeaProjects/workspace` and will always be discovered.

### What's fragile
- Drag tests depend on `dragstart`/`drop` dispatchEvent pattern — if S03/S04 changes drag to use a stateful ref (Preact signal or useRef) instead of a closure variable, this pattern still works. But if Preact's synthetic event system interferes with native `dragstart` dispatch, tests may need updating.
- SSE test (test 15) has a 10-second timeout for `toBeVisible()`. If server SSE fan-out latency increases (e.g., under load), this could flake. Currently confirmed < 100ms.
- The `label-create` test (test 12) clicks the card body to open the modal — the guard `if (e.target.closest('button')) return` means clicks on any button within the card body won't open the modal. The test clicks `.task-card[data-id="..."]` directly, which is safe unless a button overlay is added in migration.

### Authoritative diagnostics
- `cd web && npm run e2e -- --reporter=list` — canonical pass/fail signal; 16 green lines = all clear
- `web/playwright-report/index.html` — first place to look on failure; shows which test failed with screenshots and the last network request before failure
- `npm run e2e -- --grep "<test-name>"` — isolate a single failing spec without running the full suite
- `npx playwright show-trace web/test-results/<test>/trace.zip` — step-by-step DOM + network replay for any failed test

### What assumptions changed
- `page.dragAndDrop()` was assumed to work → it doesn't for let-scoped `dragId`; dispatchEvent pattern required
- PATCH /status was assumed to return 200 → actual is 204; `resp.ok()` is the correct assertion
- `browser` fixture was assumed to inherit config `baseURL` → it doesn't; `browser.newContext({baseURL})` required
- Playwright 1.58.2 exits code 1 on "no tests found" → expected; not a config error
