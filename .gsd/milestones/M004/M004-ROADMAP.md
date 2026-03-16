# M004: Agent Chat Interface & Kanban Workflow Integration

**Vision:** Replace the primitive SSE agent log with a bidirectional chat panel — full conversation with GSD, persistent history, interactive prompt widgets, image paste, diff rendering, and tight Kanban workflow automation.

## Success Criteria

- User can send a message to GSD in the chat panel and see the streamed response with markdown and diff rendering
- Conversation history survives task close/reopen (loaded from task_comments table)
- Interactive prompts (select, confirm, free text, editor) render as UI widgets; user response flows back to gsd
- Paste image into chat → sent to agent → visible in history
- Task auto-advances: planning → in_progress on agent_start, → testing on agent_end
- Chat and Terminal toggle cleanly in the shared bottom panel with identical resize behavior
- All 16 existing Playwright E2E tests remain green

## Key Risks / Unknowns

- WS + subprocess goroutine lifecycle — routing, fanout to multiple clients, no leaks
- extension_ui_request round-trip — gsd blocks on response; disconnected client must not hang gsd forever
- Streaming token accumulation — message_update fires per token; must not re-render full tree each time

## Proof Strategy

- WS lifecycle risk → retire in S01 by proving Go tests: connect WS, send prompt, receive agent events, disconnect cleanly (no goroutine leak via goleak or runtime.NumGoroutine)
- extension_ui_request round-trip → retire in S03 by proving: send UI request from mock gsd → frontend renders widget → user responds → Go forwards response to stdin → mock gsd receives it within 5s

## Verification Classes

- Contract verification: Go table-driven tests for WS handler, comments CRUD, workflow transitions; TypeScript unit tests for message accumulation and widget state machine
- Integration verification: full prompt→stream→comment→kanban-advance cycle in browser against live gsd-2 process
- Operational verification: WS reconnect after server bounce; multiple tabs see same events
- UAT / human verification: interactive prompt widgets feel natural; diff rendering is readable; image paste works from macOS clipboard

## Milestone Definition of Done

This milestone is complete only when all are true:

- All 4 slices delivered and verified
- WebSocket endpoint live; gsd RPC proxy bidirectional
- task_comments table populated with conversation history
- Chat panel renders in browser with markdown, diffs, tool summaries, interactive widgets
- Image paste works end-to-end
- Kanban auto-advance verified: agent_start → in_progress, agent_end → testing
- Chat/terminal toggle and drag-resize work
- All 16 Playwright E2E tests green
- Final integrated acceptance scenarios pass in browser

## Requirement Coverage

- Covers: R-M4-001 (WS comms), R-M4-002 (comments), R-M4-003 (rich rendering), R-M4-004 (interactive widgets), R-M4-005 (image paste), R-M4-006 (workflow automation), R-M4-007 (panel toggle), R-M4-008 (subtask instructions), R-M4-009 (resize), R-M4-010 (user comments)
- Partially covers: none
- Leaves for later: R011 (multi-tab fanout beyond same WS session — partially covered by fanout in S01), R012 (parallel sessions)
- Orphan risks: none

## Slices

- [x] **S01: WebSocket Proxy + Comments + Workflow Backend** `risk:high` `depends:[]`
  > After this: `wscat` connects to `/agent/ws?task=N`, sends `{"type":"prompt","message":"hello"}`, receives agent events streamed as JSON lines; task card auto-moves to in_progress then testing; comments appear in DB via `GET /comments`

- [x] **S02: Chat Panel + History + Rich Rendering** `risk:medium` `depends:[S01]`
  > After this: Open task → Chat tab appears at bottom panel → existing comment history loads → type a message → response streams in with markdown headers, bold/italic, code blocks, and unified diff hunks properly color-coded; toggle between Chat and Terminal tabs works

- [x] **S03: Interactive Prompt Widgets** `risk:medium` `depends:[S02]`
  > After this: When GSD issues a multi-choice prompt or confirmation, a widget renders inline in the chat stream — user clicks an option and gsd continues without breaking the conversation

- [ ] **S04: Image Paste + Subtask Instructions + Panel Polish** `risk:low` `depends:[S02]`
  > After this: Paste a screenshot into the chat input → thumbnail preview appears → send → image travels to gsd; drag the panel resize handle to adjust height; subtask titles prepended to agent prompt automatically; all 16 E2E tests green

## Boundary Map

### S01 → S02

Produces:
- `GET /workspace/api/projects/{name}/tasks/{id}/agent/ws` — WebSocket endpoint; upgrades HTTP, accepts `RpcCommand` JSON lines from client, forwards to gsd stdin; streams `AgentSessionEvent | RpcExtensionUIRequest | RpcResponse` JSON lines back
- `GET /workspace/api/projects/{name}/tasks/{id}/comments` — returns `[]Comment{id, task_id, author, role, body, comment_type, created_at}`
- `POST /workspace/api/projects/{name}/tasks/{id}/comments` — creates user-authored comment; returns created comment
- `internal/db`: `CreateComment`, `ListComments`, `Comment` type
- `internal/server`: `agentSessions sync.Map` (taskID → `*agentSession`), `agentSession{cmd, stdin, cancel, clients sync.Map}` struct
- Workflow automation: agent_start event → UpdateTask status=in_progress + SSE broadcast; agent_end event → UpdateTask status=testing + SSE broadcast
- SSE events: `agent_started{task_id}`, `agent_done{task_id, success}` still published so board header indicators work

Consumes: nothing (first slice)

### S01 → S03

Produces:
- `extension_ui_request` events forwarded verbatim over WS to frontend: `{type:"extension_ui_request", id, method:"select"|"confirm"|"input"|"editor", ...}`
- `extension_ui_response` command accepted from WS client: `{type:"extension_ui_response", id, value?|values?|confirmed?|cancelled?}` — forwarded to gsd stdin

Consumes: nothing (first slice)

### S02 → S03

Produces:
- `ChatPanel` component with `messages: ChatMessage[]` prop
- `ChatMessage` union type: `{role:"user"|"agent"|"tool"|"system", content, comment_type, id}`
- `useAgentWS(taskId)` hook: `{send(cmd), messages, connected, pendingUIRequest}`
- `MessageBubble` component: renders markdown + diff (CSS classes `.diff-added`, `.diff-removed`)
- `ToolCallSummary` component: collapsed `▶ tool_name(args…)` + expandable result

Consumes from S01:
- WS endpoint shape (JSON line protocol)
- Comments REST API (GET/POST)

### S02 → S04

Produces:
- `ChatInput` component with `onSend(text, images?)` callback, `onPaste` handler stub
- Bottom panel resize hook `usePanelResize(panelId)` producing `{height, dragHandleProps}`
- Panel tab state: `bottomPanel: 'chat' | 'terminal'` signal

Consumes from S01:
- WS endpoint (for `useAgentWS`)
