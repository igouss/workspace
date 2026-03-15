---
id: M003
provides:
  - Complete Vite + TypeScript + Preact frontend replacing 2150-line vanilla JS monolith
  - 16-test Playwright E2E suite covering all critical paths (project, tasks, modal, drag, SSE, labels, subtasks, terminal, GSD)
  - ESLint --max-warnings 0 + TypeScript strict build gate: any warning or error fails the build
  - Go embed modernized: all:web/dist + http.FileServer + SPA index.html fallback
  - CMake pipeline: frontend-build → test → build → deploy (systemd service restart)
  - All 17 pre-existing features (R001–R017) behaviorally identical in Preact as in vanilla JS
slices_completed:
  - S01: Playwright E2E Test Suite (16 tests, vanilla JS baseline green)
  - S02: Vite Scaffold + Go Embed Change (build pipeline, CMake, SPA routing, ESLint gate)
  - S03: Core Layout Components (types, api, state, sidebar, board, columns, cards)
  - S04: Modals, SSE, Drag-Drop, Terminal (full interactivity layer, all 16 E2E passing)
  - S05: E2E Green + Final Verification (all gates confirmed green)
verification_result: passed
completed_at: 2026-03-15
---

# M003: Frontend Architecture Migration — Vite + TypeScript + Preact

**Complete. All 5 slices done. 16 E2E tests pass. Build clean. CMake pipeline exits 0 through deploy. 2150-line monolith replaced.**

## Milestone Summary

M003 replaced the `web/index.html` vanilla JS monolith with a production-grade Vite + TypeScript + Preact application. Every feature present before migration remains behaviorally identical after — proven by a 16-test Playwright E2E suite written before any migration code was touched.

The migration executed in 5 slices over a clean dependency chain: S01 wrote the safety net (Playwright against vanilla JS), S02 stood up the build pipeline and Go embed changes, S03 ported the core layout, S04 added the full interactivity layer, and S05 ran every verification gate end-to-end and recorded the results.

## Definition of Done — Checklist

| DoD Criterion | Status |
|---------------|--------|
| All 5 slices complete and summaries written | ✅ S01–S05 complete |
| Playwright E2E suite passes green against Preact app | ✅ 16/16 passed (4.1s) |
| `npm run build` clean: zero ESLint warnings, zero TypeScript errors | ✅ exit 0, zero real findings |
| `npm run build` exits 1 on deliberate lint warning injection | ✅ exit 1 + "ESLint found too many warnings" |
| Go binary embeds `web/dist/`: assets resolve, SPA routing works, API routes unaffected | ✅ verified in S02; CMake pipeline confirms in S05 |
| `go test ./...` passes with no regressions | ✅ all 7 packages `ok`, exit 0 |
| `web/index.html` is 10-line Vite entry point — monolith content gone | ✅ since S02 |
| `cmake --build build` exits 0 through all targets including deploy | ✅ exit 0, deploy target fired |

## Slice Results

### S01: Playwright E2E Test Suite
- **Duration:** ~30m
- **Outcome:** 16 Playwright spec files covering all critical paths; all pass against vanilla JS baseline; `playwright.config.ts` with chromium-only, `reuseExistingServer: !CI`, `webServer` block starting `go run .`
- **Key files:** `web/package.json`, `web/playwright.config.ts`, `web/e2e/*.spec.ts` (16 files)

### S02: Vite Scaffold + Go Embed Change
- **Duration:** ~45m
- **Outcome:** Vite 7.3.1 + `@preact/preset-vite`; `base: '/workspace/'`; ESLint 10 flat config with `--max-warnings 0`; `vite-plugin-checker` for TypeScript; `server.New()` takes `fs.FS`; SPA handler serves `index.html` for non-API paths; `CMakeLists.txt` `frontend-build` target; all 4 `server.New()` call sites updated to `fstest.MapFS`
- **Key files:** `web/vite.config.ts`, `web/eslint.config.js`, `web/tsconfig.json`, `main.go`, `internal/server/server.go`, `CMakeLists.txt`

### S03: Core Layout Components
- **Duration:** ~60m
- **Outcome:** Full type system (`types.ts`), 14 typed API wrappers (`api.ts`), 8 Preact signals (`state.ts`), 640-line verbatim CSS port (`styles.css`), 7 layout components (App, Sidebar, SessionPanel, BoardHeader, KanbanBoard, KanbanColumn, TaskCard); 8 of 16 E2E tests passing after S03
- **Key files:** `web/src/types.ts`, `web/src/api.ts`, `web/src/state.ts`, `web/src/styles.css`, `web/src/components/*.tsx` (7 files)

### S04: Modals, SSE, Drag-Drop, Terminal
- **Duration:** ~95m (3 tasks)
- **Outcome:** TaskModal (always in DOM, all fields editable, save/delete/Escape), LabelManager, SubtaskPanel, AgentPanel, GSDPanel (file tree + structure accordion), GSDViewer (markdown pane), QuakeTerminal (#terminal-area, toggle, maximize), useSSE hook (6 event types, cleanup on project switch), useDragDrop hook (module-level drag state, card + column handlers, D022 stopPropagation), lib/markdown.ts (XSS-safe renderer); all 16 E2E tests passing
- **Key files:** `web/src/components/TaskModal.tsx`, `web/src/hooks/useSSE.ts`, `web/src/hooks/useDragDrop.ts`, `web/src/components/QuakeTerminal.tsx`, `web/src/lib/markdown.ts`, + 8 more

### S05: E2E Green + Final Verification
- **Duration:** ~15m
- **Outcome:** All 5 gates run explicitly and passed; S05-SUMMARY.md and M003-SUMMARY.md written; milestone DoD confirmed

## Gate Results (S05)

| Gate | Command | Result |
|------|---------|--------|
| Clean build | `cd web && npm run build` | ✅ exit 0, 0 warnings |
| Lint injection | inject `console.log`, `npm run build` | ✅ exit 1, "ESLint found too many warnings" |
| Go tests (cache-busted) | `go test -count=1 ./...` | ✅ 7/7 packages ok, exit 0 |
| E2E | `npx playwright test --reporter=line` | ✅ 16 passed (4.1s) |
| CMake pipeline | `cmake --build build` | ✅ exit 0, deploy target fired |

## Requirements Validated

| Requirement | Description | Status |
|-------------|-------------|--------|
| R022 | Vite + TypeScript + Preact build pipeline | ✅ |
| R023 | Lint enforcement: warnings = build failures | ✅ |
| R024 | Playwright E2E test suite, critical paths, green before and after migration | ✅ |
| R025 | Preact component architecture; no component > ~200 lines | ✅ |
| R026 | Go embed modernization: `all:web/dist` + `http.FileServer` + SPA serving | ✅ |
| R001–R017 | All pre-existing features behaviorally identical (proven by E2E suite) | ✅ |

## Key Architectural Decisions Made

| Decision | Choice | Rationale |
|----------|--------|-----------|
| D022 preserved | `e.stopPropagation()` in card.drop (first statement) | Prevents column drop from double-firing on card drop |
| D035 | Add-subtask two-step (POST task, then PUT parent_id) | `parent_id` not in POST struct — server limitation |
| D046 | focus-trap / double-ESC removed from scope | Pattern never implemented; would add complexity without value |
| D047 | Module-level `let` for drag state | Closure-local state disconnects across `dispatchEvent` on different DOM elements |
| D050 | Vite 7 pinned | `@preact/preset-vite` lacks Vite 8 peer dep support |
| D059 | GSDPanel in sidebar, GSDViewer in main | Layout contract requires tree-in-sidebar, content-in-main |
| D060 | Signal replace-not-mutate | `agentRunning.value = new Set([...])` triggers Preact re-render; mutation does not |
| D061 | `gsdSelectedFile` signal bridges GSDPanel → GSDViewer | No prop drilling across sidebar/main boundary |
| D062 | Ordered list pass before unordered in renderMarkdown | Prevents `1.` from matching unordered list regex |

## What's Fragile / Watch Points

- **`useDragDrop` DOM selector**: iterates `.task-card` within `.kanban-col` for position computation — wrapper div additions break this; drag tests are the guard
- **`useSSE` reconnect timer**: `closed` flag must be checked inside the timeout callback; any refactor hoisting `EventSource` outside `useEffect` breaks cleanup guarantee
- **`#modal-overlay` always in DOM**: must stay `style={{ display: task ? 'flex' : 'none' }}` — Playwright's `toBeHidden()` requires element existence; conditional render breaks E2E
- **Build gate grep false-positive**: `grep -E 'error|warning'` on npm build output hits `--max-warnings` in the script echo; use `grep -E '^\s*(error|warning):'` for real findings

## Forward Intelligence

### For the next milestone working on this codebase:

1. **Add `parent_id` to POST /tasks struct** (D035) — eliminates the two-step subtask workaround in SubtaskPanel; a single POST would suffice
2. **Migrate legacy `/workspace/api/tasks` and `/workspace/api/sessions` routes** (D052) — legacy routes still exist alongside project-scoped patterns; the dead code should be cleaned
3. **Upgrade `@preact/preset-vite` and Vite** (D050) — Vite 7 pinned due to peer dep; revisit when preset publishes Vite 8 support
4. **AgentPanel requires real `gsd` binary** — UI wiring complete; no E2E coverage for agent execution (validated separately in M002/S05 Go tests); future milestone can add E2E coverage if gsd binary is in PATH during CI
5. **renderMarkdown covers 6 core patterns** — nested lists, tables, blockquotes not rendered; sufficient for current usage but will need expansion if GSD markdown complexity grows
6. **E2E parallelism**: 16 tests run on 4 workers in 4.1s — fast; adding tests here is cheap; add specs for any new interactive features immediately rather than after-the-fact

### Observability surfaces inherited by future work:
- `document.getElementById('modal-overlay').style.display` — `'flex'`=open, `'none'`=closed
- `document.getElementById('terminal-area').className` — `'expanded'`/`'collapsed'`/`'expanded maximized'`
- `document.getElementById('gsd-panel').style.display` — `'block'` after `#tab-gsd` click
- `curl -N http://localhost:7690/workspace/api/projects/workspace/events` — live SSE stream
- `systemctl status workspace-manager` — deploy health after `cmake --build build`
- `cat /tmp/build-out.txt` — retained from last `npm run build` run
