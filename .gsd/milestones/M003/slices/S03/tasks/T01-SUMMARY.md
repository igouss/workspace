---
id: T01
parent: S03
milestone: M003
provides:
  - "@preact/signals installed and importable"
  - "web/src/types.ts — all 7 TypeScript interfaces/types for API wire shapes"
  - "web/src/api.ts — 14 typed fetch wrappers + labelTextColor utility"
  - "web/src/state.ts — 8 module-level signals, loadProjects/switchProject/load* helpers"
  - "web/src/styles.css — 640-line verbatim CSS port from monolith, imported in main.tsx"
key_files:
  - web/src/types.ts
  - web/src/api.ts
  - web/src/state.ts
  - web/src/styles.css
  - web/src/main.tsx
  - web/tsconfig.json
key_decisions:
  - "labelTextColor returns '#111' (not '#000') — ported exactly from monolith which uses #111 for dark text"
  - "setTaskLabels is a thin wrapper over updateTask with label_ids — no separate PUT endpoint exists"
  - "tsconfig.json lib extended with ESNext.Disposable to satisfy @preact/signals-core type declaration"
  - "labelTextColor threshold is 140, not 128 — monolith uses 140; task plan description was wrong"
patterns_established:
  - "All API functions use a single req<T>() helper that throws on non-OK responses with status+body"
  - "state.ts guards all load* functions against activeProject.value === null"
  - "switchProject() is synchronous (sets signal + pushState) then fires async loads without await"
observability_surfaces:
  - "curl http://localhost:7690/workspace/api/projects — verify projects endpoint"
  - "browser console: import { projects, activeProject } from module to inspect signal values"
  - "req<T>() throws Error with status+body on API failures — visible in DevTools console"
duration: 25m
verification_result: passed
completed_at: 2026-03-15
blocker_discovered: false
---

# T01: Foundation — signals install, CSS port, types/api/state

**Wrote types.ts, api.ts, state.ts, and wired CSS import; fixed tsconfig for @preact/signals Disposable type; npm run build exits 0 with zero warnings.**

## What Happened

`@preact/signals` was already in `package.json` and installed. `styles.css` (640 lines) was also already present from prior work. The task was to write the three missing modules and wire the CSS import.

Added `import './styles.css'` to `main.tsx`. Wrote `types.ts` with 7 interfaces/types matching server.go JSON shapes exactly. Wrote `api.ts` with a `req<T>()` helper and all 14 fetch wrappers plus `labelTextColor()`. Wrote `state.ts` with 8 signals initialized at module load, `loadProjects()`/`switchProject()` and the four `load*()` helpers.

First `npm run build` failed: `@preact/signals-core` 2.x uses `Disposable` in its type declarations, which requires `ESNext.Disposable` in the TypeScript lib. Added that to `tsconfig.json`. Build then passed cleanly.

## Verification

```
cd web && npm run build         # exits 0, zero warnings, CSS bundle emitted (13.31 kB)
grep '@preact/signals' web/package.json          # "^2.8.2" present
grep 'labelTextColor' web/src/api.ts             # exported function present
grep 'activeProject' web/src/state.ts | head -5  # signal + URL init shown
grep -n 'console.log' web/src/api.ts web/src/state.ts  # no matches
```

All must-haves confirmed.

## Diagnostics

- `curl http://localhost:7690/workspace/api/projects` — verifies the projects endpoint this layer calls
- Browser DevTools → Console: `window.__signals = { projects, activeProject }` pattern to inspect live signal state after components import from state.ts
- All `req<T>()` failures surface as thrown `Error` with `"${status} ${statusText}: ${body}"` — visible in console and Playwright failure output

## Deviations

- **labelTextColor threshold**: Task plan says threshold 128, monolith uses 140. Used 140 to match monolith behavior exactly (plan description was wrong, instruction to "port exactly" was correct).
- **labelTextColor return for dark**: Task plan says `'#000'`, monolith returns `'#111'`. Used `'#111'` to match monolith.
- **tsconfig.json**: Added `"ESNext.Disposable"` to lib array — not in task plan but required for @preact/signals 2.x to typecheck.

## Known Issues

None.

## Files Created/Modified

- `web/src/types.ts` — created; 7 TypeScript interfaces/types for all API wire shapes
- `web/src/api.ts` — created; 14 typed fetch wrappers + labelTextColor utility, no console.log
- `web/src/state.ts` — created; 8 module-level signals, loadProjects/switchProject/load* helpers
- `web/src/main.tsx` — added `import './styles.css'` before App import
- `web/tsconfig.json` — added `"ESNext.Disposable"` to lib array for @preact/signals compatibility
