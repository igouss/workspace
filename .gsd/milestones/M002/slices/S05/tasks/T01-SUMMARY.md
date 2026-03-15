---
id: T01
parent: S05
milestone: M002
provides:
  - POST /workspace/api/projects/{name}/tasks/{id}/agent — spawns gsd subprocess, streams stdout as agent_log SSE, auto-advances task status on agent_end
  - DELETE /workspace/api/projects/{name}/tasks/{id}/agent — idempotent abort via context cancel
  - nextStatus helper — planning→in_progress→testing→done
  - runAgentGoroutine — subprocess lifecycle, SSE fan-out, auto-advance GET+PUT
key_files:
  - internal/server/server.go
  - internal/server/server_test.go
key_decisions:
  - D036: AgentCmd string field (exported) on Server for test injection
  - D037: agent_end sentinel detection (not exit code) as success signal
  - D038: test scripts use `exec sleep 100` not `sleep 100` to avoid orphaned child holding pipe open
  - D039: cmd.WaitDelay = 10s safety net so cmd.Wait() never blocks forever
patterns_established:
  - Store cancel func in sync.Map BEFORE cmd.Start() to close the abort-start race window
  - context.Background() for agent subprocess (not request context) so HTTP disconnect doesn't kill the agent
  - defer LIFO ordering: cmd.Wait() first (registered last), then cancel(), then activeAgents.Delete()
observability_surfaces:
  - agent_log SSE event (type/task_id/line) on each stdout line — streamable via `curl -N .../events`
  - agent_done SSE event (type/task_id/success) on goroutine exit — success:false on abort/crash
  - log.Printf "handleProjectTaskAgent POST: ..." on all HTTP error paths (LookPath, FindProjectByName, GetTask, StdinPipe, StdoutPipe, Start)
  - log.Printf "runAgentGoroutine: ..." on auto-advance GetTask/UpdateTask errors
  - 503 JSON {"error":"gsd not in PATH"} inspectable via curl
  - 409 JSON {"error":"agent already running"} on double-POST
duration: ~45m
verification_result: passed
completed_at: 2026-03-14
blocker_discovered: false
---

# T01: Backend subprocess management, SSE streaming, and auto-advance

**Added POST/DELETE agent routes with subprocess spawning, SSE streaming, agent_end sentinel detection, and task status auto-advance.**

## What Happened

Extended `Server` struct with `activeAgents sync.Map` (keyed by int64 taskID, value context.CancelFunc) and `AgentCmd string` (exported, default `"gsd"`). Registered POST and DELETE routes for `/workspace/api/projects/{name}/tasks/{id}/agent` in `New()`.

`handleProjectTaskAgentPost` does the full guard sequence (LookPath → 503, FindProjectByName → 404, GetTask → 404, activeAgents.Load → 409), builds `exec.CommandContext(context.Background(), ...)` with `cmd.Dir = proj.Path` and `cmd.WaitDelay = 10s`, stores the cancel func in `activeAgents` BEFORE `cmd.Start()`, writes the task title+description as a JSON prompt to stdin, closes stdin, and launches `runAgentGoroutine`.

`runAgentGoroutine` scans stdout line by line, publishing `agent_log` SSE on each. On `"agent_end"` substring detection, sets `sawAgentEnd=true`, calls cancel (SIGKILL via CommandContext), breaks. After the loop, publishes `agent_done` with `success: sawAgentEnd`. On success, GET+PUT auto-advance (D033 pattern: all fields preserved) to `nextStatus(task.Status)` if not already `done`; publishes `task_updated` SSE.

`handleProjectTaskAgentDelete` is idempotent — calls cancel if present, always returns 204.

## Verification

```
go test ./internal/server/... -count=1 -race -run TestProjectTaskAgent -v
# --- PASS: TestProjectTaskAgent_Start (0.08s)
# --- PASS: TestProjectTaskAgent_Abort (0.13s)
# --- PASS: TestProjectTaskAgent_AutoAdvance (0.09s)
# --- PASS: TestProjectTaskAgent_AlreadyRunning (0.04s)

go test ./... -count=1 -race
# all packages green, 0 races

go build ./...
# exits 0
```

Failure path verification (from test assertions):
- 503 JSON body `{"error":"gsd not in PATH"}` when AgentCmd is nonexistent
- 409 JSON body `{"error":"agent already running"}` on double-POST (TestProjectTaskAgent_AlreadyRunning)
- `agent_done {success:false}` published on abort (TestProjectTaskAgent_Abort)

## Diagnostics

```bash
# Stream agent events live
curl -N http://localhost:PORT/workspace/api/projects/NAME/events | grep '"agent_'

# Inspect running agents (no debug endpoint, but visible in race-detector output)
# agent_done.success field tells you whether agent_end was seen before goroutine exit
```

Log lines visible with `-v` test output:
- `handleProjectTaskAgent POST: LookPath ...` on 503
- `handleProjectTaskAgent POST: cmd.Start ...` on 500
- `runAgentGoroutine: UpdateTask ...` on auto-advance failure

## Deviations

- Field name: `AgentCmd` (exported) vs `agentCmd` (lowercase) in D036. Exported is required since tests are in `server_test` package; D036 itself notes "Exported field is acceptable."
- Added `cmd.WaitDelay = 10 * time.Second` (not in plan) — required to prevent cmd.Wait() blocking forever if a subprocess's child holds the stdout pipe open (D039).
- Added `time` to server.go imports for WaitDelay.
- Fake gsd scripts use `exec sleep 100` (not plain `sleep 100`) — plain sleep forks a child that holds the pipe open after sh is SIGKILL'd, causing scanner.Scan() to block forever in tests (D038).

## Known Issues

- Goroutine from TestProjectTaskAgent_Start logs `runAgentGoroutine: UpdateTask 1: UpdateTask: exec: sql: database is closed` — the background goroutine races with t.Cleanup(). Benign (logged, not panicked), test passes. The issue is inherent to testing long-running goroutines with cleanup-closed DBs; can be fixed with a coordinated shutdown in the test if needed.

## Files Created/Modified

- `internal/server/server.go` — new imports (bufio, context, io, os/exec, sync, time), AgentCmd/activeAgents fields, two route registrations, nextStatus helper, handleProjectTaskAgent, handleProjectTaskAgentPost, handleProjectTaskAgentDelete, runAgentGoroutine
- `internal/server/server_test.go` — newAgentTestServer helper, writeFakeGSD helper, successGSD/sleepGSD constants, TestProjectTaskAgent_Start, TestProjectTaskAgent_Abort, TestProjectTaskAgent_AutoAdvance, TestProjectTaskAgent_AlreadyRunning
- `.gsd/milestones/M002/slices/S05/S05-PLAN.md` — preflight fix: added failure-path diagnostics to Verification block
- `.gsd/DECISIONS.md` — appended D038 (exec sleep in tests) and D039 (WaitDelay safety net)
