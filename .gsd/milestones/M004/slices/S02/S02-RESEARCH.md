---
id: S02
parent: M004
milestone: M004
status: research-complete
---

# S02: Chat Panel + History + Rich Rendering — Research

**Date:** 2026-03-15

## Summary

S02 is a frontend-heavy slice with a clear pattern to follow. S01 delivered the Go backend (WS endpoint, comments REST, comment persistence). S02 wires it up in the browser: `useAgentWS` hook over the WS, `ChatPanel` component replacing `AgentPanel` in the bottom area, comment history loaded from `GET /comments`, markdown + diff rendering for agent messages, and the tab toggle between Chat and Terminal.

The codebase already has everything needed as prior art: `useSSE.ts` is the hook pattern to replicate for WS; `QuakeTerminal.tsx` + `QuakeTerminal.css` is the bottom-panel expand/collapse/maximize pattern to reuse; `JsonlViewer.tsx` has collapsible tool-call blocks and token-accumulation patterns; `lib/markdown.ts` has `renderMarkdown()` to extend with diff; `state.ts` signal patterns are well-established; `AgentPanel.tsx` is the incumbent to replace.

**No new npm packages.** `marked` + `DOMPurify` are already installed. Diff rendering is ~50 lines of vanilla JS. WS is the native browser WebSocket API (no library needed on the frontend).

The riskiest part is signal-based streaming accumulation: WS sends one raw JSON line per gsd stdout event; `message_update` events arrive per token; the hook must accumulate them into an in-progress bubble without triggering a full tree re-render each time. Preact signals handle this — but the signal update pattern (replace-not-mutate, D060) must be applied carefully to avoid either missed re-renders or excessive renders.

## Recommendation

Build bottom-up: hook → panel → integration into App/TaskModal.

1. **`useAgentWS(projectName, taskId)`** — pure hook, no UI. Opens WS, accumulates messages into a signal, exposes `send(cmd)`, `connected`, `messages`. Seeded from `GET /comments` on mount. Handles reconnect.
2. **`ChatPanel`** — renders `messages[]`, sends via `useAgentWS`. Replaces the bottom-panel slot occupied by `QuakeTerminal` by becoming a sibling with tab state. Contains `MessageBubble`, `ToolCallSummary`, `ChatInput`.
3. **Tab toggle + shared panel** — lift `QuakeTerminal` and `ChatPanel` into a shared bottom panel in `App.tsx` with tab state signal `bottomPanelTab: 'chat' | 'terminal'`. Reuse all `QuakeTerminal.css` layout rules.
4. **Wire `ChatPanel` to active task** — add `activeChatTask = signal<Task | null>(null)` to `state.ts`; clicking a task card sets it; `ChatPanel` reads it and creates a WS per task.
5. **Extend `renderMarkdown`** — add `renderDiff(text)` for unified diff blocks (detect `^@@` lines), return HTML with `.diff-added` / `.diff-removed` CSS classes.

## Implementation Landscape

### Key Files

- `web/src/components/App.tsx` — add `ChatPanel` import; replace bare `<QuakeTerminal />` with shared panel div containing tab bar + `<ChatPanel />` + `<QuakeTerminal />`; read `bottomPanelTab` signal to show/hide each
- `web/src/components/App.css` — add `#bottom-panel`, `#panel-tabs`, tab-active styles
- `web/src/components/QuakeTerminal.tsx` — **no changes needed** — it stays as-is; just hidden when `bottomPanelTab === 'chat'`
- `web/src/components/QuakeTerminal.css` — reuse as-is; `#bottom-panel` wrapper will borrow the `#terminal-area` layout rules OR we add a thin wrapper
- `web/src/components/AgentPanel.tsx` + `AgentPanel.css` — **deleted** (or emptied); `ChatPanel` takes over its responsibility inside `TaskModal` as well. Actually: AgentPanel currently lives inside TaskModal; ChatPanel lives in the bottom panel. The "Run Agent" trigger needs to move or be handled from the chat input. See notes below.
- `web/src/components/ChatPanel.tsx` — **new**: full conversation UI; `useAgentWS` internally; renders `MessageBubble[]`; `ChatInput` at bottom
- `web/src/components/ChatPanel.css` — **new**
- `web/src/components/MessageBubble.tsx` — **new** (or inline in ChatPanel): renders one `ChatMessage` with markdown/diff/tool summary depending on `comment_type`
- `web/src/hooks/useAgentWS.ts` — **new**: opens `ws://` (or `wss://`) to `/workspace/api/projects/{name}/tasks/{id}/agent/ws`; seed from `GET /comments`; accumulate per-token `message_update` into pending bubble; push to `messages` signal on `message_end`
- `web/src/lib/markdown.ts` — extend `renderMarkdown` with a pre-pass for unified diff blocks; add `renderDiff(block: string): string`
- `web/src/state.ts` — add `activeChatTask = signal<Task | null>(null)`, `bottomPanelTab = signal<'chat' | 'terminal'>('terminal')`, remove `agentLogLines` / `agentRunning` signals (now managed inside `useAgentWS`)
- `web/src/types.ts` — add `Comment` interface mirroring `db.Comment` JSON; add `ChatMessage` union type; add `AgentEvent` discriminated union for WS wire events
- `web/src/api.ts` — add `getComments(project, taskId)` and `postComment(project, taskId, body, type)` functions; remove `startAgent`/`abortAgent` (no longer used)
- `web/src/components/TaskModal.tsx` — remove `<AgentPanel>` import/usage; optionally add a "Chat" button that sets `activeChatTask` and `bottomPanelTab = 'chat'`
- `web/src/components/TaskCard.tsx` — clicking a card should also set `activeChatTask.value = task` so the bottom panel switches context

### Agent WS Wire Protocol (from S01)

The WS sends raw JSON strings (not structured objects). Each message from the server is a `string` payload — a single gsd stdout JSON line. The frontend must `JSON.parse()` each received string. Discriminated by `type` field:

```
{ "type": "agent_start" }
{ "type": "agent_end", "success": bool }
{ "type": "message_update", "delta": "..." }   // per-token streaming
{ "type": "message_end", "message": { "content": [...] } }
{ "type": "tool_execution_start", "toolName": "...", "arguments": {...} }
{ "type": "tool_execution_end", "toolName": "...", "isError": bool }
{ "type": "extension_ui_request", "id": "...", "method": "select"|"confirm"|"input"|"editor", ... }
```

Client sends `RpcCommand`-shaped objects:
```
{ "type": "prompt", "message": "...", "images"?: [...] }
{ "type": "extension_ui_response", "id": "...", "value"?: ..., "confirmed"?: bool, "cancelled"?: bool }
{ "type": "abort" }
```

The `extension_ui_request` type is handled in S03. S02 should forward it as an opaque pending widget but does not need to implement the widget render.

### Comment Seed Shape (from GET /comments)

```json
[
  { "id": 1, "task_id": 5, "author": "", "role": "agent", "body": "...", "comment_type": "agent", "created_at": "..." },
  { "id": 2, "task_id": 5, "author": "user@local", "role": "user", "body": "...", "comment_type": "user", "created_at": "..." }
]
```

`comment_type` values: `"agent"` (completed assistant message), `"tool"` (tool execution summary), `"user"` (user-posted comment).

### Bottom Panel Architecture

Current `App.tsx` layout:
```
#app
  Sidebar
  #main
    #kanban-area (or GSDViewer)
    <QuakeTerminal />   ← sole bottom panel occupant
  TaskModal
```

Target layout:
```
#app
  Sidebar
  #main
    #kanban-area (or GSDViewer)
    #bottom-panel        ← new wrapper div
      #panel-tabs        ← "Chat" | "Terminal" tab bar
      <ChatPanel />      ← shown when bottomPanelTab === 'chat'
      <QuakeTerminal />  ← shown when bottomPanelTab === 'terminal'
  TaskModal
```

The `#bottom-panel` wrapper inherits QuakeTerminal's existing layout (flex column, border-top, expand/collapse/maximize). The tab bar sits inside the bar area. Resize handle stays on the `#bottom-panel` outer div.

Key CSS considerations:
- `QuakeTerminal` currently owns `#terminal-area` with `flex: 1 1 40%` when expanded. The wrapper approach means the outer `#bottom-panel` controls height; inner components fill.
- Maximize logic should lift to `#bottom-panel` level so both Chat and Terminal maximize together. The existing `maximized` state in `QuakeTerminal` should either lift to App or be replicated at panel level.
- Tab switching: `display: none` on the inactive tab content (not conditional rendering) — preserves WS connection when switching to Terminal.

### Streaming Accumulation Pattern

The critical signal hygiene rule (D060): **replace-not-mutate** for any signal holding a complex value.

For `message_update` (per-token streaming), accumulate a `pendingDelta` string in a signal or `useRef`. On each token append to `pendingDelta.value += delta`. This fires a re-render per token — acceptable for Preact signals. The `MessageBubble` for the in-progress message reads `pendingDelta.value` directly.

On `message_end`, push the completed message to `messages` signal:
```ts
messages.value = [...messages.value, { role: 'agent', content: finalText, comment_type: 'agent', id: Date.now() }];
pendingDelta.value = '';
```

This is O(n) message array copy per completed message (not per token) — acceptable.

### Diff Rendering

`renderMarkdown` from `lib/markdown.ts` already uses `marked` with GFM. Unified diffs are typically in fenced code blocks (` ```diff ` or ` ```patch `). Strategy: after `marked.parse()`, post-process the resulting HTML to find `<code class="language-diff">` blocks and re-render each line with `.diff-added`/`.diff-removed` span wrapping.

Simpler alternative: in the `marked` renderer, override the `code` renderer for `diff`/`patch` language blocks and emit custom HTML. This is cleaner than post-processing.

```ts
marked.use({
  renderer: {
    code(code, lang) {
      if (lang === 'diff' || lang === 'patch') return renderDiff(code);
      // fallback to default
    }
  }
});
```

`renderDiff(code)`:
- Split by newline
- `+` prefix → `<span class="diff-added">`
- `-` prefix → `<span class="diff-removed">`
- `@@` prefix → `<span class="diff-hunk">`
- else → plain span
- Wrap in `<pre class="diff-block">`

~40 lines total. DOMPurify handles sanitization after.

### AgentPanel Migration

`AgentPanel.tsx` currently lives inside `TaskModal`. It has Run/Abort buttons. S02 must decide:
- The Run action transitions to WS-based: `useAgentWS.send({ type: 'prompt', message: task.title + '\n' + task.description })` to start a session. There's no separate POST /agent endpoint anymore — WS connect itself starts the session on first connect + prompt send.
- The "running" indicator on `TaskCard` reads `agentRunning` signal. In S02, `agentRunning` should be driven by WS event `agent_start` / `agent_end` events received in `useAgentWS`.
- Simplest path: `AgentPanel` is removed from `TaskModal`. The chat panel itself is the run surface — user types a message and sends it. If no session is running, the WS connect starts one. The `agentRunning` signal is updated by `useAgentWS` hook on `agent_start`/`agent_end` events.
- Keep `#agent-run-btn` / `#agent-abort-btn` IDs intact if any E2E tests reference them (check: none of the 16 E2E tests cover the agent panel).

### Build Order

1. **Types** (`types.ts`): Add `Comment`, `ChatMessage`, `AgentEvent` interfaces. No logic, unblocks everything.
2. **API** (`api.ts`): Add `getComments`, `postComment`. Remove `startAgent`/`abortAgent` stubs (or leave them — they won't be called).
3. **State** (`state.ts`): Add `activeChatTask`, `bottomPanelTab` signals. Remove `agentLogLines` (replaced by useAgentWS internal state).
4. **`renderDiff`** (`lib/markdown.ts`): Extend with diff renderer override. Self-contained, no deps.
5. **`useAgentWS` hook**: Core hook — seed comments, open WS, accumulate messages, expose send. Build and verify in isolation (can test with browser devtools WS inspector against `:7691`).
6. **`ChatPanel` + `MessageBubble` + `ChatInput`**: Main UI component. Reads from `useAgentWS`, renders markdown/diff.
7. **Bottom panel tab toggle** (`App.tsx` + `App.css`): Wire ChatPanel + QuakeTerminal into shared bottom panel.
8. **`TaskModal` cleanup**: Remove `AgentPanel` import; wire task card click to set `activeChatTask`.
9. **E2E regression**: `npm --prefix web run e2e` — confirm 16/16 still green.

### Verification Approach

```bash
# Build + lint gate (zero warnings policy)
cd /home/elendal/IdeaProjects/workspace/.gsd/worktrees/M004/web && npm run build

# All Go tests still green
cd /home/elendal/IdeaProjects/workspace/.gsd/worktrees/M004 && go test ./...

# E2E regression: 16/16 must pass
cd /home/elendal/IdeaProjects/workspace/.gsd/worktrees/M004/web && npm run e2e

# Browser smoke test (manual):
# 1. Open task → chat tab appears at bottom → history loads from GET /comments
# 2. Type message → WS sends prompt → response streams in with markdown rendering
# 3. Toggle to Terminal tab → terminal still works → toggle back to Chat → history preserved
# 4. Close task, reopen → history reloads from GET /comments
```

## Constraints

- **No new npm packages** — `marked` + `DOMPurify` already installed; diff rendering is manual; WS is native browser API
- **Preact replace-not-mutate rule (D060)** — every signal holding a Set/Array/Object must be replaced, not mutated
- **ESLint zero-warning policy (D041/R023)** — `no-console: warn` means any debug console.log fails the build
- **`marked` v15 API** — `marked.parse()` returns `string` synchronously when no async extensions used; `marked.use({ renderer: {...} })` for custom renderers
- **WS URL must match route exactly**: `/workspace/api/projects/{name}/tasks/{id}/agent/ws` — project name URL-encoded, task ID numeric
- **16 E2E tests must stay green** — none cover the agent/chat path, so risk is low; main risk is accidentally breaking CSS/layout that Playwright checks

## Common Pitfalls

- **`display:none` vs conditional render for tab switching** — use `display:none` to hide the inactive tab content, NOT conditional rendering. Conditional rendering destroys the WS connection and terminal iframe on every switch.
- **WS message payload is a JSON string, not a structured object** — S01 broadcasts raw JSON lines via `wsjson.Write`. The frontend receives `string` type messages. Must `JSON.parse()` each one. Don't try to destructure directly.
- **`pendingDelta` accumulation on `message_update`** — must NOT push to `messages.value` array per token (would be O(n²)). Use a separate `pendingDelta` signal for the streaming bubble.
- **`activeChatTask` scope** — chat panel is bottom-level, not inside the modal. When the modal is closed, `activeChatTask` should stay set so the chat panel retains context. Don't clear it on modal close.
- **WS connect on render vs on demand** — only open the WS when `activeChatTask` is set and the chat panel is visible. Don't open WS for every task card render.
- **`agentRunning` signal still drives `TaskCard` CSS class** — `useAgentWS` must update `agentRunning.value` on `agent_start`/`agent_end` events so the `card--running` class still works on the Kanban board.
