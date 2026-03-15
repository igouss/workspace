---
estimated_steps: 4
estimated_files: 8
---

# T02: Core board tests — project list, switch, columns, task CRUD, cross-column drag (tests 1–8)

**Slice:** S01 — Playwright E2E Test Suite
**Milestone:** M003

## Description

Write the 8 spec files covering the primary kanban interaction loop. These tests are the migration's most critical safety net — they prove the core product works before any Preact code is written.

All tests follow the same pattern:
- Navigate to `/workspace?project=workspace` in `beforeEach` (project param avoids UI project-click dependency)
- Use `request` fixture for `afterEach` DELETE cleanup (no leftover test data)
- Wait for selectors, never for fixed durations

**Constraints from research:**
- `#task-create-form` is `display:none` until project selected — `?project=workspace` param triggers `switchProject()` automatically; wait for `#task-create-form` to be visible before filling
- Cards are `.task-card[data-id]` — wait for the card to appear after POST/create, not after a fixed timeout
- Drag test: `page.dragAndDrop()` fires HTML5 drag events in Chromium; assert by card's presence in target column `.kanban-col[data-status="in_progress"] .task-card[data-id]` after drop

## Steps

1. Write tests 1–4: `project-list.spec.ts` (`.project-item` count > 0, "workspace" visible), `project-switch.spec.ts` (URL contains `?project=workspace`, `#board-project-title` visible, 4 columns visible), `kanban-columns.spec.ts` (4 `.kanban-col[data-status]` elements, headers "Planning"/"In Progress"/"Testing"/"Done"), `task-quick-create.spec.ts` (fill `#task-title-input`, submit `#task-create-form`, assert `.task-card` in planning col; afterEach DELETE)
2. Write tests 5–7: `task-modal-open.spec.ts` (API POST task, click card, `#modal-overlay` visible, `#modal-title` value matches task title; afterEach DELETE), `task-modal-edit.spec.ts` (API POST, open modal, clear+type new title, click `#modal-save`, modal closes, card title updated; afterEach DELETE), `task-delete.spec.ts` (API POST, open modal, click `#modal-delete`, modal closes, card gone — no afterEach DELETE needed since modal-delete removes it)
3. Write test 8: `task-drag-cross-column.spec.ts` (API POST task in planning, navigate, `page.dragAndDrop('.kanban-col[data-status="planning"] .task-card', '.kanban-col[data-status="in_progress"] .kanban-cards')`, assert card locator in `in_progress` column; afterEach DELETE by looking up the task ID via GET and deleting it)
4. Run partial suite and fix any selector issues: `cd web && npm run e2e -- --grep "project-list|project-switch|kanban-columns|quick-create|modal|drag-cross"`

## Must-Haves

- [ ] All 8 spec files exist in `web/e2e/`
- [ ] Every test navigates to `/workspace?project=workspace` — no test relies on UI project-click
- [ ] Every test that creates a task deletes it in `afterEach` via `request` fixture
- [ ] No test uses `page.waitForTimeout()` — only `waitForSelector` / `expect(locator).toBeVisible()`
- [ ] Tests 1–8 all pass green when run against the server at `:7690`

## Verification

- `cd web && npm run e2e -- --grep "project-list|project-switch|kanban-columns|quick-create|modal|drag-cross" --reporter=list` — all 8 tests pass

## Observability Impact

- Signals added/changed: Playwright HTML report captures network requests during each test — if a DELETE cleanup fails (e.g. wrong task ID), it appears as an afterEach error in the report
- How a future agent inspects this: `npm run e2e -- --grep "drag" --reporter=list` to isolate drag tests; `test-results/` has screenshots + traces for any failure
- Failure state exposed: drag test failure will include screenshot showing card position pre/post-drop; modal tests show overlay visibility state

## Inputs

- `web/playwright.config.ts` — produced by T01; must exist before any spec file can run
- S01-RESEARCH.md — DOM IDs (`#task-title-input`, `#modal-overlay`, `#modal-title`, `#modal-save`, `#modal-delete`, `.kanban-col[data-status]`, `.task-card`), API routes for request fixture, constraint notes (create-form visibility, drag selector specifics)
- `web/index.html` lines 652–820 — actual HTML structure to confirm selectors

## Expected Output

- `web/e2e/project-list.spec.ts` — test 1
- `web/e2e/project-switch.spec.ts` — test 2
- `web/e2e/kanban-columns.spec.ts` — test 3
- `web/e2e/task-quick-create.spec.ts` — test 4
- `web/e2e/task-modal-open.spec.ts` — test 5
- `web/e2e/task-modal-edit.spec.ts` — test 6
- `web/e2e/task-delete.spec.ts` — test 7
- `web/e2e/task-drag-cross-column.spec.ts` — test 8
- All 8 tests pass when run in isolation and together
