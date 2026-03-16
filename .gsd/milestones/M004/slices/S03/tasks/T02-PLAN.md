---
estimated_steps: 7
estimated_files: 3
---

# T02: Build PromptWidget component, CSS, and Go round-trip test

**Slice:** S03 — Interactive Prompt Widgets
**Milestone:** M004

## Description

Adds the visible interactive prompt widget UI and the Go test that proves the full round-trip. Consumes `pendingUIRequest: Signal<RpcExtensionUIRequest | null>` from T01. Renders the four method variants inline in `ChatPanelInner`; disables the textarea while a widget is active; clears the widget when the user responds. The Go test runs a fake gsd script that emits `extension_ui_request`, waits for `extension_ui_response` on stdin, then emits `agent_end` — proves the pipeline closes within 5s.

## Steps

1. **`web/src/components/ChatPanel.tsx` — update `ChatPanelInner` to consume `pendingUIRequest`:**
   - Destructure `pendingUIRequest` from `useAgentWS(project, task.id)`.
   - Pass `pendingUIRequest.value !== null` as a `blocked` boolean to `ChatInput`'s `disabled` prop (the textarea should be disabled, not just visually changed). Update `ChatInputProps` to accept `blocked?: boolean` and forward it to `<textarea disabled={isRunning || !!blocked}>`.
   - Insert `{pendingUIRequest.value && <PromptWidget request={pendingUIRequest.value} onRespond={handleRespond} />}` between `</div>{/* message list */}` and `<ChatInput .../>`.
   - Add `handleRespond` function:
     ```typescript
     function handleRespond(cmd: RpcCommand) {
       send(cmd);  // send() already clears pendingUIRequest.value for extension_ui_response
     }
     ```

2. **`web/src/components/ChatPanel.tsx` — add `PromptWidget` component (in same file):**

   ```typescript
   interface PromptWidgetProps {
     request: RpcExtensionUIRequest;
     onRespond: (cmd: RpcCommand) => void;
   }
   ```

   Four render branches by `request.method`:

   - **select**: title `<h4>`, then radio buttons (single) or checkboxes (if `allowMultiple`). Each option is a `<label><input type="radio"|"checkbox"> text</label>`. For single: clicking an option calls `onRespond({ type: 'extension_ui_response', id: request.id, value: option })`. For `allowMultiple`: show checkboxes + "Submit" button (local state via `useSignal<string[]>([])`), submit calls `onRespond({ type: 'extension_ui_response', id: request.id, values: selected })`.
   - **confirm**: title `<h4>`, message `<p>`, two buttons: "Yes" → `{ confirmed: true }`, "No" → `{ confirmed: false }`.
   - **input**: title `<h4>`, `<input type="text" placeholder={request.placeholder}>`, "Submit" button → `{ value: inputEl.value }`.
   - **editor**: title `<h4>`, `<textarea>` (pre-filled with `request.prefill ?? ''`), "Submit" button → `{ value: textareaEl.value }`.

   All four variants include a "Cancel" `<button class="prompt-widget-cancel">` that calls `onRespond({ type: 'extension_ui_response', id: request.id, cancelled: true })`.

   Use `useSignal` (imported from `@preact/signals`) for local widget state (selected checkboxes, input text). Import at top: `import { useSignal } from '@preact/signals';`

   Wrap each variant in `<div class="prompt-widget prompt-widget--{method}">`.

3. **`web/src/components/ChatPanel.css` — add `.prompt-widget` styles:**

   ```css
   .prompt-widget {
     background: var(--surface-2, #1e1e2e);
     border: 1px solid var(--accent, #7aa2f7);
     border-radius: 6px;
     padding: 12px 16px;
     margin: 8px 0;
     display: flex;
     flex-direction: column;
     gap: 8px;
   }
   .prompt-widget h4 {
     margin: 0;
     font-size: 0.875rem;
     color: var(--text-1, #cdd6f4);
   }
   .prompt-widget p {
     margin: 0;
     font-size: 0.8rem;
     color: var(--text-2, #a6adc8);
   }
   .prompt-widget-options {
     display: flex;
     flex-direction: column;
     gap: 4px;
   }
   .prompt-widget-options label {
     display: flex;
     align-items: center;
     gap: 8px;
     cursor: pointer;
     font-size: 0.85rem;
     padding: 4px 8px;
     border-radius: 4px;
   }
   .prompt-widget-options label:hover {
     background: var(--surface-3, #313244);
   }
   .prompt-widget-actions {
     display: flex;
     gap: 8px;
     margin-top: 4px;
   }
   .prompt-widget-btn {
     padding: 4px 12px;
     border-radius: 4px;
     border: none;
     cursor: pointer;
     font-size: 0.8rem;
     background: var(--accent, #7aa2f7);
     color: #1e1e2e;
   }
   .prompt-widget-btn--confirm-no {
     background: var(--surface-3, #313244);
     color: var(--text-1, #cdd6f4);
   }
   .prompt-widget-cancel {
     background: none;
     border: none;
     color: var(--text-2, #a6adc8);
     cursor: pointer;
     font-size: 0.75rem;
     text-decoration: underline;
     padding: 0;
   }
   .prompt-widget-input,
   .prompt-widget-textarea {
     background: var(--surface-3, #313244);
     border: 1px solid var(--border, #45475a);
     border-radius: 4px;
     color: var(--text-1, #cdd6f4);
     font-size: 0.85rem;
     padding: 6px 8px;
     width: 100%;
     box-sizing: border-box;
   }
   .prompt-widget-textarea {
     min-height: 80px;
     resize: vertical;
   }
   ```

4. **`internal/server/server_test.go` — add `TestProjectTaskAgentWS_ExtensionUIRoundTrip`:**

   Add a new fake gsd constant `uiRoundTripGSD` (follow the `exec sleep` pattern from D038):
   ```go
   // uiRoundTripGSD emits agent_start, then extension_ui_request, reads one line from stdin
   // (the extension_ui_response), emits agent_end, then exec-sleeps so SIGKILL closes the pipe.
   const uiRoundTripGSD = "#!/bin/sh\n" +
     "echo '{\"type\":\"agent_start\"}'\n" +
     "echo '{\"type\":\"extension_ui_request\",\"id\":\"req1\",\"method\":\"select\",\"title\":\"Pick one\",\"options\":[\"a\",\"b\"]}'\n" +
     "read -r line\n" +
     "echo '{\"type\":\"agent_end\",\"messages\":[]}'\n" +
     "exec sleep 100\n"
   ```

   Test function (mirrors the structure of existing WS tests):
   ```go
   func TestProjectTaskAgentWS_ExtensionUIRoundTrip(t *testing.T) {
     ts, srv, database, _ := newAgentTestServer(t)
     defer ts.Close()
     srv.AgentCmd = writeFakeGSD(t, uiRoundTripGSD)

     proj, err := database.FindProjectByName("myproj")
     if err != nil { t.Fatalf("FindProjectByName: %v", err) }
     task, err := database.CreateTask(proj.ID, "UIRoundTrip", "", "planning", nil, nil, nil)
     if err != nil { t.Fatalf("CreateTask: %v", err) }

     wsURL := "ws" + strings.TrimPrefix(ts.URL, "http") +
       "/workspace/api/projects/myproj/tasks/" + strconv.FormatInt(task.ID, 10) + "/agent/ws"
     conn := dialWS(t, wsURL)
     defer conn.CloseNow()

     // Expect agent_start
     msg1 := readWSEvent(t, conn, 3*time.Second)
     if msg1["type"] != "agent_start" {
       t.Errorf("want agent_start, got %q", msg1["type"])
     }

     // Expect extension_ui_request
     msg2 := readWSEvent(t, conn, 3*time.Second)
     if msg2["type"] != "extension_ui_request" {
       t.Fatalf("want extension_ui_request, got %q", msg2["type"])
     }
     if msg2["id"] != "req1" {
       t.Errorf("want id=req1, got %q", msg2["id"])
     }

     // Send extension_ui_response
     resp := map[string]any{"type": "extension_ui_response", "id": "req1", "value": "a"}
     sendCtx, sendCancel := context.WithTimeout(context.Background(), 3*time.Second)
     defer sendCancel()
     if err := wsjson.Write(sendCtx, conn, resp); err != nil {
       t.Fatalf("send response: %v", err)
     }

     // Expect agent_end within 5s
     msg3 := readWSEvent(t, conn, 5*time.Second)
     if msg3["type"] != "agent_end" {
       t.Errorf("want agent_end, got %q", msg3["type"])
     }
   }
   ```

5. **Verify all gates pass:**
   ```bash
   npm --prefix web run build        # 0 errors, 0 warnings
   go test ./internal/server/... -run TestProjectTaskAgentWS_ExtensionUIRoundTrip -v -timeout 30s
   go test ./...
   npm --prefix web run e2e          # 16/16 green
   ```

## Must-Haves

- [ ] `PromptWidget` added to `ChatPanel.tsx` — renders all 4 methods (select, confirm, input, editor)
- [ ] All 4 variants include a "Cancel" button → `{ cancelled: true }`
- [ ] `select` with `allowMultiple: true` uses checkboxes + Submit; single uses radio buttons
- [ ] Widget positioned between `.chat-messages` div and `<ChatInput>` in `ChatPanelInner`
- [ ] `ChatInput` textarea `disabled` when `pendingUIRequest.value !== null` (prop forwarding, not just visually)
- [ ] `.prompt-widget` CSS added to `ChatPanel.css`
- [ ] `TestProjectTaskAgentWS_ExtensionUIRoundTrip` added to `server_test.go` and passes
- [ ] No `console.log` or debug statements (R023 `no-console` rule)
- [ ] `npm run build` exits 0 with 0 warnings
- [ ] `go test ./...` all green
- [ ] `npm run e2e` 16/16 green

## Verification

```bash
npm --prefix web run build
go test ./internal/server/... -run TestProjectTaskAgentWS_ExtensionUIRoundTrip -v -timeout 30s
go test ./...
npm --prefix web run e2e
```

## Observability Impact

- Signals added/changed: `pendingUIRequest.value` set on `extension_ui_request` (T01), cleared on `extension_ui_response` send (T01)
- How a future agent inspects this: browser console `window.__preact_devtools__` or `activeChatTask.value` + checking `document.querySelector('.prompt-widget')` is visible; WS DevTools frames show incoming `extension_ui_request` and outgoing `extension_ui_response`
- Failure state exposed: if widget never disappears → `send()` was not called or `extension_ui_response` was not forwarded to stdin; Go test prints the received `agent_end` (or timeout error) to diagnose

## Inputs

- `web/src/hooks/useAgentWS.ts` — T01 output: `pendingUIRequest: Signal<RpcExtensionUIRequest | null>` now returned from hook
- `web/src/types.ts` — T01 output: `RpcExtensionUIRequest` type, tightened `RpcCommand.extension_ui_response`
- `web/src/components/ChatPanel.tsx` — existing `ChatPanelInner` (233 lines); `ChatInput` already accepts `isRunning` for disabled state
- `web/src/components/ChatPanel.css` — existing CSS to append to
- `internal/server/server_test.go` — `writeFakeGSD`, `dialWS`, `readWSEvent`, `newAgentTestServer` helpers already present; `uiRoundTripGSD` constant + `TestProjectTaskAgentWS_ExtensionUIRoundTrip` to add

## Expected Output

- `web/src/components/ChatPanel.tsx` — `PromptWidget` component added; `ChatPanelInner` renders it; `ChatInput` receives `blocked` prop
- `web/src/components/ChatPanel.css` — `.prompt-widget` and variant classes added
- `internal/server/server_test.go` — `uiRoundTripGSD` constant + `TestProjectTaskAgentWS_ExtensionUIRoundTrip` test function added
