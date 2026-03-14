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

## Deferred

### R011 — Custom Kanban Columns
- Class: differentiator
- Status: deferred
- Description: Users can create, rename, or delete columns per project beyond the fixed four.
- Why it matters: Different projects have different workflows
- Source: inferred
- Primary owning slice: none
- Supporting slices: none
- Validation: unmapped
- Notes: Fixed 4-column schema is simpler and sufficient for now. Add after M001 if requested.

### R012 — Card Activity / Comments
- Class: differentiator
- Status: deferred
- Description: Cards have an activity log showing who changed what and when. Comment thread on each card.
- Why it matters: Useful for async team communication around tasks
- Source: inferred
- Primary owning slice: none
- Supporting slices: none
- Validation: unmapped
- Notes: Requires more complex schema. Defer until kanban core is stable.

## Out of Scope

### R013 — Email / Push Notifications
- Class: anti-feature
- Status: out-of-scope
- Description: No email or push notifications for card changes or due dates.
- Why it matters: Prevents scope creep; this is a local tool, not a project management SaaS
- Source: inferred
- Primary owning slice: none
- Supporting slices: none
- Validation: n/a
- Notes: If needed later, add as a separate service

### R014 — File Attachments on Cards
- Class: anti-feature
- Status: out-of-scope
- Description: No file uploads or attachments on cards.
- Why it matters: Prevents storage complexity; files belong in the git repo
- Source: inferred
- Primary owning slice: none
- Supporting slices: none
- Validation: n/a
- Notes: Out of scope permanently for this tool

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
| R010 | core-capability | active | M001/S05 | M001/S04 | validated (S05 — broker fan-out confirmed; two-tab live updates < 100ms) |
| R011 | differentiator | deferred | none | none | unmapped |
| R012 | differentiator | deferred | none | none | unmapped |
| R013 | anti-feature | out-of-scope | none | none | n/a |
| R014 | anti-feature | out-of-scope | none | none | n/a |

## Coverage Summary

- Active requirements: 10
- Mapped to slices: 10
- Validated: 10 (R001–R010 — all proved through S01–S05 tests and browser flows)
- Unmapped active requirements: 0
