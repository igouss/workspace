# S05: Real-Time SSE — UAT

**Milestone:** M001
**Written:** 2026-03-14

## UAT Type

- UAT mode: live-runtime + human-experience
- Why this mode is sufficient: SSE fan-out requires a real running server with real HTTP connections; `TestProjectEvents_SSE` covers the Go path; two-tab (or dual-curl) runtime test covers the actual fan-out observable by users.

## Preconditions

1. Server built and running: `go build ./... && ./workspace-manager` (or `systemctl --user start workspace-manager`)
2. A git repo exists in `~/IdeaProjects/` so the projects list is non-empty (e.g. `workspace` itself)
3. At least one browser tab (or `curl`) can reach `http://localhost:7690/workspace`
4. For dual-curl fan-out test: two terminals available

## Smoke Test

```
curl -s -o /dev/null -w "%{http_code}" http://localhost:7690/workspace/api/projects/workspace/events
```
**Expected:** `200` — confirms the SSE endpoint is reachable and returns a streaming 200 (not 404 or 500).

## Test Cases

### 1. SSE Endpoint Returns Correct Headers

```bash
curl -I http://localhost:7690/workspace/api/projects/workspace/events
```

1. Run the command above.
2. **Expected:** Response headers include `Content-Type: text/event-stream` and `Cache-Control: no-cache`. HTTP status 200.

---

### 2. Task Creation Delivers SSE Event

```bash
# Terminal 1 — open SSE stream
curl -N http://localhost:7690/workspace/api/projects/workspace/events

# Terminal 2 — create a task (wait ~1s for subscription to establish)
curl -s -X POST http://localhost:7690/workspace/api/projects/workspace/tasks \
  -H "Content-Type: application/json" \
  -H "Tailscale-User-Login: dev@local" \
  -d '{"title":"SSE smoke test","status":"planning"}'
```

1. Start the SSE stream in Terminal 1.
2. Wait 1 second.
3. POST the task from Terminal 2.
4. **Expected:** Within ~1 second, Terminal 1 prints a line starting with `data:` containing `"type":"task_created"` and the task title `"SSE smoke test"`.

---

### 3. Task Update Delivers SSE Event

Using the task ID returned from Test 2:

```bash
curl -s -X PUT http://localhost:7690/workspace/api/projects/workspace/tasks/{id} \
  -H "Content-Type: application/json" \
  -H "Tailscale-User-Login: dev@local" \
  -d '{"title":"SSE updated","status":"in_progress"}'
```

1. Keep SSE stream open from Test 2.
2. PUT the task update.
3. **Expected:** SSE stream receives a `data:` line with `"type":"task_updated"`.

---

### 4. Task Deletion Delivers SSE Event

```bash
curl -s -X DELETE http://localhost:7690/workspace/api/projects/workspace/tasks/{id} \
  -H "Tailscale-User-Login: dev@local"
```

1. Keep SSE stream open.
2. DELETE the task.
3. **Expected:** SSE stream receives a `data:` line with `"type":"task_deleted"`.

---

### 5. Label Create/Delete Delivers SSE Events

```bash
# Create label
curl -s -X POST http://localhost:7690/workspace/api/projects/workspace/labels \
  -H "Content-Type: application/json" \
  -H "Tailscale-User-Login: dev@local" \
  -d '{"name":"sse-test-label","color":"#ff0000"}'

# Delete label (use returned ID)
curl -s -X DELETE http://localhost:7690/workspace/api/projects/workspace/labels/{label_id} \
  -H "Tailscale-User-Login: dev@local"
```

1. Keep SSE stream open.
2. POST the label.
3. **Expected:** SSE stream receives `data:` with `"type":"label_created"`.
4. DELETE the label.
5. **Expected:** SSE stream receives `data:` with `"type":"label_deleted"`.

---

### 6. Two-Subscriber Fan-Out (Core R010 Proof)

```bash
# Terminal 1
curl -N http://localhost:7690/workspace/api/projects/workspace/events &
# Terminal 2
curl -N http://localhost:7690/workspace/api/projects/workspace/events &

# Wait 1s for both to subscribe, then fire a mutation
sleep 1
curl -s -X POST http://localhost:7690/workspace/api/projects/workspace/tasks \
  -H "Content-Type: application/json" \
  -H "Tailscale-User-Login: dev@local" \
  -d '{"title":"fan-out test","status":"planning"}'
```

1. Open two simultaneous SSE streams in background.
2. Wait 1 second.
3. POST one task.
4. **Expected:** BOTH streams print the same `data:` line with `"type":"task_created"` within ~1 second.

---

### 7. Browser Two-Tab Live Update (Human Experience Test)

1. Open `http://localhost:7690/workspace` in Tab A. Select the `workspace` project.
2. Open `http://localhost:7690/workspace` in Tab B. Select the same project.
3. In Tab B, open DevTools → Network → filter "events". Verify an `events` request is listed with status `pending` (streaming).
4. In Tab A, use the quick-create form to create a card titled "Live update test".
5. **Expected:** Within ~1 second, Tab B's board shows the new card without any reload.
6. In Tab A, open the card modal, change the title to "Updated live", click Save.
7. **Expected:** Within ~1 second, Tab B's board card reflects the updated title.
8. In Tab A, delete the card.
9. **Expected:** Within ~1 second, the card disappears from Tab B's board.

---

### 8. Position Reorder Delivers SSE Event

1. Create two tasks in `planning` column.
2. Keep SSE stream open in a terminal.
3. Drag-reorder a card in the browser (or PATCH /tasks/{id}/position directly).
4. **Expected:** SSE stream receives `data:` with `"type":"task_updated"`.

---

### 9. Non-Existent Project SSE Endpoint

```bash
curl -s -o /dev/null -w "%{http_code}" http://localhost:7690/workspace/api/projects/doesnotexist/events
```

1. Run the command.
2. **Expected:** HTTP `200` — the endpoint accepts the connection even for an unknown project name. No events will be delivered (no subscribers publish to this project name), but the connection is valid. The server does not 404 on project validation at subscribe time.

---

### 10. SSE Reconnect After Server Restart

1. Open `http://localhost:7690/workspace` in a browser. Select a project.
2. Open DevTools → Network → filter "events". Confirm stream is open.
3. Restart the server: `systemctl --user restart workspace-manager` (or kill and restart manually).
4. Watch DevTools Network tab.
5. **Expected:** ~2 seconds after the disconnect, the browser makes a new `events` request. The stream reconnects. Subsequent mutations appear in the stream.
6. Create a card in the same tab.
7. **Expected:** The card appears on the board (confirming reconnect is live, not just a request).

---

## Edge Cases

### Flusher Not Supported (non-streaming proxy)

If the server is behind a reverse proxy that buffers responses and does not implement `http.Flusher`:

1. The `handleProjectEvents` handler asserts `http.Flusher`.
2. **Expected:** HTTP `500` with body `streaming unsupported`.
3. Note: Caddy passes through SSE correctly; this scenario is a proxy misconfiguration diagnostic.

---

### Multiple Project Isolation

```bash
# Subscribe to project A
curl -N http://localhost:7690/workspace/api/projects/workspace/events &

# Mutate project B (if a second project exists)
curl -s -X POST http://localhost:7690/workspace/api/projects/other-project/tasks \
  -H "Content-Type: application/json" \
  -H "Tailscale-User-Login: dev@local" \
  -d '{"title":"wrong project","status":"planning"}'
```

1. Subscribe to `workspace` project's SSE stream.
2. Mutate a different project.
3. **Expected:** No event arrives on the `workspace` stream. Project SSE is isolated by project name key in the broker.

---

### Slow/Stalled Client Non-Blocking

1. Connect an SSE stream but don't drain it (or use a slow consumer).
2. Fire > 4 rapid mutations.
3. **Expected:** The server does not block or deadlock. Mutations return immediately. Events beyond the channel buffer cap (4) are silently dropped for the stalled client only; other subscribers are unaffected.

---

## Failure Signals

- SSE stream returns HTTP `500` with `streaming unsupported` → Flusher assertion failed; check proxy buffering
- No `data:` lines appear after mutation → `broker.Publish()` not being called in that mutation handler; check server.go at the handler
- Both tabs see the same event twice → duplicate Publish calls in a handler
- Browser reconnects every 2s with no data → onerror fires immediately; check if the /events route is reachable and returns 200 (not 404)
- Fan-out delivers to only one of two subscribers → mutex issue or subscriber list corruption; run `go test ./internal/sse/... -race` to surface
- `go test ./internal/server/... -race` fails `TestProjectEvents_SSE` → likely using ResponseRecorder instead of httptest.NewServer; or Subscribe/Publish timing issue in test

## Requirements Proved By This UAT

- **R010** — Real-Time Board Updates: two-tab (or dual-curl) fan-out confirms all users viewing the same project board see changes within ~1 second without a page reload. Test Cases 6 and 7 are the primary proof; Cases 2–5 and 8 prove individual mutation coverage.

## Not Proven By This UAT

- Behaviour under high load (> hundreds of concurrent subscribers) — not a homelab concern but untested
- SSE delivery over a lossy or high-latency network (Tailscale WireGuard handles this in practice)
- Cross-project board isolation with more than 2 projects simultaneously — edge case "Multiple Project Isolation" tests 2-project isolation only
- Playwright-based automated two-tab browser test — blocked by Playwright's ERR_ABORTED on no-initial-data EventSource (see T02 deviation)

## Notes for Tester

- The server port is `7690` in direct mode; behind Caddy it's accessed via `/workspace` path prefix. Adjust URLs accordingly.
- `dev@local` is the fallback identity header for local testing (no real Tailscale required).
- The 50ms sleep between subscribing and mutating in automated tests is required for the subscription to register before the Publish fires. In the browser this is not an issue — `connectSSE` is called on project load, well before any user mutation.
- Playwright cannot be used for SSE streaming tests — this is a known limitation (T02 deviation). The curl dual-stream approach is the functional equivalent for automated validation.
- If the `workspace` project doesn't appear in the projects list, ensure `~/IdeaProjects/workspace/.git` exists.
