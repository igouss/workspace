---
estimated_steps: 6
estimated_files: 6
---

# T01: Foundation — signals install, CSS port, types/api/state

**Slice:** S03 — Core Layout Components
**Milestone:** M003

## Description

Install `@preact/signals`, port the monolith CSS wholesale, and write the three foundational modules (`types.ts`, `api.ts`, `state.ts`) that every component depends on. No rendering changes — this task is pure data layer. Verifiable by a clean build.

## Steps

1. `cd web && npm install @preact/signals` — verify no peer dep errors; confirm `npm run build` still exits 0.
2. Extract CSS lines 7–648 from `git show 1c13e67:web/index.html` into `web/src/styles.css`. This is verbatim copy — do not rename classes, change selectors, or alter values.
3. Add `import './styles.css'` to `web/src/main.tsx` before the `render()` call.
4. Write `web/src/types.ts` — TypeScript interfaces matching server.go wire shapes exactly:
   - `Task` (id, project_id, title, description, status, position, assignee, due_date, created_by, created_at, updated_at, labels, parent_id, archived, child_count)
   - `Project` (name, path, active)
   - `Session` (name, attached)
   - `Label` (id, project_id, name, color)
   - `User` (id, login, name)
   - `TreeNode` (name, path, type, children?)
   - `GSDStructure` with nested milestone/slice shape
   - `TaskStatus` as `'planning' | 'in_progress' | 'testing' | 'done'` type alias
5. Write `web/src/api.ts`:
   - All fetch URLs use `/workspace/api/...` absolute paths
   - Typed wrappers: `getProjects()`, `getSessions(project)`, `createSession(project, name)`, `deleteSession(project, name)`, `getTasks(project, includeArchived?)`, `createTask(project, title, status?)`, `updateTask(project, id, body)`, `deleteTask(project, id)`, `repositionTask(project, id, beforeId, afterId)`, `getLabels(project)`, `createLabel(project, name, color)`, `deleteLabel(project, id)`, `setTaskLabels(project, taskId, labelIds)`, `getUsers()`
   - `labelTextColor(hexColor: string): string` — returns `'#000'` or `'#fff'` based on luminance (port the monolith's formula exactly: parse RGB, apply 0.299R + 0.587G + 0.114B relative luminance, threshold 128)
   - No `console.log` anywhere
6. Write `web/src/state.ts`:
   - Import `signal` from `@preact/signals`
   - Module-level signals: `activeProject` (`Signal<string | null>`), `projects` (`Signal<Project[]>`), `tasks` (`Signal<Task[]>`), `sessions` (`Signal<Session[]>`), `labels` (`Signal<Label[]>`), `users` (`Signal<User[]>`), `showArchived` (`Signal<boolean>`), `showGSD` (`Signal<boolean>`)
   - Initialize `activeProject` from `new URLSearchParams(window.location.search).get('project')` on module load
   - `loadProjects()`: fetches `getProjects()`, sets `projects.value`; if `activeProject.value` is set and in the list, calls `switchProject(activeProject.value)`
   - `switchProject(name: string)`: sets `activeProject.value = name`, pushes `?project=${name}` via `history.pushState`, calls `loadTasks()`, `loadSessions()`, `loadLabels()`
   - `loadTasks()`: fetches `getTasks(activeProject.value!, showArchived.value)`, sets `tasks.value`
   - `loadSessions()`: fetches `getSessions(activeProject.value!)`, sets `sessions.value`
   - `loadLabels()`: fetches `getLabels(activeProject.value!)`, sets `labels.value`
   - `loadUsers()`: fetches `getUsers()`, sets `users.value`
   - All functions guard against `activeProject.value === null` where applicable

## Must-Haves

- [ ] `@preact/signals` in `web/package.json` devDependencies and installed in `node_modules`
- [ ] `npm run build` exits 0 after all changes
- [ ] `web/src/styles.css` contains the full monolith CSS (all class names preserved verbatim)
- [ ] `types.ts` — all 7 interface/type definitions with correct field types (no `any`)
- [ ] `api.ts` — all 14 fetch wrappers typed; `labelTextColor()` present; zero `console.log`
- [ ] `state.ts` — 8 module-level signals; `activeProject` initialized from URL; `switchProject()` pushes history; `loadTasks()` respects `showArchived`

## Verification

```bash
cd web && npm run build
# exits 0

grep '@preact/signals' web/package.json
# shows version entry

grep 'labelTextColor' web/src/api.ts
# present

grep 'activeProject' web/src/state.ts | head -5
# shows signal declaration and URL init
```

## Observability Impact

- **Signal state**: After `loadProjects()` runs, `projects.value` and `activeProject.value` are readable in browser console (`import { projects, activeProject } from '/src/state.ts'` in DevTools). Any fetch error surfaces as a thrown exception — not swallowed.
- **API failures**: All `req<T>()` calls throw on non-OK responses with status + body text. Caller stack traces are visible in DevTools console and Playwright test output.
- **Diagnostic command**: `curl http://localhost:7690/workspace/api/projects` verifies the projects endpoint this layer depends on. A 404 or error here means the Go server isn't running or the route changed.
- **Failure state**: If `@preact/signals` import fails at runtime, the JS bundle throws at module load — page is blank and DevTools shows "Cannot resolve module". Observable immediately.

## Inputs

- `git show 1c13e67:web/index.html` — CSS lines 7–648; endpoint paths and API shapes from monolith JS
- `internal/server/server.go` — `taskJSON`, `labelJSON`, `userJSON` struct field names for wire format
- `web/src/main.tsx` — entry point where CSS import goes

## Expected Output

- `web/src/styles.css` — ~640 lines of verbatim monolith CSS
- `web/src/types.ts` — ~60 lines of TypeScript interfaces
- `web/src/api.ts` — ~100 lines of typed fetch wrappers + `labelTextColor`
- `web/src/state.ts` — ~80 lines of signals + load functions
- `web/src/main.tsx` — updated with CSS import
- `web/package.json` — `@preact/signals` added
