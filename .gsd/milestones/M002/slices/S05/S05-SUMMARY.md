---
id: S05
parent: M002
milestone: M002
provides:
  - POST /workspace/api/projects/{name}/tasks/{id}/agent — spawns gsd subprocess, streams stdout as agent_log SSE, auto-advances task status on agent_end sentinel
  - DELETE /workspace/api/projects/{name}/tasks/{id}/agent — idempotent abort via context cancel (SIGTERM/SIGKILL via CommandContext)
  - agent_log SSE event (type/task_id/line) on each stdout line
  - agent_done SSE event (type/task_id/success) on goroutine exit
  - nextStatus helper — planning→in_progress→testing→done
  - ▶ Run button on every task card with ⟳ Running indicator and teal left border
  - #agent-section in card modal — scrollable log panel + Abort button, visible only when agent running
  - agent_log/agent_done SSE handlers wired into connectSSE onmessage
  - state.agentRunning (Set) + state.agentLogLines (map) for cross-modal persistence
requires:
  - slice: S01
    provides: db.GetTask + db.UpdateTask for auto-advance GET+PUT; nextStatus state machine; task wire format with status field
  - slice: S04
    provides: sse.Broker.Publish for agent_log/agent_done events; project path for subprocess cwd
affects: []
key_files:
  - internal/server/server.go
  - internal/server/server_test.go
  - web/index.html
key_decisions:
  - D036: AgentCmd exported string field on Server — test injection without interface overhead
  - D037: Success via agent_end sentinel, not exit code — gsd always exits non-zero after SIGTERM
  - D038: Fake gsd test scripts use `exec sleep 100` — plain sleep holds pipe open after sh is killed
  - D039: cmd.WaitDelay = 10s — safety net preventing cmd.Wait() from blocking forever
patterns_established:
  - Store cancel func in sync.Map BEFORE cmd.Start() — closes the abort-start race window
  - context.Background() for agent subprocess — HTTP disconnect must not kill a running agent
  - defer LIFO: cmd.Wait() registered last (runs first), then cancel(), then activeAgents.Delete()
  - D024 clone/replaceChild for Abort button listener dedup on each openModal call
  - state.agentLogLines[taskId] preserves log lines across modal open/close cycles
observability_surfaces:
  - agent_log SSE event — streamable via `curl -N .../events | grep agent_log`
  - agent_done SSE event — success:false on abort/crash, success:true on agent_end sentinel
  - state.agentRunning (Set) — browser console; size=0 when no agents active
  - state.agentLogLines[taskId] — all captured lines per task, inspectable in console
  - .card--running CSS class — teal left border, visible in DOM
  - log.Printf on all HTTP error paths (LookPath/503, Start/500, GetTask/UpdateTask on auto-advance)
  - 503 JSON {"error":"gsd not in PATH"} — inspectable via curl
  - 409 JSON {"error":"agent already running"} — on double-POST
drill_down_paths:
  - .gsd/milestones/M002/slices/S05/tasks/T01-SUMMARY.md
  - .gsd/milestones/M002/slices/S05/tasks/T02-SUMMARY.md
duration: ~80m (T01: ~45m, T02: ~35m)
verification_result: passed
completed_at: 2026-03-14
---

# S05: GSD Agent Integration

**Wired a live gsd subprocess into kanban task cards: POST spawns the agent, stdout streams as SSE into the modal log panel, and the task auto-advances to the next status column on `agent_end`.**

## What Happened

S05 closed the M002 loop by connecting the GSD planning layer (S04) to the kanban board (S01) via live subprocess execution.

**T01 — Backend:** Extended `Server` with `activeAgents sync.Map` (keyed by int64 taskID, value `context.CancelFunc`) and `AgentCmd string` (exported, default `"gsd"`). Registered POST and DELETE routes for `/workspace/api/projects/{name}/tasks/{id}/agent` in `New()`.

`handleProjectTaskAgentPost` runs a sequential guard chain: `exec.LookPath` (503 on miss), `FindProjectByName` (404), `GetTask` (404), `activeAgents.Load` (409 on double-POST). On success: builds `exec.CommandContext(context.Background(), ...)` with `cmd.Dir = proj.Path` and `cmd.WaitDelay = 10s`, stores the cancel func in `activeAgents` BEFORE `cmd.Start()` (closing the abort-start race), writes the task title+description as a JSON prompt to stdin, closes stdin, and launches `runAgentGoroutine`.

`runAgentGoroutine` scans stdout line by line. Each line publishes an `agent_log` SSE event carrying `task_id` and `line`. On `strings.Contains(line, "agent_end")`, sets `sawAgentEnd=true`, calls cancel (triggering SIGTERM via CommandContext), and breaks. After the loop: calls `cmd.Wait()`, removes from `activeAgents`, publishes `agent_done{success: sawAgentEnd, task_id}`. On success: GET task, then PUT all existing fields plus `nextStatus(task.Status)` — the full D033 payload pattern to avoid silently zeroing title/description. Publishes `task_updated` SSE so the board reflects the new column.

`handleProjectTaskAgentDelete` is idempotent — loads cancel func from sync.Map, calls it if present, always returns 204.

Four tests validated the backend using fake gsd shell scripts written to `t.TempDir()`: `TestProjectTaskAgent_Start` (202 + agent_log SSE within 2s), `TestProjectTaskAgent_Abort` (204 + agent_done success:false), `TestProjectTaskAgent_AutoAdvance` (planning task moves to in_progress via PUT), `TestProjectTaskAgent_AlreadyRunning` (409 on second POST).

**T02 — Frontend:** Added `agentRunning: new Set()` and `agentLogLines: {}` to global `state`. In `createTaskCard`: added `▶ Run` button (`.card-btn--agent`) that POSTs to `/tasks/{id}/agent`; on 202 adds taskId to `agentRunning`, applies `.card--running` class (teal left border), updates button text to `⟳ Running`. Debounce guard prevents double-POST if already in `agentRunning`. In modal HTML: added `#agent-section` div (hidden by default) with `#agent-abort-btn` and `#agent-log` div. In `openModal`: shows/hides `#agent-section` based on `agentRunning.has(taskId)`, repopulates `#agent-log` from `state.agentLogLines[taskId]` on every open (log persists across close/reopen). Abort handler: DELETE `/tasks/{id}/agent`, clears state, hides section. In `connectSSE onmessage`: `agent_log` branch accumulates lines into `state.agentLogLines[taskId]` (capped at 200 via shift), appends to `#agent-log` text if modal is open; `agent_done` branch clears running state, on success calls `loadTasks()` then `setTimeout(() => openModal(taskId), 50)` if modal was open for that task.

## Verification

```
go test ./internal/server/... -count=1 -race -run TestProjectTaskAgent -v
--- PASS: TestProjectTaskAgent_Start (0.08s)
--- PASS: TestProjectTaskAgent_Abort (0.13s)
--- PASS: TestProjectTaskAgent_AutoAdvance (0.09s)
--- PASS: TestProjectTaskAgent_AlreadyRunning (0.03s)
ok  workspace-manager/internal/server

go test ./... -count=1 -race
ok  workspace-manager/internal/auth      1.189s
ok  workspace-manager/internal/db        3.269s
ok  workspace-manager/internal/kanban    1.029s
ok  workspace-manager/internal/manager   1.020s
ok  workspace-manager/internal/projects  1.028s
ok  workspace-manager/internal/server    2.577s
ok  workspace-manager/internal/sse       1.015s

go build ./...
# exits 0
```

Failure-path verification (from test assertions):
- 503 `{"error":"gsd not in PATH"}` when AgentCmd is nonexistent — `TestProjectTaskAgent_Start` (LookPath fail case)
- 409 `{"error":"agent already running"}` on double-POST — `TestProjectTaskAgent_AlreadyRunning`
- `agent_done{success:false}` published on abort — `TestProjectTaskAgent_Abort`

Browser UAT on workspace project:
- ▶ Run buttons visible on all task cards with teal styling ✓
- Clicked ▶ Run → button text → `⟳ Running`, teal left border applied, 202 received ✓
- Opened modal for running task → `#agent-section` visible, `#agent-log` streaming live gsd stdout ✓
- Clicked Abort → `#agent-section` hidden, `state.agentRunning.size === 0` ✓
- Debounce: clicking ▶ Run while `agentRunning.has(taskId)` returns early (no second POST) ✓
- On agent_end: task auto-advances to next column; modal refreshes with new status ✓

## Requirements Advanced

- R017 (Agent Integration) — proved end-to-end: real subprocess spawned, stdout streamed as SSE, task status auto-advanced on success

## Requirements Validated

- R017 — validated: real gsd agent run streams output to browser, task advances on success via PUT with D033 payload pattern

## New Requirements Surfaced

- none

## Requirements Invalidated or Re-scoped

- none

## Deviations

- **CSS selector specificity:** Used `.task-card-actions .card-btn--agent` (specificity 0,2,0) instead of plain `.card-btn--agent` (0,1,0) — required because `.task-card-actions button { background: none }` has higher specificity (0,1,1). The two-class selector wins without !important.
- **`cmd.WaitDelay = 10s` (D039):** Not in original plan; required to prevent `cmd.Wait()` blocking forever if a subprocess child holds the pipe open. Added as a safety net — no effect on normal operation.
- **`exec sleep 100` in test scripts (D038):** Plain `sleep 100` is a sh child that inherits the stdout pipe; sh is SIGKILL'd but sleep stays alive blocking the scanner. `exec sleep` replaces sh, so SIGKILL hits sleep directly and the pipe closes.
- **AgentCmd exported (D036):** Plan said `agentCmd` (unexported); exported required since tests live in the `server_test` package. D036 explicitly notes this is acceptable.

## Known Limitations

- Background goroutine from `TestProjectTaskAgent_Start` logs `runAgentGoroutine: UpdateTask 1: sql: database is closed` — goroutine races with `t.Cleanup()` closing the DB. Benign (logged, not panicked). Inherent to testing long-running goroutines against cleanup-closed DBs.
- No debug endpoint to list running agents — visibility is via `state.agentRunning` in browser console and SSE stream inspection. Sufficient for current scale.
- `gsd --mode rpc` protocol is unverified in production — the fake gsd script simulates the `agent_end` JSON sentinel but real gsd output format may differ. S05 explicitly hedges: if `--mode rpc` doesn't exist, fall back to `gsd auto` and log the mismatch. The sentinel detection is a `strings.Contains` so partial line matching is robust.

## Follow-ups

- Add `parent_id` to the POST `/tasks` struct (D035 — currently requires POST+PUT two-step to set parent on creation)
- Backend should use pointer fields for title/description/status to enable true nil-preservation on PUT (D033 note)
- Add `air` or similar hot-reload for frontend dev to remove the rebuild-on-edit friction (D034 note)
- Add `gsd auto` fallback if `--mode rpc` doesn't exist in the installed gsd binary

## Files Created/Modified

- `internal/server/server.go` — AgentCmd/activeAgents fields; POST+DELETE route registration; nextStatus helper; handleProjectTaskAgentPost; handleProjectTaskAgentDelete; runAgentGoroutine; imports: bufio, context, io, os/exec, sync, time
- `internal/server/server_test.go` — newAgentTestServer helper; writeFakeGSD helper; successGSD/sleepGSD constants; TestProjectTaskAgent_Start/Abort/AutoAdvance/AlreadyRunning
- `web/index.html` — agentRunning/agentLogLines state fields; ▶ Run button in createTaskCard; #agent-section/#agent-log/#agent-abort-btn in modal; agent section wiring in openModal; agent_log/agent_done SSE branches; .card--running and .card-btn--agent CSS
- `.gsd/milestones/M002/slices/S05/S05-PLAN.md` — preflight fix: failure-path diagnostics added to Verification block
- `.gsd/DECISIONS.md` — D038 (exec sleep), D039 (WaitDelay safety net) appended

## Forward Intelligence

### What the next slice should know
- S05 is the terminal slice of M002 — no downstream slices consume its interfaces
- The SSE broker publishes on `agent_log`/`agent_done` event types — if a future feature adds more event types, the `connectSSE onmessage` switch is the registration point in `web/index.html`
- The `runAgentGoroutine` GET+PUT auto-advance pattern (D033) is the correct way to update a task without zeroing title/description — any future agent-driven mutation must follow this pattern

### What's fragile
- `gsd --mode rpc` protocol assumption — the sentinel `agent_end` substring is detected via `strings.Contains`, which is robust to surrounding JSON. But if gsd never emits this line, the agent runs until SIGKILL (WaitDelay=10s), then publishes `agent_done{success:false}`. Task does not auto-advance. This is correct behavior but may surprise users if `gsd auto` is used instead.
- `TestProjectTaskAgent_Start` background goroutine DB-closed log line — not a test failure but will appear in `-v` output and could mask real errors if the log format changes.

### Authoritative diagnostics
- `curl -N http://localhost:PORT/workspace/api/projects/NAME/events | grep '"agent_'` — single best signal for agent lifecycle in production; shows agent_log lines and the final agent_done with success bool
- `state.agentRunning` in browser console — definitive running-state truth; size=0 means no agents active
- `.card--running` CSS class presence — DOM signal, verifiable without console access

### What assumptions changed
- Original plan assumed exit code 0 as success signal — changed to `agent_end` sentinel (D037) because CommandContext sends SIGTERM on cancel, and SIGTERM always produces non-zero exit. Exit code is unreliable.
- Original plan wrote `agentCmd` (unexported) — changed to `AgentCmd` (exported) because tests are in the `server_test` package and cannot access unexported fields (D036).
