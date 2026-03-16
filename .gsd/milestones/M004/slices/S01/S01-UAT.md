# S01: WebSocket Proxy + Comments + Workflow Backend — UAT

**Milestone:** M004
**Written:** 2026-03-15

## UAT Type

- UAT mode: artifact-driven (Go tests + E2E Playwright)
- Why this mode is sufficient: The WS lifecycle, goroutine cleanup, workflow advances, comment persistence, and REST endpoints are all contract-verifiable via Go tests with a fake-gsd binary. No human interaction is required for S01 — the chat panel frontend (which would make this human-testable) belongs to S02.

## Preconditions

- Working directory: `/home/elendal/IdeaProjects/workspace/.gsd/worktrees/M004`
- Go toolchain available (`go version` exits 0)
- Node.js + npm available (`npm --version` exits 0)
- No other process holding port 7691
- Production server may hold port 7690 — E2E uses 7691 to avoid collision

## Smoke Test

```bash
go test ./... && npm --prefix web run e2e
```

Both commands must exit 0. If either fails, S01 is not ready.

## Test Cases

### 1. DB layer — comment CRUD and isolation

```bash
go test ./internal/db/... -run "Comment" -v
```

**Expected:**
- `TestCreateComment` PASS — all fields (task_id, author, role, body, comment_type, created_at) round-trip correctly
- `TestListComments` PASS — 3 inserted comments returned in ASC created_at order; task_id preserved
- `TestListComments_Empty` PASS — returns `[]Comment{}` (non-nil empty slice), not nil
- `TestListComments_TaskIsolation` PASS — comments for task A not visible in task B's list

### 2. WebSocket proxy — connect, stream, goroutine cleanup

```bash
go test ./internal/server/... -run TestProjectTaskAgentWS_ConnectAndStream -v
```

**Expected:**
- PASS in < 5s
- Log output shows: `subprocess started pid=...`, `WS client connected connID=...`, `WS client disconnected connID=...`, `session goroutine exiting (sawAgentEnd=true)`
- NumGoroutine before == NumGoroutine after ±2 (no goroutine leak)
- WS client received: `{"type":"agent_start"}`, `{"type":"message_end",...}`, `{"type":"agent_end"}`

### 3. Workflow auto-advance — agent_start → in_progress

```bash
go test ./internal/server/... -run TestProjectTaskAgentWS_AgentStartAdvance -v
```

**Expected:**
- Task status is `in_progress` after agent_start event fires
- Task was `planning` before the session started

### 4. Workflow auto-advance — agent_end → testing

```bash
go test ./internal/server/... -run TestProjectTaskAgentWS_AutoAdvance -v
```

**Expected:**
- Task status is `testing` after agent_end event fires
- Task was `in_progress` at start of test (hardcoded — not nextStatus())

### 5. Comment persistence — message_end stores agent comment

```bash
go test ./internal/server/... -run TestProjectTaskAgentWS_CommentPersisted -v
```

**Expected:**
- After session ends, `db.ListComments(taskID)` returns at least 1 comment
- Comment has `comment_type = "agent"`
- Comment body contains the agent message text from the fake-gsd script

### 6. Multi-client fan-out — both WS connections receive all events

```bash
go test ./internal/server/... -run TestProjectTaskAgentWS_MultiClient -v
```

**Expected:**
- Both WS clients receive `agent_start` and `agent_end` events
- Only one gsd subprocess is spawned (LoadOrStore wins; second connect joins session)

### 7. Comments REST — list and create

```bash
go test ./internal/server/... -run TestProjectTaskComments -v
```

**Expected:**
- `TestProjectTaskComments_ListEmpty` PASS — GET returns `[]` (200, not 404 or 500)
- `TestProjectTaskComments_CreateAndList` PASS — POST 201 with created comment body; subsequent GET returns the comment
- `TestProjectTaskComments_Create400` PASS — POST with missing body field returns 400
- `TestProjectTaskComments_TaskNotFound` PASS — GET on nonexistent task returns 404 with JSON `{"error":"..."}`

### 8. Full Go suite — no regressions

```bash
go test ./...
```

**Expected:**
- All packages exit 0: `workspace-manager/internal/auth`, `internal/db`, `internal/kanban`, `internal/manager`, `internal/projects`, `internal/server`, `internal/sse`
- No compilation errors in root package (`workspace-manager`)

### 9. E2E regression — all 16 Playwright tests green

```bash
npm --prefix web run e2e
```

**Expected:**
- `16 passed` — all 16 tests in the suite pass
- Server starts on port 7691 (log: `Listening on :7691`)
- Vite build completes before server starts (no 404 on `/workspace` assets)
- `sse-propagation.spec.ts` uses Playwright `baseURL` fixture (not hardcoded :7690)
- `label-create.spec.ts` clicks the visible button wrapper (not the hidden checkbox)

## Edge Cases

### Missing task — comments 404

```bash
curl -s -o /dev/null -w "%{http_code}" http://localhost:7691/workspace/api/projects/workspace/tasks/9999/comments
```

**Expected:** `404` (not 200 or 500)

```bash
curl -s http://localhost:7691/workspace/api/projects/workspace/tasks/9999/comments
```

**Expected:** JSON body `{"error":"..."}` — not empty body

### SPA routing — /workspace and /workspace/ both serve index.html (no redirect)

```bash
curl -s -o /dev/null -w "%{http_code}" http://localhost:7691/workspace
curl -s -o /dev/null -w "%{http_code}" http://localhost:7691/workspace/
```

**Expected:** both `200` — not `301`. The `?project=` query param must survive — a 301 redirect strips it.

### Schema idempotency — task_comments migration replay-safe

```bash
go test ./internal/db/... -run TestSchemaIdempotent -v
```

**Expected:** PASS — applies schema twice on same DB without error

### DB table presence

After any `go test ./internal/db/...` or server startup:

```bash
sqlite3 /tmp/test.db ".tables"
```

**Expected:** output includes `task_comments` (alongside `users`, `projects`, `tasks`, `task_labels`, `sessions`)

## Failure Signals

- `go test ./internal/db/... -run "Comment"` fails → comments DB layer broken; check `internal/db/comments.go`
- `go test ./internal/server/... -run TestProjectTaskAgentWS` fails → WS handler or session goroutine broken; check `internal/server/server.go` agentSession/runSessionGoroutine
- NumGoroutine assertion fails → goroutine leak; check defer chains in handleProjectTaskAgentWS and runSessionGoroutine
- `npm --prefix web run e2e` fails → either Go build broken, port collision on 7691, or Vite build failed; check playwright.config.ts webServer command
- GET /comments returns 500 → DB migration didn't run or CreateComment/ListComments bug
- GET /comments returns 404 on valid task → project not found path; check project name in URL
- `/workspace` returns 404 → go:embed or SPA serving broken in main.go; check variadic staticFS wiring

## Requirements Proved By This UAT

- **R027** — WS endpoint live, bidirectional proxy proven by 5 WS tests (connect+stream, advances, comment persistence, multi-client)
- **R028** — task_comments table present; CreateComment called on message_end; ListComments verified by REST test
- **R032** — agent_start → in_progress (test 3), agent_end → testing (test 4), both confirmed independent of prior status
- **R035** — POST /comments creates user-authored comment; returns 201 with full Comment body

## Not Proven By This UAT

- **R030** (Interactive Prompt Widgets) — D065 60s timeout path not exercised in tests; extension_ui_response forwarding not tested end-to-end; deferred to S03
- **Real gsd binary compatibility** — all WS tests use fake-gsd shell scripts; actual gsd RPC protocol and event format not verified against a live binary
- **Multi-tab SSE fan-out behavior** — SSE agent_started/agent_done still fire but no test verifies multiple SSE subscriber delivery simultaneously with WS session
- **WS reconnect after server bounce** — operational scenario not covered by current test suite

## Notes for Tester

- Port 7691 is the E2E port. The production server runs on 7690. Do not confuse the two.
- `npm --prefix web run e2e` builds the Vite frontend first (takes 5-10s), then starts Go on :7691, then runs the Playwright tests. This is expected.
- The 5 WS tests use a fake-gsd shell script (`wsGSD` const in server_test.go). The script emits a sequence of JSON lines that simulate a real gsd session.
- If `TestProjectTaskAgentWS_ConnectAndStream` is flaky, it's usually a timing issue with the fake-gsd script. Check NumGoroutine tolerance (±2).
- `go test ./internal/db/... -run TestComment` does NOT work — Go regexp requires the filter to match a substring of the function name, and "TestComment" does not match "TestCreateComment" or "TestListComments". Use `-run "Comment"` instead.
