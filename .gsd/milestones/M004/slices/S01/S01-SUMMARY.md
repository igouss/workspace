---
id: S01
parent: M004
milestone: M004
provides:
  - task_comments SQLite table with CreateComment / ListComments
  - Comment struct (id, task_id, author, role, body, comment_type, created_at)
  - agentSession struct + agentSessions sync.Map replacing activeAgents + POST/DELETE agent handlers
  - GET /workspace/api/projects/{name}/tasks/{id}/agent/ws — WebSocket bidirectional proxy
  - runSessionGoroutine broadcasting gsd stdout to all registered WS clients
  - agent_start event → UpdateTask status=in_progress + SSE agent_started
  - agent_end event → UpdateTask status=testing + SSE agent_done
  - message_end → db.CreateComment(comment_type="agent")
  - tool_execution_end → db.CreateComment(comment_type="tool")
  - extension_ui_request forwarded verbatim to all WS clients
  - extension_ui_response from WS client forwarded to gsd stdin
  - D065: 60s cancelled:true timer on last-client WS disconnect during pending UI request
  - GET /workspace/api/projects/{name}/tasks/{id}/comments REST endpoint
  - POST /workspace/api/projects/{name}/tasks/{id}/comments REST endpoint
  - SPA static asset serving via go:embed web/dist (variadic staticFS in server.New())
  - E2E port moved to 7691; webServer pre-builds Vite; two pre-existing E2E bugs fixed
requires: []
affects:
  - S02
  - S03
key_files:
  - internal/db/comments.go
  - internal/db/comments_test.go
  - internal/db/schema.go
  - internal/server/server.go
  - internal/server/server_test.go
  - main.go
  - web/playwright.config.ts
  - web/e2e/sse-propagation.spec.ts
  - web/e2e/label-create.spec.ts
key_decisions:
  - D067: task_comments added via migrations[] CREATE TABLE IF NOT EXISTS with already-exists guard
  - D068: old POST/DELETE agent handlers removed; 5 WS tests replace them
  - D069: agent_start hardcodes in_progress; agent_end hardcodes testing (not nextStatus())
  - D070: server.New() variadic staticFS — nil=404 in tests, non-nil=SPA in production
  - D071: E2E port 7691; webServer pre-builds Vite; resolves systemd :7690 collision
patterns_established:
  - agentSessions sync.Map keyed by int64 taskID, value *agentSession
  - connID = fmt.Sprintf("%p", conn) as stable sync.Map key per WS connection
  - sess.stdinMu serializes writes from concurrent WS clients to gsd stdin
  - LoadOrStore prevents duplicate subprocess spawn on concurrent WS connects; loser joins existing session
  - runSessionGoroutine broadcasts raw JSON line before event-type dispatch
  - clientReaderGoroutine runs inline in handler goroutine (handler IS the reader)
  - Goroutine cleanup: defer agentSessions.Delete + defer sess.cancel + defer cmd.Wait
  - RETURNING id, created_at in INSERT → scan int64 ts → time.Unix(ts, 0)
  - ListComments returns []Comment{} not nil (never nil guarantee for callers)
  - handleWorkspace serves index.html directly for /workspace and /workspace/ (no redirect — preserves ?project= param)
observability_surfaces:
  - log.Printf on subprocess start (pid), WS connect/disconnect (connID), session exit (sawAgentEnd)
  - log.Printf on DB errors in runSessionGoroutine (non-fatal, stream continues)
  - log.Printf on D065 timer fire
  - GET /comments — inspect comment history after any agent session
  - curl http://localhost:7691/workspace/api/projects/workspace/tasks/9999/comments → 404 {"error":"..."}
  - sqlite3 <db_file> ".tables" → must show task_comments
  - go test ./internal/server/... -v → shows goroutine lifecycle from log output
  - TestProjectTaskAgentWS_ConnectAndStream asserts NumGoroutine stable (±2)
drill_down_paths:
  - .gsd/milestones/M004/slices/S01/tasks/T01-SUMMARY.md
  - .gsd/milestones/M004/slices/S01/tasks/T02-SUMMARY.md
  - .gsd/milestones/M004/slices/S01/tasks/T03-SUMMARY.md
duration: ~2.5h total (T01: 15m, T02: 45m, T03: 90m)
verification_result: passed
completed_at: 2026-03-15
---

# S01: WebSocket Proxy + Comments + Workflow Backend

**Go backend delivers a WebSocket proxy per task, persists agent conversation history as SQLite comments, exposes GET/POST comments REST endpoints, and auto-advances task status on agent_start/agent_end — all 13 Go tests new/modified pass, 16/16 Playwright E2E green.**

## What Happened

Three tasks built the slice bottom-up:

**T01 — DB layer.** `task_comments` table added as a third entry in the `migrations[]` slice using `CREATE TABLE IF NOT EXISTS`, with an `already exists` guard added to the migration loop so it's safe to replay on any existing DB. The `Comment` struct follows existing patterns: `INSERT ... RETURNING id, created_at` → scan int64 timestamp → `time.Unix`. `ListComments` initializes to `[]Comment{}` (never nil). Four table-driven tests cover insert round-trip, ordered list, empty-state, and task isolation.

**T02 — WS proxy + session goroutines.** The old `activeAgents sync.Map` + POST/DELETE agent handlers were entirely replaced by `agentSessions sync.Map` + `handleProjectTaskAgentWS`. The HTTP handler upgrades the connection to WebSocket (`InsecureSkipVerify: true`), then calls `LoadOrStore` to gate subprocess spawn — only the first concurrent connect starts a new gsd process; subsequent connects join the existing session. `runSessionGoroutine` reads gsd stdout line by line, broadcasts each raw JSON line to all registered WS clients via `wsjson.Write`, then dispatches on event type: `agent_start` → `UpdateTask(in_progress)` + SSE, `agent_end` → `UpdateTask(testing)` + SSE, `message_end` → `CreateComment(type=agent)`, `tool_execution_end` → `CreateComment(type=tool)`, `extension_ui_request` → stores pending ID for D065 timer. The handler goroutine itself is the stdin reader (`clientReaderGoroutine` runs inline), blocking until the WS closes. D065 implemented: when the last client disconnects while a UI request is pending, a 60-second timer fires and writes `{type:"extension_ui_response", id:..., cancelled:true}` to gsd stdin. Five WS tests confirm connect+stream, both workflow advances, comment persistence, multi-client fan-out, and goroutine cleanup (NumGoroutine ±2 after session).

**T03 — REST endpoints + E2E regression.** The GET/POST comments handlers and route registrations were already present from a prior partial implementation. The regression gate (E2E) exposed three unrelated issues that had to be fixed first: (1) `workspace-manager.service` holds `:7690` permanently — Playwright's `webServer` was trying to bind the same port. Moved E2E to `:7691`. (2) M004 had dropped the `go:embed` + SPA serving from M003. `handleWorkspace` returned 404 for all `/workspace` paths. Restored `//go:embed all:web/dist` in `main.go`, `fs.Sub(webDist, "web/dist")`, and passed the FS as a variadic arg to `server.New()` (nil in tests → 404, real FS in production → SPA). `handleWorkspace` now serves `index.html` directly for `/workspace` and `/workspace/` to avoid a 301 that would strip the `?project=` query param. (3) Two pre-existing E2E test bugs: `sse-propagation.spec.ts` had a hardcoded `:7690` BASE_URL; `label-create.spec.ts` used `toBeVisible()` on a 0-size hidden checkbox. Both fixed.

## Verification

```
go test ./internal/db/... -run "Comment" -v      # 4 tests PASS
go test ./internal/server/... -run TestProjectTaskAgent -v  # 5 WS tests PASS
go test ./internal/server/... -run TestProjectTaskComments -v  # 4 REST tests PASS
go test ./...                                    # all packages green
npm --prefix web run e2e                         # 16/16 Playwright tests green
```

All slice-level verification commands from the plan exit 0.

## Requirements Advanced

- **R027** (Bidirectional Agent WebSocket Communication) — WS endpoint live; gsd RPC proxy bidirectional; proven by 5 WS tests
- **R028** (Task Comments Persistence) — task_comments table populated; agent messages persisted after message_end/tool_execution_end; GET/POST REST endpoints live
- **R032** (Kanban Workflow Automation) — agent_start → in_progress, agent_end → testing proven by TestProjectTaskAgentWS_AgentStartAdvance and TestProjectTaskAgentWS_AutoAdvance
- **R035** (User-Postable Task Comments) — POST /comments with comment_type="user" live and tested

## Requirements Validated

- **R027** — contract + integration verified: WS lifecycle, goroutine cleanup, event routing, multi-client fan-out all proven by Go tests
- **R028** — comment insert + list + task isolation proven; REST endpoints tested; 404 on missing task confirmed
- **R032** — both status transitions proven in isolation and combined (AutoAdvance test starts in_progress, ends testing)
- **R035** — POST /comments handler accepts body+comment_type, returns 201 with created record

## New Requirements Surfaced

None.

## Requirements Invalidated or Re-scoped

None.

## Deviations

1. **agent_start hardcodes `in_progress`; agent_end hardcodes `testing`** (D069) — plan said use `nextStatus(task.Status)`. Hardcoding avoids double-advance when both events fire in the same session; matches slice must-haves exactly.
2. **SPA serving re-added to main.go** (D070) — T03 plan didn't mention restoring `go:embed`. M004 branch had dropped it. E2E required it. Added variadic `staticFS` to `server.New()` so tests remain unaffected.
3. **E2E port 7691** (D071) — plan assumed `:7690`; production systemd service permanently holds it.
4. **Two pre-existing E2E test bugs fixed** — `sse-propagation.spec.ts` hardcoded `:7690`; `label-create.spec.ts` used `toBeVisible()` on 0-size hidden checkbox. Both were exposed by the port change and fixed.
5. **webServer command pre-builds Vite** — `web/dist` is gitignored; must be built fresh at E2E time. `npm --prefix web run build &&` prepended to the Playwright webServer command.

## Known Limitations

- **No E2E coverage for the WS endpoint** — Playwright tests don't exercise `/agent/ws`. WS behavior is covered only by Go tests using the fake-gsd binary. A future slice could add a Playwright WS test once the Chat panel frontend exists (S02).
- **extension_ui_response not integration-tested** — the D065 60s timeout path is not exercised in the current test suite (would require a slow fake-gsd). Risk retired in S03 per the proof strategy.
- **Single-session per task** — `LoadOrStore` means only one gsd process per task at a time. If a session is "stuck" (gsd hung, WS clients gone), there is no admin/abort route to clear `agentSessions`. The old DELETE handler was removed. Addressed in a future slice if needed.
- **gsd protocol unverified against real binary** — all WS tests use a fake-gsd shell script. Real gsd output format assumed from prior M002/S05 work (agent_end sentinel, message_end/tool_execution_end JSON keys).

## Follow-ups

- S02 should use `GET /comments` to seed initial chat history on panel open — pattern established and tested.
- S02 should use `POST /comments` for user messages — handler live, returns 201 with created Comment.
- S03 must verify the D065 60s cancellation path end-to-end (WS disconnect during extension_ui_request).
- If `agentSessions` ever needs clearing (hung process), add a DELETE or PATCH admin route.

## Files Created/Modified

- `internal/db/comments.go` — new: Comment struct, CreateComment, ListComments
- `internal/db/comments_test.go` — new: 4 table-driven tests
- `internal/db/schema.go` — task_comments in migrations[]; already-exists guard; doc comment updated to 6 tables
- `internal/db/db_test.go` — TestOpenCreatesSchema table count 5 → 6
- `internal/server/server.go` — agentSession struct + agentSessions sync.Map; handleProjectTaskAgentWS; runSessionGoroutine; clientReaderGoroutine; GET/POST comments handlers + routes; variadic staticFS in New(); handleWorkspace SPA serving
- `internal/server/server_test.go` — removed old POST/DELETE agent tests; added wsGSD + dialWS/readWSEvent helpers + 5 WS tests; TestProjectTaskComments_* tests; imports updated
- `main.go` — embed + io/fs imports; //go:embed all:web/dist; fs.Sub; passes distFS to server.New()
- `web/playwright.config.ts` — port 7691; webServer builds Vite + runs Go; readiness URL → /workspace/api/projects
- `web/e2e/sse-propagation.spec.ts` — replaced hardcoded BASE_URL with baseURL fixture
- `web/e2e/label-create.spec.ts` — replaced toBeVisible()+check() on hidden checkbox with click() on visible button

## Forward Intelligence

### What the next slice (S02) should know

- **WS protocol**: every gsd stdout line is broadcast as a raw JSON string over `wsjson`. The frontend receives `string` payloads (JSON-encoded lines), not structured objects — must `JSON.parse()` each message. The client sends `RpcCommand`-shaped objects.
- **Comment seeding**: `GET /comments` returns `[]Comment` sorted by `created_at ASC`. `Comment.comment_type` is `"agent"`, `"tool"`, or `"user"`. Use this to populate initial chat history.
- **WS URL pattern**: `/workspace/api/projects/{name}/tasks/{id}/agent/ws` — must include project name and numeric task ID.
- **extension_ui_request**: forwarded verbatim from gsd; not stored as a comment. Frontend must buffer the `id` and send back an `extension_ui_response` within 60s or gsd gets a `cancelled:true`.
- **SPA serving**: `handleWorkspace` now serves `web/dist` via embedded FS. If S02 adds new Vite chunks, no Go changes needed — `http.FileServer` picks them up automatically.

### What's fragile

- **Goroutine NumGoroutine assertions** — `TestProjectTaskAgentWS_ConnectAndStream` asserts NumGoroutine stable within ±2. This is sensitive to test parallelism if other tests in the package are also running goroutines. Keep the tolerance at ±2 or increase if flaky.
- **fake-gsd race on slow CI** — the WS tests use timing-based fake-gsd scripts. On a slow machine, a test might read zero events before the script exits. If flaky, add a small sleep before the script emits events.
- **SPA fallback path**: `handleWorkspace` tries to open the exact path from the FS; on error serves index.html. This means a real 404 on a missing asset (e.g., a stale hashed JS chunk) silently serves index.html instead of a real 404. Vite's content-hash naming makes stale chunks unlikely but possible after a forced rebuild.

### Authoritative diagnostics

- `go test ./internal/server/... -v -run TestProjectTaskAgentWS` — most informative test; shows subprocess PID, WS connect/disconnect, goroutine stable assertion in output
- `curl -v http://localhost:7691/workspace/api/projects/workspace/tasks/9999/comments` — confirms 404 with JSON error body (failure-path diagnostic from the slice plan)
- `sqlite3 ~/.local/share/workspace-manager/data.db "SELECT * FROM task_comments LIMIT 5;"` — confirms comment persistence after a real agent session

### What assumptions changed

- **Port 7690 assumed available** — production systemd service holds it permanently. All future E2E work uses `:7691`.
- **go:embed assumed present from M003** — it was dropped in the M004 branch. Must be treated as "re-add if E2E fails on SPA routing."
- **nextStatus() assumed safe for both advances** — both agent_start and agent_end fire in the same session; hardcoding is required to get deterministic status targets.
