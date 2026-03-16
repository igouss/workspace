# S01: WebSocket Proxy + Comments + Workflow Backend — Research

**Date:** 2026-03-15

## Summary

S01 owns the Go backend half of the agent chat system: R027 (WS bidirectional proxy), R028 (task_comments persistence), R032 (Kanban workflow automation on agent events), and R035 (user-postable comments). The existing agent integration in `server.go` is a one-shot POST-then-SSE pattern with `activeAgents sync.Map`; we're replacing it with a WS-based session manager that keeps the subprocess alive for the full conversation. The SSE broker stays for board events; agent events shift to WS. nhooyr.io/websocket v1.8.17 is already in go.mod — no new deps.

The gsd RPC protocol is fully documented in `rpc-types.ts`: stdin gets `RpcCommand` JSON lines (prompt, abort, extension_ui_response), stdout emits `AgentSessionEvent | RpcExtensionUIRequest | RpcResponse` JSON lines. The critical events for S01 are: `agent_start` (triggers in_progress), `agent_end` (triggers testing), `message_end` and `tool_execution_end` (stored as comments), `extension_ui_request` (forwarded verbatim over WS). The current fake-gsd test harness pattern (shell scripts, `exec sleep 100`, WaitDelay=10s) is directly reusable.

The primary risk is goroutine lifecycle correctness: each WS connection spawns reader/writer goroutines, each task session keeps the subprocess goroutine alive, and the fanout to multiple WS clients on the same task requires a clients sync.Map inside the session struct. The `extension_ui_request` round-trip is the nasty edge case — gsd blocks stdin forever if the client disconnects; we need a 60s timeout that sends `cancelled:true` then closes the process.

## Recommendation

Build an `agentSession` struct replacing `activeAgents sync.Map`. It owns the subprocess lifetime, clients fan-out, and the stdin write path. The WS handler upgrades the connection, registers the client in the session's clients map, loops reading commands (forwards to stdin), and deregisters on close. The goroutine that reads gsd stdout fans out to all registered clients. This matches the boundary spec exactly — it's the only design that handles multi-client fanout and the stdin proxy in one place.

For comments: add `task_comments` to the schema via the existing `migrations[]` pattern in `schema.go`. `CreateComment` and `ListComments` follow the exact pattern of `CreateTask`/`ListTasks`. Store `message_end` and `tool_execution_end` only (D064). The existing `comment_type` string distinguishes `agent`, `tool`, `user`, `system`.

For workflow automation: the existing `runAgentGoroutine` already does auto-advance on `agent_end`; extend it to also advance on `agent_start`. The SSE `agent_started` and `agent_done` events should still publish for board header indicators.

## Don't Hand-Roll

| Problem | Existing Solution | Why Use It |
|---------|------------------|------------|
| WS upgrade | `nhooyr.io/websocket.Accept(w, r, opts)` | Already in go.mod, handles HTTP→WS upgrade, origin check, context propagation |
| WS JSON send/recv | `wsjson.Write(ctx, conn, v)` / `wsjson.Read(ctx, conn, &v)` | Handles framing, avoids manual JSON+write boilerplate |
| Subprocess lifecycle | `exec.CommandContext(ctx, ...)` + `cmd.WaitDelay = 10s` + `stdin/stdout pipes` | D038/D039 patterns proven in existing agent tests |
| DB schema migration | `migrations[]` slice + `ALTER TABLE IF NOT EXISTS` pattern in `schema.go` | Idempotent, already used for parent_id and archived columns |
| SSE fan-out (board events) | `sse.Broker` | Stays exactly as-is; don't touch it for agent events |

## Existing Code and Patterns

- `internal/server/server.go` — `handleProjectTaskAgentPost/Delete`, `runAgentGoroutine`, `activeAgents sync.Map` — **replace entirely**: the new WS handler takes over subprocess management; `activeAgents` becomes `agentSessions sync.Map` holding `*agentSession`
- `internal/db/schema.go` — `applySchema` + `migrations[]` pattern — **extend**: add `task_comments` table in `schemaSQL`, add `agent_sessions` table if needed (optional for S01 — comments are the record)
- `internal/db/tasks.go` — `CreateTask`, `ListTasks`, `GetTask` patterns — **follow**: `CreateComment`, `ListComments` follow identical scan/exec patterns with identical table-driven test structure
- `internal/db/db.go` — `DB` struct with single connection, WAL mode — **no changes needed**
- `internal/sse/broker.go` — `Subscribe/Publish` fan-out — **keep as-is**: still used for `agent_started` / `agent_done` SSE so the board header `▶` indicator works
- `internal/server/server_test.go` — `newAgentTestServer`, `writeFakeGSD`, `successGSD`, `sleepGSD` — **extend**: add `wsGSD` variant that emits `agent_start`, some `message_end`, and `agent_end` lines; use `nhooyr.io/websocket.Dial` for WS tests
- `internal/db/tasks_test.go` — table-driven comment CRUD tests follow exact pattern of existing task tests

## Constraints

- `nhooyr.io/websocket.Accept` requires `InsecureSkipVerify: true` or `OriginPatterns` set, because the Vite dev proxy hits `/workspace/api/...` and the `Origin` header won't match the Go server's host
- Go `exec.Cmd.WaitDelay = 10s` is mandatory (D039) — without it, if a gsd child process outlives SIGKILL, `cmd.Wait()` blocks forever and leaks the goroutine
- `INTEGER PRIMARY KEY` (no AUTOINCREMENT) per D013 — applies to `task_comments` table too
- `modernc.org/sqlite` DSN: `_pragma=journal_mode%3DWAL&_pragma=foreign_keys%3DON` (D012) — not the mattn shorthand
- Single `db.SetMaxOpenConns(1)` — all comment writes must be serialized through the same connection; no concurrent INSERT races
- `exec sleep 100` → `exec sleep 100` in fake-gsd scripts (D038) — `exec` replaces sh so SIGKILL hits sleep directly and closes the pipe

## gsd RPC Protocol (exact types from `rpc-types.ts`)

### stdin (Go → gsd)
```
RpcCommand = 
  { type: "prompt"; message: string; images?: ImageContent[] }
  { type: "abort" }
  ...
RpcExtensionUIResponse =
  { type: "extension_ui_response"; id: string; value: string }
  { type: "extension_ui_response"; id: string; confirmed: boolean }
  { type: "extension_ui_response"; id: string; cancelled: true }
```

### stdout (gsd → Go → WS clients)
```
AgentSessionEvent =
  { type: "agent_start" }
  { type: "agent_end"; messages: AgentMessage[] }
  { type: "message_update"; message: AgentMessage; assistantMessageEvent: ... }
  { type: "message_end"; message: AgentMessage }
  { type: "tool_execution_start"; toolCallId: string; toolName: string; args: any }
  { type: "tool_execution_end"; toolCallId: string; toolName: string; result: any; isError: boolean }

RpcExtensionUIRequest =
  { type: "extension_ui_request"; id: string; method: "select"|"confirm"|"input"|"editor"; ... }

RpcResponse =
  { type: "response"; command: "prompt"; success: true }
  { type: "response"; command: string; success: false; error: string }
```

**Storage decision (D064):** store `message_end` (one comment per completed assistant message) and `tool_execution_end` (one comment per completed tool call); skip `message_update` (streaming deltas). `extension_ui_request` events are forwarded verbatim over WS but NOT stored as comments.

## Common Pitfalls

- **Origin check in nhooyr.io/websocket.Accept** — the browser Vite dev server sends `Origin: http://localhost:5173`; the Go server listens on `:7690`; Accept will reject unless `InsecureSkipVerify: true` is set in `AcceptOptions`. Without this, every WS upgrade returns 403 silently.
- **Concurrent WS reads on same conn** — nhooyr.io/websocket `Conn` does NOT allow concurrent reads. Only one goroutine may call `Read`/`Reader` at a time. The writer side is separate: concurrent writes require a mutex or a single write goroutine. The fan-out writer to multiple clients each have their own conn, so no sharing there — but the stdin proxy goroutine must serialize writes to stdin.
- **gsd stdin blocking on extension_ui_response** — if the WS client disconnects while gsd is blocked waiting for an extension_ui_response, the stdin goroutine hangs. Implement the 60s timeout (D065): start a ticker when an `extension_ui_request` is forwarded to the last disconnecting client; on expiry, write `{type:"extension_ui_response", id:..., cancelled:true}` to stdin then cancel the session context.
- **Goroutine leak on WS close** — the stdout-reader goroutine and the stdin-proxy goroutine must both notice WS close and exit cleanly. Use `context.WithCancel` and propagate cancellation. The WS context is tied to `r.Context()` (HTTP request lifetime), NOT the subprocess context — these are independent lifetimes.
- **D013 no AUTOINCREMENT** — `task_comments` table: `INTEGER PRIMARY KEY` only. No `AUTOINCREMENT`. Prevents `sqlite_sequence` table creation.
- **Agent prompt building** — current `handleProjectTaskAgentPost` writes a single JSON line to stdin then closes it. S01 must NOT close stdin on prompt — the process must stay alive for follow-up messages. Remove the `stdin.Close()` call; instead, keep stdin open and write `{type:"prompt",...}` as the first message.
- **fake-gsd WS test variant** — WS tests need a fake gsd that (a) emits `agent_start`, (b) optionally echoes back a `message_end`, (c) emits `agent_end`, then exits. The fake must use `exec` to replace sh. A shell here-doc writing JSON lines to stdout works.

## Session Struct Design

```go
type agentSession struct {
    cmd      *exec.Cmd
    stdin    io.WriteCloser
    cancel   context.CancelFunc
    clients  sync.Map   // key: connID (string), value: *websocket.Conn
    taskID   int64
    projName string
    projID   int64
}
// Server gains:
//   agentSessions sync.Map  // key: int64 taskID, value: *agentSession
```

The WS handler:
1. Upgrades HTTP → WS with `websocket.Accept`
2. `LoadOrStore` into `agentSessions` — if no existing session, spawn gsd subprocess
3. Registers `conn` in `session.clients`
4. Starts goroutine: read WS → write gsd stdin (commands: prompt, abort, extension_ui_response)
5. On WS close: deregisters from clients; if clients map empty, start 60s timeout for pending UI requests

The stdout reader goroutine (one per session, not per client):
1. Reads gsd stdout line by line
2. Broadcasts each line to all `session.clients`
3. On `agent_start`: UpdateTask to in_progress + SSE broadcast `agent_started`
4. On `message_end`: CreateComment(type="agent", body=message.text)
5. On `tool_execution_end`: CreateComment(type="tool", body=summary)
6. On `extension_ui_request`: forward verbatim to all clients
7. On `agent_end`: auto-advance status + SSE broadcast `agent_done`; clean up session

## Open Risks

- **Race between WS upgrade and gsd start** — two concurrent WS connections for the same task could both try to spawn gsd simultaneously. `sync.Map.LoadOrStore` with a pre-built `*agentSession` value solves this, but requires care: the loser of the race must not start the subprocess. Use a double-check pattern or a per-taskID mutex.
- **WS Accept with `InsecureSkipVerify`** — this disables origin checking entirely. Acceptable since auth is Tailscale-header-based (D002) and CORS is already wide-open (`*`), but worth noting: in a future hardening pass, `OriginPatterns: []string{"localhost", "*.mist-walleye.ts.net"}` is cleaner.
- **Large `message_end` bodies** — a completed assistant message can be arbitrarily large. SQLite TEXT has no practical length limit, but storing multi-KB strings per turn is fine. Not a risk, just worth noting.
- **comment_type granularity** — "tool" comments from `tool_execution_end` include the raw `result` field which may be large (file contents, command output). May want to truncate or only store tool name + isError for `comment_type="tool"`. Decide at planning time.

## Skills Discovered

| Technology | Skill | Status |
|------------|-------|--------|
| nhooyr.io/websocket (Go) | none found | none found |
| Preact signals (frontend — S02) | none found | none found |

## Sources

- gsd RPC protocol types: `/home/elendal/IdeaProjects/gsd-2/packages/pi-coding-agent/src/modes/rpc/rpc-types.ts`
- gsd RPC mode implementation: `/home/elendal/IdeaProjects/gsd-2/packages/pi-coding-agent/src/modes/rpc/rpc-mode.ts`
- AgentSessionEvent type definition: `/home/elendal/IdeaProjects/gsd-2/packages/pi-agent-core/src/types.ts` (lines 279-292)
- nhooyr.io/websocket API: `/home/elendal/go/pkg/mod/nhooyr.io/websocket@v1.8.17/example_test.go`
- Existing agent integration: `internal/server/server.go` — `handleProjectTaskAgentPost`, `runAgentGoroutine`
- Existing test patterns: `internal/server/server_test.go` — `newAgentTestServer`, `writeFakeGSD`, WaitDelay pattern
- DB schema patterns: `internal/db/schema.go`, `internal/db/tasks.go`
- SSE broker: `internal/sse/broker.go`
- Frontend signals/state: `web/src/state.ts`, `web/src/hooks/useSSE.ts`
- Subprocess pipe gotcha: D038, D039 in `.gsd/DECISIONS.md`
