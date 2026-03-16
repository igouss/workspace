---
estimated_steps: 12
estimated_files: 9
---

# S04: Image Paste + Subtask Instructions + Panel Polish

**Slice:** S04
**Milestone:** M004

## Goal

Three independent, low-risk features: (1) backend prepends a markdown subtask list to the first agent prompt, (2) pasting an image into the chat input encodes it and sends it with the prompt, (3) the bottom panel has a drag-resize handle so the user can adjust its height.

## Demo

After this slice:
- Open a task with subtasks, send any message in Chat → gsd stdin receives a prompt with a markdown subtask list prepended (first message only)
- Paste a screenshot into the chat input → thumbnail appears in the input bar → Send → WS frame contains `images` array with base64-encoded ImageContent
- Drag the resize handle between the kanban area and bottom panel → panel height adjusts live
- `go test ./...` exits 0; `npm run build` exits 0; `npm run e2e` reports 16/16 green

## Must-Haves

- [ ] `ListChildTasks(parentID int64) ([]Task, error)` added to `internal/db/tasks.go`
- [ ] `agentSession.firstPromptSent bool` field gates subtask injection to first prompt only
- [ ] Injection is race-safe: check+set inside `stdinMu`
- [ ] `ImageContent` type replaces `unknown[]` in `types.ts`
- [ ] `ChatInput` handles `onPaste`, accumulates images, shows thumbnails, passes `images` to `onSend`
- [ ] `bottomPanelHeight` signal in `state.ts` drives `#bottom-panel` height via inline style
- [ ] `.panel-resize-handle` div wired in App.tsx with mousedown→mousemove→mouseup; cleanup on mouseup
- [ ] `max-height: 400px` removed from `#panel-chat-wrap`
- [ ] All 16 E2E tests green

## Proof Level

- This slice proves: integration (T01 backend logic proven by `go test ./...`; T02/T03 frontend proven by `npm run build` + `npm run e2e`)
- Real runtime required: yes (E2E runs against live server)
- Human/UAT required: no (build gate + E2E sufficient for these features)

## Verification

- `go test ./...` exits 0 (T01 adds no regressions; no new unit tests required — subtask injection is internal, not easily unit-tested without a fake gsd)
- `npm --prefix web run build` exits 0, zero warnings
- `npm --prefix web run e2e` reports 16 passed
- **Failure-path diagnostic**: If subtask injection fails, server stdout shows `agentSession <id>: ListChildTasks: <err> — continuing without subtask injection`; the prompt is still delivered unmodified (never blocked). Confirm by running server with a bad DB path and checking stderr.

## Observability / Diagnostics

- T01: `log.Printf("agentSession %d: prepended %d subtasks to first prompt", taskID, len(children))` in `clientReaderGoroutine` — visible in server stdout
- T02: Browser DevTools → Network → WS filter → inspect outgoing frame; `images` key present with base64 data
- T03: `bottomPanelHeight.value` in browser console → confirms signal-driven resize; inspect `document.getElementById('bottom-panel').style.height`

## Integration Closure

- Upstream consumed: `agentSession.stdinMu`, `clientReaderGoroutine` (S01); `ChatInput.onSend` callback signature (S02); `state.ts` signal registry (S02/S03)
- New wiring: `ListChildTasks` called from `clientReaderGoroutine`; `bottomPanelHeight` signal read in `App.tsx` inline style; `ChatInput` `onPaste` prop added and wired in `ChatPanelInner`
- What remains before milestone is end-to-end usable: nothing — S04 is the final slice

## Tasks

- [x] **T01: Add subtask instructions injection to first agent prompt** `est:45m`
  - Why: R034 — gsd needs the subtask breakdown as context; happens only on the first prompt of a session
  - Files: `internal/db/tasks.go`, `internal/server/server.go`
  - Do: Add `ListChildTasks(parentID int64) ([]Task, error)` to db. Add `firstPromptSent bool` to `agentSession`. In `clientReaderGoroutine`, inside `stdinMu.Lock()`, check `type=="prompt"` and `!sess.firstPromptSent` — if so fetch children, build markdown prefix, set `firstPromptSent = true`, merge into message, then encode to stdin.
  - Verify: `go test ./...` exits 0
  - Done when: `go test ./...` passes; code review confirms check+set is inside `stdinMu`

- [ ] **T02: Image paste in ChatInput — thumbnail strip + ImageContent type** `est:45m`
  - Why: R031 — paste a screenshot → agent sees the image
  - Files: `web/src/types.ts`, `web/src/components/ChatPanel.tsx`, `web/src/components/ChatPanel.css`
  - Do: Add `ImageContent` interface + update `RpcCommand` prompt type. Add `images` local signal to `ChatInput`. Wire `onPaste` on the textarea — for each image clipboard item, read as Blob → FileReader → strip `data:...;base64,` prefix → append to signal. Show thumbnail strip with remove buttons above the textarea. On send, pass `images` array; clear signal after send.
  - Verify: `npm --prefix web run build` exits 0, zero warnings
  - Done when: Build passes; thumbnail strip and paste handler present in component

- [ ] **T03: Drag-resize handle + final E2E gate** `est:30m`
  - Why: R033 — panel height must be user-adjustable; also the final verification gate for the full slice
  - Files: `web/src/state.ts`, `web/src/components/App.tsx`, `web/src/components/App.css`
  - Do: Add `bottomPanelHeight = signal<number>(300)` to `state.ts`. Add `<div class="panel-resize-handle">` in App.tsx between `#kanban-area` and `#bottom-panel`. Wire `onMouseDown` → add `mousemove`/`mouseup` listeners on `document` → update `bottomPanelHeight.value` on move → remove listeners on mouseup. Apply `style={{ height: `${bottomPanelHeight.value}px` }}` to `#bottom-panel`. In App.css: add `.panel-resize-handle` styles; remove `max-height: 400px` from `#panel-chat-wrap`.
  - Verify: `npm --prefix web run build` exits 0; `npm --prefix web run e2e` reports 16 passed
  - Done when: 16/16 E2E green; drag handle present in DOM with correct cursor style

## Files Likely Touched

- `internal/db/tasks.go`
- `internal/server/server.go`
- `web/src/types.ts`
- `web/src/components/ChatPanel.tsx`
- `web/src/components/ChatPanel.css`
- `web/src/state.ts`
- `web/src/components/App.tsx`
- `web/src/components/App.css`
