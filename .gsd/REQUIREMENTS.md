# Requirements

This file is the explicit capability and coverage contract for the project.

## Active

### R001 — Project Workspace Switching
- Class: primary-user-loop
- Status: active
- Description: User can switch between git repositories in ~/IdeaProjects/ as the active project. Each project has an isolated workspace (kanban board + terminal sessions).
- Why it matters: The whole point — one app for all your projects without juggling tabs or state
- Source: user
- Primary owning slice: M001/S02
- Supporting slices: M001/S04
- Validation: validated (S04 — full browser flow: project switcher renders discovered repos, URL param drives state, board/sessions/labels reload on switch)
- Notes: Discovery is git repos only (presence of .git dir). Active project stored in URL param (`?project=name`). GET /workspace/api/projects live with active flag.

### R002 — Per-Project Kanban Board
- Class: primary-user-loop
- Status: active
- Description: Each project has its own shared Kanban board. Tasks are scoped to the project and not visible from other projects.
- Why it matters: Core work tracking — without isolation, the board is useless across multiple projects
- Source: user
- Primary owning slice: M001/S03
- Supporting slices: M001/S01, M001/S04
- Validation: validated (S04 — full browser flow: tasks scoped to project, all CRUD works in browser, project isolation enforced end-to-end)
- Notes: Board is shared (all users of the project see the same board). Project scoping enforced at DB level (project_id FK) and API level (project-not-found 404 on all routes).

### R003 — Per-Project Terminal Sessions
- Class: primary-user-loop
- Status: active
- Description: tmux sessions are namespaced per project. Switching projects shows only that project's sessions. Sessions start with the project directory as the working directory.
- Why it matters: Terminal context must match the project you're working on
- Source: user
- Primary owning slice: M001/S02
- Supporting slices: M001/S04
- Validation: validated (S04 — session CRUD panel functional, ttyd iframe loads with correct project-scoped slug name verified via DevTools)
- Notes: Namespacing via tmux session name prefix: `{slug}_{session_name}` (underscore, not colon — D014). Session CRUD routes live.

### R004 — Multi-User Support
- Class: core-capability
- Status: active
- Description: Multiple users can use the app simultaneously. User identity is tracked per operation (who created a task, who is assigned).
- Why it matters: The board is shared — you need to know who did what
- Source: user
- Primary owning slice: M001/S01
- Supporting slices: M001/S03, M001/S04
- Validation: validated
- Notes: SQLite handles concurrent access via WAL mode. Validated in S01: FindOrCreate idempotency + WAL mode proven via contract tests.

### R005 — User Auto-Provisioning
- Class: core-capability
- Status: active
- Description: On first request from a new user, a user record is automatically created from the `Tailscale-User-Login` header value. No manual user management required.
- Why it matters: Zero-friction onboarding — existing Tailscale members just open the URL
- Source: user
- Primary owning slice: M001/S01
- Supporting slices: none
- Validation: validated
- Notes: `Tailscale-User-Login` is the canonical identity. Caddy guarantees this header for all tailnet requests. Localhost bypass uses `dev@local`. Validated in S01: header extraction, dev@local fallback, name derivation proven via contract tests.

### R006 — Card Detail Modal
- Class: primary-user-loop
- Status: active
- Description: Cards have a detail modal with: full markdown-rendered description, assignee picker (team members), color labels, due date. Editing the modal updates the card live.
- Why it matters: The prototype has no card detail — you can't write meaningful task context
- Source: user
- Primary owning slice: M001/S04
- Supporting slices: M001/S03
- Validation: validated (S04 — full modal flow: open, edit all fields, live markdown preview, save via PUT, delete via DELETE; all 6 markdown patterns confirmed)
- Notes: Markdown rendered client-side with an embedded micro-renderer (no external CDN dependency)

### R007 — Drag Reorder Within Columns
- Class: primary-user-loop
- Status: active
- Description: Cards can be reordered within a column by drag-and-drop. Order is persisted.
- Why it matters: Priority ordering within a status is a fundamental kanban feature
- Source: user
- Primary owning slice: M001/S03
- Supporting slices: M001/S04
- Validation: validated (S04 — within-column PATCH reorder verified; correct before_id/after_id for prepend/append/middle cases; order persists on reload)
- Notes: Stored as float `position` field; gaps left for future inserts (1000, 2000, 3000...). Reposition uses midpoint algorithm.

### R008 — Card Labels / Tags
- Class: primary-user-loop
- Status: active
- Description: Color-coded labels can be created per project and applied to cards. Multiple labels per card.
- Why it matters: Categorization without columns — type, priority, team
- Source: user
- Primary owning slice: M001/S03
- Supporting slices: M001/S04
- Validation: validated (S04 — label create/assign/clear all work in modal; 409 duplicate handled inline; colored chips render on cards)
- Notes: Labels are project-scoped. Many-to-many via task_labels join table. Duplicate detection via ErrLabelExists sentinel (HTTP 409).

### R009 — SQLite Persistence
- Class: quality-attribute
- Status: active
- Description: All data (users, projects, tasks, labels) stored in SQLite with WAL mode. Replaces the flat JSON store.
- Why it matters: JSON can't handle concurrent writes safely across multiple users and projects
- Source: inferred
- Primary owning slice: M001/S01
- Supporting slices: none
- Validation: validated
- Notes: File at `~/.local/share/workspace-manager/data.db`. Migration: existing tasks.json tasks auto-migrated to the "workspace" project on first startup. Validated in S01: WAL mode, FK enforcement, 5-table schema, atomic migration all proven via contract tests.

### R010 — Real-Time Board Updates
- Class: core-capability
- Status: active
- Description: When any user creates, moves, or edits a card, all other users viewing the same project board see the change within ~1 second — without a page reload.
- Why it matters: Multi-user board without live updates is painful — you're always out of sync
- Source: inferred
- Primary owning slice: M001/S05
- Supporting slices: M001/S04
- Validation: validated (S05 — two-tab SSE fan-out confirmed via dual curl streams; task_created/task_deleted/label_created all delivered to both subscribers < 100ms; TestProjectEvents_SSE proves HTTP streaming path; frontend reconnect loop confirmed)
- Notes: Server-Sent Events (SSE). One SSE stream per project. Broadcasts on any task/label mutation.

### R011 — Task Archive
- Class: primary-user-loop
- Status: active
- Description: Done tasks can be archived — they disappear from the default board view. A toggle in the board header reveals archived tasks. Archival status survives restart.
- Why it matters: Keeps the done column clean without destroying history
- Source: user
- Primary owning slice: M002/S01
- Supporting slices: M002/S03
- Validation: validated (M002/S03 — archive button on done-status non-archived cards; archived tasks filter from default view; toggle reveals with archived-card CSS; TestProjectTasks_Archive + TestProjectTasks_ArchiveSSE pass; SQLite WAL persistence confirmed)
- Notes: archived column: INTEGER NOT NULL DEFAULT 0. ?include_archived=true query param (case-sensitive). SSE task_updated fires on archive/unarchive.

### R012 — Parent/Child Tasks
- Class: primary-user-loop
- Status: active
- Description: Tasks have parent/child relationships. Parent cards show a child count badge. The card detail modal lists subtasks and shows a parent link. A subtask can be created from within the parent modal.
- Why it matters: Hierarchy for breaking down work without losing board simplicity
- Source: user
- Primary owning slice: M002/S01
- Supporting slices: M002/S03
- Validation: validated (M002/S03 — child count badge visible on parent cards; subtask list in modal; Add Subtask POST+PUT two-step creates and links child; parent picker excludes self/direct children; scroll-to-parent flash animation; TestProjectTasks_ParentChild + TestBulkCountChildren pass)
- Notes: parent_id: nullable INTEGER FK to tasks(id). No cascade on parent delete. Cycle guard for direct A→B→A only (not deep chains). POST /tasks still requires two-step to set parent_id (D035).

### R013 — Quake Terminal Toggle
- Class: primary-user-loop
- Status: active
- Description: The terminal slides up and down with the tilde (~) key. A mode indicator is always visible showing CMD or TERM. Double-ESC switches modes. In CMD mode, keyboard events stay in the browser; in TERM mode, input flows to the ttyd iframe.
- Why it matters: Keyboard-driven terminal access without losing board context
- Source: user
- Primary owning slice: M002/S02
- Supporting slices: none
- Validation: validated (M002/S02 — ~ toggles terminal; #mode-badge always visible; double-ESC flips mode within 400ms window; focus-trap div pattern isolates iframe keyboard; state.termMode readable in console)
- Notes: Focus-trap pattern (D027): tabIndex=0 div with pointer-events:none over iframe in CMD mode. double-ESC timer via Date.now() + state.lastEscTime (D028). Modal Escape resets lastEscTime to 0. Full iframe input test requires live ttyd session.

### R014 — Terminal Maximize
- Class: primary-user-loop
- Status: active
- Description: The terminal can be maximized to fill the full viewport via a CSS overlay. Double-ESC or a close button returns to normal layout.
- Why it matters: Full-screen terminal without leaving the workspace UI
- Source: user
- Primary owning slice: M002/S02
- Supporting slices: none
- Validation: validated (M002/S02 — toggleMaximize() sets position:fixed;inset:0 z-index:950; below modal z-index:1000; double-ESC while maximized exits maximize first; state.termMaximized tracks state)
- Notes: CSS overlay, not browser Fullscreen API. Pre-maximize expanded/collapsed state saved and restored on exit (D029).

### R015 — GSD File Browser
- Class: primary-user-loop
- Status: active
- Description: The workspace sidebar has a GSD panel. User can browse .gsd/ planning files for the active project, click any file, and read it rendered as markdown.
- Why it matters: Planning documents visible alongside the board — closes the plan-track loop
- Source: user
- Primary owning slice: M002/S04
- Supporting slices: none
- Validation: validated (M002/S04 — GSD tab activates panel; expand/collapse file tree; clicking file renders via renderMarkdown(); ← Board restores kanban; TestProjectGSD_Files + TestProjectGSD_File + TestProjectGSD_FileTraversal pass; path traversal blocked 400)
- Notes: GET /gsd/files returns recursive tree. Path validation: filepath.Clean + gsdRoot + os.PathSeparator prefix check (trailing separator load-bearing). Missing .gsd/ returns 200 with empty tree.

### R016 — GSD Structure Panel
- Class: primary-user-loop
- Status: active
- Description: The GSD panel shows the parsed milestone/slice/task hierarchy for the active project — milestone and slice names with done/pending indicators — linking to the full file viewer.
- Why it matters: At-a-glance milestone progress without opening files
- Source: user
- Primary owning slice: M002/S04
- Supporting slices: none
- Validation: validated (M002/S04 — structure accordion shows ✓/○ per slice; milestone header click opens roadmap in markdown viewer; TestProjectGSD_Structure parses [x]/[ ] correctly)
- Notes: GET /gsd/structure parses *-ROADMAP.md files in milestones/M*/ dirs. Only milestone headers are clickable; slice rows are display-only (known limitation — deferred). Regex pair: H1 title + [x]/[ ] slice entries.

### R017 — GSD Agent Integration
- Class: primary-user-loop
- Status: active
- Description: User can click Run Agent on a kanban task. The task card gains a running indicator. Agent output streams live into a log view in the card modal. On successful agent exit, the task auto-advances to the next status column.
- Why it matters: Closes the plan-track-execute loop — agent runs are visible and tied to tasks
- Source: user
- Primary owning slice: M002/S05
- Supporting slices: M002/S01, M002/S04
- Validation: validated (M002/S05 — TestProjectTaskAgent_Start/Abort/AutoAdvance/AlreadyRunning all pass; browser UAT: ▶ Run → 202, ⟳ Running indicator, teal border, agent_log streaming in modal, Abort clears state, agent_end → PUT auto-advance to next status column; task_updated SSE fires post-advance)
- Notes: Success via agent_end sentinel string (D037), not exit code. nextStatus: planning→in_progress→testing→done. 503 when gsd not in PATH. 409 on double-POST. Auto-advance PUT uses full D033 payload. gsd --mode rpc protocol unverified against real binary — agent_end sentinel is strings.Contains (robust to surrounding JSON).

### R022 — Vite + TypeScript + Preact Build Pipeline
- Class: quality-attribute
- Status: active
- Description: The frontend build uses Vite 8 with TypeScript strict mode and Preact. `npm run build` inside `web/` produces `web/dist/` which Go embeds. The CMake pipeline runs `npm run build` before `go build`.
- Why it matters: Replaces the 2150-line vanilla JS monolith with a typed, modular, maintainable codebase
- Source: user
- Primary owning slice: M003/S02
- Supporting slices: M003/S03, M003/S04, M003/S05
- Validation: unmapped
- Notes: Vite base path must be `/workspace` to match Go server mount point. Go embed changes from `//go:embed web/index.html` (single file) to `//go:embed all:web/dist` (directory). Static file serving in server.go changes from raw byte write to `http.FileServer`.

### R023 — Lint Enforcement — Warnings Are Build Failures
- Class: quality-attribute
- Status: active
- Description: ESLint runs on every build. Any ESLint warning or error fails `npm run build`. TypeScript strict mode is active (no implicit any, strict null checks). The CMake pipeline inherits this — `make build` fails if lint fails.
- Why it matters: Prevents warning accumulation and type drift; enforces standards from day one, not after the fact
- Source: user
- Primary owning slice: M003/S02
- Supporting slices: M003/S05
- Validation: unmapped
- Notes: Use `vite-plugin-checker` for TypeScript type checking on a separate process during build. ESLint configured with `@typescript-eslint` ruleset. `--max-warnings 0` flag in ESLint invocation.

### R024 — Playwright E2E Test Suite (Critical Paths)
- Class: quality-attribute
- Status: active
- Description: A Playwright test suite covers the critical paths of the app: project list render, project switching, session CRUD, kanban board render, card open/edit/save, quick-create, cross-column drag, SSE update propagation, archive toggle, subtask count badge. Tests run against the real Go server (no mocks). They pass before migration starts and pass again after migration completes.
- Why it matters: Framework-agnostic migration safety net — the only way to prove behavior is preserved through a full frontend rewrite
- Source: user
- Primary owning slice: M003/S01
- Supporting slices: M003/S05
- Validation: unmapped
- Notes: Tests run against the server at `:7690`. Playwright config uses `webServer` to optionally start the server if not already running. Must pass green against vanilla JS (S01) and green again against Preact (S05).

### R025 — Preact Component Architecture
- Class: quality-attribute
- Status: active
- Description: The frontend is decomposed into focused Preact components with TypeScript types. Each component has a single responsibility. Global state uses Preact signals. No component exceeds ~200 lines.
- Why it matters: The 2150-line monolith makes every change a mine-field — proper component boundaries restore the ability to reason about and modify individual features
- Source: user
- Primary owning slice: M003/S03
- Supporting slices: M003/S04
- Validation: unmapped
- Notes: Component tree: App → Sidebar (ProjectList, ProjectItem, SessionPanel) + Main (BoardHeader, KanbanBoard → KanbanColumn → TaskCard) + TaskModal + QuakeTerminal + GSDViewer. TypeScript interfaces for all API shapes in `web/src/types.ts`.

### R026 — Go Embed Modernization
- Class: quality-attribute
- Status: active
- Description: The Go binary embeds `web/dist/` as a directory via `embed.FS`. The server serves static assets via `http.FileServer` with the embedded FS. SPA routing: all non-API `/workspace/*` requests serve `index.html`.
- Why it matters: Single-file embed breaks with Vite — hashed asset filenames require directory serving
- Source: inferred
- Primary owning slice: M003/S02
- Supporting slices: none
- Validation: unmapped
- Notes: `//go:embed all:web/dist`. Strip `web/dist` prefix from embed.FS before handing to `http.FileServer`. SPA fallback: handle catches `/workspace/*` after API routes, serves `index.html` for unmatched paths.

## Deferred

### R018 — Custom Kanban Columns
- Class: differentiator
- Status: deferred
- Description: Users can create, rename, or delete columns per project beyond the fixed four.
- Why it matters: Different projects have different workflows
- Source: inferred
- Primary owning slice: none
- Supporting slices: none
- Validation: unmapped
- Notes: Fixed 4-column schema is simpler and sufficient for now. Add after M002 if requested. Was R011 in M001 planning; renumbered to R018 in M002 roadmap.

### R019 — Card Activity / Comments
- Class: differentiator
- Status: deferred
- Description: Cards have an activity log showing who changed what and when. Comment thread on each card.
- Why it matters: Useful for async team communication around tasks
- Source: inferred
- Primary owning slice: none
- Supporting slices: none
- Validation: unmapped
- Notes: Requires more complex schema. Defer until kanban core is stable. Was R012 in M001 planning; renumbered to R019 in M002 roadmap.

## Out of Scope

### R020 — Email / Push Notifications
- Class: anti-feature
- Status: out-of-scope
- Description: No email or push notifications for card changes or due dates.
- Why it matters: Prevents scope creep; this is a local tool, not a project management SaaS
- Source: inferred
- Primary owning slice: none
- Supporting slices: none
- Validation: n/a
- Notes: If needed later, add as a separate service. Was R013 in M001 planning; renumbered to R020 in M002 roadmap.

### R021 — File Attachments on Cards
- Class: anti-feature
- Status: out-of-scope
- Description: No file uploads or attachments on cards.
- Why it matters: Prevents storage complexity; files belong in the git repo
- Source: inferred
- Primary owning slice: none
- Supporting slices: none
- Validation: n/a
- Notes: Out of scope permanently for this tool. Was R014 in M001 planning; renumbered to R021 in M002 roadmap.

## Traceability

| ID | Class | Status | Primary owner | Supporting | Proof |
|---|---|---|---|---|---|
| R001 | primary-user-loop | active | M001/S02 | M001/S04 | validated (S04) |
| R002 | primary-user-loop | active | M001/S03 | M001/S01, M001/S04 | validated (S04) |
| R003 | primary-user-loop | active | M001/S02 | M001/S04 | validated (S04) |
| R004 | core-capability | active | M001/S01 | M001/S03, M001/S04 | validated (S01) |
| R005 | core-capability | active | M001/S01 | none | validated (S01) |
| R006 | primary-user-loop | active | M001/S04 | M001/S03 | validated (S04) |
| R007 | primary-user-loop | active | M001/S03 | M001/S04 | validated (S04) |
| R008 | primary-user-loop | active | M001/S03 | M001/S04 | validated (S04) |
| R009 | quality-attribute | active | M001/S01 | none | validated (S01) |
| R010 | core-capability | active | M001/S05 | M001/S04 | validated (S05) |
| R011 | primary-user-loop | active | M002/S01 | M002/S03 | validated (M002/S03) |
| R012 | primary-user-loop | active | M002/S01 | M002/S03 | validated (M002/S03) |
| R013 | primary-user-loop | active | M002/S02 | none | validated (M002/S02) |
| R014 | primary-user-loop | active | M002/S02 | none | validated (M002/S02) |
| R015 | primary-user-loop | active | M002/S04 | none | validated (M002/S04) |
| R016 | primary-user-loop | active | M002/S04 | none | validated (M002/S04) |
| R017 | primary-user-loop | active | M002/S05 | M002/S01, M002/S04 | validated (M002/S05) |
| R022 | quality-attribute | active | M003/S02 | M003/S03, S04, S05 | unmapped |
| R023 | quality-attribute | active | M003/S02 | M003/S05 | unmapped |
| R024 | quality-attribute | active | M003/S01 | M003/S05 | unmapped |
| R025 | quality-attribute | active | M003/S03 | M003/S04 | unmapped |
| R026 | quality-attribute | active | M003/S02 | none | unmapped |
| R018 | differentiator | deferred | none | none | unmapped |
| R019 | differentiator | deferred | none | none | unmapped |
| R020 | anti-feature | out-of-scope | none | none | n/a |
| R021 | anti-feature | out-of-scope | none | none | n/a |

## Coverage Summary

- Active requirements: 22
- Mapped to slices: 22
- Validated: 17 (R001–R017)
- Unmapped active requirements: 0
