# S01: Playwright E2E Test Suite — UAT

**Milestone:** M003
**Written:** 2026-03-14

## UAT Type

- UAT mode: artifact-driven
- Why this mode is sufficient: This slice produces an automated test suite that is its own verification artifact. The E2E tests run against the real Go server and assert real DOM and API behavior — a human running `npm run e2e` and seeing 16/16 green is the complete UAT. No additional manual verification is needed because the tests themselves are the behavioral specification.

## Preconditions

1. Go server running at `:7690` (or Playwright webServer config will start it automatically via `go run . -port 7690` from the project root)
2. `cd web && npm install` has been run (node_modules present, @playwright/test@1.58.2 installed)
3. Chromium browser downloaded: `cd web && npx playwright install chromium`
4. "workspace" project exists in the DB (it's a real git repo at `~/IdeaProjects/workspace` — always discovered)
5. No stale test data from a previous interrupted run (afterEach cleanup handles normal teardown; only matters if a run was killed mid-test)

## Smoke Test

```
cd web && npm run e2e -- --reporter=list
```

Expected: `16 passed (N.Ns)` — 16 green lines, exit code 0. If this passes, the slice is working.

## Test Cases

### 1. Full suite passes — exit 0

1. Ensure Go server is running at `:7690` (or let Playwright start it)
2. Run: `cd web && npm run e2e`
3. **Expected:** Exit code 0. Reporter shows `16 passed`. No failures, no skipped tests. `web/playwright-report/index.html` is generated and shows 16/16 green.

### 2. Project list renders

1. Run: `cd web && npm run e2e -- --grep "project-list" --reporter=list`
2. **Expected:** ✓ `project list renders with at least one project including "workspace"` — the `.project-item` selector finds at least one element with text "workspace" on the sidebar.

### 3. Project switch activates 4-column board

1. Run: `cd web && npm run e2e -- --grep "project-switch" --reporter=list`
2. **Expected:** ✓ Navigating to `?project=workspace` shows board title containing "workspace" and exactly 4 `.kanban-col[data-status]` columns.

### 4. 4 kanban columns have correct status labels

1. Run: `cd web && npm run e2e -- --grep "kanban-columns" --reporter=list`
2. **Expected:** ✓ Columns headed "Planning", "In Progress", "Testing", "Done" are all visible.

### 5. Quick-create form creates a task card

1. Run: `cd web && npm run e2e -- --grep "quick-create" --reporter=list`
2. **Expected:** ✓ Filling `#task-create-input` with a unique title and pressing Enter creates a `.task-card` in the planning column. Task is deleted via API in afterEach — no residue.

### 6. Card click opens modal with correct title

1. Run: `cd web && npm run e2e -- --grep "modal-open" --reporter=list`
2. **Expected:** ✓ After creating task via API and navigating, clicking `.task-card[data-id="N"]` opens `#modal-overlay` and `#task-title-input` contains the task's title. Task deleted in afterEach.

### 7. Modal title edit + save updates card

1. Run: `cd web && npm run e2e -- --grep "modal-edit" --reporter=list`
2. **Expected:** ✓ Clearing `#task-title-input`, typing a new title, clicking `#modal-save` closes the modal and the card in the planning column shows the updated title. Task deleted in afterEach.

### 8. Modal delete removes the card

1. Run: `cd web && npm run e2e -- --grep "task-delete" --reporter=list`
2. **Expected:** ✓ Clicking `#modal-delete` confirms deletion; card is no longer in the DOM. No afterEach API delete needed (card already gone). No orphaned task data.

### 9. Cross-column drag changes task status

1. Run: `cd web && npm run e2e -- --grep "drag-cross" --reporter=list`
2. **Expected:** ✓ `dispatchEvent('dragstart')` on a planning task card, then `dispatchEvent('drop')` on the in_progress column header triggers a PATCH `/tasks/{id}/status` that returns 2xx. Card is visible in `.kanban-col[data-status="in_progress"]` after reload-free re-render. Task deleted in afterEach.

### 10. Within-column drag reorders card above target

1. Run: `cd web && npm run e2e -- --grep "drag-reorder" --reporter=list`
2. **Expected:** ✓ Two tasks created via API (task1 lower position, task2 higher). After dragstart on task2 + drop on task1, `waitForFunction` confirms task2 appears before task1 in the planning column's `.task-card` list. Both tasks deleted in afterEach.

### 11. Archive button hides done card; archive toggle reveals it

1. Run: `cd web && npm run e2e -- --grep "archive" --reporter=list`
2. **Expected:** ✓ Task created with `status:'done'` via API. `.task-archive-btn` click triggers PUT with `archived:true`; card count drops to 0 in done column. Clicking `#archive-toggle` reveals card with `.archived-card` CSS class. Task deleted in afterEach.

### 12. Child-count badge shows ▸ 1 after parent_id link

1. Run: `cd web && npm run e2e -- --grep "subtask-badge" --reporter=list`
2. **Expected:** ✓ POST parent + POST child + PUT child `{parent_id: parentId}` via API. Navigate to board. Parent card's `.child-count-badge` contains text "▸ 1". Child deleted before parent in afterEach.

### 13. Label create in modal + chip renders on card

1. Run: `cd web && npm run e2e -- --grep "label-create" --reporter=list`
2. **Expected:** ✓ POST task → navigate → click card body → fill `#new-label-name` → click "Add Label" (waits for POST /labels 201) → check newly created label's checkbox → click `#modal-save` → card shows `.label-chip` with the label's name. Task and label deleted in afterEach.

### 14. Session create via form + delete button removes it

1. Run: `cd web && npm run e2e -- --grep "session" --reporter=list`
2. **Expected:** ✓ Fill `#session-name-input`, press Enter; `.session-name-label` appears in `#session-list`. Click `.session-del-btn`; wait for DELETE 204; label gone from DOM. Best-effort afterEach cleanup with `.catch(() => {})`.

### 15. GSD tab / board tab visibility toggle

1. Run: `cd web && npm run e2e -- --grep "gsd-tab" --reporter=list`
2. **Expected:** ✓ Initially `#project-list` visible, `#gsd-panel` hidden. Click GSD tab → `#gsd-panel` visible, `#project-list` hidden. Click board tab → state reverses.

### 16. SSE propagation to a second browser context

1. Run: `cd web && npm run e2e -- --grep "sse" --reporter=list`
2. **Expected:** ✓ Context A and context B both navigate to `?project=workspace`. Task created via API `request` fixture. `page2.locator('.task-card', {hasText: TITLE}).toBeVisible({timeout:10000})` passes without page reload — SSE `task_created` event delivers the update. Task deleted in afterEach. Both contexts closed after test.

### 17. Terminal toggle cycles expanded/collapsed CSS class

1. Run: `cd web && npm run e2e -- --grep "terminal" --reporter=list`
2. **Expected:** ✓ `#terminal-area` starts with class `expanded`. Click `#terminal-toggle` → class becomes `collapsed`. Click again → class returns to `expanded`. No DOM errors, no navigation.

## Edge Cases

### Isolated test — any single spec

1. Run: `cd web && npm run e2e -- --grep "<test-name>" --reporter=list`
2. **Expected:** That single test passes; Playwright does not start the webServer if the existing server is at `:7690` (`reuseExistingServer: !process.env.CI`).

### CI mode — fresh server start

1. Set `CI=true` in environment; run `npm run e2e`
2. **Expected:** Playwright starts `go run . -port 7690` from `../` before tests; server is available when tests begin; all 16 pass.

### afterEach cleanup verification

1. Run the full suite: `cd web && npm run e2e`
2. After suite completes, run: `curl -s http://localhost:7690/workspace/api/projects/workspace/tasks | python3 -m json.tool | grep -c '"title"'`
3. **Expected:** Count matches whatever was in the DB before the run — test-created tasks (titles like `test-*`) should not appear; afterEach DELETE calls cleaned them up.

### No server running (webServer auto-start)

1. Stop the Go server at `:7690` if running
2. Run: `cd web && npm run e2e`
3. **Expected:** Playwright's `webServer` config starts `go run . -port 7690` automatically; all 16 tests pass; server is stopped after the suite completes.

## Failure Signals

- `npm run e2e` exits non-zero: test failure — check `web/playwright-report/index.html` for which test and the screenshot/trace
- `Error: Configuration...` in `npx playwright test --list` output: config parse error in `playwright.config.ts` — likely TypeScript syntax issue
- afterEach errors in the HTML report (e.g., "DELETE failed"): test data leakage — a task was created but cleanup failed; check if the task was already deleted by the test or if the API returned an error
- `toBeVisible` timeout on SSE test: SSE not delivering events — check server console for `/workspace/api/projects/workspace/events` connection errors; verify EventSource connects on page load
- Drag tests timeout on `waitForResponse` or `waitForFunction`: dispatchEvent not triggering the handler — verify the selector matches an actual `.task-card[data-id="N"]` element in the current DOM
- `web/test-results/` empty: suite exited before recording traces — usually indicates config error or server not reachable at `:7690`

## Requirements Proved By This UAT

- R024 — `npm run e2e` exits 0, 16/16 tests pass against the vanilla JS app, covering all critical paths specified in R024: project list render, project switching, session CRUD, kanban board render, card open/edit/save, quick-create, cross-column drag, SSE update propagation, archive toggle, subtask count badge

## Not Proven By This UAT

- R022, R023, R025, R026 — these are Vite/TypeScript/build-pipeline requirements owned by S02–S05
- R001–R017 — previously validated in M001/M002; the E2E suite exercises them indirectly but R024 is the primary target here
- WebKit and Firefox browser compatibility — Chromium only per D042 rationale
- Load/performance characteristics of SSE fan-out beyond 2 contexts
- Terminal maximize overlay behavior (R014) — not included in test 16 by design; maximize requires specific viewport assertions that belong in S04 UAT after the Preact terminal component is built

## Notes for Tester

- All test names are visible via `npm run e2e -- --reporter=list`; the list output serves as a living spec index
- The `reuseExistingServer: !process.env.CI` means local runs reuse whatever is on `:7690` — if the server is running a stale build, tests may behave unexpectedly; restart the server if you get unexpected failures
- Test 15 (SSE) has a 10-second `toBeVisible` timeout — it typically resolves in < 1 second; a timeout here means SSE is broken, not the test
- If the full suite is slow (> 30s), something is blocking — likely a `waitForResponse` that never resolved because a drag event didn't fire; check test-results/ for the trace of the hung test
- Tests are order-independent — each creates and destroys its own data; running them in any order or subset should produce the same result
