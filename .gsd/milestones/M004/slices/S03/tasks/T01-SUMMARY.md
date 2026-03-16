---
id: T01
parent: S03
milestone: M004
provides:
  - RpcExtensionUIRequest discriminated union exported from types.ts
  - AgentEvent updated to use RpcExtensionUIRequest (no more [key: string]: unknown catch-all)
  - RpcCommand.extension_ui_response tightened (value: string, values: string[])
  - pendingUIRequest Signal<RpcExtensionUIRequest | null> in AgentWSHandle + returned from useAgentWS
  - extension_ui_request events set pendingUIRequest.value; extension_ui_response send clears it
key_files:
  - web/src/types.ts
  - web/src/hooks/useAgentWS.ts
key_decisions:
  - D075: clear site is send(), not dispatchEvent() — gsd sends no ack event after receiving the response
patterns_established:
  - D072 useRef(signal(null)) pattern extended with fourth signal (pendingUIRequestRef)
  - D073 sendRef shape preserved; extension_ui_response clear added before ws.send()
observability_surfaces:
  - pendingUIRequest.value readable from AgentWSHandle in browser console — null=idle, object=widget active
  - TypeScript narrows on method field; wrong field access is compile error
  - npm --prefix web run build exits 0 with 0 warnings
duration: ~15m
verification_result: passed
completed_at: 2026-03-16
blocker_discovered: false
---

# T01: Add RpcExtensionUIRequest type + pendingUIRequest signal to hook

**Added typed `RpcExtensionUIRequest` discriminated union, wired it into `AgentEvent`/`RpcCommand`, and exposed `pendingUIRequest: Signal<RpcExtensionUIRequest | null>` from `useAgentWS` — build clean, all Go tests green.**

## What Happened

Straightforward type and hook wiring:

1. **`web/src/types.ts`** — Added `RpcExtensionUIRequest` as a 4-variant discriminated union on `method` (`select`, `confirm`, `input`, `editor`). Replaced the catch-all `[key: string]: unknown` variant in `AgentEvent` with `| RpcExtensionUIRequest`. Tightened `extension_ui_response` in `RpcCommand`: `value` changed from `unknown` to `string`; `values?: string[]` added for multi-select.

2. **`web/src/hooks/useAgentWS.ts`** — Added `RpcExtensionUIRequest` to the import. Added `pendingUIRequestRef` following the D072 `useRef(signal(null))` pattern (4th stable signal ref). Added `case 'extension_ui_request'` in `dispatchEvent` to set the signal. Added `extension_ui_response` clear before `ws.send()` in `sendRef.current` (D075 — gsd sends no ack event, clear must happen at send site). Updated `AgentWSHandle` interface and hook return object.

3. Pre-flight fixes: Added `## Observability Impact` section to T01-PLAN.md and failure-path diagnostics block to S03-PLAN.md Verification section (both flagged by the unit pre-flight check).

## Verification

```
npm --prefix web run build
→ ✓ built in 2.20s  (0 warnings, exit 0)

go test ./...
→ all packages ok / cached (exit 0)
```

TypeScript switch exhaustiveness confirmed: `case 'extension_ui_request'` compiles without error because `RpcExtensionUIRequest` covers all four `method` variants and `type: 'extension_ui_request'` is now a known case in the union.

## Diagnostics

- `handle.pendingUIRequest.value` in browser DevTools console → `null` or `RpcExtensionUIRequest` object
- DevTools WS frame panel → filter `extension_ui_request` / `extension_ui_response` to confirm round-trip
- `npm --prefix web run build 2>&1 | grep -E "error TS|warning"` → empty output = type plumbing clean
- `go test ./internal/server/... -run TestProjectTaskAgentWS_ExtensionUIRoundTrip -v` (not yet added — T02 task)

## Deviations

None.

## Known Issues

None.

## Files Created/Modified

- `web/src/types.ts` — Added `RpcExtensionUIRequest` type; updated `AgentEvent` and `RpcCommand`
- `web/src/hooks/useAgentWS.ts` — Added `pendingUIRequestRef`, `AgentWSHandle.pendingUIRequest`, dispatch case, send clear, return value
- `.gsd/milestones/M004/slices/S03/S03-PLAN.md` — Added failure-path diagnostics block to Verification section (pre-flight fix)
- `.gsd/milestones/M004/slices/S03/tasks/T01-PLAN.md` — Added `## Observability Impact` section (pre-flight fix)
