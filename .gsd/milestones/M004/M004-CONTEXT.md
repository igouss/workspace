# M004: Agent Chat Interface & Kanban Workflow Integration

**Gathered:** 2026-03-15
**Status:** Ready for planning

## Project Description

Workspace Manager — a Go web app running on the homelab (behind Tailscale + Caddy) that manages development via a browser UI. It provides a per-project Kanban board, tmux terminal sessions, and GSD doc viewer. The frontend is Vite + TypeScript + Preact. M003 migrated the frontend to this stack; M004 adds the agent collaboration layer on top.

## Why This Milestone

The current agent integration is primitive: a one-shot stdin prompt, read-only SSE log stream, no conversation history, no way to respond to GSD's interactive prompts. The workflow loop (create ticket → assign → GSD works → review → done) requires bidirectional communication, persistent history, and tight Kanban integration. This milestone makes the agent a first-class collaborator.

## User-Visible Outcome

### When this milestone is complete, the user can:

- Open a task, switch to the Chat panel at the bottom of the screen, and have a full conversation with GSD — send messages, see streamed responses with markdown and diff rendering, pick up the thread across browser closes because history is saved as comments
- See GSD's interactive prompts (multi-choice, confirm, free text, editor) rendered as UI widgets in the chat panel and respond with a click or keystroke
- Paste a screenshot or image into the chat input and have it sent to the agent
- Watch the Kanban card auto-move from planning → in_progress when the agent starts, and → testing when it signals done, without touching the board manually
- Toggle the bottom panel between Chat and Terminal views (same panel, same resize handle)

### Entry point / environment

- Entry point: Browser at `https://fedora.mist-walleye.ts.net/workspace/`
- Environment: Homelab, Vite dev server at :5173 proxied via Caddy; Go backend at :7690
- Live dependencies involved: gsd-2 subprocess (RPC mode over stdin/stdout), SQLite DB

## Completion Class

- Contract complete means: Go tests prove WebSocket lifecycle, comment CRUD, workflow state transitions; TypeScript tests prove message rendering, widget state machine
- Integration complete means: Full prompt→stream→comment→advance cycle works in browser against live gsd-2 process
- Operational complete means: Multiple browser tabs on the same task see the same live events; WS reconnects cleanly on disconnect

## Final Integrated Acceptance

To call this milestone complete, we must prove:

- Send a message from the browser → gsd processes it → response streams back in the chat panel with correct markdown/diff rendering
- Close and reopen the task modal → full conversation history loads from comments
- gsd issues a multi-choice extension_ui_request → select widget appears in chat → user clicks option → gsd continues
- Task auto-advances: planning → in_progress on agent_start, → testing on agent_end
- Paste image into chat input, submit → image appears in chat history, gsd receives it

## Risks and Unknowns

- **WS + gsd subprocess goroutine lifecycle** — Go must route WS messages to the correct stdin pipe and fanout gsd stdout to potentially multiple WS clients on the same task; goroutine leak and race conditions are the primary risk
- **extension_ui_request round-trip** — gsd blocks stdin waiting for extension_ui_response; if the WS client disconnects mid-prompt, gsd hangs; need timeout or pipe-close strategy
- **Large message streaming** — message_update events fire for every token; frontend must accumulate them without a full re-render each time (signals help but need care)
- **Image encoding** — gsd RPC accepts `images?: ImageContent[]` with base64 data URIs; need to convert browser clipboard Blob to base64 without blocking the UI

## Existing Codebase / Prior Art

- `internal/server/server.go` — `handleProjectTaskAgent{Post,Delete}`, `runAgentGoroutine`, `activeAgents sync.Map` — replace with WS-based session manager
- `internal/sse/broker.go` — SSE fan-out for board events stays; agent events move to WS
- `internal/db/schema.go` — `applySchema` + `migrations[]` pattern; add `task_comments` and `task_agent_sessions` tables here
- `internal/db/tasks.go` — `GetTask`, `UpdateTask`, `CreateTask` patterns to follow
- `web/src/components/QuakeTerminal.tsx` + `QuakeTerminal.css` — the resize/toggle/maximize pattern to replicate for the shared bottom panel
- `web/src/hooks/useSSE.ts` — SSE hook pattern; a `useAgentWS` hook follows same structure
- `web/src/components/AgentPanel.tsx` — replaced entirely by ChatPanel
- `web/src/lib/markdown.ts` — existing `renderMarkdown()`; extend with diff rendering
- `web/src/state.ts` — signal patterns; add chatMessages, activeAgentTask signals

> See `.gsd/DECISIONS.md` for all architectural and pattern decisions — it is an append-only register; read it during planning, append to it during execution.

## Relevant Requirements

- R-M4-001 through R-M4-010 — new requirements, all owned by this milestone
- nhooyr.io/websocket v1.8.17 — already added to go.mod during investigation

## Scope

### In Scope

- WebSocket endpoint per task: `GET /workspace/api/projects/{name}/tasks/{id}/agent/ws`
- Bidirectional: frontend sends `{type:"prompt",...}` and `{type:"extension_ui_response",...}` and `{type:"abort"}`; server proxies to gsd stdin
- gsd stdout events forwarded over WS to frontend (and fanned out to all connected clients on same task)
- `task_comments` table: (id, task_id, author, body, comment_type, created_at) — stores agent events and user messages
- Comments API: GET/POST `/workspace/api/projects/{name}/tasks/{id}/comments`
- Kanban workflow automation: agent_start → in_progress, agent_end → testing (with SSE broadcast)
- Chat panel in the bottom of App.tsx (sibling to QuakeTerminal, sharing the slot)
- Panel toggle: "Chat" and "Terminal" tabs; drag-handle resize identical to terminal
- Rich rendering: markdown (existing), diff hunks (new), tool call summary (collapsed), agent event badges (tool_execution_start/end, turn boundaries)
- Interactive widgets: select (radio list), confirm (yes/no), input (text field), editor (textarea) — rendered inline in chat as the event arrives
- Image paste: clipboard paste event → base64 → attached to next prompt send
- Subtask-as-instructions: when building the initial prompt for a task, append subtask titles in order

### Out of Scope / Non-Goals

- Running agent without a kanban task context
- Multi-agent parallel sessions on the same task (one active session per task)
- Persisting the full gsd session file across restarts (comments are the record)
- Agent invoked from outside this workspace UI

## Technical Constraints

- Go 1.24, pure-Go SQLite (modernc.org), nhooyr.io/websocket v1.8.17 (just added)
- Preact + signals — replace-not-mutate rule for signal reactivity
- `marked` + `DOMPurify` already in package.json — use for markdown rendering
- No new npm packages without strong justification (diff rendering: write it, ~50 lines)
- All existing 16 Playwright E2E tests must remain green
- No CGO

## Integration Points

- **gsd-2 RPC process** — spawned as subprocess in project dir; JSON lines in/out; `--mode rpc --no-session` flags; cmd path from `exec.LookPath(s.AgentCmd)`
- **SSE broker** — board events (task_created, task_updated) continue via existing SSE; agent events (agent_started, agent_done) also published via SSE so the board header ▶ indicator updates live
- **nhooyr.io/websocket** — Go WS library, now in go.mod; used for the `/agent/ws` endpoint
- **Caddy** — WS upgrade passes through transparently; no Caddy config changes needed

## Open Questions

- **WS disconnect mid-prompt**: if user closes tab while gsd is waiting for extension_ui_response, should we time out the UI request (30s) and send a cancelled response, or kill the process? — current thinking: send `{type:"extension_ui_response", id:..., cancelled:true}` then cancel the context after 60s of no WS client
- **Comment granularity**: store every `message_update` event (noisy) or only `message_end`? — store `message_end` (one comment per completed assistant message) plus `tool_execution_end` summaries; skip streaming deltas
