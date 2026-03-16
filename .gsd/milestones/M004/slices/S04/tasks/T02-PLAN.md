---
estimated_steps: 6
estimated_files: 3
---

# T02: Image paste in ChatInput — thumbnail strip + ImageContent type

**Slice:** S04 — Image Paste + Subtask Instructions + Panel Polish
**Milestone:** M004

## Description

When the user pastes an image into the chat textarea, it appears as a thumbnail in a strip above the input bar. On Send, the images are base64-encoded and included in the `prompt` RpcCommand as `ImageContent[]`. The `unknown[]` placeholder in `types.ts` is replaced with a concrete type. FileReader is async — the paste handler must accumulate images into a signal via the `onload` callback.

## Steps

1. **Update `web/src/types.ts`**:
   - Add `ImageContent` interface:
     ```typescript
     export interface ImageContent {
       type: 'image';
       source: {
         type: 'base64';
         media_type: string;
         data: string; // raw base64, no data: URI prefix
       };
     }
     ```
   - Update `RpcCommand` prompt variant: change `images?: unknown[]` to `images?: ImageContent[]`

2. **Update `ChatInput` component in `web/src/components/ChatPanel.tsx`**:
   - Add `images` local signal: `const imagesRef = useRef(signal<ImageContent[]>([]));` (useRef pattern — D072)
   - Add `onPaste` handler on the `<textarea>`:
     ```
     onPaste={(e) => {
       const items = e.clipboardData?.items;
       if (!items) return;
       for (let i = 0; i < items.length; i++) {
         const item = items[i];
         if (!item.type.startsWith('image/')) continue;
         e.preventDefault();
         const blob = item.getAsFile();
         if (!blob) continue;
         const mediaType = item.type;
         const reader = new FileReader();
         reader.onload = () => {
           const dataUrl = reader.result as string;
           // strip "data:image/png;base64," prefix
           const data = dataUrl.split(',')[1];
           const img: ImageContent = { type: 'image', source: { type: 'base64', media_type: mediaType, data } };
           imagesRef.current.value = [...imagesRef.current.value, img];
         };
         reader.readAsDataURL(blob);
       }
     }}
     ```
   - Update `ChatInput` props: add `onSend: (text: string, images?: ImageContent[]) => void` (change the signature) and propagate images on send; clear `imagesRef.current.value = []` after send
   - **Important**: `e.preventDefault()` must only be called when an image item is found — do NOT call it unconditionally or text paste will break
   - Add thumbnail strip above the textarea (rendered when `imagesRef.current.value.length > 0`):
     ```tsx
     {imagesRef.current.value.length > 0 && (
       <div class="chat-image-preview">
         {imagesRef.current.value.map((img, idx) => (
           <div class="chat-image-thumb" key={idx}>
             <img src={`data:${img.source.media_type};base64,${img.source.data}`} alt="paste" />
             <button class="chat-image-remove" onClick={() => {
               imagesRef.current.value = imagesRef.current.value.filter((_, i) => i !== idx);
             }}>×</button>
           </div>
         ))}
       </div>
     )}
     ```

3. **Update `ChatInput` send path**: in the `handleSend` function (or equivalent send logic), pass `imagesRef.current.value` to `onSend(text, imagesRef.current.value)` when images present; always clear `imagesRef.current.value = []` after send regardless.

4. **Update callers of `onSend` in `ChatPanelInner`**: `ChatPanelInner` calls `onSend={(text) => ...}` — update to accept `(text: string, images?: ImageContent[])` and include `images` in the `RpcCommand` sent via `send()`:
   ```typescript
   send({ type: 'prompt', message: text, ...(images && images.length > 0 ? { images } : {}) });
   ```

5. **Add CSS in `web/src/components/ChatPanel.css`**:
   ```css
   .chat-image-preview {
     display: flex;
     flex-wrap: wrap;
     gap: 6px;
     padding: 4px 8px;
     background: var(--bg-secondary, #1e1e1e);
     border-top: 1px solid var(--border, #333);
   }
   .chat-image-thumb {
     position: relative;
     display: inline-block;
   }
   .chat-image-thumb img {
     height: 60px;
     border-radius: 4px;
     border: 1px solid var(--border, #444);
   }
   .chat-image-remove {
     position: absolute;
     top: -4px;
     right: -4px;
     background: var(--danger, #f7768e);
     border: none;
     border-radius: 50%;
     width: 16px;
     height: 16px;
     font-size: 10px;
     cursor: pointer;
     display: flex;
     align-items: center;
     justify-content: center;
     color: white;
     padding: 0;
   }
   ```

6. **Verify**: `npm --prefix web run build` from the working directory exits 0 with zero warnings. TypeScript must accept the new `ImageContent` type across all call sites.

## Must-Haves

- [ ] `ImageContent` interface exported from `web/src/types.ts`
- [ ] `RpcCommand` prompt variant uses `images?: ImageContent[]` (not `unknown[]`)
- [ ] `onPaste` handler on chat textarea — only prevents default on image items, not text
- [ ] FileReader async pattern: `readAsDataURL` → `onload` → strip prefix → append to signal
- [ ] Thumbnail strip renders when images present; remove button clears individual image
- [ ] `onSend` signature updated to `(text: string, images?: ImageContent[])` in `ChatInput` props
- [ ] Images included in `RpcCommand` prompt payload when present
- [ ] Images cleared from signal after send
- [ ] `npm --prefix web run build` exits 0, zero warnings

## Observability Impact

- **Inspect at runtime**: Browser DevTools → Network tab → WS filter → find the outgoing frame on send — the `images` key will be present in the JSON payload with an array of base64 objects when images were pasted.
- **Failure state**: If `FileReader.onload` never fires (e.g., browser security restriction), `imagesRef.current.value` stays empty and send proceeds with text only — degraded but not broken. No visible error.
- **Diagnostic command**: In browser console after pasting: `document.querySelector('.chat-image-preview')` — should be non-null. If null with images pasted, the signal didn't trigger a re-render (check D072 pattern, signal must be `.value` not direct assignment).
- **Type safety check**: TypeScript compiler rejects `images?: unknown[]` at all call sites once `ImageContent[]` is in place — build failure is the observable failure mode.

## Verification

- `cd /home/elendal/IdeaProjects/workspace/.gsd/worktrees/M004 && npm --prefix web run build` exits 0, zero ESLint warnings
- TypeScript strict: no implicit any, all types resolve

## Inputs

- `web/src/types.ts` — current `RpcCommand` type (line ~30): `images?: unknown[]` needs updating; `ImageContent` interface to add
- `web/src/components/ChatPanel.tsx` — `ChatInput` component (~line 41): `interface ChatInputProps` and `onSend` callback; `ChatPanelInner` (~line 340+) calls `<ChatInput onSend={handleSend} ...>`
- `web/src/components/ChatPanel.css` — append new thumbnail strip styles

## Expected Output

- `web/src/types.ts` — `ImageContent` interface; `RpcCommand` prompt variant updated
- `web/src/components/ChatPanel.tsx` — `ChatInput` with paste handler, thumbnail strip, updated `onSend` signature; `ChatPanelInner` passes images in prompt
- `web/src/components/ChatPanel.css` — `.chat-image-preview`, `.chat-image-thumb`, `.chat-image-remove` styles
