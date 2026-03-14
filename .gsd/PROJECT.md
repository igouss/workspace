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
- **SSE stub** — EventSource wired, silently closes on 404 (ready for S05 broker activation)
- **SQLite persistence** — WAL mode, all data survives restart
- **User auto-provisioning** — Tailscale-User-Login header; dev@local fallback

M001/S04 complete. Full browser flow works end-to-end. 9 of 10 active requirements validated. All 57 tests pass.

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
  - [x] S03: Kanban v2 Backend — complete
  - [x] S04: Frontend v2 — complete
  - [ ] S05: Real-Time SSE
