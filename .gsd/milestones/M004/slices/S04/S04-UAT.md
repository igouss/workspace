# S04: Image Paste + Subtask Instructions + Panel Polish — UAT

**Milestone:** M004
**Written:** 2026-03-16

## UAT Type

- UAT mode: artifact-driven (build gate + E2E) with live-runtime spot checks
- Why this mode is sufficient: All three features have clear build-time signals (TypeScript types, zero ESLint warnings) and are covered by the 16/16 E2E gate. Subtask injection and image paste have runtime observability paths. No human interaction is required to prove correctness at this risk level.

## Preconditions

1. Server running at `:7691` (E2E port) or `:7690` (production) — `go run . -port 7691` or systemd
2. `npm --prefix web run build` has been run and `web/dist/` is current
3. A task exists in the workspace project with at least one subtask (parent_id set)
4. Browser DevTools open with Network → WS filter active for image paste verification
5. `gsd` binary in PATH for subtask injection test (or inspect server log for injection log line)

## Smoke Test

Run `npm --prefix web run e2e` — must report `16 passed`. If green, the slice is fundamentally working.

## Test Cases

### 1. Drag-resize bottom panel

1. Open `http://localhost:7691/workspace?project=workspace` in a browser
2. Observe the bottom panel (Chat/Terminal tabs) at its default height (~300px)
3. Locate the 4px drag handle between the kanban area and the bottom panel (cursor should change to `ns-resize` on hover)
4. Click and drag the handle upward ~100px
5. Release the mouse
6. **Expected:** Panel height decreases live as you drag; panel height is ~200px after release. The kanban area expands correspondingly. No zombie mousemove listeners remain (verify: move mouse after release — panel does NOT continue resizing).

7. Drag handle downward ~150px
8. **Expected:** Panel height increases to ~350px. Content in the bottom panel (chat messages or terminal) scrolls/reflows correctly.

9. In browser console, run: `document.getElementById('bottom-panel').style.height`
10. **Expected:** Returns a px value matching the current panel height (e.g., `"350px"`), confirming signal-driven inline style.

### 2. Chat/Terminal tab toggle with resized panel

1. After resizing the panel in Test 1, click the "Terminal" tab
2. **Expected:** Terminal (ttyd iframe) appears; panel height preserved — does NOT reset to 300px.
3. Click "Chat" tab
4. **Expected:** Chat panel appears; panel height still preserved.

### 3. Image paste — thumbnail and send

1. Take a screenshot (macOS: ⌘⇧4 → space → click window; Linux: `scrot -s`), or copy any image to clipboard
2. Open a task modal → Chat panel should be visible in the bottom panel
3. Click the chat textarea
4. Paste (⌘V or Ctrl+V)
5. **Expected:** Thumbnail preview strip appears above the textarea showing the pasted image. A `×` remove button is visible on the thumbnail.

6. Click the `×` on the thumbnail
7. **Expected:** Thumbnail removed; strip disappears.

8. Paste again, then type `"look at this"` in the textarea
9. Click Send (or press Enter)
10. Open DevTools → Network → WS → find the outgoing frame
11. **Expected:** Frame contains `{"type":"prompt","message":"look at this","images":[{"type":"image","source":{"type":"base64","media_type":"image/png","data":"..."}}]}`. Thumbnail strip clears after send.

### 4. Text paste unaffected by image paste handler

1. Copy a text snippet (e.g., `const x = 42;`) to clipboard
2. Click the chat textarea
3. Paste (⌘V or Ctrl+V)
4. **Expected:** Text appears in the textarea. No thumbnail strip appears. No errors in browser console.

### 5. Subtask injection into first agent prompt

1. Ensure a task exists with 2+ subtasks (visible as `▸ N subtask(s)` badge on the task card)
2. Open the task modal → Chat tab
3. Type `"what are my subtasks?"` and send
4. In server stdout (or `journalctl --user -u workspace-manager | grep -i subtask`), look for:
   `agentSession <id>: prepended <N> subtasks to first prompt`
5. **Expected:** Log line present with correct task ID and subtask count. The gsd process receives a message with a `## Subtasks` markdown header followed by bullet list of subtask titles before the user's message.

6. Send a second message: `"proceed"`
7. **Expected:** No second injection log line. The `## Subtasks` prefix is NOT prepended to subsequent messages.

### 6. Subtask injection — task with no subtasks

1. Open a task with no subtasks (no badge on card)
2. Send any message in Chat
3. **Expected:** No injection log line in server stdout. Prompt delivered unmodified. No error.

### 7. Subtask injection — DB error path (failure-path diagnostic)

> This test is optional/diagnostic only; skip if you don't want to modify the running environment.

1. Start the server with a deliberately bad DB path: `./workspace-manager -port 7692 -db /nonexistent/path.db`
2. Send a message on any task in Chat
3. **Expected:** Server stderr shows `agentSession <id>: ListChildTasks: <err> — continuing without subtask injection`. The prompt is still delivered to gsd; agent session is not blocked.

## Edge Cases

### Image-only send (no text)

1. Paste an image into the chat input; leave textarea empty
2. Click Send
3. **Expected:** Message is sent (not blocked). WS frame contains `{"type":"prompt","message":"","images":[...]}`. Chat history shows the message with the image.

### Resize clamping — minimum height

1. Drag the panel handle as far up as possible
2. **Expected:** Panel height clamps at 100px minimum. Kanban area remains visible. No overflow/layout break.

### Resize clamping — maximum height

1. Drag the panel handle as far down as possible
2. **Expected:** Panel height clamps at 800px maximum. No layout overflow past viewport.

### Paste multiple images

1. Copy an image to clipboard, paste → thumbnail appears
2. Copy a second image, paste → second thumbnail appended
3. Remove first thumbnail with `×`
4. Send
5. **Expected:** WS frame contains exactly one image (the second); first was correctly removed.

## Failure Signals

- Panel height doesn't change on drag → `bottomPanelHeight.value` not read in JSX (D080 violation); check App.tsx inline style
- Panel keeps resizing after mouseup → `mouseup` listener not removed; check `handleResizeMouseDown` cleanup
- Thumbnail strip not appearing after paste → `imagesRef.current.value` in-place mutation instead of replacement; check `handlePaste` signal update
- Text paste blocked → `e.preventDefault()` called unconditionally (D079 violation); check the if-guard in handlePaste
- Subtask injection fires on second message → `firstPromptSent` not being set; check it's inside `stdinMu.Lock()`
- Build fails with TypeScript error → `ImageContent` not exported from types.ts or import missing in ChatPanel.tsx
- E2E test failures → most likely unrelated to S04 features; check git log for unintended regressions

## Requirements Proved By This UAT

- R031 (Image Paste in Chat Input) — paste handler, FileReader base64 encoding, thumbnail strip, images in WS frame, clear after send
- R033 (Chat/Terminal Panel Toggle — drag resize) — handle present with ns-resize cursor, signal-driven height, min/max clamp, no zombie listeners
- R034 (Subtask-as-Instructions Prompt Building) — first-prompt-only injection, markdown prefix, race-safe gate, DB error resilience

## Not Proven By This UAT

- Image paste from a file manager drop (vs clipboard): untested path; clipboard-based paste only
- Subtask injection with a real `gsd` binary receiving and rendering the subtask list: the log line proves injection; gsd processing is out of scope
- bottomPanelHeight persistence across page reloads: not implemented, not claimed
- Multi-client subtask injection race: the stdinMu race contract is proven by code inspection, not a concurrent E2E test

## Notes for Tester

- The resize handle is 4px tall — small target. If the cursor doesn't change to `ns-resize`, you may be hovering the bottom panel header area instead. The handle is the narrow strip immediately *above* the bottom panel's first visible content.
- For subtask injection, you need a task that actually has children (parent_id links). The child-count badge `▸ N subtask(s)` on the card confirms this. If no badge is visible, create a subtask via the modal's "Add Subtask" button first.
- The image paste test requires a real image on the clipboard. On Linux/headless, use `xclip -selection clipboard -t image/png -i screenshot.png` to load an image file into the clipboard before testing.
- `npm --prefix web run e2e` is the authoritative green gate. All 16 tests must pass. If any fail, check the Playwright HTML report at `web/playwright-report/index.html`.
