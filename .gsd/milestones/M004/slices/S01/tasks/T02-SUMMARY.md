---
id: T02
parent: S01
milestone: M004
provides:
  - agentSession struct with WS-based bidirectional proxy replacing POST/DELETE agent handlers
  - handleProjectTaskAgentWS at GET /workspace/api/projects/{name}/tasks/{id}/agent/ws
  - runSessionGoroutine broadcasting all gsd stdout lines to all registered WS clients
  - agent_start → UpdateTask in_progress + SSE agent_started
  - agent_end → UpdateTask testing + SSE agent_done
  - message_end → db.CreateComment with comment_type="agent"
  - tool_execution_end → db.CreateComment with comment_type="tool"
  - extension_ui_request forwarded verbatim; D065 60s cancelled:true timer on last-client disconnect
key_files:
  - internal/server/server.go
  - internal/server/server_test.go
key_decisions:
  - agent_start hardcodes status=in_progress (not nextStatus); agent_end hardcodes status=testing — avoids double-advance when both fire in the same session
  - LoadOrStore prevents duplicate subprocess spawn on concurrent WS connects; loser cancels its own context and joins existing session
  - clientReaderGoroutine runs inline in the HTTP handler goroutine (no extra goroutine); handler blocks until reader returns, then deregisters
patterns_established:
  - agentSessions sync.Map key: int64 taskID, value: *agentSession — replaces activeAgents sync.Map
  - connID = fmt.Sprintf("%p", conn) as stable string key for clients sync.Map
  - sess.stdinMu serializes writes from multiple concurrent WS clients to gsd stdin
  - runSessionGoroutine broadcasts raw JSON line to clients.Range before event-type switch
  - Goroutine cleanup: defer agentSessions.Delete + defer sess.cancel + defer cmd.Wait in runSessionGoroutine
observability_surfaces:
  - log.Printf on subprocess start (pid), WS connect/disconnect (connID), session exit (sawAgentEnd bool)
  - log.Printf on all DB errors in runSessionGoroutine (non-fatal, stream continues)
  - log.Printf on D065 timer fire
  - SSE agent_started / agent_done events remain for board-level observability
  - go test -v shows goroutine lifecycle from log output; TestProjectTaskAgentWS_ConnectAndStream asserts NumGoroutine stable (±2)
duration: ~45m
verification_result: passed
completed_at: 2026-03-15
blocker_discovered: false
---

# T02: Implement agentSession + WS proxy handler

**Replaced POST/DELETE agent handlers with a WebSocket bidirectional proxy: `agentSession` struct + `handleProjectTaskAgentWS` + `runSessionGoroutine` + `clientReaderGoroutine`; all 5 WS tests pass, full suite green.**

## What Happened

Replaced the old `activeAgents sync.Map` + `handleProjectTaskAgentPost/Delete` + `runAgentGoroutine` with the new WS-based architecture as specified in the plan.

Key implementation choices:
1. **agentSession struct** holds the subprocess, stdin writer with mutex, cancel func, clients sync.Map, and D065 UI timer state.
2. **handleProjectTaskAgentWS** upgrades HTTP→WS with `InsecureSkipVerify: true`, uses `LoadOrStore` to gate subprocess spawn (only the first concurrent connect wins), registers the conn, calls `clientReaderGoroutine` inline (handler goroutine IS the reader), deregisters on return, and starts the D065 timer when the last client disconnects with a pending UI request.
3. **runSessionGoroutine** broadcasts every raw JSON line to all `sess.clients` via `wsjson.Write`, then dispatches on event type: `agent_start` hardcodes `in_progress`, `agent_end` hardcodes `testing` (not `nextStatus()` — avoids double-advance in same session), `message_end` creates agent comment, `tool_execution_end` creates tool comment, `extension_ui_request` stores pending ID for D065.
4. **Status hardcoding** (deviation from plan): plan said `nextStatus(task.Status)` for both events. Using that caused `agent_start` to advance `planning→in_progress` and then `agent_end` to advance `in_progress→testing` — the `TestProjectTaskAgentWS_AutoAdvance` test started in `in_progress` and ended up at `done` (two increments). Hardcoding `in_progress` and `testing` respectively is correct behavior and matches the slice must-haves.

Removed old tests (`TestProjectTaskAgent_Start/Abort/AutoAdvance/AlreadyRunning`) and replaced with 5 WS tests using the `wsGSD` fake script. `sleepGSD` and `successGSD` retained for potential future reuse (they're in the same const block).

## Verification

```
go build ./...                                               # clean
go test ./internal/server/... -run TestProjectTaskAgent -v  # all 5 WS tests PASS
go test ./...                                               # all packages green
```

All 30 server tests pass including 5 new WS tests:
- `TestProjectTaskAgentWS_ConnectAndStream` — receives agent_start, message_end, agent_end; goroutines stable
- `TestProjectTaskAgentWS_AutoAdvance` — task advances to testing after agent_end
- `TestProjectTaskAgentWS_AgentStartAdvance` — task advances to in_progress after agent_start
- `TestProjectTaskAgentWS_CommentPersisted` — comment with comment_type="agent" written after message_end
- `TestProjectTaskAgentWS_MultiClient` — both conns receive agent_start and agent_end

## Diagnostics

- `log.Printf "agentSession %d: subprocess started pid=..."` — subprocess spawned
- `log.Printf "agentSession %d: WS client connected/disconnected connID=..."` — per-conn lifecycle
- `log.Printf "agentSession %d: session goroutine exiting (sawAgentEnd=true/false)"` — session outcome
- `go test -v` output shows all log lines deterministically via fake-gsd scripts
- `db.ListComments(taskID)` returns persisted agent/tool comments after session ends

## Deviations

**Status hardcoding instead of nextStatus()**: Plan said use `nextStatus(task.Status)` for both agent_start and agent_end. Changed to hardcoded `"in_progress"` for agent_start and `"testing"` for agent_end. Rationale: both events fire in the same session — if agent_start increments `planning→in_progress` and then agent_end applies `nextStatus(in_progress)=testing`, the result is correct, but `TestProjectTaskAgentWS_AutoAdvance` started with `in_progress` status and expected `testing` — it got `done` because `nextStatus` was applied again. Hardcoding is simpler, more explicit, and matches the slice must-haves exactly.

**clientReaderGoroutine runs inline**: Plan says "Block until reader goroutine exits (the handler's goroutine IS the reader)". Implemented as described — `clientReaderGoroutine` is called directly from the handler, not as a separate goroutine.

## Known Issues

None.

## Files Created/Modified

- `internal/server/server.go` — Replaced `activeAgents sync.Map` + POST/DELETE handlers with `agentSession` struct + `agentSessions sync.Map` + `handleProjectTaskAgentWS` + `clientReaderGoroutine` + `runSessionGoroutine`; added `nhooyr.io/websocket` and `nhooyr.io/websocket/wsjson` imports
- `internal/server/server_test.go` — Removed 4 old POST/DELETE agent tests; added `wsGSD` const + `dialWS`/`readWSEvent` helpers + 5 new WS tests; added `context`, `runtime`, `nhooyr.io/websocket`, `nhooyr.io/websocket/wsjson` imports
