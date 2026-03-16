# S03: Interactive Prompt Widgets — Research

**Date:** 2026-03-16
**Scope:** R-M4-004 / R030

## Summary

This is straightforward frontend work layered on top of a backend that already works. The Go server already forwards `extension_ui_request` events verbatim over WS (verified in S01). The frontend hook (`useAgentWS`) already receives them and has a `// extension_ui_request: no-op in this hook (handled by S03)` comment marking the exact insertion point. The `AgentEvent` discriminated union already has the `extension_ui_request` variant typed.

Two things are missing: (1) the hook doesn't expose `pendingUIRequest` — it silently discards these events; (2) there's no UI component to render the four widget types (select, confirm, input, editor). That's the entire scope.

The S02 summary explicitly called this out: "S03 needs `pendingUIRequest` from `useAgentWS` to render interactive widgets — the hook currently handles `extension_ui_request` events but T02 stashes them in a ref (`pendingUIRequest`). S03 should expose and consume this." That ref isn't actually there — the hook's `default:` case just breaks. So S03 adds the signal, plumbs it through, and renders the widget inline in ChatPanel.

## Recommendation

Two tasks:
1. **T01 — Hook + types**: Add `pendingUIRequest: Signal<RpcExtensionUIRequest | null>` to `AgentWSHandle`; handle `extension_ui_request` in `dispatchEvent()` to set it; clear it when `extension_ui_response` is sent. The `RpcExtensionUIRequest` type needs to be added to `types.ts` mirroring the gsd RPC spec.
2. **T02 — Widget component + CSS + Go test**: Build `PromptWidget` component in `ChatPanel.tsx` that renders the four widget types; wire it into `ChatPanelInner` above the input bar; add a Go test for the round-trip.

No new packages. No backend changes needed. Everything gates on `npm run build` (0 warnings) + `go test ./...` + `npm run e2e` (16/16).

## Implementation Landscape

### Key Files

- `web/src/hooks/useAgentWS.ts` — **modify**: add `pendingUIRequest` signal (created via `useRef(signal(null))` pattern, D072); handle `extension_ui_request` in `dispatchEvent()` to set it; return it in `AgentWSHandle`; clear it when `send()` dispatches an `extension_ui_response`
- `web/src/types.ts` — **modify**: add `RpcExtensionUIRequest` type (the four interactive methods: `select`, `confirm`, `input`, `editor`; skip `notify`/`setStatus`/`setWidget`/`setTitle`/`set_editor_text` — these are not interactive UI requests requiring user response); update `AgentEvent` union to use `RpcExtensionUIRequest` for `extension_ui_request` variant
- `web/src/components/ChatPanel.tsx` — **modify**: import and render `<PromptWidget />` inside `ChatPanelInner`, positioned between the message list and the input bar; disable `ChatInput` textarea while `pendingUIRequest.value !== null`; add `PromptWidget` component (in same file or separate)
- `web/src/components/ChatPanel.css` — **modify**: add `.prompt-widget` styles for the four widget variants
- `internal/server/server_test.go` — **modify**: add `TestProjectTaskAgentWS_ExtensionUIRoundTrip` — fake gsd emits `extension_ui_request`, WS client sends `extension_ui_response`, fake gsd reads from stdin and emits `agent_end`; verifies round-trip within 5s

### `RpcExtensionUIRequest` type to add to `types.ts`

```typescript
// RpcExtensionUIRequest — emitted by gsd when it needs user input
export type RpcExtensionUIRequest =
  | { type: 'extension_ui_request'; id: string; method: 'select'; title: string; options: string[]; allowMultiple?: boolean }
  | { type: 'extension_ui_request'; id: string; method: 'confirm'; title: string; message: string }
  | { type: 'extension_ui_request'; id: string; method: 'input'; title: string; placeholder?: string }
  | { type: 'extension_ui_request'; id: string; method: 'editor'; title: string; prefill?: string };
```

Update `AgentEvent` union: replace the current catch-all `extension_ui_request` entry with `RpcExtensionUIRequest`.

### `AgentWSHandle` interface to update

```typescript
export interface AgentWSHandle {
  messages: Signal<ChatMessage[]>;
  pendingDelta: Signal<string>;
  connected: Signal<boolean>;
  pendingUIRequest: Signal<RpcExtensionUIRequest | null>; // NEW
  send: (cmd: RpcCommand) => void;
}
```

### `useAgentWS` changes

In `dispatchEvent()`, add a `case 'extension_ui_request':` that sets `pendingUIRequest.value = evt as RpcExtensionUIRequest`.

In the `send()` wrapper, when `cmd.type === 'extension_ui_response'`, also set `pendingUIRequest.value = null` to clear the widget immediately after the user responds.

The `pendingUIRequestRef` signal is created once via `useRef(signal(null))` — same D072 pattern as all other signals.

### `PromptWidget` component shape

```tsx
interface PromptWidgetProps {
  request: RpcExtensionUIRequest;
  onRespond: (cmd: RpcCommand) => void;
}
```

Four render branches by `request.method`:
- **select**: title + radio buttons (or checkboxes if `allowMultiple`); clicking an option calls `onRespond({ type: 'extension_ui_response', id, value: option })` (single) or `{ values: [...] }` (multi)
- **confirm**: title + message + two buttons "Yes" / "No"; Yes → `{ confirmed: true }`, No → `{ confirmed: false }`
- **input**: title + text input + submit button; submit → `{ value: inputText }`
- **editor**: title + textarea (pre-filled) + submit button; submit → `{ value: textareaContent }`

All four also need a "Cancel" option (small link or button) → `{ cancelled: true }`.

### Go test for round-trip

Fake gsd variant that:
1. Emits `agent_start`
2. Emits `extension_ui_request` (select with two options)
3. Reads one line from stdin (the `extension_ui_response`)
4. Emits `agent_end`
5. `exec sleep 100`

Shell here-doc pattern (following D038 `exec` replacement):
```sh
#!/bin/sh
echo '{"type":"agent_start"}'
echo '{"type":"extension_ui_request","id":"req1","method":"select","title":"Pick one","options":["a","b"]}'
read -r line  # wait for extension_ui_response
echo '{"type":"agent_end","messages":[]}'
exec sleep 100
```

Test: dial WS → receive `agent_start` → receive `extension_ui_request` → send `extension_ui_response` → receive `agent_end` within 5s.

### Build Order

T01 first (types + hook) — it has no UI, gates the TypeScript build, and produces the signal that T02 consumes. T02 second (widget + CSS + Go test). Both are independently buildable but T02 depends on the signal from T01.

### Verification Approach

```
npm run build          # 0 errors, 0 warnings — TypeScript + ESLint gate
go test ./...          # TestProjectTaskAgentWS_ExtensionUIRoundTrip passes
npm run e2e            # 16/16 green — no regression
```

Manual verification: start the app, open a task, trigger a real `extension_ui_request` from gsd (or use browser DevTools to inject a fake WS message) — widget renders, respond, gsd continues.

## Common Pitfalls

- **`send()` side-effect on `extension_ui_response`** — clear `pendingUIRequest.value = null` inside the `send()` wrapper when `cmd.type === 'extension_ui_response'`. If you only clear it in `dispatchEvent()`, there's no incoming event to trigger the clear — gsd just continues silently after receiving the response.
- **TypeScript union narrowing** — `AgentEvent` is a discriminated union; after changing the `extension_ui_request` variant to use `RpcExtensionUIRequest`, TypeScript will require narrowing by `method` to access method-specific fields. The `PromptWidget` component props type as `RpcExtensionUIRequest` and branches on `request.method` — this is the correct narrowing site.
- **ESLint `no-console` gate** — no debug `console.log` in any new code. Zero warnings policy (R023).
- **`allowMultiple` select** — gsd's `select` method has `allowMultiple?: boolean`. When true, use checkboxes + "Submit" button; response is `{ values: string[] }`. When false/absent, radio buttons; response is `{ value: string }`. The `RpcCommand` union already has both `value` and `values` on `extension_ui_response` (check `types.ts` — the current definition has `value?: unknown` which covers both; may need a refinement or just use `unknown`).
- **Widget blocking input** — when `pendingUIRequest.value !== null`, the chat textarea should be disabled (not just visually — the `disabled` prop should be set). This prevents sending a new prompt while gsd is blocked waiting for UI input.

## Constraints

- No new npm packages (D040 policy, established pattern).
- All ESLint warnings are build failures (`--max-warnings 0`).
- `useRef(signal(...))` pattern mandatory for any new signal in the hook (D072) — do NOT create signals outside refs.
- The `send()` function is exposed as a wrapper via `sendRef.current` (D073) — keep this pattern; don't expose the raw WS.
- `AgentEvent` union lives in `types.ts` — update it there, not locally in the hook.
