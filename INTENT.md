# INTENT

## What This Is

**Workspace Manager** — a single-binary Go web app that turns a browser tab into a full developer workspace. Runs on a homelab, gated behind Tailscale + Caddy. No cloud, no SaaS, no friction.

The core loop: open the browser, pick a project from your `~/IdeaProjects/` repos, see the shared kanban board for that project, open a terminal scoped to that project's directory. Everything in one tab.

## Why It Exists

Developer context-switching is expensive. The alternative — juggling tmux windows, separate PM tools, and planning docs across tabs — creates constant friction. This tool collapses the plan/track/execute loop into a single interface that lives alongside the work.

Three specific problems it solves:
1. **Board sprawl** — one shared kanban per project, not per person, not per SaaS account
2. **Terminal context loss** — terminal sessions namespaced to the active project, not a global soup
3. **Planning visibility** — GSD planning docs rendered inline next to the board, not in a separate editor

## Feature Inventory

### Core (M001)
- **Multi-project switcher** — sidebar lists all git repos discovered in `~/IdeaProjects/`; `?project=name` URL param drives active project state
- **Per-project kanban board** — 4 fixed columns (planning / in_progress / testing / done); tasks scoped by project; shared across all users
- **Per-project terminal sessions** — create/delete tmux sessions scoped to project directory; open via ttyd iframe; sessions namespaced as `{slug}_{session}`
- **Card detail modal** — title, status, assignee picker, markdown description with live preview, color labels, due date; full CRUD
- **Drag reorder** — within-column reorder (PATCH position) and cross-column move (PUT status); float position field with midpoint insertion
- **Label management** — create per-project color labels, assign/unassign in modal, color-coded chips on cards
- **Real-time SSE** — EventSource streams task/label mutations to all connected tabs; < 100ms fan-out; 2s reconnect on error
- **SQLite persistence** — WAL mode, FK enforcement, all data survives restart; file at `~/.local/share/workspace-manager/data.db`
- **User auto-provisioning** — `Tailscale-User-Login` header → find-or-create user record; `dev@local` fallback for local dev

### Enhanced (M002)
- **Task archive** — archive done tasks; hidden from default board; "Show/Hide Archived" toggle; SSE fires on archive/unarchive
- **Parent/child tasks** — `parent_id` FK; child count badge on parent cards; modal: subtask list, parent picker (self/cycle guard), Add Subtask, scroll-to-parent flash
- **Terminal toggle + maximize** — button toggles terminal panel up/down; maximize to full viewport via CSS overlay (not Fullscreen API); state preserved on toggle
- **GSD file browser** — sidebar tab; expand/collapse `.gsd/` file tree; click any file to render as markdown; path traversal blocked
- **GSD structure panel** — parsed milestone/slice hierarchy with ✓/○ indicators from `*-ROADMAP.md` files
- **GSD agent integration** — ▶ Run button spawns `gsd` subprocess in project dir; stdout streams as SSE `agent_log` events into modal log panel; `agent_end` sentinel auto-advances task to next column; Abort sends SIGTERM

### Frontend Architecture (M003)
- **Vite + TypeScript + Preact** — migrated from 2150-line vanilla JS monolith; component tree: `App → Sidebar → SessionPanel / BoardHeader / KanbanBoard → KanbanColumn → TaskCard`; modals: `TaskModal`, `LabelManager`, `SubtaskPanel`, `AgentPanel`; `QuakeTerminal`, `GSDPanel`, `GSDViewer`
- **ESLint zero-warning build gate** — `--max-warnings 0`; any warning fails `npm run build`; TypeScript strict mode from day one
- **Playwright E2E suite** — 16 tests covering critical paths; framework-agnostic (tests against the HTTP server); pass green before and after migration
- **Per-component CSS** — split from monolithic `styles.css` into co-located component stylesheets
- **DOMPurify markdown sanitization** — XSS-safe markdown rendering

## Architecture

### Runtime
```
Browser → Tailscale → Caddy (:443)
                         └─ /workspace* → Vite dev server (:5173)
                                               └─ /workspace/api/* → Go backend (:7690)
```

Two processes: `workspace-manager.service` (Go, `:7690`) and `workspace-frontend.service` (Vite, `:5173`). Both systemd units, restart on failure.

**Why Vite in "production"**: Caddy bypasses the embedded binary entirely and proxies to Vite for HMR during active development. The Go binary does embed `web/dist/` via `//go:embed all:web/dist` for a self-contained deploy, but that path isn't used while the Vite service is running.

### Go Backend (`internal/`)

| Package | Responsibility |
|---|---|
| `db` | SQLite layer — users, projects, tasks, labels, parent/child, archive |
| `auth` | Middleware — `Tailscale-User-Login` → user auto-provision → request context |
| `server` | HTTP mux — all routes: sessions, tasks, projects, GSD endpoints, agent endpoints |
| `manager` | tmux subprocess wrapper — slug-based session namespacing |
| `projects` | `Discover(root)` — scans `~/IdeaProjects/` for `.git` dirs → `[]Project` |
| `kanban` | Task store (now SQLite-backed; previously JSON) |
| `sse` | SSE broker — per-project fan-out, < 100ms delivery |

**Driver**: `modernc.org/sqlite` — pure Go, no CGO. WAL mode + FK enforcement from day one.

### Frontend (`web/src/`)

| File/Dir | Responsibility |
|---|---|
| `types.ts` | TypeScript interfaces for all API shapes |
| `state.ts` | Preact signals — global app state (active project, modal open, agent running, etc.) |
| `api.ts` | All fetch wrappers — typed request/response |
| `components/` | One component per concern, co-located CSS, none exceeding ~200 lines |
| `hooks/useSSE.ts` | EventSource lifecycle — connects per project, cleans up on project switch |
| `hooks/useDragDrop.ts` | Native HTML5 drag events — ports D022 within-column + cross-column logic |
| `lib/markdown.ts` | Micro-renderer — headers, bold, italic, lists, code blocks, ordered lists; DOMPurify sanitized |

**State management**: Preact signals. Mutations replace values (not in-place mutation) to trigger re-renders.

### Build / Deploy

CMake pipeline: `test → frontend-build → go build → deploy (systemctl restart)`

```
make -C build test      # go test ./...
make -C build build     # npm run build + go build .
make -C build deploy    # systemctl --user restart workspace-manager
```

## Key Constraints

- **Single homelab deploy** — no multi-tenancy, no HA, no CDN. SQLite is fine.
- **Tailscale-only access** — auth is the network layer; app trusts `Tailscale-User-Login` header as unforgeable identity
- **Fixed 4 columns** — custom columns deferred (R018); fixed schema is simpler and sufficient
- **No file attachments, no notifications** — permanently out of scope (R020, R021)
- **Agent integration via `gsd` binary** — subprocess spawn; success detected via `agent_end` sentinel string (not exit code, since SIGTERM always produces non-zero)

## Non-Goals

- Not a SaaS. Not a general-purpose PM tool.
- Not designed for > ~10 concurrent users.
- Not a replacement for GitHub Issues, Linear, or Jira. It's a scratch pad that lives next to the terminal.

## What's Done

All 3 milestones complete. 22 active requirements validated (R001–R017, R022–R026). 16/16 Playwright E2E tests pass green against the Preact frontend.

Current codebase is the Preact migration + all M002 features, deployed and running. The vanilla JS monolith is gone.

## What's Next

No active milestone. Candidates:

- **M004: Visual polish + UX pass** — unfreeze D045; CSS improvements, responsive layout, better empty states
- **R018: Custom kanban columns** — configurable per-project columns beyond the fixed four
- **R019: Card activity / comments** — async team communication on tasks
- Custom column ordering, due-date calendar view, keyboard shortcuts

---

*Last updated: March 2026. Derived from git history (50 commits, M001–M003), `.gsd/PROJECT.md`, `.gsd/DECISIONS.md`, `.gsd/REQUIREMENTS.md`, `.gsd/STATE.md`.*
