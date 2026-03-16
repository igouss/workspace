---
id: M004
provides:
  - WebSocket endpoint per task — GET /workspace/api/projects/{name}/tasks/{id}/agent/ws
  - agentSession struct with stdinMu, firstPromptSent, pendingUITimer, clients sync.Map
  - runSessionGoroutine broadcasting gsd stdout JSON lines to all WS clients
  - task_comments SQLite table — CreateComment, ListComments, Comment struct
  - GET/POST /workspace/api/projects/{name}/tasks/{id}/comments REST endpoints
  - agent_start event → UpdateTask status=in_progress + SSE agent_started broadcast
  - agent_end event → UpdateTask status=testing + SSE agent_done broadcast
  - message_end → CreateComment(comment_type="agent"); tool_execution_end → CreateComment(comment_type="tool")
  - extension_ui_request forwarded verbatim to WS clients; extension_ui_response forwarded to gsd stdin
  - D065 — 60s cancelled:true timer on last-client WS disconnect during pending UI request
  - useAgentWS(projectName, taskId) hook — WS per task, REST comment seed, stable signals, 3s reconnect
  - ChatPanel component (ChatPanelInner, MessageBubble, ChatInput) in web/src/components/ChatPanel.tsx
  - renderDiff(code: string): string in web/src/lib/markdown.ts; marked.use override for diff/patch blocks
  - Bottom panel Chat|Terminal tab bar using display:none isolation (preserves WS + ttyd iframe)
  - RpcExtensionUIRequest discriminated union; PromptWidget (4 variants); ChatInput.blocked prop
  - pendingUIRequest Signal exposed from useAgentWS hook; D077 double-reader bug fixed in server.go
  - ImageContent interface; handlePaste with FileReader base64 encoding; thumbnail strip in ChatInput
  - ListChildTasks(parentID) DB function; firstPromptSent one-shot subtask injection in clientReaderGoroutine
  - bottomPanelHeight signal + drag-resize handle in App.tsx; height clamped [100, 800]px
  - AgentPanel removed; agentLogLines signal removed; agent_log SSE handler removed
key_decisions:
  - D063: Agent communication upgraded from SSE log to WebSocket bidirectional proxy
  - D064: Comment granularity — message_end + tool_execution_end only; skip streaming deltas
  - D065: WS disconnect during extension_ui_request — send cancelled:true after 60s
  - D066: ChatPanel is the bottom panel slot; QuakeTerminal becomes a tab within it
  - D067: task_comments table added via migrations[] with CREATE TABLE IF NOT EXISTS guard
  - D068: Old POST/DELETE agent handlers removed; replaced by WS handler with new test suite
  - D069: agent_start hardcodes in_progress; agent_end hardcodes testing (not nextStatus())
  - D070: server.New() variadic staticFS — nil=404 in tests, non-nil=SPA in production
  - D071: E2E port moved to 7691; webServer pre-builds Vite; resolves systemd :7690 collision
  - D072: useRef(signal(...)) for stable per-hook-instance Preact signals
  - D073: sendRef for stable WS send callback across reconnects
  - D074: display:none tab isolation — both panel wrappers always in DOM
  - D075: extension_ui_request clear at send() site, not dispatchEvent()
  - D076: PromptWidget uses useSignal for per-mount ephemeral state
  - D077: conn.CloseRead() removed from clientReaderGoroutine — double-reader bug fix
  - D078: firstPromptSent check+set inside stdinMu — race-safe one-shot injection
  - D079: onPaste e.preventDefault() scoped to image items only
  - D080: bottomPanelHeight read in JSX render path to establish Preact signal subscription
patterns_established:
  - agentSessions sync.Map keyed by int64 taskID, value *agentSession
  - LoadOrStore prevents duplicate subprocess spawn on concurrent WS connects
  - runSessionGoroutine broadcasts raw JSON line before event-type dispatch
  - clientReaderGoroutine runs inline in handler goroutine (handler IS the reader)
  - RETURNING id, created_at in INSERT → scan int64 ts → time.Unix(ts, 0)
  - useRef(signal(...)) for stable per-hook-instance signals that survive re-renders
  - sendRef pattern for stable send() callback across WS reconnects
  - display:none tab pattern for bottom panels that must preserve internal state
  - fire-and-forget postComment inside onSend — WS prompt goes regardless of comment persistence
  - Race-safe one-shot session state: bool field on agentSession, read+write only inside stdinMu.Lock()
  - FileReader async onload → strip data URI prefix → append to signal array (never in-place mutation)
  - Drag resize: mousedown captures startY+startH, document-level mousemove/mouseup, mouseup removes both listeners
observability_surfaces:
  - go test ./internal/server/... -run TestProjectTaskAgentWS — WS lifecycle, goroutine stability, event routing
  - GET /workspace/api/projects/{name}/tasks/{id}/comments — inspect comment history after any agent session
  - curl http://localhost:7691/workspace/api/projects/workspace/tasks/9999/comments → 404 {"error":"..."}
  - sqlite3 <db_file> "SELECT * FROM task_comments LIMIT 5;" — comment persistence after real agent session
  - bottomPanelTab.value in browser console — 'chat' or 'terminal'
  - activeChatTask.value — which task is in the chat panel
  - document.getElementById('panel-terminal-wrap').style.display — '' (visible) or 'none' (hidden)
  - handle.pendingUIRequest.value — RpcExtensionUIRequest | null; ground truth for widget state
  - document.getElementById('bottom-panel').style.height — confirms signal driving inline style
  - server stdout: "agentSession %d: prepended %d subtasks to first prompt"
requirement_outcomes:
  - id: R027
    from_status: active
    to_status: validated
    proof: "WS endpoint live; agentSession struct; 5 WS Go tests prove connect+stream, advances, comment persistence, multi-client fan-out, goroutine cleanup (±2 NumGoroutine)"
  - id: R028
    from_status: active
    to_status: validated
    proof: "task_comments table; CreateComment on message_end/tool_execution_end; ListComments; GET/POST /comments REST endpoints tested including 404 on missing task"
  - id: R029
    from_status: active
    to_status: validated
    proof: "renderDiff in lib/markdown.ts; marked.use override routes diff/patch blocks; .diff-added/.diff-removed/.diff-hunk CSS; MessageBubble renders via renderMarkdown(); npm run build exits 0"
  - id: R030
    from_status: active
    to_status: validated
    proof: "TestProjectTaskAgentWS_ExtensionUIRoundTrip proves full WS→stdin round-trip; PromptWidget 4 variants; ChatInput.blocked; TypeScript discriminated union; 16/16 E2E green"
  - id: R031
    from_status: active
    to_status: validated
    proof: "ImageContent interface; handlePaste with FileReader base64; thumbnail strip with remove buttons; images spread into RpcCommand on send; npm run build exits 0; 16/16 E2E green"
  - id: R032
    from_status: active
    to_status: validated
    proof: "TestProjectTaskAgentWS_AgentStartAdvance proves planning→in_progress; TestProjectTaskAgentWS_AutoAdvance proves agent_end→testing; both hardcoded per D069"
  - id: R033
    from_status: active
    to_status: validated
    proof: "Chat|Terminal tab bar in App.tsx; display:none isolation; bottomPanelHeight signal + drag-resize handle; height clamped [100,800]px; 16/16 E2E green including terminal-toggle.spec.ts"
  - id: R034
    from_status: active
    to_status: validated
    proof: "ListChildTasks in db/tasks.go; firstPromptSent bool on agentSession; check+set inside stdinMu.Lock(); ## Subtasks prefix prepended to first prompt only; go test ./... passes"
  - id: R035
    from_status: active
    to_status: validated
    proof: "POST /comments handler live; accepts body+comment_type; returns 201 with created Comment; author from Tailscale-User-Login header; TestProjectTaskComments_CreateAndList passes"
duration: ~4h total (S01: ~2.5h, S02: ~90m, S03: ~35m, S04: ~30m)
verification_result: passed
completed_at: 2026-03-16
---

# M004: Agent Chat Interface & Kanban Workflow Integration

**Replaced the primitive SSE agent log with a bidirectional WebSocket chat panel — full conversation with persistent history, markdown/diff rendering, interactive prompt widgets, image paste, kanban workflow automation, and drag-resize panel — all 9 new requirements validated, all 16 E2E tests green.**

## What Happened

Four slices built the milestone bottom-up in strict dependency order. Each slice delivered its contract cleanly and passed a verification gate before the next began.

**S01 — WebSocket Proxy + Comments + Workflow Backend** replaced the entire old POST/DELETE agent handler infrastructure with `agentSession`-based WS proxy. The three-task slice established the DB layer first (task_comments table, CreateComment/ListComments), then the WS proxy (agentSessions sync.Map, LoadOrStore-gated subprocess spawn, runSessionGoroutine broadcasting raw JSON lines, clientReaderGoroutine inline in the handler), then REST endpoints and E2E regression. Key complications resolved: systemd held :7690 permanently so E2E moved to :7691; the M004 branch had dropped go:embed so it was restored with a variadic staticFS pattern that keeps tests unaffected; two pre-existing E2E bugs (hardcoded port, hidden checkbox toBeVisible) were fixed. Delivered 13 new/modified Go tests, all green.

**S02 — Chat Panel + History + Rich Rendering** built the TypeScript side of the WS contract. Four tasks: type contracts + diff renderer (Comment/ChatMessage/AgentEvent/RpcCommand in types.ts; getComments/postComment in api.ts; renderDiff with marked v15 RendererObject override); useAgentWS hook (D072 useRef(signal(...)) for stable signals, D073 sendRef for stable send callback, WS teardown nulls onclose before close to prevent reconnect race, history seed failure silently swallowed); ChatPanel/ChatPanelInner/MessageBubble/ChatInput with auto-scroll sentinel and pending streaming animation; App.tsx restructured with display:none tab isolation (D074) so WS and ttyd iframe survive tab switches. AgentPanel deleted. TaskModal got an "Open Chat ↓" button. 16/16 E2E green.

**S03 — Interactive Prompt Widgets** added the remaining type safety and the interactive widget layer. RpcExtensionUIRequest discriminated union (select/confirm/input/editor) replaced the catch-all in AgentEvent. pendingUIRequestRef (D072 pattern) exposed from useAgentWS. Clear-at-send (D075) — widget disappears the moment user responds, without waiting for any server ack. PromptWidget renders all 4 variants with cancel buttons; ChatInput gains a blocked prop. The round-trip Go test exposed a latent double-reader bug: clientReaderGoroutine called conn.CloseRead() then entered a wsjson.Read loop — two concurrent readers caused a protocol error on any data frame from client. Fixed by removing CloseRead (D077). TestProjectTaskAgentWS_ExtensionUIRoundTrip passes in <1s.

**S04 — Image Paste + Subtask Instructions + Panel Polish** delivered three orthogonal low-risk features. Backend: ListChildTasks DB function; firstPromptSent bool on agentSession checked+set inside stdinMu.Lock() (D078) prevents double-injection from concurrent clients; ## Subtasks markdown prefix prepended to first prompt only. Frontend: ImageContent interface; handlePaste with FileReader base64 encoding (e.preventDefault() scoped to image items per D079); thumbnail strip with remove buttons; image-only sends allowed. Panel: bottomPanelHeight signal read in JSX render path (D080) to establish Preact subscription; drag-resize handle with document-level mousemove/mouseup listeners that self-remove on mouseup; max-height constraint removed. All 31 requirements validated.

## Cross-Slice Verification

**Success criterion: User can send a message in chat and see streamed response with markdown and diff rendering**
- ✅ useAgentWS hook opens WS to /agent/ws, sends RpcCommand JSON, receives events; message_update accumulates in pendingDelta signal; message_end finalizes as ChatMessage
- ✅ MessageBubble renders all content through renderMarkdown() which includes the diff renderer
- ✅ renderDiff routes diff/patch code blocks through .diff-added/.diff-removed/.diff-hunk CSS classes
- ✅ npm run build exits 0 with zero warnings; 47 modules transformed

**Success criterion: Conversation history survives task close/reopen**
- ✅ task_comments table populated by CreateComment on message_end (comment_type="agent") and tool_execution_end (comment_type="tool")
- ✅ useAgentWS seeds history via GET /comments on mount; history load failure swallowed (chat still works)
- ✅ GET /workspace/api/projects/{name}/tasks/{id}/comments returns []Comment sorted by created_at ASC
- ✅ TestProjectTaskComments_CreateAndList, TestProjectTaskComments_Isolation pass

**Success criterion: Interactive prompts render as UI widgets; user response flows back to gsd**
- ✅ TestProjectTaskAgentWS_ExtensionUIRoundTrip: fake gsd emits extension_ui_request → test sends extension_ui_response over WS → gsd stdin receives it → round-trip completes in <1s (0.01s actual)
- ✅ PromptWidget renders select/confirm/input/editor variants; Cancel button sends cancelled:true
- ✅ ChatInput textarea disabled while widget active (blocked prop)
- ✅ D077 double-reader bug fixed — every extension_ui_response actually reaches gsd stdin

**Success criterion: Paste image into chat → sent to agent → visible in history**
- ✅ handlePaste in ChatInput: FileReader.readAsDataURL → strip data: prefix → ImageContent{type:'image',source:{type:'base64',...}}
- ✅ Thumbnail strip renders on paste; per-image remove buttons work
- ✅ On send, images spread into RpcCommand prompt variant as images[] field
- ✅ npm run build exits 0; ImageContent type safe at compile time

**Success criterion: Task auto-advances on agent_start and agent_end**
- ✅ TestProjectTaskAgentWS_AgentStartAdvance: agent_start event → task status = in_progress, confirmed by GetTask
- ✅ TestProjectTaskAgentWS_AutoAdvance: agent_end event → task status = testing, confirmed by GetTask
- ✅ SSE agent_started/agent_done still published (board header indicators work)

**Success criterion: Chat and Terminal toggle cleanly with identical resize behavior**
- ✅ Chat|Terminal tab bar in App.tsx; display:none isolation (D074) — both wrappers always in DOM
- ✅ bottomPanelHeight signal drives #bottom-panel inline style; clamped [100, 800]px
- ✅ Drag-resize handle with ns-resize cursor; document-level listeners self-cleanup on mouseup
- ✅ terminal-toggle.spec.ts passes — #terminal-area and #terminal-toggle never leave DOM

**Success criterion: All 16 existing Playwright E2E tests remain green**
- ✅ npm --prefix web run e2e → 16 passed (8.8s) — confirmed at milestone close

## Requirement Changes

- R027: active → validated — WS endpoint live; 5 Go WS tests prove connect+stream, workflow advances, comment persistence, multi-client fan-out, goroutine cleanup (±2 NumGoroutine)
- R028: active → validated — task_comments table; CreateComment on message_end/tool_execution_end; ListComments; GET/POST REST endpoints tested
- R029: active → validated — renderDiff + marked override; MessageBubble renders via renderMarkdown(); CSS diff classes; npm run build 0 warnings
- R030: active → validated — TestProjectTaskAgentWS_ExtensionUIRoundTrip proves full WS→stdin round-trip; PromptWidget 4 variants; ChatInput blocked; discriminated union types
- R031: active → validated — ImageContent interface; handlePaste + FileReader; thumbnail strip + remove; images in RpcCommand; npm run build 0 warnings; 16/16 E2E green
- R032: active → validated — TestProjectTaskAgentWS_AgentStartAdvance (in_progress) + TestProjectTaskAgentWS_AutoAdvance (testing); both hardcoded per D069
- R033: active → validated — Chat|Terminal tabs; display:none isolation; drag-resize; bottomPanelHeight signal; 16/16 E2E green including terminal-toggle.spec.ts
- R034: active → validated — ListChildTasks; firstPromptSent inside stdinMu; ## Subtasks prefix; go test ./... passes
- R035: active → validated — POST /comments handler; 201 response; TestProjectTaskComments_CreateAndList passes

## Forward Intelligence

### What the next milestone should know

- **WS protocol is raw JSON strings**: gsd stdout lines are broadcast as `wsjson` strings (not structured objects). Frontend receives `string` payloads and must `JSON.parse()` each. The client sends `RpcCommand`-shaped objects. This is permanent — don't change it.
- **Comment seeding pattern established**: GET /comments returns []Comment sorted ASC. comment_type is "agent", "tool", or "user". The chat panel seeds history from this on mount. POST /comments creates user comments with author from Tailscale-User-Login header.
- **D072 pattern is load-bearing**: useRef(signal(...)) for hook-instance signals. Any new hook that needs stable signals across re-renders must follow this. useSignal is for per-mount ephemeral component state only (D076).
- **display:none tab isolation (D074) is permanent**: conditional rendering unmounts WS connections and ttyd iframes. Both #panel-chat-wrap and #panel-terminal-wrap must stay in DOM at all times.
- **E2E port is 7691**: :7690 is held by the production systemd service. All future E2E work uses :7691.
- **agentSessions LoadOrStore**: one gsd process per task at a time. No admin/abort route exists for stuck sessions. If this becomes a problem, add a DELETE /agent/ws or PATCH admin route.
- **marked.use is idempotent-accumulating**: calling it multiple times stacks renderers. Don't call marked.use with a code override more than once.

### What's fragile

- **Abandoned widget on tab close** — gsd blocks on stdin forever if user closes tab while PromptWidget is active. WS disconnect does not yet send cancelled:true. D065 handles the 60s timer for normal disconnect but the cancelled:true path needs end-to-end validation in a real session.
- **postComment fire-and-forget** — user messages sent via POST /comments have no retry. If the server is down when the user sends, the comment is lost (optimistic UI still shows it). Acceptable for homelab but a known data loss path.
- **goroutine NumGoroutine assertions** — TestProjectTaskAgentWS_ConnectAndStream asserts ±2 stability. Sensitive to test parallelism. Keep tolerance at ±2 or increase if flaky on a loaded CI machine.
- **WS message_end content extraction** — assumes evt.message.content is `{type:'text', text: string}[]`. If gsd ever sends a different content structure, text extraction silently produces empty strings.
- **bottomPanelHeight not persisted** — resets to 300px on page reload. One-liner fix: read from localStorage in signal initializer.
- **imagesRef signal mutation** — images are appended by value replacement (new array), not push(). If a future contributor uses `.push()`, thumbnails won't re-render. The pattern is documented but easy to get wrong.

### Authoritative diagnostics

- `go test ./internal/server/... -v -run TestProjectTaskAgentWS` — most informative test; shows subprocess PID, WS connect/disconnect, goroutine stability
- `npm --prefix web run e2e` — definitive regression check; must always show 16 passed
- `curl http://localhost:7691/workspace/api/projects/workspace/tasks/9999/comments` → 404 JSON — confirms error handling
- `sqlite3 ~/.local/share/workspace-manager/data.db "SELECT * FROM task_comments LIMIT 5;"` — confirms comment persistence after real agent session
- `bottomPanelTab.value` in browser console — 'chat' or 'terminal'
- `handle.pendingUIRequest.value` in DevTools — null=idle, object=widget rendered
- Browser DevTools Network → WS filter — inspect frames; close code 1006 = server not listening
- `grep "prepended.*subtasks" <server-log>` — confirms subtask injection fired

### What assumptions changed

- **Port :7690 assumed available for E2E** — production systemd holds it permanently. All future E2E uses :7691.
- **go:embed assumed present from M003 branch** — it was dropped. Must be treated as "re-add if E2E fails on SPA routing."
- **clientReaderGoroutine assumed read-only** — it had a latent double-reader bug (conn.CloseRead + wsjson.Read fighting over the connection) that only became visible when a test actually sent data from client to server. The bug existed since S01 and was harmless until S03.
- **marked v15 RendererObject** — returns `false` to fall through to default renderer. Confirmed by reading node_modules/marked/lib/marked.d.ts before implementation. No surprise.

## Files Created/Modified

- `internal/db/comments.go` — new: Comment struct, CreateComment, ListComments
- `internal/db/comments_test.go` — new: 4 table-driven tests
- `internal/db/schema.go` — task_comments in migrations[]; already-exists guard; doc comment updated to 6 tables
- `internal/db/db_test.go` — TestOpenCreatesSchema table count 5 → 6
- `internal/db/tasks.go` — added ListChildTasks(parentID int64) ([]Task, error)
- `internal/server/server.go` — agentSession struct + agentSessions sync.Map; handleProjectTaskAgentWS; runSessionGoroutine; clientReaderGoroutine (D077 CloseRead removed); GET/POST comments handlers + routes; variadic staticFS in New(); handleWorkspace SPA serving; firstPromptSent + subtask injection in clientReaderGoroutine
- `internal/server/server_test.go` — removed old POST/DELETE agent tests; added wsGSD + dialWS/readWSEvent helpers; 5 WS tests + 4 REST comments tests; uiRoundTripGSD + TestProjectTaskAgentWS_ExtensionUIRoundTrip
- `main.go` — embed + io/fs imports; //go:embed all:web/dist; fs.Sub; passes distFS to server.New()
- `web/playwright.config.ts` — port 7691; webServer builds Vite + runs Go; readiness URL → /workspace/api/projects
- `web/e2e/sse-propagation.spec.ts` — replaced hardcoded BASE_URL with baseURL fixture
- `web/e2e/label-create.spec.ts` — replaced toBeVisible()+check() on hidden checkbox with click() on visible button
- `web/src/types.ts` — Added Comment, ChatMessage, AgentEvent, RpcCommand, RpcExtensionUIRequest (discriminated union), ImageContent interfaces
- `web/src/api.ts` — Added getComments, postComment exports
- `web/src/lib/markdown.ts` — Added marked.use code renderer override; renderDiff; escapeHtml
- `web/src/hooks/useAgentWS.ts` — new: WS per task, REST seed, stable signals (D072), sendRef (D073), reconnect, agentRunning integration, pendingUIRequest signal, extension_ui_response clear-at-send (D075)
- `web/src/state.ts` — Added activeChatTask, bottomPanelTab, bottomPanelHeight signals; removed agentLogLines
- `web/src/components/ChatPanel.tsx` — new: ChatPanel, ChatPanelInner, MessageBubble, ChatInput (with handlePaste, thumbnail strip, blocked prop); PromptWidget (4 variants)
- `web/src/components/ChatPanel.css` — new: bubble styles, diff block colors, connection dot, input bar, pending animation, prompt-widget CSS family, chat-image-preview styles
- `web/src/components/App.tsx` — Added bottom panel with Chat|Terminal tabs (display:none isolation); handleResizeMouseDown; resize handle div; inline style height; openModal sets activeChatTask; imported bottomPanelHeight
- `web/src/components/App.css` — Added #bottom-panel, #panel-tabs, .panel-tab, .panel-resize-handle styles; removed max-height/min-height from #panel-chat-wrap
- `web/src/components/TaskModal.tsx` — Removed AgentPanel; added "Open Chat ↓" button
- `web/src/hooks/useSSE.ts` — Removed agentLogLines import + agent_log handler
- `web/src/components/AgentPanel.tsx` — DELETED
- `web/src/components/AgentPanel.css` — DELETED
- `.gsd/DECISIONS.md` — Appended D063–D080
