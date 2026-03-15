# Project

## What This Is

Workspace Manager — a single-binary Go web app that manages your development environment through a browser UI. Runs on the homelab, gated behind Tailscale + Pocket-ID auth. Provides tmux terminal sessions and a shared Kanban board, scoped per project.

## Core Value

A developer opens the browser, picks a project, sees the shared team board for that project, opens a terminal scoped to that project's directory. Everything in one tab. No friction.

## Current State

Deployed at `:7690` (behind Caddy at `/workspace`). Working features:
- **Multi-project switcher** — sidebar lists all git repos in ~/IdeaProjects/, URL `?project=name` drives active project
- **Per-project session panel** — create/delete tmux sessions scoped to project; click to open ttyd iframe with correct slug-prefixed session name
- **Full kanban board** — 4 columns (planning/in_progress/testing/done), tasks sorted by position, label chips, assignee badges, due date badges
- **Quick-create form** — add tasks from board header
- **Within-column drag reorder** — PATCH /position with correct before_id/after_id; order persists
- **Cross-column drag** — PUT /tasks/:id with new status; no PATCH
- **Card detail modal** — title, status, assignee picker, description textarea + live markdown preview, labels with color picker, due date, save (PUT), delete (DELETE)
- **Inline markdown renderer** — headers, bold, italic, lists, code blocks, inline code; XSS-safe
- **Label management** — create per-project labels with color; assign/unassign in modal; 409 duplicate handled
- **Real-time SSE** — EventSource streams live task/label mutations to all connected tabs; 2s reconnect on error; < 100ms fan-out latency confirmed
- **SQLite persistence** — WAL mode, all data survives restart
- **User auto-provisioning** — Tailscale-User-Login header; dev@local fallback

- **Task archive + parent/child** — archived tasks hidden from board (toggle to reveal); parent_id/archived schema; child count badge; PUT accepts parent_id and archived fields
- **Quake terminal** — ~ key toggles terminal slide up/down; CMD/TERM mode badge; double-ESC mode switch; maximize overlay; focus-trap pattern for iframe keyboard isolation
- **GSD Doc Viewer** — GET /gsd/files, /gsd/file, /gsd/structure; sidebar GSD tab with file tree (expand/collapse), structure accordion (✓/○), inline markdown viewer

- **GSD Agent Integration** — POST /tasks/{id}/agent spawns `gsd` subprocess in project dir; stdout streams as `agent_log` SSE events; `agent_end` sentinel triggers auto-advance to next status column via PUT; DELETE /tasks/{id}/agent sends SIGTERM; ▶ Run button on all task cards with ⟳ Running indicator and teal border; scrollable log panel in card modal; Abort button; 409 on double-run; 503 when gsd not in PATH

M001 complete. M002 complete. All 5 slices done. All 10 active requirements (R001–R010) validated. 7 packages, all tests green with -race.

## Architecture / Key Patterns

- Go 1.25, `modernc.org/sqlite` (pure Go, no CGO)
- `internal/manager` — tmux subprocess wrapper; slug-based session namespacing (`{slug}_{session}`)
- `internal/projects` — `Discover(root)` scans for `.git` dirs; returns `[]Project{Name, Path}`
- `internal/kanban` — task store (JSON → SQLite in M001)
- `internal/db` — SQLite layer: users, projects (S01+S02), tasks/labels (S03)
- `internal/auth` — middleware: `Tailscale-User-Login` header → auto-provision user → attach to context
- `internal/server` — HTTP mux; routes for sessions, tasks, projects
- `web/index.html` — entire frontend, embedded via `//go:embed`, vanilla JS + fetch
- Deploy: CMake pipeline (test → build → `systemctl --user restart workspace-manager`)
- Auth: Caddy injects `Tailscale-User-Login` header for all tailnet requests

## Capability Contract

See `.gsd/REQUIREMENTS.md` for the explicit capability contract, requirement status, and coverage mapping.

## Milestone Sequence

- [x] M001: Full multi-project workspace — project switching, shared kanban, multi-user, full card detail, real-time updates
  - [x] S01: SQLite Foundation + Auth — complete
  - [x] S02: Project System — complete
  - [x] S03: Kanban v2 Backend — complete
  - [x] S04: Frontend v2 — complete
  - [x] S05: Real-Time SSE — complete
- [x] M002: Enhanced Workspace — Task Hierarchy, Terminal UX, and GSD Integration
  - [x] S01: Task Data Model Evolution — complete (parent_id/archived schema, full wire format, 11 new contract tests)
  - [x] S02: Quake Terminal + Mode System — complete
  - [x] S03: Parent/Child Task UI — complete
  - [x] S04: GSD Doc Viewer + Navigation Panel — complete
  - [x] S05: GSD Agent Integration — complete (subprocess spawn, SSE streaming, auto-advance on agent_end)
  - [x] S03: Parent/Child Task UI — complete (archive toggle, child count badge, parent picker, subtask list, scroll-to-parent highlight)
  - [x] S04: GSD Doc Viewer + Navigation Panel — complete (3 GSD endpoints, sidebar tab, file tree, structure panel, markdown viewer)
  - [ ] S05: GSD Agent Integration (depends: S01 ✅, S04)
