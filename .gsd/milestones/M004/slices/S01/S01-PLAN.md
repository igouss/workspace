---
estimated_steps: 18
estimated_files: 7
---

# S01: WebSocket Proxy + Comments + Workflow Backend

**Slice:** S01 — WebSocket Proxy + Comments + Workflow Backend
**Milestone:** M004

## Goal

Go backend delivers a WebSocket endpoint that proxies bidirectionally between browser and gsd-2 RPC process, persists conversation history as task comments in SQLite, exposes a REST comments API, and auto-advances task status on agent_start and agent_end.

## Demo

`wscat -c 'ws://localhost:7690/workspace/api/projects/workspace/tasks/1/agent/ws'` connects, sends `{"type":"prompt","message":"hello"}`, receives `{"type":"agent_start"}` and downstream events as JSON lines, task card moves from planning → in_progress then → testing, `GET /workspace/api/projects/workspace/tasks/1/comments` returns the persisted comment history.

## Must-Haves

- `GET /workspace/api/projects/{name}/tasks/{id}/agent/ws` upgrades to WebSocket; accepts `RpcCommand` JSON lines from client; streams `AgentSessionEvent | RpcExtensionUIRequest | RpcResponse` JSON lines back
- `task_comments` table in SQLite with `CreateComment` and `ListComments`
- `GET /workspace/api/projects/{name}/tasks/{id}/comments` returns `[]Comment`
- `POST /workspace/api/projects/{name}/tasks/{id}/comments` creates user-authored comment
- `agent_start` event → UpdateTask status=in_progress + SSE broadcast `agent_started`
- `agent_end` event → UpdateTask status=testing + SSE broadcast `agent_done`
- `message_end` and `tool_execution_end` events stored as comments (D064)
- `extension_ui_request` events forwarded verbatim over WS to all clients (not stored)
- `extension_ui_response` commands from WS client forwarded to gsd stdin
- WS disconnect during pending `extension_ui_request`: 60s timeout then send `cancelled:true` to stdin (D065)
- Goroutines for WS connection and subprocess exit cleanly on close — no leaks
- All 16 existing Playwright E2E tests remain green

## Proof Level

- This slice proves: contract + integration
- Real runtime required: yes (subprocess goroutine tests require a real fake-gsd binary)
- Human/UAT required: no

## Verification

- `cd /home/elendal/IdeaProjects/workspace/.gsd/worktrees/M004 && go test ./internal/db/... -run TestComment -v` — T01 done when passes
- `cd /home/elendal/IdeaProjects/workspace/.gsd/worktrees/M004 && go test ./internal/server/... -run TestProjectTaskAgent -v` — T02 done when WS tests pass
- `cd /home/elendal/IdeaProjects/workspace/.gsd/worktrees/M004 && go test ./internal/server/... -run TestProjectTaskComments -v` — T03 done when comment REST tests pass
- `cd /home/elendal/IdeaProjects/workspace/.gsd/worktrees/M004 && go test ./...` — full suite green
- `cd /home/elendal/IdeaProjects/workspace/.gsd/worktrees/M004 && npm --prefix web run e2e` — all 16 Playwright tests green
- **Failure-path diagnostic:** `curl -s http://localhost:7690/workspace/api/projects/workspace/tasks/9999/comments` on a missing task must return HTTP 404 with `{"error":"..."}` body — confirms ListComments error path is surfaced correctly at the REST layer

## Observability / Diagnostics

- Runtime signals: `log.Printf` on subprocess start/stop, WS connect/disconnect, comment persist errors, status advance errors; existing SSE `agent_started` / `agent_done` events remain visible on the board
- Inspection surfaces: `GET /comments` returns current comment history; `go test -v` shows goroutine lifecycle in fake-gsd tests; `runtime.NumGoroutine()` before/after in test assertions
- Failure state exposed: WS upgrade rejection logs (origin check), subprocess start failure (503 retained), concurrent-session conflicts (409 on LoadOrStore collision), comment write errors (logged, non-fatal to stream)
- Redaction constraints: none (no secrets in this layer)

## Integration Closure

- Upstream surfaces consumed: none (first slice — all new)
- New wiring introduced: WS route registered in `server.New()`; `agentSessions sync.Map` replaces `activeAgents sync.Map`; `db.CreateComment`/`db.ListComments` called from goroutine and REST handler; SSE broker remains unchanged; old POST/DELETE agent routes removed
- What remains before milestone is truly usable end-to-end: S02 (Chat Panel frontend — renders WS events as chat UI with history from GET /comments)

## Tasks

- [x] **T01: Add task_comments DB layer** `est:45m`
  - Why: agentSession goroutine (T02) and user-comments REST handler (T03) both need `CreateComment`/`ListComments` — DB layer must exist first
  - Files: `internal/db/schema.go`, `internal/db/comments.go`, `internal/db/comments_test.go`
  - Do: Add `task_comments` table via `migrations[]` slice (idempotent ALTER-style, but as a new CREATE TABLE in the migration list); define `Comment` struct; implement `CreateComment` and `ListComments` following `CreateTask`/`ListTasks` patterns; no AUTOINCREMENT (D013); write table-driven tests for insert + list + empty-project isolation
  - Verify: `go test ./internal/db/... -run TestComment -v` exits 0; `go test ./internal/db/...` full DB suite still green
  - Done when: Comment CRUD tests pass and `go test ./internal/db/...` exits 0

- [x] **T02: Implement agentSession + WS proxy handler** `est:2h`
  - Why: Core risk task — replaces POST/DELETE agent with WS-based bidirectional proxy; goroutine lifecycle correctness is the primary risk of this milestone
  - Files: `internal/server/server.go`, `internal/server/server_test.go`
  - Do: Define `agentSession` struct (cmd, stdin, cancel, clients sync.Map, taskID, projName, projID); replace `activeAgents sync.Map` with `agentSessions sync.Map`; implement `handleProjectTaskAgentWS`: upgrades HTTP→WS with `InsecureSkipVerify:true` (origin check bypass, D063), LoadOrStore session (double-check pattern prevents duplicate subprocess), register client conn; start stdin-proxy goroutine (reads WS → writes gsd stdin, serialized); start stdout-reader goroutine per-session (reads lines, fans out to all clients, triggers workflow advances, persists comments); remove old POST/DELETE agent handlers and their tests; add `wsGSD` fake-gsd variant; write WS tests covering: connect+prompt+stream, goroutine cleanup on disconnect, agent_start advances to in_progress, agent_end advances to testing, 60s timeout for pending extension_ui_request on disconnect
  - Verify: `go test ./internal/server/... -run TestProjectTaskAgent -v` exits 0 (new WS tests pass); `go test ./internal/server/...` full suite green
  - Done when: All WS test scenarios pass, no goroutine leaks (assert NumGoroutine stable after session end)

- [x] **T03: Comments REST endpoints + route wiring + regression** `est:45m`
  - Why: Closes S01 boundary contract — S02 needs GET /comments to load history and POST /comments for user-authored notes; also validates 16 E2E tests unaffected
  - Files: `internal/server/server.go`, `internal/server/server_test.go`
  - Do: Add `GET /workspace/api/projects/{name}/tasks/{id}/comments` handler — resolves project+task, calls `db.ListComments`, returns JSON array; add `POST /workspace/api/projects/{name}/tasks/{id}/comments` handler — reads `{body, comment_type}` from JSON body, calls `db.CreateComment` with author from Tailscale header, returns 201 with created comment; register both routes in `server.New()`; write table-driven tests for both routes; run `npm --prefix web run e2e` to confirm all 16 Playwright tests green
  - Verify: `go test ./internal/server/... -run TestProjectTaskComments -v` exits 0; `npm --prefix web run e2e` exits 0 with 16/16 passing
  - Done when: Comment REST tests pass and all 16 E2E tests green

## Files Likely Touched

- `internal/db/schema.go` — add `task_comments` table to migrations
- `internal/db/comments.go` — new file: Comment type, CreateComment, ListComments
- `internal/db/comments_test.go` — new file: table-driven comment CRUD tests
- `internal/server/server.go` — replace activeAgents/POST/DELETE with agentSessions/WS handler + comments REST routes
- `internal/server/server_test.go` — replace old agent POST tests with WS tests; add comment REST tests
