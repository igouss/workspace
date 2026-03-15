---
estimated_steps: 6
estimated_files: 4
---

# T01: Run all verification gates and write final summaries

**Slice:** S05 — E2E Green + Final Verification
**Milestone:** M003

## Description

Run each milestone verification gate explicitly in order. All implementation was completed in S01–S04; this task is a checklist execution. Record actual output from each gate. If any gate fails, that failure is the work — fix it before writing summaries. Write S05-SUMMARY.md and M003-SUMMARY.md on confirmed green.

## Steps

1. **Kill stale server** — `pkill -f 'go run \.' || true; sleep 1` — ensures Playwright's `webServer` block starts a fresh Go binary that embeds the current `web/dist/`.

2. **Clean build gate** — `cd web && npm run build 2>&1 | tee /tmp/build-out.txt; grep -E 'error|warning' /tmp/build-out.txt && echo "FAIL: lint output present" || echo "PASS: zero warnings"` — must print `PASS`.

3. **Deliberate lint injection gate** — `echo "console.log('debug')" >> web/src/main.tsx && cd web && npm run build; echo "exit: $?"` — must exit non-zero with "ESLint found too many warnings". Then `git checkout web/src/main.tsx` immediately.

4. **Go test cache-busting gate** — `go test -count=1 ./...` from repo root — must show `ok` for all packages, no `(cached)`.

5. **E2E gate** — `cd web && npx playwright test --reporter=line` — must show `16 passed`. Playwright's `webServer` block starts `go run .` automatically; if it fails to start, the binary needs rebuilding first (`go build -o workspace-server . && ./workspace-server &`).

6. **Full pipeline gate** — `cmake --build build` from repo root — must exit 0 through all targets (frontend-build → test → build → deploy). This restarts the live systemd service as its final step.

7. **Write S05-SUMMARY.md** — fill in the standard summary frontmatter and body: what happened, gate results, requirements validated, files touched. No deviations expected; record any that surface.

8. **Write M003-SUMMARY.md** — fill in the milestone summary: all 5 slices complete, DoD checklist fully checked, forward intelligence for future milestones.

## Must-Haves

- [ ] `npm run build` exits 0, zero output from `grep -E 'error|warning'`
- [ ] `npm run build` exits 1 after `console.log` injection; injection reverted via `git checkout`
- [ ] `go test -count=1 ./...` shows `ok` for all packages (not `(cached)`)
- [ ] `npx playwright test --reporter=line` shows `16 passed`
- [ ] `cmake --build build` exits 0 end-to-end
- [ ] S05-SUMMARY.md written with all gate results recorded
- [ ] M003-SUMMARY.md written with milestone DoD checklist confirmed

## Observability Impact

- **What changes**: No runtime code changes; this task only runs gates and writes summary files
- **Signals produced**: All gate stdout/stderr captured to `/tmp/build-out.txt` (build) and terminal logs (Go test, E2E, CMake)
- **How to inspect post-task**: `cat /tmp/build-out.txt` for build output; `ls web/test-results/` for E2E failure artifacts; `systemctl status workspace-manager` for live deploy state after CMake pipeline
- **Failure visibility**: Any gate failure surfaces as non-zero exit code; E2E failures leave trace zips in `web/test-results/`; summary files will be absent if this task didn't complete
- **Redaction**: No secrets; all output is build/test diagnostic data

## Verification

- `cd web && npm run build 2>&1 | grep -E 'error|warning'` — zero output
- `cd web && npx playwright test --reporter=line` — last line: `16 passed`
- `go test -count=1 ./...` — all lines start with `ok`, none with `FAIL` or `(cached)`
- `cmake --build build` — exits 0

## Inputs

- `web/src/` — all S01–S04 components; clean build state from S04
- `web/e2e/` — Playwright test suite from S01; unchanged since S01
- `web/playwright.config.ts` — `webServer.reuseExistingServer: true` in non-CI; kill stale server first to force fresh start
- `CMakeLists.txt` — pipeline dependency chain: frontend-build → test → build → deploy ALL
- S04-SUMMARY.md — all 16 E2E tests confirmed passing; forward intelligence on fragile areas

## Expected Output

- `.gsd/milestones/M003/slices/S05/S05-SUMMARY.md` — gate results, verification record, milestone DoD confirmation
- `.gsd/milestones/M003/M003-SUMMARY.md` — milestone summary: all slices complete, DoD checklist, forward intelligence
