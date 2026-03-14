# S05: Real-Time SSE — Research

**Date:** 2026-03-13

## Summary

S05 is the final slice. The SSE client is already wired in the frontend (`connectSSE()` in `web/index.html`), and the `onmessage` handler already knows how to react to `task_created`, `task_updated`, `task_deleted` events — it just calls `loadTasks()`. The backend has zero SSE infrastructure: no broker, no route, no `internal/sse` package. This slice adds exactly three things: `internal/sse/broker.go`, the `GET /workspace/api/projects/{name}/events` route wired into `server.go`, and `broker.Publish()` calls in the 5 mutation handlers that currently exist (POST/PUT/DELETE task, POST/DELETE label — PATCH position arguably counts too). No new DB work, no schema changes, no frontend rewrites.

The only structural decision is how to pass the broker into the server. The current `server.New()` signature takes mgr, indexHTML, store, db, projectsRoot — broker is one more param. The alternative is embedding it at construction time (`server.New` creates its own broker), but that makes testing harder. Pass it in.

The frontend `onerror` handler currently closes the EventSource and nulls it, preventing reconnects. S05 needs to fix this: add exponential backoff reconnect so a server restart doesn't strand clients. The `loadTasks()` call in `onmessage` is a full reload — that's fine for now and matches the milestone's UAT requirement of "~1 second". Surgical per-card updates are a future optimization.

## Recommendation

- Create `internal/sse/broker.go` as a pure Go package: a `Broker` struct with a `sync.RWMutex`, a `map[string][]chan Event` for per-project subscriber channels, `Subscribe(projectName string) (<-chan Event, func())` returning both the channel and an unsubscribe function, and `Publish(projectName string, evt Event)`. The returned unsubscribe func cleans up the channel from the map and closes it.
- `Event` is a simple struct: `{Type string, Payload any}` — JSON-marshaled into `data: <json>\n\n` wire format.
- Add `broker *sse.Broker` field to `Server`; wire it in `New()`.
- Register `GET /workspace/api/projects/{name}/events` — handler sets SSE headers, calls `broker.Subscribe(name)`, loops on the channel writing `fmt.Fprintf(w, "data: %s\n\n", jsonBytes)` then `w.(http.Flusher).Flush()`, exits on `r.Context().Done()`.
- After each successful DB write in the 5 mutation handlers, call `s.broker.Publish(name, sse.Event{Type: "...", Payload: ...})` — task handlers emit the full taskJSON, label handlers emit minimal label data.
- Frontend: replace the `onerror` close-and-null stub with a reconnect loop. Simple 2s delay is sufficient — no fancy exponential backoff needed for a homelab tool. Add `label_created`/`label_deleted` to the event type dispatch to also call `loadLabels()`.
- `main.go`: construct `sse.NewBroker()` and pass to `server.New()`.

## Don't Hand-Roll

| Problem | Existing Solution | Why Use It |
|---------|------------------|------------|
| SSE wire format | `fmt.Fprintf(w, "data: %s\n\n", b)` + `Flush()` | Native browser EventSource parses this; no library needed |
| Client disconnect detection | `r.Context().Done()` channel | Go's standard HTTP context cancels when client disconnects; works with net/http |
| Flushing | `http.Flusher` interface assertion | Standard Go HTTP pattern; buffers won't be flushed otherwise and the browser sees nothing |

## Existing Code and Patterns

- `internal/server/server.go` — `buildTaskJSON(t, assignee, labels)` is the canonical wire format for task payloads; use the same `taskJSON` struct in SSE event payloads so the frontend doesn't need new deserialization logic
- `web/index.html:849–869` — `connectSSE()` stub is already wired; `evtSource.onmessage` already handles `task_created`, `task_updated`, `task_deleted` by calling `loadTasks()`; `onerror` currently kills the connection — S05 must replace this with a reconnect
- `web/index.html:692` — `connectSSE(name)` is called from `switchProject()` every time the active project changes; the broker subscription lifecycle is correct (old EventSource closed on project switch)
- `internal/server/server.go:New()` — all mutation handlers are functions on `*Server`; adding `s.broker.Publish(...)` after DB writes is surgical and localized
- `internal/server/server_test.go:newTestServerWithDB` — pattern for wiring real DB into tests; SSE broker tests need a real `sse.NewBroker()` as well — it's pure Go, no temp files

## Constraints

- **No new external dependencies** — broker is pure sync/channel Go, no libraries needed
- **http.Flusher must be asserted** — `net/http`'s `ResponseWriter` implements `Flusher` via interface; if the assertion fails (e.g. in a test double), the handler must degrade gracefully
- **Channel buffer size matters** — unbuffered channels block `Publish()` if a slow client doesn't read; use a small buffer (e.g. 4) per subscriber so a stalled client doesn't block mutations
- **go:embed binary rebuild required** — any change to `web/index.html` (the reconnect fix) requires `go build ./...` before testing in browser; Playwright tests don't need the built binary (httptest uses the source directly)
- **Mutation handlers call `FindProjectByName` first** — projectName string is available in every mutation handler at the point of publish; use it directly as the broker key (raw name, not slug; broker keys are just map strings)
- **5 mutation points**: POST /tasks (task_created), PUT /tasks/:id (task_updated), DELETE /tasks/:id (task_deleted), POST /labels (label_created), DELETE /labels/:id (label_deleted). PATCH /position also mutates task state but isn't currently in the frontend's onmessage dispatch — add it as task_updated for consistency.

## Common Pitfalls

- **Flusher assertion without check** — always assert `flusher, ok := w.(http.Flusher); if !ok { http.Error(...); return }` before the loop; ResponseRecorder in tests does NOT implement Flusher — SSE handler tests must use a real `httptest.Server`, not `httptest.NewRecorder()`
- **Client disconnect leak** — if the handler doesn't `select` on `r.Context().Done()` alongside the event channel, the goroutine leaks after client disconnect; the subscriber channel must be cleaned up via the unsubscribe func in a deferred call or the Done case
- **Frontend reconnect loop without delay** — `onerror` currently kills the EventSource permanently; replacing it with an immediate reconnect causes a tight infinite loop when the server is down; use `setTimeout(connectSSE, 2000)` (2s is fine for a homelab) to avoid hammering
- **Label events in onmessage stub** — current stub only handles task_* events; label mutations (label_created, label_deleted) call `loadLabels()` — add these to the onmessage dispatch or the label list goes stale in other tabs
- **Publishing the full taskJSON payload vs. just the type** — publishing the full task payload (same shape as buildTaskJSON) means the frontend could apply surgical mutations without a full reload in the future; publishing just `{type}` forces a reload; either works for ~1s UAT requirement — full payload is strictly better and costs nothing extra since buildTaskJSON is already assembled at mutation time

## Open Risks

- **SSE over Caddy reverse proxy** — Caddy may buffer responses. The `Content-Type: text/event-stream` header with `Cache-Control: no-cache` should force streaming; Caddy's default `buffer_responses` is false, so this should be fine in practice. Low risk given homelab setup.
- **Concurrent Publish during Subscribe map access** — the broker must hold a write lock during subscribe/unsubscribe and a read lock during publish fan-out; failing to do this correctly causes data races caught by `-race` in tests
- **PATCH /position publish** — the position reorder doesn't emit a full task payload (it only updates position in DB, doesn't return the updated task); to emit a meaningful `task_updated` event with the full payload, the handler would need to call `GetTask` after `RepositionTask`. Currently `handleProjectTaskPosition` returns 204 with no body. Decision: either emit a minimal `{type: "task_updated", payload: {id, project_id}}` (tells the client to reload) or fetch the task. The reload approach (minimal payload) is simpler and sufficient.

## Skills Discovered

| Technology | Skill | Status |
|------------|-------|--------|
| Go SSE / net/http | none | none found — standard library, no skill needed |
| JavaScript EventSource | none | none found — MDN API, no skill needed |

## Sources

- SSE wire format and `http.Flusher` pattern: standard Go net/http documentation (no external lookup needed — well-established pattern)
- Frontend `EventSource` reconnect behavior: browser EventSource auto-reconnects on connection close by default; `onerror` fires on 404 (no auto-reconnect for 404 — browser stops). Since /events will return 200 with streaming body, the `onerror` will only fire on actual disconnects, making the setTimeout reconnect pattern correct.
- Broker fan-out channel design: standard Go concurrency pattern (sync.RWMutex + map[string][]chan)
