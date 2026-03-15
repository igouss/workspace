---
estimated_steps: 5
estimated_files: 1
---

# T03: CMake pipeline + integration verification

**Slice:** S02 — Vite Scaffold + Go Embed Change
**Milestone:** M003

## Description

Wires the CMake `frontend-build` target so that `make build` runs `npm run build` in `web/` before `go build`, then exercises the three proof contracts from the S02 roadmap proof strategy: SPA routing serves `index.html` for `/workspace`, API routes still return JSON, and built asset paths in `web/dist/index.html` start with `/workspace/assets/`.

The CMake change is minimal — one new custom target and one `add_dependencies` line. The real work here is the integration verification: starting the binary and confirming all three contracts with curl.

Key constraints:
- `add_dependencies(test frontend-build)` is NOT needed — `go test ./...` doesn't compile the root `main` package, so the embed directive never fires during testing
- Use a non-conflicting port (e.g., 7691) for integration verification if the real server is running on 7690
- `npm` must be in PATH when `cmake --build build` runs — this is a dev machine concern only; documented as a known deploy risk (CMake PATH)

## Steps

1. Add `frontend-build` custom target to `CMakeLists.txt`: `add_custom_target(frontend-build COMMAND npm run build WORKING_DIRECTORY ${SOURCE_DIR}/web COMMENT "Building frontend")`; add `add_dependencies(build frontend-build)` immediately after

2. Rebuild CMake (if needed): `cmake -B build -S .` then `make -C build` — must exit 0; watch output for `npm run build` running before `go build`

3. Start the built binary on a safe port: `./workspace-manager -port 7691 &`; wait for it to be ready; then verify the three contracts:
   - **SPA routing**: `curl -s http://localhost:7691/workspace | grep '<div id="app">'` — must exit 0
   - **API not intercepted**: `curl -s http://localhost:7691/workspace/api/projects` — must return valid JSON array (not HTML)
   - **Trailing slash SPA**: `curl -s -o /dev/null -w '%{http_code}' http://localhost:7691/workspace/` — must return `200`

4. Verify Vite base path: `grep '/workspace/assets/' web/dist/index.html` — must find at least one asset path starting with `/workspace/assets/`

5. Stop the test server; confirm the existing server on 7690 is unaffected if it was running

## Must-Haves

- [ ] `CMakeLists.txt` has `frontend-build` target running `npm run build` in `web/`
- [ ] `add_dependencies(build frontend-build)` — `build` depends on `frontend-build`
- [ ] `make -C build` exits 0 end-to-end (runs npm build then go build)
- [ ] `curl http://localhost:7691/workspace | grep '<div id="app">'` exits 0
- [ ] `curl http://localhost:7691/workspace/api/projects` returns JSON (not HTML)
- [ ] `curl http://localhost:7691/workspace/` returns HTTP 200
- [ ] `grep '/workspace/assets/' web/dist/index.html` finds at least one asset path

## Verification

- `make -C build` — exit 0 required; CMake output must show "Building frontend" comment before "Building workspace-manager"
- All three curl checks above
- `grep '/workspace/assets/' web/dist/index.html` — at least one match

## Inputs

- `CMakeLists.txt` — current build/test/deploy targets (must preserve deploy target and existing structure)
- `./workspace-manager` binary — built by T02; used for integration curl checks
- `web/dist/index.html` — built by T01; inspected for Vite base path correctness

## Observability Impact

- **CMake output**: `make -C build` emits "Building frontend" (from the `COMMENT` field) before "Building workspace-manager" — the ordering is the signal; a future agent can verify pipeline order from stdout
- **Binary startup**: the Go server logs each request path via `log.Printf`; SPA fallback for non-asset paths is logged at the server level — `grep "SPA fallback:"` in server output
- **Failure state**: if `npm run build` fails, CMake exits non-zero before `go build` runs — the Go binary on disk is then stale/missing and the integration curl checks will fail or return old content; this is the right failure mode (no silent partial builds)
- **Integration contracts**: three curl checks produce concrete exit codes and HTTP status — a future agent can re-run these to confirm the pipeline is healthy
- **Diagnostic surface**: `curl -v http://localhost:7691/workspace` reveals `Content-Type: text/html` for SPA; `curl -v http://localhost:7691/workspace/assets/index-*.js` reveals `Content-Type: application/javascript` for static assets

## Expected Output

- `CMakeLists.txt` — `frontend-build` target added; `build` depends on it
- Integration verification: documented passing curl results confirm all three S02 proof contracts
