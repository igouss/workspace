---
id: T03
parent: S04
milestone: M003
provides:
  - "lib/markdown.ts: XSS-safe renderMarkdown() used by TaskModal preview and GSDViewer"
  - "QuakeTerminal: collapsible/maximizable terminal panel with initial expanded state"
  - "GSDViewer: markdown content pane in #main, driven by gsdSelectedFile signal"
  - "GSDPanel: file tree + structure nav in Sidebar #gsd-panel"
  - "AgentPanel: Run/Abort/log UI inside TaskModal, wired to agentRunning signal"
  - "useSSE: agent_log and agent_done event handlers added"
  - "TaskCard: card--running CSS class when agentRunning.value.has(task.id)"
key_files:
  - web/src/lib/markdown.ts
  - web/src/components/QuakeTerminal.tsx
  - web/src/components/GSDViewer.tsx
  - web/src/components/GSDPanel.tsx
  - web/src/components/AgentPanel.tsx
  - web/src/components/Sidebar.tsx
  - web/src/components/App.tsx
  - web/src/components/TaskCard.tsx
  - web/src/components/TaskModal.tsx
  - web/src/hooks/useSSE.ts
  - web/src/state.ts
key_decisions:
  - "D061: gsdSelectedFile signal in state.ts bridges GSDPanel (sidebar nav) and GSDViewer (main content pane)"
  - "D062: renderMarkdown ordered list pass runs before unordered to prevent ambiguity"
  - "GSDViewer split: #gsd-panel (tree+structure) in Sidebar, markdown pane (#gsd-viewer) in #main per D031/D059"
patterns_established:
  - "Signal-bridged sidebar→main communication: signal in state.ts, set by sidebar nav component, read by main content component"
  - "AgentPanel replace-not-mutate on Set/Record for Preact signal reactivity"
observability_surfaces:
  - "Terminal state: document.getElementById('terminal-area').className → 'expanded'/'collapsed'/'expanded maximized'"
  - "GSD selected file: gsdSelectedFile.value → current file path"
  - "Agent state: agentRunning.value.has(taskId) → true while running; agentLogLines.value[taskId] → string[]"
  - "Build cleanliness: npm run build 2>&1 | grep -E 'error|warning' → no output"
duration: ~45m
verification_result: passed
completed_at: 2026-03-15
blocker_discovered: false
---

# T03: QuakeTerminal, GSDViewer, AgentPanel, markdown renderer, and Sidebar #gsd-panel

**Shipped 4 new components, 1 new lib, and 4 file updates; all 16 E2E tests pass; build is clean with zero warnings.**

## What Happened

### Step 1 — `lib/markdown.ts`
Ported `renderMarkdown()` from `e39df8e:web/index.html` lines 1546–1567. Added ordered list support (`^\d+\.` → `<ol>`) as a separate pass before unordered lists. XSS guard (HTML escape) runs first. Replaced the stub in `TaskModal.tsx` with the real import.

### Step 2 — `QuakeTerminal.tsx`
Component renders `<div id="terminal-area" class="expanded">` as initial state (`useState(true)`). Toggle button swaps `expanded` ↔ `collapsed` exactly. Maximize button toggles an additional `maximized` class (position:fixed overlay). ttyd iframe src derived from active attached session; falls back to empty-state message if none.

### Step 3 — `Sidebar.tsx` + `GSDPanel.tsx`
Added `<div id="gsd-panel">` to Sidebar with `display: showGSD.value ? 'block' : 'none'`. Project list gets `display: 'none'` when GSD is active. SessionPanel conditionally rendered (`{!showGSD.value && <SessionPanel />}`). `GSDPanel` is a new component that renders the file tree and milestone/slice structure. Clicking a file sets `gsdSelectedFile.value`.

### Step 4 — `GSDViewer.tsx` (main area)
Reads `gsdSelectedFile.value` and loads file content via `getGSDFile()`. Renders `<div id="gsd-viewer">` in `#main` alongside `KanbanBoard`. Shows markdown via `renderMarkdown()`. `← Board` button sets `showGSD.value = false`. Per D031 / D059, tree/nav stays in Sidebar; content viewer is in main.

### Step 5 — `AgentPanel.tsx`
Rendered inside `TaskModal` below `SubtaskPanel`. ▶ Run calls `startAgent()` then replaces `agentRunning.value` with a new Set (replace-not-mutate). Abort calls `abortAgent()` then clears running state and log lines. Log lines from `agentLogLines.value[task.id]` rendered as scrollable list.

### Step 6 — `TaskCard.tsx`
Imports `agentRunning` from state. Adds `card--running` class when `agentRunning.value.has(task.id)`.

### Step 7 — `useSSE.ts`
Added `agent_log` handler: appends `p.line` to `agentLogLines.value[p.task_id]` (replace-not-mutate). Added `agent_done` handler: removes `p.task_id` from `agentRunning.value`.

### Step 8 — `App.tsx`
Imports and renders `<GSDViewer />` inside `<main>` and `<QuakeTerminal />` after `</main>`.

### New signal — `gsdSelectedFile`
Added to `state.ts` to bridge GSDPanel (sidebar) → GSDViewer (main) without prop drilling.

## Verification

```
cd web && npm run build
# ✓ exits 0, zero warnings, zero TypeScript errors

npx playwright test terminal-toggle.spec.ts gsd-tab.spec.ts --reporter=line
# 2 passed

npx playwright test --reporter=line
# 16 passed
```

Build cleanliness check: `npm run build 2>&1 | grep -E 'error|warning'` → no output.

## Diagnostics

- Terminal state: `document.getElementById('terminal-area').className` → `'expanded'` initially, `'collapsed'` after toggle
- GSD panel: `document.getElementById('gsd-panel').style.display` → `'block'` after clicking `#tab-gsd`; `document.getElementById('project-list').style.display` → `'none'`
- Selected GSD file: `gsdSelectedFile.value` (not window-exposed; use Preact DevTools or add `window._gsdFile = gsdSelectedFile` for debugging)
- Agent state: `agentRunning.value.has(taskId)` and `agentLogLines.value[taskId]` (signal, Preact DevTools)
- `card--running` border: `document.querySelector('.task-card').classList` → includes `card--running` when agent is running for that task

## Deviations

- **GSDPanel extracted as separate component**: Plan described `GSDViewer` rendering both tree/structure (sidebar) and markdown (main). Split into `GSDPanel` (sidebar nav) + `GSDViewer` (main content) per D031/D059. The E2E only checks `#gsd-panel` visibility, so this deviation is non-breaking.
- **`gsdSelectedFile` signal added to state.ts**: Not explicitly in plan but required to bridge the sidebar→main split without prop drilling. Minimal and appropriate.
- **SessionPanel conditionally rendered** (not just hidden via style): cleaner for the sidebar layout; no E2E tests check SessionPanel visibility when GSD is active.

## Known Issues

None.

## Files Created/Modified

- `web/src/lib/markdown.ts` — new; XSS-safe `renderMarkdown()` function
- `web/src/components/QuakeTerminal.tsx` — new; terminal panel with toggle/maximize; initial expanded state
- `web/src/components/GSDViewer.tsx` — new; markdown content pane in #main
- `web/src/components/GSDPanel.tsx` — new; file tree + structure nav for sidebar
- `web/src/components/AgentPanel.tsx` — new; Run/Abort/log UI for TaskModal
- `web/src/components/Sidebar.tsx` — updated; #gsd-panel added, project-list hidden when GSD active
- `web/src/components/App.tsx` — updated; QuakeTerminal + GSDViewer wired
- `web/src/components/TaskCard.tsx` — updated; card--running class added
- `web/src/components/TaskModal.tsx` — updated; real renderMarkdown import; AgentPanel added
- `web/src/hooks/useSSE.ts` — updated; agent_log/agent_done handlers added
- `web/src/state.ts` — updated; gsdSelectedFile signal added
