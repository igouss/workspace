---
id: T04
parent: S02
milestone: M004
provides:
  - Bottom panel with Chat|Terminal tab bar in App.tsx
  - ChatPanel wired into live app via activeChatTask + bottomPanelTab signals
  - TaskModal "Open Chat ↓" button sets activeChatTask + bottomPanelTab + closes modal
  - AgentPanel removed; agentLogLines signal removed; agent_log SSE handler removed
key_files:
  - web/src/components/App.tsx
  - web/src/components/App.css
  - web/src/components/TaskModal.tsx
  - web/src/state.ts
  - web/src/hooks/useSSE.ts
  - web/src/components/AgentPanel.tsx (deleted)
  - web/src/components/AgentPanel.css (deleted)
key_decisions:
  - display:none (not conditional render) for tab panel wrappers — preserves WS + ttyd iframe across tab switches
  - openModal() now also sets activeChatTask so clicking a card targets the bottom chat immediately
  - agentLogLines signal fully removed — no migration shim needed; all consumers were in AgentPanel
patterns_established:
  - display:none tab pattern for panels that must preserve internal state (WebSocket, iframe)
observability_surfaces:
  - document.getElementById('panel-terminal-wrap').style.display — '' when terminal tab active, 'none' when chat tab active
  - document.getElementById('panel-chat-wrap').style.display — '' when chat tab active, 'none' when terminal tab active
  - bottomPanelTab.value in browser console — 'chat' or 'terminal'
  - activeChatTask.value — Task object currently loaded in ChatPanel
duration: 20m
verification_result: passed
completed_at: 2026-03-16
blocker_discovered: false
---

# T04: Bottom panel wiring, TaskModal cleanup, and E2E regression

**Wired ChatPanel into a Chat|Terminal tabbed bottom panel, removed AgentPanel from TaskModal, and confirmed 16/16 E2E tests green.**

## What Happened

All required changes executed cleanly:

1. **App.tsx**: Imported `ChatPanel`, `activeChatTask`, `bottomPanelTab`; `openModal()` now also sets `activeChatTask.value = t`; replaced bare `<QuakeTerminal />` with `#bottom-panel` div containing `#panel-tabs` tab bar + `#panel-chat-wrap` + `#panel-terminal-wrap` — both wrappers use `display:none` not conditional rendering to preserve WS and ttyd iframe state across tab switches.

2. **App.css**: Added `#bottom-panel`, `#panel-tabs`, `.panel-tab`, `.panel-tab--active` styles, and `#bottom-panel #terminal-area { border-top: none }` to suppress double border.

3. **TaskModal.tsx**: Removed `AgentPanel` import + JSX usage; added "Open Chat ↓" button in `ticket-footer` that sets `activeChatTask.value`, flips `bottomPanelTab.value = 'chat'`, and closes the modal.

4. **state.ts**: Removed `agentLogLines` signal (no longer needed; AgentPanel is gone).

5. **useSSE.ts**: Removed `agentLogLines` import and the `agent_log` event handler block.

6. **Deleted** `AgentPanel.tsx` and `AgentPanel.css`.

7. **S02-PLAN.md**: Added `display:none` tab-isolation failure-path diagnostic to Verification section per pre-flight requirement.

## Verification

```
npm run build   → exit 0, 47 modules, zero warnings
go test ./...   → all packages pass (cached)
npm run e2e     → 16 passed in 9.6s (all 16 including terminal-toggle.spec.ts ✓)
```

`terminal-toggle.spec.ts` passes because `#terminal-area` and `#terminal-toggle` remain present in the DOM — QuakeTerminal is always rendered, just wrapped in `#panel-terminal-wrap` which uses `display:none` when Chat tab is active.

## Diagnostics

- `bottomPanelTab.value` in browser console → `'chat'` or `'terminal'`
- `activeChatTask.value` → Task currently targeted in ChatPanel
- `document.getElementById('panel-terminal-wrap').style.display` → `''` (visible) or `'none'` (hidden)
- `document.getElementById('panel-chat-wrap').style.display` → `''` (visible) or `'none'` (hidden)
- WS state preserved: switching to Terminal tab does not close the ChatPanel WebSocket; switching back restores the view without reconnect

## Deviations

None. All steps executed exactly as planned.

## Known Issues

None.

## Files Created/Modified

- `web/src/components/App.tsx` — added bottom panel with Chat|Terminal tabs; openModal sets activeChatTask
- `web/src/components/App.css` — added #bottom-panel, #panel-tabs, .panel-tab styles + double-border fix
- `web/src/components/TaskModal.tsx` — removed AgentPanel; added "Open Chat ↓" button
- `web/src/state.ts` — removed agentLogLines signal
- `web/src/hooks/useSSE.ts` — removed agentLogLines import + agent_log handler
- `web/src/components/AgentPanel.tsx` — DELETED
- `web/src/components/AgentPanel.css` — DELETED
