---
estimated_steps: 8
estimated_files: 7
---

# T01: Vite + TypeScript + Preact scaffold

**Slice:** S02 — Vite Scaffold + Go Embed Change
**Milestone:** M003

## Description

Creates the complete frontend build system from scratch: installs Vite 8, Preact 10, TypeScript strict, ESLint 10 flat config, and the required plugins; replaces the 2150-line `web/index.html` monolith with a minimal Vite entry HTML; writes placeholder `main.tsx` and `App.tsx`; and produces a clean `web/dist/` build. The lint quality gate (`--max-warnings 0`) is verified to fail on a deliberate warning injection and pass on clean code.

Key constraints from research:
- ESLint 10 flat config only — use `eslint.config.js`, NOT `.eslintrc.cjs` (ESLint 10 removed legacy format)
- `eslint-plugin-preact` 0.1.0 is incompatible with ESLint 9/10 — skip it
- `@preact/preset-vite` is required for JSX transform — without it every TSX file needs `import { h } from 'preact'`
- `vite-plugin-checker` TypeScript mode spawns `tsc --noEmit` separately — scope it to `src/` via tsconfig `include`
- `tsconfig.json` must set `"jsx": "react-jsx"` AND `"jsxImportSource": "preact"` for Preact automatic transform
- `base: '/workspace/'` in vite.config — trailing slash required; without it assets 404

## Steps

1. Expand `web/package.json`: add `build` (`vite build && eslint --max-warnings 0 src`), `dev` (`vite`), `lint` (`eslint --max-warnings 0 src`) scripts; add devDependencies for `vite`, `@preact/preset-vite`, `preact`, `typescript`, `vite-plugin-checker`, `@typescript-eslint/eslint-plugin`, `@typescript-eslint/parser`; preserve existing `e2e` script and `@playwright/test` dep

2. Write `web/vite.config.ts`: import `preact` from `@preact/preset-vite` and `checker` from `vite-plugin-checker`; set `plugins: [preact(), checker({ typescript: true })]`; set `base: '/workspace/'`; set `build.outDir: 'dist'`

3. Write `web/tsconfig.json`: `compilerOptions` with `strict: true`, `noImplicitAny: true`, `strictNullChecks: true`, `jsx: "react-jsx"`, `jsxImportSource: "preact"`, `module: "ESNext"`, `moduleResolution: "Bundler"`, `target: "ES2020"`, `lib: ["ES2020", "DOM"]`; `include: ["src"]` — scopes `vite-plugin-checker` to src only, not vite.config.ts or playwright.config.ts

4. Write `web/eslint.config.js` (ESLint 10 flat config): import `tseslint` from `typescript-eslint`; export `tseslint.config(tseslint.configs.recommended)` targeting `src/**/*.{ts,tsx}`; do NOT import `eslint-plugin-preact`

5. Replace `web/index.html` with minimal Vite entry HTML: `<!DOCTYPE html><html lang="en"><head><meta charset="UTF-8"/><title>Workspace Manager</title></head><body><div id="app"></div><script type="module" src="/src/main.tsx"></script></body></html>` — monolith content gone, file path stays

6. Create `web/src/main.tsx`: `import { render } from 'preact'; import { App } from './App'; render(<App />, document.getElementById('app')!);`

7. Create `web/src/App.tsx`: minimal placeholder returning `<div id="app-root"><h1>Workspace Manager</h1></div>`

8. Run `npm install` in `web/`; run `npm run build`; inspect `web/dist/index.html` for `/workspace/assets/` paths; inject `console.log('debug')` into `App.tsx`, run `npm run lint` (expect non-zero exit), revert, run `npm run lint` (expect 0 exit)

## Must-Haves

- [ ] `web/package.json` has `build`, `dev`, `lint`, `e2e` scripts and all required devDependencies; existing `e2e` and `@playwright/test` preserved unchanged
- [ ] `web/vite.config.ts` sets `base: '/workspace/'`; uses `@preact/preset-vite` and `vite-plugin-checker({typescript: true})`
- [ ] `web/tsconfig.json` sets `strict: true`, `jsx: "react-jsx"`, `jsxImportSource: "preact"`, `include: ["src"]`
- [ ] `web/eslint.config.js` is ESLint 10 flat config; `lint` script uses `--max-warnings 0`
- [ ] `web/index.html` is a minimal Vite entry HTML — monolith content gone
- [ ] `web/src/main.tsx` and `web/src/App.tsx` exist and compile clean
- [ ] `npm run build` exits 0; `web/dist/index.html` references `/workspace/assets/` paths
- [ ] `npm run lint` exits non-zero on `console.log` injection; exits 0 on clean code

## Verification

- `cd web && npm run build` — must exit 0
- `grep '/workspace/assets/' web/dist/index.html` — must find at least one match
- Inject `console.log('debug')` into `App.tsx`; `cd web && npm run lint` — must exit non-zero; revert
- `cd web && npm run lint` after revert — must exit 0
- `cd web && npm run e2e -- --list` — must not error (Playwright config still valid)

## Observability Impact

- Signals added: `vite-plugin-checker` prints TypeScript errors to build stdout with file:line; ESLint prints lint violations with rule name and file:line
- How a future agent inspects this: `cd web && npm run build 2>&1` — full build log; `npm run lint 2>&1` — lint report
- Failure state exposed: if `vite-plugin-checker` picks up out-of-scope files (e.g., `playwright.config.ts`), TypeScript errors surface here — fix by tightening `tsconfig.json` `include`

## Inputs

- `web/package.json` — existing file with `e2e` script and `@playwright/test` dep (must be preserved)
- `web/.gitignore` — already excludes `dist/`; no change
- S02-RESEARCH.md — ESLint 10 flat config, package versions, tsconfig constraints, vite base path requirements

## Expected Output

- `web/package.json` — expanded with build/dev/lint scripts and Vite/Preact/TS/ESLint devDeps
- `web/vite.config.ts` — Vite config with correct base path and plugins
- `web/tsconfig.json` — TypeScript strict config scoped to `src/`
- `web/eslint.config.js` — ESLint 10 flat config
- `web/index.html` — minimal Vite entry HTML (monolith content replaced)
- `web/src/main.tsx` — Preact entry point
- `web/src/App.tsx` — placeholder component
- `web/dist/` — built output with hashed assets (gitignored)
