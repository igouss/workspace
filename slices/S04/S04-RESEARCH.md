# S04: Image Paste + Subtask Instructions + Panel Polish — Research

**Date:** 2026-03-16

## Summary

S04 is low-risk, well-understood work. Three independent features plus an E2E regression gate. The codebase from S02/S03 has all the required hooks and patterns — S04 wires them up.

**Image paste** (R031): `ChatInput` already has an `onPaste` stub site. Need to add `onPaste` handler to the `<textarea>` in `ChatInput`, extract image blobs from `ClipboardEvent.clipboardData.items`, convert to base64 data URIs, hold them in a local signal, display thumbnail previews, and attach them as `images: [{type:'image', source:{type:'base64', media_type, data}}]` to the next `{type:'prompt', message, images}` WS send. The `RpcCommand` `prompt` type in `types.ts` already has `images?: unknown[]` — just needs to be typed properly.

**Subtask-as-instructions** (R034): Go backend change. When `handleProjectTaskAgentWS` starts a new session it currently sends no initial prompt — the first prompt comes from the frontend. The spec says subtask titles should be *prepended to the agent prompt* automatically. This means: when the Go backend receives the first `{type:"prompt", message}` from the client, it should query children of the task via `db.ListTasks` filtered by `parent_id`, build a markdown list of their titles, and prepend it to the message before forwarding to gsd stdin. Alternatively — and simpler — the frontend builds the enriched first prompt. Looking at the current flow: frontend sends `{type:"prompt", message:text}` → Go `clientReaderGoroutine` blindly forwards → gsd gets it. The cleanest approach is frontend-side: in `ChatInput.handleSend` (or the `onSend` callback in `ChatPanelInner`), before the WS send, fetch subtasks and prepend them to the message text for the **first** message only (when `messages.value.length === 0`). This avoids a new Go DB query path in the hot reader goroutine. However, the Go-side approach is more robust (works regardless of which client sends the first message). Given the requirement says "when building the initial prompt for a task", Go-side is correct. We need a `db.ListChildren` function (query `SELECT ... FROM tasks WHERE parent_id = ? ORDER BY position`).

**Panel drag-resize** (R033 deferred from S02): S02 left panel height as CSS flex with no user control. S04 adds a drag handle. Pattern: `QuakeTerminal.tsx` has `expanded/collapsed/maximized` state — the resize handle is different (height adjustment, not collapse). Need a `usePanelResize` hook that attaches `mousedown` to a drag handle div, tracks `mousemove` deltas on `document`, and updates a CSS height variable on the `#bottom-panel` element. The hook should persist height in `localStorage` for survival across reloads. This is pure frontend CSS/event work, ~40 lines.

**E2E green gate**: All 16 existing tests must remain green. S04 changes are additive — no existing component interfaces change. Risk is near-zero.

## Recommendation

Split into 3 independent tasks:

1. **T01 — Go: ListChildren + subtask prompt enrichment** (backend only, no frontend changes)
2. **T02 — Frontend: image paste in ChatInput** (ChatInput + types.ts changes only)
3. **T03 — Frontend: panel drag-resize handle** (App.tsx + App.css + new usePanelResize hook)
4. **T04 — Verification gate**: `npm run build && go test ./... && npm run e2e` all green

T01 and T02/T03 are independent. T04 depends on all.

Build Go first (T01) since it introduces the only new DB function — riskiest of the three even though it's small. T02 and T03 can be done in parallel.

## Implementation Landscape

### Key Files

- `web/src/components/ChatPanel.tsx` — `ChatInput` component; add `onPaste` to `<textarea>`, thumbnail preview area, pass images to `onSend`; `ChatPanelInner.handleSend` attaches images to `{type:'prompt', message, images}`
- `web/src/types.ts` — `RpcCommand` prompt variant has `images?: unknown[]`; change to `images?: ImageContent[]` where `ImageContent = {type:'image', source:{type:'base64', media_type:string, data:string}}`
- `web/src/components/App.tsx` — add drag-resize handle div between `#panel-tabs` and the panel content wrappers; call `usePanelResize`
- `web/src/components/App.css` — add `#panel-resize-handle` styles (height: 4px, cursor: ns-resize, background: var(--border)), update `#panel-chat-wrap` / `#panel-terminal-wrap` to respect a CSS variable `--panel-height`
- `web/src/hooks/usePanelResize.ts` — **new**: `mousedown` → `mousemove` on document, updates CSS variable; persists to `localStorage`
- `internal/db/tasks.go` — add `ListChildren(parentID, projectID int64) ([]Task, error)` — `SELECT ... FROM tasks WHERE parent_id = ? AND project_id = ? ORDER BY position`
- `internal/server/server.go` — in `clientReaderGoroutine` (or a new helper): on first `{type:"prompt"}` from a new session, fetch children, prepend subtask list to `message` field before writing to stdin. Track "first prompt sent" with a `sync/atomic` bool on `agentSession`.

### Specific Go change — subtask prompt enrichment

`agentSession` struct needs:
```go
firstPromptSent int32 // atomic: 0=not sent, 1=sent
```

In `clientReaderGoroutine`, when `cmd["type"] == "prompt"` AND `atomic.CompareAndSwap(&sess.firstPromptSent, 0, 1)` succeeds:
1. Call `s.db.ListChildren(sess.taskID, sess.projID)`
2. If any children: build `\n\n## Subtasks\n\n- Title1\n- Title2\n...`
3. Append to `cmd["message"]` string
4. Write modified cmd to stdin (not the original)

This is fully backward-compatible — if no children, the message passes through unchanged.

### ChatInput image paste — specific changes

```tsx
// In ChatInput, add:
const pastedImages = useSignal<{dataUrl: string; mediaType: string; data: string}[]>([]);

function handlePaste(e: ClipboardEvent) {
  const items = Array.from(e.clipboardData?.items ?? []);
  for (const item of items) {
    if (!item.type.startsWith('image/')) continue;
    e.preventDefault();
    const blob = item.getAsFile();
    if (!blob) continue;
    const reader = new FileReader();
    reader.onload = () => {
      const dataUrl = reader.result as string;
      // dataUrl = "data:image/png;base64,<data>"
      const [meta, data] = dataUrl.split(',');
      const mediaType = meta.replace('data:', '').replace(';base64', '');
      pastedImages.value = [...pastedImages.value, { dataUrl, mediaType, data }];
    };
    reader.readAsDataURL(blob);
  }
}
```

Thumbnails rendered as small `<img>` elements with a remove button above the textarea. On send, convert to `ImageContent[]` format and pass to `onSend`. Clear `pastedImages` after send.

`ChatInput` interface change: `onSend: (text: string, images?: ImageContent[]) => void` — `ChatPanelInner.handleSend` passes them through to `send({type:'prompt', message:text, images})`.

### usePanelResize hook

```ts
// Attach mousedown to the handle → track mousemove on document
// Store target height in localStorage('panel-height', 300)
// Apply via el.style.setProperty('--panel-height', height + 'px')
// Min height: 100px, max: 80% of viewport
```

Apply to `#bottom-panel` element. `App.css` changes `#panel-chat-wrap` and `#panel-terminal-wrap` min/max-height to `height: var(--panel-height, 300px)`.

### Build Order

1. `internal/db/tasks.go` — add `ListChildren`
2. `internal/server/server.go` — add `firstPromptSent` to `agentSession`, modify `clientReaderGoroutine`
3. `web/src/types.ts` — add `ImageContent` type, update `RpcCommand`
4. `web/src/components/ChatPanel.tsx` — image paste in `ChatInput`, thumbnail preview
5. `web/src/hooks/usePanelResize.ts` — new hook
6. `web/src/components/App.tsx` + `App.css` — wire resize handle

Steps 1+2 are independent from 3+4+5+6. All must complete before T04 verification.

### Verification Approach

```bash
# T01 — Go unit test for ListChildren
go test ./internal/db/... -run TestListChildren
# Full Go suite
go test ./...

# T02/T03 — Build gate (lint + type check)
cd web && npm run build

# T04 — Full E2E
npm run e2e   # must see 16 passed
```

Manual verification for image paste (not automatable via Playwright easily):
- Open browser DevTools → Network → WS → send a pasted image → confirm `images` array appears in the prompt frame

Manual verification for drag-resize:
- Drag the handle → panel height changes → reload → height persists (localStorage)

## Constraints

- `useSignal` (not `useRef(signal(...))`) is correct for `pastedImages` in `ChatInput` — it's a short-lived component that remounts per task change. Same reasoning as D076 for `PromptWidget`.
- `FileReader.readAsDataURL` is async — paste handler must not block; images appear after the callback fires
- `clientReaderGoroutine` runs in a goroutine per-client; `atomic.CompareAndSwap` on `firstPromptSent` is the correct synchronization primitive (not a mutex) because we only care about "exactly once"
- E2E tests do not cover chat/image/resize; they cover the 16 existing paths — just don't break them

## Common Pitfalls

- **`pastedImages` not cleared after send** — images would attach to every subsequent message. Clear `pastedImages.value = []` inside `handleSend` after building the `images` array.
- **`ListChildren` query uses `project_id` guard** — must scope to project, not just `parent_id`, to prevent cross-project leakage. The `tasks` table has both `parent_id` and `project_id`.
- **`--panel-height` CSS variable on wrong element** — must be set on `#bottom-panel` (the flex container), not on individual wrappers; both wrappers should reference it.
- **Panel height initial value** — `#panel-chat-wrap` was `min-height:200px; max-height:400px` (hardcoded in App.css). These need to be replaced with `height: var(--panel-height, 300px)` + `overflow: hidden` so the drag handle is the sole height controller.
