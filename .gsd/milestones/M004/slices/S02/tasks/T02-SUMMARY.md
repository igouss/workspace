---
id: T02
parent: S02
milestone: M004
provides:
  - useAgentWS(projectName, taskId) hook in web/src/hooks/useAgentWS.ts
  - activeChatTask signal in state.ts
  - bottomPanelTab signal in state.ts
key_files:
  - web/src/hooks/useAgentWS.ts
  - web/src/state.ts
key_decisions:
  - Signals created via useRef once per hook instance — stable across re-renders without signal recreation
  - sendRef pattern for stable send() callback that never closes over stale WebSocket
  - WS onclose handler nulled during cleanup to prevent reconnect-during-teardown race
  - History load failure is silently swallowed (non-fatal) — chat UI works without seed
  - message_end uses evt.message.content array (text blocks only) not pendingDelta as source of truth
patterns_established:
  - useRef(signal(...)) pattern for stable per-hook-instance signals that survive re-renders
  - WS reconnect: 3s timer in onclose, cancelled on destroy; onerror delegates to onclose
observability_surfaces:
  - connected.value boolean signal — inspect in Preact devtools or window.__signals
  - agentRunning.value Set — updated on agent_start/agent_end; drives card--running CSS
  - Browser DevTools Network→WS tab shows frames and close codes
duration: 25m
verification_result: passed
completed_at: 2026-03-16
blocker_discovered: false
---

# T02: `useAgentWS` hook + state signals

**Added `useAgentWS` hook (WS per task, seed from REST, signal-stable reconnect) and two new state signals (`activeChatTask`, `bottomPanelTab`) — `npm run build` exits 0, zero warnings.**

## What Happened

Added `activeChatTask = signal<Task | null>(null)` and `bottomPanelTab = signal<'chat' | 'terminal'>('terminal')` to `state.ts` for downstream ChatPanel and bottom panel wiring (T03/T04).

Built `useAgentWS(projectName, taskId)` in `web/src/hooks/useAgentWS.ts`:

- **Signal stability**: All three signals (`messages`, `pendingDelta`, `connected`) are created once via `useRef(signal(...))` and never recreated across re-renders. This avoids O(n²) stale-signal thrash.
- **Seed**: On mount, calls `getComments()` via REST and maps `Comment[]` → `ChatMessage[]`. Failure is silently swallowed; hook still opens WS.
- **WS lifecycle**: Opens to `/workspace/api/projects/{name}/tasks/{id}/agent/ws` with `ws:`/`wss:` derived from `window.location.protocol`. On close: schedules 3s reconnect unless `destroyed` flag is set. On unmount: sets `destroyed`, cancels reconnect timer, nulls `ws.onclose` before closing to prevent reconnect race.
- **Event dispatch**: `agent_start` → add to `agentRunning` (replace Set); `agent_end` → remove from `agentRunning`; `message_update` → `pendingDelta += delta`; `message_end` → extract text content blocks, push to `messages`, clear `pendingDelta`; `tool_execution_start/end` → stash toolName in ref, push tool summary `ChatMessage` on end.
- **send()**: Stable wrapper via `sendRef` — caller always gets current WS, never a closed-over stale reference.

## Verification

```
cd web && npm run build
# ✓ vite build + eslint: 0 errors, 0 warnings

go test ./...
# all packages pass (cached + server: 0.996s)
```

Slice-level checks (partial — T02 is intermediate task):
- ✅ `npm run build` exits 0, zero warnings
- ✅ `go test ./...` all green
- ⏳ E2E: deferred to T04 (requires UI wiring)
- ⏳ Browser smoke: deferred to T04

## Diagnostics

- `connected.value` — inspect via Preact devtools or browser console after `import { useAgentWS } from '/src/hooks/useAgentWS'`
- `agentRunning.value` — should contain taskId while agent is running; drives `card--running` CSS class
- Network → WS filter in DevTools — shows frames and close codes; close code 1006 = server not listening; 1000 = clean close
- History load failure: silently swallowed in `.catch(() => {})` — no unhandled rejection; `messages.value` starts empty

## Deviations

None — implemented exactly as specified in T02-PLAN.

## Known Issues

None.

## Files Created/Modified

- `web/src/hooks/useAgentWS.ts` — new hook: WS per task, REST seed, stable signals, reconnect, agentRunning integration
- `web/src/state.ts` — added `activeChatTask` and `bottomPanelTab` signals
- `.gsd/milestones/M004/slices/S02/S02-PLAN.md` — added WS failure-path diagnostic to Verification section (pre-flight fix); marked T02 done
