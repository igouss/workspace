# S05 — E2E Green + Final Verification — Research

**Date:** 2026-03-15

## Summary

S05 is a pure verification slice. All implementation work was completed in S01–S04. As of this research pass, every verification gate is already green: 16/16 Playwright E2E tests pass against the Preact app, `npm run build` is clean with zero ESLint warnings and zero TypeScript errors, `go test ./...` passes across all packages, and the deliberate warning injection gate fires correctly.

The only work S05 needs to do is run each verification step explicitly (not rely on cache), document the results, and write the final slice + milestone summaries. There is no code to write and no bugs to fix — the task list for S05 is a checklist, not a backlog.

One genuine risk exists: `go test ./...` caches results, so passing tests appear cached on re-run. The verification step must use `go test -count=1 ./...` to bypass the cache and prove the tests actually pass against the current binary, not a stale cached result. The `cmake --build build` target runs the full pipeline (frontend → tests → binary → deploy) in one shot and is the authoritative end-to-end proof.

## Recommendation

Run each verification gate explicitly and in order:
1. `cd web && npm run build` — must exit 0, zero output from `grep -E 'error|warning'`
2. Deliberate lint injection: append `console.log('debug')` to `src/main.tsx`, confirm `npm run build` exits non-zero, revert
3. `go test -count=1 ./...` — must show `ok` for all packages (not `(cached)`)
4. `cd web && npx playwright test --reporter=line` — must show `16 passed`
5. `cmake --build build` — the pipeline proof; must exit 0 end-to-end
6. Write S05-SUMMARY.md and update milestone DoD checklist

No implementation required. If any gate fails, that failure is the work.

## Don't Hand-Roll

| Problem | Existing Solution | Why Use It |
|---------|------------------|------------|
| Cache-busting Go tests | `go test -count=1 ./...` | Without `-count=1`, Go skips cached packages and the verification is meaningless |
| ESLint warning gate | `--max-warnings 0` already in `web/package.json` `build` script | Already wired; just run `npm run build` |
| Full pipeline proof | `cmake --build build` in repo root | Runs frontend-build → test → go build → deploy in dependency order; one command proves the whole chain |

## Existing Code and Patterns

- `web/package.json` — `build` script: `vite build && eslint --max-warnings 0 src`; `e2e` script: `playwright test`. Both wired correctly. Run from `web/` directory, not repo root (no `package.json` at root).
- `web/playwright.config.ts` — `webServer.reuseExistingServer: !process.env.CI`; uses `go run .` to start the server against the built embed. For verification, let it start fresh (kill any running server on `:7690` first).
- `web/tsconfig.json` — strict mode, `ESNext.Disposable` in lib (required by `@preact/signals` 2.x, D056). Clean now.
- `web/eslint.config.js` — ESLint 10 flat config, `@typescript-eslint/recommended` + `no-console: warn` (D051). Clean now.
- `CMakeLists.txt` — `frontend-build` → `build` dependency chain. `deploy ALL` depends on `build`. `cmake --build build` triggers the full chain including `systemctl --user restart workspace-manager`.
- `web/dist/index.html` — 10-line Vite output; assets at `/workspace/assets/index-*.js` and `/workspace/assets/index-*.css`. Correct base path confirms D044.
- `web/index.html` — 10-line Vite entry point; monolith content absent since S02. Confirms milestone DoD.
- `web/src/` — 1,673 total lines across 20 files; largest component is `TaskModal.tsx` at 183 lines (within R025 ~200 line cap); `useDragDrop.ts` at 172 lines.

## Constraints

- `npm run build` must be run from `web/` directory — no `package.json` at repo root; running from root returns ENOENT.
- `go test ./...` covers all sub-packages but not the root package (which only has `main.go` + embed directive) — this is by design (D054).
- The `cmake --build build` target runs `systemctl --user restart workspace-manager` as its final step (the `deploy ALL` target) — this will restart the live service. Acceptable on this machine; note it if running in a constrained environment.
- Playwright `webServer.reuseExistingServer: true` (non-CI default) means if the Go server is already running on `:7690`, the E2E runner reuses it. The running server serves `web/dist/` from the Go embed, so it always serves the last-built Preact app. If a stale binary is running, kill it first.
- TypeScript strict mode (`noImplicitAny`, `strictNullChecks`) is active. Any accidental `any` or null-unsafe access would have already failed the build — the current clean state means the codebase is genuinely typed.

## Common Pitfalls

- **Running npm from repo root** — `npm run build` from `/home/elendal/IdeaProjects/workspace/` fails with ENOENT. Always `cd web` first or use `npm --prefix web run build`.
- **Stale Go test cache** — `go test ./...` shows `(cached)` for all packages if nothing changed. Use `go test -count=1 ./...` to force a real run for the verification record.
- **Stale server serving old embed** — if a Go binary built before S04 changes is running on `:7690`, E2E tests run against the old app. Kill the server before running E2E, or let Playwright's `webServer` start a fresh one.
- **Deliberate warning injection test** — after confirming the build fails, the revert step is critical: `git checkout web/src/main.tsx`. Leaving `console.log` in place would break the milestone's clean-build guarantee.
- **cmake --build build runs deploy** — the `deploy ALL` target restarts the systemd service. This is the correct behavior for this machine but worth noting for the log.

## Open Risks

- None blocking. The codebase is clean, tests are green, and the pipeline is wired. S05 is a checklist execution, not a problem-solving exercise. If something surfaces during the explicit verification run (e.g. a flaky E2E test, a transient SSE timing issue), that is the work — but no evidence suggests any such issue exists.

## Skills Discovered

| Technology | Skill | Status |
|------------|-------|--------|
| Playwright | none found via `npx skills find` | none installed |
| Vite + TypeScript | none directly relevant | none installed |

No skills needed — S05 is shell commands and writing a summary doc.

## Current Verification State (observed during research)

```
# Build clean
cd web && npm run build
→ exits 0; zero output from grep -E 'error|warning'
→ dist/assets/index-D-iEVpm3.js (42.03 kB)
→ dist/assets/index-CepWqh2U.css (13.31 kB)

# Deliberate warning injection gate
echo "console.log('debug')" >> web/src/main.tsx && cd web && npm run build
→ exits 1; "ESLint found too many warnings (maximum: 0)"
→ lint gate confirmed active
→ git checkout web/src/main.tsx (reverted)

# E2E suite against Preact app
cd web && npx playwright test --reporter=line
→ 16 passed (4.6s)
→ test-results/.last-run.json: {"status":"passed","failedTests":[]}

# Go tests
go test ./... (cached)
→ ok for all 6 test packages; no failures

# Full CMake pipeline
cmake --build build
→ frontend-build (npm run build) exits 0
→ test target (go test ./...) exits 0
→ build target (go build) exits 0
→ deploy target (systemctl restart) exits 0

# web/index.html confirms Vite entry point (monolith gone)
→ 10 lines; no inline JS; no CSS; just <div id="app"> + module script

# dist/index.html confirms correct base path
→ /workspace/assets/index-D-iEVpm3.js ✓
→ /workspace/assets/index-CepWqh2U.css ✓

# Component line counts — all within R025 ~200 line cap
→ TaskModal.tsx: 183 lines (largest)
→ useDragDrop.ts: 172 lines
→ All others: ≤ 127 lines
```

All milestone DoD criteria are already satisfied. S05 execution is: run with `-count=1`, record results, write summary.

## Sources

- Observed directly: `web/test-results/.last-run.json`, `cmake --build build` output, `npm run build` output, `go test ./...` output
- `web/playwright.config.ts` — webServer config, baseURL, test dir
- `web/package.json` — build/e2e script definitions
- `CMakeLists.txt` — pipeline dependency chain
- `.gsd/DECISIONS.md` — D040–D055 (M003 decisions), D056 (ESNext.Disposable), D057–D062 (S03/S04 decisions)
- S04-SUMMARY.md — forward intelligence; all 16 E2E tests confirmed passing after S04
