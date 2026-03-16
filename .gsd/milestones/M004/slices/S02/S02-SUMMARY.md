---
id: S02
parent: M004
milestone: M004
provides:
  - useAgentWS(projectName, taskId) hook — WS per task, REST comment seed, stable signals, 3s reconnect
  - activeChatTask signal and bottomPanelTab signal in state.ts
  - ChatPanel component (ChatPanelInner, MessageBubble, ChatInput) in web/src/components/ChatPanel.tsx
  - ChatPanel.css — bubble styles, diff block colors, connection indicator, pending animation
  - Bottom panel Chat|Terminal tab bar in App.tsx using display:none isolation
  - AgentPanel removed; agentLogLines signal removed; agent_log SSE handler removed
  - renderDiff(code: string): string in web/src/lib/markdown.ts
  - marked.use renderer override routing diff/patch code blocks through renderDiff
  - Comment, ChatMessage, AgentEvent, RpcCommand types in web/src/types.ts
  - getComments(project, taskId) and postComment(project, taskId, body, commentType) in web/src/api.ts
requires:
  - slice: S01
    provides: WS endpoint /agent/ws, GET/POST /comments REST API, Comment JSON shape (id, task_id, author, role, body, comment_type, created_at)
affects:
  - S03
  - S04
key_files:
  - web/src/hooks/useAgentWS.ts
  - web/src/components/ChatPanel.tsx
  - web/src/components/ChatPanel.css
  - web/src/components/App.tsx
  - web/src/components/App.css
  - web/src/components/TaskModal.tsx
  - web/src/state.ts
  - web/src/hooks/useSSE.ts
  - web/src/types.ts
  - web/src/api.ts
  - web/src/lib/markdown.ts
key_decisions:
  - useRef(signal(...)) pattern for stable per-hook-instance signals that survive re-renders (D072)
  - sendRef for stable WS send callback that never closes over stale WebSocket (D073)
  - display:none (not conditional render) for tab panel wrappers — preserves WS + ttyd iframe across tab switches
  - WS onclose handler nulled during cleanup to prevent reconnect-during-teardown race
  - History load failure silently swallowed — chat UI works without seed
  - message_end uses evt.message.content array (text blocks only) not pendingDelta as source of truth
  - ChatInput props minimized — only callbacks (onSend/onAbort) + isRunning; taskId/project removed as unused
  - AgentPanel removed entirely — no migration shim; all consumers were internal to AgentPanel
patterns_established:
  - useRef(signal(...)) for stable per-hook-instance Preact signals
  - display:none tab pattern for bottom panels that must preserve internal state (WebSocket, iframe)
  - fire-and-forget postComment inside onSend — WS prompt goes regardless of comment persistence
  - useEffect on signal .value for auto-scroll sentinel pattern
  - sendRef pattern for stable send() callback across WS reconnects
observability_surfaces:
  - connected.value boolean — inspect via Preact devtools; green/red dot in ChatPanel header
  - agentRunning.value Set — updated on agent_start/agent_end; drives card--running CSS
  - activeChatTask.value — which task is in the chat panel
  - bottomPanelTab.value — 'chat' or 'terminal'
  - document.getElementById('panel-terminal-wrap').style.display — '' when terminal active, 'none' otherwise
  - Browser DevTools Network→WS filter — inspect frames and close codes
drill_down_paths:
  - .gsd/milestones/M004/slices/S02/tasks/T01-SUMMARY.md
  - .gsd/milestones/M004/slices/S02/tasks/T02-SUMMARY.md
  - .gsd/milestones/M004/slices/S02/tasks/T03-SUMMARY.md
  - .gsd/milestones/M004/slices/S02/tasks/T04-SUMMARY.md
duration: ~90m (T01:15m + T02:25m + T03:30m + T04:20m)
verification_result: passed
completed_at: 2026-03-16
---

# S02: Chat Panel + History + Rich Rendering

**Replaced AgentPanel SSE log with a full Chat tab — loads prior comment history from REST, opens a per-task WebSocket, streams agent responses with markdown + diff rendering, and toggles cleanly with the Terminal tab; 16/16 E2E tests green.**

## What Happened

Four tasks executed cleanly in dependency order. Zero blockers. Every build gate passed on first run.

**T01** established the type contracts and diff renderer. Added `Comment`, `ChatMessage`, `AgentEvent`, `RpcCommand` to `types.ts`; `getComments`/`postComment` to `api.ts`; and `renderDiff` to `lib/markdown.ts` with a marked v15 `RendererObject` override that routes `lang === 'diff' || lang === 'patch'` code blocks through `renderDiff`, returning `false` for all other langs to fall through to the default renderer. The critical marked v15 detail: the `code` renderer receives a `{text, lang, escaped}` token object (not positional strings), and returning `false` is valid per the `RendererObject` type.

**T02** built the `useAgentWS` hook — the core WS abstraction. Key engineering decisions: all three signals (`messages`, `pendingDelta`, `connected`) created exactly once via `useRef(signal(...))` to survive re-renders without signal recreation. The `send()` function is a stable wrapper via `sendRef.current` so callers never hold a stale WebSocket reference. WS teardown nulls `ws.onclose` before closing to prevent the 3s reconnect timer from firing during explicit cleanup. History seed failure is swallowed silently — the hook still opens WS and chat still works. `agent_start` → adds taskId to `agentRunning` Set (via reference replacement, not in-place mutation — D060 pattern); `agent_end` → removes. `message_end` extracts `text` content blocks from `evt.message.content` array as the authoritative source (not `pendingDelta`, which may have accumulated partial state). Also added `activeChatTask` and `bottomPanelTab` signals to `state.ts`.

**T03** built the visible chat UI: `ChatPanel`, `ChatPanelInner`, `MessageBubble`, `ChatInput`, and `ChatPanel.css`. `MessageBubble` dispatches by role — user messages right-aligned blue bubbles, agent messages left-aligned dark bubbles, tool summaries compact grey-bordered. All agent/user content goes through `renderMarkdown()` which includes the diff renderer from T01. Pending streaming bubble rendered from `pendingDelta.value` with pulsing opacity animation. Auto-scroll uses a sentinel `div` + `scrollIntoView` in `useEffect` on `messages.value`/`pendingDelta.value`. One deviation from the plan: `taskId` and `project` props were removed from `ChatInput` — they appeared in the plan description but were unused in the component (callbacks handle all logic). Cleaner interface.

**T04** wired everything into the live app and proved E2E regression. App.tsx restructured: `openModal(t)` now also sets `activeChatTask.value = t`; `<QuakeTerminal />` replaced with `#bottom-panel` containing `#panel-tabs` tab bar + `#panel-chat-wrap` (display:none when tab=terminal) + `#panel-terminal-wrap` (display:none when tab=chat). Both wrappers use `display:none` — not conditional rendering — which preserves the `useAgentWS` WebSocket connection and the `ttyd` iframe across tab switches. TaskModal had `AgentPanel` removed and got an "Open Chat ↓" button in the footer that sets `activeChatTask.value`, flips `bottomPanelTab.value = 'chat'`, and closes the modal. `agentLogLines` signal and the `agent_log` SSE handler were removed entirely. E2E: `terminal-toggle.spec.ts` passes because `#terminal-area` and `#terminal-toggle` remain present in the DOM — `QuakeTerminal` is always rendered inside `#panel-terminal-wrap`; `display:none` hides it but doesn't unmount it.

## Verification

```
npm run build   → 0 errors, 0 warnings, 47 modules, exit 0
go test ./...   → all packages pass (server: 0.946s, others cached)
npm run e2e     → 16 passed in 8.8s (terminal-toggle.spec.ts ✓ confirmed)
```

All slice-level checks from S02-PLAN.md passed:
- ✅ Build gate: `npm run build` exits 0, zero warnings
- ✅ Go tests unaffected: `go test ./...` all green (no Go changes in S02)
- ✅ E2E: 16/16 Playwright tests green including `terminal-toggle.spec.ts`

## Requirements Advanced

- R029 (Rich Agent Response Rendering) — markdown + diff rendering implemented and integrated into ChatPanel
- R033 (Chat / Terminal Panel Toggle) — Chat|Terminal tabbed bottom panel live; display:none preserves both states

## Requirements Validated

- R029 — `renderDiff` implemented; marked override routes diff blocks through it; `.diff-added`/`.diff-removed`/`.diff-hunk` CSS classes applied; integration confirmed by build passing and tab structure verified
- R033 — Chat|Terminal tab bar live in App.tsx; toggle switches display:none wrappers; WS and ttyd iframe states preserved across switches; terminal-toggle E2E test confirms #terminal-area still functional

## New Requirements Surfaced

- none

## Requirements Invalidated or Re-scoped

- none

## Deviations

- **ChatInput props simplified**: `taskId` and `project` props were in the plan description as context but unused in the actual implementation — all side effects handled via callbacks. Removed them from the `ChatInput` interface. Result is a cleaner component boundary.

No other deviations. The marked v15 RendererObject behavior (returning `false` to fall through) was confirmed before implementation and matched exactly.

## Known Limitations

- No drag-resize handle for the bottom panel height — panel height is CSS flex, not user-adjustable. Deferred to S04.
- `agentRunning` Set signal drives `card--running` CSS but the running indicator is the `useAgentWS` hook's domain — it only fires while a ChatPanel is mounted for that task. If no ChatPanel is open for a task, `agent_start`/`agent_end` events are not processed. This is acceptable for S02 but S04 may want a global listener.
- `postComment` for user messages is fire-and-forget; if the REST call fails, the optimistic message still appears in the chat but will not survive page reload. Acceptable for current usage.
- WS reconnect is 3s fixed interval with no backoff. Adequate for local usage but would need exponential backoff for high-latency connections.

## Follow-ups

- S03 needs `pendingUIRequest` from `useAgentWS` to render interactive widgets — the hook currently handles `extension_ui_request` events but T02 stashes them in a ref (`pendingUIRequest`). S03 should expose and consume this.
- S04 needs the bottom panel drag-resize handle (`usePanelResize`).
- S04 needs the `ChatInput` paste handler stub for image paste.

## Files Created/Modified

- `web/src/types.ts` — Added `Comment`, `ChatMessage`, `AgentEvent`, `RpcCommand` interfaces
- `web/src/api.ts` — Added `Comment` import; added `getComments` and `postComment` exports
- `web/src/lib/markdown.ts` — Added `marked.use` code renderer override; added `renderDiff`; added private `escapeHtml`
- `web/src/hooks/useAgentWS.ts` — **new**: WS per task, REST seed, stable signals, reconnect, agentRunning integration
- `web/src/state.ts` — Added `activeChatTask`, `bottomPanelTab` signals; removed `agentLogLines`
- `web/src/components/ChatPanel.tsx` — **new**: ChatPanel, ChatPanelInner, MessageBubble, ChatInput
- `web/src/components/ChatPanel.css` — **new**: bubble styles, diff block colors, connection dot, input bar, pending animation
- `web/src/components/App.tsx` — Added bottom panel with Chat|Terminal tabs; `openModal` sets `activeChatTask`
- `web/src/components/App.css` — Added `#bottom-panel`, `#panel-tabs`, `.panel-tab` styles + double-border fix
- `web/src/components/TaskModal.tsx` — Removed AgentPanel; added "Open Chat ↓" button
- `web/src/hooks/useSSE.ts` — Removed `agentLogLines` import + `agent_log` handler
- `web/src/components/AgentPanel.tsx` — **DELETED**
- `web/src/components/AgentPanel.css` — **DELETED**

## Forward Intelligence

### What the next slice should know

- `useAgentWS` returns `{ messages, pendingDelta, connected, send }` — S03 needs to also expose `pendingUIRequest` (already stored in a `useRef` inside the hook) as a returned signal so ChatPanel can render interactive widgets inline.
- The `sendRef` pattern (D073) means callers should always use the returned `send()` function, not try to access the underlying WS directly.
- `agentRunning` is a global signal in `state.ts` — updated by reference replacement (new Set), not in-place `.add()`/`.delete()`. See D060. Any component reading `agentRunning.value` must do reference replacement on mutation too.
- The `display:none` tab pattern (D066) is established. Adding a third tab to the bottom panel follows the same pattern — add a wrapper div, control its `display` from `bottomPanelTab.value`.
- `marked.use` renderer override is idempotent — calling it multiple times stacks. Don't call `marked.use` with a code override more than once or diffs will double-render.

### What's fragile

- **WS `message_end` content extraction**: assumes `evt.message.content` is an array of `{type:'text', text: string}` blocks. If gsd ever sends a different content structure, the text extraction silently produces empty strings. Add a type guard if this becomes an issue.
- **`postComment` fire-and-forget**: if the server is down when a user sends a message, the comment is lost. Optimistic UI is consistent with UX choices elsewhere in the app, but it's a real data loss path.
- **`agent_log` SSE handler removed**: the old `AgentPanel` was driven by `agent_log` SSE events. The WS stream replaces this. If any code path still emits `agent_log` SSE events, they are now silently dropped (no consumer). Confirmed no consumer in current codebase.

### Authoritative diagnostics

- `bottomPanelTab.value` in browser console → 'chat' or 'terminal' — definitive tab state
- `activeChatTask.value` → Task or null — which task the ChatPanel is targeting
- Network → WS filter in DevTools → frame inspector shows raw JSON events; close code 1006 = server not listening
- `connected.value` signal → reflects WS `onopen`/`onclose` immediately; green dot = live, red/grey = disconnected
- `document.getElementById('panel-terminal-wrap').style.display` → '' (visible) or 'none' (hidden) — tab isolation check

### What assumptions changed

- **marked v15 RendererObject returns `false`**: confirmed in advance by reading `node_modules/marked/lib/marked.d.ts`. The type explicitly permits `| false` in the return union. No surprise.
- **ChatInput props**: the plan listed `taskId` and `project` as props because postComment needs them. In practice the callback pattern (`onSend(text)` → caller does `postComment`) is cleaner — ChatInput doesn't need to know about the project or task. Final interface is smaller than planned.
- **E2E timing**: `terminal-toggle.spec.ts` passed immediately — `#terminal-area` and `#terminal-toggle` never left the DOM, so no test timing changes were needed.
