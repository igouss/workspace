# S05: GSD Agent Integration — UAT

**Milestone:** M002
**Written:** 2026-03-14

## UAT Type

- UAT mode: mixed (live-runtime + human-experience)
- Why this mode is sufficient: Agent integration requires a real subprocess, live SSE streaming, and observable DOM state changes. Automated tests cover the backend lifecycle; human observation is required to confirm the visual running indicator, log streaming readability, and status column transition in the browser.

## Preconditions

1. Server running: `go run . --root ~/IdeaProjects` (or via systemd)
2. Browser open at `http://localhost:7690/workspace?project=workspace`
3. At least one task exists in the `planning` column (create one if needed via the quick-create form)
4. `gsd` binary is in PATH — run `which gsd` to confirm. If missing, S05's 503 path is still testable (see Edge Cases).
5. DevTools open: Network tab → Filter: `EventStream` (for SSE inspection); Console tab (for state inspection)
6. The workspace project directory exists at `~/IdeaProjects/workspace` (agent runs `gsd` with this as cwd)

## Smoke Test

Open the board. Every task card must show a `▶ Run` button in its action area with teal styling. If the button is absent, the frontend embed is stale — rebuild with `go build ./... && go run .`.

## Test Cases

### 1. Run Agent — Button and Running Indicator

1. Locate a task card in any column
2. Click `▶ Run` on the card
3. **Expected:** HTTP 202 received (no error alert). Button text changes to `⟳ Running`. A teal left border appears on the card. The button becomes inert (clicking again does nothing — debounce guard).

### 2. Log Streaming in Modal

1. After clicking `▶ Run` (Test 1), click anywhere on the running task card to open its detail modal
2. **Expected:** `#agent-section` div is visible (not hidden). `#agent-log` div contains live stdout lines from the gsd subprocess, appending in real time. Lines appear as plain text, monospace, in a scrollable container.
3. Scroll the log panel while new lines arrive
4. **Expected:** Scroll position is not forcibly locked to bottom — user can read earlier output freely.

### 3. Abort Running Agent

1. While the modal is open and agent is running (Test 2), click `⛔ Abort` (or `Abort`) button in the modal
2. **Expected:** HTTP 204 received. `#agent-section` becomes hidden. Teal left border disappears from the card. `state.agentRunning.size` in browser console returns 0.
3. Check DevTools EventStream
4. **Expected:** An `agent_done` event appears with `"success":false` and the correct `task_id`.

### 4. Log Persistence Across Modal Close/Reopen

1. Run agent on a task (Test 1). Let some log lines accumulate. Close the modal (click ×).
2. Reopen the same task's modal while agent is still running
3. **Expected:** `#agent-section` is still visible. `#agent-log` contains all previously accumulated lines — no log loss on modal reopen.
4. In browser console: `state.agentLogLines[TASK_ID]` — inspect array; should contain all seen lines up to the current point.

### 5. Auto-Advance on Agent Success

1. Create a task in the `planning` column. Note its title and ID (visible in modal URL or DevTools).
2. Click `▶ Run` on that task.
3. Wait for the agent to emit an `agent_end` JSON line in its stdout (gsd emits this on successful completion).
4. **Expected:** `agent_done` SSE event appears in DevTools EventStream with `"success":true`. The task card moves from `planning` to `in_progress` column — without any manual drag. If the modal was open, it refreshes to show the new status.
5. Reload the page
6. **Expected:** Task persists in `in_progress` column. The auto-advance was a real PUT (not client-side only).

### 6. SSE Stream Inspection (Terminal)

1. In a separate terminal, run:
   ```bash
   curl -N http://localhost:7690/workspace/api/projects/workspace/events | grep '"agent_'
   ```
2. Click `▶ Run` on a task in the browser.
3. **Expected:** `agent_log` lines stream to the terminal in real time. On abort or completion, an `agent_done` event appears. Format: `data: {"type":"agent_log","task_id":N,"line":"..."}`.

### 7. Double-POST Rejection (Conflict)

1. Click `▶ Run` on a task. Immediately (within the same second), open browser DevTools Console and run:
   ```javascript
   fetch('/workspace/api/projects/workspace/tasks/TASK_ID/agent', {method:'POST'})
     .then(r => r.json()).then(console.log)
   ```
   (Replace TASK_ID with the running task's ID)
2. **Expected:** Response is HTTP 409 with body `{"error":"agent already running"}`.
3. **Expected:** The card's running state is unchanged — still showing `⟳ Running`. No second agent process was spawned.

## Edge Cases

### Missing gsd Binary (503 Path)

1. Temporarily alias gsd to a nonexistent binary:
   ```javascript
   // Not directly testable in browser — verify via test suite instead
   // go test ./internal/server/... -run TestProjectTaskAgent_Start -v
   // The test uses AgentCmd = "/nonexistent/gsd" and asserts 503
   ```
2. Alternatively, confirm: `go test ./internal/server/... -count=1 -race -run TestProjectTaskAgent -v` — all 4 tests pass; the Start test's 503 assertion is the gsd-not-found check.

### Agent Done with Modal Closed

1. Click `▶ Run` on a task. Close the modal immediately.
2. Wait for the agent to complete (or abort it via a second terminal curl).
3. **Expected:** `loadTasks()` fires — the board refreshes. If success: the task moves columns. No modal opens automatically (modal was closed, not open).
4. Confirm: `state.modalTaskId` in console is null/undefined; no modal appeared.

### Log Line Cap (200 Lines)

1. If gsd emits more than 200 lines before completing:
2. **Expected:** `state.agentLogLines[taskId].length` never exceeds 200. Oldest lines are dropped (shift). The `#agent-log` DOM reflects only the last 200 lines.
3. (Verifiable in test if a fake gsd emitting 250 lines is used — current tests don't exercise this; inspect via console.)

### Task Already in Done Column

1. Create a task, drag it to `done`. Note its ID.
2. POST to the agent endpoint manually:
   ```bash
   curl -X POST http://localhost:7690/workspace/api/projects/workspace/tasks/TASK_ID/agent
   ```
3. Let it emit `agent_end` or wait for natural completion.
4. **Expected:** Task stays in `done` — `nextStatus("done")` returns `"done"`, no PUT is issued (auto-advance skipped). Verify via DevTools: no `task_updated` SSE event for this task after `agent_done`.

## Failure Signals

- `▶ Run` button absent on cards → frontend embed is stale; rebuild server
- Clicking `▶ Run` produces an alert "gsd not found in PATH" → gsd binary not installed or not in PATH for the server process
- `#agent-section` never appears after clicking Run and opening modal → state.agentRunning not populated; check network tab for 202 vs error response
- Log lines stop streaming mid-run → possible pipe closure; check SSE EventStream in DevTools for `agent_done{success:false}`
- Task does not advance after `agent_end` → check server logs for `runAgentGoroutine: UpdateTask` error; likely DB issue or task already in `done`
- 500 on POST → check server stderr for `cmd.Start` error; usually a cwd or permissions issue

## Requirements Proved By This UAT

- R017 (Agent Integration) — proved by Test Cases 1–6: real subprocess spawned, stdout streamed as SSE, task auto-advances on success, abort sends SIGTERM, 409 prevents double-run

## Not Proven By This UAT

- Real `gsd --mode rpc` protocol conformance — UAT uses whatever gsd binary is in PATH; if it doesn't emit `agent_end`, auto-advance won't fire. The fake-gsd test scripts are the authoritative protocol simulation.
- Concurrent multi-user agent runs (two different users running agents on different tasks simultaneously) — the sync.Map supports this but no multi-user UAT is scripted.
- Log line cap enforcement — requires a gsd run that emits 200+ lines; current UAT does not script this.

## Notes for Tester

- The `⟳ Running` text replaces `▶ Run` on the button — there is no separate running-state button; same element, updated text.
- Log lines in `#agent-log` are raw text nodes — no markdown rendering. Gsd output may include ANSI escapes which will render as literal characters.
- The `setTimeout(() => openModal(taskId), 50)` on agent_done/success means the modal refresh has a 50ms delay after `loadTasks()` completes — this is intentional to ensure the DOM has been updated before the modal re-reads task state.
- The benign `runAgentGoroutine: UpdateTask: sql: database is closed` log line may appear in server stdout during test runs — this is a test artifact (goroutine racing with DB cleanup) and does not appear in production.
- If running the server without `gsd` in PATH: Test Case 1 will show a browser alert "Error starting agent: 503" — this is correct behavior, not a bug.
