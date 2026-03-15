# S01 — Research: Playwright E2E Test Suite

**Date:** 2026-03-14

## Summary

S01 creates the Playwright E2E test suite that runs against the current vanilla JS app at `:7690`. This is the migration safety net — 15+ tests that prove behavioral parity before and after the Preact rewrite. The app is running, Playwright v1.58.2 is installed with Chromium browsers, and the API surface is fully mapped.

The current terminal toggle is button-only; R013/R014 have been updated to match (see D046). Tests cover what actually exists.

Auth is a non-issue: the server auto-provisions `dev@local` when the `Tailscale-User-Login` header is absent, so Playwright running locally hits the API without any auth setup.

## Recommendation

Create `web/package.json` (minimal — S02 will expand it), `web/playwright.config.ts`, and `web/e2e/` with 15+ test files. Install `@playwright/test@1.58.2` as a devDependency — even though it's available globally via gsd-pi, the local install makes `npm run e2e` reproducible. Playwright handles TypeScript natively, so no separate tsconfig is needed for S01.

Use the `request` fixture for API-level setup/teardown (create tasks, delete them after each test) to keep tests isolated. Use `reuseExistingServer: !process.env.CI` in the webServer config so local runs reuse the already-running server.

## Don't Hand-Roll

| Problem | Existing Solution | Why Use It |
|---------|------------------|------------|
| HTML5 drag event simulation | `page.dragAndDrop(source, target)` | Playwright's native drag support; fires `dragstart`, `dragover`, `drop` via mouse event simulation |
| API setup/teardown | `request` fixture in `test.beforeEach`/`test.afterEach` | Clean isolation without UI overhead for data setup |
| Two-tab SSE test | `browser.newContext()` | Each context gets its own SSE connection; no browser state bleed |
| Waiting for async updates | `page.waitForSelector()` / `expect(locator).toBeVisible()` | Auto-retry, no flaky `sleep()` calls |

## Existing Code and Patterns

- `web/index.html` — 2150-line monolith; key DOM IDs for selectors: `#project-list`, `.project-item.active`, `#board-project-title`, `.kanban-col[data-status]`, `.kanban-cards`, `.task-card[data-id]`, `#modal-overlay`, `#modal-title`, `#modal-save`, `#modal-delete`, `#task-title-input`, `#task-status-select`, `#task-create-form`, `#archive-toggle`, `#session-name-input`, `#session-list`, `#gsd-panel`, `#tab-board`, `#tab-gsd`, `#terminal-area`, `#terminal-toggle`
- `internal/server/server.go` — full API surface documented below; all routes available for `request` fixture setup/teardown
- `internal/auth/middleware.go` — `Tailscale-User-Login` header absent → `login = "dev@local"` auto-provisioned; no test auth setup needed
- Server running at `:7690` — verified live with `curl`; project list returns 60+ repos

## API Surface (for test setup/teardown via `request` fixture)

```
GET  /workspace/api/projects                          # list projects
GET  /workspace/api/projects/{name}/tasks             # list tasks (add ?include_archived=true)
POST /workspace/api/projects/{name}/tasks             # create task {title, status}
PUT  /workspace/api/projects/{name}/tasks/{id}        # update task
DELETE /workspace/api/projects/{name}/tasks/{id}      # delete task (204)
PATCH /workspace/api/projects/{name}/tasks/{id}/position  # reorder {before_id, after_id}
PATCH /workspace/api/projects/{name}/tasks/{id}/status    # move column {status}
GET  /workspace/api/projects/{name}/labels
POST /workspace/api/projects/{name}/labels            # {name, color}
DELETE /workspace/api/projects/{name}/labels/{id}
GET  /workspace/api/projects/{name}/sessions
POST /workspace/api/projects/{name}/sessions          # {name, cwd?}
DELETE /workspace/api/projects/{name}/sessions/{session}
GET  /workspace/api/users
GET  /workspace/api/projects/{name}/gsd/files
GET  /workspace/api/projects/{name}/gsd/structure
```

All routes return JSON. DELETE returns 204 No Content. POST returns 201 Created.

## Constraints

- **App URL is `/workspace`, not `/`** — `baseURL: 'http://localhost:7690'`, tests navigate to `/workspace` or `/workspace?project=name`; never use `/` alone
- **Project param drives state** — URL `?project=workspace` auto-activates a project on load; use this for test isolation (no need to click a project in every test)
- **Task create form is hidden until project selected** — `#task-create-form` has `display:none` initially; it becomes visible after `switchProject()` runs. Either navigate with `?project=` param or click a project first
- **Archive button only on done+non-archived cards** — to test archive, create task with `status: 'done'` via API
- **Child count badge only when `child_count > 0`** — set up parent/child via API (POST child + PUT with `parent_id`)
- **SSE events arrive within ~100ms** in local tests — but use `waitForSelector` not `sleep` for reliability
- **Playwright TypeScript** — `@playwright/test` transforms `.ts` natively; no separate `tsc` step needed for tests
- **`reuseExistingServer: !process.env.CI`** — locally reuses running server; in CI, starts fresh (command: `go run . -port 7690`, cwd: `../`)
- **`"workspace"` project** — the canonical test project; always exists because the project root `~/IdeaProjects/workspace` is the app's own directory

## Tilde/Mode-Badge Gap (R013 vs actual) — Resolved

R013 previously claimed tilde-key toggle, CMD/TERM mode badge, double-ESC, and focus-trap div were validated in M002/S02. None of these exist in `web/index.html`. R013 and R014 have been updated to reflect the actual implementation (button-only toggle); D046 supersedes D027–D029. Terminal toggle tests cover the button only.

## Test Coverage Plan (15 tests)

| # | File | What it tests | DOM signals |
|---|------|--------------|-------------|
| 1 | `project-list.spec.ts` | Projects load and render | `.project-item` count > 0; "workspace" visible |
| 2 | `project-switch.spec.ts` | Click project → board activates | URL `?project=workspace`; `#board-project-title`; columns visible |
| 3 | `kanban-columns.spec.ts` | 4 columns render with correct labels | `.kanban-col[data-status]` × 4; headers "Planning", "In Progress", "Testing", "Done" |
| 4 | `task-quick-create.spec.ts` | Quick-create form → card appears | Fill `#task-title-input`; submit; `.task-card` appears in planning col |
| 5 | `task-modal-open.spec.ts` | Card click opens modal | `.task-card` click → `#modal-overlay` visible; `#modal-title` value matches |
| 6 | `task-modal-edit.spec.ts` | Edit title + description, save | PUT request fires; card title updates; modal closes |
| 7 | `task-delete.spec.ts` | Delete from modal | `#modal-delete` click; `#modal-overlay` hidden; card gone |
| 8 | `task-drag-cross-column.spec.ts` | Drag card to different column | `dragAndDrop()` planning→in_progress; card in target col |
| 9 | `task-drag-reorder.spec.ts` | Within-column drag reorder | Two cards; drag bottom above top; order persists |
| 10 | `archive-toggle.spec.ts` | Archive + Show Archived toggle | Archive button; card disappears; toggle shows `.archived-card` |
| 11 | `subtask-badge.spec.ts` | Child count badge visible | API: create parent + child; `.child-count-badge` "▸ 1 subtask" |
| 12 | `label-create.spec.ts` | Create label in modal, assign | New label form; chip toggles; save; chip on card |
| 13 | `session-create-delete.spec.ts` | Session CRUD | Create session in form; appears in `#session-list`; delete; gone |
| 14 | `gsd-tab.spec.ts` | GSD tab switch | `#tab-gsd` click → `#gsd-panel` visible; `#tab-board` restores board |
| 15 | `sse-propagation.spec.ts` | SSE event appears in second tab | Two contexts same project; POST task in context A; card visible in context B without reload |
| 16 | `terminal-toggle.spec.ts` | Terminal collapse/expand via button | `#terminal-toggle` click; `#terminal-area.collapsed`; click again → `expanded` |

## Common Pitfalls

- **Drag reliability** — `page.dragAndDrop()` uses Playwright's mouse simulation, which works for HTML5 drag in Chromium. However, the drag handler reads `e.dataTransfer.getData('text/plain')` and the `dragId` global variable — Playwright's dragAndDrop sets dataTransfer correctly for Chromium. If flaky, fall back to `page.evaluate()` to directly fire events, or use the PATCH API directly to verify the status change independently of drag UI.
- **`#task-create-form` visibility** — always navigate with `?project=workspace` param or wait for `#task-create-form[style*="flex"]` to appear before trying to fill it
- **SSE timing race** — SSE delivery is fast locally (~50ms), but `expect(page2.locator('.task-card')).toBeVisible()` with auto-retry handles it cleanly; avoid fixed waits
- **Task cleanup** — always `DELETE` created tasks in `afterEach` via the `request` fixture; leftover tasks accumulate across test runs and can cause false positives/negatives in ordering tests
- **Column count display** — `renderBoard()` updates `.col-count` synchronously after `loadTasks()` resolves; wait for `page.waitForFunction` if you need the count in an assertion
- **Modal listener dedup** — D024: textarea cloned on each `openModal()` call; tests that open modal twice on same task are safe, but don't rely on stale references

## Open Risks

- **Drag-drop test reliability across OS/browser** — HTML5 native drag is a known Playwright pain point; may need `--project chromium` only and explicit `waitFor` after drop before asserting status
- **SSE reconnect in tests** — if the test navigates away and back, SSE reconnects; the 2-second reconnect delay (D021) is long for tests — may need `page.waitForTimeout(2100)` in reconnect scenarios (or just avoid navigation in SSE tests)
- **`workspace` project may have pre-existing tasks** — tests that count tasks or assert ordering must either clean up before running or use unique title queries; design tests to be additive (create → assert → delete) not to rely on a clean slate
- **CI environment** — CI needs `go build` to happen before tests; the `webServer` `command` should be `./workspace-manager` (pre-built), not `go run .`, to avoid the compilation delay in CI

## Skills Discovered

| Technology | Skill | Status |
|------------|-------|--------|
| Playwright | (none needed — well-understood, docs fetched) | installed (global via gsd-pi) |

## Sources

- Playwright webServer config: `reuseExistingServer`, `baseURL` patterns (source: Context7 /microsoft/playwright)
- App DOM structure: `web/index.html` lines 652–820 (HTML), 826–2150 (JS)
- API routes: `internal/server/server.go` lines 61–94
- Auth bypass: `internal/auth/middleware.go` line 27 (`login = "dev@local"`)
- Decisions affecting tests: D022 (drag stopPropagation), D027–D029 (terminal mode — not implemented in current source), D042 (Playwright rationale)
