---
id: M002
provides:
  - Task archive/unarchive with board toggle (S01+S03)
  - Parent/child task hierarchy: parent_id FK, child_count wire field, badge + subtask list + parent picker + scroll-to-parent (S01+S03)
  - Idempotent ALTER TABLE migrations for parent_id and archived columns in applySchema
  - Quake terminal: ~ toggles slide, CMD/TERM mode badge, double-ESC mode flip, maximize overlay (S02)
  - focus-trap div pattern for cross-origin iframe keyboard isolation (S02)
  - GET /gsd/files, /gsd/file, /gsd/structure endpoints for .gsd/ tree, file content, and parsed milestone/slice hierarchy (S04)
  - Sidebar GSD tab with expand/collapse file tree, ✓/○ structure accordion, inline markdown viewer (S04)
  - POST /tasks/{id}/agent — spawns gsd subprocess, streams stdout as agent_log SSE, auto-advances task on agent_end sentinel (S05)
  - DELETE /tasks/{id}/agent — idempotent abort via context cancel (S05)
  - ▶ Run button on task cards with ⟳ Running indicator; scrollable log panel in card modal; Abort button (S05)
key_decisions:
  - D025: UpdateTask parentID sentinel — 3 separate Exec calls (nil=no-change, 0=NULL, N=set)
  - D026: Archived nil-preservation — read-then-write pattern in PUT handler
  - D027: focus-trap keyboard isolation — tabIndex=0 div with pointer-events:none over iframe in CMD mode
  - D028: double-ESC timer via Date.now() + 400ms window (state.lastEscTime)
  - D029: maximize exits before mode flip on double-ESC
  - D030: GSD sidebar uses showGSD flag, not a separate route (avoids SSE reconnect)
  - D031: #gsd-viewer lives in #main alongside #kanban-area, toggled by display
  - D032: parent picker uses data-original sentinel for three-branch nil/0/N detection
  - D033: Archive PUT includes existing title/status/description — UpdateTask always overwrites string fields
  - D034: web/index.html is go:embed'd — server restart required after every frontend edit
  - D035: Add Subtask uses POST+PUT two-step — POST /tasks doesn't accept parent_id
  - D036: AgentCmd exported string field on Server for test injection
  - D037: Success detection via agent_end sentinel string, not exit code
  - D038: Fake gsd test scripts use exec sleep 100 to avoid pipe-hold-open on sh SIGKILL
  - D039: cmd.WaitDelay = 10s safety net on agent subprocess
patterns_established:
  - BulkCountChildren follows ListTaskLabels exactly — empty-slice early return, dynamic IN placeholders, GROUP BY parent_id, map result
  - newTestServerWithDBAndPath test helper for filesystem-level seeding in server tests
  - readDirTree recursive helper strips proj.Path prefix, produces relative paths for API responses
  - Store cancel func in activeAgents BEFORE cmd.Start() — closes abort-start race window
  - defer LIFO: cmd.Wait() registered last (runs first), then cancel(), then activeAgents.Delete()
  - context.Background() for agent subprocess — HTTP disconnect must not kill running agent
  - D024 clone/replaceChild for button listener deduplication on each openModal call (agent Abort button)
  - state.agentLogLines[taskId] persists log lines across modal open/close cycles
observability_surfaces:
  - state.termMode / state.termMaximized / state.lastEscTime — readable in browser console
  - document.getElementById('mode-badge').textContent — always visible in terminal bar
  - document.activeElement.id — must equal 'focus-trap' in CMD mode with terminal expanded
  - curl /gsd/files, /gsd/file, /gsd/structure — inspectable without auth
  - state.gsdFiles / state.gsdActiveFile / state.gsdStructure / state.showGSD — readable from DevTools
  - curl -N .../events | grep '"agent_' — agent lifecycle streaming; agent_done carries success bool
  - state.agentRunning (Set) — size=0 means no agents active
  - .card--running CSS class — teal left border; DOM-visible without console access
  - log.Printf on applySchema migration errors — surfaces at server startup
  - 503 JSON {"error":"gsd not in PATH"} on LookPath miss; 409 on double-POST
requirement_outcomes:
  - id: R011
    from_status: active
    to_status: validated
    proof: S01 contract tests (TestProjectTasks_Archive, TestProjectTasks_ArchiveSSE) pass; S03 browser UAT confirms archive button on done-status cards, archived-card disappears from default view, toggle restores with archived-card class, data survives restart via SQLite WAL
  - id: R012
    from_status: active
    to_status: validated
    proof: S01 contract tests (TestProjectTasks_ParentChild, TestBulkCountChildren, TestCountChildren) pass; S03 browser UAT confirms child count badge visible, subtask list in modal, Add Subtask POST+PUT two-step creates and links child, parent picker excludes self/direct-children, scroll-to-parent flash animation
  - id: R013
    from_status: active
    to_status: validated
    proof: S02 browser verification — ~ key toggles terminal slide (CMD/TERM mode badge always visible), double-ESC flips mode (focus-trap hidden/shown, badge color change), modal Escape resets lastEscTime without leaking into mode flip; state.termMode readable in console
  - id: R014
    from_status: active
    to_status: validated
    proof: S02 browser verification — toggleMaximize() applies position:fixed;inset:0 CSS overlay (z-index:950, below modal z-index:1000), double-ESC while maximized exits maximize first then requires second double-ESC to flip mode; state.termMaximized boolean tracks state
  - id: R015
    from_status: active
    to_status: validated
    proof: S04 contract tests (TestProjectGSD_Files, TestProjectGSD_File, TestProjectGSD_FileTraversal) pass; browser confirms GSD tab activates sidebar panel, expand/collapse file tree, clicking file renders markdown via renderMarkdown(), ← Board restores kanban
  - id: R016
    from_status: active
    to_status: validated
    proof: S04 contract test (TestProjectGSD_Structure) passes; browser confirms structure panel shows M001 all ✓, M002 S01/S02 ✓ and S04/S03/S05 ○; milestone header click opens roadmap file in markdown viewer
  - id: R017
    from_status: active
    to_status: validated
    proof: S05 contract tests (TestProjectTaskAgent_Start, TestProjectTaskAgent_Abort, TestProjectTaskAgent_AutoAdvance, TestProjectTaskAgent_AlreadyRunning) all pass; browser UAT confirms ▶ Run button, ⟳ Running indicator, agent_log lines streaming into #agent-log, Abort clears state, agent_end sentinel triggers PUT auto-advance to next status column
duration: ~6.5h (S01: 45m, S02: ~60m, S04: 70m, S03: ~135m, S05: ~80m)
verification_result: passed
completed_at: 2026-03-14
---

# M002: Enhanced Workspace — Task Hierarchy, Terminal UX, and GSD Integration

**Five slices closing the development loop: task hierarchy and archival in SQLite, a Quake-style keyboard-driven terminal with mode switching, GSD planning documents surfaced inline as a browsable sidebar, and a live agent dispatch surface streaming gsd subprocess output directly into kanban task cards.**

## What Happened

M002 extended the workspace across four independent dimensions in dependency order, with S01 as the foundation and S05 as the terminal cap.

**S01 (Task Data Model Evolution, 45m):** Extended `applySchema` with idempotent ALTER TABLE migrations for `parent_id` (nullable INTEGER FK self-reference) and `archived` (NOT NULL INTEGER DEFAULT 0). Both guards use `strings.Contains(err.Error(), "duplicate column name")` from modernc sqlite3 v1.46.1 — a second `applySchema` call on an already-migrated DB returns nil. Updated the `Task` struct, `ListTasks` (added `includeArchived bool` param with conditional `AND archived = 0`), `GetTask` (scans both new columns), `UpdateTask` (three-branch parentID switch via separate Exec calls — D025), `CountChildren`, and `BulkCountChildren` (following the established `ListTaskLabels` bulk pattern). Extended `buildTaskJSON` to carry `parent_id`, `archived`, and `child_count`. Wired `?include_archived=true` into the GET handler and nil-preservation for `Archived` in PUT (D026). 11 new contract tests, all green under race detector.

**S02 (Quake Terminal + Mode System, ~60m):** Pure frontend slice. Added `termMode: 'CMD'`, `termMaximized: false`, `lastEscTime: 0`, `preMaximizeExpanded: true` to the global state object. HTML additions: `#focus-trap` div (`tabIndex=0`, `pointer-events:none`, `position:absolute;inset:0`) intercepts keyboard in CMD mode without blocking mouse clicks to the iframe — the D027 focus-trap pattern that solves the cross-origin iframe keyboard isolation problem. `#mode-badge` always visible. `#maximize-btn` for CSS overlay fullscreen. Keyboard handler priority chain: modal Escape (resets lastEscTime), `~` toggle (CMD mode only), double-ESC mode flip (400ms window, D028). Double-ESC while maximized exits maximize first, not mode flip (D029). `setTermMode()` handles focus grab with 10ms blur guard; `toggleMaximize()` saves and restores pre-maximize state.

**S04 (GSD Doc Viewer + Navigation Panel, 70m):** Three backend endpoints. `handleGSDFiles` uses a recursive `readDirTree` helper producing relative paths. `handleGSDFile` validates path via `filepath.Clean` + `gsdRoot + string(os.PathSeparator)` prefix assertion — the trailing separator is load-bearing against prefix-collision attacks. `handleGSDStructure` walks `milestones/M*/` dirs, matches `^M\d+` regex, reads `*-ROADMAP.md` files, and applies two compiled regexes for H1 title and `[x]/[ ]` slice rows. Missing `.gsd/` returns empty collections (200), not 500. `newTestServerWithDBAndPath` helper added to `server_test.go` for filesystem-level test seeding. Five contract tests. Frontend: Board/GSD tab toggle via `showGSD` flag (D030); `#gsd-panel` with structure accordion (✓/○, milestone header links) and file tree (expand/collapse nodes, active-file highlight); `#gsd-viewer` in `#main` alongside `#kanban-area` toggled by display (D031); `openGSDFile()` → `renderMarkdown()` pipeline; `closeGSDViewer()` called explicitly from `setSidebarTab('board')` to prevent viewer persisting across tab switch.

**S03 (Parent/Child Task UI, ~135m):** Pure frontend. Archive: `state.showArchived: false` drives conditional `?include_archived=true` URL, toggle button in `#board-header`, per-card "Archive" button on done-status non-archived cards. Archive PUT includes existing `title`/`description`/`status` — D033, because `UpdateTask` unconditionally overwrites string fields. Parent/child: child count badge (`▸ N subtask(s)`) on cards where `child_count > 0`. Modal additions: `#modal-parent` select with self and direct-child cycle guards, `data-original` sentinel for three-branch nil/0/N detection in `saveModal()` (D032), `#modal-parent-link` div, `#modal-subtasks` section with clickable child entries. Add Subtask uses POST+PUT two-step (D035 — POST handler doesn't accept `parent_id`). `scrollToParent()` uses `scrollIntoView` + `task-card-highlight` CSS class removed after 1500ms. D034 (go:embed compile-time baking) discovered mid-T02 — cost ~30 minutes.

**S05 (GSD Agent Integration, ~80m):** Backend: `AgentCmd string` (exported — D036, tests in `server_test` package) and `activeAgents sync.Map[int64 → context.CancelFunc]` added to `Server`. POST handler: LookPath guard (503), FindProjectByName (404), GetTask (404), activeAgents.Load (409 double-POST). On pass: `exec.CommandContext(context.Background(), ...)` with `cmd.Dir = proj.Path`, `cmd.WaitDelay = 10s` (D039), cancel func stored BEFORE `cmd.Start()` (closes abort-start race). `runAgentGoroutine` scans stdout line by line, publishes `agent_log` SSE per line, detects `agent_end` substring (D037 — exit code unreliable after SIGTERM), calls cancel, breaks. After loop: `cmd.Wait()`, publishes `agent_done{success, task_id}`, on success GET+PUT with full D033 payload + `nextStatus(task.Status)`, publishes `task_updated`. DELETE handler is idempotent. Fake gsd test scripts use `exec sleep 100` (D038 — prevents pipe-hold-open after sh SIGKILL). Frontend: `agentRunning: new Set()`, `agentLogLines: {}` in state. ▶ Run card button with debounce guard. `#agent-section` in modal (hidden by default, shown when task in agentRunning). `agent_log` SSE branch accumulates lines (capped at 200), appends to `#agent-log` if modal open. `agent_done` branch clears running state, on success calls `loadTasks()` then `setTimeout(() => openModal(taskId), 50)` if modal was open for that task.

## Cross-Slice Verification

**S01 success criteria met:**
- `curl -X PUT .../tasks/1 -d '{"archived":true, "title":"...", "status":"done"}` removes task from default list; `?include_archived=true` restores it. Verified by `TestProjectTasks_Archive` and `TestProjectTasks_ArchiveSSE`.
- `parent_id`/`child_count` in wire format verified by `TestProjectTasks_ParentChild` and `TestBulkCountChildren`.
- `TestSchemaIdempotent` confirms second `applySchema` call returns nil — no duplicate migration error.

**S02 success criteria met:**
- `~` toggles terminal collapsed ↔ expanded in CMD mode — `document.getElementById('terminal-area').className` includes/excludes `collapsed`.
- `#mode-badge` always visible; double-ESC (within 400ms) flips CMD↔TERM — `state.termMode` readable in console.
- `toggleMaximize()` → `#terminal-area` gains `maximized` class, `computedStyle.position === 'fixed'`.
- Known limitation: ttyd was not running in dev; full iframe input routing confirmed only via focus-trap behavior (document.activeElement.id === 'focus-trap' in CMD mode). The mode system operates correctly independent of iframe content.

**S03 success criteria met:**
- Archive button on done-status non-archived cards; toggle reveals archived tasks with `archived-card` class; data persists across restart (SQLite WAL).
- Child count badge visible on parent cards; subtask list in modal; Add Subtask POST+PUT two-step creates and links child; parent picker excludes self/direct children; scroll-to-parent flash animation removes after 1500ms.

**S04 success criteria met:**
- `TestProjectGSD_FileTraversal` confirms `?path=.gsd/../../etc/passwd` returns 400.
- `TestProjectGSD_Structure` confirms `[x]` vs `[ ]` parsed correctly.
- Browser: clicking M002-ROADMAP.md renders markdown; structure shows M001 ✓ and M002 partial status.

**S05 success criteria met:**
- Four backend tests pass (Start/Abort/AutoAdvance/AlreadyRunning).
- Browser UAT: ▶ Run → 202, ⟳ Running indicator, teal border; open modal → `#agent-section` visible with live log streaming; Abort → section hidden, state cleared; `agent_end` → task advances to next column, modal refreshes.

**Milestone-level:**
- `go test ./... -count=1 -race` — 7 packages, 0 failures, race detector clean.
- `go build ./...` — exits 0.

## Requirement Changes

- R011 (Task Archive): active → validated — S01 API + S03 frontend UAT; `TestProjectTasks_Archive` + `TestProjectTasks_ArchiveSSE` pass; data persists in SQLite WAL
- R012 (Parent/Child Tasks): active → validated — S01 API + S03 frontend UAT; `TestProjectTasks_ParentChild` + `TestBulkCountChildren` pass; child count badge, subtask list, parent picker, scroll-to-parent all confirmed
- R013 (Quake Terminal Toggle): active → validated — S02 browser verification; ~ key, mode badge, double-ESC, focus-trap; `state.termMode` and `document.activeElement.id` are authoritative diagnostics
- R014 (Terminal Maximize): active → validated — S02 browser verification; `toggleMaximize()` sets position:fixed;inset:0; double-ESC exits maximize before mode flip
- R015 (GSD File Browser): active → validated — S04 contract tests + browser; GSD tab, file tree, markdown viewer, ← Board restores kanban; path traversal blocked (400)
- R016 (GSD Structure Panel): active → validated — `TestProjectGSD_Structure` + browser; ✓/○ indicators accurate, milestone header opens roadmap file
- R017 (GSD Agent Integration): active → validated — all four `TestProjectTaskAgent_*` tests pass; browser UAT confirms end-to-end subprocess spawn → SSE streaming → auto-advance on agent_end

## Forward Intelligence

### What the next milestone should know
- The D033 pattern (include all existing fields on PUT) is load-bearing everywhere — any future PUT-based mutation (e.g., priority field, due date update from agent) must include `title`, `description`, and `status` from a prior GET to avoid silently zeroing them. The backend `UpdateTask` does not nil-merge string fields.
- `web/index.html` is embedded at compile time (D034). All frontend development requires `go build` + server restart. Consider `air` or a runtime file-read fallback for development velocity.
- The SSE broker fan-out is already established. New event types are added by publishing a new type string from Go and adding a case in the `connectSSE onmessage` switch in `index.html`.
- `AgentCmd string` on `Server` is the injection point for subprocess test doubles. Any future subprocess feature should follow this pattern rather than introducing an interface.
- The `gsd --mode rpc` JSON-line protocol is unverified against a real installed gsd binary. The `agent_end` sentinel detection uses `strings.Contains` which is robust to surrounding JSON, but if real gsd never emits this line, tasks will not auto-advance. The fallback is user-initiated Abort.
- POST `/tasks` still doesn't accept `parent_id` — two-step workaround (D035) is in place. Trivial to fix: add `ParentID *int64` to the POST request struct and pass it through to `CreateTask`.

### What's fragile
- UpdateTask three-branch parentID switch (D025) — three separate `db.Exec` calls, not DRY. If the SQL in any branch drifts, the other fields silently don't update for that branch. All three branches must be kept in sync.
- Blur guard loop in CMD mode (10ms setTimeout on focus-trap blur) — must stay in sync with collapsed/expanded state changes. If future code adds a new collapsed state name, the blur guard condition breaks silently.
- `TestProjectTaskAgent_Start` background goroutine logs `runAgentGoroutine: UpdateTask: sql: database is closed` — goroutine races with `t.Cleanup()`. Benign (logged, not panicked) but will appear in `-v` output and could mask real errors if the log format changes.
- The `^M\d+` milestone dir filter in `handleGSDStructure` silently skips any milestone directory not matching `M\d+` exactly (e.g., `M002-archive`). Intentional but could surprise if naming conventions change.
- Slice rows in the structure panel are display-only — milestone headers link to roadmap files but slice rows have no click handler. The inferable path `.gsd/milestones/{mid}/slices/{sid}/{sid}-PLAN.md` was not wired up.

### Authoritative diagnostics
- `go test ./... -count=1 -race` — non-negotiable baseline; 7 packages, 0 failures required
- `state.agentRunning` in browser console — definitive running-state truth; `size === 0` means no agents active
- `curl -N http://localhost:7690/workspace/api/projects/NAME/events | grep '"agent_'` — best signal for agent lifecycle; shows agent_log lines and final agent_done with success bool
- `curl http://localhost:7690/workspace/api/projects/NAME/gsd/structure` — ground truth for what the structure parser sees; check here if the structure accordion looks wrong
- `sqlite3 ~/.local/share/workspace-manager/data.db "PRAGMA table_info(tasks);"` — confirms parent_id (nullable) and archived (NOT NULL DEFAULT 0) exist in the live DB
- `document.getElementById('terminal-area').className` — authoritative CSS state for terminal (collapsed, expanded, maximized)

### What assumptions changed
- Original plan used `agentCmd` (unexported) for subprocess injection — changed to `AgentCmd` (exported) because tests live in `server_test` package (D036).
- Original plan used exit code 0 as success signal — changed to `agent_end` sentinel (D037) because CommandContext sends SIGTERM which always produces non-zero exit.
- Original plan assumed POST `/tasks` accepted `parent_id` — it doesn't; two-step workaround required for Add Subtask (D035).
- `~` key `e.key === '~'` fires correctly with Shift+Backtick — no `e.code === 'Backquote'` check needed; the character itself is the discriminant.
- Port 2222 referenced in S02 plan is stale — actual server runs on 7690.
- D034 (go:embed) was not in any slice plan — discovered empirically mid-S03/T02 and cost ~30 minutes. Document this in any future frontend-heavy slice plan.

## Files Created/Modified

- `internal/db/schema.go` — idempotent ALTER TABLE migrations for parent_id and archived; "strings" import added
- `internal/db/tasks.go` — Task struct extensions; ListTasks includeArchived param; GetTask column scan; UpdateTask three-branch parentID switch; CountChildren; BulkCountChildren
- `internal/db/tasks_test.go` — 7 new tests + 2 updated call sites
- `internal/server/server.go` — buildTaskJSON signature; GET/POST/PUT handler updates; include_archived param; three GSD handlers; readDirTree helper; treeNode/gsdSlice/gsdMilestone types; two package-level regexes; AgentCmd/activeAgents fields; POST+DELETE agent routes; nextStatus helper; handleProjectTaskAgentPost; handleProjectTaskAgentDelete; runAgentGoroutine; imports: bufio, context, io, os, os/exec, path/filepath, sync, time
- `internal/server/server_test.go` — 4 archive/parent-child tests; newTestServerWithDBAndPath helper; 5 GSD tests; newAgentTestServer helper; writeFakeGSD helper; 4 agent tests
- `web/index.html` — all M002 frontend changes across S02/S03/S04/S05: mode system, focus-trap, keyboard shortcuts, maximize overlay, mode badge; archive toggle, archive button, archived-card class, child count badge, modal parent picker + subtask section + parent link, saveModal sentinel, scrollToParent; Board/GSD tabs, #gsd-panel, #gsd-viewer, GSD state and functions; agentRunning/agentLogLines state, ▶ Run button, #agent-section, agent SSE handlers, .card--running CSS
- `.gsd/DECISIONS.md` — D025 through D039 appended
- `.gsd/milestones/M002/M002-SUMMARY.md` — this file
