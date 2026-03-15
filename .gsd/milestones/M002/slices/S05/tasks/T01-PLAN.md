---
estimated_steps: 7
estimated_files: 2
---

# T01: Backend subprocess management, SSE streaming, and auto-advance

**Slice:** S05 — GSD Agent Integration
**Milestone:** M002

## Description

Add the two HTTP routes and the goroutine that manages the gsd subprocess lifecycle. This task owns all the high-risk mechanics: subprocess spawning, stdout streaming as SSE, `agent_end` sentinel detection, SIGTERM via context cancel, and the GET+PUT auto-advance pattern. The frontend in T02 is purely a consumer of the API and SSE events this task produces.

The subprocess never exits on its own after `agent_end` — it must be killed by calling the context cancel func. Success/failure is determined by whether `agent_end` appeared in stdout before the goroutine exits, not by exit code.

## Steps

1. **Extend Server struct.** Add `activeAgents sync.Map` and `agentCmd string` to the `Server` struct. In `New()`, set `s.agentCmd = "gsd"` after struct initialization. Register two routes: `POST /workspace/api/projects/{name}/tasks/{id}/agent` and `DELETE /workspace/api/projects/{name}/tasks/{id}/agent` both routed to `s.handleProjectTaskAgent`.

2. **Add `nextStatus` helper.** Inline in `server.go`:
   ```go
   func nextStatus(s string) string {
       switch s {
       case "planning":   return "in_progress"
       case "in_progress": return "testing"
       case "testing":    return "done"
       default:           return s // already done or unknown — no advance
       }
   }
   ```

3. **Implement POST path of `handleProjectTaskAgent`.** Steps:
   - Parse `{name}` and `{id}` from path
   - `exec.LookPath(s.agentCmd)` — if err, write 503 `{"error":"gsd not in PATH"}`
   - `FindProjectByName` — 404 on not found
   - `GetTask(taskID)` — 404 on not found
   - Check `s.activeAgents.Load(taskID)` — if present, write 409 `{"error":"agent already running"}`
   - Build `ctx, cancel := context.WithCancel(r.Context())`... actually use `context.Background()` so the agent isn't tied to the HTTP request lifetime
   - `cmd := exec.CommandContext(ctx, gsdPath, "--mode", "rpc", "--no-session")`; `cmd.Dir = proj.Path`; `cmd.Env = append(os.Environ(), ...)` — inherit PATH
   - `stdin, _ := cmd.StdinPipe()`; `stdout, _ := cmd.StdoutPipe()`
   - `s.activeAgents.Store(taskID, cancel)` — BEFORE `cmd.Start()`
   - `cmd.Start()` — on error: `s.activeAgents.Delete(taskID)`, cancel(), 500
   - Write prompt: `json.NewEncoder(stdin).Encode(map[string]string{"type":"prompt","message": task.Title + "\n" + task.Description})`; `stdin.Close()`
   - Launch goroutine: `go s.runAgentGoroutine(projectName, taskID, cmd, stdout, cancel)`
   - Write 202 `{"task_id": taskID}`

4. **Implement DELETE path of `handleProjectTaskAgent`.** Steps:
   - Parse `{name}` and `{id}`
   - `v, _ := s.activeAgents.Load(taskID)` — if present, call `v.(context.CancelFunc)()`
   - Write 204 (always — idempotent)

5. **Implement `runAgentGoroutine`.** Signature: `func (s *Server) runAgentGoroutine(projectName string, taskID int64, cmd *exec.Cmd, stdout io.ReadCloser, cancel context.CancelFunc)`. Steps:
   - `defer s.activeAgents.Delete(taskID)`
   - `defer cancel()`
   - `defer cmd.Wait()`
   - `scanner := bufio.NewScanner(stdout)`; `sawAgentEnd := false`
   - Loop `scanner.Scan()`:
     - `line := scanner.Text()`
     - Publish `agent_log`: `s.broker.Publish(projectName, sse.Event{Type: "agent_log", Payload: map[string]any{"task_id": taskID, "line": line}})`
     - If `strings.Contains(line, `"agent_end"`)`: set `sawAgentEnd = true`; call `cancel()` (sends SIGKILL via CommandContext — acceptable per research); break
   - After loop: publish `agent_done`: `s.broker.Publish(projectName, sse.Event{Type: "agent_done", Payload: map[string]any{"task_id": taskID, "success": sawAgentEnd}})`
   - If `sawAgentEnd`: auto-advance — call `s.db.GetTask(taskID)`; if no error and `nextStatus(string(task.Status)) != string(task.Status)`: build full-field UpdateTask request with `Status: nextStatus(...)` and existing `Title`, `Description`, `Archived`, `ParentID` fields (D033); call `s.db.UpdateTask(...)`; publish `task_updated` SSE

6. **Write 4 contract tests** in `server_test.go`. Use `newTestServerWithDBAndPath` (project needs a real path for `cmd.Dir`). Create a fake gsd script in `t.TempDir()` — write to file, `os.Chmod(0o755)`. Set `srv.agentCmd` — requires exporting the field or using a test helper. Use `httptest.NewServer` pattern (not recorder). Tests:
   - `TestProjectTaskAgent_Start`: POST returns 202; subscribe to SSE before POST; assert `agent_log` event received within 2s
   - `TestProjectTaskAgent_Abort`: POST 202; DELETE 204; assert `agent_done` with `success:false` received
   - `TestProjectTaskAgent_AutoAdvance`: POST on planning task; wait for `agent_done` SSE; GET task; assert status is `in_progress`
   - `TestProjectTaskAgent_AlreadyRunning`: use a slow fake gsd (sleeps); POST twice; assert second returns 409

7. **Fake gsd script content** (written by each test to `t.TempDir()`):
   ```sh
   #!/bin/sh
   echo '{"type":"agent_start"}'
   echo '{"type":"agent_end","messages":[]}'
   sleep 100
   ```
   Abort test uses a variant that never emits `agent_end` and just sleeps.

## Must-Haves

- [ ] `s.activeAgents sync.Map` keyed by `int64` taskID, value `context.CancelFunc`
- [ ] `s.agentCmd string` field (default `"gsd"`) — settable in tests without interface indirection
- [ ] cancel func stored in sync.Map BEFORE `cmd.Start()` to prevent abort-start race
- [ ] `agent_end` substring detection (not exit code) as success sentinel
- [ ] Auto-advance GET+PUT includes all task fields (D033): Title, Description, Status, Archived, ParentID
- [ ] Auto-advance skips PUT if `nextStatus(s) == s` (already done or unknown status)
- [ ] `agent_done` published regardless of success/failure
- [ ] DELETE is idempotent (204 even if no agent running)
- [ ] 409 on second POST while agent is running
- [ ] 503 if `exec.LookPath` fails
- [ ] All 4 tests pass under `-race`

## Verification

```
go test ./internal/server/... -count=1 -race -run TestProjectTaskAgent -v
# --- PASS: TestProjectTaskAgent_Start
# --- PASS: TestProjectTaskAgent_Abort
# --- PASS: TestProjectTaskAgent_AutoAdvance
# --- PASS: TestProjectTaskAgent_AlreadyRunning

go build ./...
# exits 0
```

## Observability Impact

- Signals added: `agent_log` and `agent_done` SSE event types on the existing project stream; `log.Printf "handleProjectTaskAgent POST: ..."` on LookPath/FindProject/GetTask/Start errors
- How a future agent inspects this: `curl -N http://localhost:PORT/workspace/api/projects/NAME/events` — watch for agent_log/agent_done lines; `s.activeAgents` range in a debug endpoint (not implemented but inspectable under race detector via tests)
- Failure state exposed: `agent_done {success:false}` on abort; 503 on missing gsd binary; 409 on double-start

## Inputs

- `internal/server/server.go` — existing Server struct, New(), broker.Publish, FindProjectByName, GetTask, UpdateTask patterns
- `internal/server/server_test.go` — `newTestServerWithDBAndPath` helper; `TestProjectEvents_SSE` SSE test pattern (goroutine subscriber, 50ms sleep, 2s select timeout)
- `internal/sse/broker.go` — `Broker.Publish(projectName string, evt Event)`
- S01 summary: `UpdateTask` always overwrites title/description/status — D033 pattern required for auto-advance
- S05 research: `agent_end` sentinel confirmed; gsd does not self-exit; cancel via CommandContext sends SIGKILL (acceptable)

## Expected Output

- `internal/server/server.go` — two new routes, `nextStatus` helper, `activeAgents`/`agentCmd` fields, `handleProjectTaskAgent`, `runAgentGoroutine`
- `internal/server/server_test.go` — 4 new TestProjectTaskAgent_* tests, fake gsd script helper
