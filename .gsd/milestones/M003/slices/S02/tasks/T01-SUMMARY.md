---
id: T01
parent: S02
milestone: M003
provides:
  - web/dist/ built with hashed Preact assets at /workspace/assets/ paths
  - ESLint 10 flat config with no-console rule enforcing --max-warnings 0 gate
  - Vite 7.3.1 + @preact/preset-vite + vite-plugin-checker build pipeline
  - TypeScript strict config scoped to src/ only
key_files:
  - web/package.json
  - web/vite.config.ts
  - web/tsconfig.json
  - web/eslint.config.js
  - web/index.html
  - web/src/main.tsx
  - web/src/App.tsx
key_decisions:
  - Vite 7.3.1 used (not 8.0.0) — @preact/preset-vite@2.10.3 peer dep caps at vite 7.x (D050)
  - no-console: warn added to eslint.config.js — @typescript-eslint/recommended omits it; without it console.log injection produces 0 warnings and the gate is toothless (D051)
  - "type": "module" added to package.json — ESLint flat config uses ESM; without it node warns and adds performance overhead
patterns_established:
  - ESLint 10 flat config: tseslint.config(...tseslint.configs.recommended, { files, rules }) pattern
  - build script = vite build && eslint --max-warnings 0 src (type-check + lint combined)
  - tsconfig include: ["src"] scopes vite-plugin-checker away from vite.config.ts and playwright.config.ts
observability_surfaces:
  - npm run build 2>&1 — vite-plugin-checker prints TypeScript errors with file:line to stdout
  - npm run lint 2>&1 — ESLint prints violations with rule name and file:line
  - web/dist/index.html — inspect asset paths to verify Vite base path is /workspace/
duration: ~25m
verification_result: passed
completed_at: 2026-03-15
blocker_discovered: false
---

# T01: Vite + TypeScript + Preact scaffold

**Frontend build system scaffolded: Vite 7.3.1 + Preact 10 + TypeScript strict; `npm run build` exits 0; `web/dist/` has hashed assets at `/workspace/assets/`; lint gate rejects `console.log` and passes clean code.**

## What Happened

Wrote all 7 files from scratch. `npm install` with Vite 8.0.0 failed immediately — `@preact/preset-vite@2.10.3` (the current latest) declares peer dep `vite: "2.x || 3.x || 4.x || 5.x || 6.x || 7.x"` and npm ERESOLVE'd. Downgraded to Vite 7.3.1 (latest Vite 7); install succeeded clean.

First build succeeded but lint passed on a `console.log` injection — `@typescript-eslint/recommended` doesn't include `no-console`. Added `'no-console': 'warn'` to the ESLint flat config's `src/**/*.{ts,tsx}` rule block. With `--max-warnings 0`, any warning becomes a build failure — so `warn` is sufficient and semantically cleaner than `error`.

Also added `"type": "module"` to `package.json` to silence the node ESM-detection overhead warning from eslint flat config parsing.

The 2150-line monolith `web/index.html` was replaced entirely with 10 lines of Vite entry HTML. `web/src/` created with `main.tsx` and `App.tsx` placeholder.

## Verification

All T01 checks passed:

- `cd web && npm run build` → exit 0 ✓
- `grep '/workspace/assets/' web/dist/index.html` → match found: `/workspace/assets/index-BRM1Hsti.js` ✓
- Inject `console.log('debug')` into App.tsx → `npm run lint` exits 1 with `no-console` warning ✓
- Revert → `npm run lint` exits 0 ✓
- `cd web && npx playwright test --list` → 16 tests listed, exit 0 (Playwright config still valid) ✓

Partial slice-level verification (T01 scope):
- `cd web && npm run build` exits 0 ✓
- `grep '/workspace/assets/' dist/index.html` succeeds ✓
- `cd web && npm run lint` fails on console.log injection; passes clean ✓
- `go test ./...` — deferred to T02 (server.go unchanged)
- `make -C build` — deferred to T03

## Diagnostics

- `cd web && npm run build 2>&1` — full build log; TypeScript errors appear inline from vite-plugin-checker
- `cd web && npm run lint 2>&1` — ESLint report; violations include file path, line, column, rule name
- `cat web/dist/index.html` — verify `/workspace/assets/` prefix on script src

## Deviations

1. **Vite 8 → Vite 7.3.1**: D040 specified Vite 8 but `@preact/preset-vite@2.10.3` peer dep caps at Vite 7.x. Downgraded to 7.3.1. Recorded as D050.

2. **`no-console: warn` added to eslint.config.js**: task plan said `tseslint.configs.recommended` is sufficient for the lint gate, but it doesn't include `no-console`. Added explicitly. Recorded as D051.

3. **`"type": "module"` added to package.json**: not in the task plan, but required to eliminate the ESM detection performance warning when eslint parses the flat config.

## Known Issues

None. E2E tests will fail against the new binary once T02 lands (expected — documented in S02-RESEARCH.md as an accepted condition; E2E green check is S05's responsibility).

## Files Created/Modified

- `web/package.json` — expanded with build/dev/lint scripts, Vite/Preact/TS/ESLint devDeps, "type": "module"
- `web/vite.config.ts` — created; base: '/workspace/', @preact/preset-vite, vite-plugin-checker
- `web/tsconfig.json` — created; strict, jsx: react-jsx, jsxImportSource: preact, include: ["src"]
- `web/eslint.config.js` — created; ESLint 10 flat config with no-console: warn
- `web/index.html` — replaced 2150-line monolith with 10-line Vite entry HTML
- `web/src/main.tsx` — created; Preact render entry point
- `web/src/App.tsx` — created; placeholder component returning <div id="app-root"><h1>Workspace Manager</h1></div>
- `.gsd/DECISIONS.md` — appended D050 (Vite version), D051 (no-console rule)
