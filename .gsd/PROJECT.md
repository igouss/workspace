# Project

## What This Is

Workspace Manager — a single-binary Go web app that manages your development environment through a browser UI. Runs on the homelab, gated behind Tailscale + Pocket-ID auth. Provides tmux terminal sessions and a shared Kanban board, scoped per project.

## Core Value

A developer opens the browser, picks a project, sees the shared team board for that project, opens a terminal scoped to that project's directory. Everything in one tab. No friction.

## Current State

Prototype deployed at `:7690` (behind Caddy at `/workspace`). Working features:
- tmux session management (create, delete, rename, attach via ttyd iframe)
- Single-project Kanban board (4 columns: planning/in_progress/testing/done)
- Task CRUD (create, update, delete, drag-and-drop between columns)
- "Send to terminal" — sends task text to a tmux session
- **SQLite-backed store** (`~/.local/share/workspace-manager/data.db`) — WAL mode, FK enforcement
- **User auto-provisioning** from `Tailscale-User-Login` header on every request; `dev@local` fallback
- **Auth middleware** wired into all routes — user identity attached to request context
- tasks.json auto-migrated to SQLite "workspace" project on first startup
- **Full Kanban v2 API** — 10 routes: task CRUD, position reorder (midpoint), label CRUD, bulk label embed, assignee embed, project-scoped 404s, HTTP 409 on label duplicate

M001/S03 complete. Full task + label API live — 10 new routes, project-scoped CRUD, position reorder, label CRUD with 409 on duplicate, bulk label load (no N+1). All 57 tests pass.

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

- [ ] M001: Full multi-project workspace — project switching, shared kanban, multi-user, full card detail, real-time updates
  - [x] S01: SQLite Foundation + Auth — complete
  - [x] S02: Project System — complete
  - [x] S03: Kanban v2 Backend
  - [ ] S04: Frontend v2
  - [ ] S05: Real-Time SSE
