---
id: T03
parent: S02
milestone: M004
provides:
  - ChatPanel component in web/src/components/ChatPanel.tsx
  - ChatPanel.css with diff rendering, bubble styles, and connection indicator styles
key_files:
  - web/src/components/ChatPanel.tsx
  - web/src/components/ChatPanel.css
key_decisions:
  - Removed taskId and project props from ChatInput — only the outer ChatPanelInner needs them; inner input just calls onSend/onAbort callbacks
  - ESLint underscore convention (_project) is not honored by @typescript-eslint/no-unused-vars; removed the unused props entirely instead
patterns_established:
  - useEffect on signal .value (messages.value, pendingDelta.value) for auto-scroll sentinel pattern
  - fire-and-forget postComment inside onSend with .catch(() => {}) — WS prompt goes regardless
observability_surfaces:
  - activeChatTask.value — which task is in the chat panel (inspect via Preact devtools or window.activeChatTask)
  - connected.value via useAgentWS — dot indicator in ChatPanel header turns green/red
  - agentRunning.value.has(taskId) — disables textarea + shows Abort button
duration: 30m
verification_result: passed
completed_at: 2026-03-16
blocker_discovered: false
---

# T03: ChatPanel, MessageBubble, and ChatInput components

**Built ChatPanel with inline MessageBubble and ChatInput: renders seeded + streaming messages, auto-scrolls, diff CSS classes apply, `npm run build` exits 0 with zero warnings.**

## What Happened

Built `ChatPanel.tsx` and `ChatPanel.css` as specified. Key pieces:

- `ChatPanel` (exported): reads `activeChatTask` + `activeProject` signals; renders empty state when no task selected, otherwise delegates to `ChatPanelInner`.
- `ChatPanelInner`: calls `useAgentWS(project, task.id)`, renders header with task title + green/red connection dot, scrollable message list, and `ChatInput` at bottom.
- `MessageBubble`: role-dispatched — `user` bubbles right-aligned blue, `agent` bubbles left-aligned dark, `tool` bubbles compact grey border; all agent/user content rendered via `renderMarkdown()` (includes diff block override from T01).
- `ChatInput`: auto-resizing textarea (max 120px), Send / Abort buttons toggled by `agentRunning.value.has(taskId)`, Enter-sends with Shift+Enter for newline.
- Auto-scroll: sentinel `div` at bottom of message list, `scrollIntoView({ behavior: 'smooth' })` in `useEffect` on `messages.value` and `pendingDelta.value` changes.
- Pending streaming bubble: if `pendingDelta.value !== ''`, renders an agent bubble with `chat-bubble--pending` CSS class (pulsing opacity animation).

Hit one lint error during implementation: `taskId` and `project` were passed to `ChatInput` but unused inside it (the callbacks handle the logic). Removed those props from the interface — `ChatInput` only needs `isRunning`, `onSend`, `onAbort`.

## Verification

```
cd web && npm run build
# vite v7.3.1 building...
# ✓ 46 modules transformed
# ✓ built in 2.15s
# (no eslint errors or warnings)
```

```
cd .. && go test ./...
# ok workspace-manager/internal/server 0.946s
# all other packages cached ok
```

## Diagnostics

- `activeChatTask.value` in browser console → which task has the chat panel open
- `connected.value` (from `useAgentWS`) → driven by WS `onopen`/`onclose`; reflected as green/red dot in `.chat-connection-dot` in ChatPanel header
- `agentRunning.value` Set → disables textarea + flips button to Abort when running
- Pre-production browser smoke requires live server; `npm run build && go run . -port 7691` then open task card

## Deviations

- Removed `taskId` and `project` props from `ChatInput` — they were in the plan description as context but unused in practice (the inner component only needs callbacks). Cleaner interface.

## Known Issues

None. T04 still needs to wire ChatPanel into App.tsx.

## Files Created/Modified

- `web/src/components/ChatPanel.tsx` — new: ChatPanel, ChatPanelInner, MessageBubble, ChatInput components
- `web/src/components/ChatPanel.css` — new: full styles — bubbles, diff block colors, connection dot, input bar, pending animation
