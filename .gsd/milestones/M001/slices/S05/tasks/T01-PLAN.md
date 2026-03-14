---
estimated_steps: 5
estimated_files: 5
---

# T01: Add SSE broker package and wire into server

**Slice:** S05 — Real-Time SSE
**Milestone:** M001

## Description

Create the `internal/sse` package with a thread-safe fan-out broker, register the SSE streaming route, and insert `broker.Publish()` calls into all 6 task/label mutation handlers. Wire `main.go` to construct and inject the broker. This is the entire Go footprint for S05 — no schema changes, no new dependencies.

The broker uses buffered channels (size 4) to avoid blocking `Publish()` when a slow client can't keep up. The SSE handler asserts `http.Flusher` — ResponseRecorder in tests does NOT implement Flusher, so the SSE integration test must use `httptest.NewServer`, not `httptest.NewRecorder`.

## Steps

1. **Create `internal/sse/broker.go`**
   - Package `sse`
   - `type Event struct { Type string; Payload any }` — JSON-marshaled to `data: <json>\n\n`
   - `type Broker struct { mu sync.RWMutex; subs map[string][]chan Event }`
   - `func NewBroker() *Broker` — initializes subs map
   - `func (b *Broker) Subscribe(projectName string) (<-chan Event, func())` — creates buffered channel (cap 4), appends to subs[projectName]; returned func closes channel and removes it from the slice (hold write lock during both steps)
   - `func (b *Broker) Publish(projectName string, evt Event)` — read-lock, fan-out to all subs[projectName] channels via non-blocking `select { case ch <- evt: default: }` to skip stalled clients

2. **Create `internal/sse/broker_test.go`**
   - `TestBroker_SubscribePublish` — subscribe, publish, read from channel, assert event fields match
   - `TestBroker_Unsubscribe` — subscribe, call unsubscribe func, verify channel is closed and next publish doesn't block/panic
   - `TestBroker_PublishNoSubscribers` — publish to project with no subscribers — must not panic/block
   - `TestBroker_ConcurrentPublish` — multiple goroutines publish concurrently; pass `-race` to catch mutex issues

3. **Update `internal/server/server.go`**
   - Add `import "workspace/internal/sse"` to imports
   - Add `broker *sse.Broker` field to `Server` struct
   - Add `broker *sse.Broker` param to `New(...)` signature; assign in body
   - Register route: `s.mux.HandleFunc("GET /workspace/api/projects/{name}/events", s.handleProjectEvents)`
   - Implement `handleProjectEvents(w http.ResponseWriter, r *http.Request)`:
     - `name := r.PathValue("name")`
     - Assert `flusher, ok := w.(http.Flusher); if !ok { http.Error(w, "streaming unsupported", 500); return }`
     - Set headers: `Content-Type: text/event-stream`, `Cache-Control: no-cache`, `X-Accel-Buffering: no`
     - `ch, unsub := s.broker.Subscribe(name); defer unsub()`
     - Loop: `for { select { case evt, ok := <-ch: if !ok { return }; b, _ := json.Marshal(evt); fmt.Fprintf(w, "data: %s\n\n", b); flusher.Flush(); case <-r.Context().Done(): return } }`
   - In `handleProjectTasks` POST success path: call `s.broker.Publish(name, sse.Event{Type: "task_created", Payload: taskResult})` where `taskResult` is the `taskJSON` struct already assembled for the response
   - In `handleProjectTask` PUT success path: call `s.broker.Publish(name, sse.Event{Type: "task_updated", Payload: taskResult})`
   - In `handleProjectTask` DELETE success path: call `s.broker.Publish(name, sse.Event{Type: "task_deleted", Payload: map[string]any{"id": id}})`
   - In `handleProjectTaskPosition` PATCH success path: call `s.broker.Publish(name, sse.Event{Type: "task_updated", Payload: map[string]any{"id": taskID, "project_id": proj.ID}})` (minimal payload — client calls loadTasks on any task_updated)
   - In `handleProjectLabels` POST success path: call `s.broker.Publish(name, sse.Event{Type: "label_created", Payload: createdLabel})`
   - In `handleProjectLabel` DELETE success path: call `s.broker.Publish(name, sse.Event{Type: "label_deleted", Payload: map[string]any{"id": labelID}})`

4. **Update `main.go`**
   - Add `"workspace/internal/sse"` to imports
   - Construct `broker := sse.NewBroker()` before `server.New()`
   - Pass `broker` as the final argument to `server.New()`

5. **Update `internal/server/server_test.go`**
   - Add `"workspace/internal/sse"` import
   - Update `newTestServerWithDB` helper to pass `sse.NewBroker()` to `server.New()` (fixes compile error from signature change)
   - Add `TestProjectEvents_SSE`:
     - Use `httptest.NewServer(srv)` (not ResponseRecorder — Flusher required)
     - Connect to `/workspace/api/projects/{name}/events` with an HTTP GET in a goroutine, read from the response body
     - Trigger POST task via the same test server
     - Assert a `data:` line containing `task_created` is received within 2s (use a channel + timeout)
     - Call test server `Close()` in defer

## Must-Haves

- [ ] `internal/sse/broker.go` compiles with no imports beyond `sync`
- [ ] `Subscribe` returns an unsubscribe func that safely closes the channel
- [ ] `Publish` is non-blocking (select-default) — slow clients cannot block mutations
- [ ] `handleProjectEvents` asserts `http.Flusher` and returns 500 if not satisfied
- [ ] All 6 mutation handlers call `s.broker.Publish` after successful DB write
- [ ] `main.go` compiles with the new `server.New()` signature
- [ ] `go test ./... -count=1 -race` passes — no data races

## Verification

- `go test ./internal/sse/... -v -count=1 -race` — all broker unit tests pass
- `go test ./internal/server/... -v -count=1 -race` — all server tests pass including `TestProjectEvents_SSE`
- `go test ./... -count=1` — all packages green
- `go build ./...` — exits 0

## Observability Impact

- Signals added: `handleProjectEvents` connection established (implicit — subscriber added to broker map); `Publish` non-blocking — drop is silent (by design for homelab)
- How a future agent inspects this: `curl -N http://localhost:2019/workspace/api/projects/{name}/events` — raw SSE stream; POST any task mutation and watch `data:` lines arrive
- Failure state exposed: if `Flusher` assertion fails → HTTP 500 with "streaming unsupported"; if client disconnects → `r.Context().Done()` fires, `defer unsub()` runs, channel closed and removed from broker map

## Inputs

- `internal/server/server.go` — existing `Server` struct, `New()` signature, all 6 mutation handlers, `taskJSON`/`labelJSON` wire format, `buildTaskJSON()`, `serverSlug()`
- `internal/server/server_test.go` — `newTestServerWithDB` helper to update
- `main.go` — existing `server.New()` call site to update
- S03-SUMMARY.md — confirms `taskJSON` struct is canonical wire format; `buildTaskJSON()` already assembles task response at mutation time

## Expected Output

- `internal/sse/broker.go` — new: complete broker implementation
- `internal/sse/broker_test.go` — new: 4 unit tests, all pass with `-race`
- `internal/server/server.go` — modified: broker field, param, SSE route+handler, 6 Publish calls
- `internal/server/server_test.go` — modified: updated `newTestServerWithDB`, new `TestProjectEvents_SSE`
- `main.go` — modified: broker construction + injection
- `go test ./... -count=1 -race` exits 0
