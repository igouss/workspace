# S03: Core Layout Components — UAT

**Milestone:** M003
**Written:** 2026-03-15

## UAT Type

- UAT mode: artifact-driven (Playwright E2E + build verification)
- Why this mode is sufficient: All S03 deliverables are UI components exercised by 8 Playwright E2E tests running against the live Go server. The tests check real DOM selectors, API calls, and rendered state — no mocks, no stubs. Build verification confirms zero TypeScript errors and zero ESLint warnings.

## Preconditions

- Go server running at `:7690` (or `make -C build run` / `go run .` from project root)
- `npm install` already run in `web/`
- `npm run build` has been run to produce `web/dist/` (or use `cd web && npm run build`)
- The server must be serving the Preact build — restart server after `npm run build` if the binary was already running

## Smoke Test

Navigate to `http://localhost:7690/workspace` in a browser. You should see the sidebar with a project list (60+ repos) on the left. Clicking "workspace" in the list should activate the board with 4 columns. If neither appears, the server is still serving the old vanilla JS binary — rebuild and restart.

---

## Test Cases

### 1. Build passes clean with zero warnings

```bash
cd web && npm run build
```

1. Run `cd web && npm run build`
2. **Expected:** Exits 0. Output contains "18 modules transformed" and "✓ built". No lines containing "warning" or "error". CSS bundle ~13 kB, JS bundle ~28 kB.

---

### 2. Project list renders with "workspace" entry

1. Navigate to `http://localhost:7690/workspace`
2. Wait for page to load
3. **Expected:** `#project-list` exists in DOM. At least one `.project-item[data-name="workspace"]` element is visible. No "Workspace Manager" placeholder `<h1>` from the S02 stub.

---

### 3. Project switch activates kanban board with 4 columns

1. Navigate to `http://localhost:7690/workspace`
2. Click the `.project-item[data-name="workspace"]` entry in the sidebar
3. **Expected:**
   - URL updates to `http://localhost:7690/workspace?project=workspace`
   - `#board-project-title` shows "workspace"
   - 4 `.kanban-col` elements are present with `data-status` values: `planning`, `in_progress`, `testing`, `done`
   - Column headers show labels: "Planning", "In Progress", "Testing", "Done"
   - Each column has a `.col-count` badge

---

### 4. Kanban columns have correct status labels and counts

1. Navigate to `http://localhost:7690/workspace?project=workspace`
2. Inspect the 4 columns
3. **Expected:**
   - `.kanban-col[data-status="planning"] .kanban-col-header` contains "Planning"
   - `.kanban-col[data-status="in_progress"] .kanban-col-header` contains "In Progress"
   - `.kanban-col[data-status="testing"] .kanban-col-header` contains "Testing"
   - `.kanban-col[data-status="done"] .kanban-col-header` contains "Done"
   - Each column's `.col-count` matches the number of task cards rendered in that column

---

### 5. Quick-create form adds task to Planning column

1. Navigate to `http://localhost:7690/workspace?project=workspace`
2. Type a unique task title in `#task-title-input` (e.g., "UAT test task")
3. Submit `#task-create-form` (press Enter or click submit button)
4. **Expected:**
   - A new `.task-card` appears in `.kanban-col[data-status="planning"]` containing the title "UAT test task"
   - The `.col-count` badge in the Planning column increments by 1
   - `#task-title-input` is cleared after submit
   - `GET /workspace/api/projects/workspace/tasks` returns the new task

---

### 6. Session create and delete

1. Navigate to `http://localhost:7690/workspace?project=workspace`
2. Type "uat-test-session" in `#session-name-input`
3. Submit `#session-create-form`
4. **Expected:** A `.session-card` appears in `#session-list` with `.session-name-label` showing "uat-test-session". The `.session-del-btn` is present on the card.
5. Click `.session-del-btn` on that card
6. **Expected:** The `.session-card` for "uat-test-session" disappears from `#session-list`

---

### 7. Archive toggle hides and reveals archived tasks

1. Navigate to `http://localhost:7690/workspace?project=workspace`
2. Create a task in Planning if none exist
3. Create a task in Done (move it or create directly via API: `curl -s -X POST http://localhost:7690/workspace/api/projects/workspace/tasks -H 'Content-Type: application/json' -d '{"title":"UAT done task","status":"done"}'`)
4. Click `.task-archive-btn` on a "done" task card
5. **Expected:** The card disappears from the board (archived tasks hidden by default). The `.task-archive-btn` only appeared on done + non-archived cards.
6. Click `#archive-toggle` button in the board header
7. **Expected:** Archived cards reappear with `archived-card` CSS class (visually distinct). The button label toggles.
8. Click `#archive-toggle` again
9. **Expected:** Archived cards disappear again

---

### 8. Subtask badge shows child count

1. Navigate to `http://localhost:7690/workspace?project=workspace`
2. Create a parent task and a child task via API:
   ```bash
   PARENT=$(curl -s -X POST http://localhost:7690/workspace/api/projects/workspace/tasks \
     -H 'Content-Type: application/json' -d '{"title":"Parent task","status":"planning"}' | python3 -c "import sys,json; print(json.load(sys.stdin)['id'])")
   CHILD=$(curl -s -X POST http://localhost:7690/workspace/api/projects/workspace/tasks \
     -H 'Content-Type: application/json' -d '{"title":"Child task","status":"planning"}')
   CHILD_ID=$(echo $CHILD | python3 -c "import sys,json; print(json.load(sys.stdin)['id'])")
   curl -s -X PUT http://localhost:7690/workspace/api/projects/workspace/tasks/$CHILD_ID \
     -H 'Content-Type: application/json' -d "{\"title\":\"Child task\",\"status\":\"planning\",\"parent_id\":$PARENT}"
   ```
3. Reload the board
4. **Expected:** The parent task card has a `.child-count-badge` visible with text "▸ 1 subtask(s)". The child card has no such badge.

---

### 9. Card click opens modal stub

1. Navigate to `http://localhost:7690/workspace?project=workspace`
2. Click any `.task-card`
3. **Expected:**
   - `#modal-overlay` becomes visible (display: flex)
   - `#modal-title` input is present and contains the task title
   - `#modal-save` button is present
   - `#modal-close` button is present
4. Click `#modal-close`
5. **Expected:** `#modal-overlay` is hidden again

---

## Edge Cases

### Empty project (no tasks yet)

1. Navigate to `http://localhost:7690/workspace?project=workspace`
2. If the project has no tasks, the 4 columns should still render (with 0 in each `.col-count` badge)
3. **Expected:** Board renders 4 columns; no error state; no missing DOM structure

---

### No active project (initial load)

1. Navigate to `http://localhost:7690/workspace` (no `?project=` param)
2. **Expected:**
   - `#project-list` renders with project entries
   - `#board-header` is NOT rendered (BoardHeader returns null without activeProject)
   - `#session-panel` is NOT rendered (SessionPanel returns null without activeProject)
   - `#kanban-area` columns are hidden (no active project guard)

---

### Archive button only on done + non-archived cards

1. Navigate to `http://localhost:7690/workspace?project=workspace`
2. Observe cards across all columns
3. **Expected:**
   - `.task-archive-btn` is present ONLY on cards in the `done` column that are NOT already archived
   - Planning, In Progress, and Testing cards have no archive button
   - Already-archived done cards (shown after toggle) have no archive button

---

### Label chips render with correct colors

1. Navigate to `http://localhost:7690/workspace?project=workspace`
2. Create a label via API: `curl -s -X POST http://localhost:7690/workspace/api/projects/workspace/labels -H 'Content-Type: application/json' -d '{"name":"UAT-Label","color":"#8800ff"}'`
3. Assign it to a task via PUT with `label_ids`
4. Reload the board
5. **Expected:** The task card shows a `.label-chip` with purple background. Text color is either `#111` (dark) or `#fff` (light) based on luminance — purple (#8800ff) is dark enough to use `#fff` text.

---

## Failure Signals

- **`#project-list` not in DOM**: Server still serving S02 placeholder (`<h1>Workspace Manager</h1>`). Rebuild: `cd web && npm run build`, then restart server.
- **4 columns missing**: `KanbanBoard.tsx` not rendering. Check `npm run build` for TypeScript errors.
- **Sessions not showing after create**: `SessionPanel.tsx` `createSession()` API call failing. Check DevTools Network for 4xx on POST `/workspace/api/projects/{p}/sessions`.
- **Modal not appearing on card click**: `modalTask.value` signal not being set. Check `App.tsx` `openModal` prop chain.
- **`npm run build` exits non-zero**: Either a TypeScript error (check `vite-plugin-checker` output) or an ESLint warning (`no-console` or `@typescript-eslint/no-unused-vars`). Both must be zero.
- **Playwright tests fail**: Run `npx playwright test --reporter=html` then `open web/playwright-report/index.html` for screenshot at failure point.

---

## Requirements Proved By This UAT

- **R025** (Preact Component Architecture) — component tree is functional: App, Sidebar, SessionPanel, BoardHeader, KanbanBoard, KanbanColumn, TaskCard all built with single responsibilities; TypeScript types for all API shapes; global state via Preact signals; no component exceeds ~200 lines
- **R022** (Vite + TypeScript + Preact Build Pipeline) — `npm run build` produces `web/dist/` served by Go; 18 Preact components transform cleanly; strict TypeScript enforced
- **R023** (Lint Enforcement) — `--max-warnings 0` active; zero warnings on clean build confirmed
- **R001**, **R002**, **R003** — project switching, per-project kanban board, per-project sessions all functionally working in Preact (behavioral parity with vanilla JS app for the components built in this slice)

---

## Not Proven By This UAT

- Modal save/delete (PUT/DELETE on task) — stub only; no field editing until S04
- SSE live updates — EventSource not yet opened; S04 adds `useSSE` hook
- Drag-drop reorder and cross-column move — no drag events on TaskCard; S04 adds useDragDrop hook
- Terminal toggle/maximize — QuakeTerminal component not yet built; S04
- GSD sidebar tab content — tab toggle sets `showGSD.value` but renders nothing yet; S05
- Full Playwright suite (16 tests) — only the 8 S03-targeted tests run here; all 16 pass in S05

---

## Notes for Tester

- The modal stub at this stage is intentionally read-only: `#modal-title` is `readOnly` and `#modal-save` does nothing. This is expected behavior for S03. The real modal is S04.
- The archive button is only visible on `done` + non-archived cards. If you're not seeing it, either the task isn't in the done column or it's already archived.
- Board reload is instant (no page reload needed) because Preact signals propagate synchronously — after clicking archive, the card disappears in the same render cycle after `loadTasks()` completes.
- If the server is serving stale content, the URL `http://localhost:7690/workspace` will show the old vanilla JS app (still shows "Workspace Manager" H1 from S02 if the binary wasn't rebuilt). Always rebuild + restart after `npm run build`.
