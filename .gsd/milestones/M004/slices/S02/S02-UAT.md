# S02: Chat Panel + History + Rich Rendering — UAT

**Milestone:** M004
**Written:** 2026-03-16

## UAT Type

- UAT mode: mixed (artifact-driven build/E2E + live-runtime browser smoke)
- Why this mode is sufficient: 16/16 E2E tests confirm structural correctness (tab isolation, terminal toggle, existing board flows). Live-runtime smoke is required to confirm WS streaming, markdown/diff rendering, and streaming bubble behavior — these are display-only features that Playwright E2E does not cover.

## Preconditions

1. Server running on `:7691` (or any port): `npm --prefix web run build && go run . -port 7691`
2. A task exists in the "workspace" project (any status). Create one if needed: `curl -s -X POST http://localhost:7691/workspace/api/projects/workspace/tasks -H 'Content-Type: application/json' -d '{"title":"UAT test task","status":"planning"}' | python3 -m json.tool`
3. Browser open at `http://localhost:7691/workspace/?project=workspace`

## Smoke Test

Click any task card → the bottom panel shows a "Chat" tab. Click "Chat". The panel shows the task title in the header and a connection indicator dot. Type "hello" and press Enter. A user bubble appears immediately (optimistic), then an agent response streams in. If gsd is not in PATH, the WS will connect but the agent won't respond — that's expected; test the UI not gsd.

---

## Test Cases

### 1. Chat tab appears on task card click

1. Refresh the page at `http://localhost:7691/workspace/?project=workspace`
2. Click any task card
3. **Expected:** The task modal opens. A "Open Chat ↓" button appears in the modal footer. The bottom panel gains two tab buttons: "Chat" and "Terminal". The "Terminal" tab is active by default.
4. Click "Open Chat ↓"
5. **Expected:** The modal closes. The bottom panel switches to the "Chat" tab. The ChatPanel header shows the task's title. A connection indicator dot is visible (green if WS connected, grey/red if server has no gsd).

### 2. Comment history loads from REST

1. Post a comment directly via API:
   ```bash
   TASK_ID=<id>; curl -s -X POST "http://localhost:7691/workspace/api/projects/workspace/tasks/$TASK_ID/comments" \
     -H 'Content-Type: application/json' \
     -d '{"body":"Prior history message","comment_type":"user"}'
   ```
2. Open the task card (click it, then click "Open Chat ↓")
3. **Expected:** The prior comment appears in the chat history as a user bubble before any new messages. The bubble text reads "Prior history message".

### 3. User message send — optimistic bubble

1. Open a task in Chat tab
2. Type "test message" in the input area
3. Press Enter (or click Send)
4. **Expected:** A right-aligned blue bubble appears immediately with the text "test message". The input clears. The Send button is momentarily disabled while the WS sends the command.

### 4. Markdown rendering in agent response

1. If a real gsd session is available, trigger a response containing markdown. Otherwise, inject a test message via WebSocket frame inspection or mock.
2. Alternatively, verify via the diff renderer smoke in DevTools console:
   ```js
   // In browser DevTools console:
   // The app builds renderMarkdown as a module — test renderDiff directly
   // If the app exposes window.__renderMarkdown, use it; otherwise check DOM after sending a diff
   ```
3. Send a message containing a markdown diff block (if gsd is available and responds):
   ```
   ```diff
   - old line
   + new line
   @@ -1,1 +1,1 @@
   ```
   ```
4. **Expected:** Agent bubble contains a `<pre class="diff-block">` element. Lines starting with `-` have `class="diff-removed"` (red). Lines starting with `+` have `class="diff-added"` (green). Hunk headers (`@@`) have `class="diff-hunk"` (blue/dim). Verify via DevTools Elements panel.

### 5. Chat ↔ Terminal tab toggle — state preservation

1. Open any task in Chat tab. Confirm the connection dot is green (WS open).
2. Click the "Terminal" tab
3. **Expected:** The terminal panel becomes visible. The ttyd iframe loads (or is already loaded). The Chat panel is hidden via `display:none` (verify: `document.getElementById('panel-chat-wrap').style.display` returns `'none'`).
4. Click the "Chat" tab
5. **Expected:** Chat panel becomes visible again with all prior messages intact. The connection dot is still green — the WebSocket was NOT closed during the tab switch (verify via Network → WS tab: no new WebSocket handshake occurred).

### 6. Terminal toggle still works (E2E regression)

1. Click the terminal toggle button (`#terminal-toggle`)
2. **Expected:** `#terminal-area` collapses (gains `.collapsed` class). Click again — it expands. The `#terminal-toggle` button is present and functional at all times.
3. Verify via DevTools: `document.getElementById('terminal-area')` is not null even when Chat tab is active.

### 7. No-task empty state

1. Refresh the page without clicking any task card
2. **Expected:** The bottom panel shows the "Terminal" tab active. If you manually click "Chat" tab, the ChatPanel shows an empty state message (e.g., "Select a task to start chatting" or similar placeholder). No errors in browser console.

---

## Edge Cases

### Streaming bubble during agent response

1. While an agent is actively running (Connect WS, send a prompt that takes >1s to respond):
2. **Expected:** A "pending" bubble appears in the message list with the accumulating text. The bubble has a `chat-bubble--pending` CSS class and a pulsing opacity animation. The pending bubble is replaced by a finalized agent bubble when `message_end` fires.

### WS reconnect after server bounce

1. Open Chat tab for a task (confirm green dot)
2. Stop the Go server (Ctrl+C)
3. **Expected:** Connection dot turns red/grey within 1-2s
4. Restart the server
5. **Expected:** Connection dot turns green within ~4s (3s reconnect timer + connection time). No page refresh needed.

### Abort button visibility

1. While an agent is running on a task (agentRunning.value includes the task ID):
2. **Expected:** The Send button in ChatInput is disabled. An "Abort" button is visible. Clicking Abort sends `{type:"abort"}` over the WS.
3. When agent_end fires:
4. **Expected:** Send button re-enables. Abort button disappears.

---

## Failure Signals

- **Chat tab missing**: If clicking a task and then "Open Chat ↓" shows no panel, check that `activeChatTask.value` is being set in App.tsx `openModal()`. Verify `bottomPanelTab.value` changes to `'chat'`.
- **No WS connection (grey dot after 5s)**: Check Network → WS — did an upgrade attempt occur? If no WS frame at all, `useAgentWS` mount is not executing — verify `ChatPanelInner` is rendering (task selected + project name non-null).
- **History not loading**: `GET /workspace/api/projects/workspace/tasks/{id}/comments` must return `[]` or a non-empty array. A 404 means the task ID doesn't exist in the current project. A `null` response would cause `messages.value` to start empty (caught silently).
- **Terminal tab broken after adding Chat**: `document.getElementById('terminal-area')` returning null means `QuakeTerminal` was conditionally rendered (wrong). It must be inside `#panel-terminal-wrap` at all times. Check App.tsx for conditional render vs `display:none`.
- **E2E failures in terminal-toggle.spec.ts**: The test requires `#terminal-area` and `#terminal-toggle` in the DOM. If these fail, `QuakeTerminal` was accidentally conditionally rendered or the IDs changed.
- **Diff CSS not applying**: If diff blocks render as plain code blocks instead of colored spans, the `marked.use` renderer override didn't register. Check that `lib/markdown.ts` calls `marked.use` with the code override BEFORE any `renderMarkdown` call. Verify in DevTools that the rendered HTML contains `class="diff-block"` not `class="language-diff"`.

---

## Requirements Proved By This UAT

- **R029 (Rich Agent Response Rendering)** — markdown + unified diff rendering implemented; `.diff-added`/`.diff-removed`/`.diff-hunk` CSS classes applied via renderDiff; tool summaries render as collapsed grey-bordered MessageBubble
- **R033 (Chat / Terminal Panel Toggle)** — Chat|Terminal tabbed panel live; display:none isolation preserves WS and ttyd state; toggle confirmed by E2E terminal-toggle.spec.ts passing; visual toggle confirmed in browser smoke

---

## Not Proven By This UAT

- Interactive prompt widgets (select, confirm, input, editor) — deferred to S03
- Image paste → thumbnail → gsd — deferred to S04
- Drag-resize of bottom panel height — deferred to S04
- Subtask-as-instructions prompt building — deferred to S04
- Multi-tab WS fanout (same session visible in two browser tabs simultaneously) — deferred to S04/operational verification
- gsd binary actually present and responding — this UAT validates the UI plumbing; real gsd response requires the binary in PATH

---

## Notes for Tester

- The connection dot reflects live WS state. Green = WebSocket `onopen` fired and no subsequent `onclose`. If gsd is not in PATH, the server accepts the WS upgrade but the subprocess fails — the WS stays open but no agent events arrive. This is expected behavior; the dot will still be green.
- The Abort button only appears when `agentRunning.value` includes the task ID. This signal is populated by `agent_start` WS events from the server. Without a running gsd process, Abort never appears.
- `postComment` for user messages is fire-and-forget. If it fails silently, the chat still works — the message shows in the chat but will not appear in the REST history on next page load. For UAT purposes, you can verify persistence by reloading the page and checking if the message reappears (it will if gsd stored it via `message_end`; user-sent optimistic messages persist via `postComment`).
- The "Open Chat ↓" button in TaskModal both sets `activeChatTask` AND sets `bottomPanelTab = 'chat'`. If you click a task card (which sets `activeChatTask` via `openModal`) without clicking "Open Chat ↓", the Chat tab is targeted but the panel may still show Terminal — you have to click the Chat tab manually or use the button.
