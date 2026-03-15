---
estimated_steps: 7
estimated_files: 4
---

# T03: Kanban board, TaskCard, modal stub — E2E green

**Slice:** S03 — Core Layout Components
**Milestone:** M003

## Description

Build the kanban rendering layer (KanbanBoard → KanbanColumn → TaskCard) and wire a minimal modal stub in App. After this task all 8 targeted E2E tests for S03 must pass green, and `npm run build` must remain clean.

## Steps

1. Write `web/src/components/KanbanColumn.tsx`:
   - Props: `status: TaskStatus`, `label: string`, `tasks: Task[]`, `onCardClick: (t: Task) => void`
   - Renders `<div class="kanban-col" data-status={status}>` (hidden via `style={{display: activeProject.value ? 'flex' : 'none'}}`)
   - `<div class="kanban-col-header"><span>{label}</span><span class="col-count">{tasks.length}</span></div>`
   - Maps `tasks` to `<TaskCard key={t.id} task={t} onClick={() => onCardClick(t)} />`
   - `data-status` values must be exactly: `planning`, `in_progress`, `testing`, `done`

2. Write `web/src/components/TaskCard.tsx`:
   - Props: `task: Task`, `onClick: () => void`
   - Renders `<div class={`task-card${task.archived ? ' archived-card' : ''}`} data-id={String(task.id)} onClick={onClick}>`
   - `<div class="task-card-title">{task.title}</div>`
   - Label chips: map `task.labels` to `<span class="label-chip" style={{background: l.color, color: labelTextColor(l.color)}}>{l.name}</span>`
   - Assignee badge: `task.assignee && <span class="label-chip">{task.assignee.name}</span>`
   - Due date badge: `task.due_date && <span class="label-chip">{task.due_date}</span>`
   - Child count badge: `task.child_count > 0 && <span class="child-count-badge">▸ {task.child_count} subtask(s)</span>`
   - Archive button: only when `task.status === 'done' && !task.archived` — renders `<button class="task-archive-btn" onClick={handleArchive}>Archive</button>`. `handleArchive` calls `updateTask(project, task.id, {title: task.title, description: task.description || '', status: task.status, archived: true})` then `loadTasks()`. Stop event propagation in `handleArchive` (D033: include title/status/description in archive PUT).
   - No drag events (S04 scope)
   - Imports: `labelTextColor` from `../api`, `activeProject`, `loadTasks` from `../state`, `updateTask` from `../api`

3. Write `web/src/components/KanbanBoard.tsx`:
   - Renders `<div id="kanban-area">` with 4 `<KanbanColumn>` instances
   - Column config: `[{status:'planning',label:'Planning'}, {status:'in_progress',label:'In Progress'}, {status:'testing',label:'Testing'}, {status:'done',label:'Done'}]`
   - Filters `tasks.value` by status for each column (include archived tasks only when `showArchived.value`)
   - Passes `onCardClick` down to each column
   - Imports: `tasks`, `showArchived` from `../state`

4. Add modal stub and wire board into `App.tsx`:
   - Add `modalTask` as a module-level signal in state.ts: `export const modalTask = signal<Task | null>(null)` — OR as a local signal import in App. Use module-level in state.ts for simplicity.
   - Update `App.tsx` to import `modalTask` from state and render `<KanbanBoard onCardClick={(t) => { modalTask.value = t; }} />` inside `<main id="main">`
   - Add modal stub below the main area (still inside the app root):
     ```tsx
     <div
       id="modal-overlay"
       style={{ display: modalTask.value ? 'flex' : 'none' }}
       onClick={() => { modalTask.value = null; }}
     >
       <div id="modal" onClick={(e) => e.stopPropagation()}>
         <input id="modal-title" value={modalTask.value?.title ?? ''} readOnly />
         <button id="modal-save">Save</button>
         <button id="modal-close" onClick={() => { modalTask.value = null; }}>✕</button>
       </div>
     </div>
     ```
   - The modal stub satisfies the E2E selector contract (`#modal-overlay`, `#modal-title`, `#modal-save`). Full save/delete logic is S04.

5. Ensure `loadTasks()` in `state.ts` filters: when calling `getTasks`, pass `showArchived.value` as the `includeArchived` arg — the `archive-toggle.spec.ts` test requires archived cards to appear after toggle and disappear before it.

6. Run `npm run build` — fix any TypeScript errors or lint warnings.

7. Run the 8 E2E tests. Fix any selector mismatches:
   - If `task-modal-open.spec.ts` fails because modal is not visible: check `modalTask.value` is being set on card click and the `display` style is applied.
   - If `archive-toggle.spec.ts` fails: check `showArchived.value` toggle and `loadTasks()` re-fetch with `include_archived=true`.
   - If `subtask-badge.spec.ts` fails: check `task.child_count > 0` guard and `▸ N subtask(s)` text format.

## Must-Haves

- [ ] `KanbanColumn.tsx` renders `.kanban-col[data-status="..."]`, `.kanban-col-header`, `.col-count`
- [ ] `TaskCard.tsx` renders `.task-card[data-id]`, `.task-card-title`, `.child-count-badge` (when `child_count > 0`), `.task-archive-btn` (done + non-archived only), `.label-chip`, `archived-card` class when archived
- [ ] Modal stub in `App.tsx`: `#modal-overlay` hidden by default, shown on card click; contains `#modal-title` and `#modal-save`
- [ ] `npm run build` exits 0, zero lint warnings
- [ ] All 8 E2E tests pass: kanban-columns, project-list, project-switch, session-create-delete, task-quick-create, archive-toggle, subtask-badge, task-modal-open

## Verification

```bash
cd web && npm run build
# exits 0

npx playwright test \
  kanban-columns.spec.ts \
  project-list.spec.ts \
  project-switch.spec.ts \
  session-create-delete.spec.ts \
  task-quick-create.spec.ts \
  archive-toggle.spec.ts \
  subtask-badge.spec.ts \
  task-modal-open.spec.ts
# all 8 pass
```

## Observability Impact

- Signals added: `modalTask: Signal<Task | null>` in `state.ts` — inspectable in browser console as `import('./state').then(m => m.modalTask.value)`
- Failure state exposed: if card click doesn't open modal, `modalTask.value` being `null` after click is the diagnostic signal

## Inputs

- `web/src/state.ts` (T01) — `tasks`, `showArchived`, `activeProject`, `loadTasks`
- `web/src/api.ts` (T01) — `updateTask`, `labelTextColor`
- `web/src/types.ts` (T01) — `Task`, `TaskStatus`
- `web/src/components/App.tsx` (T02) — layout shell to extend with board + modal

## Expected Output

- `web/src/components/KanbanBoard.tsx` — ~40 lines
- `web/src/components/KanbanColumn.tsx` — ~35 lines
- `web/src/components/TaskCard.tsx` — ~60 lines
- `web/src/components/App.tsx` — updated ~60 lines (board + modal stub)
- `web/src/state.ts` — updated with `modalTask` signal + `showArchived` in `loadTasks`
- All 8 E2E tests green
