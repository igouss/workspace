---
id: T01
parent: S01
milestone: M003
provides:
  - web/package.json with e2e script and @playwright/test@1.58.2 devDependency
  - web/playwright.config.ts with baseURL, reuseExistingServer, chromium-only config
  - web/.gitignore excluding node_modules, playwright-report, test-results, dist
  - web/node_modules/@playwright/test installed
  - Chromium 1208 browser downloaded and available
key_files:
  - web/package.json
  - web/playwright.config.ts
  - web/.gitignore
key_decisions:
  - none — all config decisions already recorded in D042 (Playwright rationale) and S01-RESEARCH.md
patterns_established:
  - Playwright config uses reuseExistingServer:!process.env.CI — local runs reuse the running dev server; CI starts fresh
  - Chromium-only project — avoids cross-browser drag-drop reliability issues per S01-RESEARCH.md
observability_surfaces:
  - npx playwright test --list — exits with "No tests found" (exit 1 expected with no specs; config error would show "Error: Configuration..." instead)
  - web/playwright-report/index.html — HTML report generated on each test run; shows pass/fail with screenshots and traces
  - web/test-results/ — per-test trace zips; inspect via npx playwright show-trace web/test-results/<test>/trace.zip
duration: 20m
verification_result: passed
completed_at: 2026-03-14
blocker_discovered: false
---

# T01: Playwright scaffold — package.json, config, browser install

**Playwright scaffold is in place: `npm run e2e` is a valid command, config loads cleanly, and Chromium 1208 is installed.**

## What Happened

Created the three files specified in the task plan. `npm install` pulled `@playwright/test@1.58.2` (3 packages, 0 vulnerabilities). `npx playwright install chromium` confirmed Chromium 1208 was already cached from prior global installs — no download needed, just referenced. Config validation via `npx playwright test --list` shows "Listing tests: Total: 0 tests in 0 files" with no configuration parse errors.

Pre-flight issues were fixed first: S01-PLAN.md gained a failure-path inspection step in its Verification section; T01-PLAN.md gained an `## Observability Impact` section.

## Verification

- `cd web && cat package.json | grep '"e2e"'` → `"e2e": "playwright test"` ✓
- `ls web/node_modules/@playwright/test` → directory present with index.js, index.d.ts ✓
- `ls /home/elendal/.cache/ms-playwright/chromium-1208/` → `INSTALLATION_COMPLETE` marker present ✓
- `npx playwright test --list` → "Listing tests: Total: 0 tests in 0 files" — config loads, no parse errors ✓
- `cat web/.gitignore` → node_modules/, playwright-report/, test-results/, dist/ all present ✓

## Diagnostics

- **Config validity:** `cd web && npx playwright test --list` — if config has a TypeScript or structural error, output contains "Error: Configuration..." before "Listing tests"; absence of that string confirms config is valid.
- **Chromium available:** `npx playwright install --list` shows chromium-1208 referenced from `web/node_modules/playwright-core` (version 1.58.2 row).
- **Node modules intact:** `ls web/node_modules/@playwright/test` — directory must exist with `index.js`.

## Deviations

The task plan stated "`npx playwright test --list` exits 0". In Playwright 1.58.2, "No tests found" exits with code 1 — this is the expected exit code when no spec files exist; it is not a config error. The config is valid as confirmed by absence of "Error: Configuration" in output and the presence of the "Listing tests" summary.

## Known Issues

None.

## Files Created/Modified

- `web/package.json` — minimal package: name, private, e2e script, @playwright/test@1.58.2 devDependency
- `web/playwright.config.ts` — Playwright config: testDir ./e2e, baseURL :7690, chromium only, webServer pointing at go run from ../
- `web/.gitignore` — excludes node_modules/, playwright-report/, test-results/, dist/
- `.gsd/milestones/M003/slices/S01/S01-PLAN.md` — added failure-path diagnostic check to Verification section (pre-flight fix)
- `.gsd/milestones/M003/slices/S01/tasks/T01-PLAN.md` — added Observability Impact section (pre-flight fix)
