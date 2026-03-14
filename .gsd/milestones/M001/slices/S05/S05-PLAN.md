# S05: Real-Time SSE

**Goal:** Add SSE infrastructure so two browser tabs on the same project board see each other's card changes within ~1 second, without polling or page reload.
**Demo:** Open two browser tabs on the same project. In tab A, create a card. Within ~1 second, tab B's board shows the new card — no reload, no polling.

## Must-Haves

- `internal/sse` package: `Broker` with buffered-channel subscriber map, `Subscribe(projectName) (<-chan Event, func())`, `Publish(projectName, Event)`, `NewBroker()`
- `GET /workspace/api/projects/{name}/events` SSE stream: sets `text/event-stream` headers, fans out `data: <json>\n\n` with flush, exits cleanly on client disconnect
- `broker.Publish()` called after every successful DB write at all 6 mutation points: POST/PUT/DELETE tasks, PATCH position, POST/DELETE labels
- `server.New()` accepts `*sse.Broker` as a parameter; `main.go` constructs and passes it
- Frontend `onerror` replaced with 2s `setTimeout` reconnect (not permanent close)
- Frontend `onmessage` dispatches `label_created`/`label_deleted` → `loadLabels()`
- `go test ./... -count=1 -race` passes

## Proof Level

- This slice proves: final-assembly
- Real runtime required: yes (two-tab browser UAT)
- Human/UAT required: yes (R010 — "observed by second browser tab")

## Verification

- `go test ./internal/sse/... -v -count=1 -race` — broker unit tests: subscribe/publish/unsubscribe, concurrent publish, slow-client non-blocking
- `go test ./internal/server/... -v -count=1 -race` — server tests pass including SSE endpoint test (must use `httptest.NewServer`, not `ResponseRecorder`)
- `go test ./... -count=1` — all 6+ packages green, no regressions
- `go build ./...` — clean build with embedded HTML
- UAT: two browser tabs on same project; create card in tab A → card appears in tab B within ~1s
- **Failure-path diagnostic:** `curl -N http://localhost:2019/workspace/api/projects/nonexistent/events` — server returns HTTP 200 with SSE stream (project validation is deferred to Publish fan-out; no subscribers receive events); if Flusher assertion fails the endpoint returns HTTP 500 `streaming unsupported`; verify with `curl -s -o /dev/null -w "%{http_code}" http://localhost:2019/workspace/api/projects/nonexistent/events` via non-streaming client returns 200

## Observability / Diagnostics

- Runtime signals: browser DevTools → Network → filter "events" → EventStream tab shows `data:` messages arriving
- Inspection surfaces: `curl -N http://localhost:2019/workspace/api/projects/{name}/events` — raw SSE stream visible in terminal
- Failure visibility: `evtSource.onerror` fires → 2s timer visible in Network tab as reconnect attempt; server-side subscriber leak caught by `-race` in tests

## Integration Closure

- Upstream surfaces consumed: `internal/server/server.go` (all 6 mutation handlers), `main.go`, `web/index.html` SSE stub (lines 851–868)
- New wiring introduced: `sse.Broker` constructed in `main.go`, threaded through `server.New()`, called in every mutation handler after DB write; SSE route registered in `New()`
- What remains before milestone is truly usable end-to-end: nothing — this is the terminal slice

## Tasks

- [x] **T01: Add SSE broker package and wire into server** `est:45m`
  - Why: Core backend infrastructure — broker package, route, and 6 Publish call sites; this is the entire Go footprint for S05
  - Files: `internal/sse/broker.go`, `internal/sse/broker_test.go`, `internal/server/server.go`, `internal/server/server_test.go`, `main.go`
  - Do:
    1. Create `internal/sse/broker.go` — `Event{Type string, Payload any}`, `Broker` struct with `sync.RWMutex` + `map[string][]chan Event`, `NewBroker()`, `Subscribe(projectName string) (<-chan Event, func())` (buffered channel size 4, unsubscribe func closes and removes channel), `Publish(projectName string, evt Event)` (read-lock fan-out, non-blocking send via select-default to skip stalled clients)
    2. Create `internal/sse/broker_test.go` — tests: Subscribe+Publish delivers event, unsubscribe func cleans up channel, Publish to no-subscriber is safe, concurrent Publish doesn't race (use `-race`)
    3. Update `internal/server/server.go`: add `broker *sse.Broker` field to `Server` struct; add `broker *sse.Broker` param to `New()`; register `GET /workspace/api/projects/{name}/events` → `s.handleProjectEvents`; implement `handleProjectEvents` (set `Content-Type: text/event-stream`, `Cache-Control: no-cache`, assert `http.Flusher` — return 500 if not, subscribe, loop: `select { case evt := <-ch: marshal, fprintf data:, flush; case <-r.Context().Done(): return }`); after successful DB write in POST tasks → `task_created`, PUT tasks → `task_updated`, DELETE tasks → `task_deleted`, PATCH position → `task_updated` (minimal `{id, project_id}` payload), POST labels → `label_created`, DELETE labels → `label_deleted` — call `s.broker.Publish(name, sse.Event{...})`; for task mutations, reuse the `taskJSON` struct as payload (buildTaskJSON assembles it at mutation time already)
    4. Update `main.go`: `import "workspace/internal/sse"`, construct `broker := sse.NewBroker()`, pass to `server.New(..., broker)`
    5. Update `internal/server/server_test.go`: pass `sse.NewBroker()` to all `newTestServerWithDB` calls; add `TestProjectEvents_SSE` using `httptest.NewServer` (not `ResponseRecorder`) — subscribe to events, trigger a POST task, assert `data:` line arrives on the stream within 2s
  - Verify: `go test ./internal/sse/... -v -count=1 -race` + `go test ./internal/server/... -v -count=1 -race` + `go test ./... -count=1`
  - Done when: all tests pass with `-race`, `go build ./...` exits 0

- [x] **T02: Fix frontend SSE reconnect and validate two-tab live updates** `est:20m`
  - Why: The `onerror` stub permanently kills the EventSource (D021); S05 must replace it with a reconnect so the live-update contract holds after a server restart; label events are missing from dispatch; binary rebuild required before browser can see changes
  - Files: `web/index.html`
  - Do:
    1. Replace the `onerror` block (lines ~863–866) with: `evtSource.onerror = () => { evtSource.close(); evtSource = null; setTimeout(() => connectSSE(projectName), 2000); };`
    2. Add `label_created` and `label_deleted` to the `onmessage` dispatch block: both call `loadLabels()`
    3. `go build ./...` — required to re-embed the HTML; verify exit 0
    4. Start server, open two browser tabs on the same project; in tab A create a card; verify tab B shows it within ~1s; repeat with label create and label delete
  - Verify: `go build ./...` exits 0; two-tab UAT passes (card created in tab A visible in tab B within ~1s)
  - Done when: two-tab SSE live update observed; `go test ./...` still green after HTML change

## Files Likely Touched

- `internal/sse/broker.go` (new)
- `internal/sse/broker_test.go` (new)
- `internal/server/server.go`
- `internal/server/server_test.go`
- `main.go`
- `web/index.html`
