---
estimated_steps: 9
estimated_files: 2
---

# T02: Implement agentSession + WS proxy handler

**Slice:** S01 — WebSocket Proxy + Comments + Workflow Backend
**Milestone:** M004

## Description

Replace the old `activeAgents sync.Map` + POST/DELETE agent handlers with a WebSocket-based bidirectional proxy. The core data structure is `agentSession` — it owns the subprocess lifetime, a clients fan-out map, and the stdin write path. The WS handler upgrades the connection, registers the client, and bridges browser↔gsd-2 RPC bidirectionally. One stdout-reader goroutine per session fans out events to all WS clients, persists comments, and drives workflow automation (agent_start → in_progress, agent_end → testing).

This is the primary risk task — goroutine lifecycle correctness is the milestone's highest risk. Every goroutine spawned here must have a clear exit path tied to either WS close or session end.

**Key constraints from research:**
- `nhooyr.io/websocket.Accept` options: `InsecureSkipVerify: true` (Vite dev proxy sends Origin: localhost:5173, Go listens on :7690 — origin check fails without this)
- Do NOT allow concurrent WS reads on same conn — one goroutine per conn reads stdin-bound commands
- Serialize stdin writes — multiple WS clients could send commands concurrently; use a mutex on stdin writes
- `WaitDelay = 10s` mandatory (D039) — bounds goroutine lifetime if gsd child outlives SIGKILL
- `exec sleep 100` (not `sleep 100`) in fake-gsd scripts (D038) — `exec` replaces sh so SIGKILL closes the pipe
- No AUTOINCREMENT, no closing stdin after first prompt — stdin stays open for full conversation lifetime

## Steps

1. **Define agentSession struct and replace activeAgents** — at the top of `server.go` where `activeAgents sync.Map` is declared, replace with:
   ```go
   type agentSession struct {
       cmd      *exec.Cmd
       stdin    io.WriteCloser
       stdinMu  sync.Mutex      // serialize writes from multiple WS clients
       cancel   context.CancelFunc
       clients  sync.Map        // key: string connID, value: *websocket.Conn
       taskID   int64
       projName string
       projID   int64
       // extension_ui_request tracking for D065 timeout
       pendingUIReqID string
       pendingUITimer *time.Timer
   }
   agentSessions sync.Map // key: int64 taskID, value: *agentSession
   ```
   Remove `activeAgents sync.Map` field from the Server struct.

2. **Remove old handleProjectTaskAgentPost, handleProjectTaskAgentDelete, runAgentGoroutine** — delete all three functions. Remove their route registrations (`POST /workspace/api/projects/{name}/tasks/{id}/agent` and `DELETE /workspace/api/projects/{name}/tasks/{id}/agent`) from `server.New()`. This will cause compile errors for the old tests — those get replaced in step 8.

3. **Register the new WS route** — in `server.New()`, add:
   ```go
   s.mux.HandleFunc("GET /workspace/api/projects/{name}/tasks/{id}/agent/ws", s.handleProjectTaskAgentWS)
   ```

4. **Implement handleProjectTaskAgentWS** — the HTTP → WS upgrade entry point:
   - Parse `{name}` and `{id}` from path values; validate task exists in project (same DB checks as old POST handler — return 404/503 for same conditions)
   - Accept WS: `conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{InsecureSkipVerify: true})`; on error return
   - Build a fresh `*agentSession` value; call `agentSessions.LoadOrStore(taskID, sess)` — if entry already existed, use the existing session (don't start a new subprocess); if this is the winner (new store), start the subprocess and the stdout-reader goroutine
   - Subprocess setup (only for the winner):
     - `exec.CommandContext(ctx, gsdPath, "--mode", "rpc", "--no-session")` with `cmd.Dir = proj.Path`, `cmd.WaitDelay = 10*time.Second`, stdin/stdout pipes
     - Store `cancel` in session before `cmd.Start()`
     - Call `go s.runSessionGoroutine(sess)` after successful Start
   - Register the new client in `sess.clients.Store(connID, conn)` (use `fmt.Sprintf("%p", conn)` as key)
   - Start `go s.clientReaderGoroutine(conn, sess)` for this connection
   - Block until reader goroutine exits (the handler's goroutine IS the reader — no extra goroutine needed; use a channel or just call it inline after the Store)
   - On return: `sess.clients.Delete(connID)`; call `conn.CloseNow()`; check if session has zero clients and a pending UI request — if so, start D065 timer

5. **Implement clientReaderGoroutine** — reads JSON lines from the WS client and proxies to gsd stdin:
   ```go
   func (s *Server) clientReaderGoroutine(conn *websocket.Conn, sess *agentSession) {
       ctx := conn.CloseRead(context.Background())
       for {
           var cmd map[string]any
           if err := wsjson.Read(ctx, conn, &cmd); err != nil { return }
           // Forward all command types to stdin
           sess.stdinMu.Lock()
           json.NewEncoder(sess.stdin).Encode(cmd) //nolint:errcheck
           sess.stdinMu.Unlock()
           // If this is extension_ui_response, cancel any pending D065 timer
           if v, _ := cmd["type"].(string); v == "extension_ui_response" {
               if sess.pendingUITimer != nil { sess.pendingUITimer.Stop(); sess.pendingUITimer = nil }
           }
       }
   }
   ```

6. **Implement runSessionGoroutine** — the per-session stdout reader and fan-out engine:
   ```go
   func (s *Server) runSessionGoroutine(sess *agentSession) {
       defer s.agentSessions.Delete(sess.taskID)
       defer sess.cancel()
       defer sess.cmd.Wait() //nolint:errcheck
       
       scanner := bufio.NewScanner(stdout) // stdout passed in from handleProjectTaskAgentWS
       // ...
   }
   ```
   For each line from gsd stdout:
   - **Broadcast** the raw JSON line to all `sess.clients` via `wsjson.Write` (best-effort; log failures, don't halt)
   - **agent_start** (`strings.Contains(line, "\"agent_start\"")`): call `db.GetTask` + `db.UpdateTask` to set status=`in_progress`; publish SSE `agent_started{task_id}`
   - **agent_end** (`strings.Contains(line, "\"agent_end\"")`): call `db.GetTask` + `db.UpdateTask` to advance to `testing`; publish SSE `agent_done{task_id, success:true}`; `sess.cancel()` to terminate process; break
   - **message_end** (`strings.Contains(line, "\"message_end\"")`): parse JSON to extract `message.content[0].text`; call `db.CreateComment(taskID, "", "agent", body, "agent")` (D064)
   - **tool_execution_end** (`strings.Contains(line, "\"tool_execution_end\"")`): parse JSON to extract `toolName` + `isError`; store `fmt.Sprintf("%s (error=%v)", toolName, isError)` as body; call `db.CreateComment(taskID, "", "agent", body, "tool")`
   - **extension_ui_request** (`strings.Contains(line, "\"extension_ui_request\"")`): parse `id`; store as `sess.pendingUIReqID`; set `sess.pendingUITimer` (60s, D065): on fire, write `{"type":"extension_ui_response","id":...,"cancelled":true}` to stdin, then `sess.cancel()`; broadcast to all clients (already done above)
   After loop ends: publish SSE `agent_done{task_id, success:false}` if loop ended without `agent_end`

7. **Implement D065 timeout logic** — in `handleProjectTaskAgentWS`, after deregistering the disconnecting client:
   ```go
   // Count remaining clients
   clientCount := 0
   sess.clients.Range(func(_, _ any) bool { clientCount++; return true })
   if clientCount == 0 && sess.pendingUIReqID != "" && sess.pendingUITimer == nil {
       id := sess.pendingUIReqID
       sess.pendingUITimer = time.AfterFunc(60*time.Second, func() {
           sess.stdinMu.Lock()
           json.NewEncoder(sess.stdin).Encode(map[string]any{
               "type": "extension_ui_response", "id": id, "cancelled": true,
           }) //nolint:errcheck
           sess.stdinMu.Unlock()
           sess.cancel()
       })
   }
   ```

8. **Replace old agent tests with WS tests** — in `server_test.go`, remove `TestProjectTaskAgent_Start`, `TestProjectTaskAgent_Abort`, `TestProjectTaskAgent_AutoAdvance`, `TestProjectTaskAgent_AlreadyRunning`. Add:
   - `wsGSD` fake script variant:
     ```go
     const wsGSD = "#!/bin/sh\necho '{\"type\":\"agent_start\"}'\necho '{\"type\":\"message_end\",\"message\":{\"content\":[{\"type\":\"text\",\"text\":\"hello world\"}]}}'\necho '{\"type\":\"agent_end\",\"messages\":[]}'\nexec sleep 100\n"
     ```
   - `TestProjectTaskAgentWS_ConnectAndStream` — connect via `websocket.Dial`, send prompt, verify `agent_start` line received, verify `agent_end` line received, close conn, assert goroutine count stable (NumGoroutine before and after, allow ±2)
   - `TestProjectTaskAgentWS_AutoAdvance` — use wsGSD; after `agent_end` received, poll DB and verify task status == `testing`
   - `TestProjectTaskAgentWS_AgentStartAdvance` — task starts as `planning`; after `agent_start` received, poll DB and verify status == `in_progress`
   - `TestProjectTaskAgentWS_CommentPersisted` — after `message_end` event, poll `db.ListComments(taskID)` and verify one comment with `comment_type="agent"`
   - `TestProjectTaskAgentWS_MultiClient` — two concurrent WS connections to same task; verify both receive the same events

9. **Verify compilation and tests** — run `go build ./...` first to catch any import/type errors; then run the tests.

## Must-Haves

- [ ] `agentSession` struct defined; `agentSessions sync.Map` replaces `activeAgents sync.Map`
- [ ] WS upgrade with `InsecureSkipVerify: true`
- [ ] `LoadOrStore` prevents duplicate subprocess spawn on concurrent connects
- [ ] `cmd.WaitDelay = 10*time.Second` set on subprocess (D039)
- [ ] stdin stays open for full conversation lifetime (no `stdin.Close()` after prompt)
- [ ] stdout-reader goroutine broadcasts all lines to all registered clients
- [ ] `agent_start` → UpdateTask in_progress + SSE `agent_started`
- [ ] `agent_end` → UpdateTask testing + SSE `agent_done`
- [ ] `message_end` → `db.CreateComment` with `comment_type="agent"`
- [ ] `tool_execution_end` → `db.CreateComment` with `comment_type="tool"`
- [ ] `extension_ui_request` forwarded verbatim; 60s cancelled:true timer on last-client disconnect
- [ ] Goroutine cleanup: all 5 WS tests pass; NumGoroutine stable after session end
- [ ] `go test ./internal/server/... -run TestProjectTaskAgent` exits 0

## Verification

```bash
cd /home/elendal/IdeaProjects/workspace/.gsd/worktrees/M004
go build ./...
go test ./internal/server/... -run TestProjectTaskAgent -v -count=1
go test ./internal/server/... -v -count=1
```

All commands exit 0.

## Observability Impact

- Signals added/changed: `log.Printf` on WS connect/disconnect per conn, subprocess start failure, comment persist errors, status advance errors; SSE `agent_started` / `agent_done` retained
- How a future agent inspects this: `go test -v` shows goroutine lifecycle; `db.ListComments` from tests verifies comment writes; fake-gsd stdout emits known lines so test assertions are deterministic
- Failure state exposed: WS accept failure (logged + HTTP error), subprocess start failure (503), LoadOrStore race (only winner starts subprocess — loser joins existing session), D065 timer fires (logged)

## Inputs

- `internal/db/comments.go` (from T01) — `db.CreateComment` and `db.ListComments`
- `internal/server/server.go` — existing `handleProjectTaskAgentPost`/`runAgentGoroutine`/`activeAgents` to replace; `nextStatus`, `broker.Publish`, `db.UpdateTask`, `db.GetTask` patterns to reuse
- `internal/server/server_test.go` — `newAgentTestServer`, `writeFakeGSD`, `successGSD`, `sleepGSD` patterns to extend
- go.mod confirms: `nhooyr.io/websocket v1.8.17` available; `wsjson` sub-package at `nhooyr.io/websocket/wsjson`

## Expected Output

- `internal/server/server.go` — `agentSession` struct + `agentSessions sync.Map` + `handleProjectTaskAgentWS` + `clientReaderGoroutine` + `runSessionGoroutine` replacing old POST/DELETE handlers
- `internal/server/server_test.go` — 5 new WS tests replacing 4 old agent tests; `wsGSD` fake script variant added
