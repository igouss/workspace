---
id: S02
parent: M003
milestone: M003
provides:
  - web/dist/ built with hashed Preact assets at /workspace/assets/ paths (Vite 7.3.1 + @preact/preset-vite)
  - ESLint 10 flat config with no-console rule enforcing --max-warnings 0 gate
  - server.New() accepts fs.FS; SPA handler serves index.html for all non-API /workspace/* paths
  - Static assets served via http.FileServer with /workspace prefix stripped
  - go build . exits 0 with web/dist/ embedded via all:web/dist
  - go test ./... exits 0; all 4 server.New() call sites use fstest.MapFS
  - CMakeLists.txt frontend-build target: npm run build in web/ runs before go build
  - Integration verified: SPA routing, API JSON, trailing-slash 200, Vite base path correct
requires:
  - slice: S01
    provides: Playwright suite (package.json e2e script, playwright.config.ts preserved intact)
affects:
  - S03
  - S04
  - S05
key_files:
  - web/package.json
  - web/vite.config.ts
  - web/tsconfig.json
  - web/eslint.config.js
  - web/index.html
  - web/src/main.tsx
  - web/src/App.tsx
  - main.go
  - internal/server/server.go
  - internal/server/server_test.go
  - CMakeLists.txt
key_decisions:
  - Vite 7.3.1 used (not 8.0.0) — @preact/preset-vite@2.10.3 peer dep caps at vite 7.x (D050)
  - no-console: warn added to eslint.config.js — @typescript-eslint/recommended omits it; without it the --max-warnings 0 gate is toothless (D051)
  - Legacy routes /workspace/api/tasks and /workspace/api/sessions re-registered in New() — not migrated to method+path patterns; removing the old dispatch without re-registering broke 8 tests (D052)
  - TestUnknownPath updated to expect 200 — SPA routing serves index.html for all non-API /workspace/* paths; 404 was pre-SPA behavior (D053)
  - add_dependencies(test frontend-build) NOT added — go test ./... skips root main package so embed never fires during testing (D054)
patterns_established:
  - SPA handler: open file in webFS → if real file, serve via http.FileServer; else serve index.html fallback
  - fstest.MapFS{"index.html": &fstest.MapFile{Data: ...}} as test double for fs.FS in server.New()
  - CMake pipeline: add_custom_target(frontend-build ...) + add_dependencies(build frontend-build)
  - ESLint 10 flat config: tseslint.config(...tseslint.configs.recommended, { files, rules })
  - build script = vite build && eslint --max-warnings 0 src
observability_surfaces:
  - SPA fallback logs: "SPA fallback: <rel> not found in webFS, serving index.html" — printed when non-existent paths fall through
  - npm run build 2>&1 — vite-plugin-checker TypeScript errors with file:line inline; ESLint violations with rule name
  - web/dist/index.html — inspect /workspace/assets/ prefix on script src to verify Vite base path
  - make -C build build 2>&1 — shows sub-target order (Building frontend → Running tests → Building workspace-manager)
drill_down_paths:
  - .gsd/milestones/M003/slices/S02/tasks/T01-SUMMARY.md
  - .gsd/milestones/M003/slices/S02/tasks/T02-SUMMARY.md
  - .gsd/milestones/M003/slices/S02/tasks/T03-SUMMARY.md
duration: ~60m
verification_result: passed
completed_at: 2026-03-15
---

# S02: Vite Scaffold + Go Embed Change

**`make build` succeeds end-to-end (npm build → go test → go build); `/workspace` serves a Preact placeholder from `web/dist/`; API routes are unaffected; ESLint rejects `console.log` injection; SPA routing, Vite base path, and API contracts all verified by curl.**

## What Happened

Three tasks executed sequentially: T01 built the frontend scaffold, T02 refactored the Go server, T03 wired the CMake pipeline and ran the integration proof.

**T01 — Vite scaffold:** All 7 files written from scratch. Vite 8 was attempted but `@preact/preset-vite@2.10.3` caps its peer dep at `vite: "7.x"` — downgraded to Vite 7.3.1 (D050). The 2150-line monolith `web/index.html` was replaced with 10 lines of Vite entry HTML. `web/src/main.tsx` and `web/src/App.tsx` provide a minimal placeholder rendering `<div id="app-root">`. `@typescript-eslint/recommended` doesn't include `no-console` so it was added explicitly as `warn` — with `--max-warnings 0`, any warning is a build failure (D051). `"type": "module"` added to suppress ESM detection overhead.

**T02 — Go server refactor:** `main.go` changed from `//go:embed web/index.html` to `//go:embed all:web/dist`; `fs.Sub(content, "web/dist")` strips the embed prefix. `server.New()` signature changed from `[]byte` to `fs.FS`. The old `handleIndex`/`handleWorkspace`/`serveIndex` trio replaced with a single SPA handler: real files served via `http.FileServer`; everything else falls back to `index.html`. Both `/workspace` and `/workspace/` wired to the SPA handler — Go 1.22 method+path routes (API) take priority by mux specificity. One deviation: `/workspace/api/tasks` and `/workspace/api/sessions` were NOT using Go 1.22 patterns — they lived in the old manual dispatch. Re-registered them with wrapper closures (D052). `TestUnknownPath` updated from 404 → 200 (D053). All 4 `server.New()` call sites in `server_test.go` updated to `fstest.MapFS`.

**T03 — CMake + integration:** `frontend-build` custom target added to `CMakeLists.txt`; `add_dependencies(build frontend-build)` wires ordering. `add_dependencies(test frontend-build)` correctly omitted (D054). `make -C build build` confirmed: 33% → 66% → 100%, exit 0. Integration proof passed on port 7691: SPA returns HTML with `<div id="app">`, API returns valid JSON, trailing slash returns 200. Vite base path confirmed: `grep '/workspace/assets/' web/dist/index.html` finds the hashed asset. ESLint gate reconfirmed active.

## Verification

All checks passed:

- `cd web && npm run build` → exit 0 ✓
- `grep '/workspace/assets/' web/dist/index.html` → `/workspace/assets/index-BRM1Hsti.js` ✓
- `cd web && npm run lint` → exits 1 on `console.log` injection; exits 0 clean ✓
- `go test ./...` → all packages pass ✓
- `make -C build build` → exit 0 (33%→66%→100%) ✓
- `curl -s http://localhost:7691/workspace | grep '<div id="app">'` → match found ✓
- `curl -s http://localhost:7691/workspace/api/projects | python3 -m json.tool` → valid JSON ✓
- `curl -s -o /dev/null -w '%{http_code}' http://localhost:7691/workspace/` → 200 ✓

## Requirements Advanced

- R022 (Vite + TypeScript + Preact Build Pipeline) — Vite scaffold built, `npm run build` produces `web/dist/`, CMake pipeline wired; primary owner fulfilled
- R023 (Lint Enforcement) — ESLint 10 flat config with `--max-warnings 0`; gate confirmed active; `make build` inherits failure
- R026 (Go Embed Modernization) — `//go:embed all:web/dist` + `http.FileServer` + SPA fallback implemented and verified

## Requirements Validated

- R022 — `make build` exits 0 end-to-end; `npm run build` fails on deliberate ESLint warning; Vite base path `/workspace/assets/` confirmed in built HTML
- R023 — ESLint gate active: `console.log` injection → `npm run build` exits 1; clean code → exit 0
- R026 — SPA routing: `/workspace` → 200 HTML with `<div id="app">`; API: `/workspace/api/projects` → valid JSON (not intercepted); trailing slash: 200; asset paths: `/workspace/assets/` prefix confirmed

## New Requirements Surfaced

- none

## Requirements Invalidated or Re-scoped

- none

## Deviations

1. **Vite 8 → Vite 7.3.1**: D040 specified Vite 8; `@preact/preset-vite@2.10.3` peer dep caps at Vite 7.x. Recorded as D050.
2. **`no-console: warn` added to eslint.config.js**: Task plan assumed `@typescript-eslint/recommended` was sufficient for the gate — it omits `no-console`. Added explicitly. Recorded as D051.
3. **Legacy routes re-registered in New()**: Plan stated old `handleWorkspace` body was "dead code superseded by Go 1.22 routes" — incorrect for `/workspace/api/tasks` and `/workspace/api/sessions`. Re-registered with wrapper closures to avoid breaking 8 tests. Recorded as D052.
4. **`TestUnknownPath` updated to expect 200**: Not mentioned in plan. SPA routing is the correct new behavior; original test checked pre-SPA behavior. Recorded as D053.

## Known Limitations

- `web/index.html` (the former monolith location) has been replaced with a minimal Vite entry HTML. The actual vanilla JS app is gone from this file. The Playwright E2E suite will fail against the new binary because it expects the full app — this is expected and accepted; E2E green is S05's responsibility.
- npm must be in PATH when `cmake --build build` runs. On a deploy machine with a minimal PATH, this could fail silently. Documented as D055.
- The Preact app currently renders only a placeholder (`<h1>Workspace Manager</h1>`). Full components come in S03–S04.

## Follow-ups

- Migrate `/workspace/api/tasks` and `/workspace/api/sessions` to Go 1.22 method+path patterns and remove the wrapper-closure legacy registrations (D052 revisit tag).
- Add `parent_id` to POST task struct to eliminate the two-step subtask create pattern (D035 revisit tag).
- If `@preact/preset-vite` adds Vite 8 support, upgrade Vite (D050 revisit tag).
- Consider adding npm path explicitly in CMakeLists.txt or a deploy wrapper to fix D055 before any production deploy.

## Files Created/Modified

- `web/package.json` — expanded with build/dev/lint/e2e scripts; all Vite/Preact/TS/ESLint devDeps; `"type": "module"`
- `web/vite.config.ts` — created; `base: '/workspace/'`, `@preact/preset-vite`, `vite-plugin-checker`
- `web/tsconfig.json` — created; strict mode, `jsx: react-jsx`, `jsxImportSource: preact`, `include: ["src"]`
- `web/eslint.config.js` — created; ESLint 10 flat config with `no-console: warn`, `--max-warnings 0` in build script
- `web/index.html` — replaced 2150-line monolith with 10-line Vite entry HTML
- `web/src/main.tsx` — created; Preact render entry point
- `web/src/App.tsx` — created; placeholder component returning `<div id="app-root"><h1>Workspace Manager</h1></div>`
- `main.go` — `//go:embed all:web/dist`; `fs.Sub(content, "web/dist")`; `webFS fs.FS` passed to `server.New()`; `io/fs` import
- `internal/server/server.go` — `webFS fs.FS` struct field; `New()` takes `fs.FS`; SPA handler; legacy routes re-registered; `io/fs` import
- `internal/server/server_test.go` — all 4 `server.New()` call sites → `fstest.MapFS`; `testing/fstest` import; `TestUnknownPath` → 200
- `CMakeLists.txt` — `frontend-build` custom target; `add_dependencies(build frontend-build)`
- `.gsd/DECISIONS.md` — D050–D055 appended

## Forward Intelligence

### What the next slice should know
- The SPA handler in `server.go` serves `index.html` for ALL non-API `/workspace/*` paths including direct URL navigation. Components can use browser history API freely — page refresh will always return the app shell.
- Vite base path is `/workspace/` — all asset references in component code must use relative paths or Vite's `import.meta.env.BASE_URL`. Absolute paths starting with `/` will be correct at runtime (`/workspace/assets/...`).
- `web/src/` is the only directory in TypeScript scope (`include: ["src"]`). Files in `web/` root (vite.config.ts, eslint.config.js, playwright.config.ts) are intentionally excluded from tsc — this prevents type errors in config files.
- The `e2e` script in `web/package.json` runs Playwright against `:7690`. The E2E tests WILL fail against the placeholder — that's expected until S05 completes the full migration.

### What's fragile
- `web/dist/` is not committed (in .gitignore). A fresh checkout requires `npm run build` in `web/` before `go build .` will succeed. `make -C build build` handles this, but `go build .` alone will fail without dist/.
- The legacy route registrations in `server.go` (wrapper closures for `/workspace/api/tasks` and `/workspace/api/sessions`) are a technical debt island. They use different dispatch logic than the Go 1.22 method+path routes. Don't add new routes this way.
- `@preact/preset-vite` is pinned to `^2.10.3`. If npm resolves a newer version that adds Vite 8 peer dep support, the install could silently upgrade and break the build. Pin explicitly if this becomes a CI concern.

### Authoritative diagnostics
- `make -C build build 2>&1` — canonical build oracle; all three stages visible in output
- `curl -s http://localhost:7691/workspace | grep '<div id="app">'` — definitive SPA handler check
- `grep 'SPA fallback:' <server-log>` — if assets 404 and fall through the SPA handler, this log line appears; indicates Vite base path misconfiguration or asset path mismatch
- `cat web/dist/index.html` — ground truth for Vite base path in production build

### What assumptions changed
- "Old handleWorkspace body is dead code" — incorrect. Two legacy route handlers (`/workspace/api/tasks`, `/workspace/api/sessions`) lived inside the manual dispatch and were NOT registered as Go 1.22 patterns. Removing the dispatch without re-registering broke 8 tests. These routes must be explicitly preserved until migrated.
- "TestUnknownPath should return 404" — was correct pre-SPA, incorrect now. SPA routing intentionally serves `index.html` for unknown paths. The test was a guard against server crash (502), not a correctness assertion about path handling.
