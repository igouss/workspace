---
id: T03
parent: S01
milestone: M004
provides:
  - GET /workspace/api/projects/{name}/tasks/{id}/comments REST endpoint
  - POST /workspace/api/projects/{name}/tasks/{id}/comments REST endpoint
  - SPA static asset serving from Go (go:embed web/dist) — required for E2E
  - Playwright config updated to port 7691 (avoids collision with production systemd service on 7690)
key_files:
  - internal/server/server.go
  - internal/server/server_test.go
  - main.go
  - web/playwright.config.ts
  - web/e2e/sse-propagation.spec.ts
  - web/e2e/label-create.spec.ts
key_decisions:
  - Use variadic `staticFS ...fs.FS` in server.New() so tests pass nil and production passes the embedded dist FS
  - E2E runs on port 7691 to avoid collision with production workspace-manager.service (systemd) on 7690
  - Playwright webServer command includes `npm --prefix web run build &&` prefix so web/dist is fresh at test time (dist is gitignored)
  - sse-propagation.spec.ts used hardcoded BASE_URL=7690; fixed to use `baseURL` fixture from Playwright config
  - label-create.spec.ts expected toBeVisible() on a visually-hidden checkbox (opacity:0, width:0); fixed to click the visible button wrapper instead
patterns_established:
  - handleWorkspace serves index.html for /workspace and /workspace/ without redirect — avoids 301 caching issues dropping query params
  - handleWorkspace SPA fallback: open exact file from FS; if err, serve index.html
  - Go embed pattern: //go:embed web/dist → fs.Sub(webDist, "web/dist") → server.New(..., distFS)
observability_surfaces:
  - GET /workspace/api/projects/{name}/tasks/{id}/comments — inspect persisted comment history
  - log.Printf "handleProjectTaskCommentsList: ListComments %d: %v" on DB error
  - log.Printf "handleProjectTaskCommentsCreate: CreateComment %d: %v" on DB error
  - curl -s http://localhost:7691/workspace/api/projects/workspace/tasks/9999/comments → HTTP 404 {"error":"..."}
duration: ~90min
verification_result: passed
completed_at: 2026-03-15
blocker_discovered: false
---

# T03: Comments REST endpoints + route wiring + regression

**Wired GET/POST /comments REST endpoints, restored SPA static serving via go:embed, fixed Playwright port collision and two E2E test bugs — all 4 comment tests + 16 E2E tests pass.**

## What Happened

The comment REST handlers and route registrations were already present in `server.go` from a prior partial implementation (the file had both `handleProjectTaskCommentsList` and `handleProjectTaskCommentsCreate` with correct 404/400/201 semantics, and both routes registered in `New()`). The `TestProjectTaskComments_*` tests were also present and passing.

The regression gate (E2E) exposed three issues:

**1. Port collision with production systemd service.** `workspace-manager.service` runs permanently on :7690. Playwright's `webServer` tried to start Go on :7690 too, failed immediately with "bind: address already in use". Fixed by moving E2E to port 7691 in `playwright.config.ts`. The `reuseExistingServer` path also failed because Playwright's `isURLAvailable` returns false for HTTP 404 (`status >= 200 && status < 404`), and the production server returns 404 for `/workspace`.

**2. SPA not served from Go.** M004 dropped the `go:embed` + static serving that M003 had. `handleWorkspace` returned 404 for all `/workspace` paths. E2E tests navigate to `/workspace?project=workspace` and expect a rendered Preact SPA. Fixed by re-adding `//go:embed web/dist` to `main.go`, `fs.Sub(webDist, "web/dist")` to get the root-relative FS, and passing it to `server.New()` as a variadic arg (nil in tests → 404, non-nil in production → serve SPA). `handleWorkspace` now serves `index.html` directly for both `/workspace` and `/workspace/` (no redirect — avoids 301 caching stripping the `?project=` query param).

**3. Two E2E test bugs (pre-existing).**
- `sse-propagation.spec.ts` hardcoded `BASE_URL = 'http://localhost:7690'` — it always ran against production, not the webServer. Fixed to use Playwright's `baseURL` fixture.
- `label-create.spec.ts` called `toBeVisible()` on a visually-hidden checkbox (opacity:0, width:0, height:0). The LabelManager renders a hidden `<input type="checkbox">` inside a styled button for E2E-testability, but Playwright's visibility check rejects 0-sized elements. Fixed to click the visible `<button>` wrapper that contains the hidden input.

## Verification

```
go test ./internal/server/... -run TestProjectTaskComments -v
# PASS: TestProjectTaskComments_ListEmpty
# PASS: TestProjectTaskComments_CreateAndList
# PASS: TestProjectTaskComments_Create400
# PASS: TestProjectTaskComments_TaskNotFound

go test ./...
# all packages: ok

npm --prefix web run e2e
# 16 passed (8.3s)
```

### Slice-level verification checklist
- ✅ `go test ./internal/db/... -run TestComment -v` — T01 done (4 comment DB tests pass)
- ✅ `go test ./internal/server/... -run TestProjectTaskAgent -v` — T02 done (5 WS tests pass)
- ✅ `go test ./internal/server/... -run TestProjectTaskComments -v` — T03 done (4 REST tests pass)
- ✅ `go test ./...` — full suite green
- ✅ `npm --prefix web run e2e` — all 16 Playwright tests green

## Diagnostics

- `GET /workspace/api/projects/{name}/tasks/{id}/comments` → inspect comment history after agent session
- `POST /workspace/api/projects/{name}/tasks/{id}/comments` with `{"body":"...","comment_type":"user"}` + `Tailscale-User-Login` header → create user comment
- Missing task returns 404: `curl http://localhost:7691/workspace/api/projects/workspace/tasks/9999/comments`
- Logs: `handleProjectTaskCommentsList: ListComments <id>: <err>` / `handleProjectTaskCommentsCreate: CreateComment <id>: <err>`
- E2E server starts on :7691 (not :7690 which is held by systemd); `npm --prefix web run e2e` runs `npm --prefix web run build && go run . -port 7691`

## Deviations

1. **SPA serving re-added** — T03 plan didn't mention restoring `go:embed`/static serving, but E2E required it. The M004 branch had dropped this from M003. Added variadic `staticFS ...fs.FS` to `server.New()` so tests remain unaffected.
2. **Playwright port changed to 7691** — plan assumed port 7690, but production systemd service permanently holds :7690 in this environment.
3. **Two E2E test fixes** — `sse-propagation.spec.ts` hardcoded :7690, `label-create.spec.ts` used `toBeVisible()` on a 0-size hidden checkbox. Both were pre-existing bugs exposed by the port change.
4. **webServer command includes Vite build** — `web/dist` is gitignored so it must be built at E2E time. Added `npm --prefix web run build &&` prefix to the webServer command.

## Known Issues

None.

## Files Created/Modified

- `internal/server/server.go` — added `io/fs` import; variadic `staticFS ...fs.FS` in `New()`; `handleWorkspace` now serves SPA from embedded FS (nil-safe for tests); GET/POST comments handlers + routes already present
- `internal/server/server_test.go` — `TestProjectTaskComments_*` tests already present and passing
- `main.go` — added `embed`, `io/fs` imports; `//go:embed web/dist`; `fs.Sub`; passes `distFS` to `server.New()`
- `web/playwright.config.ts` — port 7691; webServer command includes Vite build; readiness URL → `/workspace/api/projects`
- `web/e2e/sse-propagation.spec.ts` — replaced hardcoded `BASE_URL=7690` with `baseURL` fixture
- `web/e2e/label-create.spec.ts` — replaced `toBeVisible()` + `check()` on hidden checkbox with `click()` on visible button wrapper
