# S05: GSD Agent Integration — Research

**Date:** 2026-03-14

## Summary

S05 is the riskiest slice in M002. The roadmap flagged `gsd --mode rpc` protocol as unverified — it is now verified. The protocol works exactly as hoped: JSON-line commands in, JSON-line events out. The process does **not** exit after `agent_end`; it waits forever for more commands. This has a concrete implementation consequence: success detection must key off the `agent_end` event in stdout, not the process exit code. SIGTERM is required to clean up after a run.

The backend work is self-contained: two new routes, a `sync.Map` for cancel funcs, a goroutine per run that reads stdout and publishes SSE, and a read-then-PUT auto-advance on success. The broker and SSE infrastructure from M001/S05 are reused without modification. The frontend needs a "Run Agent" button added to `createTaskCard`, a running-indicator CSS class, an SSE handler branch for `agent_log`/`agent_done`, and a log div inside the existing modal. No schema changes — S01 already provides everything needed.

The slice is high risk primarily because of the gsd lifecycle quirk (no self-exit) and the PUT auto-advance needing all existing task fields (D033). Both are well-understood and have clear solutions.

## Recommendation

**Spawn `gsd --mode rpc --no-session` via `os/exec.CommandContext`. Write the prompt to stdin then close stdin. Stream stdout line-by-line to the SSE broker. Detect success by watching for `{"type":"agent_end"}` in the stream. After `agent_end`: call context cancel (SIGTERM), then GET+PUT to auto-advance status. Use a `sync.Map[int64, context.CancelFunc]` keyed by taskID for abort support.**

Do NOT try to use exit code 0 as success indicator — gsd always exits non-zero when killed by SIGTERM.
Do NOT use `gsd auto` fallback — `--mode rpc` is confirmed working.

## Don't Hand-Roll

| Problem | Existing Solution | Why Use It |
|---------|------------------|------------|
| SSE fan-out to browser | `sse.Broker` (M001/S05) — `broker.Publish(projectName, Event{...})` | Already used by task_created/task_updated; agent events are just more event types on the same stream |
| Project path lookup | `s.db.FindProjectByName(name)` → `proj.Path` | Every other handler does this; agent needs `proj.Path` as the working dir for gsd |
| Task status next-state | `kanban/store.go` constants: `planning→in_progress→testing→done` | Fixed 4-column state machine already defined; just implement a `nextStatus(s string) string` helper inline |
| Full-field PUT for auto-advance | D033 pattern: GET task first, send all fields | Already documented: `UpdateTask` always overwrites title/description/status — bare `{status:next}` silently zeroes them |

## Verified: `gsd --mode rpc` Protocol

**Confirmed working.** Protocol is JSON-lines over stdin/stdout:

**Input (stdin):**
```json
{"type":"prompt","message":"<task title and description>"}
```
Followed by **closing stdin** (or sending more commands). The `--no-session` flag avoids polluting the user's session history.

**Output event stream (stdout):**
```
{"type":"extension_ui_request","method":"notify",...}   ← extension startup noise
{"type":"response","command":"prompt","success":true}    ← prompt acknowledged
{"type":"agent_start"}                                   ← run begins
{"type":"turn_start"}                                    ← LLM turn begins
{"type":"message_update","assistantMessageEvent":{"type":"text_delta","delta":"hello"},...}  ← streaming text
{"type":"message_end",...}                               ← message complete
{"type":"turn_end",...}                                  ← turn complete
{"type":"agent_end",...}                                 ← run done ← SUCCESS SENTINEL
```

**Critical finding:** After `agent_end`, gsd does NOT exit. The process is held alive by `return new Promise(() => {})` in the Node.js event loop. Closing stdin does not cause exit either. **Must send SIGTERM** (via `context.CancelFunc`) to terminate. The process exit code after SIGTERM is non-zero (signal), so success/failure is determined by whether `agent_end` was seen in output before the goroutine exits.

**gsd binary path:** `$(which gsd)` = `/run/user/1000/fnm_multishells/.../bin/gsd` — this is a symlink in the fnm-managed PATH. The Go subprocess must inherit the parent process PATH so `gsd` resolves. Use `exec.LookPath("gsd")` at handler time to fail fast with a meaningful error if gsd is not in PATH.

## Existing Code and Patterns

- `internal/sse/broker.go` — `Broker.Publish(projectName string, evt Event)` — reuse directly; add `agent_log` and `agent_done` event types
- `internal/server/server.go:handleProjectTask` — pattern for `FindProjectByName` + `GetTask` + error handling; copy exactly for the agent handler
- `internal/server/server.go:handleProjectTasks GET` — bulk field assembly pattern; the auto-advance PUT needs the same GET-then-PUT pattern (D033)
- `internal/server/server_test.go:TestProjectEvents_SSE` — SSE test pattern: `httptest.NewServer` (not recorder), goroutine subscriber, `time.Sleep(50ms)` before trigger, `select` with 2s timeout
- `internal/server/server_test.go:newTestServerWithDB` — use this helper; agent tests don't need filesystem paths (unlike GSD file tests)
- `web/index.html:createTaskCard` — add "Run Agent" button here, mirroring the existing Send/Delete/Archive button pattern (createElement, stopPropagation, click handler)
- `web/index.html:openModal` — add agent log div here; use the clone/replaceChild pattern (D024) for the abort button listener
- `web/index.html:connectSSE` — add `agent_log` and `agent_done` branches to the existing `onmessage` handler

## Constraints

- **gsd binary must be in PATH** — subprocess inherits the server process's PATH. In production (systemd service), PATH may not include fnm shims. Use `exec.LookPath("gsd")` at handler start and return 503 with a clear error if not found.
- **`go:embed` bakes HTML at compile time** — every frontend change requires `go build ./...` + server restart (D034). No hot-reload available.
- **PUT auto-advance must include all task fields** — D033: `UpdateTask` always overwrites `title`/`description`/`status`. The auto-advance goroutine must GET the task first and re-send all existing field values plus `status: nextStatus`.
- **`sync.Map` key type** — use `int64` (taskID) as key, `context.CancelFunc` as value. Syntax: `var activeAgents sync.Map` on the `Server` struct. Load/Store/Delete are thread-safe.
- **One agent per task at a time** — if a task already has an active agent (key present in sync.Map), POST should return 409 Conflict. Prevents duplicate runs.
- **SSE event payload must include taskID** — the project SSE stream is shared by all tasks; the frontend must filter `agent_log` events by `task_id` in the payload to route them to the right modal/card.
- **SIGTERM vs SIGKILL** — `context.CancelFunc` from `exec.CommandContext` sends SIGKILL on cancel. This is fine for gsd (Node.js handles it). No graceful shutdown needed.
- **Abort races** — if the goroutine finishes (agent_end received) while the user hits Abort, the DELETE handler calls a cancel func that's already been called. `context.CancelFunc` is idempotent; no panic.
- **Status state machine** — only advance if current status is not already `done`. If task is already `done`, skip auto-advance (no PUT needed). Never wrap around.

## API Design

**New routes to register in `server.go:New()`:**
```go
s.mux.HandleFunc("POST /workspace/api/projects/{name}/tasks/{id}/agent", s.handleProjectTaskAgent)
s.mux.HandleFunc("DELETE /workspace/api/projects/{name}/tasks/{id}/agent", s.handleProjectTaskAgent)
```

**POST response:** `{"task_id": 5}` with 202 Accepted

**DELETE response:** 204 No Content (even if no agent is running — idempotent)

**SSE event types (published to existing project stream):**
```json
{"type":"agent_log","payload":{"task_id":5,"line":"...raw gsd stdout line..."}}
{"type":"agent_done","payload":{"task_id":5,"success":true,"exit_code":0}}
```

Note: `exit_code` in `agent_done` will be non-zero (signal) even on success. Frontend should use `success: true/false` field, not `exit_code`.

## Test Strategy

**Cannot spawn real gsd in tests** — too slow, requires auth, non-deterministic. Mock the subprocess with a Go helper binary or inline echo command.

Pattern: use `os.Executable()` trick or a `testHelper` env variable to make the test binary act as a fake gsd when invoked. Simpler alternative: set `s.agentCmd = "cat"` with a pre-written stdin pipe, or use a temp shell script. Cleanest approach for this codebase: set the agent command path via an exported field on Server, defaulting to `"gsd"`. In tests, point it at a small shell script that outputs known JSON lines and exits.

**Required tests:**
1. `TestProjectTaskAgent_Start` — POST starts agent; 202 returned; SSE `agent_log` event received within 2s
2. `TestProjectTaskAgent_Abort` — POST starts agent; DELETE returns 204; subsequent SSE delivers `agent_done` with success:false
3. `TestProjectTaskAgent_AutoAdvance` — POST on planning task; after agent_end, task status becomes in_progress (GET confirms)
4. `TestProjectTaskAgent_AlreadyRunning` — POST twice on same task; second POST returns 409

**Test fake gsd script (temp file, executable):**
```bash
#!/bin/sh
echo '{"type":"agent_start"}'
echo '{"type":"agent_end","messages":[]}'
sleep 100  # stays alive until SIGTERM
```

## Common Pitfalls

- **Reading stdout after cmd.Wait()** — `cmd.Wait()` closes stdout pipes. Read stdout in a goroutine that runs concurrently with the process; only call `cmd.Wait()` after the reader goroutine exits. Use `cmd.StdoutPipe()` + `bufio.Scanner`.
- **Goroutine leak on abort** — the stdout-reading goroutine exits when stdout is closed (which happens when the process is killed). `cmd.Wait()` in the goroutine drains the pipe. Always `defer cancel()` and `defer cmd.Wait()` to ensure cleanup.
- **context.CancelFunc stored before Start()** — store the cancel func in `sync.Map` BEFORE calling `cmd.Start()`, not after. Otherwise a concurrent DELETE could race with the Store.
- **Double-close on StdinPipe** — call `stdin.Close()` once after writing the prompt. Do not call it again. Track with a `sync.Once` if needed.
- **Modal refresh after auto-advance** — if `state.modalTaskId === taskId` when `agent_done` fires, re-call `openModal(taskId)` after `loadTasks()` so the user sees the updated status (per M002 implementation notes).
- **`agent_log` flooding** — gsd emits many events per turn (message_start, message_update x N, message_end). The frontend log panel should accumulate them; only `text_delta` events have human-readable content worth surfacing directly.

## Open Risks

- **gsd PATH in production** — fnm shims are in a user-specific path that systemd services may not have. If `exec.LookPath("gsd")` fails, the endpoint returns 503. Document this as a known limitation and provide a `--gsd-path` flag on the server for production deployments.
- **Large agent output** — gsd can emit megabytes of JSON for long runs. The SSE broker channel has cap=4 (slow clients are dropped). Long-running tasks will generate many `agent_log` events; the browser accumulates them all in the log div. Cap the visible log at the last N lines to avoid DOM growth.
- **Session persistence across restarts** — `gsd --no-session` avoids session files but extensions still load (MCPorter, Web search). Startup emits `extension_ui_request` notify events that appear in the log before `agent_start`. Frontend should filter or style these differently.
- **Concurrent agents across projects** — `sync.Map` is keyed by `int64` taskID which is globally unique (DB primary key). Multiple projects can each run one agent concurrently without collision.

## Skills Discovered

| Technology | Skill | Status |
|------------|-------|--------|
| Go subprocess management | Built-in `os/exec` — no skill needed | n/a |
| Go `sync.Map` | Standard library — no skill needed | n/a |

## Sources

- `gsd --mode rpc` protocol verified empirically: `printf '{"type":"prompt","message":"Reply with only: OK"}\n' | gsd --mode rpc --no-session` — observed full event stream including `agent_end`; process does not self-exit after `agent_end`
- `rpc-mode.js` source at `~/.local/share/fnm/.../gsd-pi/packages/pi-coding-agent/dist/modes/rpc/rpc-mode.js` — confirms `return new Promise(() => {})` keepalive pattern and `handleCommand` switch on `command.type`
- M002 ROADMAP implementation notes (§S05) — subprocess lifecycle, auto-advance PUT pattern, SSE broker reuse
- D033 (DECISIONS.md) — PUT must include all fields to avoid silent zero-out of title/description/status
- S01 boundary contract — task status state machine: `planning → in_progress → testing → done`
