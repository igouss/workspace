# S04: Image Paste + Subtask Instructions + Panel Polish — Research

**Date:** 2026-03-16

## Summary

S04 is three independent, low-risk pieces of work. Two are frontend-only (image paste, drag-resize), one is a small backend addition (subtask instructions). No new libraries. No architectural risk. Patterns for all three are already established in the codebase.

**Image paste** is the most code-dense piece: add `onPaste` to `ChatInput`, accumulate base64-encoded images in a signal, show thumbnails in the input bar, and include them in the `prompt` RpcCommand. The gsd stub `images?: unknown[]` in `types.ts` just needs a concrete `ImageContent` type. The backend is a no-op — `clientReaderGoroutine` already passes commands verbatim to gsd stdin.

**Subtask instructions** is the only backend change: add `ListChildTasks(parentID)` to `internal/db/tasks.go`, add a `firstPromptSent bool` field to `agentSession`, and intercept the first `type:"prompt"` command in `clientReaderGoroutine` to prepend a markdown subtask list to the message. The flag must be checked and set inside `stdinMu` to prevent two concurrent WS clients from both injecting.

**Panel drag-resize** is pure CSS + mouse events in `App.tsx` and `App.css`. Add a `div.panel-resize-handle` between `#kanban-area` and `#bottom-panel`; `mousedown` → capture `mousemove` on `document` → update `bottomPanelHeight` signal → `mouseup` cleanup. Remove the hard `max-height: 400px` CSS constraint from `#panel-chat-wrap` and replace with JS-controlled height.

## Recommendation

Three tasks, in order: subtask instructions (T01, backend), image paste (T02, frontend), drag-resize (T03, frontend). Each is independent after T01 adds the DB function. T02 and T03 can be done in any order but T02 is higher value, do it first.

## Implementation Landscape

### Key Files

- `internal/db/tasks.go` — add `ListChildTasks(parentID int64) ([]Task, error)` — simple `SELECT ... WHERE parent_id = ? ORDER BY position ASC`; no projectID needed (parentID is globally unique)
- `internal/server/server.go` — `agentSession` struct: add `firstPromptSent bool`; `clientReaderGoroutine`: parse command type, if first `"prompt"` fetch children, prepend markdown list, re-encode to stdin
- `web/src/types.ts` — replace `images?: unknown[]` with `images?: ImageContent[]`; add `ImageContent` interface `{type: 'image', source: {type: 'base64', media_type: string, data: string}}`
- `web/src/components/ChatPanel.tsx` — `ChatInput`: add `onPaste` handler on the `<textarea>`; add `images` signal (local, `useSignal`); show thumbnail strip above input; clear images on send; pass images array to `onSend`
- `web/src/components/ChatPanel.css` — add `.chat-image-preview`, `.chat-image-thumb`, `.chat-image-remove` styles for the thumbnail strip
- `web/src/components/App.tsx` — add `<div class="panel-resize-handle">` between `#kanban-area` and `#bottom-panel`; add `mousedown` handler updating `bottomPanelHeight` signal; apply height to `#bottom-panel` via inline style
- `web/src/components/App.css` — add `.panel-resize-handle` cursor/styling; remove `max-height: 400px` from `#panel-chat-wrap`; add `#bottom-panel` height transition

### Build Order

1. **T01 — Backend subtask instructions** (independent, unblocks nothing but should go first for cleanliness)
   - `internal/db/tasks.go`: `ListChildTasks`
   - `internal/server/server.go`: `agentSession.firstPromptSent` + `clientReaderGoroutine` interception
   - Prove with: `go test ./internal/db/... ./internal/server/...`

2. **T02 — Frontend image paste**
   - `web/src/types.ts`: `ImageContent` type, update `RpcCommand`
   - `web/src/components/ChatPanel.tsx`: paste handler, thumbnail strip, images in onSend
   - `web/src/components/ChatPanel.css`: thumbnail styles
   - Prove with: `npm --prefix web run build` exits 0; DevTools WS frame inspector shows `images` array

3. **T03 — Frontend drag-resize**
   - `web/src/components/App.tsx`: resize handle div + mouse event logic
   - `web/src/components/App.css`: handle styles, remove hard max-height
   - Prove with: `npm --prefix web run build` exits 0; drag handle visually adjusts panel height

Final gate: `go test ./... && npm --prefix web run e2e` — 16/16 green.

### Verification Approach

- `go test ./...` — all packages pass (T01 adds no new test requirement beyond the existing WS tests confirming no regression; the subtask injection is an internal behavior, not easily unit-tested without a fake gsd, so a smoke test via build is sufficient)
- `npm --prefix web run build` exits 0, 0 warnings (ESLint gate)
- `npm --prefix web run e2e` — 16/16 green; no new E2E tests required for these features (image paste and drag-resize are not currently covered by E2E specs, and adding them would require browser clipboard APIs that Playwright supports but were not in scope for this slice)

## Common Pitfalls

- **`firstPromptSent` race** — two concurrent WS clients can both send their first `type:"prompt"` simultaneously. The check-and-set of `firstPromptSent` must happen inside `sess.stdinMu.Lock()` so only one goroutine performs the augmentation.

- **`FileReader` is async** — `item.getAsFile()` returns a `Blob`; `FileReader.readAsDataURL()` is callback-based. In the `onPaste` handler, call `e.preventDefault()`, iterate `clipboardData.items`, for each image item start a `FileReader`, and in `onload` append to the images signal. Alternatively use `blob.arrayBuffer()` + `btoa()` pattern (but `readAsDataURL` gives `data:image/png;base64,...` directly — strip the prefix for the `data` field in `ImageContent`).

- **`max-height: 400px` on `#panel-chat-wrap`** — the current CSS has this hard constraint (written in S02). The drag-resize must remove it or the panel won't expand beyond 400px regardless of the handle position. Replace with `overflow-y: auto` and let the JS-controlled `#bottom-panel` height drive the sizing.

- **`bottomPanelHeight` signal placement** — add to `state.ts` as `signal<number>(300)` (default 300px). App.tsx reads it as inline style `height: ${bottomPanelHeight.value}px` on `#bottom-panel`. Keep it in state.ts (not local App state) so it persists across re-renders.

- **Mouse event cleanup** — `mousemove` and `mouseup` listeners added on `document` during drag must be removed in the `mouseup` handler. A forgotten cleanup causes zombie listeners that keep resizing after the user releases the mouse.

- **Drag handle z-index** — the resize handle should sit above the kanban board content. `z-index: 10` with `position: relative` is sufficient. Don't fight the existing `#main` `overflow: hidden`.
