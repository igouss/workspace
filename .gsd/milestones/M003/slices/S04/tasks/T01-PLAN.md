---
estimated_steps: 8
estimated_files: 6
---

# T01: Full TaskModal, LabelManager, SubtaskPanel, and API/state fixes

**Slice:** S04 — Modals, SSE, Drag-Drop, Terminal
**Milestone:** M003

## Description

Replace the readOnly modal stub in `App.tsx` with a full `TaskModal` component. The stub has `readOnly` on `#modal-title` and no save/delete wiring — three E2E tests fail because of this. The new modal must have all fields the E2E suite checks: `#modal-title` (editable), `#modal-status`, `#modal-assignee`, `#modal-due-date`, `#modal-desc`, `#modal-preview`, `#modal-save`, `#modal-delete`, `#modal-close`. Escape closes. `#modal-overlay` must remain in the DOM at all times (never conditionally rendered) because `toBeHidden()` requires the element to exist with `display: none`.

Sub-components housed inside the modal:
- `LabelManager`: `#label-chips` with `input[value="N"]` per label + `#new-label-name` + `#new-label-form button`; 409 shows `#label-error` for 3s; label creation calls `loadLabels()` after POST 201
- `SubtaskPanel`: subtask list with links, parent picker with D032 `data-original` sentinel, Add Subtask via POST+PUT two-step (D035)

Also in this task (prerequisites for T03):
- Fix `getGSDFile` in `api.ts`: change `r.text()` to `r.json().then(d => d.content)` — server returns `{"path":"...","content":"..."}` JSON
- Add `startAgent(project, taskId)` → `POST .../tasks/{id}/agent` and `abortAgent(project, taskId)` → `DELETE` same URL to `api.ts`
- Add `agentRunning = signal<Set<number>>(new Set())` and `agentLogLines = signal<Record<number, string[]>>({})` to `state.ts`; note: mutate by replacing (not `.add()`) to trigger signal re-render

## Steps

1. **Fix `api.ts`**: change `getGSDFile` to `.json().then((d: {path: string; content: string}) => d.content)`. Add `startAgent(project: string, taskId: number): Promise<void>` (POST, expect 202) and `abortAgent(project: string, taskId: number): Promise<void>` (DELETE) functions. Export both.

2. **Update `state.ts`**: add `export const agentRunning = signal<Set<number>>(new Set())` and `export const agentLogLines = signal<Record<number, string[]>>({})`. Document the replace-not-mutate pattern in comments.

3. **Write `web/src/components/LabelManager.tsx`**: renders `<div id="label-chips">` with a checkbox input `<input type="checkbox" value={String(l.id)}>` per label (checked state = task's current label_ids); renders `<form id="new-label-form">` with `<input id="new-label-name">` and a color `<input type="color">` and a submit button; on submit: POST createLabel → on 409 show `<span id="label-error">` for 3s → on 201 call `loadLabels()` and re-render chips; takes `task: Task` and `onLabelsChange: (ids: number[]) => void` props.

4. **Write `web/src/components/SubtaskPanel.tsx`**: renders subtask list (filter `tasks.value` where `parent_id === task.id`) with clickable links that set `modalTask.value`; renders parent picker `<select id="modal-parent">` excluding self and direct children (cycle guard D032: set `data-original` on mount, diff on save); renders Add Subtask button → POST createTask then PUT updateTask with `parent_id` (D035); takes `task: Task` prop.

5. **Write `web/src/components/TaskModal.tsx`**: top-level modal component. Reads `modalTask.value` from state. Renders:
   - `<div id="modal-overlay" style={{ display: modalTask.value ? 'flex' : 'none' }} onClick={closeModal}>` (never conditionally rendered — always in DOM)
   - Inside: `<div id="modal" onClick={(e) => e.stopPropagation()}>` with `<div id="modal-header">`, `<input id="modal-title">` (NOT readOnly), `<select id="modal-status">`, `<select id="modal-assignee">`, `<input id="modal-due-date" type="date">`, `<textarea id="modal-desc">`, `<div id="modal-preview">` (live markdown render via `import { renderMarkdown } from '../lib/markdown'` — import ahead of T03 since markdown.ts will be created then; use a stub `(s: string) => s` for now if markdown.ts doesn't exist yet), `<LabelManager>`, `<SubtaskPanel>`
   - `#modal-save` button: calls `updateTask()` with all current form values + `label_ids`; then `loadTasks()`; then `modalTask.value = null`
   - `#modal-delete` button: calls `deleteTask()`; then `loadTasks()`; then `modalTask.value = null`
   - `#modal-close` button: sets `modalTask.value = null`
   - `useEffect` to add/remove `keydown` listener for Escape → close
   - On modal open (when `modalTask.value` changes), populate all fields from `modalTask.value`; use `useState` for local edits (title, status, assignee_id, due_date, description, selectedLabelIds)
   - D032: parent picker `data-original` sentinel — store `task.parent_id ?? ''` as string; on save diff to decide whether to include `parent_id` in PUT body

6. **Update `App.tsx`**: remove the inline `#modal-overlay` stub; import and render `<TaskModal />` at the bottom of the `#app` div (after `<main>`). Keep the `openModal` function and `onClick` prop on KanbanBoard — TaskModal reads `modalTask.value` directly from state, but openModal still sets `modalTask.value = t`. Remove the `readOnly` from `#modal-title` in the stub (it's gone entirely now).

7. **Run build and T01 E2E tests**: `cd web && npm run build` must exit 0 with zero warnings. Then `npx playwright test task-modal-edit.spec.ts task-delete.spec.ts label-create.spec.ts` — 3 must pass.

8. **Fix any TypeScript errors**: common issues are `modalTask.value` being nullable (use `!` or early return), missing null checks on form field refs, `agentLogLines` object spread pattern. After fixes, re-run build and tests.

## Must-Haves

- [ ] `#modal-overlay` is always in the DOM (not conditionally rendered) — `toBeHidden()` works
- [ ] `#modal-title` input is NOT `readOnly` — `page.fill('#modal-title', ...)` works
- [ ] `#modal-save` calls `updateTask()` + `loadTasks()` + closes modal
- [ ] `#modal-delete` calls `deleteTask()` + `loadTasks()` + closes modal
- [ ] `#modal-close` and Escape close the modal
- [ ] `#label-chips input[value="N"]` checkbox present per label
- [ ] `#new-label-form button` creates label via POST; 409 shows `#label-error`
- [ ] Parent picker excludes self and direct children (cycle guard)
- [ ] `getGSDFile` fixed: returns `.content` from JSON response
- [ ] `startAgent` and `abortAgent` exported from `api.ts`
- [ ] `agentRunning` and `agentLogLines` exported from `state.ts`
- [ ] `npm run build` exits 0, zero warnings
- [ ] `task-modal-edit.spec.ts`, `task-delete.spec.ts`, `label-create.spec.ts` all pass

## Observability Impact

- **`#modal-overlay` style**: `document.getElementById('modal-overlay').style.display` — `'flex'` when open, `'none'` when closed. The element is always in the DOM; `toBeHidden()` works because it checks CSS display, not DOM presence.
- **`#modal-title` editability**: element has no `readOnly` attribute; `page.fill('#modal-title', newValue)` succeeds in E2E.
- **Label errors**: `document.getElementById('label-error')` appears for 3s on 409 then auto-removes.
- **Agent signals** (for T03 inspection): `window.__preactSignals` is not public, but the values can be read by importing from `state.ts` in the browser console via Vite HMR during dev. In prod, agent running state surfaces as teal card borders (T03).
- **Failure state**: if `npm run build` fails with `@typescript-eslint/no-unused-vars`, the `task` prop was left in LabelManager. Remove it. If E2E `toBeHidden()` times out, the overlay is not in DOM (check App.tsx for conditional rendering).

## Verification

```bash
cd web && npm run build
# exits 0, zero output from: npm run build 2>&1 | grep -E 'error|warning'

npx playwright test task-modal-edit.spec.ts task-delete.spec.ts label-create.spec.ts --reporter=line
# 3 passed
```

## Inputs

- `web/src/components/App.tsx` — modal stub to replace; `openModal` function to keep
- `web/src/state.ts` — `modalTask`, `tasks`, `labels`, `users`, `activeProject` signals; `loadTasks()`, `loadLabels()` helpers
- `web/src/api.ts` — `updateTask`, `deleteTask`, `createLabel`, `deleteLabel`, `createTask` all exist; `getGSDFile` bug to fix; `startAgent`/`abortAgent` to add
- `web/src/types.ts` — `Task`, `Label`, `User` interfaces
- Monolith implementation reference: `e39df8e:web/index.html` lines 1595–1822 (modal), 1081–1144 (SSE types for reference)
- E2E selector contracts: `#modal-overlay`, `#modal-title`, `#modal-save`, `#modal-delete`, `#modal-close`, `#modal-status`, `#modal-assignee`, `#modal-due-date`, `#modal-desc`, `#modal-preview`, `#label-chips input[value="N"]`, `#new-label-name`, `#new-label-form button`, `#label-error`

## Expected Output

- `web/src/components/TaskModal.tsx` — full modal with all fields, save/delete/close; renders `#modal-overlay` always
- `web/src/components/LabelManager.tsx` — label chips + create form + 409 error handling
- `web/src/components/SubtaskPanel.tsx` — subtask list + parent picker + add subtask
- `web/src/components/App.tsx` — updated: inline modal stub removed; `<TaskModal />` imported and rendered
- `web/src/api.ts` — updated: `getGSDFile` returns `.content`; `startAgent`/`abortAgent` added
- `web/src/state.ts` — updated: `agentRunning` + `agentLogLines` signals added
