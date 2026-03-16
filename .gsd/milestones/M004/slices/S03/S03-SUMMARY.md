---
id: S03
parent: M004
milestone: M004
provides:
  - RpcExtensionUIRequest discriminated union in types.ts (select/confirm/input/editor variants)
  - AgentEvent union updated — replaces catch-all with RpcExtensionUIRequest
  - RpcCommand.extension_ui_response tightened (value: string, values: string[])
  - pendingUIRequest Signal<RpcExtensionUIRequest | null> exposed from useAgentWS hook
  - PromptWidget component in ChatPanel.tsx — all 4 method variants + cancel
  - ChatInput.blocked prop — textarea disabled while widget is active
  - .prompt-widget CSS family in ChatPanel.css
  - TestProjectTaskAgentWS_ExtensionUIRoundTrip — proves full WS → stdin round-trip in <5s
  - server.go clientReaderGoroutine bug fix — conn.CloseRead() double-reader removed (D077)
requires:
  - slice: S02
    provides: useAgentWS hook + AgentWSHandle interface; ChatPanelInner component; RpcCommand/AgentEvent types
  - slice: S01
    provides: extension_ui_request events forwarded over WS; extension_ui_response accepted from WS client
affects:
  - S04
key_files:
  - web/src/types.ts
  - web/src/hooks/useAgentWS.ts
  - web/src/components/ChatPanel.tsx
  - web/src/components/ChatPanel.css
  - internal/server/server_test.go
  - internal/server/server.go
key_decisions:
  - D075: pendingUIRequest cleared at send() site, not in dispatchEvent() — gsd emits no ack
  - D076: PromptWidget uses useSignal (per-mount local state); D072 useRef pattern is for hook-instance signals only
  - D077: conn.CloseRead() removed from clientReaderGoroutine — conflicts with wsjson.Read() concurrent read
patterns_established:
  - PromptWidget as inline discriminated-union renderer driven by RpcExtensionUIRequest.method
  - Clear-at-send pattern: state cleared immediately when user responds, not waiting for server ack
observability_surfaces:
  - document.querySelector('.prompt-widget') → non-null when widget is active
  - handle.pendingUIRequest.value in browser console → RpcExtensionUIRequest | null
  - DevTools WS frames — filter 'extension_ui_request' / 'extension_ui_response'
drill_down_paths:
  - .gsd/milestones/M004/slices/S03/tasks/T01-SUMMARY.md
  - .gsd/milestones/M004/slices/S03/tasks/T02-SUMMARY.md
duration: ~35m
verification_result: passed
completed_at: 2026-03-16
---

# S03: Interactive Prompt Widgets

**Full extension_ui_request/response round-trip delivered: typed discriminated union, pendingUIRequest signal, PromptWidget (4 variants), ChatInput blocking, round-trip Go test passing in <1s, plus latent double-reader bug fixed in server.go.**

## What Happened

Two tasks, clean execution with one unplanned bug discovery in T02.

**T01** established the type contract. `RpcExtensionUIRequest` was added as a discriminated union on `method` (`select`, `confirm`, `input`, `editor`) to `types.ts`. The catch-all `[key: string]: unknown` variant in `AgentEvent` was replaced with this typed union. `RpcCommand.extension_ui_response` was tightened (`value: string`, `values?: string[]`). In the hook, a fourth `useRef(signal(null))` (D072 pattern) was added as `pendingUIRequestRef`; `dispatchEvent` handles `case 'extension_ui_request'` by setting it; `sendRef.current` clears it immediately before `wsjson.Write` when `cmd.type === 'extension_ui_response'` (D075 — gsd emits no ack, so the clear must happen at the send site). `AgentWSHandle` and the hook return object were updated. Build: green, 0 warnings.

**T02** built the visible widget and proved the round-trip. `PromptWidget` was added to `ChatPanel.tsx` with all 4 method branches; each branch includes a Cancel button that sends `cancelled: true`. `ChatInputProps.blocked` was added and forwarded to `<textarea disabled={isRunning || !!blocked}>`. `PromptWidget` was wired into `ChatPanelInner` between the message list and `ChatInput`. `TestProjectTaskAgentWS_ExtensionUIRoundTrip` was added to `server_test.go` — a fake gsd script emits `extension_ui_request`, reads stdin, emits `agent_end`; the test sends `extension_ui_response` over WS and asserts the round-trip completes within 5s.

The test initially failed with `StatusProtocolError: received header with unexpected rsv bits set`. Root cause: `clientReaderGoroutine` called `conn.CloseRead(context.Background())` then entered a `wsjson.Read` loop on the same connection. `CloseRead` starts an internal goroutine that exclusively owns the read path; when a data frame arrives, that goroutine handles it and closes the connection with a protocol error. This was latent (no prior test sent data to the server). Fix: replaced `ctx := conn.CloseRead(context.Background())` with `ctx := context.Background()`. The `wsjson.Read` loop handles close natively. This is D077 and was a real correctness bug — without the fix, every `extension_ui_response` would silently fail in production.

## Verification

```
npm --prefix web run build
→ ✓ built in 2.28s (0 warnings, exit 0)

go test ./internal/server/... -run TestProjectTaskAgentWS_ExtensionUIRoundTrip -v -timeout 30s
→ --- PASS: TestProjectTaskAgentWS_ExtensionUIRoundTrip (0.01s)

go test ./...
→ all packages ok (exit 0)

npm --prefix web run e2e
→ 16 passed (9.8s)
```

All four gates green.

## Requirements Advanced

- R030 — Interactive Prompt Widgets: full implementation delivered and mechanically proved by round-trip test

## Requirements Validated

- R030 — Interactive Prompt Widgets: `TestProjectTaskAgentWS_ExtensionUIRoundTrip` proves the full round-trip (WS → gsd stdin → gsd reads response) within 5s. TypeScript discriminated union proves type safety at compile time. Widget renders in ChatPanel and blocks ChatInput while active.

## New Requirements Surfaced

- none

## Requirements Invalidated or Re-scoped

- none

## Deviations

**`internal/server/server.go` modified (not in task plan):** `conn.CloseRead()` removed from `clientReaderGoroutine` to fix the D077 double-reader bug exposed by the round-trip test. Correctness fix, not scope creep — the bug would silently drop all `extension_ui_response` messages in production.

## Known Limitations

- PromptWidget has no timeout — if the user walks away with a widget active, gsd blocks on stdin indefinitely. WS disconnect handling (cancelled: true on disconnect) is not yet implemented; the slice plan deferred this to S04 or a future slice.
- `editor` variant in PromptWidget is a `<textarea>` — no syntax highlighting or full-screen expand. Sufficient for the current use case.
- Multi-select (`values`) variant is present in the type but the `select` method branch in PromptWidget renders single-select buttons only. Multi-select UI not built.

## Follow-ups

- WS disconnect → send `cancelled: true` for any pending `extension_ui_request` — prevents gsd from blocking indefinitely on abandoned sessions
- Multi-select variant for `extension_ui_request` method=select (values[] response)
- PromptWidget timeout: auto-cancel after N seconds of inactivity

## Files Created/Modified

- `web/src/types.ts` — Added `RpcExtensionUIRequest` discriminated union; updated `AgentEvent` and `RpcCommand`
- `web/src/hooks/useAgentWS.ts` — Added `pendingUIRequestRef`, `AgentWSHandle.pendingUIRequest`, dispatch case, send-site clear, return value
- `web/src/components/ChatPanel.tsx` — Added `PromptWidget` component; `ChatInputProps.blocked`; wired into `ChatPanelInner`
- `web/src/components/ChatPanel.css` — Appended `.prompt-widget` and variant CSS classes
- `internal/server/server_test.go` — Added `uiRoundTripGSD` constant + `TestProjectTaskAgentWS_ExtensionUIRoundTrip`
- `internal/server/server.go` — Removed `conn.CloseRead()` from `clientReaderGoroutine` (D077 bug fix)
- `.gsd/DECISIONS.md` — Appended D075, D076, D077

## Forward Intelligence

### What the next slice should know
- The `extension_ui_response` clear happens at the **send() site**, not on any incoming event (D075). If S04 adds any new response-type commands that need to clear the widget, the pattern is: check `cmd.type` inside `sendRef.current` and set `pendingUIRequest.value = null` before the `ws.send`.
- `clientReaderGoroutine` now uses `context.Background()` directly — no more `CloseRead`. Any future test that sends data from client to server will work correctly.
- `PromptWidget` uses `useSignal` (D076), not `useRef(signal(...))` (D072). Do not confuse these — D072 is for hook-instance signals that survive re-renders; D076 is for per-mount ephemeral component state.

### What's fragile
- Abandoned widget (user closes tab without responding) — gsd blocks on stdin forever. The connection close does not yet send `cancelled: true`. This needs fixing before production use.
- `uiRoundTripGSD` shell script in the test assumes `/bin/sh` and basic echo/read/cat availability. Fine for Linux CI, might need adjustment elsewhere.

### Authoritative diagnostics
- `handle.pendingUIRequest.value` in browser DevTools console — ground truth for widget state. `null` = idle, object = widget rendered.
- DevTools Network → WS frames — filter `extension_ui_request` / `extension_ui_response` to see the full round-trip.
- `document.querySelector('.prompt-widget')` → non-null when widget is active in DOM.
- Go test failure: `grep -E "FAIL|protocol|timeout|panic"` — the D077 bug manifested as `StatusProtocolError` in test output.

### What assumptions changed
- Original plan assumed `clientReaderGoroutine` was read-only plumbing that needed no changes. In fact it had a latent double-reader bug (`conn.CloseRead` + `wsjson.Read` fighting over the connection) that only became visible when a test actually sent data from client to server. The bug existed since S01 and was harmless until S03.
