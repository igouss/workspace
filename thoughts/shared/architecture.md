# Workspace Manager — Architecture

**Date:** 2026-03-13
**Binary:** `workspace-manager`
**Module:** `workspace-manager` (Go 1.21, zero external dependencies)

---

## What It Does

Single-binary web app that manages tmux sessions and tracks development tasks via a kanban board. Served on `:7690` by default.

---

## File Structure

```
workspace-manager/
├── CMakeLists.txt                 # Build, test, deploy pipeline
├── main.go                        # Entry point, flags, wiring
├── web/
│   └── index.html                 # Entire frontend (embedded at build time)
├── internal/
│   ├── manager/
│   │   └── manager.go             # tmux session CRUD + send-keys
│   ├── kanban/
│   │   ├── store.go               # JSON-backed task store
│   │   └── store_test.go
│   └── server/
│       ├── server.go              # HTTP router + handlers
│       └── server_test.go
└── build/                         # CMake out-of-source build dir (gitignore)
```

---

## Layers (Hexagonal-ish)

```
┌─────────────────────────────────────────┐
│               index.html                │  Browser UI
│   Sessions sidebar │ Kanban board       │
│   iframe terminal  │ drag-and-drop      │
└────────────┬────────────────────────────┘
             │ HTTP (JSON REST)
┌────────────▼────────────────────────────┐
│              server.go                  │  HTTP Adapter
│  /workspace/api/sessions[/{name}]       │
│  /workspace/api/tasks[/{id}[/send]]     │
└────────┬─────────────────┬──────────────┘
         │                 │
┌────────▼──────┐  ┌───────▼──────────────┐
│  manager.go   │  │     store.go         │  Domain
│  tmux CRUD    │  │  JSON task store     │
│  + SendKeys   │  │  sync.RWMutex        │
└────────┬──────┘  └───────┬──────────────┘
         │                 │
┌────────▼──────┐  ┌───────▼──────────────┐
│  tmux (CLI)   │  │  tasks.json          │  External
│  subprocess   │  │  ~/.local/share/     │
└───────────────┘  │  workspace-manager/  │
                   └──────────────────────┘
```

---

## Components

### `main.go`
- Flags: `-port` (default `7690`), `-data-dir` (default `~/.local/share/workspace-manager/`)
- Embeds `web/index.html` via `//go:embed`
- Wires: `kanban.NewStore` → `manager.New` → `server.New` → `http.ListenAndServe`

### `internal/manager/manager.go`
Thin wrapper around `tmux` CLI. No state — all state lives in tmux.

| Method | tmux command |
|--------|-------------|
| `List()` | `tmux list-sessions -F #{session_name}:#{session_created}:#{session_attached}` |
| `Create(name, cwd)` | `tmux new-session -d -s <name> [-c <cwd>]` |
| `Delete(name)` | `tmux kill-session -t <name>` |
| `Rename(old, new)` | `tmux rename-session -t <old> <new>` |
| `SendKeys(session, text)` | `tmux send-keys -t <session> <text> Enter` |

### `internal/kanban/store.go`
In-memory `[]Task` backed by `tasks.json`. Atomic writes via `.tmp` + `os.Rename`.

**Task fields:** `id`, `title`, `description`, `status`, `created_at`, `updated_at`

**Statuses:** `planning` → `in_progress` → `testing` → `done`

**Concurrency:** `sync.RWMutex` — reads share, writes exclusive.

**ID generation:** `max(existing IDs) + 1` on load, then incremented in memory.

### `internal/server/server.go`
`http.ServeMux` router. CORS wildcard (`*`) with methods: GET, POST, PUT, DELETE, PATCH, OPTIONS.

**Routes:**

| Method | Path | Handler |
|--------|------|---------|
| GET | `/workspace/api/sessions` | list tmux sessions |
| POST | `/workspace/api/sessions` | create tmux session |
| DELETE | `/workspace/api/sessions/{name}` | kill tmux session |
| PATCH | `/workspace/api/sessions/{name}` | rename tmux session |
| GET | `/workspace/api/tasks` | list tasks |
| POST | `/workspace/api/tasks` | create task |
| PUT | `/workspace/api/tasks/{id}` | update task |
| DELETE | `/workspace/api/tasks/{id}` | delete task |
| POST | `/workspace/api/tasks/{id}/send` | send task text to tmux session |
| GET | `/workspace`, `/workspace/` | serve index.html |

Path parsing is manual string prefix matching — no router library.

### `web/index.html`
Single 468-line self-contained file. No build step, no framework, no dependencies.

**Layout:**
```
┌──────────────────────────────────────────┐
│ sidebar (280px)  │  #main                │
│  - session list  │  ┌──────────────────┐ │
│  - create form   │  │  #kanban-area    │ │
│  - context menu  │  │  4 columns       │ │
│                  │  ├──────────────────┤ │
│                  │  │  #terminal-area  │ │
│                  │  │  (collapsible)   │ │
│                  │  │  iframe → ttyd   │ │
│                  │  └──────────────────┘ │
└──────────────────────────────────────────┘
```

**Kanban columns** (colored top border):
- Planning `#666` / In Progress `#5a9` / Testing `#fa0` / Done `#5a5`

**Polling:** 5-second interval runs `refreshSessions()` + `refreshKanban()`.

**Drag-and-drop:** HTML5 native. `dragstart` stores task ID, `drop` calls `PUT /api/tasks/{id}` with new status.

**Terminal:** `iframe` pointing at `/ttyd/?arg=<session>` — ttyd must be running separately.

---

## Data Flow: Send Task to Terminal

```
User clicks "Send ▶" on task card
  → POST /workspace/api/tasks/{id}/send  { session: "my-session" }
  → server.handleTaskSend()
  → store.Get(id) → task.Title + task.Description
  → manager.SendKeys("my-session", "title: description")
  → exec("tmux send-keys -t my-session 'title: description' Enter")
```

---

## Build & Run

```bash
# One-time setup
mkdir build && cd build && cmake ..

# Deploy (test → build → restart service)
cmake --build .

# Individual targets
cmake --build . --target test    # run tests only
cmake --build . --target build   # compile only (runs tests first)

# Manual run (dev)
./workspace-manager [-port 7690] [-data-dir ~/.local/share/workspace-manager/]
```

Zero external dependencies. Static binary. Embed means the HTML ships inside the binary.

Deploy pipeline enforces: **tests must pass before the binary is rebuilt, binary must build before the service restarts.** A broken test leaves the running service untouched.

The service is managed by systemd (`systemctl --user restart workspace-manager`) — `Restart=on-failure` handles crashes but not clean exits (SIGTERM). Use `cmake --build .` to redeploy after recompilation rather than killing the process manually.

---

## Testing

18 tests across two packages, zero external test dependencies.

| Package | Tests |
|---------|-------|
| `internal/kanban` | create, list, update, delete, persistence, ID increment, invalid status |
| `internal/server` | all routes, CORS headers, preflight, 404 vs 502, task CRUD via HTTP |

---

## Notable Design Decisions

- **No router library** — `strings.HasPrefix` is fine for 8 routes
- **No ORM** — `tasks.json` is fine for a single-user kanban
- **No React/Vue** — vanilla JS, `innerHTML` + `fetch`, 468 lines does the job
- **Atomic writes** — `.tmp` + `os.Rename` prevents corrupt JSON on crash
- **ttyd is external** — manager doesn't spawn it; assumes it's running at `/ttyd/`
- **CMake over Make** — out-of-source build dir, explicit target dependency graph (`deploy` → `build` → `test`)
