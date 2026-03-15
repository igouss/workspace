---
id: S02-UAT
parent: S02
milestone: M003
written: 2026-03-15
---

# S02: Vite Scaffold + Go Embed Change — UAT

**Milestone:** M003
**Written:** 2026-03-15

## UAT Type

- UAT mode: artifact-driven + live-runtime
- Why this mode is sufficient: All S02 proof contracts are verifiable by build output inspection and curl — no human browser interaction required. The SPA routing and API correctness checks are binary pass/fail with observable exit codes.

## Preconditions

1. `web/dist/` exists (produced by `npm run build` in `web/`). If absent, run `cd web && npm run build` first.
2. No process is listening on port 7691. Check: `lsof -i :7691` returns empty.
3. Working directory is `/home/elendal/IdeaProjects/workspace` for all commands.
4. `./workspace-manager` binary is fresh from the last `make -C build build`. If unsure: `make -C build build` re-runs everything.

## Smoke Test

```bash
cd web && npm run build && echo "BUILD_OK"
```
Expected: exit 0 with `BUILD_OK` printed. If this fails, nothing else will pass — stop and debug `npm run build` output.

## Test Cases

### 1. Vite base path — asset URLs rooted at `/workspace/assets/`

```bash
grep '/workspace/assets/' web/dist/index.html
```

1. Run the command above.
2. **Expected:** At least one line printed containing a script `src` attribute starting with `/workspace/assets/` (e.g., `src="/workspace/assets/index-BRM1Hsti.js"`). Exit code 0. If exit 1 (no match), Vite base path is misconfigured — check `vite.config.ts` `base` value.

---

### 2. ESLint lint gate — rejects `console.log`, passes clean code

```bash
# Step 1: inject a console.log
echo 'console.log("debug");' >> web/src/App.tsx
cd web && npm run lint 2>&1; echo "LINT_EXIT:$?"
# Step 2: revert
git checkout web/src/App.tsx
cd web && npm run lint 2>&1; echo "LINT_EXIT:$?"
```

1. Append `console.log("debug");` to `web/src/App.tsx`.
2. Run `npm run lint` from `web/`.
3. **Expected (dirty):** Exit code 1; stderr/stdout contains `no-console` and "ESLint found too many warnings (maximum: 0)".
4. Revert `App.tsx` to original (`git checkout web/src/App.tsx`).
5. Run `npm run lint` from `web/` again.
6. **Expected (clean):** Exit code 0; no warnings printed.

---

### 3. `go test ./...` — no regressions

```bash
go test ./... 2>&1
```

1. Run from project root.
2. **Expected:** All packages print `ok ...`; exit code 0. No `FAIL` lines. The root package (`workspace-manager`) prints `[no test files]` — this is correct (it uses embed, not test files).

---

### 4. `make -C build build` — full pipeline exit 0

```bash
make -C build build 2>&1
```

1. Run from project root.
2. **Expected:** Three stages visible:
   - `[ 33%] Building frontend` (npm build output)
   - `[ 66%] Running tests` (go test output)
   - `[100%] Building workspace-manager`
3. **Expected:** Final exit code 0. If npm fails, CMake exits before the Go build stage — check npm stderr in the output.

---

### 5. SPA routing — `/workspace` serves Preact placeholder HTML

```bash
./workspace-manager -port 7691 &
SERVER_PID=$!
sleep 0.5
curl -s http://localhost:7691/workspace | grep '<div id="app">'
echo "SPA_EXIT:$?"
kill $SERVER_PID
```

1. Start the binary on port 7691.
2. `curl` the `/workspace` path and grep for `<div id="app">`.
3. **Expected:** The grep finds the element; exit 0 with `SPA_EXIT:0`.
4. Kill the server.

---

### 6. API routes unaffected by SPA handler — `/workspace/api/projects` returns JSON

```bash
./workspace-manager -port 7691 &
SERVER_PID=$!
sleep 0.5
curl -s http://localhost:7691/workspace/api/projects | python3 -m json.tool
echo "API_EXIT:$?"
kill $SERVER_PID
```

1. Start the binary on port 7691.
2. `curl` the projects API endpoint and pipe to `python3 -m json.tool` for JSON validation.
3. **Expected:** Valid JSON printed (array of project objects); exit 0 with `API_EXIT:0`. If the SPA handler incorrectly intercepts API routes, `python3 -m json.tool` will fail because it receives HTML.
4. Kill the server.

---

### 7. SPA trailing slash — `/workspace/` returns 200

```bash
./workspace-manager -port 7691 &
SERVER_PID=$!
sleep 0.5
STATUS=$(curl -s -o /dev/null -w '%{http_code}' http://localhost:7691/workspace/)
echo "HTTP_STATUS:$STATUS"
kill $SERVER_PID
```

1. Start the binary on port 7691.
2. `curl` with `-w '%{http_code}'` to capture status code only.
3. **Expected:** `HTTP_STATUS:200`. If 404, the `/workspace/` route is not registered; check `server.go` for the `/workspace/` exact handler.
4. Kill the server.

---

### 8. SPA routing — page refresh on non-root path returns 200 + HTML

```bash
./workspace-manager -port 7691 &
SERVER_PID=$!
sleep 0.5
STATUS=$(curl -s -o /dev/null -w '%{http_code}' http://localhost:7691/workspace/some/deep/path)
echo "DEEP_PATH_STATUS:$STATUS"
kill $SERVER_PID
```

1. Start the binary on port 7691.
2. `curl` a deep non-API path (simulates SPA page refresh).
3. **Expected:** `DEEP_PATH_STATUS:200`. The SPA fallback serves `index.html` for all unmatched `/workspace/*` paths.
4. Kill the server.

## Edge Cases

### ESLint gate fires on TypeScript error (not just lint warning)

```bash
echo 'const x: string = 123;' >> web/src/App.tsx
cd web && npm run build 2>&1; echo "BUILD_EXIT:$?"
git checkout web/src/App.tsx
```

1. Append a TypeScript type error to `App.tsx`.
2. Run `npm run build`.
3. **Expected:** Exit non-zero; `vite-plugin-checker` prints a TypeScript error with file:line. The build fails before the ESLint step. Exit code non-zero confirms the type gate is active.
4. Revert `App.tsx`.

---

### Asset 404 does NOT fall through to SPA — returns 404 from FileServer

```bash
./workspace-manager -port 7691 &
SERVER_PID=$!
sleep 0.5
STATUS=$(curl -s -o /dev/null -w '%{http_code}' http://localhost:7691/workspace/assets/nonexistent-chunk.js)
echo "ASSET_MISS_STATUS:$STATUS"
kill $SERVER_PID
```

1. Request a non-existent asset path.
2. **Expected:** `ASSET_MISS_STATUS:404` from the FileServer (not 200 with HTML). The SPA fallback only triggers for paths that don't look like files — the SPA handler first attempts `webFS.Open(rel)` and falls back only if the path is absent. Asset paths are within `/workspace/assets/`; a missing asset returns 404 from `http.FileServer`, not the SPA fallback.
   - **Note:** If this returns 200 (HTML), the SPA fallback is too broad and will confuse the browser into treating missing JS as HTML.

---

### CMake fails if npm build fails (gate propagates)

```bash
# Inject a lint error
echo 'console.log("debug");' >> web/src/App.tsx
make -C build build 2>&1; echo "MAKE_EXIT:$?"
git checkout web/src/App.tsx
```

1. Inject `console.log("debug")` into `App.tsx`.
2. Run `make -C build build`.
3. **Expected:** CMake exits non-zero after the `frontend-build` target fails; the `go build` stage is never reached (stop at 33%).
4. Revert `App.tsx`.

## Failure Signals

- `npm run build` exits 0 but `grep '/workspace/assets/' web/dist/index.html` finds nothing → Vite base path is wrong; check `vite.config.ts`
- `curl http://localhost:7691/workspace/api/projects` returns HTML → SPA handler is intercepting API routes; check mux specificity in `server.go`
- `curl http://localhost:7691/workspace` returns 404 → SPA handler not registered; check `http.HandleFunc("/workspace", ...)` in `server.go`
- `go test ./...` shows FAIL → server.go change broke a test; run `go test ./internal/server/... -v` for the specific failure
- `make -C build build` shows `npm: command not found` → npm not in PATH for CMake invocation; check D055 mitigation options
- `npm run lint` exits 0 after injecting `console.log` → `no-console` rule missing from `eslint.config.js`

## Requirements Proved By This UAT

- R022 — `make build` exits 0; `npm run build` produces `web/dist/` with correct `/workspace/assets/` paths; CMake pipeline wired
- R023 — ESLint lint gate active: `console.log` injection → build fails; `--max-warnings 0` confirmed; TypeScript gate active (type error fails build)
- R026 — `//go:embed all:web/dist` serving verified: SPA routing (200 for all non-API paths), API not intercepted (JSON returned), trailing slash (200), deep path (200)

## Not Proven By This UAT

- Full app functionality (R001–R017, R025) — placeholder app has no real components; these are S03/S04/S05 concerns
- Playwright E2E suite green against Preact app — intentionally deferred to S05; tests WILL fail against the placeholder
- Visual parity — no visual output to compare; placeholder renders a single `<h1>` only
- SSE reconnect behavior (R010) — not present in placeholder
- Drag-drop behavioral parity (R007) — not present in placeholder

## Notes for Tester

- Port 7691 is used in all server tests to avoid conflict with any instance running on the default port 7690. If 7691 is in use, substitute another free port.
- `./workspace-manager` binary must match the source — always run `make -C build build` before server tests to ensure the embed is current.
- The `web/dist/` hash suffix in asset filenames (`index-BRM1Hsti.js`) is deterministic for unchanged source but will change when `App.tsx` or `main.tsx` are modified. The grep test only checks the `/workspace/assets/` path prefix, not the full filename — this is intentional.
- The SPA fallback for unknown paths is logged to server stdout as `"SPA fallback: <path> not found in webFS, serving index.html"`. This is useful when debugging asset 404s that incorrectly fall through.
- All tests in this UAT are automated (exit-code + curl). No browser needed for S02 verification.
