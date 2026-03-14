---
id: T01
parent: S05
milestone: M001
provides:
  - internal/sse package: thread-safe fan-out broker with buffered channels
  - GET /workspace/api/projects/{name}/events SSE streaming endpoint
  - broker.Publish calls wired into all 6 mutation handlers (tasks + labels)
  - server.New() updated signature accepting *sse.Broker
key_files:
  - internal/sse/broker.go
  - internal/sse/broker_test.go
  - internal/server/server.go
  - internal/server/server_test.go
  - main.go
key_decisions:
  - D013: SSE integration tests must use httptest.NewServer (ResponseRecorder does not implement http.Flusher)
patterns_established:
  - Broker.Publish is non-blocking via select-default; mutations never block on SSE delivery
  - Unsubscribe func closes channel and removes from map under write lock; handler loop exits on closed channel
observability_surfaces:
  - curl -N http://localhost:2019/workspace/api/projects/{name}/events — raw SSE stream
  - HTTP 500 "streaming unsupported" if Flusher assertion fails
  - Subscriber cleanup verified by -race in go test
duration: ~30m
verification_result: passed
completed_at: 2026-03-14
blocker_discovered: false
---

# T01: Add SSE broker package and wire into server

**Created `internal/sse` package with thread-safe fan-out broker, registered SSE route, and inserted `broker.Publish()` into all 6 mutation handlers.**

## What Happened

1. Created `internal/sse/broker.go`: `Event{Type, Payload}`, `Broker` with `sync.RWMutex` + `map[string][]chan Event`, `NewBroker()`, `Subscribe(projectName)` (buffered cap-4 channel, unsubscribe func closes + removes), `Publish(projectName, evt)` (read-lock fan-out, non-blocking select-default).

2. Created `internal/sse/broker_test.go`: 4 tests — `TestBroker_SubscribePublish`, `TestBroker_Unsubscribe`, `TestBroker_PublishNoSubscribers`, `TestBroker_ConcurrentPublish` — all pass with `-race`.

3. Updated `internal/server/server.go`:
   - Added `broker *sse.Broker` field and param to `New()`
   - Registered `GET /workspace/api/projects/{name}/events` → `handleProjectEvents`
   - Implemented `handleProjectEvents`: asserts `http.Flusher` (HTTP 500 if missing), sets SSE headers, subscribes, loops over channel + context.Done
   - Added `Publish` calls after successful DB write: `task_created` (POST), `task_updated` (PUT + PATCH position), `task_deleted` (DELETE task), `label_created` (POST), `label_deleted` (DELETE label)

4. Updated `main.go`: imports `workspace-manager/internal/sse`, constructs `broker := sse.NewBroker()`, passes to `server.New()`.

5. Updated `internal/server/server_test.go`: both `newTestServer` and `newTestServerWithDB` pass `sse.NewBroker()`; added `TestProjectEvents_SSE` using `httptest.NewServer`, connects SSE stream in goroutine, sleeps 50ms for subscription, POSTs task, asserts `data:` line containing `task_created` arrives within 2s.

## Verification

```
go test ./internal/sse/... -v -count=1 -race   # PASS (4 tests)
go test ./internal/server/... -v -count=1 -race # PASS (all tests including TestProjectEvents_SSE)
go test ./... -count=1 -race                    # PASS (all 7 packages)
go build ./...                                  # exit 0
```

## Diagnostics

- Live stream: `curl -N http://localhost:2019/workspace/api/projects/{name}/events` — prints `data: <json>` lines on each mutation
- Flusher failure: endpoint returns HTTP 500 with body `streaming unsupported\n`
- Subscriber leak: caught by `-race` (mutex on subs map); unsubscribe runs via `defer unsub()` in handler on client disconnect
- No-subscriber publish: silent (select-default drop) — mutation returns immediately regardless of SSE subscriber count

## Deviations

None — implemented exactly as specified.

## Known Issues

None.

## Files Created/Modified

- `internal/sse/broker.go` — new: complete broker implementation (sync-only, no external deps)
- `internal/sse/broker_test.go` — new: 4 unit tests, all pass with -race
- `internal/server/server.go` — modified: broker field + param, SSE route + handler, 6 Publish calls
- `internal/server/server_test.go` — modified: newTestServer + newTestServerWithDB updated, TestProjectEvents_SSE added
- `main.go` — modified: broker construction and injection
