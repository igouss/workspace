---
id: M001
provides:
  - internal/db package — WAL-mode SQLite with 5-table schema (users, projects, tasks, labels, task_labels), user/project/task/label CRUD, atomic JSON migration
  - internal/auth package — Tailscale-User-Login middleware with dev@local fallback, context user injection
  - internal/projects package — Discover(root) git-repo scanner
  - internal/sse package — thread-safe project-scoped fan-out broker, non-blocking Publish
  - GET /workspace/api/projects — discovered git repos with active flag
  - GET/POST/DELETE /workspace/api/projects/{name}/sessions — project-scoped tmux CRUD
  - GET/POST/PUT/DELETE /workspace/api/projects/{name}/tasks — full task CRUD with assignee+labels embedded
  - PATCH /workspace/api/projects/{name}/tasks/{id}/position — midpoint drag reorder
  - GET/POST/DELETE /workspace/api/projects/{name}/labels — project-scoped label CRUD
  - POST /workspace/api/projects/{name}/tasks/{id}/send — send task to tmux session
  - GET /workspace/api/projects/{name}/events — SSE stream for live board updates
  - GET /workspace/api/users — user list for assignee picker
  - web/index.html — full dark-theme SPA: project switcher, 4-column kanban, drag-and-drop, card detail modal, markdown renderer, label management, SSE live updates
key_decisions:
  - D012: modernc SQLite DSN pragma format — _pragma=X%3DY not _journal_mode=WAL shorthand
  - D013: INTEGER PRIMARY KEY without AUTOINCREMENT — avoids sqlite_sequence table
  - D014: tmux session naming uses {slug}_{session_name} — colon is tmux target syntax
  - D015: ErrLabelExists sentinel — no raw SQLite codes exposed to callers
  - D016: SetTaskLabels in BEGIN/COMMIT transaction — atomic label replacement
  - D017: serverSlug() inlined in server.go — manager.slug() is unexported
  - D018: PUT label_ids nil vs [] distinction — nil preserves, [] clears all labels
  - D019: Bulk label load via JOIN + in-memory merge — eliminates N+1
  - D020: Caddyfile auth removed from /workspace* and /ttyd* for local testing
  - D021: SSE stub onerror closed immediately (S04); replaced with 2s reconnect in S05
  - D022: Cross-column drag handled entirely in card.drop via stopPropagation
  - D023: Task card DOM built via createElement, not innerHTML
  - D024: Modal textarea cloned on each openModal to prevent stacked input listeners
patterns_established:
  - openTestDB(t) with t.TempDir() real-file DBs — required for WAL tests; never :memory:
  - INSERT OR IGNORE + SELECT for idempotent FindOrCreate (users and projects)
  - project-lookup-first in all handlers — FindProjectByName → 404 on sql.ErrNoRows
  - buildTaskJSON() centralizes wire format; taskJSON/userJSON/labelJSON structs
  - state object as single source of truth in JS — render functions read state, never DOM
  - escapeHtml before renderMarkdown — XSS safety unconditional
  - Broker.Publish non-blocking via select-default — mutations never stall on SSE delivery
  - SSE tests require httptest.NewServer (not ResponseRecorder) — Flusher not available on recorder
observability_surfaces:
  - "db: WAL mode confirmed" logged on every Open() call
  - "projects: discovered N git repos in <root>" on every Discover() call
  - curl -N http://localhost:7690/workspace/api/projects/{name}/events — raw SSE stream
  - go test ./... -count=1 -race — all 7 packages; 86 pass, 2 skip (tmux-only)
  - sqlite3 data.db '.tables' → labels  projects  task_labels  tasks  users
  - Browser DevTools Network tab /workspace/api/ filter — all API calls with status codes
  - state object in browser console — activeProject, tasks, labels, users, sessions, modalTaskId
requirement_outcomes:
  - id: R001
    from_status: active
    to_status: validated
    proof: S04 full browser flow — project switcher renders discovered repos, URL pushState drives active project, board/sessions/labels reload on switch
  - id: R002
    from_status: active
    to_status: validated
    proof: S04 full browser flow — tasks scoped to project in DB (project_id FK) and API (404 on unknown project); all CRUD verified in browser
  - id: R003
    from_status: active
    to_status: validated
    proof: S04 browser — session CRUD panel functional, ttyd iframe src verified via DevTools with correct {slug}_{session} name
  - id: R004
    from_status: active
    to_status: validated
    proof: S01 contract tests — FindOrCreate idempotency (TestFindOrCreateIdempotent), WAL concurrent-safe mode (TestWALModeEnabled); auth middleware attaches unique user per request
  - id: R005
    from_status: active
    to_status: validated
    proof: S01 auth test suite — Tailscale header extraction, dev@local fallback, name derivation all proven in 6 passing tests
  - id: R006
    from_status: active
    to_status: validated
    proof: S04 browser — full modal flow: open, edit title/status/assignee/description/labels/due date, save via PUT, delete via DELETE; all 6 markdown patterns rendered correctly; XSS escaping confirmed
  - id: R007
    from_status: active
    to_status: validated
    proof: S03 TestRepositionTask (4 subtests for all edge cases) + S04 browser — PATCH /position fires with correct before_id/after_id for prepend/append/middle; order persists on reload
  - id: R008
    from_status: active
    to_status: validated
    proof: S03 label tests (6 passing) + S04 browser — label create/assign/clear/409-duplicate all verified in modal; colored chips render on cards
  - id: R009
    from_status: active
    to_status: validated
    proof: S01 db test suite — WAL mode (TestWALModeEnabled), FK enforcement (TestForeignKeysEnforced), 5-table schema (TestOpenCreatesSchema), atomic JSON migration (TestMigrateFromJSONMigrates) — all proven
  - id: R010
    from_status: active
    to_status: validated
    proof: S05 TestProjectEvents_SSE (httptest.NewServer real TCP path) + dual curl SSE fan-out — task_created/task_deleted/label_created delivered to both subscribers < 100ms; frontend 2s reconnect confirmed
duration: ~245min total (S01: ~50m, S02: ~25m, S03: ~25m, S04: ~125m, S05: ~45m) — estimated from slice durations
verification_result: passed
completed_at: 2026-03-13
---

# M001: Full Multi-Project Workspace

**Five slices delivered a complete multi-project workspace manager: SQLite-backed identity and persistence, project discovery and session namespacing, full task/label API, a dark-theme SPA with drag-and-drop kanban and card detail modal, and sub-100ms SSE live updates — all 10 active requirements validated, 86 tests green with -race.**

## What Happened

M001 transformed a single-project JSON-backed prototype into a fully-featured multi-project workspace manager. The five slices built on each other cleanly with no regressions at any slice boundary.

**S01** established the data foundation: `modernc.org/sqlite` (pure Go, no CGO) opens in WAL mode with FK enforcement via the `_pragma=X%3DY` DSN format (D012 — the `_journal_mode` shorthand from mattn/go-sqlite3 is silently ignored in modernc). The 5-table schema (`users`, `projects`, `tasks`, `labels`, `task_labels`) is live via idempotent `CREATE TABLE IF NOT EXISTS`. Auth middleware reads `Tailscale-User-Login`, derives a display name, calls `FindOrCreate`, and attaches the user to request context — with `dev@local` fallback for local dev. Existing `tasks.json` migrates atomically on startup (transaction → rename to `.migrated`). S01 also surfaced that `AUTOINCREMENT` creates a hidden `sqlite_sequence` table (D013) — removed since `INTEGER PRIMARY KEY` gives identical semantics.

**S02** added project discovery and session namespacing. `Discover(root)` scans `~/IdeaProjects/` for `.git` directories. `FindOrCreateProject` auto-provisions DB rows on first API hit. The critical D014 decision: tmux 3.5a silently converts `:` to `_` in session names (colon is tmux target syntax), so the naming convention became `{slug}_{session_name}` with `slug()` lowercasing and collapsing non-alphanumeric runs to underscores. All session routes are project-scoped; POST auto-fills `cwd` from discovered project path.

**S03** shipped the complete task and label data layer: 8 task DB methods, 4 label methods, 10 HTTP routes. Position is `COALESCE(MAX(position), 0) + 1000` scoped to `(project_id, status)` — independent per column. `RepositionTask` handles all four midpoint edge cases (append-global, prepend, append-after, midpoint). `SetTaskLabels` is transactional (DELETE+INSERT, no partial state). `ErrLabelExists` sentinel (D015) decouples callers from SQLite error codes. The `buildTaskJSON()` function centralizes the wire format: tasks embed `assignee` (object or null) and `labels[]` (never null). Bulk label loading via single JOIN + in-memory map merge eliminates N+1 on task list (D019).

**S04** rewrote `web/index.html` into a full dark-theme SPA. The project switcher, URL-based active-project state machine (`?project=name` via `pushState`), 4-column kanban board, drag-and-drop (within-column PATCH + cross-column PUT via `stopPropagation` in card.drop, D022), card detail modal with live markdown preview, inline micro-renderer (XSS-safe: `escapeHtml` runs unconditionally before transformation), and label management with color picker — all wired to the 13 API routes from S01–S03. The `state` object is the single source of truth; render functions read from state, never from DOM.

**S05** completed the live update layer. `internal/sse.Broker` is a `sync.RWMutex`-guarded `map[string][]chan Event]` with buffered subscriber channels (cap 4) and non-blocking `Publish` via `select-default` — mutations never stall waiting on slow SSE clients. Six `broker.Publish()` calls were inserted after each successful DB write. The SSE integration test uses `httptest.NewServer` (not `ResponseRecorder`) because `ResponseRecorder` doesn't implement `http.Flusher` (D013). The frontend `onerror` stub from S04 (D021) was replaced with a 2s reconnect loop. Two-tab fan-out was validated via dual `curl -N` streams (Playwright aborts EventSource connections with no initial data — not a server bug).

## Cross-Slice Verification

**Success criterion: User can switch between git repos in ~/IdeaProjects/ as the active project**
→ `GET /workspace/api/projects` returns discovered `.git` repos with `active` flag driven by `?active=name` query param. S04 browser flow confirmed: project switcher renders, URL updates on click, board/sessions/labels reload. R001 validated.

**Success criterion: Each project has its own Kanban board with full card detail**
→ Tasks are `project_id`-scoped at DB level (FK) and API level (404 on unknown project). Full card detail confirmed in S04 browser: markdown description with live preview, assignee picker, color labels, due date, save/delete. R002 and R006 validated.

**Success criterion: Cards can be reordered within columns by drag-and-drop, order persisted**
→ `TestRepositionTask` covers all 4 edge cases. S04 browser verified PATCH `/position` fires with correct `before_id`/`after_id` for prepend/append/middle; position survives reload. R007 validated.

**Success criterion: Identity auto-provisioned from Tailscale-User-Login on first visit**
→ 6 auth tests prove header extraction, `dev@local` fallback, name derivation. `FindOrCreate` idempotency proven in `TestFindOrCreateIdempotent`. R004 and R005 validated.

**Success criterion: Multiple browser tabs see board changes in ~1 second without a page reload**
→ `TestProjectEvents_SSE` proves HTTP streaming path. Dual `curl -N` SSE fan-out: both streams received `task_created`, `task_deleted`, `label_created` events < 100ms. Frontend 2s reconnect loop confirmed. R010 validated.

**Success criterion: Terminal sessions are scoped to the active project's directory**
→ Session CRUD panel functional in S04 browser. `cwd` auto-filled from project path on POST. ttyd iframe `src` verified via DevTools with correct `{slug}_{session}` name. R003 validated.

**Success criterion: Service survives restart with all data intact (SQLite)**
→ WAL mode confirmed in `TestWALModeEnabled`. Atomic JSON migration in `TestMigrateFromJSONMigrates`. Schema is idempotent — `applySchema` runs `CREATE TABLE IF NOT EXISTS` on every startup. R009 validated.

**Definition of done verification:**
- All 5 slices marked `[x]` in roadmap ✓
- All 5 slice summaries exist (S01–S05-SUMMARY.md) ✓
- `go test ./... -count=1 -race` — 7 packages, 86 pass, 2 skip (tmux-only), 0 fail ✓
- `go build ./...` — exit 0 ✓
- All 10 active requirements (R001–R010) validated with evidence ✓
- SSE live update observed (dual curl fan-out < 100ms) ✓
- Service survives restart with data intact (WAL + idempotent schema) ✓

## Requirement Changes

- R001: active → validated — S04 full browser flow: project switcher + URL state machine + board reload confirmed
- R002: active → validated — S03 DB contract + S04 browser: project-scoped task CRUD end-to-end
- R003: active → validated — S04 browser: session CRUD + ttyd iframe with correct {slug}_{session} verified
- R004: active → validated — S01: FindOrCreate idempotency + WAL concurrency proven in contract tests
- R005: active → validated — S01: header extraction, dev@local fallback, name derivation in 6 auth tests
- R006: active → validated — S04 browser: full modal flow + all 6 markdown patterns + XSS escaping
- R007: active → validated — S03: TestRepositionTask (4 edge cases) + S04: PATCH position browser verified
- R008: active → validated — S03: 6 label tests + S04: create/assign/clear/409 in browser
- R009: active → validated — S01: WAL mode, FK, schema, atomic migration all proven in db test suite
- R010: active → validated — S05: TestProjectEvents_SSE + dual curl fan-out < 100ms; frontend reconnect loop

## Forward Intelligence

### What the next milestone should know
- The `state` object in the browser is the single source of truth — any new frontend feature must read from `state`, never from DOM
- SSE broker is project-scoped: any new mutation handler must call `s.broker.Publish(name, sse.Event{...})` after the DB write to stay live
- `buildTaskJSON()` is the canonical wire format — downstream consumers must match `{id, project_id, title, description, status, position, due_date, created_by, created_at, updated_at, assignee: {id,login,name}|null, labels: [{id,name,color}]}`
- `modernc.org/sqlite` DSN: `_pragma=X%3DY` form only — `_journal_mode` and `_foreign_keys` shorthands are silently ignored
- `SetMaxOpenConns(1)` is intentional — pragma state isolation on a single connection; do not "fix" this
- Caddyfile auth (`authorize with tailnet_users`) is removed from `/workspace*` and `/ttyd*` — must be re-enabled before tailnet production deploy (D020)
- The `active` project flag is computed from `?active=name` query param — it is NOT persisted server-side; frontend owns this state via URL

### What's fragile
- `applySchema` runs all 5 CREATE statements in a single `db.Exec` call — any SQL syntax error fails the whole schema silently; worth splitting if schema grows
- WAL tests require real files (not `:memory:`) — the `openTestDB(t)` helpers enforce this; any future switch to in-memory would silently invalidate WAL/FK tests
- `RepositionTask` midpoint can theoretically collapse with enough inserts between two adjacent-positioned cards — no rebalancing implemented; 1000-gap starting positions make this unlikely in practice
- Non-blocking `Publish` drops events when a subscriber channel exceeds cap 4 — fine for normal use, problematic if a client stalls for >4 mutations without draining
- `handleProjectSessions` POST cwd auto-fill via `Discover()` — if project path moved, session gets empty cwd (creates tmux session in `$HOME`)
- `go:embed` binary rebuild required after any `web/index.html` change — forgetting this shows stale HTML with no error

### Authoritative diagnostics
- `go test ./... -count=1 -race` — ground truth; 86 pass, 2 skip (tmux), 0 fail; trust this
- `sqlite3 data.db '.tables'` → must be exactly: `labels  projects  task_labels  tasks  users`
- `sqlite3 data.db 'PRAGMA journal_mode'` → must be `wal`; if `delete`, the DSN pragma isn't applied
- `curl -N http://localhost:7690/workspace/api/projects/{name}/events` — ground truth for SSE stream; each mutation produces a `data:` line < 100ms
- Browser DevTools Network tab `/workspace/api/` filter — most reliable first stop for any API wiring issue

### What assumptions changed
- `_journal_mode=WAL` shorthand works with modernc — it doesn't in v1.46.1; use `_pragma=journal_mode%3DWAL` (D012)
- `AUTOINCREMENT` needed for auto-increment behavior — it isn't; `INTEGER PRIMARY KEY` is sufficient and avoids `sqlite_sequence` table (D013)
- tmux colon separator is safe — tmux 3.5a silently converts `:` to `_`; underscore is the canonical separator (D014)
- Two-tab SSE UAT feasible with Playwright — Playwright headless EventSource aborts on no-initial-data connections; curl dual-stream proved the same property

## Files Created/Modified

- `internal/db/db.go` — DB/User types, WAL+FK DSN, SetMaxOpenConns(1), applySchema call, Close()
- `internal/db/schema.go` — 5 CREATE TABLE IF NOT EXISTS statements + MigrateFromJSON transactional import
- `internal/db/users.go` — FindOrCreate (INSERT OR IGNORE + SELECT), List, GetUser
- `internal/db/projects.go` — db.Project type, FindOrCreateProject, ListProjects, FindProjectByName
- `internal/db/tasks.go` — Task struct + 8 methods (CRUD, RepositionTask, SetTaskLabels, GetTaskLabels)
- `internal/db/labels.go` — Label struct, ErrLabelExists sentinel, CreateLabel, ListLabels, DeleteLabel, ListTaskLabels
- `internal/db/db_test.go` — 9 tests: WAL/FK/schema/user CRUD/migration
- `internal/db/tasks_test.go` — 10 tests: task CRUD + RepositionTask (4 edge cases) + SetTaskLabels
- `internal/db/labels_test.go` — 6 tests: label CRUD + duplicate + task_labels
- `internal/db/projects_test.go` — 6 tests: idempotency, distinct IDs, list order, FindProjectByName
- `internal/auth/middleware.go` — contextKey, Middleware (header extraction, dev@local, FindOrCreate, context attach), UserFromContext
- `internal/auth/middleware_test.go` — 6 tests: Tailscale header, fallback, context, name derivation
- `internal/projects/discovery.go` — Project type + Discover() implementation
- `internal/projects/discovery_test.go` — 4 tests: happy path, exclusions, empty root, alphabetical order
- `internal/manager/manager.go` — slug(), ListForProject(), CreateForProject(), DeleteForProject()
- `internal/manager/slug_test.go` — table-driven slug() tests
- `internal/sse/broker.go` — complete broker implementation (sync.RWMutex, buffered channels, non-blocking Publish)
- `internal/sse/broker_test.go` — 4 tests: subscribe, publish, fan-out, unsubscribe
- `internal/server/server.go` — complete rewrite: db/projectsRoot/broker fields, New() signature, 14 routes, all handlers, taskJSON/userJSON/labelJSON types, buildTaskJSON, serverSlug
- `internal/server/server_test.go` — updated helpers + 29 tests (2 skipped: tmux-only)
- `main.go` — db.Open, MigrateFromJSON, auth.Middleware, projectsRoot, broker construction and injection
- `web/index.html` — complete rewrite: dark-theme SPA, project switcher, session panel, kanban board, drag-and-drop, card modal, markdown renderer, label management, SSE client with 2s reconnect
- `infra/Caddyfile` — removed authorize blocks from /workspace* and /ttyd* for local testing
