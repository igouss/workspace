# S03: Core Layout Components — Research

**Date:** 2026-03-15

## Summary

S03 migrates the full app layout from the 2150-line vanilla JS monolith into Preact components. The scaffold (Vite 7.3.1 + TypeScript strict + Preact 10.29.0) is already wired and building. The monolith is gone from `web/index.html` — only a placeholder `<h1>` renders today. S03 replaces that with: `types.ts`, `api.ts`, `state.ts`, and the full component tree (`App`, `Sidebar`, `SessionPanel`, `BoardHeader`, `KanbanBoard`, `KanbanColumn`, `TaskCard`). The E2E tests that must pass at the end of S03 are: kanban-render, project-switch, project-list, session-create-delete, task-modal-open/edit, task-quick-create, subtask-badge, archive-toggle.

**`@preact/signals` is not installed.** The roadmap specifies signals for global state, but the package is absent from `web/package.json`. It must be added before `state.ts` can be implemented as described. The peer dep is satisfied (`preact >= 10.25.0`; installed: `10.29.0`). The alternative — `useState`/`useContext` from `preact/hooks` — works but would diverge from the S03 boundary spec. Install `@preact/signals` as the first task of S03.

**CSS strategy is frozen (D045)**: all CSS must be ported from the monolith verbatim, pixel-identical. The monolith has ~600 lines of CSS that can be extracted wholesale into a `web/src/styles.css` (or CSS-in-JS is not an option — no CSS modules infrastructure is wired). A global CSS import in `main.tsx` is the clean approach.

The drag-and-drop and modal components (S04 scope) must **not** be built in S03. S03 delivers render-only TaskCard (static, no drag events, no modal wiring). Card click → open modal and all drag events are S04. The E2E tests listed for S03 do include `task-modal-open` — this is in scope because it only requires the modal overlay structure to exist (rendered but with stub logic is acceptable if the selector contracts are met).

## Recommendation

**Port CSS wholesale from monolith, install `@preact/signals`, implement files in dependency order: types → api → state → App → Sidebar → SessionPanel → BoardHeader → KanbanBoard → KanbanColumn → TaskCard.**

Use module-level `signal()` calls in `state.ts` for global state — the canonical Preact Signals pattern. Components import signals directly and mutate `.value`; Preact's signal integration auto-subscribes on read. Use `preact/hooks` (`useState`, `useEffect`, `useRef`) for local component state (form inputs, input values, session name field). Do not mix `useSignal` (component-scoped) with module-level `signal()` for global state — they serve different purposes.

The E2E suite tests specific CSS selectors (`#board-project-title`, `.kanban-col[data-status="..."]`, `.task-card[data-id="..."]`, `#session-name-input`, `#session-list`, `.session-card`, `.session-name-label`, `.session-del-btn`, `#task-create-form`, `#task-title-input`, `#archive-toggle`, `.child-count-badge`, `#modal-overlay`, `#modal-title`, `#modal-save`). These IDs and classes must match exactly — no renaming.

## Don't Hand-Roll

| Problem | Existing Solution | Why Use It |
|---------|------------------|------------|
| Global reactive state | `@preact/signals` (`signal`, `computed`, `effect`) | Already specified in S03 boundary; peer dep satisfied; fine-grained re-renders without prop drilling or context overhead |
| Component-local state | `preact/hooks` (`useState`, `useEffect`, `useRef`) | Already installed; standard pattern for form inputs and async fetch |
| TypeScript for JSX | Configured in `tsconfig.json` (`jsx: react-jsx`, `jsxImportSource: preact`) | Already wired from S02 — no setup needed |
| URL param reading | Native `URLSearchParams` / `window.history.pushState` | What the monolith uses; no router library needed for a single-project-param URL |

## Existing Code and Patterns

- `web/src/App.tsx` — currently a placeholder; becomes the root layout shell with `<Sidebar>`, `<main>`, `<QuakeTerminal>` (terminal in S04), `<TaskModal>` (modal in S04). In S03 it renders sidebar + main only.
- `web/src/main.tsx` — entry point, unchanged from S02 (`render(<App />, document.getElementById('app')!)`).
- `web/index.html` — 10-line Vite entry; mounts to `<div id="app">` — matches `main.tsx`.
- `web/vite.config.ts` — `base: '/workspace/'` is set; all `fetch()` URLs in `api.ts` must use absolute paths starting `/workspace/api/...` (they already do in the monolith).
- `web/eslint.config.js` — `no-console: warn` rule active; **do not use `console.log` anywhere** — will fail the build.
- `internal/server/server.go` — API surface is stable. Critical shapes documented in `taskJSON`, `labelJSON`, `userJSON`, `treeNode` structs. All fetch URLs match the monolith 1:1.
- `.gsd/DECISIONS.md` — D022–D035 document all frontend patterns from M001/M002. D018 (nil vs empty `label_ids`), D026 (archived nil-preservation), D033 (archive PUT must include title/status/description), D035 (subtask two-step POST+PUT) are all **S04 scope** — but types.ts must model them correctly.

## Wire-Format Reference (from `server.go`)

```typescript
// taskJSON wire format
interface Task {
  id: number;
  project_id: number;
  title: string;
  description: string;
  status: string;           // 'planning' | 'in_progress' | 'testing' | 'done'
  position: number;
  assignee: { id: number; login: string; name: string } | null;
  due_date: string | null;
  created_by: number | null;
  created_at: number;
  updated_at: number;
  labels: Array<{ id: number; name: string; color: string }>;
  parent_id: number | null;
  archived: boolean;
  child_count: number;
}

// Project list item
interface Project { name: string; path: string; active: boolean; }

// Session (from manager.go)
interface Session { name: string; attached: boolean; }

// Label
interface Label { id: number; project_id: number; name: string; color: string; }

// User
interface User { id: number; login: string; name: string; }

// GSD file tree node
interface TreeNode { name: string; path: string; type: 'file' | 'dir'; children?: TreeNode[]; }

// GSD structure
interface GSDStructure {
  milestones: Array<{
    id: string; title: string;
    slices: Array<{ id: string; name: string; done: boolean }>;
  }>;
}
```

## E2E Selector Contracts

S03 must produce DOM elements matching these selectors exactly for the E2E suite to pass:

| Selector | Component | Notes |
|----------|-----------|-------|
| `.project-item` | `Sidebar` / project list | `active` class when selected |
| `.project-item[data-name]` | `Sidebar` | data attribute for project name |
| `#board-project-title` | `BoardHeader` | project title text |
| `.kanban-col[data-status="planning\|in_progress\|testing\|done"]` | `KanbanColumn` | must be 4, always present |
| `.kanban-col-header` | `KanbanColumn` | text: Planning / In Progress / Testing / Done |
| `.col-count` | `KanbanColumn` | task count badge |
| `.task-card[data-id]` | `TaskCard` | `data-id` = task ID as string |
| `.task-card.archived-card` | `TaskCard` | CSS class when `archived === true` |
| `.task-card-title` | `TaskCard` | text content = task title |
| `.child-count-badge` | `TaskCard` | text: `▸ N subtask(s)`, only when `child_count > 0` |
| `.task-archive-btn` | `TaskCard` | only on done + non-archived cards |
| `.label-chip` | `TaskCard` | label color chips, assignee badge, due date badge |
| `#session-name-input` | `SessionPanel` | text input for new session name |
| `#session-list` | `SessionPanel` | container |
| `.session-card` | `SessionPanel` | each session row |
| `.session-name-label` | `SessionPanel` | session name text |
| `.session-del-btn` | `SessionPanel` | delete button on each session |
| `#task-create-form` | `BoardHeader` | quick-create form |
| `#task-title-input` | `BoardHeader` | title input in quick-create form |
| `#archive-toggle` | `BoardHeader` | toggle button |
| `#modal-overlay` | `TaskModal` (S04) | modal container — must exist in DOM |
| `#modal-title` | `TaskModal` (S04) | title input in modal |
| `#modal-save` | `TaskModal` (S04) | save button in modal |

**Note on modal tests:** `task-modal-open.spec.ts` and `task-modal-edit.spec.ts` require `#modal-overlay`, `#modal-title`, `#modal-save` to work. These are S04 components (`TaskModal`). S03 can stub a hidden `<div id="modal-overlay">` with the required children to pass the selector checks, but real wiring is S04.

## Constraints

- `@preact/signals` must be added to `devDependencies` in `web/package.json` and installed before any component uses it. Peer dep: `preact >= 10.25.0` ✓
- **No `console.log` anywhere** — the `no-console: warn` ESLint rule + `--max-warnings 0` = instant build failure.
- All CSS class names and ID attributes must match the monolith exactly — the Playwright suite tests them directly.
- `tsconfig.json` has `"include": ["src"]` — all new files go under `web/src/`.
- `strict: true` + `noImplicitAny` + `strictNullChecks` — TypeScript will reject any untyped `any` or null-unsafe code.
- Preact's `render()` already mounts to `<div id="app">` in `main.tsx` — don't create a second render call.
- `state.ts` module-level signals are singletons across the app lifetime. Signals only update the UI components that read them, not the whole tree — this is the Preact signals contract.
- URL-based project state: `?project=NAME` in the URL is the single source of truth on load (D005). `switchProject()` pushes a new history entry. The active project signal must be initialized from `URLSearchParams` on module load.
- The `fetch()` URL base is always `/workspace/api/...` (absolute) because the app is served at `/workspace/` (Vite base path). All `api.ts` functions must use these absolute paths.
- The `/workspace/api/users` endpoint exists and returns `User[]` — load on init to populate the `users` signal.

## Common Pitfalls

- **Signal `.value` read in render** — reading `signal.value` inside JSX causes Preact to subscribe that component to updates. Reading outside JSX (e.g. in an event handler) does NOT subscribe. Never read `.value` in a `useEffect` dependency array expecting it to re-run — use `useSignalEffect` from `@preact/signals` or an `effect()` at module level instead.
- **CSS import must be global** — `import './styles.css'` in `main.tsx` before `render()`. If imported per-component, Vite deduplicates but ordering can be surprising. One global import is clean and matches the monolith pattern.
- **`data-id` must be a string** — Playwright selectors like `.task-card[data-id="${taskId}"]` where `taskId` is a number need the attribute to be a string: `data-id={String(t.id)}`. JSX sets numeric values as strings, but `data-id={t.id}` where `t.id` is `number` still works because HTML attributes are strings — but be explicit to avoid TypeScript strict mode issues.
- **Session panel: `#session-name-input` must be an `<input>` with that exact ID** — the E2E test uses `page.fill('#session-name-input', ...)`. The form submit must call `createSession()` via the form's `onSubmit`, not a button click handler (or both).
- **Quick-create form visibility**: in the monolith, `#task-create-form` has `display:none` by default and is shown by `switchProject()`. In Preact, this becomes a conditional render or a CSS class toggle based on whether `activeProject.value !== null`.
- **`kanban-col` columns are always in DOM** — the monolith hides them with `style="display:none"` until a project is selected. The E2E tests wait for them to become visible (`toBeVisible()`). In Preact, either keep them in DOM and conditionally apply `display:none` style, or conditionally render them after `activeProject` is set. The latter is cleaner and achieves the same effect.
- **E2E `#modal-overlay` must exist in DOM** — `task-modal-open.spec.ts` locates `#modal-overlay` and asserts `toBeVisible()`. This requires the modal to be rendered (even if hidden) or rendered on card click. If TaskModal is entirely omitted in S03, these tests will fail. **Minimum viable stub**: render `<div id="modal-overlay" style={{display:'none'}}><div id="modal"><input id="modal-title" /><button id="modal-save">Save</button></div></div>` in App and wire card click to show it — even without save logic, the open test will pass. The full implementation is S04.
- **`labelTextColor()` helper** — the monolith has an inline luminance calculator for label chip text contrast. Port it to a utility function in `api.ts` or a separate `web/src/lib/utils.ts`.

## Open Risks

- **`@preact/signals` version resolution** — `@preact/signals@^2.8.2` should resolve cleanly (peer dep: `preact >= 10.25.0`), but npm can surprise you. Run `npm install @preact/signals` and verify `npm run build` still exits 0 before writing any component code.
- **TypeScript strict + signals** — reading `signal.value` inside JSX is typed correctly, but signal types are `Signal<T>` — passing a signal object (not its value) as a component prop accidentally compiles fine until the component tries to render it. Always pass `.value` or pass the signal itself and document intent.
- **URL initialization race** — if `activeProject` signal is set from `URLSearchParams` on module load AND `App` renders before the first `loadProjects()` resolves, the board renders empty columns (correct) but without task data. This is expected behavior — show a loading state or just let the board render empty until `tasks` signal is populated.
- **Session panel height overflow** — the monolith has `max-height: 300px; overflow-y: auto` on `#session-panel`. If ported wrong, sessions overflow and cover the board. Lift the CSS verbatim from the monolith.
- **`task-drag-cross-column.spec.ts` and `task-drag-reorder.spec.ts`** — these tests depend on drag events dispatched to `.task-card[data-id="N"]`. S03 doesn't need to handle drag events, but the `data-id` attribute must be present for the dispatch to hit the right element. The test will fail if the card is missing `data-id` even though S04 wires the actual drag handlers.

## Skills Discovered

| Technology | Skill | Status |
|------------|-------|--------|
| Preact | (no dedicated skill) | none found |
| TypeScript | (built-in knowledge) | n/a |
| Playwright E2E | (built-in knowledge) | n/a |

## Sources

- Monolith source: `git show 1c13e67:web/index.html` — full CSS, HTML structure, and JS logic; all selector contracts verified from source
- Server API shapes: `internal/server/server.go` — `taskJSON`, `labelJSON`, `userJSON` structs; all endpoint paths
- E2E tests: `web/e2e/*.spec.ts` — 16 test files; exact selector and ID contracts extracted per test
- Preact Signals docs: context7 `/preactjs/signals` — `signal()`, `computed()`, `effect()`, `useSignal`, `useSignalEffect` — `npm install @preact/signals` for Preact integration
- S02 Summary: `.gsd/milestones/M003/slices/S02/S02-SUMMARY.md` — scaffold state, file list, known constraints
