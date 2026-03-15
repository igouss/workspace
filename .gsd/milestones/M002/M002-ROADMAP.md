# M002: Enhanced Workspace — Task Hierarchy, Terminal UX, and GSD Integration

**Vision:** M002 adds four dimensions to the workspace: task hierarchy (parent/child tasks with board archival for clean done columns), a Quake-style terminal with a visible mode system, GSD planning documents surfaced inline next to the board, and a live agent dispatch surface where kanban cards trigger `gsd --mode rpc` runs with output streamed directly into the UI. When M002 is done, the workspace is a self-contained development loop: plan in GSD, track on the board, run the agent, watch it work.

## Success Criteria

- User can archive a done task — it disappears from the board. A toggle in the board header reveals archived tasks. Archival status survives restart.
- Tasks have parent/child relationships: parent cards show a child count badge; the card detail modal lists subtasks and shows a parent link; a subtask can be created from within the parent modal.
- The terminal slides up and down with the `~` tilde key. A mode indicator is always visible showing "CMD" or "TERM". Double-ESC switches modes. In CMD mode, keyboard events stay in the browser; in TERM mode, input flows into the ttyd iframe.
- The terminal can be maximized to fill the full viewport via a CSS overlay (not browser Fullscreen API). Double-ESC or a close button returns to normal layout.
- The workspace sidebar has a GSD panel. User can browse `.gsd/` planning files for the active project, click any file, and read it rendered as markdown using the existing micro-renderer.
- The GSD panel also shows the parsed milestone/slice/task hierarchy for the active project — milestone and slice names with done/pending indicators — linking to the full file viewer.
- User can click "Run Agent" on a kanban task. The task card gains a running indicator. Agent output streams live into a log view in the card modal. On successful agent exit, the task auto-advances to the next status column.

## Key Risks / Unknowns

- `gsd --mode rpc` JSON-line protocol — the exact protocol is unverified; subprocess lifecycle (crash, hang, bad exit code) needs robust handling with a clean abort path.
- Double-ESC interception with ttyd iframe — iframe keyboard events do not bubble to the parent document; requires a focus-capture overlay or postMessage contract, not a simple `document.keydown` listener.
- SQLite `ALTER TABLE` migration — `modernc.org/sqlite` runs migrations at startup; WAL mode + FK enforcement must remain intact after adding columns to the live `tasks` table.

## Proof Strategy

- `gsd --mode rpc` risk → retired in S05 by running a real agent on a real task in the project directory and watching JSON-line output stream into the browser log panel. If the `--mode rpc` flag doesn't exist, S05 falls back to `gsd auto` and documents the protocol assumption in DECISIONS.md.
- iframe keyboard isolation → retired in S02 by confirming that double-ESC fires correctly when the ttyd iframe is the active focus target. The focus-capture transparent overlay technique (a div with `tabIndex=0` positioned over the iframe in CMD mode) is the primary approach.
- SQLite migration → retired in S01 by running `go test ./... -race` with the new schema, verifying WAL mode and FK enforcement still hold via existing contract tests.

## Verification Classes

- Contract verification: `go test ./... -count=1 -race` — all packages; schema migration tests; new API endpoint tests; SSE subprocess streaming tests
- Integration verification: real `gsd --mode rpc` subprocess spawned from Go in S05; real .gsd/ file tree served and rendered in S04; real archive/parent DB operations in S01
- Operational verification: server restart with migrated schema (parent_id + archived columns) preserves all data; subprocess abort cleans up goroutines without leaking
- UAT / human verification: tilde key toggles terminal (visual animation); double-ESC mode switch is perceptibly responsive; agent log streaming is readable in real time; GSD panel renders actual project roadmap files

## Milestone Definition of Done

This milestone is complete only when all are true:

- All 5 slices marked `[x]` in this roadmap
- `go test ./... -count=1 -race` passes — all packages green, 0 failures
- `go build ./...` exits 0
- All 7 active requirements (R011–R017) validated with observable evidence
- Terminal tilde toggle and double-ESC mode switch confirmed working with ttyd iframe loaded
- Archived tasks confirmed filtered from default board view and restored via toggle
- Parent/child: child count badge visible on parent cards, subtask list in modal, persists after restart
- GSD panel: renders real `.gsd/` files from active project; structure panel shows real milestone/slice status
- Agent integration: real `gsd` run streams output to browser, task advances on success

## Requirement Coverage

- Covers: R011, R012, R013, R014, R015, R016, R017
- Partially covers: none
- Leaves for later: R018 (custom columns, deferred), R019 (card comments, deferred)
- Orphan risks: none — all 7 active requirements mapped to slices

## Slices

- [x] **S01: Task Data Model Evolution** `risk:medium` `depends:[]`
  > After this: `curl -X PUT .../tasks/1 -d '{"archived":true}'` removes a task from the default board list; GET returns it with `?include_archived=true`. The board shows an "Archive" button on done tasks, a toggle to reveal archived tasks, and `parent_id`/`child_count` in the task wire format. Verified by updated contract tests and visual board interaction.

- [x] **S02: Quake Terminal + Mode System** `risk:medium` `depends:[]`
  > After this: pressing `~` in command mode slides the terminal panel up/down with a CSS transition. A mode badge ("CMD" / "TERM") is always visible in the terminal bar. Double-ESC switches modes. A maximize button expands the terminal to full viewport (CSS overlay); double-ESC or a close button collapses it. Confirmed with ttyd iframe loaded and focused.

- [x] **S04: GSD Doc Viewer + Navigation Panel** `risk:low` `depends:[]`
  > After this: a GSD tab appears in the workspace sidebar. Clicking it shows the `.gsd/` file tree for the active project. Clicking a file renders it as markdown (using the existing micro-renderer). A structure panel shows the parsed milestone/slice/task hierarchy with done/pending indicators. Verified by loading the active project's own roadmap file.

- [x] **S03: Parent/Child Task UI** `risk:low` `depends:[S01]`
  > After this: parent task cards show a child count badge (e.g., "2 subtasks"). The card detail modal has a "Subtasks" section listing child tasks, and a "Parent" picker to set or clear a parent. A "Add Subtask" button creates a child task pre-linked to the current parent. Clicking the parent link scrolls to and highlights the parent card.

- [x] **S05: GSD Agent Integration** `risk:high` `depends:[S01,S04]`
  > After this: a "Run Agent" button appears on kanban task cards. Clicking it spawns `gsd --mode rpc` in the project directory, streams JSON-line output live into a log panel inside the card modal, and shows a running indicator on the card. An "Abort" button sends SIGTERM. On successful agent exit (exit code 0), the task auto-advances to the next status column. Verified by running a real `gsd` agent on a real task and watching the status transition.

---

## Boundary Map

### S01 → S03

Produces:
- `tasks` schema additions: `parent_id INTEGER REFERENCES tasks(id)` (nullable), `archived INTEGER NOT NULL DEFAULT 0` (boolean)
- `db.Task` struct fields: `ParentID *int64`, `Archived bool`
- `db.ListTasks(projectID int64, includeArchived bool)` — adds `WHERE archived = 0` filter when false
- `db.CountChildren(parentID int64) (int, error)` — count of direct child tasks for a parent
- `buildTaskJSON` wire format additions: `"parent_id": int|null`, `"archived": bool`, `"child_count": int`
- PUT /workspace/api/projects/{name}/tasks/{id} body: accepts `parent_id` (nullable int, nil = no change, 0 = clear parent), `archived` (bool)
- GET /workspace/api/projects/{name}/tasks: `?include_archived=true` query param overrides default filter
- SSE events: `task_updated` reused for archive/unarchive operations (existing event type, carries updated task JSON)

Consumes: nothing (first slice)

### S01 → S05

Produces:
- Task status state machine: `"planning"` → `"in_progress"` → `"testing"` → `"done"` — S05 uses this to compute next status on auto-advance
- Task wire format stable — agent integration reads `status` and `id` to PUT updated status after successful run

Consumes: nothing (foundational)

### S04 → S05

Produces:
- GET /workspace/api/projects/{name}/gsd/files → `{"tree": [{"name": "M002-ROADMAP.md", "path": ".gsd/milestones/M002/M002-ROADMAP.md", "type": "file"}, ...]}`
- GET /workspace/api/projects/{name}/gsd/file?path=.gsd/... → `{"path": "...", "content": "# M002 ..."}`
- GET /workspace/api/projects/{name}/gsd/structure → `{"milestones": [{"id": "M002", "title": "Enhanced Workspace", "slices": [{"id": "S01", "title": "Task Data Model Evolution", "done": false, "tasks": []}]}]}`
- Path validation: only paths under `<project_path>/.gsd/` permitted; path traversal (`../`) returns 400
- Frontend state: `state.gsdFiles`, `state.gsdActiveFile`, `state.gsdStructure` added to the global state object
- Agent integration uses the structure endpoint to correlate GSD slice/task IDs with kanban task context when constructing the rpc invocation

Consumes: nothing (independent slice)

### S02 → (nothing downstream)

Self-contained terminal UX feature. No produced interfaces consumed by other slices.

### S03 → (nothing downstream)

Self-contained parent/child UI layer on top of S01's API. No produced interfaces consumed by other slices.

### S05 → (nothing downstream)

Terminal cap of M002. No produced interfaces consumed by later slices.

---

## Implementation Notes

### S01: Schema Migration
`ALTER TABLE tasks ADD COLUMN parent_id INTEGER REFERENCES tasks(id)` runs in `applySchema` idempotently — if the column already exists, SQLite returns an error which must be detected and swallowed (check `strings.Contains(err.Error(), "duplicate column name")`). Same for `archived`. Do NOT recreate the schema from scratch — existing data must survive.

### S02: Keyboard Mode System
The iframe focus problem: when the ttyd iframe is focused, `document.keydown` does not fire in the parent. Solution: in CMD mode, a transparent full-coverage `div#focus-trap` (z-index above the iframe, pointer-events: none for mouse, but tabIndex=0 so keyboard events land in the parent document) intercepts keyboard. In TERM mode, the trap is hidden (`display:none`) so the iframe gets raw input. Double-ESC detection: track last-ESC timestamp in state; if a second ESC arrives within 400ms, flip the mode. The tilde key (`e.key === '~'` or `e.code === 'Backquote'` with no modifiers) toggles the terminal when in CMD mode.

### S04: GSD File Serving
Use `os.ReadDir` to build the file tree. Files are only served if their resolved absolute path starts with `filepath.Clean(project.Path + "/.gsd/")` — reject any path that escapes via `../`. The structure parser reads roadmap `.md` files and extracts `- [x]` / `- [ ]` lines using regex — no full markdown parser needed. Only reads `*-ROADMAP.md` and `*-PLAN.md` files for structure; all files available in the file viewer.

### S05: Subprocess Management
Use `os/exec.CommandContext` with a per-agent `context.CancelFunc` stored in a `sync.Map[taskID → cancel]`. On POST (start): create context, store cancel func, start goroutine that reads stdout line by line and calls `broker.Publish(projectName, Event{Type:"agent_log", Data:line})`. On DELETE (abort): retrieve and call cancel func. On goroutine exit: call `broker.Publish` with `agent_done` event carrying exit code. If exit code 0: GET the task first, then PUT with all existing field values (`title`, `description`, `status`→next) — bare `{status: next}` will silently zero `title` and `description` (D033; `UpdateTask` always overwrites these fields). Use PUT not PATCH — PATCH is position-reorder only. The SSE broker already exists (M001 S05) — agent events reuse the same project-scoped stream, distinguished by event type prefix `"agent_"`.

Frontend note: `web/index.html` is `go:embed`'d — server restart required after every frontend edit (D034). Before auto-advancing a task's status, check `state.modalTaskId` — if the task's modal is open, refresh the modal after the PUT so the user sees the updated status rather than stale content.
