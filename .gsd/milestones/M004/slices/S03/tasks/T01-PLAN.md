---
estimated_steps: 5
estimated_files: 2
---

# T01: Add RpcExtensionUIRequest type + pendingUIRequest signal to hook

**Slice:** S03 — Interactive Prompt Widgets
**Milestone:** M004

## Description

The `useAgentWS` hook currently has a `default: break` for `extension_ui_request` events — it silently discards them. This task adds the typed discriminated union for `RpcExtensionUIRequest`, wires it into `AgentEvent`, exposes it from the hook as `pendingUIRequest: Signal<RpcExtensionUIRequest | null>`, and clears it when the user sends an `extension_ui_response`. No UI — just types and hook logic. T02 consumes this signal.

## Steps

1. **`web/src/types.ts` — add `RpcExtensionUIRequest` and update `AgentEvent` + `RpcCommand`:**
   - Add the discriminated union (place it before `AgentEvent`):
     ```typescript
     export type RpcExtensionUIRequest =
       | { type: 'extension_ui_request'; id: string; method: 'select'; title: string; options: string[]; allowMultiple?: boolean }
       | { type: 'extension_ui_request'; id: string; method: 'confirm'; title: string; message: string }
       | { type: 'extension_ui_request'; id: string; method: 'input'; title: string; placeholder?: string }
       | { type: 'extension_ui_request'; id: string; method: 'editor'; title: string; prefill?: string };
     ```
   - In `AgentEvent`, replace the catch-all `extension_ui_request` variant (`| { type: 'extension_ui_request'; id: string; method: ...; [key: string]: unknown }`) with just `| RpcExtensionUIRequest`.
   - In `RpcCommand`, update the `extension_ui_response` variant to add `values?: string[]` (multi-select needs it): `| { type: 'extension_ui_response'; id: string; value?: string; values?: string[]; confirmed?: boolean; cancelled?: boolean }`. Note: `value` changes from `unknown` to `string` to enable proper narrowing in PromptWidget.

2. **`web/src/hooks/useAgentWS.ts` — add `pendingUIRequest` signal:**
   - Add import: `import type { ChatMessage, AgentEvent, RpcCommand, RpcExtensionUIRequest } from '../types';`
   - Add a fourth stable signal ref using `useRef(signal(null))` pattern (D072):
     ```typescript
     const pendingUIRequestRef = useRef<Signal<RpcExtensionUIRequest | null> | null>(null);
     if (pendingUIRequestRef.current === null) pendingUIRequestRef.current = signal<RpcExtensionUIRequest | null>(null);
     const pendingUIRequest = pendingUIRequestRef.current;
     ```
   - In `dispatchEvent`, replace the `default: break` with:
     ```typescript
     case 'extension_ui_request':
       pendingUIRequest.value = evt;
       break;
     default:
       break;
     ```
   - In `sendRef.current = (cmd) => {...}`, add before `ws.send(...)`:
     ```typescript
     if (cmd.type === 'extension_ui_response') {
       pendingUIRequest.value = null;
     }
     ```
   - Update `AgentWSHandle` interface: add `pendingUIRequest: Signal<RpcExtensionUIRequest | null>;`
   - Update the return value at the bottom of `useAgentWS` to include `pendingUIRequest`.

3. **Verify TypeScript compiles cleanly:**
   ```bash
   npm --prefix web run build
   ```
   Must exit 0, zero warnings.

## Must-Haves

- [ ] `RpcExtensionUIRequest` exported from `types.ts` as a discriminated union on `method`
- [ ] `AgentEvent` no longer uses the `[key: string]: unknown` catch-all for `extension_ui_request`
- [ ] `extension_ui_response` in `RpcCommand` has `value?: string` (not `unknown`) and `values?: string[]`
- [ ] `pendingUIRequestRef` created once via `useRef(signal(null))` — not outside a ref
- [ ] `extension_ui_request` event sets `pendingUIRequest.value = evt`
- [ ] Sending `extension_ui_response` clears `pendingUIRequest.value = null`
- [ ] `AgentWSHandle` interface includes `pendingUIRequest: Signal<RpcExtensionUIRequest | null>`
- [ ] Hook returns `pendingUIRequest` in its return object
- [ ] `npm run build` exits 0 with 0 warnings

## Observability Impact

- **`pendingUIRequest.value`** — readable from the browser console on the `AgentWSHandle` instance. Returns `null` when idle, a full `RpcExtensionUIRequest` object when a widget is active.
- **Signal clear is synchronous at send site** — after `sendRef.current` fires `extension_ui_response`, `pendingUIRequest.value` is immediately `null` before the WS frame is queued. No async gap to debug.
- **TypeScript narrows on `method` field** — calling code that matches `if (req.method === 'select')` gets the exact variant type; wrong field access is a compile error, not a runtime surprise.
- **Failure state**: if a WS `extension_ui_request` frame arrives but `pendingUIRequest.value` never updates, the `dispatchEvent` case is unreachable — likely because the JSON `type` field doesn't match `'extension_ui_request'` exactly. Confirm via DevTools WS frame inspector.
- **Diagnostic command**: `npm --prefix web run build 2>&1 | grep -E "error TS|warning"` — zero output means the type plumbing is clean.

## Verification

```bash
npm --prefix web run build
# Expected: exit 0, "✓ built in Xms", zero warnings output
```

## Inputs

- `web/src/types.ts` — existing `AgentEvent`, `RpcCommand` types to update
- `web/src/hooks/useAgentWS.ts` — existing hook with `default: break` placeholder and D072 signal pattern to follow
- D072 (useRef signal pattern): `useRef<Signal<T> | null>(null)` + null-guard assignment
- D073 (sendRef pattern): keep the `sendRef.current = (cmd) => {...}` shape; add the `extension_ui_response` clear inside it

## Expected Output

- `web/src/types.ts` — `RpcExtensionUIRequest` exported; `AgentEvent` uses it; `RpcCommand.extension_ui_response` tightened
- `web/src/hooks/useAgentWS.ts` — `pendingUIRequestRef` present; `AgentWSHandle` includes `pendingUIRequest`; hook returns it; dispatchEvent handles `extension_ui_request`; send clears it on response
