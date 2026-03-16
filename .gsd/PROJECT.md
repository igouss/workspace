# Project

## What This Is

Workspace Manager — a single-binary Go web app that manages your development environment through a browser UI. Runs on the homelab, gated behind Tailscale + Pocket-ID auth. Provides tmux terminal sessions and a shared Kanban board, scoped per project.

## Core Value

A developer opens the browser, picks a project, sees the shared team board for that project, opens a terminal scoped to that project's directory. Everything in one tab. No friction.

## Current State

Deployed at `:7690` (behind Caddy at `/workspace`). M001 and M002 complete. All 17 active requirements (R001–R017) validated.

Working features:
- **Multi-project switcher** — sidebar lists all git repos in ~/IdeaProjects/, URL `?project=name` drives active project
- **Per-project session panel** — create/delete tmux sessions scoped to project; click to open ttyd iframe with correct slug-prefixed session name
- **Full kanban board** — 4 columns (planning/in_progress/testing/done), tasks sorted by position, label chips, assignee badges, due date badges
- **Quick-create form** — add tasks from board header
- **Within-column drag reorder** — PATCH /position with correct before_id/after_id; order persists
- **Cross-column drag** — PUT /tasks/:id with new status
- **Card detail modal** — title, status, assignee picker, description textarea + live markdown preview, labels with color picker, due date, save (PUT), delete (DELETE)
- **Inline markdown renderer** — headers, bold, italic, lists, code blocks, inline code; XSS-safe
- **Label management** — create per-project labels with color; assign/unassign in modal; 409 duplicate handled
- **Real-time SSE** — EventSource streams live task/label mutations to all connected tabs; 2s reconnect on error; < 100ms fan-out latency confirmed
- **SQLite persistence** — WAL mode, all data survives restart
- **User auto-provisioning** — Tailscale-User-Login header; dev@local fallback
- **Task archive** — archive done tasks; disappear from default board; "Show/Hide Archived" toggle; archived-card CSS; SSE task_updated fires on archive/unarchive
- **Parent/child task hierarchy** — parent_id FK; child count badge (▸ N subtask(s)); modal: subtask list + parent picker (self/cycle guard) + parent link + Add Subtask; scroll-to-parent with flash animation
- **Quake terminal** — ~ key toggles terminal slide up/down; CMD/TERM mode badge always visible; double-ESC mode switch; maximize overlay (CSS position:fixed, not Fullscreen API); focus-trap div pattern for cross-origin iframe keyboard isolation
- **GSD Doc Viewer** — GET /gsd/files, /gsd/file, /gsd/structure; sidebar Board/GSD tab; expand/collapse file tree; ✓/○ structure accordion; inline markdown viewer; ← Board restores kanban; path traversal blocked
- **GSD Agent Integration** — POST /tasks/{id}/agent spawns gsd subprocess in project dir; stdout streams as agent_log SSE events into modal log panel; agent_end sentinel triggers PUT auto-advance to next status column; DELETE /tasks/{id}/agent sends SIGTERM (idempotent); ▶ Run button on all task cards with ⟳ Running indicator and teal border; Abort button in modal; 409 on double-run; 503 when gsd not in PATH

M003 in progress: migrating frontend from vanilla JS monolith to Vite + TypeScript + Preact, with Playwright E2E tests and lint enforcement baked into the build pipeline. S01 complete — 16-test Playwright suite passes green against vanilla JS app, safety net in place. S02 complete — Vite scaffold built, Go server refactored to `fs.FS` embed + SPA routing, CMake pipeline wired, all proof contracts verified. S03 complete — full app layout renders from Preact: sidebar project list, project switching, session panel, board header with quick-create, 4-column kanban with task cards (labels, badges, archive button, child count badge), modal stub; 8 E2E tests pass green; all 22 active requirements validated. S04 complete — full interactivity layer: TaskModal (all fields, save/delete/close/Escape), LabelManager, SubtaskPanel, AgentPanel, useSSE (EventSource with project-switch cleanup), useDragDrop (cross-column + reorder), QuakeTerminal (toggle/maximize), GSDPanel (sidebar tree+structure), GSDViewer (markdown content pane), lib/markdown.ts; all 16 E2E tests pass green; build clean. S05 next: GSD Viewer + Agent + final E2E green confirmation.

## Architecture / Key Patterns

- Go 1.25, `modernc.org/sqlite` (pure Go, no CGO)
- `internal/manager` — tmux subprocess wrapper; slug-based session namespacing (`{slug}_{session}`)
- `internal/projects` — `Discover(root)` scans for `.git` dirs; returns `[]Project{Name, Path}`
- `internal/kanban` — task store (JSON → SQLite in M001)
- `internal/db` — SQLite layer: users, projects (S01+S02), tasks/labels (S03), parent_id/archived (M002/S01)
- `internal/auth` — middleware: `Tailscale-User-Login` header → auto-provision user → attach to context
- `internal/server` — HTTP mux; routes for sessions, tasks, projects, GSD endpoints, agent endpoints
- `web/` — frontend: Vite + TypeScript + Preact (M003); previously a single vanilla JS `web/index.html`
- Deploy: CMake pipeline (test → build → `systemctl --user restart workspace-manager`)
- Auth: Caddy injects `Tailscale-User-Login` header for all tailnet requests

## Deployment / Infrastructure

**How the app is served at `https://fedora.mist-walleye.ts.net/workspace/`:**

```
Browser → Tailscale → Caddy (:443)
                         └─ /workspace* → reverse_proxy localhost:5173  (Vite dev server)
                                               └─ /workspace/api/* → proxy localhost:7690  (Go backend)
```

Two processes must be running:

| Process | Port | Systemd unit |
|---|---|---|
| Go backend (`workspace-manager`) | `:7690` | `workspace-manager.service` |
| Vite dev server | `:5173` | `workspace-frontend.service` |

**Why Vite in production (not `go:embed`)?**  
The Go binary *does* embed `web/dist/` at compile time (`//go:embed all:web/dist`), but Caddy bypasses the binary entirely for the frontend — it proxies `/workspace*` straight to the Vite dev server at `:5173`. The Vite server in turn proxies `/workspace/api/*` to the Go backend. This means:
- You get hot-module reload without rebuilding the binary during development
- The Caddy config at `~/IdeaProjects/infra/Caddyfile` is the authoritative routing source — **not** the Go server
- The Go binary's embedded `web/dist/` is effectively unused while this setup is in place

**Starting / restarting:**
```bash
systemctl --user start workspace-manager       # Go backend
systemctl --user start workspace-frontend      # Vite dev server
```

Both are enabled (`WantedBy=default.target`) and restart on failure.

**Node runtime:** Vite uses the fnm-managed Node installation:  
`~/.local/share/fnm/node-versions/v25.2.1/installation/bin/node`  
The `workspace-frontend.service` unit hardcodes this path — update it if the Node version changes.

**Caddy config:** `~/IdeaProjects/infra/Caddyfile` — the `/workspace*` block controls routing. The `@tailnet` matcher gates access to Tailscale network clients only; non-tailnet requests get 403.

### Critical Frontend Development Note

`web/dist/` is compiled into the binary via `go:embed` at build time, but **Caddy serves from the Vite dev server, not the binary**. For the live site, just saving a file triggers HMR. To rebuild the embedded binary (e.g. for a self-contained deploy): `npm run build` (in `web/`) + `go build` + `systemctl --user restart workspace-manager`.

## Capability Contract

See `.gsd/REQUIREMENTS.md` for the explicit capability contract. All 17 active requirements (R001–R017) are validated. R022–R026 are active for M003.

## Milestone Sequence

- [x] M001: Full Multi-Project Workspace — project switching, shared kanban, multi-user, full card detail, real-time updates
  - [x] S01: SQLite Foundation + Auth — complete
  - [x] S02: Project System — complete
  - [x] S03: Kanban v2 Backend — complete
  - [x] S04: Frontend v2 — complete
  - [x] S05: Real-Time SSE — complete
- [x] M002: Enhanced Workspace — Task Hierarchy, Terminal UX, and GSD Integration
  - [x] S01: Task Data Model Evolution — complete (parent_id/archived schema, BulkCountChildren, 11 new contract tests)
  - [x] S02: Quake Terminal + Mode System — complete (~ toggle, CMD/TERM badge, double-ESC, maximize overlay, focus-trap)
  - [x] S03: Parent/Child Task UI — complete (archive toggle, child count badge, parent picker, subtask list, scroll-to-parent highlight)
  - [x] S04: GSD Doc Viewer + Navigation Panel — complete (3 GSD endpoints, sidebar tab, file tree, structure panel, markdown viewer)
  - [x] S05: GSD Agent Integration — complete (subprocess spawn, SSE streaming, auto-advance on agent_end, Abort, 4 contract tests)
- [ ] M003: Frontend Architecture Migration — Vite + TypeScript + Preact, Playwright E2E tests, lint enforcement in build pipeline
  - [x] S01: Playwright E2E Test Suite — complete (16-test suite, all pass against vanilla JS app at :7690)
  - [x] S02: Vite Scaffold + Go Embed Change — complete (Vite 7.3.1 + Preact scaffold, Go fs.FS embed + SPA routing, CMake pipeline, all proof contracts verified)
  - [x] S03: Core Layout Components — complete (sidebar, session panel, board header, 4-column kanban with task cards + modal stub; 8 E2E tests pass green)
  - [x] S04: Modals, SSE, Drag-Drop, Terminal — complete (TaskModal, LabelManager, SubtaskPanel, AgentPanel, useSSE, useDragDrop, QuakeTerminal, GSDPanel, GSDViewer, lib/markdown.ts; all 16 E2E tests pass green)
- [ ] M004: Agent Chat Interface & Kanban Workflow Integration — bidirectional GSD chat panel, persistent comment history, interactive prompt widgets, image paste, diff rendering, kanban workflow automation
  - [x] S01: WebSocket Proxy + Comments + Workflow Backend — complete (agentSession WS proxy, task_comments table, GET/POST /comments REST, agent_start→in_progress, agent_end→testing; 13 tests pass, 16/16 E2E green)
  - [x] S02: Chat Panel + History + Rich Rendering — complete (useAgentWS hook, ChatPanel with MessageBubble/ChatInput, display:none tab isolation, renderDiff with marked override, AgentPanel removed; 16/16 E2E green)
  - [x] S03: Interactive Prompt Widgets — complete (RpcExtensionUIRequest discriminated union, pendingUIRequest signal, PromptWidget 4 variants, ChatInput blocking, TestProjectTaskAgentWS_ExtensionUIRoundTrip passes, D077 double-reader bug fixed; 16/16 E2E green)
