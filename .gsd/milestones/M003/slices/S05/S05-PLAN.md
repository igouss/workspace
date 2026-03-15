---
estimated_steps: 6
estimated_files: 4
---

# S05: E2E Green + Final Verification

**Slice:** S05 — E2E Green + Final Verification
**Milestone:** M003

## Goal

Run every milestone verification gate explicitly, record the results, and write the final slice + milestone summaries. No code to write — the task list is a checklist, not a backlog.

## Demo

`npx playwright test --reporter=line` shows `16 passed`; `npm run build` exits 0 with zero output from `grep -E 'error|warning'`; deliberate `console.log` injection causes `npm run build` to exit 1; `go test -count=1 ./...` shows `ok` (no `(cached)`); `cmake --build build` exits 0 end-to-end.

## Must-Haves

- All 16 Playwright E2E tests pass against the Preact app
- `npm run build` exits 0 with zero ESLint warnings and zero TypeScript errors
- `npm run build` exits 1 after injecting `console.log('debug')` into `src/main.tsx` (lint gate active); injection reverted immediately
- `go test -count=1 ./...` exits 0 with `ok` for all packages (not `(cached)`)
- `cmake --build build` exits 0 end-to-end (frontend → Go build → deploy)
- S05-SUMMARY.md written; milestone DoD checklist confirmed

## Proof Level

- This slice proves: final-assembly
- Real runtime required: yes (Playwright spins up Go server; cmake --build build runs deploy)
- Human/UAT required: no

## Observability / Diagnostics

- **Build gate**: `cat /tmp/build-out.txt` — full Vite + ESLint output; grep for `error|warning` to confirm zero output
- **Go test gate**: `go test -count=1 -v ./...` — per-test pass/fail lines; failures include stack trace
- **E2E gate**: Playwright `--reporter=line` writes pass/fail per test to stdout; on failure, trace files land in `web/test-results/`; `web/playwright-report/index.html` has full report
- **CMake pipeline**: `cmake --build build 2>&1` — each target (frontend-build, test, build, deploy) logs start/end; deploy step restarts systemd `workspace-manager` service; `systemctl status workspace-manager` shows live/failed post-deploy
- **Redaction**: No secrets in any gate output; Go binary path and port `:7690` are non-sensitive runtime signals
- **Failure artifacts**: If E2E fails, `web/test-results/` contains trace zips; if CMake fails, the failing target name and exit code identify the broken layer

## Verification

- `cd web && npm run build 2>&1 | grep -E 'error|warning'` — zero output
- `cd web && npx playwright test --reporter=line` — `16 passed`
- `go test -count=1 ./...` — `ok` for all packages, no `(cached)`
- `cmake --build build` — exits 0

## Tasks

- [x] **T01: Run all verification gates and write final summaries** `est:30m`
  - Why: S05 is verification-only. Every gate must be run explicitly (not from cache) to produce a trustworthy record. Writing the summaries closes the milestone.
  - Files: `.gsd/milestones/M003/slices/S05/S05-SUMMARY.md`, `.gsd/milestones/M003/M003-SUMMARY.md`
  - Do: Run each gate in order per the research recommendations. Record actual output. If any gate fails, that failure is the work — fix it before writing the summary. Kill any stale Go server on `:7690` before running E2E so Playwright starts a fresh one. Use `go test -count=1 ./...` (not plain `go test ./...`) to bypass the cache. Revert the deliberate lint injection immediately after confirming the gate fires. Do NOT restart the server with `cmake --build build` until E2E tests pass against the already-running or Playwright-started server.
  - Verify: All 5 gate commands exit with the expected codes listed in the verification section above.
  - Done when: All gates pass, S05-SUMMARY.md written, M003-SUMMARY.md written, milestone DoD checklist fully checked.

## Files Likely Touched

- `.gsd/milestones/M003/slices/S05/S05-SUMMARY.md`
- `.gsd/milestones/M003/M003-SUMMARY.md`
- `web/src/main.tsx` — temporary lint injection only; reverted before summary is written
