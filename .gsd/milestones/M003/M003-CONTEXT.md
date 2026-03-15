# M003: Frontend Architecture Migration — Context

**Gathered:** 2026-03-14
**Status:** Ready for planning

## Project Description

Workspace Manager frontend is currently a single `web/index.html` file — 2150 lines, 70KB — with all CSS, HTML, and vanilla JavaScript inline. Go embeds it at compile time as `[]byte` and the server writes it raw on every request. No module system, no types, no lint, no tests. Every frontend change requires `go build` + server restart.

This milestone replaces that monolith with a Vite + TypeScript + Preact build pipeline, backed by a Playwright E2E test suite that runs before migration starts and proves behavioral parity after it completes.

## Why This Milestone

The 2150-line monolith has hit the point where every change is a mine-field. No types means silent bugs. No components means every feature touches every other feature. No tests means no way to prove a change didn't break something. The migration is necessary to maintain the velocity of future feature work.

The timing is right: M001 and M002 are complete and validated. All 17 features are working. The API surface is stable. This is the clean window to migrate without disrupting active feature development.

## User-Visible Outcome

### When this milestone is complete, the user can:

- Use the app identically to pre-migration — every feature behaves the same, every pixel looks the same
- `npm run e2e` runs the Playwright suite and reports green for all critical paths
- `make build` fails immediately if any ESLint warning or TypeScript error is present

### Entry point / environment

- Entry point: browser at `http://<host>/workspace`
- Environment: Go binary serving `web/dist/` via embedded `http.FileServer`; CMake pipeline builds frontend then Go
- Live dependencies: running Go server at `:7690`, SQLite at `~/.local/share/workspace-manager/data.db`

## Completion Class

- Contract complete means: Playwright E2E suite passes; `npm run build` clean with zero warnings; `go test ./...` still passes
- Integration complete means: Go binary embeds `web/dist/`, serves it correctly, SPA routing works, SSE streams live updates, drag-drop persists, terminal toggle works
- Operational complete means: `make deploy` (CMake) runs frontend build before Go build; server restart serves new Preact app

## Final Integrated Acceptance

To call this milestone complete, we must prove:

- All Playwright E2E tests (written against vanilla JS in S01) pass against the Preact app
- `npm run build` exits non-zero on a deliberate ESLint warning injection, then returns to green when fixed
- Full user flow: open app, switch projects, create task, drag to column, open modal, edit, save — all working end-to-end in a real browser against the running Go server

## Risks and Unknowns

- **Go embed directory serving** — changing from `[]byte` write to `http.FileServer` with embedded FS is straightforward in Go, but the SPA fallback (serve `index.html` for all non-API `/workspace/*` paths) needs careful routing logic to avoid intercepting API calls
- **Vite base path** — app is served at `/workspace`, not `/`. Vite `base: '/workspace/'` must be set or all asset references break. This is the most likely failure mode in S02
- **SSE in Preact** — `EventSource` setup must happen in a `useEffect` (or signal `effect`) and clean up on project change. Missed cleanup = stale listeners accumulating, causing ghost updates
- **Drag-drop behavioral parity** — the vanilla JS drag implementation is complex (D022, D023). Porting to Preact must preserve exact behavior: `e.stopPropagation()` in card.drop, empty-column drop handling, before_id/after_id midpoint logic
- **focus-trap keyboard isolation** — the quake terminal's focus-trap div pattern (D027) works via DOM manipulation. In Preact this needs to live in a component that controls the div's `display` and `tabIndex` reactively
- **double-ESC timer** — `state.lastEscTime` (D028) and `state.termMaximized` (D029) are global mutable state in vanilla JS. In Preact signals these translate cleanly, but the timer logic must be ported exactly

## Existing Codebase / Prior Art

- `web/index.html` — the monolith being replaced; read the JS sections carefully before writing components; all behavior to preserve is documented here
- `main.go` — `//go:embed web/index.html` and `embed.FS`; the embed directive changes in S02
- `internal/server/server.go` — `indexHTML []byte` field + `handleIndex`/`handleWorkspace`; static serving changes in S02; API routes unchanged
- `CMakeLists.txt` — `build` target runs `go build`; gets `npm run build` prerequisite in S02
- `.gsd/DECISIONS.md` — D022–D035 document frontend patterns from M001/M002; read these before porting any feature

> See `.gsd/DECISIONS.md` for all architectural and pattern decisions — it is an append-only register; read it during planning, append to it during execution.

## Relevant Requirements

- R022 — Vite + TypeScript + Preact build pipeline (primary M003 target)
- R023 — Lint enforcement: warnings = build failures
- R024 — Playwright E2E test suite, critical paths, must be green before and after migration
- R025 — Preact component architecture; no component > ~200 lines
- R026 — Go embed modernization: `all:web/dist` directory + `http.FileServer` SPA serving
- R001–R017 — all must remain behaviorally identical through migration (E2E suite is the proof)

## Scope

### In Scope

- Replace `web/index.html` with Vite + TypeScript + Preact project under `web/`
- Playwright E2E test suite for all critical paths (written before migration)
- ESLint with `@typescript-eslint`, `--max-warnings 0` in build
- `vite-plugin-checker` for TypeScript type checking during build
- Go embed change: `//go:embed all:web/dist` + `http.FileServer` + SPA index.html fallback
- CMake: `npm run build` step before `go build`
- Visual design stays identical — same CSS, same layout, same colors, same behavior

### Out of Scope / Non-Goals

- No new user-facing features — this is a pure infrastructure migration
- No UI design changes — visual parity is enforced by E2E tests
- No backend API changes — the Go server API surface is untouched
- No Vitest unit tests for individual components (Playwright E2E is the testing strategy for this milestone)
- No server-side rendering

## Technical Constraints

- Vite `base` must be `/workspace/` — all asset paths in `index.html` are prefixed accordingly
- Go's `http.FileServer` strips the prefix before looking up files in embed.FS; use `fs.Sub(webDist, "web/dist")` to strip the embed path prefix
- `vite-plugin-checker` runs TypeScript in a separate process during `vite build` — required because Vite itself does not type-check, it just transpiles
- Native HTML5 drag events in Preact (not @dnd-kit or similar) — preserve exact D022 behavior
- `--max-warnings 0` flag in ESLint invocation ensures zero-warning policy

## Integration Points

- Go server (`internal/server/server.go`) — static file serving change, SPA routing
- CMake pipeline — `npm run build` prerequisite
- Playwright — configured against `:7690`, `webServer` config for test isolation

## Open Questions

- None — all architectural decisions made during discussion
