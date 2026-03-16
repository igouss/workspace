# S04: Image Paste + Subtask Instructions + Panel Polish — Research

**Date:** 2026-03-16

## Summary

S04 is three features duct-taped into one slice. All three are straightforward extensions of existing patterns with no architectural novelty:

1. **Image paste** — a `paste` event handler on the `ChatInput` textarea captures `ClipboardEvent.clipboardData.items`, converts image Blobs to base64 data URIs, attaches them to the next send as `images: [{type:'image', source:{type:'base64', media_type, data}}]` in the `RpcCommand`. The `ChatInput` component already has the textarea ref and the `onSend(text)` callback; it just needs an `onPaste` handler and image state.

2. **Subtask instructions** — when the WS connection opens (i.e. user first sends a prompt), the Go side reads child tasks via a new `ListChildren(parentID, projectID)` DB query and prepends them to the message body as a markdown list. This is purely a Go-side prompt-building concern. The frontend sends the prompt text unmodified; Go enriches it before writing to gsd stdin.

3. **Panel resize** — bottom panel drag-resize. `#bottom-panel` currently has `flex: 0 0 auto` with no height constraint. Need a `usePanelResize` hook that sets a CSS height variable via `mousedown` + `mousemove` on a resize handle div. QuakeTerminal already has `#terminal-area.expanded { flex: 1 1 40%; min-height: 200px; }` — panel resize replaces that flex-grow behavior with an explicit pixel height.

All 16 E2E tests must remain green. None of them touch the chat panel, image paste, or resize handle.

## Recommendation

Three tasks in dependency order:

1. **T01 — Image paste in ChatInput** (frontend only): add `pastedImages` state, `onPaste` handler, thumbnail strip UI, clear images after send, extend `RpcCommand.prompt.images` usage. No backend change — `images` is already in the type.

2. **T02 — Subtask instructions in Go** (backend only): add `ListChildren(parentID, projectID int64)` to `internal/db/tasks.go`; in `runSessionGoroutine`, when the first `prompt` command arrives, fetch subtask titles and prepend them to the message body before writing to stdin. No frontend change.

3. **T03 — Panel resize + polish** (frontend only): add `usePanelResize` hook, drag handle div above `#panel-tabs`, CSS variable `--panel-height`, ensure both chat and terminal wrappers respect it. Confirm E2E green.

## Implementation Landscape

### Key Files

- `web/src/components/ChatPanel.tsx` — `ChatInput` component: add `pastedImages` signal, `onPaste`, thumbnail strip, and pass `images` through `onSend`. `ChatPanelInner.handleSend()` constructs the `{type:'prompt', message, images}` command.
- `web/src/types.ts` — `RpcCommand` prompt variant: `images?: unknown[]` already present. Needs a concrete `ImageContent` type for the `{type:'image', source:{type:'base64', media_type:string, data:string}}` shape.
- `web/src/hooks/useAgentWS.ts` — `send()` already accepts `RpcCommand` which includes `images`. No changes needed in the hook itself.
- `web/src/components/ChatPanel.css` — add thumbnail strip styles (small preview boxes, remove button).
- `web/src/components/App.tsx` — add drag-resize handle div above `#bottom-panel` or at the top of `#bottom-panel`. Add `usePanelResize` hook call.
- `web/src/components/App.css` — add `--panel-height` CSS variable; `#bottom-panel` respects it; remove `max-height: 400px` from `#panel-chat-wrap`.
- `internal/db/tasks.go` — add `ListChildren(parentID, projectID int64) ([]Task, error)`: `SELECT id, title FROM tasks WHERE parent_id = ? AND project_id = ? ORDER BY position ASC`. Only title is needed for the prompt.
- `internal/server/server.go` — `clientReaderGoroutine` or a first-message intercept in `handleProjectTaskAgentWS`: when cmd `type == "prompt"`, fetch subtasks via `ListChildren`, if any exist prepend markdown list to `message` field, then write to stdin.

### Build Order

1. **T01 first** — image paste is self-contained frontend, no Go changes, no new DB queries. Quickest to verify: send an image, inspect the WS frame in DevTools. Unblocks nothing downstream but is isolated enough to do first.
2. **T02 second** — Go-only, no frontend impact. Add `ListChildren` to `db`, intercept first `prompt` in the server. Verify with a Go test: create parent task with children, connect mock WS, send prompt, assert stdin receives enriched message.
3. **T03 last** — panel resize is cosmetic. Do it last so it doesn't break E2E unexpectedly. Verify with `npm run e2e` — all 16 tests must still pass.

### Verification Approach

- `npm run build` exits 0 after T01 and T03 — zero lint warnings
- `go test ./...` after T02 — all packages green, new test proves subtask enrichment
- `npm run e2e` after T03 — 16/16 green
- Manual smoke: paste a screenshot, confirm thumbnail, send, inspect Network→WS frame for `images` array with base64 data URI
- Manual smoke: open a task with subtasks, connect chat, send any message, confirm gsd stdin contains the markdown subtask list

## Constraints

- `RpcCommand.prompt.images` is already typed as `unknown[]` — extend to `ImageContent[]` where `ImageContent` matches the gsd RPC shape: `{type:'image', source:{type:'base64', media_type:string, data:string}}`. Only `image/png`, `image/jpeg`, `image/gif`, `image/webp` are safe to pass through.
- Browser `ClipboardEvent.clipboardData.items` is the standard API; `FileReader.readAsDataURL` returns `data:<media_type>;base64,<data>` — strip the prefix to extract raw base64 for the gsd `source.data` field.
- ESLint zero-warning policy (R023): no `console.log`, no unused vars. TypeScript strict mode.
- `ListChildren` query must be scoped to `project_id` to prevent cross-project data leaks — even though `parent_id` is already task-scoped within the project, the explicit AND is defensive.
- `clientReaderGoroutine` currently reads raw `map[string]any` and writes directly to stdin. The subtask enrichment must happen there (or in a thin wrapper) — it must modify the `message` field before the write. The simplest path: type-assert `cmd["type"] == "prompt"`, then fetch and mutate `cmd["message"]` in place.
- Bottom panel resize: `QuakeTerminal` has `#terminal-area.expanded { flex: 1 1 40%; min-height: 200px; }`. When using explicit `--panel-height`, override terminal's flex sizing too. The `display:none` tab isolation (D074) must be preserved.

## Common Pitfalls

- **FileReader is async** — `onPaste` fires, reads items synchronously, but `FileReader.readAsDataURL` is async. Collect all pending readers, call `onSend` only after all resolve. Alternatively, use `Blob.arrayBuffer()` + `btoa()` which also async but cleaner with `Promise.all`.
- **Multiple paste events before send** — user pastes twice before hitting Send. Images should accumulate in a list; each paste appends. Clear the list after send.
- **Resize handle z-index** — the drag handle must sit above the kanban board and the chat content. `z-index: 10` on the handle is sufficient; it's not a fixed overlay.
- **subtask enrichment on every prompt** — enrichment should only happen on the **first** prompt that starts the session (when `agent_start` hasn't been seen yet). If the user sends follow-up messages during the same session, don't prepend subtasks again. Track this with a `bool firstPromptSent` field on `agentSession`.
- **Empty subtask list** — if task has no children (`ListChildren` returns empty), skip the markdown list entirely. Don't append an empty `## Subtasks\n\n` section.
