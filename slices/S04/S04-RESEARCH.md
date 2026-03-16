# S04: Image Paste + Subtask Instructions + Panel Polish — Research

**Date:** 2026-03-16

## Summary

S04 is straightforward wiring on top of the fully-built S02/S03 foundation. Three independent features, each small:

1. **Image paste** — add a `ClipboardEvent` `paste` handler to `ChatInput`, extract image `Blob`s, convert to base64 data URIs, attach as `images` array on the next `prompt` command. The wire type already has `images?: unknown[]` on the `prompt` RpcCommand. The server's `clientReaderGoroutine` passes the entire JSON blob directly to gsd stdin — no server changes needed.

2. **Subtask instructions** — when `handleProjectTaskAgentWS` fires the first prompt (currently the task title), query `ListTasks(projID, false)` and filter by `parent_id == taskID` to get subtasks in position order, then append their titles as a markdown list to the prompt. This is a Go-only change in `server.go`. No new DB functions needed — `ListTasks` already returns all tasks for a project including `ParentID` and `Position`.

3. **Panel drag-resize** — `#bottom-panel` uses CSS `flex: 0 0 auto` with `#panel-chat-wrap` having `min-height: 200px; max-height: 400px`. Adding drag-resize means: a `mousedown` on a drag handle updates the panel height via `style.height`. A small `usePanelResize` hook or inline handler in `App.tsx` is the right approach. No new library needed.

All 16 E2E tests must remain green. None of them test the bottom panel height or image paste — they only test `#terminal-area` presence and class names. The `terminal-toggle.spec.ts` test will continue passing because `QuakeTerminal` remains in the DOM inside `#panel-terminal-wrap`.

## Recommendation

Build in this order:

1. **Image paste** (frontend only, isolated to `ChatPanel.tsx`) — modify `ChatInput` to handle paste, expose `images` state, thread it through `onSend(text, images?)` → `handleSend` → `send({ type: 'prompt', message, images })`. Update `ChatInputProps.onSend` signature.

2. **Subtask instructions** (backend only, isolated to `server.go`) — modify `handleProjectTaskAgentWS` to build the initial prompt by fetching subtasks via `ListTasks` when the WS first opens. This happens before any user message: gsd in `--mode rpc` expects a prompt on stdin after connecting. Currently the WS handler does NOT send an initial prompt — the first prompt comes from the user via the chat panel. Subtask instructions should be prepended to the *user's first prompt message* in the session goroutine or in the WS handler when processing the first `type:"prompt"` command. The cleanest place: in `clientReaderGoroutine`, detect the first `type:"prompt"` message, fetch subtasks, prepend to the message field, then forward. Alternatively, build a modified `message` in the `runSessionGoroutine` starter. The former approach (intercept first prompt in the client reader) is simpler but couples the reader to DB. The latter (pre-build the context in the session starter, store it, inject on first prompt) is cleaner. Either works since both are in `server.go`.

3. **Panel drag-resize** (frontend only, isolated to `App.tsx` + `App.css`) — add a drag handle `<div id="panel-resize-handle">` between `#panel-tabs` and the panel content. `mousedown` on it sets a flag; `mousemove` on `document` updates `#panel-chat-wrap` height; `mouseup` clears the flag. No library. CSS: `cursor: ns-resize`. The existing `max-height: 400px` guard prevents over-expansion.

## Implementation Landscape

### Key Files

- `web/src/components/ChatPanel.tsx` — `ChatInput` component needs paste handler and `images` state; `ChatInputProps.onSend` changes from `(text: string) => void` to `(text: string, images?: ImageAttachment[]) => void`; `ChatPanelInner.handleSend` threads images into the WS `prompt` command
- `web/src/types.ts` — add `ImageAttachment` interface: `{ type: 'image'; source: { type: 'base64'; media_type: string; data: string } }` — this matches gsd's `ImageContent` wire shape that `images?:` expects on prompt
- `web/src/components/App.tsx` — add drag handle div + `usePanelResize` logic (or inline mousedown handler)
- `web/src/components/App.css` — add `#panel-resize-handle` cursor/height style; remove hardcoded `max-height: 400px` from `#panel-chat-wrap` (make it dynamic via `style.height`)
- `internal/server/server.go` — modify prompt handling to prepend subtask titles to the first `prompt` message. The session struct needs a `firstPromptSent bool` flag. In `clientReaderGoroutine`, when the first `type:"prompt"` arrives and `firstPromptSent` is false, fetch subtasks via `db.ListTasks`, build prefix, merge into message, set flag.

### What Already Exists

- `RpcCommand` type in `types.ts` already has `images?: unknown[]` on the `prompt` variant — just needs the type tightened to `ImageAttachment[]`
- `clientReaderGoroutine` already passes the full decoded `map[string]any` to gsd stdin — image data in the prompt JSON flows through automatically
- `ListTasks(projID, false)` already exists in `internal/db/tasks.go` and returns `ParentID` and `Position` on every row — no new DB query needed
- `agentSession` struct already has `taskID`, `projID`, `projName` — adding `firstPromptSent bool` is trivial
- Bottom panel CSS in `App.css` already has `#panel-chat-wrap` with `min-height: 200px; max-height: 400px` — the resize handle replaces `max-height` with dynamic `style.height`

### Build Order

1. Image paste (frontend-only, no backend touching, isolated to ChatPanel.tsx)
2. Subtask instructions (backend-only, isolated to server.go + agentSession struct)
3. Panel drag-resize (frontend-only, isolated to App.tsx + App.css)
4. Verify: `npm run build` exits 0, `go test ./...` green, `npm run e2e` 16/16

### Verification Approach

- **Image paste**: manual test — open chat, paste a screenshot from macOS clipboard, verify thumbnail preview appears in the input bar, send it, verify `images` array is present in the WS frame (DevTools Network→WS frame inspector)
- **Subtask instructions**: Go test — create a task with 2 subtasks, connect WS, send first prompt, intercept the forwarded stdin JSON and verify the message field contains subtask titles. Or verify via server log — add a `log.Printf` for the injected subtask prefix. The test pattern follows existing `TestProjectTaskAgentWS_*` tests in `server_test.go`.
- **Panel drag-resize**: manual test — drag the resize handle, verify panel expands/contracts; E2E terminal toggle test stays green confirming nothing broke
- **Final gate**: `npm run build` + `go test ./...` + `npm run e2e` → all green

## Common Pitfalls

- **`onSend` signature change** — `ChatInputProps.onSend` currently is `(text: string) => void`. Changing it to `(text: string, images?: ImageAttachment[]) => void` is backward-compatible for callers that pass only text, but TypeScript will flag it if the interface isn't updated. Update the interface in `ChatPanel.tsx` and the call site in `ChatPanelInner.handleSend` together.
- **Paste event fires on focused `<textarea>`** — the `onPaste` handler must be on the `<textarea>` element itself, not on a parent div. Paste events don't bubble from `<textarea>` to ancestor `<div>` reliably across browsers.
- **Clipboard image access requires `e.preventDefault()`** — calling `e.preventDefault()` in the paste handler prevents the browser from pasting the raw image data bytes as text into the textarea (which would produce garbage). Extract the `Blob` via `e.clipboardData.items`, convert to base64, and store in state — don't let the default paste action run.
- **Subtask query scope** — `ListTasks(projID, false)` returns ALL tasks for the project. Filter in Go by `t.ParentID != nil && *t.ParentID == taskID` and sort by `t.Position`. Do NOT issue an additional DB query — the existing ListTasks result is sufficient.
- **firstPromptSent must be guarded by stdinMu** — `clientReaderGoroutine` already acquires `stdinMu` before writing to stdin. The `firstPromptSent` flag read/write must happen inside that same lock to avoid a race between two concurrent WS clients both sending their first message.
- **Panel resize must clamp height** — prevent the panel from being dragged below `min-height: 120px` (can't collapse it to nothing) or above `max-height: window.innerHeight * 0.7` (can't eat the whole screen). Clamp in the `mousemove` handler.
- **`mouseup` listener on `document`, not on the handle** — if the user drags fast and the cursor leaves the handle, `mouseup` on the handle alone won't fire. Attach `mousemove` and `mouseup` to `document` on `mousedown`, remove them on `mouseup`.

## Constraints

- No new npm packages — the S04 scope explicitly forbids them. Image base64 conversion is 5 lines of `FileReader` API. Drag-resize is 15 lines of DOM event handling.
- `agentSession` struct changes must not break any of the 5 existing `TestProjectTaskAgentWS_*` tests — those tests mock gsd with a shell script and don't send prompts in the subtask-injection path. The `firstPromptSent` flag defaulting to `false` is backward-safe.
- TypeScript strict mode is active — `images?: unknown[]` must be tightened to `images?: ImageAttachment[]` or the ESLint `no-explicit-any`-equivalent rule will fail the build.
