---
estimated_steps: 5
estimated_files: 3
---

# T01: Playwright scaffold — package.json, config, browser install

**Slice:** S01 — Playwright E2E Test Suite
**Milestone:** M003

## Description

Create the minimal Playwright scaffold that makes `npm run e2e` a valid, runnable command. This is pure infrastructure — no test files yet. S02 will expand `web/package.json` with the full Vite build setup; this task keeps it intentionally minimal so the two concerns don't collide.

Key config decisions driven by S01-RESEARCH.md:
- `baseURL: 'http://localhost:7690'` — tests navigate to `/workspace?project=workspace`, never to `/`
- `reuseExistingServer: !process.env.CI` — locally reuses the running dev server; CI starts fresh
- Chromium only — `--project chromium` avoids cross-browser drag-drop reliability issues
- `outputDir: './test-results'` — keeps artifacts out of `web/` root

## Steps

1. Create `web/package.json` — name `workspace-manager-web`, private, scripts `{ "e2e": "playwright test" }`, devDependencies `{ "@playwright/test": "1.58.2" }`
2. Run `cd web && npm install` — installs `@playwright/test` into `web/node_modules/`
3. Run `cd web && npx playwright install chromium` — downloads Chromium browser for Playwright (may already be cached from gsd-pi install)
4. Create `web/playwright.config.ts` — `testDir: './e2e'`, `outputDir: './test-results'`, `reporter: [['list'], ['html', { open: 'never' }]]`, `use: { baseURL: 'http://localhost:7690' }`, `projects: [{ name: 'chromium', use: { ...devices['Desktop Chrome'] } }]`, `webServer: { command: 'go run . -port 7690', url: 'http://localhost:7690/workspace', reuseExistingServer: !process.env.CI, cwd: '../', timeout: 60000 }`
5. Create `web/.gitignore` with entries: `node_modules/`, `playwright-report/`, `test-results/`, `dist/` (anticipating S02)

## Must-Haves

- [ ] `web/package.json` exists with `"e2e": "playwright test"` script and `"@playwright/test": "1.58.2"` devDependency
- [ ] `web/node_modules/@playwright/test` exists after `npm install`
- [ ] Chromium browser downloaded and available to Playwright
- [ ] `web/playwright.config.ts` loads without error — `npx playwright test --list` exits 0
- [ ] `web/.gitignore` excludes `node_modules/`, `playwright-report/`, `test-results/`

## Verification

- `cd web && npx playwright test --list` exits 0 (prints "No tests found" — expected, no spec files yet)
- `cd web && cat package.json | grep '"e2e"'` shows the script
- `cd web && node -e "require('./playwright.config.ts')"` — or `npx tsc --noEmit playwright.config.ts` confirms config is valid TypeScript

## Observability Impact

- **New diagnostic surface:** `cd web && npx playwright test --list` — exits 0 and prints "No tests found" once config loads; exits non-zero with a config parse error if `playwright.config.ts` is broken.
- **Failure state inspection:** If `npm install` fails, `web/node_modules/` will be absent or incomplete — check with `ls web/node_modules/@playwright/test`. If Chromium install fails, `npx playwright install chromium` exits non-zero and prints download progress to stderr — re-run to complete.
- **Config validation:** `cd web && npx tsc --noEmit playwright.config.ts` surfaces TypeScript type errors in the config without running tests.
- **Future agent entry point:** After this task, downstream agents can verify the scaffold is intact by running `cd web && npx playwright test --list` (must exit 0) before writing any spec files.

## Inputs

- `web/index.html` — confirms `web/` is the correct home for all frontend tooling
- S01-RESEARCH.md — `baseURL`, `reuseExistingServer`, Chromium-only rationale, CI command guidance

## Expected Output

- `web/package.json` — minimal Playwright package definition
- `web/playwright.config.ts` — fully configured Playwright config ready for spec files
- `web/.gitignore` — excludes build/test artifacts
- `web/node_modules/` — installed (not committed)
