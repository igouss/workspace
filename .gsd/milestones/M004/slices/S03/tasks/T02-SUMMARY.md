---
id: T02
parent: S03
milestone: M004
provides:
  - PromptWidget component in ChatPanel.tsx — renders select/confirm/input/editor variants with cancel
  - ChatInput blocked prop — textarea disabled when pendingUIRequest.value !== null
  - .prompt-widget CSS family in ChatPanel.css
  - TestProjectTaskAgentWS_ExtensionUIRoundTrip in server_test.go — passes
  - server.go clientReaderGoroutine bug fix (removed conn.CloseRead() double-reader)
key_files:
  - web/src/components/ChatPanel.tsx
  - web/src/components/ChatPanel.css
  - internal/server/server_test.go
  - internal/server/server.go
key_decisions:
  - D076: PromptWidget uses useSignal for local state (fresh per mount, not stable across re-renders)
  - D077: conn.CloseRead() removed from clientReaderGoroutine — conflicts with wsjson.Read() double-reader
patterns_established:
  - PromptWidget as inline discriminated-union renderer driven by RpcExtensionUIRequest.method field
observability_surfaces:
  - document.querySelector('.prompt-widget') visible → widget active
  - pendingUIRequest.value in browser console → RpcExtensionUIRequest | null
  - WS DevTools frames — extension_ui_request inbound / extension_ui_response outbound
duration: ~20m
verification_result: passed
completed_at: 2026-03-16
blocker_discovered: false
---

# T02: Build PromptWidget component, CSS, and Go round-trip test

**Added PromptWidget (4 method variants + cancel), disabled ChatInput textarea when widget is active, added `.prompt-widget` CSS, and proved the full round-trip with `TestProjectTaskAgentWS_ExtensionUIRoundTrip` — which also surfaced and fixed a latent double-reader bug in `clientReaderGoroutine`.**

## What Happened

Straight implementation of the plan with one unplanned bug discovery:

1. **`web/src/components/ChatPanel.tsx`** — Added `useSignal` import. Updated `ChatInputProps` with `blocked?: boolean` and forwarded it to `<textarea disabled={isRunning || !!blocked}>`. Added `PromptWidget` component (all 4 method branches, each with a Cancel button sending `cancelled: true`). Wired `pendingUIRequest` from `useAgentWS` into `ChatPanelInner`; added `handleRespond`; inserted `<PromptWidget>` between `.chat-messages` div and `<ChatInput>`; passed `blocked={pendingUIRequest.value !== null}` to `ChatInput`.

2. **`web/src/components/ChatPanel.css`** — Appended full `.prompt-widget` CSS block as specified.

3. **`internal/server/server_test.go`** — Added `uiRoundTripGSD` constant and `TestProjectTaskAgentWS_ExtensionUIRoundTrip` test. Test initially failed.

4. **Bug discovery — `clientReaderGoroutine` double-reader (D077):** The test failed with `StatusProtocolError: received header with unexpected rsv bits set`. Root cause: `clientReaderGoroutine` called `conn.CloseRead(context.Background())` then immediately entered a `wsjson.Read` loop on the same connection. `CloseRead` starts an internal goroutine that owns the read path exclusively — it closes the connection with `StatusPolicyViolation` if a data frame arrives (or worse, causes a protocol error as seen). Since no existing test sent data to the server, this was latent. Fix: replaced `ctx := conn.CloseRead(context.Background())` with `ctx := context.Background()`. The `wsjson.Read` loop handles connection close natively by returning an error.

## Verification

```
npm --prefix web run build
→ ✓ built in 2.19s (0 warnings, exit 0)

go test ./internal/server/... -run TestProjectTaskAgentWS_ExtensionUIRoundTrip -v -timeout 30s
→ --- PASS: TestProjectTaskAgentWS_ExtensionUIRoundTrip (0.01s)

go test ./...
→ all packages ok (exit 0)

npm --prefix web run e2e
→ 16 passed (9.6s)
```

All four verification gates green.

## Diagnostics

- `document.querySelector('.prompt-widget')` → non-null when widget is active
- `handle.pendingUIRequest.value` in browser console → `RpcExtensionUIRequest` object (or null when idle)
- WS DevTools: filter frames for `extension_ui_request` / `extension_ui_response` to trace the round-trip
- If widget never disappears after send: check that `sendRef.current` is clearing `pendingUIRequest.value` (D075) and that `wsjson.Write` reaches the server without a protocol error
- Go test failure: `go test ./internal/server/... -run TestProjectTaskAgentWS_ExtensionUIRoundTrip -v 2>&1 | grep -E "FAIL|protocol|timeout|panic"`

## Deviations

**`internal/server/server.go` modified (not in task plan):** Removed `conn.CloseRead()` from `clientReaderGoroutine` to fix the double-reader bug exposed by the new test. This is a correctness fix, not scope creep — the bug would silently drop all `extension_ui_response` messages in production.

## Known Issues

None.

## Files Created/Modified

- `web/src/components/ChatPanel.tsx` — Added `useSignal` import; `ChatInputProps.blocked`; `PromptWidget` component; wired into `ChatPanelInner`
- `web/src/components/ChatPanel.css` — Appended `.prompt-widget` and variant CSS classes
- `internal/server/server_test.go` — Added `uiRoundTripGSD` constant + `TestProjectTaskAgentWS_ExtensionUIRoundTrip`
- `internal/server/server.go` — Removed `conn.CloseRead()` from `clientReaderGoroutine` (D077 bug fix)
- `.gsd/DECISIONS.md` — Appended D077
- `.gsd/milestones/M004/slices/S03/S03-PLAN.md` — Marked T02 `[x]`
