# S04: Image Paste + Subtask Instructions + Panel Polish — Research

**Date:** 2026-03-16

## Summary

S04 is three independent frontend features plus E2E green-keeping. Zero backend changes required. All three build on patterns already established in S02/S03.

**Image paste (R031):** Add `onPaste` to the `ChatInput` textarea. Extract image blobs from `ClipboardEvent.clipboardData.items`, read as base64 data URIs via `FileReader`, stash in a local `useSignal`, render a thumbnail strip, and include as `images: ImageContent[]` on the next send. The Go WS proxy in `clientReaderGoroutine` already forwards the entire raw JSON map to gsd stdin — no server changes needed; images travel through transparently.

**Subtask instructions (R034):** In `ChatPanelInner.handleSend`, on the first user send, prepend the task title, description, and subtask list as a markdown block before the user's message. Subtasks come from `tasks.value` (already loaded in state.ts) filtered by `parent_id === task.id`. Track whether the first send has occurred via a `useRef<boolean>`. Pure frontend — no new DB queries.

**Panel drag-resize (R033 deferred):** Add a `usePanelResize` hook (~30 lines) that attaches `mousedown` to a drag handle `div` at the top edge of `#bottom-panel`, tracks `mousemove` on `document`, updates panel height via a signal. Wire into `App.tsx` — the handle sits at the top of `#bottom-panel`, above the tab bar. The current hardcoded `min-height: 200px; max-height: 400px` on `#panel-chat-wrap` gets replaced with a dynamic inline style from the signal.

## Recommendation

Build all three in `ChatPanel.tsx` and `App.tsx` only. No new files required except possibly `web/src/hooks/usePanelResize.ts`. Keep the hook small and inlined in App.tsx if it's ≤30 lines — don't add files for trivialities.

## Implementation Landscape

### Key Files

- `web/src/components/ChatPanel.tsx` — `ChatInput` gets `onPaste`, `images` signal, thumbnail preview; `ChatPanelInner.handleSend` gets subtask prepend logic; `onSend` callback signature changes to `(text: string, images?: ImageContent[]) => void`
- `web/src/types.ts` — Add `ImageContent` type; update `RpcCommand` `prompt` variant to use typed `images?: ImageContent[]` instead of `unknown[]`
- `web/src/state.ts` — `tasks.value` already available; no changes needed
- `web/src/components/App.tsx` — Add drag handle `div` at top of `#bottom-panel`; wire `usePanelResize`; apply dynamic height to `#bottom-panel`
- `web/src/components/App.css` — Add `.panel-resize-handle` styles (cursor: ns-resize, height: 4px, etc.); remove `min-height`/`max-height` from `#panel-chat-wrap` (controlled dynamically)
- `web/src/hooks/usePanelResize.ts` — **new** (or inline in App.tsx if small): `mousedown` → `document.mousemove` → signal update → cleanup

### Critical Details

**Image paste flow:**
```typescript
// In ChatInput, on the textarea:
function handlePaste(e: ClipboardEvent) {
  for (const item of Array.from(e.clipboardData?.items ?? [])) {
    if (item.type.startsWith('image/')) {
      const file = item.getAsFile();
      if (!file) continue;
      const reader = new FileReader();
      reader.onload = () => {
        pendingImages.value = [...pendingImages.value, {
          type: 'image',
          source: { type: 'base64', media_type: item.type, data: (reader.result as string).split(',')[1] }
        }];
      };
      reader.readAsDataURL(file);
    }
  }
}
```

`ImageContent` type to add to `types.ts`:
```typescript
export interface ImageContent {
  type: 'image';
  source: { type: 'base64'; media_type: string; data: string };
}
```

Update `RpcCommand` prompt variant: `images?: ImageContent[]`

**Subtask prepend flow:**
```typescript
// In ChatPanelInner
import { tasks } from '../state';
const firstSendDone = useRef(false);

function handleSend(text: string, images?: ImageContent[]) {
  let message = text;
  if (!firstSendDone.current) {
    firstSendDone.current = true;
    const subtasks = tasks.value.filter(t => t.parent_id === task.id);
    if (subtasks.length > 0) {
      const subtaskList = subtasks.map((s, i) => `${i + 1}. ${s.title}`).join('\n');
      message = `**Task #${task.id}: ${task.title}**\n${task.description ? task.description + '\n' : ''}\n**Subtasks:**\n${subtaskList}\n\n---\n\n${text}`;
    }
  }
  send({ type: 'prompt', message, images });
  // ... postComment, optimistic bubble unchanged
}
```

**Panel drag-resize:**
```typescript
// usePanelResize hook
export function usePanelResize(defaultHeight: number) {
  const height = useSignal(defaultHeight);
  function onMouseDown(e: MouseEvent) {
    const startY = e.clientY;
    const startH = height.value;
    function onMove(ev: MouseEvent) { height.value = Math.max(100, startH - (ev.clientY - startY)); }
    function onUp() { document.removeEventListener('mousemove', onMove); document.removeEventListener('mouseup', onUp); }
    document.addEventListener('mousemove', onMove);
    document.addEventListener('mouseup', onUp);
    e.preventDefault();
  }
  return { height, dragHandleProps: { onMouseDown } };
}
```

`#bottom-panel` in App.tsx gets `style={{ height: `${height.value}px` }}` and `flex: '0 0 auto'`. The drag handle div sits above `#panel-tabs` inside `#bottom-panel`.

### Build Order

1. **T01 — Image paste**: `types.ts` (add `ImageContent`, update `RpcCommand`), `ChatPanel.tsx` (`ChatInput` paste handler, images signal, thumbnail preview, onSend signature update)
2. **T02 — Subtask instructions**: `ChatPanel.tsx` only (`ChatPanelInner.handleSend` prepend logic, import `tasks` from state)
3. **T03 — Drag-resize + polish**: `usePanelResize.ts` (new hook), `App.tsx` (drag handle wiring), `App.css` (handle styles, dynamic height)
4. **Verify**: `npm run build` (0 warnings), `go test ./...` (no Go changes, should pass), `npm run e2e` (16/16)

T01 and T02 both touch `ChatPanel.tsx` — sequence them; T03 is independent.

### Verification Approach

```bash
cd web && npm run build   # 0 warnings, 0 errors — checks TypeScript types + ESLint
go test ./...             # no Go changes, all cached passes fine
npm run e2e               # 16/16 — terminal-toggle.spec.ts unaffected (checks #terminal-area, not panel height)
```

Manual smoke:
- Paste an image → thumbnail appears in ChatInput → send → network WS frame shows `images` array with base64 data
- Task with subtasks → send first message → WS frame shows prepended subtask context in `message` field
- Drag handle → bottom panel resizes → chat and terminal both respect new height

## Common Pitfalls

- **FileReader is async**: `pendingImages` signal must be updated inside `reader.onload`, not synchronously. Clear `pendingImages.value = []` after sending, not before.
- **`tasks.value` may be empty on first render**: If the project hasn't loaded yet, `tasks.value.filter(...)` returns `[]` and no subtask list is prepended. This is acceptable — the user can reload if needed. Do NOT add a loading guard that blocks send.
- **Drag direction**: Bottom panel grows upward (user drags UP to increase height). `height = startH - (clientY - startY)` — subtract because clientY increases downward.
- **terminal-toggle E2E**: The test checks `#terminal-area` class (expanded/collapsed) on `#terminal-toggle` click. The drag handle and new panel height logic must not touch `#terminal-area` or `#terminal-toggle`. They live inside `#panel-terminal-wrap` which is unaffected.
- **useRef for firstSendDone**: Must be `useRef`, not `useState` or `useSignal` — no re-render needed, just a flag.
- **D060 (signal mutation)**: `pendingImages.value = [...pendingImages.value, newImg]` — always replace, never `.push()`.
- **marked.use idempotency (S02 Forward Intel)**: Don't call `marked.use` anywhere in S04; it's already set up in `lib/markdown.ts`.
