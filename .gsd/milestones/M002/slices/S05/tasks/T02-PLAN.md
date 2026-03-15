---
estimated_steps: 5
estimated_files: 1
---

# T02: Frontend Run Agent button, log panel, SSE handler

**Slice:** S05 — GSD Agent Integration
**Milestone:** M002

## Description

Wire the agent API into the UI. This task is purely additive — it does not touch any existing Go code. Every HTML change requires `go build ./...` + server restart (D034, `go:embed`).

The three user-visible surfaces: (1) a "▶ Run" button on task cards that starts the agent, (2) a log panel inside the card modal that accumulates streamed output, and (3) SSE handler branches that route `agent_log` and `agent_done` events to the right card/modal.

## Steps

1. **Add agent state to global state object.** In the `const state = { ... }` block, add `agentRunning: new Set()` (tracks taskIDs with active agents). This is the source of truth for running indicator rendering.

2. **Add "▶ Run" button to `createTaskCard`.** Following the existing button pattern (createElement, stopPropagation, click handler):
   - Create button with text `▶ Run`, class `card-btn card-btn--agent`
   - On click: if `state.agentRunning.has(t.id)` return early (debounce). Call `fetch(taskAgentURL, {method:'POST'})`. On 202: add `t.id` to `state.agentRunning`; add class `card--running` to the card element; update button text to `⟳ Running`. On 409: show brief `alert('Agent already running')`. On 503: `alert('gsd not found in PATH')`.
   - Add button to card action bar alongside existing archive/delete buttons.

3. **Add agent log panel to `openModal`.** Inside the modal structure:
   - Add `<div id="agent-section">` containing:
     - An "Abort" button (`#agent-abort-btn`) — use clone/replaceChild pattern (D024) on each `openModal` call before attaching the click listener. Click handler calls `fetch(taskAgentURL, {method:'DELETE'})`, then removes `t.id` from `state.agentRunning`.
     - A `<div id="agent-log">` with `style="max-height:200px;overflow-y:auto;font-family:monospace;font-size:12px;white-space:pre-wrap;background:#1a1a2e;color:#e0e0e0;padding:8px;border-radius:4px"`.
   - On `openModal(taskId)`: if `state.agentRunning.has(taskId)`, show `#agent-section`; otherwise hide it. Show Abort button only when running. The `#agent-log` div should be cleared (or preserved) on each open — preserve existing log lines by keying on `state.agentLogLines` object (map of taskId → lines array).

4. **Add SSE handler branches in `connectSSE` `onmessage`.** Parse `evt.data` as JSON. Add two new `if (parsed.type === ...)` branches:
   - `agent_log`: extract `payload.task_id` and `payload.line`. Accumulate in `state.agentLogLines[taskId]` array (cap at 200 lines: if length > 200, shift). If `state.modalTaskId === payload.task_id` and `#agent-log` is visible: append line as a text node + `\n` to `#agent-log`; scroll to bottom (`el.scrollTop = el.scrollHeight`).
   - `agent_done`: extract `payload.task_id` and `payload.success`. Remove `taskId` from `state.agentRunning`. Find the card element for this task and remove `card--running` class; reset button text to `▶ Run`. On `payload.success === true`: call `loadTasks()` (updates columns); if `state.modalTaskId === payload.task_id`, call `openModal(payload.task_id)` after a short `setTimeout(50ms)` to let loadTasks complete.

5. **Add CSS.** In the `<style>` block:
   ```css
   .card--running { border-left: 3px solid #00d4ff; }
   .card-btn--agent { background: #1a3a4a; color: #00d4ff; }
   .card-btn--agent:hover { background: #00d4ff; color: #000; }
   ```

After editing `web/index.html`, run `go build ./...` and restart the server.

## Must-Haves

- [ ] `▶ Run` button visible on all task cards
- [ ] Running indicator (`card--running` border) applied when agent starts, cleared on `agent_done`
- [ ] Modal shows `#agent-log` div when task has an active agent
- [ ] `agent_log` SSE events append to `#agent-log` only when modal for that task is open
- [ ] `agent_done` with `success:true` triggers `loadTasks()` + modal refresh if open
- [ ] Abort button calls DELETE endpoint; clears running state
- [ ] Log lines capped at 200 to prevent DOM growth
- [ ] `go build ./...` exits 0 after HTML edits

## Verification

```
go build ./...
# exits 0 — HTML is syntactically valid and embedded cleanly

# Browser UAT (server must be restarted after build):
# 1. Navigate to workspace board with a planning task
# 2. Click "▶ Run" on the task card → card gets teal left border, button text becomes "⟳ Running"
# 3. Open the task modal → #agent-log div visible, lines accumulating
# 4. Wait for agent_done → task moves to in_progress column, modal refreshes showing new status
# 5. Click "▶ Run" on same task while running → no duplicate (debounce) or 409 alert
```

## Inputs

- `web/index.html` — existing `createTaskCard`, `openModal`, `connectSSE` functions; D023 (createElement pattern); D024 (clone/replaceChild for listener dedup); D034 (go:embed — restart required)
- T01 expected output: POST/DELETE `/tasks/{id}/agent` endpoints, SSE `agent_log` and `agent_done` event shape with `payload.task_id`, `payload.line`, `payload.success`
- M002 impl notes: check `state.modalTaskId` before re-opening modal after auto-advance

## Observability Impact

**New signals introduced by this task:**

- `DevTools → Network → EventStream`: `agent_log` and `agent_done` events become visible in the SSE stream tab. Each `agent_log` event carries `{type:"agent_log", payload:{task_id:N, line:"..."}}` — inspectable in real time without reloading.
- `#agent-log` DOM element: accumulates stdout lines in the open modal. Contents are preserved in `state.agentLogLines[taskId]` across modal open/close cycles. Inspect via `state.agentLogLines` in the browser console.
- `state.agentRunning` Set: tracks which taskIDs have active agents. Inspect via browser console: `state.agentRunning`.
- Running indicator: `.card--running` CSS class on the task card element — visible left-border teal stripe. Absent = agent not running; present = agent in flight.
- Abort result: after clicking Abort, `#agent-section` hides and the card loses `card--running`. The backend emits `agent_done {success:false}` which the SSE handler processes.

**Failure state visibility:**
- Agent doesn't start (503): `alert('gsd not found in PATH')` — visible to user immediately.
- Double-click (409): `alert('Agent already running')` — debounce guard also prevents second POST.
- Agent exits without `agent_end` (crash): `agent_done {success:false}` received — card running indicator clears, no `loadTasks()` called. Log lines still in `state.agentLogLines`.
- `state.agentLogLines[taskId]` capped at 200 lines — inspect cap via `state.agentLogLines[id].length` in console.

## Expected Output

- `web/index.html` — `agentRunning` state, `agentLogLines` state, `▶ Run` button in `createTaskCard`, `#agent-section`/`#agent-log`/`#agent-abort-btn` in `openModal`, `agent_log`/`agent_done` branches in `connectSSE onmessage`, CSS for `.card--running` and `.card-btn--agent`
