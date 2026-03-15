---
estimated_steps: 4
estimated_files: 8
---

# T03: Advanced tests — drag reorder, archive, subtask badge, label, session, GSD tab, SSE, terminal (tests 9–16) + full suite

**Slice:** S01 — Playwright E2E Test Suite
**Milestone:** M003

## Description

Write the 8 remaining spec files covering complex behaviors that require multi-step API setup, two-context browser state, or class-state assertions. Then run the full 16-test suite to confirm the safety net is complete.

**Per-test specifics:**
- **task-drag-reorder (test 9):** API POST two tasks; navigate; drag lower card above upper card; reload and assert order persisted (or assert DOM order before reload)
- **archive-toggle (test 10):** API POST task with `status: 'done'`; navigate; assert archive button visible on card; click it; card disappears; click `#archive-toggle`; `.archived-card` appears
- **subtask-badge (test 11):** API POST parent task; API POST child task; API PUT child with `parent_id: parentId`; navigate; assert `.child-count-badge` text contains "▸ 1"; afterEach DELETE child then parent
- **label-create (test 12):** Click card to open modal; create label via modal form; chip appears; toggle chip (assigns to task); save; assert chip renders on card; cleanup label and task via API afterEach
- **session-create-delete (test 13):** Fill `#session-name-input`; submit; `#session-list` contains session name; find delete button; click; session gone
- **gsd-tab (test 14):** Click `#tab-gsd`; assert `#gsd-panel` visible and `#project-list` hidden (or non-visible); click `#tab-board`; assert board restored
- **sse-propagation (test 15):** Two browser contexts (same project); page1 loaded first; API POST task via `request` fixture; assert `.task-card` with matching title `toBeVisible()` on page2 (auto-retry handles SSE timing); afterEach DELETE
- **terminal-toggle (test 16):** Assert `#terminal-area` initial state; click `#terminal-toggle`; assert `#terminal-area` has class `collapsed`; click again; assert class `expanded`

## Steps

1. Write tests 9–12: `task-drag-reorder.spec.ts`, `archive-toggle.spec.ts`, `subtask-badge.spec.ts`, `label-create.spec.ts` — all with `request` fixture cleanup in afterEach
2. Write tests 13–16: `session-create-delete.spec.ts`, `gsd-tab.spec.ts`, `sse-propagation.spec.ts` (uses `browser.newContext()` for two-context setup), `terminal-toggle.spec.ts`
3. Run full suite: `cd web && npm run e2e` — fix any failures (selector drift, timing, cleanup order)
4. Confirm `web/playwright-report/index.html` shows 16/16 passed; commit is clean

## Must-Haves

- [ ] All 8 spec files exist in `web/e2e/`
- [ ] SSE test uses `browser.newContext()` for the second context — never `page.goto` in the same page; asserts with `toBeVisible()` (auto-retry), not a fixed wait
- [ ] Subtask badge test performs the two-POST + one-PUT parent_id setup via `request` fixture before navigating
- [ ] Archive test creates task with `status: 'done'` via API (archive button only appears on done+non-archived cards)
- [ ] Full suite `npm run e2e` exits 0 with 16/16 passed

## Verification

- `cd web && npm run e2e` exits 0, all 16 tests pass
- `cd web && npm run e2e -- --reporter=list` prints 16 lines, all green

## Observability Impact

- Signals added/changed: `web/playwright-report/index.html` is the definitive pass/fail record for the suite; each test's network log is embedded in the report
- How a future agent inspects this: `npm run e2e -- --grep "sse"` isolates the SSE test; `test-results/` contains per-test trace zips with full timeline for any failure
- Failure state exposed: SSE test failure will show whether the task card appeared at all (timing) or never appeared (SSE not connected); subtask badge failure shows whether badge is absent (parent_id not set) or wrong text

## Inputs

- `web/playwright.config.ts` — T01 output
- `web/e2e/` tests 1–8 — T02 output; confirms patterns (beforeEach nav, request fixture cleanup) are established
- S01-RESEARCH.md — subtask badge DOM selector (`.child-count-badge`), terminal class names (`collapsed`/`expanded`), archive button constraints, SSE timing notes, `browser.newContext()` pattern
- `web/index.html` — actual DOM for `#archive-toggle`, `#session-name-input`, `#session-list`, `#tab-gsd`, `#gsd-panel`, `#terminal-area`, `#terminal-toggle` selectors

## Expected Output

- `web/e2e/task-drag-reorder.spec.ts` — test 9
- `web/e2e/archive-toggle.spec.ts` — test 10
- `web/e2e/subtask-badge.spec.ts` — test 11
- `web/e2e/label-create.spec.ts` — test 12
- `web/e2e/session-create-delete.spec.ts` — test 13
- `web/e2e/gsd-tab.spec.ts` — test 14
- `web/e2e/sse-propagation.spec.ts` — test 15
- `web/e2e/terminal-toggle.spec.ts` — test 16
- Full `npm run e2e` run: 16/16 passed, exit 0 — S01 slice goal achieved
