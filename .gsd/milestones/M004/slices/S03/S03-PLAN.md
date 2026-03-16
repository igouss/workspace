---
estimated_steps: 12
estimated_files: 6
---

# S03: Interactive Prompt Widgets

**Slice:** S03 — Interactive Prompt Widgets
**Milestone:** M004

## Goal

When gsd issues an `extension_ui_request` (select, confirm, input, editor), a widget renders inline in the chat panel above the input bar. User clicks an option or submits text; the `extension_ui_response` travels back over WS to gsd stdin; the widget disappears and the conversation continues.

## Demo

Open a task in the chat panel. A fake gsd emits `{"type":"extension_ui_request","id":"req1","method":"select","title":"Pick one","options":["a","b"]}`. A select widget renders between the message list and the input bar. The textarea is disabled. User clicks "a". The widget disappears and the WS sends `{"type":"extension_ui_response","id":"req1","value":"a"}`. gsd receives the response and emits `agent_end`.

## Must-Haves

- [ ] `RpcExtensionUIRequest` type added to `types.ts` (4 method variants; replaces catch-all in `AgentEvent`)
- [ ] `pendingUIRequest: Signal<RpcExtensionUIRequest | null>` returned from `useAgentWS`
- [ ] `extension_ui_request` events set the signal; `extension_ui_response` sends clear it
- [ ] `PromptWidget` renders all 4 methods (select, confirm, input, editor) with cancel
- [ ] `ChatInput` textarea disabled while `pendingUIRequest.value !== null`
- [ ] `TestProjectTaskAgentWS_ExtensionUIRoundTrip` Go test passes (round-trip within 5s)
- [ ] `npm run build` exits 0 with zero warnings (R023)
- [ ] `go test ./...` all green
- [ ] `npm run e2e` 16/16 green (no regression)

## Proof Level

- This slice proves: contract + integration
- Real runtime required: yes (Go test exercises real WS + stdin pipe; TypeScript build proves type safety)
- Human/UAT required: no (Go test covers the round-trip mechanically)

## Verification

```bash
# TypeScript + ESLint gate
npm --prefix web run build           # must exit 0, 0 warnings

# Go unit test — round-trip proof
go test ./internal/server/... -run TestProjectTaskAgentWS_ExtensionUIRoundTrip -v -timeout 30s

# Full Go suite — no regression
go test ./...

# E2E — no Playwright regression
npm --prefix web run e2e             # 16/16 green
```

### Failure-Path Diagnostics

```bash
# Inspect pending widget state at runtime — open browser DevTools console:
#   import { useAgentWS } from '/src/hooks/useAgentWS';
#   (hook instance) → handle.pendingUIRequest.value
# Returns null (idle) or RpcExtensionUIRequest object (widget active).

# Confirm extension_ui_request is being set / cleared:
# Network > WS panel in DevTools — filter frames for "extension_ui_request" and "extension_ui_response"
# If pendingUIRequest never clears after send: check sendRef path — cmd.type must equal 'extension_ui_response'

# Go test failure diagnosis — print received stdin line:
go test ./internal/server/... -run TestProjectTaskAgentWS_ExtensionUIRoundTrip -v -timeout 30s 2>&1 | grep -E "FAIL|received|timeout|panic"

# TypeScript type errors (e.g. value narrowing broken):
npm --prefix web run build 2>&1 | grep -E "error TS|warning"
```

## Observability / Diagnostics

- `pendingUIRequest.value` in browser console → `RpcExtensionUIRequest | null` — definitive widget state
- Network → WS frames in DevTools → shows `extension_ui_request` incoming and `extension_ui_response` outgoing
- `connected.value` stays `true` while widget is active — WS is not closed during the round-trip
- Go test: prints received stdin line so failure shows what (if anything) gsd read

## Integration Closure

- Upstream surfaces consumed: `useAgentWS` hook (S02), `ChatPanelInner` component (S02), `AgentEvent` / `RpcCommand` types (S02/T01)
- New wiring introduced: `PromptWidget` positioned inside `ChatPanelInner` between `.chat-messages` and `ChatInput`; `pendingUIRequest` signal threaded from hook → `ChatPanelInner` → widget + textarea `disabled` prop
- What remains before milestone is truly usable end-to-end: S04 (image paste, subtask instructions, drag-resize)

## Tasks

- [x] **T01: Add RpcExtensionUIRequest type + pendingUIRequest signal to hook** `est:30m`
  - Why: Establishes the typed contract for `extension_ui_request` events and exposes `pendingUIRequest` signal that T02's widget component consumes. Without this, T02 has no typed signal to read.
  - Files: `web/src/types.ts`, `web/src/hooks/useAgentWS.ts`
  - Do: Add `RpcExtensionUIRequest` discriminated union to `types.ts`; update `AgentEvent` to use it; add `values?: unknown` to `extension_ui_response` in `RpcCommand`; update `AgentWSHandle` interface; add `pendingUIRequestRef` via `useRef(signal(null))` in hook; handle `extension_ui_request` in `dispatchEvent`; clear on `extension_ui_response` in `send`; return the signal
  - Verify: `npm --prefix web run build` exits 0 with 0 warnings
  - Done when: Build is green; `useAgentWS` return type includes `pendingUIRequest: Signal<RpcExtensionUIRequest | null>`

- [ ] **T02: Build PromptWidget component, CSS, and Go round-trip test** `est:45m`
  - Why: Closes R030 end-to-end — the visible widget renders and responds; the Go test proves the stdin round-trip within 5s. Both halves of the requirement: frontend rendering and backend wiring.
  - Files: `web/src/components/ChatPanel.tsx`, `web/src/components/ChatPanel.css`, `internal/server/server_test.go`
  - Do: Add `PromptWidget` component to `ChatPanel.tsx` (4 render branches, cancel button); wire into `ChatPanelInner` between message list and input; disable `ChatInput` textarea when `pendingUIRequest.value !== null`; add `.prompt-widget` CSS; add `TestProjectTaskAgentWS_ExtensionUIRoundTrip` Go test with a fake gsd script that emits `extension_ui_request`, reads stdin, emits `agent_end`
  - Verify: `npm --prefix web run build` exits 0; `go test ./internal/server/... -run TestProjectTaskAgentWS_ExtensionUIRoundTrip -v` passes; `npm --prefix web run e2e` 16/16 green
  - Done when: All three verification commands exit 0

## Files Likely Touched

- `web/src/types.ts`
- `web/src/hooks/useAgentWS.ts`
- `web/src/components/ChatPanel.tsx`
- `web/src/components/ChatPanel.css`
- `internal/server/server_test.go`
