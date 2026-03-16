# S03: Interactive Prompt Widgets — UAT

**Milestone:** M004
**Written:** 2026-03-16

## UAT Type

- UAT mode: artifact-driven (Go round-trip test + TypeScript build gate)
- Why this mode is sufficient: `TestProjectTaskAgentWS_ExtensionUIRoundTrip` exercises the full mechanical path — fake gsd emits `extension_ui_request` over stdout, WS test client sends `extension_ui_response`, Go confirms the response reached gsd stdin within 5s. TypeScript build with strict mode and `--max-warnings 0` proves the discriminated union types are correctly wired. The widget rendering and input-blocking are wired statically to the same signal. Human UAT is available below for visual confirmation but not required for slice acceptance.

## Preconditions

- Working directory: `/home/elendal/IdeaProjects/workspace/.gsd/worktrees/M004`
- `npm --prefix web run build` has been run (produces `web/dist/`)
- Go server binary compiles (`go build .`)
- For browser UAT: server running at `:7690` (`./workspace-manager` or via `go run .`)
- For browser UAT: a task exists on the kanban board and its chat panel is open

## Smoke Test

```bash
go test ./internal/server/... -run TestProjectTaskAgentWS_ExtensionUIRoundTrip -v -timeout 30s
```
Expected: `--- PASS: TestProjectTaskAgentWS_ExtensionUIRoundTrip` within 5s. This is the definitive acceptance check for the round-trip.

---

## Test Cases

### 1. TypeScript build — zero warnings, zero errors

```bash
cd /home/elendal/IdeaProjects/workspace/.gsd/worktrees/M004
npm --prefix web run build 2>&1
```

1. Run the command above.
2. **Expected:** `✓ built in N.NNs` with no lines containing `warning` or `error TS`. Exit code 0. ESLint must produce no output (0 warnings enforced by `--max-warnings 0`).

---

### 2. Go round-trip test — extension_ui_request → stdin response

```bash
go test ./internal/server/... -run TestProjectTaskAgentWS_ExtensionUIRoundTrip -v -timeout 30s
```

1. Run the command above.
2. **Expected:** `--- PASS: TestProjectTaskAgentWS_ExtensionUIRoundTrip (0.XXs)`. The test simulates a fake gsd that emits `{"type":"extension_ui_request","id":"req1","method":"select","title":"Pick one","options":["a","b"]}`, the Go server forwards it to the WS client, the client responds with `{"type":"extension_ui_response","id":"req1","value":"a"}`, and the fake gsd reads it from stdin, then emits `agent_end`.

---

### 3. Full Go suite — no regression

```bash
go test ./... 2>&1
```

1. Run the command above.
2. **Expected:** All packages exit `ok`. No `FAIL` lines. Zero test failures. The D077 fix must not have broken any existing WS tests.

---

### 4. Playwright E2E — 16/16 green

```bash
npm --prefix web run e2e 2>&1 | tail -5
```

1. Run the command above.
2. **Expected:** `16 passed` in the final summary. Zero failures. All pre-existing tests including `terminal-toggle.spec.ts` remain green.

---

### 5. RpcExtensionUIRequest type — narrowing and exhaustiveness (browser DevTools)

1. Open the running app at `http://localhost:7690/workspace`.
2. Open DevTools → Console.
3. Confirm `web/dist/` is built with the latest code (`npm run build` was run).
4. Open a task modal with chat panel active.
5. In the DevTools console, access the agent WS handle if exposed, or check types at build time via step 1 (TypeScript strict build is the proxy for this).
6. **Expected (compile-time):** Build exits 0. Any access of `req.options` when `req.method !== 'select'` would be a TypeScript error. Any access of `req.value` when `req.method !== 'input'` would be a TypeScript error. The discriminated union is properly narrow.

---

### 6. Widget renders and blocks input (browser UAT — visual)

**Precondition:** Server running with a modified gsd stub that emits an `extension_ui_request`. In practice, inject a fake message via the WS DevTools panel or use a test endpoint.

1. Open a task in the chat panel (Chat tab active at bottom).
2. Inject via DevTools WS panel: send `{"type":"extension_ui_request","id":"req1","method":"select","title":"Pick one","options":["Option A","Option B"]}` as a server-sent frame (or use a test agent that emits this).
3. **Expected:** A `.prompt-widget` element appears between the message list and the chat input. The textarea/input in ChatInput is disabled (cannot type). The widget shows the title "Pick one" and two buttons "Option A" and "Option B" plus a "Cancel" button.

---

### 7. Widget responds and clears (browser UAT — visual)

1. With the widget visible from test case 6:
2. Click "Option A".
3. **Expected:** The widget disappears immediately. The chat input textarea becomes enabled. DevTools WS panel shows an outbound frame: `{"type":"extension_ui_response","id":"req1","value":"Option A"}`.

---

### 8. Cancel button sends cancelled:true (browser UAT — visual)

1. With the widget visible from test case 6:
2. Click the "Cancel" button.
3. **Expected:** The widget disappears. DevTools WS panel shows an outbound frame containing `"cancelled":true`.

---

### 9. Confirm widget variant

1. Inject: `{"type":"extension_ui_request","id":"req2","method":"confirm","title":"Are you sure?","message":"This cannot be undone"}`.
2. **Expected:** Widget renders with "Yes" and "No" buttons (and Cancel). Clicking "Yes" sends `{"type":"extension_ui_response","id":"req2","confirmed":true}`. Clicking "No" sends `{"type":"extension_ui_response","id":"req2","confirmed":false}`.

---

### 10. Input widget variant

1. Inject: `{"type":"extension_ui_request","id":"req3","method":"input","title":"Enter name","placeholder":"Type here..."}`.
2. **Expected:** Widget renders with a text field pre-filled with empty string and a Submit button. User types "hello", clicks Submit. Outbound frame: `{"type":"extension_ui_response","id":"req3","value":"hello"}`. ChatInput textarea re-enables.

---

### 11. Editor widget variant

1. Inject: `{"type":"extension_ui_request","id":"req4","method":"editor","title":"Edit content","content":"initial text"}`.
2. **Expected:** Widget renders with a `<textarea>` pre-filled with "initial text" and a Submit button. User edits to "edited text", clicks Submit. Outbound frame: `{"type":"extension_ui_response","id":"req4","value":"edited text"}`.

---

## Edge Cases

### Rapid re-inject — old widget replaced by new

1. Inject `extension_ui_request` with id "req1".
2. Before responding, inject a second `extension_ui_request` with id "req2".
3. **Expected:** The widget updates to reflect "req2". Responding sends `extension_ui_response` with id "req2". (pendingUIRequest.value is overwritten by the second dispatch.)

### WS disconnect while widget is active (known limitation)

1. With a widget active, close the browser tab or disconnect the WS.
2. **Expected (current behavior):** gsd blocks on stdin indefinitely — `cancelled: true` is NOT sent on disconnect. This is a known gap (see Known Limitations in S03-SUMMARY.md). Do not file this as a bug for S03 — it is a documented follow-up for S04 or later.

### pendingUIRequest.value in console — idle state

1. After responding to a widget, open DevTools console.
2. Access `handle.pendingUIRequest.value` (if exposed via AgentWSHandle on window or via component state).
3. **Expected:** `null` — the signal is cleared at the send site (D075).

---

## Failure Signals

- `npm run build` prints `warning` or `error TS` → type contract broken; check `RpcExtensionUIRequest` union and all use sites
- `TestProjectTaskAgentWS_ExtensionUIRoundTrip` times out → likely the double-reader bug re-introduced; check `clientReaderGoroutine` for `conn.CloseRead()`
- `TestProjectTaskAgentWS_ExtensionUIRoundTrip` fails with `StatusProtocolError` → `conn.CloseRead()` is back in `clientReaderGoroutine` (D077 regression)
- Widget appears but ChatInput textarea remains enabled → `blocked` prop not threaded through `ChatInputProps`, or `pendingUIRequest.value` is not being read in `ChatPanelInner`
- Widget does not disappear after responding → D075 clear not in `sendRef.current`; check that `pendingUIRequest.value = null` is set before `wsjson.Write` for `extension_ui_response` type
- E2E failures in terminal-toggle or other pre-existing tests → likely a regression in the `server.go` fix; check that D077 fix is intact

## Requirements Proved By This UAT

- R030 — Interactive Prompt Widgets: round-trip test (TC2) proves the mechanical path end-to-end. TypeScript build (TC1) proves the type contract. Widget render/clear/block tests (TC6–TC11) prove UI behavior.

## Not Proven By This UAT

- Timeout / auto-cancel on WS disconnect — not implemented in S03 (known limitation)
- Multi-select (values[]) response path — type exists but PromptWidget only renders single-select buttons
- Concurrent multiple pending requests — behavior undefined if server emits two requests before first is answered
- Real gsd binary integration — test uses a shell stub; real `gsd --mode rpc` integration verified in S04 milestone acceptance

## Notes for Tester

- The Go round-trip test (TC2) is the single most important check. If it passes, the mechanical contract is solid.
- Browser UAT (TC6–TC11) requires injecting WS frames manually via DevTools unless a test endpoint is available. DevTools: Network → open task WS connection → Frames tab → click "Send" and paste the JSON. Frames sent from the DevTools panel appear as server-to-client frames.
- The D077 fix (`conn.CloseRead()` removal) is in `server.go`. If someone adds it back thinking it's needed for connection hygiene, TC2 will fail immediately with a protocol error. The `wsjson.Read` loop already handles connection close via error return — no explicit `CloseRead` needed.
- `pendingUIRequest.value` signal is accessible from the `AgentWSHandle` returned by `useAgentWS`. In a dev build, consider exposing it on `window` for console inspection.
