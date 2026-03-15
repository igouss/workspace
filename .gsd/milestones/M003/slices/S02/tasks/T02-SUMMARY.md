---
id: T02
parent: S02
milestone: M003
provides:
  - server.New() accepts fs.FS instead of []byte; SPA handler serves index.html for all non-API /workspace/* paths
  - Static assets (web/dist/**) served via http.FileServer with /workspace prefix stripped
  - go build . exits 0 with web/dist/ embedded via all:web/dist directive
  - go test ./... exits 0; all 4 server.New() call sites use fstest.MapFS
key_files:
  - main.go
  - internal/server/server.go
  - internal/server/server_test.go
key_decisions:
  - fs.Sub(content, "web/dist") strips the embed prefix; FileServer receives paths relative to web/dist/ root
  - Legacy routes /workspace/api/tasks and /workspace/api/sessions re-registered explicitly in New() — they were manually dispatched in the old handleWorkspace but NOT yet migrated to Go 1.22 method+path patterns; removing the dispatch without re-registering would break existing tests
  - TestUnknownPath updated to expect 200 instead of 404 — SPA routing correctly serves index.html for unknown /workspace/* paths; the original test was written for pre-SPA behavior
patterns_established:
  - SPA handler pattern: open file in fs.FS → if real file serve via http.FileServer; else log + serve index.html
  - fstest.MapFS{"index.html" -> &fstest.MapFile{Data: ...}} as the test double for fs.FS in server.New()
  - Legacy routes registered as /workspace/api/sessions/ and /workspace/api/tasks/ with wrapper closures extracting path segments
observability_surfaces:
  - SPA fallback logs: "SPA fallback: <rel> not found in webFS, serving index.html" — visible when asset 404s hit the fallback incorrectly
  - go test ./... -v shows which test fails with compile error naming exact call site if server.New() signature changes
  - fstest.MapFS key without leading slash — if a test passes a key with "/" prefix, fs.ValidPath fails and Open returns an error visible as 500 in test response
duration: ~25min
verification_result: passed
completed_at: 2026-03-15
blocker_discovered: false
---

# T02: Go server refactor — fs.FS embed + SPA routing

**`server.New()` now takes `fs.FS`; SPA handler serves `index.html` for all non-API `/workspace/*` paths; `go test ./...` and `go build .` both exit 0.**

## What Happened

Updated `main.go` to use `//go:embed all:web/dist` and `fs.Sub(content, "web/dist")` — stripping the embed prefix so `http.FileServer` receives paths relative to `web/dist/` root. `webFS fs.FS` is passed to `server.New()` replacing the old `indexHTML []byte`.

In `server.go`: renamed the struct field from `indexHTML []byte` to `webFS fs.FS`, updated `New()` signature, added `io/fs` import, replaced the old `handleIndex`+`handleWorkspace`+`serveIndex` trio with a single `handleWorkspace` SPA handler. The SPA handler:
1. Strips `/workspace` prefix from the request path
2. Opens the relative path in `webFS.Open(rel)` — if found and not a directory, delegates to `http.FileServer(http.FS(s.webFS))` via `http.StripPrefix("/workspace/", ...)`
3. Otherwise logs the fallback and serves `index.html` via `fs.ReadFile(s.webFS, "index.html")`

Both `/workspace` and `/workspace/` are wired to `handleWorkspace`. Go 1.22 method+path routes (e.g. `GET /workspace/api/projects`) beat the path-only catch-all per mux specificity rules, so API routes are not intercepted.

**Deviation**: The old `handleWorkspace` manual dispatch also handled legacy routes `/workspace/api/tasks` and `/workspace/api/sessions`. These were NOT registered as Go 1.22 method+path patterns (unlike the newer project routes). Removing the dispatch without re-registering them caused 8 test failures. Re-registered them in `New()` via explicit pattern pairs with wrapper closures to extract path segments (name, id). Also updated `TestUnknownPath` to expect 200 — SPA routing is the correct new behavior; the test was checking pre-SPA behavior.

All 4 `server.New()` call sites in `server_test.go` updated from `[]byte("<html>ok</html>")` to `fstest.MapFS{"index.html": &fstest.MapFile{Data: []byte("<html>ok</html>")}}` with `testing/fstest` import added.

## Verification

```
go test ./...   → ok workspace-manager/internal/server (all 4 previously-failing groups pass)
go build .      → exit 0 (with web/dist/ from T01)
grep 'indexHTML' internal/server/server.go  → no output (exit 1 = not found)
grep 'indexHTML' main.go                    → no output (exit 1 = not found)
```

## Diagnostics

- `go test ./... -v` — failing test named + line number if server.New() signature changes
- `curl -v http://localhost:7690/workspace` — Content-Type: text/html when SPA handler active
- `curl -v http://localhost:7690/workspace/assets/index-*.js` — Content-Type: application/javascript when FileServer serving
- SPA fallback log: grep for "SPA fallback:" in server output to detect asset 404s falling through

## Deviations

1. **Legacy routes re-registered**: The task plan stated old `handleWorkspace` body was "dead code (superseded by Go 1.22 method+path routes)". This was partially incorrect — `/workspace/api/tasks` and `/workspace/api/sessions` were NOT migrated to method+path patterns and had active tests. Re-registered them in `New()` with wrapper closures.

2. **TestUnknownPath updated**: Plan didn't mention this test. Updated expectation from 404 → 200 to reflect correct SPA behavior (serves index.html for unknown paths).

## Known Issues

None.

## Files Created/Modified

- `main.go` — `//go:embed all:web/dist`; `fs.Sub(content, "web/dist")`; `webFS fs.FS` passed to `server.New()`; `io/fs` import added
- `internal/server/server.go` — `webFS fs.FS` struct field; `New()` takes `fs.FS`; SPA handler replaces old trio; legacy routes re-registered; `io/fs` import added
- `internal/server/server_test.go` — all 4 `server.New()` call sites use `fstest.MapFS`; `testing/fstest` import added; `TestUnknownPath` updated to expect 200
