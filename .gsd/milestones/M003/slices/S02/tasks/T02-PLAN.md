---
estimated_steps: 6
estimated_files: 3
---

# T02: Go server refactor — fs.FS embed + SPA routing

**Slice:** S02 — Vite Scaffold + Go Embed Change
**Milestone:** M003

## Description

Refactors the Go binary from single-file embed (`//go:embed web/index.html` → `[]byte`) to directory embed (`//go:embed all:web/dist` → `embed.FS` → `fs.FS`), rewires static file serving to `http.FileServer`, adds a SPA fallback that serves `index.html` for all non-API `/workspace/*` paths, and updates all 4 `server.New()` call sites in the test file to use `fstest.MapFS` instead of `[]byte`.

Key constraints from research:
- `fs.Sub(content, "web/dist")` strips the embed prefix — `http.FileServer` then receives paths relative to `web/dist/` root (e.g., `index.html`, `assets/main-abc.js`)
- Go 1.22 mux: method+path patterns (`GET /workspace/api/...`) beat path-only patterns (`/workspace/`) — API routes are not intercepted by the SPA handler
- `web/dist/` must exist at `go build` time (T01 produces it); `go test ./...` doesn't compile the root `main` package, so it's safe without dist
- `fstest.MapFS` keys must NOT start with `/` — use `"index.html"` not `"/index.html"`
- The old `handleWorkspace` body is dead code (superseded by Go 1.22 method+path routes) — replace the whole body with SPA logic, don't try to preserve the old routing
- Register `/workspace` exact handler separately to handle requests without trailing slash (SPA must also serve `index.html` for this case)

## Steps

1. Update `main.go`: change embed directive to `//go:embed all:web/dist`; remove `ReadFile("web/index.html")` call; add `io/fs` import; call `fs.Sub(content, "web/dist")` to get `webFS`; pass `webFS` to `server.New()` (replacing `indexHTML`)

2. Update `internal/server/server.go` struct: rename `indexHTML []byte` → `webFS fs.FS`; add `"io/fs"` and `"net/http"` imports (remove `strings`, `strconv` if they were only used by dead-code `handleWorkspace`); update `New()` second parameter from `indexHTML []byte` to `webFS fs.FS`; update struct initialization

3. Replace `handleWorkspace` body with SPA handler: strip `/workspace` prefix from request path; try `webFS.Open(name)` to check if the file exists — if found and it's a real file (not a directory), serve it via `http.FileServer`; if not found (or is a directory), serve `index.html` from `webFS`; register `/workspace/` as the SPA catch-all; keep `/workspace` exact handler pointing at the same SPA logic (serves `index.html` without trailing slash redirect)

4. Wire `http.FileServer(http.FS(webFS))` for actual asset serving — the SPA handler strips `/workspace` prefix before delegating to FileServer, or use `http.StripPrefix` appropriately

5. Update all 4 `server.New()` call sites in `internal/server/server_test.go` (lines 48, 470, 1300, 1528): replace `[]byte("<html>ok</html>")` with `fstest.MapFS{"index.html": &fstest.MapFile{Data: []byte("<html>ok</html>")}}` (import `"testing/fstest"`)

6. Run `go test ./...` from project root; run `go build .` from project root (requires `web/dist/` from T01)

## Must-Haves

- [ ] `main.go` uses `//go:embed all:web/dist`; `fs.Sub(content, "web/dist")` strips prefix; `fs.FS` passed to `server.New()`
- [ ] `server.go` `Server` struct field is `webFS fs.FS`; `New()` second param is `webFS fs.FS`
- [ ] SPA handler: non-API `/workspace/*` paths serve `index.html`; real static files are served directly
- [ ] Exact `/workspace` handler (no trailing slash) also serves `index.html`
- [ ] All 4 `server.New()` call sites in `server_test.go` use `fstest.MapFS`; no `[]byte` arg remains
- [ ] `go test ./...` exits 0 with no regressions
- [ ] `go build .` exits 0 (with `web/dist/` present from T01)

## Verification

- `go test ./...` — must exit 0
- `go build .` — must exit 0
- `grep 'indexHTML' internal/server/server.go` — must find nothing (old field/param gone)
- `grep 'indexHTML' main.go` — must find nothing

## Observability Impact

- Signals added: SPA handler logs (via standard Go `log` or `http.Error`) when a requested path is not found in `webFS` and falls back to `index.html` — makes it visible if asset 404s are incorrectly hitting the fallback
- How a future agent inspects this: `go test ./... -v` shows which test is failing; if `server.New()` signature mismatch, compile error names the exact call site
- Failure state exposed: `fstest.MapFS` key with leading `/` causes `fs.ValidPath` to fail and Open returns an error — visible as 500 in test response; catching this early is the point of the test update

## Inputs

- `web/dist/` — built by T01; must exist for `go build .` to succeed
- `internal/server/server.go` lines 38–168 — current struct + `New()` + `handleWorkspace` + `serveIndex` (to be refactored)
- `internal/server/server_test.go` lines 48, 470, 1300, 1528 — four call sites to update
- `main.go` lines 19–46 — current embed pattern to replace

## Expected Output

- `main.go` — updated embed directive and server.New() call; no more `ReadFile("web/index.html")`
- `internal/server/server.go` — `webFS fs.FS` struct field; `New()` takes `fs.FS`; SPA handler replaces dead-code `handleWorkspace` body; `serveIndex()` replaced
- `internal/server/server_test.go` — all 4 call sites use `fstest.MapFS`; `go test ./...` passes
