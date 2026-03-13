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
- JSON-backed store (`~/.local/share/workspace-manager/tasks.json`)
- No auth awareness, no multi-user, no project switching

Architecture: single-binary, embedded HTML frontend (`web/index.html`), zero Go external dependencies, `mattn/go-sqlite3` to be added.

## Architecture / Key Patterns

- Go 1.25, zero external Go deps today (SQLite driver being added in M001)
- `internal/manager` — tmux subprocess wrapper
- `internal/kanban` — task store (JSON → SQLite in M001)
- `internal/server` — HTTP mux, all routes
- `web/index.html` — entire frontend, embedded via `//go:embed`, vanilla JS + fetch
- Deploy: CMake pipeline (test → build → `systemctl --user restart workspace-manager`)
- Auth: Caddy injects `Tailscale-User-Login` header for all tailnet requests

## Capability Contract

See `.gsd/REQUIREMENTS.md` for the explicit capability contract, requirement status, and coverage mapping.

## Milestone Sequence

- [ ] M001: Full multi-project workspace — project switching, shared kanban, multi-user, full card detail, real-time updates
