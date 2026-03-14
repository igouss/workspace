# Decisions Register

<!-- Append-only. Never edit or remove existing rows.
     To reverse a decision, add a new row that supersedes it.
     Read this file at the start of any planning or research phase. -->

| # | When | Scope | Decision | Choice | Rationale | Revisable? |
|---|------|-------|----------|--------|-----------|------------|
| D001 | M001 | library | SQLite Go driver | modernc.org/sqlite (pure Go) preferred; fallback mattn/go-sqlite3 (CGO) | Pure Go avoids CGO linkage; homelab deploy is simple; GCC available if mattn needed | Yes — if modernc has issues |
| D002 | M001 | arch | User identity source | Tailscale-User-Login HTTP header | Caddy guarantees this header for all tailnet requests; unforgeable; zero login flow | No |
| D003 | M001 | arch | Project isolation | Tasks scoped by project_id FK in SQLite; one DB file | Single DB simpler than per-project files; project_id provides isolation | No |
| D004 | M001 | convention | tmux session namespacing | Prefix sessions with `{project-slug}:` | Native tmux name is string; colon prefix is clean convention, easy to strip in UI | Yes — if tmux colon causes issues |
| D005 | M001 | arch | Active project state | URL query param `?project=name` in the browser | Shareable URL, no server-side session state needed | Yes — if server-side session storage added later |
| D006 | M001 | arch | Real-time updates | Server-Sent Events (SSE), one stream per project | Simpler than WebSockets; one-directional (server → client) is all we need; native browser API | No |
| D007 | M001 | arch | Kanban columns | Fixed 4 columns (planning, in_progress, testing, done) | Sufficient for development workflow; custom columns deferred to later | Yes — revisit if R011 activated |
| D008 | M001 | arch | Card ordering | Float position field (1000, 2000, 3000...); midpoint insert | Standard approach; no reindex needed for typical inserts; gaps handle concurrent inserts | No |
| D009 | M001 | arch | Markdown rendering | Embedded ~80-line micro-renderer in index.html | No CDN dependency (homelab offline); handles bold/italic/headers/lists/code | Yes — if richer markdown needed |
| D010 | M001 | arch | Kanban board ownership | Shared per project (all users see same board) | Team kanban, not personal task tracker | No |
| D011 | M001 | data | tasks.json migration | Auto-migrate on startup: import existing tasks into "workspace" project | Zero data loss; "workspace" project maps to ~/IdeaProjects/workspace | No |
| D012 | S01/T02 | library | modernc SQLite DSN pragma format | Use `_pragma=journal_mode%3DWAL&_pragma=foreign_keys%3DON` — NOT `_journal_mode=WAL` | modernc.org/sqlite v1.46.1 only recognises `_pragma` query params; `_journal_mode`/`_foreign_keys` shorthand is not supported in this driver (those are mattn/go-sqlite3 conventions) | No |
| D013 | S01/T02 | schema | Remove AUTOINCREMENT from schema | `INTEGER PRIMARY KEY` (rowid alias) — no AUTOINCREMENT keyword | AUTOINCREMENT creates `sqlite_sequence` table, inflating table count from 5 to 6 and breaking TestOpenCreatesSchema. SQLite rowid aliasing provides the same auto-increment semantics without that table. | No |
| D014 | S02/plan | convention | tmux session naming (supersedes D004) | `{slug}_{session_name}` where `slug(s)` = `strings.ToLower` + replace `[^a-z0-9]+` with `_` | tmux 3.5a silently converts `:` to `_` in session names — colon is part of tmux target syntax (`session:window.pane`) and cannot be used as a separator. Verified empirically: `tmux new-session -s "workspace:test"` creates `workspace_test`. | No |
| D015 | S03/T01 | error-handling | Label duplicate detection | `ErrLabelExists` sentinel (plain `errors.New`) exported from `internal/db`; callers use `errors.Is` | No raw SQLite error codes in callers. INSERT OR IGNORE + RowsAffected() check in CreateLabel — if 0 rows affected, return sentinel. Decouples callers from the SQLite driver. | No |
| D016 | S03/T01 | data | task_labels SET operation | `SetTaskLabels` wraps DELETE-all + INSERT-each in a BEGIN/COMMIT transaction | Atomic replacement prevents partial label states if a crash occurs mid-update. | No |
| D017 | S03/T02 | code | serverSlug inlined in server.go | `serverSlug()` duplicates `manager.slug()` logic (lowercase + `[^a-z0-9]+` → `_`) | `manager.slug()` is unexported and cannot be called cross-package. Inlining avoids exporting it or adding a util package for a one-liner. | Yes — export if a third caller appears |
| D018 | S03/T02 | api | PUT task label_ids nil vs empty | nil `label_ids` in PUT body → labels untouched; `[]` → all labels cleared | Standard JSON zero-value distinction: omitting the field preserves state, explicit empty array is an intentional clear. Implemented via pointer check (`req.LabelIDs != nil`). | No |
| D019 | S03/T01 | performance | Bulk label load for task list | Single JOIN query + in-memory `map[taskID][]Label` merge in `ListTaskLabels` | Eliminates N+1 — one query regardless of task count. Two-query approach (tasks then labels) keeps SQL simple while still being O(tasks+labels). | No |
