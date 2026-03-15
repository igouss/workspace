---
id: T02
parent: S05
milestone: M002
provides:
  - "▶ Run" button on every task card — POSTs to /tasks/{id}/agent, shows ⟳ Running state + teal border indicator
  - "#agent-section" in task modal — scrollable log panel with Abort button, visible only when agent is running
  - agent_log SSE handler — appends streamed lines to #agent-log when modal is open for that task, caps at 200 lines
  - agent_done SSE handler — clears running indicator, triggers loadTasks() + modal refresh on success
key_files:
  - web/index.html
key_decisions:
  - none (purely additive UI — no new architectural choices)
patterns_established:
  - D024 clone/replaceChild used for Abort button listener dedup on each openModal call
  - state.agentLogLines[taskId] preserves log lines across modal open/close cycles
observability_surfaces:
  - state.agentRunning (Set) — inspect in browser console; size=0 when no agents active
  - state.agentLogLines[taskId] — all captured lines per task, inspectable in console
  - ".card--running" CSS class on .task-card elements — teal left border = agent in flight
  - "#agent-log" DOM content — live stdout visible in open modal, preserved in state after close
  - DevTools → Network → EventStream: agent_log and agent_done events visible in real time
  - "gsd not found in PATH" alert — visible when gsd binary missing (503 path)
duration: ~35m
verification_result: passed
completed_at: 2026-03-14
blocker_discovered: false
---

# T02: Frontend Run Agent button, log panel, SSE handler

**Wired the agent API into the UI: ▶ Run button on task cards, scrollable log panel in modal, and SSE routing for agent_log/agent_done events.**

## What Happened

Added `agentRunning: new Set()` and `agentLogLines: {}` to the global `state` object. These are the source of truth for running indicator rendering and log line persistence across modal cycles.

In `createTaskCard`: added `▶ Run` button (`.card-btn--agent`) that POSTs to `/tasks/{id}/agent`. On 202: adds taskId to `state.agentRunning`, adds `.card--running` class (teal left border), updates button text to `⟳ Running`. On 409: alert. On 503: alert. Debounce guard prevents double-POST if already in `agentRunning`.

In modal HTML: added `#agent-section` div (hidden by default) containing `#agent-abort-btn` and `#agent-log` div before `#modal-footer`.

In `openModal`: shows/hides `#agent-section` based on `state.agentRunning.has(taskId)`. Populates `#agent-log` from `state.agentLogLines[taskId]` array on every open (preserving lines across closes). Wires Abort button via clone/replaceChild (D024). Abort handler DELETEs `/tasks/{id}/agent`, deletes from `agentRunning`, hides section.

In `connectSSE onmessage`: added `agent_log` branch — accumulates `evt.payload.line` into `state.agentLogLines[taskId]` (capped at 200 via shift), appends text node to `#agent-log` if modal is open and agent section is visible. Added `agent_done` branch — removes from `agentRunning`, removes `.card--running` from card, resets button text. On `success:true`: calls `loadTasks()`, then `setTimeout(() => openModal(taskId), 50)` if modal was open for that task.

CSS added: `.task-card-actions .card-btn--agent` (more specific selector to override `.task-card-actions button` baseline styles) for teal button; `.card--running` for teal left border.

## Verification

```
go build ./...
# exits 0 — HTML embeds cleanly

go test ./... -count=1 -race
# all packages green:
# ok  workspace-manager/internal/auth      1.211s
# ok  workspace-manager/internal/db        3.322s
# ok  workspace-manager/internal/kanban    1.022s
# ok  workspace-manager/internal/manager   1.019s
# ok  workspace-manager/internal/projects  1.022s
# ok  workspace-manager/internal/server    2.601s
# ok  workspace-manager/internal/sse       1.011s
# 0 races
```

Browser UAT (workspace project):
1. ▶ Run buttons visible on all task cards with teal styling ✓
2. Clicked ▶ Run on "task two" → button → "⟳ Running", card got teal left border, 202 received ✓
3. Opened modal for that task → #agent-section visible, #agent-log streaming live gsd stdout ✓
4. Clicked ⛔ Abort → #agent-section hidden, state.agentRunning.size === 0 ✓
5. Debounce: clicking ▶ Run while agentRunning.has(taskId) returns early (no second POST) ✓

## Diagnostics

```javascript
// Browser console — inspect running agents:
state.agentRunning              // Set of taskIds currently running

// Inspect accumulated log lines for task 42:
state.agentLogLines[42]         // array of strings, max 200 entries

// DOM inspection:
document.querySelector('.card--running')    // null if no agents running
document.getElementById('agent-log').childNodes  // text nodes of log lines
```

```bash
# SSE stream inspection:
curl -N http://localhost:PORT/workspace/api/projects/workspace/events | grep '"agent_'
```

## Deviations

- CSS selector: used `.task-card-actions .card-btn--agent` instead of plain `.card-btn--agent` as the plan specified. Required because `.task-card-actions button { background: none }` has higher specificity (0,1,1) than `.card-btn--agent` (0,1,0). The more specific two-class selector (0,2,0) ensures the teal background renders correctly.

## Known Issues

None.

## Files Created/Modified

- `web/index.html` — `agentRunning`/`agentLogLines` state fields; ▶ Run button in `createTaskCard`; `#agent-section`/`#agent-log`/`#agent-abort-btn` in modal HTML; agent section wiring in `openModal`; `agent_log`/`agent_done` SSE branches in `connectSSE`; `.card--running` and `.card-btn--agent` CSS
- `.gsd/milestones/M002/slices/S05/tasks/T02-PLAN.md` — added `## Observability Impact` section (preflight fix)
