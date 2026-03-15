# S02: Vite Scaffold + Go Embed Change

**Goal:** Wire together a Vite + TypeScript + Preact scaffold, a Go embed directory change, and a CMake pipeline update so that `make build` succeeds end-to-end, the Go binary serves a Preact placeholder from `web/dist/`, API routes are unaffected, and ESLint fails on a deliberate warning injection.

**Demo:** After this slice, `make -C build` exits 0; `curl http://localhost:7690/workspace` returns HTML containing `<div id="app">`; `curl http://localhost:7690/workspace/api/projects` returns JSON (not HTML); a deliberate `// eslint-disable-next-line` removal on a `console.log` in `App.tsx` causes `npm run build` to exit non-zero.

## Must-Haves

- `web/package.json` has `build`, `dev`, `lint`, `e2e` scripts; all Vite/Preact/TypeScript/ESLint devDependencies installed
- `web/vite.config.ts` sets `base: '/workspace/'` and `outDir: 'dist'`; `@preact/preset-vite` configured; `vite-plugin-checker` in TypeScript mode
- `web/tsconfig.json` — strict mode, `"jsx": "react-jsx"`, `"jsxImportSource": "preact"`
- `web/eslint.config.js` — ESLint 10 flat config; `@typescript-eslint` ruleset; `--max-warnings 0` enforced in `lint` script
- `web/index.html` replaced with minimal Vite entry HTML (monolith content gone; file present)
- `web/src/main.tsx` and `web/src/App.tsx` — placeholder Preact app; `npm run build` exits 0 clean
- `main.go` — `//go:embed all:web/dist`; `fs.Sub(webDist, "web/dist")` passed to `server.New()`
- `internal/server/server.go` — `webFS fs.FS` replaces `indexHTML []byte`; `http.FileServer` serves static assets; SPA fallback serves `index.html` for non-API `/workspace/*` paths; old dead-code `handleWorkspace` body replaced
- `internal/server/server_test.go` — all 4 `server.New()` call sites updated to pass `fstest.MapFS`
- `go test ./...` passes with no regressions
- `CMakeLists.txt` — `frontend-build` custom target runs `npm run build` in `web/`; `build` depends on `frontend-build`
- `make -C build` exits 0 end-to-end
- Verified: `npm run build` fails on deliberate ESLint warning injection; `npm run build` passes clean
- Built `web/dist/index.html` asset paths start with `/workspace/assets/` (Vite base path correct)

## Proof Level

- This slice proves: integration — npm build → go build → server run; structural: SPA routing correct, API unaffected, lint enforcement active
- Real runtime required: yes — Go server must be started to verify SPA routing and API not intercepted
- Human/UAT required: no — all checks are curl/grep/exit-code automated

## Verification

- `cd web && npm run build` exits 0; `grep '/workspace/assets/' dist/index.html` finds at least one asset path
- `cd web && npm run lint` exits non-zero after injecting a `console.log('debug')` without `eslint-disable`; exits 0 on clean code
- `go test ./...` passes (run from project root)
- `make -C build` exits 0 end-to-end (frontend-build → go build)
- Start server: `./workspace-manager -port 7690`; then:
  - `curl -s http://localhost:7690/workspace | grep '<div id="app">'` — exits 0
  - `curl -s http://localhost:7690/workspace/api/projects | python3 -m json.tool` — valid JSON
  - `curl -s -o /dev/null -w '%{http_code}' http://localhost:7690/workspace/` — returns `200` (SPA fallback for trailing slash)

## Observability / Diagnostics

- Runtime signals: Go server logs each request path on startup (existing log.Printf); SPA fallback logs a 200 response for non-asset `/workspace/*` paths
- Inspection surfaces: `curl -v http://localhost:7690/workspace` reveals `Content-Type: text/html`; `curl -v http://localhost:7690/workspace/assets/main-*.js` reveals `Content-Type: application/javascript`
- Failure visibility: `npm run build` stderr shows ESLint violations with line numbers; `go build .` compile error if `web/dist/` absent; `go test ./...` compile error if `server.New()` signature mismatch; CMake stdout shows which sub-target failed

## Integration Closure

- Upstream surfaces consumed: `web/package.json` (S01 Playwright dep preserved), `web/.gitignore` (dist/ already excluded), `web/playwright.config.ts` (webServer unchanged — still `go run .`)
- New wiring introduced: `npm run build` → `web/dist/`; `//go:embed all:web/dist` → `embed.FS` → `fs.Sub` → `http.FileServer`; CMake `frontend-build` → `build` dependency chain
- What remains before milestone is usable end-to-end: S03 replaces the placeholder with real components; S04 adds interactivity; S05 confirms E2E parity and deletes monolith

## Tasks

- [x] **T01: Vite + TypeScript + Preact scaffold** `est:45m`
  - Why: Establishes the frontend build system — produces `web/dist/` which the Go embed directive requires, and enforces lint quality gate from day one
  - Files: `web/package.json`, `web/vite.config.ts`, `web/tsconfig.json`, `web/eslint.config.js`, `web/index.html`, `web/src/main.tsx`, `web/src/App.tsx`
  - Do: Expand `package.json` with build/dev/lint scripts and all devDeps; write ESLint 10 flat config (`eslint.config.js`, not `.eslintrc.cjs`); write `vite.config.ts` with `base: '/workspace/'`, `@preact/preset-vite`, `vite-plugin-checker({typescript: true})`; write strict `tsconfig.json` with `"jsx": "react-jsx"` and `"jsxImportSource": "preact"`; replace `web/index.html` with minimal Vite entry HTML; write placeholder `main.tsx`/`App.tsx`; run `npm install && npm run build`; verify lint fails on `console.log` injection, passes clean
  - Verify: `npm run build` exits 0; `grep '/workspace/assets/' web/dist/index.html` succeeds; lint fail injection confirmed; lint clean confirmed
  - Done when: `web/dist/` exists with hashed assets; `npm run build` exits 0 clean; lint enforces `--max-warnings 0`

- [x] **T02: Go server refactor — fs.FS embed + SPA routing** `est:45m`
  - Why: Changes the Go binary from single-file embed to directory embed, wires `http.FileServer` + SPA fallback, and keeps all 4 test call sites compiling and passing
  - Files: `main.go`, `internal/server/server.go`, `internal/server/server_test.go`
  - Do: Change `main.go` embed directive to `//go:embed all:web/dist`; use `fs.Sub(content, "web/dist")` to strip prefix; pass `fs.FS` to `server.New()`; in `server.go` change struct field `indexHTML []byte` → `webFS fs.FS`; replace `handleWorkspace` body with SPA handler logic (try `webFS.Open(path)`, fallback to `index.html`); register `/workspace` exact handler alongside `/workspace/`; update all 4 `server.New()` call sites in `server_test.go` to use `fstest.MapFS{"index.html": &fstest.MapFile{Data: []byte("<html>ok</html>")}}` (no leading slash in keys); verify `go test ./...` passes
  - Verify: `go test ./...` exits 0; `go build .` exits 0 (requires `web/dist/` from T01)
  - Done when: `go test ./...` green; `go build .` succeeds; `main.go` and `server.go` no longer reference `indexHTML []byte`

- [x] **T03: CMake pipeline + integration verification** `est:30m`
  - Why: Wires the full build pipeline and exercises the three proof contracts from the roadmap: SPA routing correct, API routes unaffected, Vite base path correct
  - Files: `CMakeLists.txt`
  - Do: Add `frontend-build` custom target (`npm run build` in `web/`, `WORKING_DIRECTORY ${SOURCE_DIR}/web`); add `add_dependencies(build frontend-build)` (do NOT add dependency on `test` — `go test ./...` doesn't embed); run `make -C build` and confirm exit 0; start `./workspace-manager -port 7691` (alternate port to avoid conflict); curl-verify SPA routing (`/workspace` → HTML with `<div id="app">`), API not intercepted (`/workspace/api/projects` → JSON), trailing slash (`/workspace/` → 200); grep `web/dist/index.html` for `/workspace/assets/` paths; stop server
  - Verify: `make -C build` exits 0; all three curl checks pass; `grep '/workspace/assets/' web/dist/index.html` succeeds
  - Done when: `make -C build` exits 0 end-to-end; SPA, API, and asset-path contracts verified by curl

## Files Likely Touched

- `web/package.json`
- `web/vite.config.ts`
- `web/tsconfig.json`
- `web/eslint.config.js`
- `web/index.html`
- `web/src/main.tsx`
- `web/src/App.tsx`
- `main.go`
- `internal/server/server.go`
- `internal/server/server_test.go`
- `CMakeLists.txt`
