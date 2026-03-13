# M001: Full Multi-Project Workspace — Context

**Gathered:** 2026-03-13
**Status:** Ready for planning

## Project Description

Workspace Manager is a single-binary Go web app running on a homelab (`:7690`, behind Caddy at `/workspace`). It manages tmux terminal sessions and a Kanban board through a browser UI. Currently a single-user, single-project prototype. This milestone turns it into a multi-user, multi-project workspace manager.

## Why This Milestone

The prototype works but is useless beyond one project and one user. The entire value prop — "one tab for all your dev work" — requires projects, auth, and a full-featured board.

## User-Visible Outcome

### When this milestone is complete, the user can:

- Open `/workspace`, see a project switcher listing all git repos in `~/IdeaProjects/`
- Click a project and see its dedicated Kanban board and tmux sessions
- Drag cards between columns and reorder within columns
- Open a card detail modal, edit a markdown description, assign it to a team member, add color labels, set a due date
- Open a terminal session scoped to the project directory
- See another user's card move or create in ~1 second without refreshing
- Never log in manually — identity is auto-provisioned from the Tailscale header on first request

### Entry point / environment

- Entry point: browser at `https://fedora.mist-walleye.ts.net/workspace`
- Environment: browser, behind Caddy + Tailscale
- Live dependencies: Caddy (injects `Tailscale-User-Login`), tmux, ttyd

## Completion Class

- Contract complete means: Go tests pass for all internal packages; SQLite schema correct; API endpoints return correct JSON
- Integration complete means: Full browser flow exercised: project switch, create task, drag reorder, open card modal, assign, add label, set due date
- Operational complete means: Service restarts cleanly after `cmake --build .`; existing `tasks.json` tasks migrate to "workspace" project on startup

## Final Integrated Acceptance

- User opens `/workspace`, switches to project "workspace", creates a task, drags it to in_progress, opens the modal, sets a description with markdown, assigns to self, adds a label "bug" (red), sets a due date — all persisted and visible to a second browser tab in ~1s
- Terminal session created from the project workspace shows the correct cwd (`~/IdeaProjects/workspace`)
- After service restart, all data is intact

## Risks and Unknowns

- `mattn/go-sqlite3` requires CGO — GCC is confirmed available, so this is low risk; `modernc.org/sqlite` (pure Go) is the alternative if CGO causes issues
- tmux session namespacing with prefix `{project}:{name}` — colon is not special in tmux session names; confirm in T02/S02
- Drag reorder within columns requires position field + midpoint algorithm — straightforward float implementation
- Markdown rendering: no CDN (homelab must work offline) — embed a ~80-line micro-renderer in the HTML

## Existing Codebase / Prior Art

- `internal/manager/manager.go` — tmux wrapper; extend for project-scoped session listing/creation
- `internal/kanban/store.go` — JSON store; replace entirely with SQLite-backed store
- `internal/server/server.go` — HTTP mux; refactor routes for project-scoped API, add auth middleware
- `web/index.html` — entire frontend; complete rewrite in S04
- `main.go` — wiring; update for new packages, SQLite init, auth middleware
- `~/.local/share/workspace-manager/tasks.json` — existing tasks; auto-migrate to SQLite on startup under "workspace" project

> See `.gsd/DECISIONS.md` for all architectural and pattern decisions.

## Relevant Requirements

- R001 — project switching (S02)
- R002 — per-project kanban (S03)
- R003 — per-project sessions (S02)
- R004 — multi-user (S01)
- R005 — user auto-provisioning (S01)
- R006 — card detail modal (S04)
- R007 — drag reorder (S03)
- R008 — labels (S03)
- R009 — SQLite (S01)
- R010 — real-time SSE (S05)

## Scope

### In Scope

- SQLite data layer (replace JSON store)
- User auth from `Tailscale-User-Login` header, auto-provisioning
- Project discovery from `~/IdeaProjects/` (git repos only)
- Project-scoped Kanban boards (shared per project)
- Project-scoped tmux sessions (prefix namespacing)
- Full card: title, markdown description, assignee, color labels, due date
- Drag reorder within columns (position field)
- SSE live updates for board changes
- Migration of existing tasks.json to SQLite under "workspace" project

### Out of Scope / Non-Goals

- Custom columns (deferred R011)
- Card comments / activity history (deferred R012)
- Email/push notifications (out-of-scope R013)
- File attachments (out-of-scope R014)
- Pocket-ID JWT claim parsing — `Tailscale-User-Login` header is sufficient

## Technical Constraints

- Zero new Go runtime dependencies beyond a SQLite driver (`modernc.org/sqlite` preferred — pure Go, no CGO; fallback `mattn/go-sqlite3` if needed)
- Frontend stays in a single `web/index.html`, embedded at build time — no build pipeline, no npm
- No external CDN in the frontend (offline/homelab constraint) — embed markdown renderer inline
- Deploy via existing `cmake --build .` pipeline unchanged
- Must not break existing CMake test targets

## Integration Points

- Caddy — injects `Tailscale-User-Login` header; strips it for Funnel traffic; workspace route requires `authorize with tailnet_users` (Pocket-ID auth)
- tmux — session creation/listing/deletion; sessions namespaced as `{project}:{name}`
- ttyd — serves terminal at `/ttyd/?arg={session-name}`; session name passed includes the project prefix
- systemd — `workspace-manager.service` restarts on failure; `cmake --build .` triggers restart

## Open Questions

- `modernc.org/sqlite` vs `mattn/go-sqlite3` — prefer modernc (pure Go); decide in S01/T01 after confirming go get works cleanly
- SSE: per-project stream or global stream with project filter? Per-project is simpler and avoids leaking project names across users
