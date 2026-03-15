---
id: T03
parent: S02
milestone: M003
provides:
  - CMakeLists.txt frontend-build target: `npm run build` in web/ runs before go build
  - add_dependencies(build frontend-build) wires the pipeline
  - Integration verified: SPA routing, API JSON, trailing-slash 200, Vite base path
key_files:
  - CMakeLists.txt
key_decisions:
  - add_dependencies(test frontend-build) NOT added — go test ./... skips root main package so embed never fires during testing; adding it would unnecessarily slow tests
  - frontend-build placed before build in CMakeLists.txt for clarity but CMake dependency resolution handles ordering
patterns_established:
  - CMake pipeline pattern: add_custom_target(frontend-build COMMAND npm run build WORKING_DIRECTORY ${SOURCE_DIR}/web) + add_dependencies(build frontend-build)
observability_surfaces:
  - cmake --build build stdout: "Building frontend" → "Running tests" → "Building workspace-manager" (ordering visible)
  - Go server logs each request path; SPA fallback logs are emitted for non-asset /workspace/* paths
  - curl -v http://localhost:7691/workspace reveals Content-Type: text/html; curl -v http://localhost:7691/workspace/assets/*.js reveals Content-Type: application/javascript
duration: 10m
verification_result: passed
completed_at: 2026-03-15
blocker_discovered: false
---

# T03: CMake pipeline + integration verification

**`frontend-build` CMake target added; `make -C build` exits 0 end-to-end with npm build → go test → go build; all three S02 proof contracts verified by curl.**

## What Happened

Added a `frontend-build` custom target to `CMakeLists.txt` that runs `npm run build` in `web/` with a "Building frontend" comment. Added `add_dependencies(build frontend-build)` after the existing `add_dependencies(build test)`. No other changes to the file — deploy target and structure preserved intact.

Ran `cmake -B build -S .` then `make -C build build`. CMake output confirmed the pipeline order: "Building frontend" (33%) → "Running tests" (66%) → "Building workspace-manager" (100%), all exit 0.

Started the binary on port 7691 (non-conflicting) and ran all three integration checks. All passed. Killed the server cleanly.

Also re-confirmed the ESLint gate (T01 concern): injecting `console.log("debug")` into `App.tsx` causes `npm run lint` to exit 1 with "ESLint found too many warnings (maximum: 0)". Clean code exits 0. Gate is active.

## Verification

**CMake pipeline:**
```
make -C build build
# [ 33%] Building frontend (npm run build in web/)
# [ 66%] Running tests (go test ./...)
# [100%] Building workspace-manager (go build .)
# EXIT:0
```

**Integration contracts (port 7691):**
```
curl -s http://localhost:7691/workspace | grep '<div id="app">'   # exits 0 — SPA_OK
curl -s http://localhost:7691/workspace/api/projects | python3 -m json.tool  # valid JSON — API_JSON_OK
curl -s -o /dev/null -w '%{http_code}' http://localhost:7691/workspace/      # 200
```

**Vite base path:**
```
grep '/workspace/assets/' web/dist/index.html
# <script type="module" crossorigin src="/workspace/assets/index-BRM1Hsti.js"></script>
```

**ESLint gate:**
```
# inject console.log → npm run lint exits 1 (1 warning, max 0)
# clean code → npm run lint exits 0
```

## Diagnostics

- `make -C build build 2>&1` — CMake output shows sub-target order; if npm fails, CMake exits before go build runs
- `curl -v http://localhost:7691/workspace` — `Content-Type: text/html` confirms SPA handler active
- `curl -v http://localhost:7691/workspace/assets/index-BRM1Hsti.js` — `Content-Type: application/javascript` confirms FileServer active
- If binary is stale after npm build failure: `ls -la workspace-manager` shows old mtime; re-run `make -C build build`

## Deviations

None. Plan executed exactly as specified. `add_dependencies(test frontend-build)` correctly omitted per plan constraint.

## Known Issues

- `npm` must be in PATH when `cmake --build build` runs — dev machine concern only; deploy environment (systemd) would need PATH explicitly set in the unit file if ever used. Documented in DECISIONS.md.

## Files Created/Modified

- `CMakeLists.txt` — `frontend-build` custom target added; `add_dependencies(build frontend-build)` added
- `.gsd/milestones/M003/slices/S02/tasks/T03-PLAN.md` — `## Observability Impact` section added (pre-flight fix)
