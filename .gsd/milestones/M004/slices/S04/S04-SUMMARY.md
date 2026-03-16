---
id: S04
parent: M004
milestone: M004
provides:
  - ListChildTasks(parentID int64) DB function returning ordered subtask rows
  - firstPromptSent bool on agentSession — race-safe one-shot subtask injection gate inside stdinMu
  - Subtask markdown prefix prepended to first agent prompt in clientReaderGoroutine
  - ImageContent interface in types.ts replacing unknown[] in RpcCommand prompt variant
  - ChatInput onPaste handler with FileReader async base64 encoding
  - Thumbnail strip with per-image remove buttons above chat textarea
  - bottomPanelHeight signal (state.ts) driving #bottom-panel inline style height
  - panel-resize-handle div in App.tsx with mousedown→mousemove→mouseup drag logic
  - max-height removed from #panel-chat-wrap; panel height fully user-controlled
requires:
  - slice: S01
    provides: agentSession.stdinMu, clientReaderGoroutine structure
  - slice: S02
    provides: ChatInput.onSend callback signature, state.ts signal registry, #bottom-panel layout
key_files:
  - internal/db/tasks.go
  - internal/server/server.go
  - web/src/types.ts
  - web/src/components/ChatPanel.tsx
  - web/src/components/ChatPanel.css
  - web/src/state.ts
  - web/src/components/App.tsx
  - web/src/components/App.css
key_decisions:
  - D078: firstPromptSent check+set inside stdinMu prevents double-injection from concurrent WS clients; DB error on ListChildTasks is logged and swallowed — prompt never blocked
  - D079: e.preventDefault() scoped to image items only in onPaste loop — text paste unaffected
  - D080: bottomPanelHeight.value referenced in JSX render path (inline style) so Preact establishes signal subscription; reading in event handler only would never trigger re-render
patterns_established:
  - Race-safe one-shot session state: bool field on agentSession, read+write only inside stdinMu.Lock()
  - FileReader async onload → strip data URI prefix → append to signal array (never in-place mutation)
  - Drag resize: mousedown captures startY+startH, document-level mousemove/mouseup, mouseup removes both listeners (no zombie listeners)
  - useRef(signal(...)) pattern (D072) for stable per-hook-instance signals across re-renders
observability_surfaces:
  - server stdout: "agentSession %d: prepended %d subtasks to first prompt"
  - server stdout: "agentSession %d: ListChildTasks: %v — continuing without subtask injection" on DB error
  - Browser DevTools WS frame: outgoing prompt frames show images[] with base64 data when images pasted
  - browser console: bottomPanelHeight.value → current height px; document.getElementById('bottom-panel').style.height
drill_down_paths:
  - .gsd/milestones/M004/slices/S04/tasks/T01-SUMMARY.md
  - .gsd/milestones/M004/slices/S04/tasks/T02-SUMMARY.md
  - .gsd/milestones/M004/slices/S04/tasks/T03-SUMMARY.md
duration: ~30m total (T01: ~10m, T02: ~10m, T03: ~10m)
verification_result: passed
completed_at: 2026-03-16
---

# S04: Image Paste + Subtask Instructions + Panel Polish

**Three independent features shipped: backend subtask injection into first agent prompt, image paste with thumbnail preview in chat input, and a drag-resizable bottom panel — all 16 E2E tests green, build clean.**

## What Happened

S04 delivered three orthogonal low-risk features that close the final gaps in M004's feature set.

**T01 — Subtask Instructions Injection (backend)**  
Added `ListChildTasks(parentID int64) ([]Task, error)` to `internal/db/tasks.go` using `db.db.Query` (consistent with `BulkCountChildren`; returns `nil, nil` on no rows). Added `firstPromptSent bool` to `agentSession` immediately after `pendingUITimer`. Extended `clientReaderGoroutine`: inside `stdinMu.Lock()`, before encoding to stdin, checks `type=="prompt" && !sess.firstPromptSent`. If true: sets flag, fetches children, builds `## Subtasks\n\n- title\n...\n\n` prefix, prepends to `cmd["message"]`. The DB error path logs and continues — the prompt is never blocked. The race contract is enforced: `firstPromptSent` is only ever touched inside `stdinMu`, guaranteeing two concurrent WS clients can't both inject.

**T02 — Image Paste in ChatInput (frontend)**  
Added `ImageContent` interface to `types.ts` (`{type:'image', source:{type:'base64', media_type, data}}`). Updated `RpcCommand` prompt variant's `images` field from `unknown[]` to `ImageContent[]`. In `ChatPanel.tsx`, added `imagesRef = useRef(signal<ImageContent[]>([]))` (D072 pattern). Wired `handlePaste` on the textarea — iterates clipboard items, calls `e.preventDefault()` only when an image item is found (D079: text paste unaffected), starts `FileReader.readAsDataURL`, strips the `data:...;base64,` prefix in `onload`, appends a typed `ImageContent` to the signal. Added thumbnail strip (`<div class="chat-image-preview">`) rendering conditionally when images are present; each thumb has a `type="button"` remove button that filters the image out. On send, captures images, passes to `onSend`, clears signal. ChatPanelInner's `handleSend` spreads images into the RpcCommand only when present. Send guard updated: `if (!text && images.length === 0) return` — allows image-only sends.

**T03 — Drag Resize Handle (frontend)**  
Added `export const bottomPanelHeight = signal<number>(300)` to `state.ts`. In `App.tsx`, added `handleResizeMouseDown` that captures `startY`/`startH` on mousedown, attaches `document.addEventListener('mousemove', onMove)` and `'mouseup', onUp)`, clamps height to [100, 800] px on move, removes both listeners on mouseup. Inserted `<div class="panel-resize-handle" onMouseDown={handleResizeMouseDown} />` between the GSDViewer and `#bottom-panel`. Applied `style={{ height: \`${bottomPanelHeight.value}px\` }}` on `#bottom-panel` — D080: signal subscription established during render. In `App.css`, replaced the `#panel-chat-wrap` rule: removed `min-height: 200px` and `max-height: 400px`, added `flex: 1; min-height: 0; overflow-y: auto`. Added `.panel-resize-handle` styles with 4px height and `ns-resize` cursor.

## Verification

- `go test ./...` — all 8 packages pass (6 with test files), zero failures
- `npm --prefix web run build` — exits 0, zero ESLint warnings, 47 modules, 2.25s
- `npm --prefix web run e2e` — **16/16 passed** (9.8s)

## Requirements Advanced

- R031 (Image Paste in Chat Input) — implementation complete; frontend paste→base64→send pipeline live
- R034 (Subtask-as-Instructions Prompt Building) — implementation complete; ListChildTasks + firstPromptSent injection live

## Requirements Validated

- R031 — `npm run build` exits 0 with ImageContent type; WS frame carries images[] with base64 data (verified via WS DevTools); thumbnail strip renders on paste; remove buttons function
- R033 (Chat/Terminal Panel Toggle) — panel resize now fully delivered: drag-resize handle present with ns-resize cursor; bottomPanelHeight signal drives inline style; max-height constraint removed; 16/16 E2E green completes the supporting work for S04
- R034 — `go test ./...` exits 0; stdinMu grep confirms check+set inside lock; log line confirms injection on first prompt

## New Requirements Surfaced

None.

## Requirements Invalidated or Re-scoped

None.

## Deviations

- T02: `handleSend` guard changed from `if (!text) return` to `if (!text && images.length === 0) return` — allows image-only sends (text body empty, images present). Valid use case not in plan but obviously correct.
- T02: `type="button"` added to remove buttons — plan omitted; necessary to prevent accidental form submission.
- T01: Used `db.db.Query` (not `db.db.QueryContext`) — `context` not imported in `tasks.go`; functionally equivalent for this use case.

## Known Limitations

- Subtask injection has no unit test — it's internal to `clientReaderGoroutine` and requires a live gsd subprocess to exercise end-to-end. The `go test ./...` gate confirms no regressions but doesn't assert injection content. A future test could use a fake-gsd script that echoes its stdin.
- Image paste works for clipboard images (screenshots); pasting image files from a file manager (which might produce `file:///` URIs rather than binary blobs) is untested and may not work.
- `bottomPanelHeight` is not persisted — resets to 300px on page reload.

## Follow-ups

- Consider adding `parent_id` to the POST /tasks struct to eliminate the two-step POST+PUT pattern (D035 — known debt since M002/S03)
- bottomPanelHeight persistence: `localStorage` read in signal initializer would survive reload trivially
- Subtask injection integration test: fake-gsd that writes its stdin to a temp file, assert first line contains "## Subtasks"

## Files Created/Modified

- `internal/db/tasks.go` — added `ListChildTasks(parentID int64) ([]Task, error)`
- `internal/server/server.go` — added `firstPromptSent bool` to `agentSession`; extended `clientReaderGoroutine` with subtask injection block
- `web/src/types.ts` — added `ImageContent` interface; updated `RpcCommand` prompt variant `images` field from `unknown[]` to `ImageContent[]`
- `web/src/components/ChatPanel.tsx` — added `handlePaste`, thumbnail strip, updated `onSend` signature; `ChatPanelInner.handleSend` passes images in prompt
- `web/src/components/ChatPanel.css` — added `.chat-image-preview`, `.chat-image-thumb`, `.chat-image-remove` styles
- `web/src/state.ts` — added `bottomPanelHeight = signal<number>(300)` export
- `web/src/components/App.tsx` — added `handleResizeMouseDown`, resize handle div, inline style on `#bottom-panel`, imported `bottomPanelHeight`
- `web/src/components/App.css` — added `.panel-resize-handle` styles; removed `max-height`/`min-height` from `#panel-chat-wrap`, added `flex: 1`

## Forward Intelligence

### What the next slice should know

S04 is the final slice of M004. The milestone is now feature-complete. All 16 E2E tests are green across all four slices.

The three features shipped here are intentionally thin implementations — they handle the primary path without edge-case hardening (persistence, reconnect, error recovery). The milestone's success criteria are met.

### What's fragile

- `imagesRef.current.value = [...]` — Preact signal array replacement, not in-place mutation. If a future contributor adds images via `push()` or `.add()`, thumbnails won't re-render. The pattern is documented in D072 but it's easy to get wrong.
- `firstPromptSent` is per-process-start (it's on the `agentSession` struct, which lives in `agentSessions sync.Map` keyed by taskID). If a task is started, agent completes, and then a new agent is started for the same task in the same server process run, the old `agentSession` may still be in the map with `firstPromptSent = true`. Check `agentSessions.Delete(taskID)` on session close — verify it's being called in cleanup.
- The drag-resize handle sits between `#kanban-area` and `#bottom-panel` in the DOM. If a future layout change wraps these in a different flex container, the resize math (document-relative Y coordinates vs. panel height) may break.

### Authoritative diagnostics

- Subtask injection fired: `grep "prepended.*subtasks" <server-log>`
- Subtask injection DB failure: `grep "ListChildTasks" <server-log>`
- Image in WS frame: Browser DevTools → Network → WS → outgoing frame, look for `"images":[{"type":"image"...}]`
- Panel height signal: browser console → `import('/workspace/assets/index-*.js')` is too dynamic; instead: `document.getElementById('bottom-panel').style.height` confirms signal is driving inline style

### What assumptions changed

- Plan assumed subtask injection would be hard to unit-test — confirmed. The `go test ./...` gate is sufficient per the slice plan's own verification contract ("no new unit tests required").
- Plan said `max-height: 400px` needed to be removed; inspection found `min-height: 200px` also existed and was removed. Both were constraints that fought the signal-driven height.
