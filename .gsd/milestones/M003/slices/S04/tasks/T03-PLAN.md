---
estimated_steps: 7
estimated_files: 6
---

# T03: QuakeTerminal, GSDViewer, AgentPanel, and markdown renderer

**Slice:** S04 — Modals, SSE, Drag-Drop, Terminal
**Milestone:** M003

## Description

Three independent panels and one shared utility. Each panel has at least one E2E test except AgentPanel (which is required for R017 completeness and wires into TaskModal from T01).

**`lib/markdown.ts`:** XSS-safe micro-renderer ported from `e39df8e:web/index.html` lines 1546–1567. Handles: `# H1`, `## H2`, `### H3`, bold `**`, italic `*`, unordered lists `- `, ordered lists `1. `, fenced code blocks, inline `code`. Returns HTML string. No external deps. Must escape raw `<` and `>` before applying markdown to prevent XSS.

**`QuakeTerminal`:** Renders `<div id="terminal-area" class="expanded">` by default (critical — E2E checks `toHaveClass(/expanded/)` before any click). Renders `<button id="terminal-toggle">` that toggles between `expanded` and `collapsed` CSS classes (swaps them). Renders a maximize button that sets `position:fixed` overlay. Contains a ttyd iframe for the active project session (can be a placeholder `src` if no session is active). Reads `activeProject.value` for the ttyd URL pattern.

**`GSDViewer`:** Sidebar GSD panel at `<div id="gsd-panel">` (hidden when `!showGSD.value`; visible when `showGSD.value` is true). Shows: file tree (expand/collapse directories; click file → load content), structure panel (milestone/slice hierarchy with ✓/○), markdown viewer with `← Board` button. Uses `getGSDFiles()`, `getGSDStructure()`, `getGSDFile()` (now returns `.content` from T01's fix). Load on mount or when `showGSD.value` transitions to true. NOTE: `#gsd-panel` must be inside `<Sidebar>` (not `App.tsx`) to satisfy the gsd-tab E2E test which checks `#gsd-panel` visibility alongside `#project-list`.

**`AgentPanel`:** Rendered inside `TaskModal` (below SubtaskPanel). Shows ▶ Run button → calls `startAgent()`; sets `agentRunning.value = new Set([...agentRunning.value, taskId])`; subscribes to `agent_log` SSE events for this task → appends to `agentLogLines` (replace, not mutate); shows ⟳ Running indicator and Abort button when running; Abort calls `abortAgent()` + clears agent state. Teal card border rendered by `TaskCard` when `agentRunning.value.has(task.id)` (add `card--running` class). SSE `agent_done` event clears running state.

## Steps

1. **Write `web/src/lib/markdown.ts`**: export `renderMarkdown(text: string): string`. Port from monolith exactly: escape `<` and `>` first, then process fenced code blocks, H3/H2/H1, bold, italic, ordered/unordered lists, inline code. Return joined HTML string. This function is also used in TaskModal's live preview (imported in T01 — add the real import now, removing any stub).

2. **Write `web/src/components/QuakeTerminal.tsx`**: 
   - Module-level `let termMaximized = false` or `useState` for maximize state
   - Renders `<div id="terminal-area" class={expanded ? 'expanded' : 'collapsed'}>` — initial state is `expanded: true`
   - Inside: `<div id="terminal-wrap">` with a ttyd iframe (src constructed from `activeProject.value` + a session or placeholder)
   - `<div id="terminal-controls">`: `<button id="terminal-toggle">` (▼/▲ based on state) that toggles expanded/collapsed; a maximize button that toggles `maximized` class via `position:fixed;inset:0;z-index:950`
   - The toggle must swap exactly `expanded` ↔ `collapsed` (not add both; replace the class)

3. **Update `Sidebar.tsx`**: add `<div id="gsd-panel" style={{ display: showGSD.value ? 'block' : 'none' }}>...</div>` below `#project-list`. Also hide `#project-list` and `#session-panel` when `showGSD.value` is true (current Sidebar only conditionally hides/shows project-list visually — confirm it uses `style.display` or the CSS handles it). The gsd-tab E2E test checks: `#gsd-panel` `toBeVisible()` after clicking `#tab-gsd`; `#project-list` `toBeHidden()`. Currently Sidebar has `display` controlled via CSS class or inline style — verify the E2E assertions match what's implemented.

4. **Write `web/src/components/GSDViewer.tsx`**: rendered inside Sidebar as content of `#gsd-panel`. On mount (or when `showGSD.value` becomes true), calls `getGSDFiles(activeProject.value)` and `getGSDStructure(activeProject.value)`. Renders:
   - File tree: `<div class="gsd-tree-dir">` for dirs (expand/collapse via local state), `<div class="gsd-tree-file">` for files (onClick loads file content)
   - Structure panel: `<div class="gsd-struct-milestone">` per milestone; `<div class="gsd-struct-slice">` with ✓/○ per slice
   - Markdown viewer: when a file is selected, render `<div class="gsd-markdown">` with `dangerouslySetInnerHTML={{ __html: renderMarkdown(content) }}`; `<button class="gsd-back-btn">← Board</button>` sets `showGSD.value = false`

5. **Write `web/src/components/AgentPanel.tsx`**: reads `agentRunning.value.has(task.id)` to determine current state. ▶ Run button: calls `startAgent(project, task.id)` then sets `agentRunning.value = new Set([...agentRunning.value, task.id])`. Renders `agentLogLines.value[task.id]` as scrollable log. Abort button: calls `abortAgent()` then clears agent state (replace-not-mutate pattern). The `agent_log` and `agent_done` SSE events are dispatched via the existing `useSSE` hook — T02's hook must handle these event types to update `agentLogLines` and clear `agentRunning`. Add those handlers in `useSSE.ts`.

6. **Update `TaskCard.tsx`**: add `card--running` CSS class when `agentRunning.value.has(task.id)`. Import `agentRunning` from state.

7. **Update `App.tsx`**: import and render `<QuakeTerminal />` and `<GSDViewer />` (GSDViewer actually goes inside Sidebar — check D031: `#gsd-viewer` lives in `#main` alongside `#kanban-area`). Per D031: `<GSDViewer>` is in `<main>` sibling to `<KanbanBoard>`, shown/hidden via signal. The `#gsd-panel` in Sidebar is just the tree + structure nav; the full file viewer is in `#main`. Adjust accordingly — `Sidebar.tsx` gets `#gsd-panel` with tree/structure, `App.tsx` main area gets `<GSDViewer>` (the markdown viewer pane). Wire `<QuakeTerminal />` after `</main>` in App.

   Then run: `npm run build` (exits 0) + `npx playwright test terminal-toggle.spec.ts gsd-tab.spec.ts` (2 passed) + `npx playwright test` (16 passed total).

## Must-Haves

- [ ] `#terminal-area` renders with class `expanded` initially (before any interaction)
- [ ] `#terminal-toggle` toggles between `expanded` and `collapsed` classes
- [ ] `#gsd-panel` is in `Sidebar.tsx` and visible when `showGSD.value === true`
- [ ] `#project-list` is hidden when `showGSD.value === true`
- [ ] `renderMarkdown()` exported from `web/src/lib/markdown.ts`; handles all 6 patterns (H1-H3, bold, italic, lists, code blocks, inline code)
- [ ] `GSDViewer` calls `getGSDFiles()` and `getGSDStructure()` on activation
- [ ] `AgentPanel` shows ▶ Run / ⟳ Running / Abort based on `agentRunning` signal
- [ ] `TaskCard` adds `card--running` class when `agentRunning.value.has(task.id)`
- [ ] `useSSE` handles `agent_log` and `agent_done` event types
- [ ] `npm run build` exits 0, zero warnings, zero TypeScript errors
- [ ] `terminal-toggle.spec.ts` and `gsd-tab.spec.ts` pass
- [ ] Full `npx playwright test` suite: 16/16 pass

## Verification

```bash
cd web && npm run build
# exits 0

npx playwright test terminal-toggle.spec.ts gsd-tab.spec.ts --reporter=line
# 2 passed

npx playwright test --reporter=line
# 16 passed

# Build cleanliness:
npm run build 2>&1 | grep -E 'error|warning'
# (no output)
```

## Inputs

- `web/src/state.ts` — `showGSD`, `activeProject`, `agentRunning`, `agentLogLines` signals (agentRunning/agentLogLines added in T01)
- `web/src/api.ts` — `getGSDFiles`, `getGSDStructure`, `getGSDFile` (fixed in T01), `startAgent`, `abortAgent` (added in T01)
- `web/src/hooks/useSSE.ts` — needs `agent_log`/`agent_done` handlers added
- `web/src/components/Sidebar.tsx` — add `#gsd-panel` here
- `web/src/components/App.tsx` — wire QuakeTerminal; wire GSDViewer in main
- `web/src/components/TaskModal.tsx` — render AgentPanel inside (created in T01)
- `web/src/components/TaskCard.tsx` — add `card--running` class
- Monolith reference: `e39df8e:web/index.html` lines 1546–1567 (markdown), terminal CSS, GSD panel
- E2E selectors: `#terminal-area`, `#terminal-toggle`, `#gsd-panel`, `#project-list`, `#tab-gsd`, `#tab-board`
- D030 (showGSD flag), D031 (gsd-viewer in #main), D046 (terminal button-only toggle)

## Expected Output

- `web/src/lib/markdown.ts` — new; `renderMarkdown(text)` XSS-safe renderer
- `web/src/components/QuakeTerminal.tsx` — new; terminal with toggle/maximize; initial state `expanded`
- `web/src/components/GSDViewer.tsx` — new; file tree + structure + markdown viewer
- `web/src/components/AgentPanel.tsx` — new; Run/Abort/log display
- `web/src/components/Sidebar.tsx` — updated; `#gsd-panel` added
- `web/src/components/App.tsx` — updated; QuakeTerminal + GSDViewer wired
- `web/src/components/TaskCard.tsx` — updated; `card--running` class
- `web/src/hooks/useSSE.ts` — updated; `agent_log`/`agent_done` handlers
