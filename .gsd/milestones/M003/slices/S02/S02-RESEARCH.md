# S02 — Research: Vite Scaffold + Go Embed Change

**Date:** 2026-03-14

## Summary

S02 wires together three independent pieces — the Vite/TypeScript/Preact frontend scaffold, the Go embed change from single-file to directory, and the CMake pipeline update — and proves they compose correctly. The high risk is the coupling between them: Vite must produce `web/dist/`, Go must embed and serve it correctly with SPA fallback, and the API routes must survive unchanged. Nothing is individually hard; the integration is the question mark.

The most significant findings from research:

1. **`server.New()` has 4 test call sites** with the current `[]byte` signature. Changing the signature to `fs.FS` is the right call, but all four must be updated in `server_test.go` — use `fstest.MapFS` from `testing/fstest` (standard library, no new dep).

2. **ESLint ecosystem drift**: the boundary spec says `.eslintrc.cjs` (ESLint 8 legacy format), but the current available toolchain is ESLint 10.0.3 (flat config only) + `@typescript-eslint` 8.57.0 + `vite-plugin-checker` 0.12.0 (requires `eslint >= 9.39.1`). The correct approach is ESLint 10 flat config (`eslint.config.js`). `eslint-plugin-preact` 0.1.0 predates ESLint 9 and is incompatible — skip it for this slice; TypeScript's JSX checking covers the Preact-specific type safety anyway.

3. **`web/dist/` must exist for `go build`** (embed directive fails at compile time if path is missing). `go test ./...` is unaffected — there are no test files in the root `main` package, so it's never compiled for testing. CMake enforces build order; raw `go build .` requires prior `npm run build`.

4. **`web/index.html` becomes the Vite entry HTML in S02.** The vanilla JS monolith content is replaced by a minimal Vite entry `<script type="module" src="/src/main.tsx"></script>`. The monolith content is gone but the file path stays — this is what "still present alongside the scaffold" means in the boundary. It's not deleted yet (S03 handles that), but its content changes.

## Recommendation

Three tasks, ordered by dependency:
- **T01 (scaffold)**: Create `web/src/main.tsx`, `web/src/App.tsx`, `web/vite.config.ts`, `web/tsconfig.json`, `web/eslint.config.js`; replace `web/index.html` with Vite entry HTML; expand `web/package.json`; run `npm install && npm run build`; verify lint failure on deliberate warning.
- **T02 (Go side)**: Change `main.go` embed + `server.New()` signature; refactor `server.go` to `http.FileServer` + SPA fallback; update `server_test.go` (4 call sites); verify `go test ./...` still passes.
- **T03 (CMake + e2e)**: Add `frontend-build` target to `CMakeLists.txt`; run `make -C build`; verify `/workspace` serves Preact placeholder, `/workspace/api/projects` returns JSON, and page refresh on `/workspace` returns HTML not 404.

## Don't Hand-Roll

| Problem | Existing Solution | Why Use It |
|---------|------------------|------------|
| TypeScript type-checking during Vite build | `vite-plugin-checker` (already planned) | Vite itself transpiles-only — no type errors without this plugin |
| Preact JSX transform | `@preact/preset-vite` | Configures Vite to use Preact's `jsx-runtime` automatically; without it, every file needs `import { h } from 'preact'` |
| ESLint + TypeScript | `@typescript-eslint/eslint-plugin` + `@typescript-eslint/parser` 8.x | Standard; covers `noImplicitAny`, `strictNullChecks` violations at lint time |
| Test filesystem for `server_test.go` | `testing/fstest.MapFS` (stdlib) | Implements `fs.FS`; no new dep; replaces the `[]byte("<html>ok</html>")` pattern cleanly |
| fs.FS from embed.FS | `fs.Sub(webDist, "web/dist")` (stdlib) | Strips the `web/dist` prefix so the FS root is the dist directory itself; `http.FileServer` sees `index.html`, not `web/dist/index.html` |

## Existing Code and Patterns

- `main.go:19–46` — current embed pattern: `//go:embed web/index.html` → `var content embed.FS` → `content.ReadFile("web/index.html")` → `indexHTML []byte`; change to `//go:embed all:web/dist` → `fs.Sub(content, "web/dist")` → pass `fs.FS` to `server.New()`
- `internal/server/server.go:38–48` — `Server` struct has `indexHTML []byte` field; change to `webFS fs.FS`
- `internal/server/server.go:50–96` — `server.New()` takes `indexHTML []byte` as second arg; change to `webFS fs.FS` (from `io/fs`)
- `internal/server/server.go:109–169` — `handleIndex`, `handleWorkspace`, `serveIndex`; `handleWorkspace` dispatches on path for old API routing (most paths are dead code — superseded by Go 1.22 method+path patterns); in S02, replace with `handleSPA` that tries `webFS.Open(name)` and falls back to `index.html`
- `internal/server/server_test.go:48,470,1300,1528` — four `server.New(mgr, []byte("<html>ok</html>"), ...)` calls; all four become `server.New(mgr, fstest.MapFS{"index.html": &fstest.MapFile{Data: []byte("<html>ok</html>")}}, ...)`
- `web/package.json` — currently minimal (playwright only); S02 adds `build`, `dev`, `lint` scripts + vite/preact/ts devDependencies; keep existing `e2e` script and `@playwright/test` dep unchanged
- `web/.gitignore` — already excludes `dist/`; no change needed
- `CMakeLists.txt:13–18` — `build` target runs `go build`; add `frontend-build` custom target before it; `add_dependencies(build frontend-build)` + `add_dependencies(test frontend-build)` is NOT needed — `go test ./...` doesn't touch the embed

## Constraints

- **Vite base path MUST be `/workspace/`** (with trailing slash): asset references in built `index.html` will be `/workspace/assets/main-abc123.js`; without this, Vite defaults to `/` and all assets 404
- **`fs.Sub(webDist, "web/dist")` strips the embed prefix**: `http.FileServer(http.FS(subFS))` then receives requests with paths relative to `web/dist/`, not the full `web/dist/main.js`
- **Go 1.22 mux precedence**: method+path patterns (`GET /workspace/api/...`) beat path-only patterns (`/workspace/`); the SPA handler registered as `/workspace/` won't intercept API routes
- **`all:` prefix in embed**: required to include dotfiles in `web/dist/` if any; Vite doesn't generate dotfiles in dist but `all:` is defensive and specified in D044
- **ESLint flat config only**: ESLint 10 removed legacy config support; use `eslint.config.js` not `.eslintrc.cjs`; `@typescript-eslint` 8.x supports ESLint 9+
- **`@preact/preset-vite` is required for Vite + Preact JSX**: without it, TSX files with JSX won't compile; it sets `jsxImportSource: 'preact'` and configures esbuild accordingly
- **`web/dist/` absent during `go test ./...`** is fine: no test files in the root `main` package, so it's never compiled during `go test ./...`; the embed directive only matters for `go build`
- **`vite-plugin-checker` TypeScript mode**: set `typescript: true` in checker config; it spawns a separate `tsc --noEmit` process during build; build fails on type errors
- **tsconfig `jsx` + `jsxImportSource`**: must set `"jsx": "react-jsx"` and `"jsxImportSource": "preact"` for Preact automatic JSX transform; without `jsxImportSource`, `@preact/preset-vite` can't inject the transform

## Common Pitfalls

- **Vite base without trailing slash** — `base: '/workspace'` breaks asset resolution; Vite requires the trailing slash: `base: '/workspace/'`. Verify by inspecting `web/dist/index.html` — asset paths should start with `/workspace/assets/`.
- **FileServer double-stripping** — If you strip `/workspace` in `handleSPA` AND pass a URL to FileServer that already has `/workspace` stripped, assets serve fine; but if the URL mangling is wrong, assets get a `404`. Test with `curl http://localhost:7690/workspace/assets/main-HASH.js`.
- **SPA fallback intercepting API routes** — The `/workspace/` tree pattern matches BEFORE API routes IF registered with the same specificity; in Go 1.22, method+path routes have higher priority than path-only routes, so `GET /workspace/api/...` patterns beat `handleSPA` registered as `/workspace/`; always verify `curl http://localhost:7690/workspace/api/projects` returns JSON not HTML.
- **`eslint --max-warnings 0` scope** — run it against `src/` not `.`; running against `.` picks up `vite.config.ts` and `eslint.config.js` which may have different rule expectations; `eslint --max-warnings 0 src` is the right scope.
- **`fstest.MapFS` key format** — keys must NOT start with `/`; use `"index.html"` not `"/index.html"`; the `fs.FS` contract requires this; a leading slash causes `fs.ValidPath` to fail and the Open call returns an error.
- **`handleWorkspace` dead code** — the current `handleWorkspace` function has old API routing (`/workspace/api/sessions`, `/workspace/api/tasks`) that's been superseded by the Go 1.22 method+path patterns. In S02, the whole function body is replaced by SPA-serving logic; don't try to preserve the old routing.
- **`web/index.html` in Vite project** — Vite uses `index.html` in the project root as its entry point; the current `web/index.html` is the 2150-line monolith. In S02, this file is REPLACED with a minimal Vite entry HTML (`<script type="module" src="/src/main.tsx"></script>`); the monolith content is gone from this file (replaced, not supplemented).

## Open Risks

- **`vite-plugin-checker` TypeScript errors blocking build in S02** — The placeholder `App.tsx` should be clean, but if `vite-plugin-checker` picks up `vite.config.ts` or `playwright.config.ts` under its TypeScript scope, stray type errors could block the build; scope `vite-plugin-checker` to `src/` only via `tsconfig` include paths.
- **CMake `make` and npm PATH** — `cmake --build build` runs in the CMake working directory; if `npm` is not in PATH at CMake's invocation time (e.g., when launched from a systemd service), the `npm run build` step will fail; this is a deploy concern, not a dev concern.
- **SPA routing and query params** — Requests like `/workspace?project=foo` (no trailing slash) hit the `/workspace` exact-match handler, not `/workspace/`; the SPA handler for exact `/workspace` must also serve `index.html`. The Preact app will read `?project=foo` from `window.location.search`.
- **E2E tests fail against S02 binary** — After S02, the Go binary serves the Preact placeholder from `web/dist/`; all 16 E2E tests will fail because they expect the vanilla JS UI. This is expected and acceptable: the E2E baseline already passed in S01. The suite is not re-run during S02; `reuseExistingServer: !process.env.CI` means a running old server is preserved during scaffold work. The E2E green check is S05's job, not S02's. S02 verification is structural: SPA routing correct, API routes unaffected, lint fails on warning injection — not behavioral UI testing.

## Skills Discovered

| Technology | Skill | Status |
|------------|-------|--------|
| Vite | none found | none found |
| Preact | none found | none found |
| Go embed + FileServer | none found | none found |

## Sources

- ESLint 10 flat config required — current ESLint version is 10.0.3; `.eslintrc.cjs` is unsupported without `ESLINT_USE_FLAT_CONFIG=false` (source: npm registry)
- `eslint-plugin-preact` 0.1.0 is from 2019 and incompatible with ESLint 9/10 — skip it (source: npm registry dist-tags)
- `vite-plugin-checker` 0.12.0 requires `eslint >= 9.39.1` for ESLint integration (source: `npm info vite-plugin-checker peerDependencies`)
- `@preact/preset-vite` 2.10.3 is current (source: npm registry)
- `@typescript-eslint/eslint-plugin` + `@typescript-eslint/parser` 8.57.0 is current and supports ESLint 10 (source: npm registry)
- TypeScript 5.9.3 current (source: npm registry)
- Vite 8.0.0 current (source: npm registry)
- Preact 10.29.0 current (source: npm registry)
- `server_test.go` has 4 `server.New()` call sites at lines 48, 470, 1300, 1528 (source: grep of codebase)
- `go test ./...` does not compile root `main` package (no test files exist there) — embed absent is safe (source: codebase inspection, Go toolchain behavior)
