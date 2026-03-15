# S05: GSD Agent Integration

**Goal:** A "Run Agent" button on kanban task cards spawns `gsd --mode rpc --no-session` in the project directory, streams JSON-line output live into a log panel inside the card modal, and auto-advances the task to the next status column on success.
**Demo:** Click "Run Agent" on a planning task in the workspace project. The card gains a running indicator. The modal log panel fills with gsd stdout. On `agent_end`, the task moves to `in_progress` without manual intervention.

## Must-Haves

- POST `/workspace/api/projects/{name}/tasks/{id}/agent` spawns gsd with the task title+description as the prompt, returns 202
- DELETE `/workspace/api/projects/{name}/tasks/{id}/agent` sends SIGTERM (via context cancel), returns 204
- Second POST on an already-running task returns 409 Conflict
- SSE publishes `agent_log` events (with `task_id`) for each stdout line and `agent_done` (with `success`, `task_id`) when the goroutine exits
- Success detected by `agent_end` JSON sentinel in stdout — NOT by exit code (gsd exits non-zero after SIGTERM)
- On success: GET task, PUT with all existing fields plus next status (D033 pattern); skip if already `done`
- `Run Agent` button visible on task cards; clicking it starts the agent and shows a running indicator
- Card modal shows a scrollable log div accumulating `agent_log` lines filtered by `task_id`
- Abort button in modal calls DELETE and clears running state
- On `agent_done` with success: `loadTasks()` + re-open modal if it was open (per M002 impl notes)
- `go test ./... -count=1 -race` passes; `go build ./...` exits 0

## Proof Level

- This slice proves: integration — real subprocess (fake gsd script) spawned, stdout read, SSE published, task status updated via PUT
- Real runtime required: yes (subprocess, SSE, HTTP)
- Human/UAT required: yes (visual confirmation of button, log streaming, status auto-advance in browser)

## Verification

```
go test ./internal/server/... -count=1 -race -run "TestProjectTaskAgent"
# PASS: TestProjectTaskAgent_Start, TestProjectTaskAgent_Abort, TestProjectTaskAgent_AutoAdvance, TestProjectTaskAgent_AlreadyRunning

go test ./... -count=1 -race
# all packages green, 0 races

go build ./...
# exits 0

# Browser UAT: click Run Agent on a planning task; log panel streams; task advances to in_progress

# Failure-path diagnostics (verifiable during test runs):
# 1. agent_done success:false is published on abort — captured by TestProjectTaskAgent_Abort
# 2. 503 JSON body {"error":"gsd not in PATH"} when AgentCmd is a nonexistent binary
# 3. 409 JSON body {"error":"agent already running"} on double-POST — captured by TestProjectTaskAgent_AlreadyRunning
# 4. log.Printf lines on LookPath/Start failures visible in test -v output
# 5. curl -N http://localhost:PORT/workspace/api/projects/NAME/events | grep agent_done  (runtime inspection)
```

## Observability / Diagnostics

- Runtime signals: `log.Printf "handleProjectTaskAgent POST: ..."` on all error paths; `agent_log` and `agent_done` SSE events visible in DevTools EventSource
- Inspection surfaces: `curl -N .../events` — watch agent_log/agent_done stream in real time; browser DevTools → Network → EventStream tab
- Failure visibility: `agent_done` payload carries `success: false` on abort/crash; `log.Printf` on exec.LookPath failure (503); on GET/PUT auto-advance failure (500 logged but agent run already complete)
- Redaction constraints: task title/description may contain sensitive text but is already in DB; no new PII surface

## Integration Closure

- Upstream surfaces consumed: `sse.Broker.Publish` (M001/S05); `db.GetTask` + `db.UpdateTask` for auto-advance (S01); `db.FindProjectByName` for project path (all handlers); `kanban` status constants for `nextStatus`
- New wiring introduced: two new routes registered in `server.go:New()`; `activeAgents sync.Map` and `agentCmd string` fields on `Server` struct
- What remains before milestone is truly usable end-to-end: nothing — S05 is the terminal slice of M002

## Tasks

- [x] **T01: Backend subprocess management, SSE streaming, and auto-advance** `est:45m`
  - Why: The entire agent lifecycle lives here — spawning gsd, streaming output as SSE, detecting success via `agent_end`, aborting via SIGTERM, and auto-advancing task status
  - Files: `internal/server/server.go`, `internal/server/server_test.go`
  - Do: Add `activeAgents sync.Map` and `agentCmd string` (default `"gsd"`) to `Server` struct and `New()`. Register POST and DELETE routes for `/tasks/{id}/agent`. Implement `handleProjectTaskAgent`: POST path does `exec.LookPath(s.agentCmd)` (503 on fail), checks sync.Map for existing run (409), builds `exec.CommandContext`, stores cancel func in sync.Map BEFORE `cmd.Start()`, writes prompt JSON to stdin and closes stdin, launches goroutine that reads stdout with `bufio.Scanner` — publishes `agent_log` SSE events, watches for `{"type":"agent_end"}` substring, calls cancel on `agent_end` detection, calls `cmd.Wait()`, removes from sync.Map, publishes `agent_done` SSE with `success` bool; if success and current status ≠ done, GET task then PUT all fields plus next status. DELETE path: load+call cancel from sync.Map, return 204. Add `nextStatus(s string) string` helper. Write 4 tests using a fake gsd shell script (written to t.TempDir(), made executable): Start (202 + agent_log SSE within 2s), Abort (204 + agent_done success:false), AutoAdvance (planning task moves to in_progress), AlreadyRunning (409 on second POST).
  - Verify: `go test ./internal/server/... -count=1 -race -run TestProjectTaskAgent` — 4 PASS
  - Done when: all 4 tests pass under race detector; `go build ./...` exits 0

- [x] **T02: Frontend Run Agent button, log panel, SSE handler** `est:35m`
  - Why: The user-facing surface — the button, running indicator, log panel in modal, and SSE event wiring that connects the backend to the UI
  - Files: `web/index.html`
  - Do: Add `agentRunning` set (or object keyed by taskID) to state. In `createTaskCard`, add "▶ Run" button that calls POST `.../agent`; on success adds taskID to `agentRunning`, updates card DOM to show running indicator CSS class. In `openModal`, add `#agent-log` div (scrollable, monospace, capped at last 200 lines) and an "Abort" button (uses clone/replaceChild D024 pattern) that calls DELETE `.../agent` and clears running state. In `connectSSE onmessage`: add branch for `agent_log` — parse `payload.task_id` and `payload.line`, append to `#agent-log` if modal is open for that task; add branch for `agent_done` — clear running indicator on card, on `success: true` call `loadTasks()` then if `state.modalTaskId === payload.task_id` re-call `openModal(payload.task_id)`. Restart server after edit (`go build ./...` + `go run .`).
  - Verify: `go build ./...` exits 0. Browser: Run Agent button visible on cards; clicking shows running indicator; modal log accumulates lines; on agent_done the task column updates.
  - Done when: `go build ./...` clean; browser UAT confirms button → indicator → log → status advance

## Files Likely Touched

- `internal/server/server.go`
- `internal/server/server_test.go`
- `web/index.html`
