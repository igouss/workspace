---
estimated_steps: 4
estimated_files: 1
---

# T02: Fix frontend SSE reconnect and validate two-tab live updates

**Slice:** S05 — Real-Time SSE
**Milestone:** M001

## Description

The frontend `onerror` stub permanently kills the EventSource on any error (D021). With the `/events` route now live (T01), the stub must be replaced with a 2-second reconnect so a server restart doesn't strand clients. Label events are also missing from the `onmessage` dispatch. After patching `web/index.html`, rebuild the binary (go:embed requires it), then perform the two-tab UAT that proves R010.

This task is explicitly the UAT gate for the milestone — it closes the "~1 second live update" requirement observed by a human in a second browser tab.

## Steps

1. **Replace `onerror` stub in `web/index.html`** (lines ~863–866):
   ```js
   evtSource.onerror = () => {
     evtSource.close();
     evtSource = null;
     setTimeout(() => connectSSE(projectName), 2000);
   };
   ```
   Note: `projectName` is in scope because it's the parameter to `connectSSE(projectName)` — the closure captures it correctly.

2. **Add label events to `onmessage` dispatch** (in the `if/else` block handling `evt.type`):
   ```js
   } else if (evt.type === 'label_created' || evt.type === 'label_deleted') {
     loadLabels();
   }
   ```

3. **Rebuild binary**: `go build ./...` — required to re-embed the updated `web/index.html`; verify exit 0. Then restart the server.

4. **Two-tab UAT**:
   - Open two browser tabs on `http://localhost:2019/workspace?project=workspace`
   - In tab A: create a new task card
   - Observe: within ~1 second, tab B's board shows the new card (no reload needed)
   - In tab A: delete the card
   - Observe: card disappears from tab B within ~1s
   - In tab A: create a label
   - Observe: tab B's label list in modal includes the new label within ~1s
   - Verify `go test ./... -count=1` still passes (no regressions from HTML change)

## Must-Haves

- [ ] `onerror` no longer permanently nulls `evtSource` — it schedules a 2s reconnect
- [ ] `label_created` and `label_deleted` event types call `loadLabels()` in `onmessage`
- [ ] `go build ./...` exits 0 with updated HTML embedded
- [ ] Two-tab UAT: card create/delete in tab A visible in tab B within ~1s
- [ ] `go test ./... -count=1` still passes

## Verification

- `node --check web/index.html` — JS syntax valid (if node available)
- `go build ./...` exits 0
- Two-tab browser UAT: create card in tab A → appears in tab B within ~1s
- `go test ./... -count=1` — all packages green

## Inputs

- `web/index.html` — existing `connectSSE()` function (lines ~851–868) with stub to replace
- T01 output: `/events` route is live; `broker.Publish()` fires on all 6 mutation points
- S04-SUMMARY.md Forward Intelligence: SSE EventSource stub is pre-wired, `state.tasks`/`state.labels` accessible in console for verification

## Expected Output

- `web/index.html` — modified: `onerror` reconnect logic, `label_created`/`label_deleted` dispatch
- R010 (Real-Time Board Updates) — validated: two-tab SSE live update observed by human
- M001 milestone — all 5 slices complete; all 10 requirements validated

## Observability Impact

- **Browser DevTools → Network → filter "events"**: After this task, the EventStream tab shows continuous `data:` frames on mutation; on server restart, a reconnect attempt appears ~2s after the disconnect (gap in stream, then new connection).
- **Browser Console**: `evtSource` is never permanently null after an error — the closure retains the live `EventSource` object. Before this task it would be `null` after any connection drop.
- **Failure visibility**: If reconnect loops without ever connecting (server down), DevTools shows repeated EventSource requests every 2s — expected and observable. Once server comes back up the stream resumes.
- **Label event coverage**: Before this task, `label_created`/`label_deleted` events are silently dropped (`onmessage` no-ops them). After this task, a label mutation in tab A triggers `loadLabels()` in tab B — visible as a fresh network request to `/workspace/api/projects/{name}/labels` in DevTools.
