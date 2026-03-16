---
id: S02
parent: M004
milestone: M004
status: planning
estimated_steps: 26
estimated_files: 15
---

# S02: Chat Panel + History + Rich Rendering

**Slice:** S02
**Milestone:** M004

**Goal:** Replace the in-modal AgentPanel log view with a bottom-panel Chat tab that loads conversation history from `GET /comments`, opens a WebSocket to the agent session, streams responses with full markdown + unified diff rendering, and toggles cleanly with the Terminal tab — all without breaking existing E2E tests.

**Demo:** Open a task card → Chat tab appears at bottom → prior comment history loads → type a message → WS sends it to gsd → agent response streams in with markdown headers, code blocks, and diff hunks color-coded → toggle to Terminal tab → terminal still works → toggle back → chat history preserved.

## Must-Haves

- `useAgentWS(projectName, taskId)` hook seeds from `GET /comments`, accumulates `message_update` deltas into a pending bubble, finalizes on `message_end`, exposes `send(cmd)` — WS per task, not per component render
- `ChatPanel` renders full conversation history (seed + streaming), auto-scrolls to bottom, contains `ChatInput` with send + abort actions
- Markdown rendered via `renderMarkdown()` (already uses marked + DOMPurify); unified diff blocks (`\`\`\`diff`) rendered with `.diff-added` (green) / `.diff-removed` (red) / `.diff-hunk` (blue) CSS classes
- Bottom panel gains a Chat | Terminal tab bar; switching uses `display:none` not conditional rendering (preserves WS and ttyd iframe state)
- `agentRunning` signal updated by `useAgentWS` on `agent_start` / `agent_end` WS events so `card--running` class on TaskCard still works
- `AgentPanel` removed from `TaskModal`; clicking a task card sets `activeChatTask` so the bottom panel targets that task
- All 16 existing Playwright E2E tests remain green; `#terminal-area`, `#terminal-toggle` IDs preserved for terminal-toggle.spec.ts

## Proof Level

- This slice proves: integration (hook → WS endpoint → comment REST API → rendered UI)
- Real runtime required: yes — browser smoke test against live server confirms streaming + markdown + tab toggle
- Human/UAT required: yes — visual confirmation of diff rendering and streaming

## Verification

```bash
# Build gate: zero lint warnings + TypeScript clean
cd /home/elendal/IdeaProjects/workspace/.gsd/worktrees/M004/web && npm run build

# Go tests unaffected (no Go changes)
cd /home/elendal/IdeaProjects/workspace/.gsd/worktrees/M004 && go test ./...

# E2E regression: 16/16 must pass (includes terminal-toggle.spec.ts)
cd /home/elendal/IdeaProjects/workspace/.gsd/worktrees/M004/web && npm run e2e

# Failure-path diagnostic: confirm comment API is reachable and shape matches Comment interface
# (run against live server — exit 0 means endpoint exists, non-empty array means comments present)
curl -sf http://localhost:7691/workspace/api/projects/workspace/tasks/1/comments | python3 -m json.tool

# Diff renderer smoke: verify renderDiff output shape in devtools console
# import { renderDiff } from './lib/markdown'; renderDiff("- old\n+ new")
# Expected: string containing <pre class="diff-block"> with .diff-removed and .diff-added spans

# WS hook failure-path diagnostic (browser console after opening a task Chat panel):
# 1. In DevTools → Network → WS — verify a WebSocket to /agent/ws is opened
# 2. If connected.value === false after 3s, WS failed to upgrade — check server logs for 4xx/5xx
# 3. Close the server and confirm the panel shows disconnected state (header indicator goes red/grey)
#    then restart — panel should auto-reconnect within 3s (reconnect timer fires)
# 4. Force a bad project name and confirm getComments() failure is swallowed silently
#    (no unhandled rejection in console; messages.value starts as empty array)

# Failure-path diagnostic: TabPanel isolation check
# If the terminal breaks after adding the Chat tab, verify display:none is used (not conditional render):
# In DevTools → Elements: #panel-terminal-wrap must exist in DOM even when Chat tab is active.
# Conditional render would unmount ttyd iframe (losing session); display:none preserves it.
# Check: document.getElementById('panel-terminal-wrap').style.display → '' (visible) or 'none' (hidden)
# The WS connection inside ChatPanel is similarly preserved when Terminal tab is active.

# Browser smoke (manual — against live server on :7691):
# 1. npm --prefix web run build && go run . -port 7691
# 2. Open task → Chat tab visible at bottom panel
# 3. History from GET /comments renders in chat (if any prior comments exist)
# 4. Type "hello" → send → WS sends {type:"prompt"} → response streams in with markdown rendering
# 5. Send message containing a diff block — verify green/red line coloring
# 6. Toggle Terminal tab → ttyd iframe still loads → toggle back → chat history intact
```

## Observability / Diagnostics

- Runtime signals: `connected.value` boolean in `useAgentWS` — inspect in browser console via Preact devtools or `window.__signals`; `agentRunning.value` Set — shows running task IDs
- Inspection surfaces: Browser DevTools → Network → WS filter → inspect frames for JSON events; `GET /workspace/api/projects/workspace/tasks/{id}/comments` confirms history
- Failure visibility: WS close code logged to browser console (no `console.log` in src — check Network panel); `connected.value === false` shows disconnected state in ChatPanel header

## Integration Closure

- Upstream surfaces consumed: `GET /comments` REST endpoint (S01), `POST /comments` REST endpoint (S01), WS endpoint `GET /agent/ws` (S01), comment JSON shape (`id, task_id, author, role, body, comment_type, created_at`)
- New wiring introduced: `useAgentWS` hook wired into `ChatPanel`; `ChatPanel` + `QuakeTerminal` wired into `#bottom-panel` in `App.tsx`; `activeChatTask` signal set on task card click
- What remains before milestone is truly usable end-to-end: S03 (interactive prompt widgets), S04 (image paste, subtask instructions, panel resize polish)

## Tasks

- [x] **T01: Types, API additions, and diff renderer** `est:45m`
  - Why: Establishes the shared type contracts (`Comment`, `ChatMessage`, `AgentEvent`, `RpcCommand`) and API functions (`getComments`, `postComment`) that every downstream task depends on. Also extends `renderMarkdown` with unified diff rendering — self-contained with no UI deps.
  - Files: `web/src/types.ts`, `web/src/api.ts`, `web/src/lib/markdown.ts`
  - Do: Add `Comment`, `ChatMessage`, `AgentEvent`, `RpcCommand` interfaces to types.ts. Add `getComments` and `postComment` to api.ts importing `Comment`. Extend lib/markdown.ts with a `renderDiff(code: string): string` function and a `marked.use({ renderer: { code } })` override that calls it for `lang === 'diff' || lang === 'patch'` — return `false` for all other langs to fall through to default. Note: marked v15 `code` renderer receives a token object `{ text, lang }` not separate params.
  - Verify: `npm run build` exits 0 (zero warnings, TypeScript clean)
  - Done when: build passes with the four new types, two new API functions, and renderDiff callable from any component

- [x] **T02: `useAgentWS` hook + state signals** `est:1h`
  - Why: Core WS logic — seeds from REST comments, opens WebSocket per task, accumulates per-token deltas in a signal without O(n²) re-renders, updates `agentRunning` on agent lifecycle events.
  - Files: `web/src/hooks/useAgentWS.ts` (new), `web/src/state.ts`
  - Do: Add `activeChatTask = signal<Task | null>(null)` and `bottomPanelTab = signal<'chat' | 'terminal'>('terminal')` to state.ts. Build `useAgentWS(projectName, taskId)` hook: use `useRef(signal(...))` for stable `messages`, `pendingDelta`, `connected` signals; on mount call `getComments` and map results to `ChatMessage[]`; open WS to `/workspace/api/projects/{name}/tasks/{id}/agent/ws` using `ws:` or `wss:` based on `window.location.protocol`; dispatch on event type (agent_start → add to agentRunning, agent_end → remove from agentRunning, message_update → `pendingDelta += delta`, message_end → push to messages + clear delta, tool_execution_start → stash toolName in ref, tool_execution_end → push tool summary message); on WS close schedule 3s reconnect unless cleanup has run; cleanup closes WS. Return `{ messages, pendingDelta, connected, send }`.
  - Verify: `npm run build` exits 0
  - Done when: hook compiles clean with full TypeScript types; `agentRunning` signal updated on agent_start/agent_end events (drives `card--running` CSS)

- [x] **T03: ChatPanel, MessageBubble, and ChatInput components** `est:1.5h`
  - Why: The visible chat UI — renders seeded + streaming conversation, handles user input, abort, and all message type rendering.
  - Files: `web/src/components/ChatPanel.tsx` (new), `web/src/components/ChatPanel.css` (new)
  - Do: Build `ChatPanel` that reads `activeChatTask` + `activeProject` signals; if no task selected renders empty state. Inner `ChatPanelInner({ task, project })` calls `useAgentWS(project, task.id)`, renders: header bar (task title + connection indicator), scrollable message list (renders `messages.value` + pending streaming bubble from `pendingDelta.value` if non-empty), `ChatInput` at bottom. Auto-scroll: `useRef` on a sentinel div, scroll into view on `messages.value` change. `MessageBubble` (inline or exported): role=agent/user → `dangerouslySetInnerHTML={{ __html: renderMarkdown(content) }}`; role=tool → styled collapsed summary div. `ChatInput`: controlled textarea + Send button (disabled when `agentRunning.value.has(taskId)` or empty) + Abort button (visible when running, sends `{ type:'abort' }`); on send: push optimistic user message to messages, call `send({ type:'prompt', message })`, call `postComment(project, taskId, message, 'user')` (fire-and-forget), clear textarea. Add CSS: message bubbles (user right-aligned, agent left), pending bubble with pulsing opacity, `.diff-added`/`.diff-removed`/`.diff-hunk` span styles, `pre.diff-block` monospace block. No new npm packages.
  - Verify: `npm run build` exits 0; in browser: ChatPanel renders empty state when no task selected, messages display with correct bubble styles
  - Done when: ChatPanel builds clean; markdown renders in agent bubbles; diff CSS classes apply to renderDiff output; user and agent messages visually distinct

- [x] **T04: Bottom panel wiring, TaskModal cleanup, and E2E regression** `est:1h`
  - Why: Integrates ChatPanel into the live App, removes the dead AgentPanel, and proves the 16 E2E tests remain green after layout restructure.
  - Files: `web/src/components/App.tsx`, `web/src/components/App.css`, `web/src/components/TaskModal.tsx`, `web/src/state.ts`, `web/src/hooks/useSSE.ts`, `web/src/components/AgentPanel.tsx` (delete), `web/src/components/AgentPanel.css` (delete)
  - Do: In App.tsx: import `ChatPanel`, `bottomPanelTab`, `activeChatTask`; in `openModal(t)` also set `activeChatTask.value = t`; replace `<QuakeTerminal />` with `#bottom-panel` div containing `#panel-tabs` tab bar + a wrapper div (display:none when tab=terminal) containing `<ChatPanel />` + a wrapper div (display:none when tab=chat) containing `<QuakeTerminal />`. In App.css: add `#bottom-panel { display:flex; flex-direction:column; flex:1 1 40%; min-height:200px; }`, `#panel-tabs` styles, `.panel-tab` + `.panel-tab.active` styles, and `#bottom-panel #terminal-area { border-top:none }` override to prevent double border. In TaskModal.tsx: remove `AgentPanel` import and `<AgentPanel task={task} />`; add an "Open Chat ↓" button in `ticket-footer` that sets `activeChatTask.value = task` and `bottomPanelTab.value = 'chat'`. In state.ts: remove `agentLogLines` signal (no longer needed — AgentPanel is gone). In useSSE.ts: remove `agentLogLines` import and the `agent_log` event handler block. Delete AgentPanel.tsx and AgentPanel.css via `rm`. Run `npm run build` first to confirm zero warnings, then `npm run e2e` for 16/16 green.
  - Verify: `npm run build` exits 0; `npm run e2e` exits 0 with all 16 tests passing (terminal-toggle.spec.ts specifically must pass — `#terminal-area` and `#terminal-toggle` still present and functional)
  - Done when: build green, 16/16 E2E green, Chat tab visible in browser with correct toggle behavior

## Files Likely Touched

- `web/src/types.ts`
- `web/src/api.ts`
- `web/src/lib/markdown.ts`
- `web/src/hooks/useAgentWS.ts` (new)
- `web/src/state.ts`
- `web/src/components/ChatPanel.tsx` (new)
- `web/src/components/ChatPanel.css` (new)
- `web/src/components/App.tsx`
- `web/src/components/App.css`
- `web/src/components/TaskModal.tsx`
- `web/src/hooks/useSSE.ts`
- `web/src/components/AgentPanel.tsx` (deleted)
- `web/src/components/AgentPanel.css` (deleted)
