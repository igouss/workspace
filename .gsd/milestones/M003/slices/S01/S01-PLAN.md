# S01: Playwright E2E Test Suite

**Goal:** A 16-test Playwright suite runs against the vanilla JS app at `:7690` via `npm run e2e` and exits 0 — the migration safety net exists before any Preact code is written.

**Demo:** `cd web && npm run e2e` produces 16 passed tests in Chromium. Tests cover project list render, project switching, 4-column kanban render, task quick-create, modal open/edit/delete, cross-column drag, within-column drag reorder, archive toggle, subtask count badge, label create/assign, session CRUD, GSD tab, SSE two-context propagation, and terminal toggle. No test data leaks between runs.

## Must-Haves

- `web/package.json` with `"e2e": "playwright test"` script and `@playwright/test@1.58.2` devDependency
- `web/playwright.config.ts` with `baseURL: 'http://localhost:7690'`, `reuseExistingServer: !process.env.CI`, Chromium only
- 16 spec files in `web/e2e/` — one per entry in the test coverage plan from S01-RESEARCH.md
- All 16 tests pass green against the running vanilla JS server at `:7690`
- Tests use `request` fixture for API setup/teardown; no test data persists after suite
- All tests navigate with `?project=workspace` param — no dependency on UI project-click

## Proof Level

- This slice proves: contract verification (behavioral baseline captured against vanilla JS app before migration)
- Real runtime required: yes (server at `:7690` must be running or started by Playwright webServer config)
- Human/UAT required: no

## Verification

- `cd web && npm run e2e` exits 0, reporter shows 16/16 passed
- `cd web && npm run e2e -- --reporter=list` prints each test name green (CI-readable format)
- On failure: `web/playwright-report/index.html` shows which tests failed with screenshots and traces; `web/test-results/` contains per-test trace zips inspectable via `npx playwright show-trace web/test-results/<test>/trace.zip`; `npm run e2e -- --grep "<test-name>" --reporter=list` isolates a single failing spec

## Observability / Diagnostics

- Runtime signals: Playwright HTML report at `web/playwright-report/index.html`; failed test screenshots + traces at `web/test-results/`
- Inspection surfaces: `npm run e2e -- --reporter=list` for compact output; `npm run e2e -- --debug` for interactive step-through; `npm run e2e -- --grep "sse"` to run a single spec group
- Failure visibility: each failed test captures network request log + Playwright retry trace; `request` fixture DELETE failures surface as afterEach errors indicating test data leakage
- Redaction constraints: none

## Integration Closure

- Upstream surfaces consumed: vanilla JS server at `:7690`; DOM IDs from `web/index.html` (`.project-item`, `.kanban-col[data-status]`, `#modal-overlay`, `#task-title-input`, etc.); API routes documented in S01-RESEARCH.md for `request` fixture setup/teardown
- New wiring introduced: `web/package.json` `e2e` script; `web/playwright.config.ts`; `web/e2e/` test directory
- What remains before milestone is usable end-to-end: S02 (Vite scaffold + Go embed change)

## Tasks

- [x] **T01: Playwright scaffold — package.json, config, browser install** `est:30m`
  - Why: Nothing runs until Playwright is installed locally and configured; `npm run e2e` must be a valid command before any test files exist
  - Files: `web/package.json`, `web/playwright.config.ts`, `web/.gitignore`
  - Do: Create `web/package.json` (minimal — Playwright devDependency only; S02 will expand it); `npm install` in `web/`; `npx playwright install chromium`; create `playwright.config.ts` with `baseURL`, `reuseExistingServer: !process.env.CI`, `reporter: [list, html]`, `projects: [chromium]` only, `webServer` pointing at `go run . -port 7690` from `../`; add `playwright-report/`, `test-results/`, `node_modules/` to `web/.gitignore`
  - Verify: `cd web && npx playwright test --list` exits 0 (0 tests found is expected at this stage); `cd web && npm run e2e` command is recognized
  - Done when: `npm run e2e` is a valid command and Playwright config loads without error

- [x] **T02: Core board tests — project list, switch, columns, task CRUD, cross-column drag (tests 1–8)** `est:1.5h`
  - Why: Covers the primary kanban interaction loop — the paths most likely to break during migration
  - Files: `web/e2e/project-list.spec.ts`, `web/e2e/project-switch.spec.ts`, `web/e2e/kanban-columns.spec.ts`, `web/e2e/task-quick-create.spec.ts`, `web/e2e/task-modal-open.spec.ts`, `web/e2e/task-modal-edit.spec.ts`, `web/e2e/task-delete.spec.ts`, `web/e2e/task-drag-cross-column.spec.ts`
  - Do: Write each spec using `@playwright/test`; navigate to `/workspace?project=workspace` in every `beforeEach`; use `request` fixture `afterEach` to DELETE any tasks created; wait for selectors not fixed delays; drag test uses `page.dragAndDrop('.kanban-col[data-status="planning"] .task-card', '.kanban-col[data-status="in_progress"] .kanban-cards')` and asserts card appears in target column
  - Verify: `cd web && npm run e2e -- --grep "project-list|project-switch|kanban-columns|quick-create|modal|drag-cross"` all pass
  - Done when: Tests 1–8 all green; no test-created tasks remain after suite

- [x] **T03: Advanced tests — drag reorder, archive, subtask badge, label, session, GSD tab, SSE, terminal (tests 9–16) + full suite** `est:1.5h`
  - Why: Covers the complex behaviors (multi-step API setup, two-context SSE, class-state assertions) and delivers the final green run proving the safety net is complete
  - Files: `web/e2e/task-drag-reorder.spec.ts`, `web/e2e/archive-toggle.spec.ts`, `web/e2e/subtask-badge.spec.ts`, `web/e2e/label-create.spec.ts`, `web/e2e/session-create-delete.spec.ts`, `web/e2e/gsd-tab.spec.ts`, `web/e2e/sse-propagation.spec.ts`, `web/e2e/terminal-toggle.spec.ts`
  - Do: SSE test opens two browser contexts via `browser.newContext()`, creates task in context A via `request` fixture, asserts `.task-card` visible in context B page using `toBeVisible()` (auto-retry handles timing); subtask badge test creates parent + child via API (`POST` × 2 + `PUT parent_id`) then asserts `.child-count-badge` text contains "▸ 1"; terminal test clicks `#terminal-toggle` and asserts `#terminal-area` has class `collapsed`, clicks again and asserts class `expanded`; label test creates label, assigns chip in modal, saves, asserts chip text on card; all tests delete created data in afterEach
  - Verify: `cd web && npm run e2e` — all 16 tests pass, exit 0; `web/playwright-report/index.html` shows 16/16
  - Done when: Full suite exits 0; Playwright HTML report shows 16 passed

## Files Likely Touched

- `web/package.json`
- `web/playwright.config.ts`
- `web/.gitignore`
- `web/e2e/project-list.spec.ts`
- `web/e2e/project-switch.spec.ts`
- `web/e2e/kanban-columns.spec.ts`
- `web/e2e/task-quick-create.spec.ts`
- `web/e2e/task-modal-open.spec.ts`
- `web/e2e/task-modal-edit.spec.ts`
- `web/e2e/task-delete.spec.ts`
- `web/e2e/task-drag-cross-column.spec.ts`
- `web/e2e/task-drag-reorder.spec.ts`
- `web/e2e/archive-toggle.spec.ts`
- `web/e2e/subtask-badge.spec.ts`
- `web/e2e/label-create.spec.ts`
- `web/e2e/session-create-delete.spec.ts`
- `web/e2e/gsd-tab.spec.ts`
- `web/e2e/sse-propagation.spec.ts`
- `web/e2e/terminal-toggle.spec.ts`
