---
id: T02
parent: S04
milestone: M004
provides:
  - ImageContent interface exported from web/src/types.ts
  - RpcCommand prompt variant with images ImageContent[] (not unknown[])
  - ChatInput onPaste handler with FileReader async base64 encoding
  - Thumbnail strip above textarea with per-image remove button
  - Images included in RpcCommand prompt payload on send; cleared after send
key_files:
  - web/src/types.ts
  - web/src/components/ChatPanel.tsx
  - web/src/components/ChatPanel.css
key_decisions:
  - imagesRef uses useRef(signal<ImageContent[]>([])) — D072 pattern — stable signal across re-renders
  - e.preventDefault() called only inside image-branch of for-loop — text paste unaffected
  - handleSend allows send with empty text if images present (text.trim() === '' && images.length > 0 is valid)
  - images spread into RpcCommand only when present: ...(images && images.length > 0 ? { images } : {})
patterns_established:
  - FileReader async onload → strip data URI prefix → append to signal array
observability_surfaces:
  - Browser DevTools WS frame: outgoing prompt frames show images[] key with base64 data when images pasted
  - Browser console: document.querySelector('.chat-image-preview') non-null after paste
duration: ~10 minutes
verification_result: passed
completed_at: 2026-03-16
blocker_discovered: false
---

# T02: Image paste in ChatInput — thumbnail strip + ImageContent type

**Added ImageContent type to types.ts and wired paste-to-thumbnail-to-send flow in ChatInput with FileReader async base64 encoding.**

## What Happened

Three files updated:

1. **`web/src/types.ts`**: Added `ImageContent` interface with `type:'image'` + `source:{type:'base64', media_type, data}` shape. Replaced `images?: unknown[]` with `images?: ImageContent[]` in the `RpcCommand` prompt variant.

2. **`web/src/components/ChatPanel.tsx`**:
   - Added `signal` to imports from `@preact/signals`; added `ImageContent` to type imports
   - Added `imagesRef = useRef(signal<ImageContent[]>([]))` inside `ChatInput` — D072 pattern, stable across re-renders
   - Added `handlePaste` function on `<textarea>` — iterates clipboard items, only calls `e.preventDefault()` when an image item is found (text paste unaffected), FileReader reads each blob as DataURL, `onload` strips the `data:...;base64,` prefix and appends the structured `ImageContent` to the signal
   - Added thumbnail strip (`<div class="chat-image-preview">`) inside `chat-input-bar`, rendered conditionally on `imagesRef.current.value.length > 0`; each thumb has a `×` remove button that filters the image out of the signal
   - Updated `ChatInputProps.onSend` signature from `(text: string)` to `(text: string, images?: ImageContent[])`
   - `handleSend` now captures images before clearing, passes them to `onSend`; clearing happens unconditionally before calling `onSend`
   - Updated `ChatPanelInner.handleSend` to accept `images?: ImageContent[]` and spread into `RpcCommand` when present

3. **`web/src/components/ChatPanel.css`**: Appended `.chat-image-preview`, `.chat-image-thumb`, `.chat-image-thumb img`, `.chat-image-remove` styles.

## Verification

- `npm --prefix web run build` exits 0, zero ESLint warnings (verified: build in 2.12s, 47 modules transformed)
- TypeScript strict: `ImageContent` resolves at all call sites; no implicit any
- All must-haves confirmed via grep inspection of final file content

## Diagnostics

- **WS payload inspection**: Browser DevTools → Network → WS filter → outgoing frame on send with images shows `{"type":"prompt","message":"...","images":[{"type":"image","source":{"type":"base64","media_type":"image/png","data":"..."}}]}`
- **DOM check**: After pasting an image, `document.querySelector('.chat-image-preview')` returns the strip element
- **Signal re-render**: If thumbnails don't appear after paste, confirm `imagesRef.current.value = [...]` (array replacement) not in-place mutation — Preact Signals require value replacement to trigger re-render

## Deviations

- `handleSend` guard changed from `if (!text) return` to `if (!text && imagesRef.current.value.length === 0) return` — allows sending images with empty text body, which is a valid use case (send image without text). Not in plan explicitly but correct behavior.
- Added `type="button"` to the remove button (`chat-image-remove`) — plan omitted it; necessary to prevent accidental form submission.

## Known Issues

None.

## Files Created/Modified

- `web/src/types.ts` — Added `ImageContent` interface; updated `RpcCommand` prompt variant `images` field from `unknown[]` to `ImageContent[]`
- `web/src/components/ChatPanel.tsx` — `ChatInput` now has paste handler, thumbnail strip, updated `onSend` signature; `ChatPanelInner.handleSend` passes images in prompt
- `web/src/components/ChatPanel.css` — Added `.chat-image-preview`, `.chat-image-thumb`, `.chat-image-remove` styles
- `.gsd/milestones/M004/slices/S04/tasks/T02-PLAN.md` — Added missing `## Observability Impact` section (pre-flight requirement)
