# M003: Frontend Architecture Migration — Vite + TypeScript + Preact

**Vision:** Replace the 2150-line vanilla JS monolith (`web/index.html`) with a Vite + TypeScript + Preact build pipeline. Playwright E2E tests written against the current app become the migration safety net. Lint enforcement (ESLint + TypeScript strict, warnings = build failure) bakes quality gates into every build. Visual design stays identical — the E2E suite proves it.

## Success Criteria

- All Playwright E2E tests pass against the current vanilla JS app (S01) and pass again against the migrated Preact app (S05)
- `npm run build` in `web/` exits non-zero on any ESLint warning or TypeScript error
- `make build` (CMake) fails if the frontend build fails
- Go binary embeds `web/dist/` and serves it correctly; SPA routing serves `index.html` for all non-API `/workspace/*` paths
- Visual design is pixel-identical to pre-migration (enforced by E2E behavioral parity)
- `go test ./...` continues to pass throughout — no Go regressions

## Key Risks / Unknowns

- **Go embed + SPA routing** — `http.FileServer` with embedded FS needs a SPA fallback that doesn't intercept API routes; wrong routing = 404 on page refresh or asset 404s
- **Vite base path** — app lives at `/workspace/`, not `/`; if `base` is misconfigured all assets 404 silently
- **SSE cleanup in Preact** — `EventSource` must be torn down on project change; stale listeners accumulate silently and cause ghost updates
- **Drag-drop behavioral parity** — the vanilla JS drag logic is non-trivial (D022, D023); `e.stopPropagation()` in card.drop, empty-column handling, and midpoint PATCH must be preserved exactly

## Proof Strategy

- **Go embed + SPA routing** → retire in S02 by proving: `make build` succeeds, `/workspace` serves the Preact placeholder, `/workspace/api/projects` still returns JSON (API not intercepted), and page refresh on `/workspace` returns `index.html` (not 404)
- **Vite base path** → retire in S02 by checking asset URLs in built `index.html` start with `/workspace/`
- **SSE cleanup** → retire in S04 by verifying: switching projects closes the old `EventSource` and opens a new one; no duplicate events on the new project
- **Drag-drop parity** → retire in S04 by running drag-drop Playwright tests; PATCH before_id/after_id values match expected midpoint results

## Verification Classes

- Contract verification: `go test ./...` passes throughout; `npm run build` exit code on clean and dirty (deliberate warning) codebases
- Integration verification: Playwright E2E suite against running Go server; SPA routing manual check (page refresh, direct URL)
- Operational verification: `make deploy` runs frontend build → Go build → server restart; deployed app serves Preact correctly
- UAT / human verification: visual parity spot-check after S05; terminal maximize behavior requires real browser interaction

## Milestone Definition of Done

This milestone is complete only when all are true:

- All 5 slices are complete and their summaries written
- Playwright E2E suite passes green against the Preact app (not just against vanilla JS)
- `npm run build` is clean with zero ESLint warnings and zero TypeScript errors
- `make build` fails on a deliberate lint warning injection (verified once, then reverted)
- Go binary serves `web/dist/` correctly: assets resolve, SPA routing works, API routes unaffected
- `go test ./...` passes with no regressions
- `web/index.html` is the 10-line Vite entry point — the 2150-line monolith content is gone (replaced in S02, not a separate deletion step)

## Requirement Coverage

- Covers: R022, R023, R024, R025, R026
- Keeps validated: R001–R017 (all must remain green through migration)
- Leaves for later: R018, R019 (deferred — unchanged)
- Orphan risks: none

## Slices

- [x] **S01: Playwright E2E Test Suite** `risk:low` `depends:[]`
  > After this: `npm run e2e` runs 15+ Playwright tests against the vanilla JS app and reports all green — the safety net exists before any migration code is written

- [x] **S02: Vite Scaffold + Go Embed Change** `risk:high` `depends:[S01]`
  > After this: `make build` succeeds end-to-end (npm build → go build); navigating to `/workspace` serves a Preact placeholder; API routes still work; lint runs and fails on a deliberate warning; `web/index.html` is still present alongside the new scaffold

- [x] **S03: Core Layout Components** `risk:medium` `depends:[S02]`
  > After this: the full app layout renders from Preact — sidebar project list, project switching, session panel, kanban columns with cards, board header; `npm run e2e` kanban-render and project-switch tests pass

- [x] **S04: Modals, SSE, Drag-Drop, Terminal** `risk:high` `depends:[S03]`
  > After this: full interactivity works in Preact — task modal (all fields, save, delete), live SSE updates, drag-drop reorder and cross-column move, terminal toggle + maximize, archive toggle, subtask panel; all drag and modal E2E tests pass

- [x] **S05: E2E Green + Final Verification** `risk:low` `depends:[S04]`
  > After this: full Playwright E2E suite passes against the Preact app; `npm run build` is clean with zero warnings and zero TypeScript errors; `make build` fails on deliberate warning injection; `go test ./...` passes with no regressions; milestone is complete. Note: GSD viewer, agent panel, and all feature components were completed in S04 — S05 is verification-only.

## Boundary Map

### S01 → S02, S05

Produces:
- `web/e2e/` — Playwright test directory with `playwright.config.ts`
- `package.json` (in project root or `web/`) with `e2e` script: `playwright test`
- Test files covering: project list render, project switch, session create/delete, kanban board render (4 columns, cards with labels/badges), card open via click, card edit + save (PUT), quick-create form (POST), cross-column drag (status change), archive toggle, subtask count badge visible, SSE task update propagation (create in one tab, verify in another)
- Baseline: all tests pass against current vanilla JS server at `:7690`

Consumes:
- nothing (first slice — runs against existing app)

### S02 → S03, S04, S05

Produces:
- `web/package.json` — `{ scripts: { build, dev, lint, e2e } }`
- `web/vite.config.ts` — `base: '/workspace/'`, `outDir: 'dist'`, `vite-plugin-checker` for TypeScript
- `web/tsconfig.json` — strict mode, `noImplicitAny: true`, `strictNullChecks: true`
- `web/eslint.config.js` — ESLint 10 flat config with `@typescript-eslint` ruleset + `no-console: warn`
- `web/src/main.tsx` — Preact entry point (placeholder `<App />`)
- `web/src/App.tsx` — placeholder component
- `web/dist/` — built output (Vite-produced, committed to `.gitignore`)
- Updated `main.go` — `//go:embed all:web/dist` → `embed.FS webDist`
- Updated `internal/server/server.go` — `http.FileServer(http.FS(...))` for static assets; SPA fallback: serve `index.html` for non-API `/workspace/*`; `server.New()` signature change: takes `embed.FS` not `[]byte`
- Updated `CMakeLists.txt` — `frontend-build` custom target runs `npm run build` in `web/`; `build` depends on `frontend-build`
- Verified: `npm run build` fails on a deliberate ESLint warning; zero warnings on clean build

Consumes from S01:
- Playwright suite (runs in S05 to confirm parity)

### S03 → S04, S05

Produces:
- `web/src/types.ts` — `Project`, `Session`, `Task`, `Label`, `User` TypeScript interfaces matching API shapes
- `web/src/api.ts` — typed `fetch` wrappers: `getProjects()`, `getSessions()`, `createSession()`, `deleteSession()`, `getTasks()`, `createTask()`, `updateTask()`, `deleteTask()`, `repositionTask()`, `getLabels()`, `createLabel()`, `deleteLabel()`, `setTaskLabels()`
- `web/src/state.ts` — Preact signals: `activeProject`, `projects`, `tasks` (by column), `sessions`, `labels`, `users`, `showArchived`, `showGSD`
- `web/src/components/App.tsx` — root component, layout shell
- `web/src/components/Sidebar.tsx` — project list + tab bar (Board/GSD)
- `web/src/components/SessionPanel.tsx` — session CRUD + ttyd iframe link
- `web/src/components/BoardHeader.tsx` — project title, quick-create form, archive toggle button
- `web/src/components/KanbanBoard.tsx` — 4-column layout, empty-board state
- `web/src/components/KanbanColumn.tsx` — column header with count, card list, drag-over highlight
- `web/src/components/TaskCard.tsx` — card with title, label chips, assignee badge, due date badge, child count badge (▸ N), archived-card CSS, ▶ Run button

Consumes from S02:
- Vite + Preact scaffold, TypeScript config, ESLint

### S04 → S05

Produces:
- `web/src/components/TaskModal.tsx` — full detail modal: title input, status select, assignee picker, description textarea + live markdown preview, label chip toggle, due date input, Save (PUT) + Delete (DELETE) buttons; Escape closes
- `web/src/components/LabelManager.tsx` — label create form with color picker; label list with delete
- `web/src/components/SubtaskPanel.tsx` — subtask list with links, parent picker (cycle guard: excludes self + direct children), Add Subtask (POST + PUT two-step, D035), scroll-to-parent with flash animation
- `web/src/components/AgentPanel.tsx` — ▶ Run / ⟳ Running / Abort button, streaming log panel (agent_log SSE events), teal card border when running
- `web/src/components/GSDPanel.tsx` — sidebar GSD panel: file tree (expand/collapse dirs), structure panel (✓/○ per slice); sets `gsdSelectedFile` signal on file click (D059/D061)
- `web/src/components/GSDViewer.tsx` — markdown content pane in `#main`; reads `gsdSelectedFile` signal, loads via `getGSDFile()`, renders via `renderMarkdown()`; `← Board` back button
- `web/src/components/QuakeTerminal.tsx` — ttyd iframe; toggle button shows/hides; maximize overlay CSS position:fixed; tabIndex management
- `web/src/hooks/useSSE.ts` — `useEffect` hook: opens `EventSource` for active project, dispatches events to state signals, closes on project change or unmount; 2s reconnect on error
- `web/src/hooks/useDragDrop.ts` — native HTML5 drag events: `dragstart`, `dragover`, `drop` on TaskCard and KanbanColumn; within-column PATCH reorder (midpoint before_id/after_id); cross-column PUT status change; `e.stopPropagation()` in card.drop (D022); `data-task-id` on drag elements
- `web/src/lib/markdown.ts` — XSS-safe micro-renderer: headers, bold, italic, lists, code blocks, inline code (ported from vanilla JS)

Consumes from S03:
- All types, api, state signals, TaskCard (drag source), KanbanColumn (drag target)

### S05 — Final Verification

Produces:
- All Playwright E2E tests passing against the Preact app (was: passing against vanilla JS in S01)
- Zero ESLint warnings, zero TypeScript errors in `npm run build`
- `web/index.html` remains as the Vite entry point (10-line shell) — monolith content already gone since S02
- Verified: `make build` fails on deliberate warning injection
- Verified: `go test ./...` passes with no regressions

Consumes from S01:
- Playwright test suite (re-run against Preact app)

Consumes from S04:
- All components — GSDPanel, GSDViewer, AgentPanel, TaskModal, SSE hook, drag-drop hook, lib/markdown.ts
