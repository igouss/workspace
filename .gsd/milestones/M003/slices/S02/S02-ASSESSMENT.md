---
id: S02-ASSESSMENT
slice: S02
milestone: M003
assessed_at: 2026-03-15
verdict: roadmap_sound — minor corrections applied
---

# S02 Post-Slice Roadmap Assessment

## Summary

Roadmap is sound. Three cosmetic corrections applied; no slice reordering, no scope changes, no new risks.

## Success Criteria Coverage

All 6 milestone success criteria remain covered:

- E2E tests pass against Preact app → S05 ✓
- `npm run build` exits non-zero on ESLint/TS error → proved in S02, maintained through S03–S05 ✓
- `make build` fails if frontend build fails → proved in S02 ✓
- Go binary embeds `web/dist/`, SPA routing correct → proved in S02 ✓
- Visual design pixel-identical → S05 (E2E behavioral parity) ✓
- `go test ./...` passes throughout → ongoing responsibility of S03–S05 ✓

No criterion is unowned. Coverage check passes.

## Risks Retired

- **Go embed + SPA routing** — retired in S02 as planned. Verified: `make build` exits 0, `/workspace` returns HTML, API unaffected, trailing-slash 200.
- **Vite base path** — retired in S02 as planned. Verified: `grep '/workspace/assets/' web/dist/index.html` confirms correct prefix.

Remaining open risks (SSE cleanup, drag-drop parity) are correctly assigned to S04. No change needed.

## Concrete Corrections to Roadmap

Three literal inaccuracies fixed — all cosmetic, none change scope or slice ordering:

1. **`web/index.html` deletion language** — S03 said "vanilla JS `index.html` is deleted"; S05 boundary said "`web/index.html` deleted — monolith gone". Both are wrong: `web/index.html` was *replaced* in S02 with a 10-line Vite entry HTML. The monolith content is gone; the file must persist as Vite's HTML shell. Milestone DoD and S05 boundary updated to reflect this.

2. **`web/.eslintrc.cjs` → `web/eslint.config.js`** — S02 boundary map listed the legacy ESLint config filename. S02 actually produced an ESLint 10 flat config at `eslint.config.js`. Corrected in boundary map.

3. **S03 slice description** — removed the now-false "vanilla JS `index.html` is deleted" clause. The rest of S03's goal is unchanged.

## Requirement Coverage

No changes to requirement ownership or status. All requirements tracked in REQUIREMENTS.md remain correctly mapped:

- R022, R023, R026 — validated in S02, as recorded
- R025 — unmapped, still owned by S03 (correct)
- R024 — validated in S01, re-validation in S05 (correct)
- R001–R017 — must remain green through migration; no regression introduced in S02

## What the Remaining Slices Should Know

- The SPA fallback is live. Browser history API navigation works freely — page refresh always returns the app shell.
- `web/src/` is the TypeScript scope boundary. Config files at `web/*.ts` are intentionally outside tsc.
- Legacy route wrapper closures for `/workspace/api/tasks` and `/workspace/api/sessions` in `server.go` are a tech-debt island. Don't add new routes that way; S03+ should use Go 1.22 method+path patterns.
- `web/dist/` not committed. `make -C build build` handles dependency order; `go build .` alone fails without dist/.
- E2E tests will continue to fail until S05 — this is expected and accepted.
