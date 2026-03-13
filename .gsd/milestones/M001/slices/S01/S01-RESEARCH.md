# S01: SQLite Foundation + Auth — Research

**Date:** 2026-03-13

## Summary

S01 lays the data layer that every downstream slice depends on. Two things must be rock-solid before the coder touches anything: (1) the SQLite driver is confirmed buildable and functional, and (2) the auth middleware contract is unambiguous. Both are verified below.

`modernc.org/sqlite` v1.46.1 resolves, compiles, and passes a WAL+CRUD smoke test with no CGO or GCC involvement — the D001 decision is retired. The existing JSON kanban store stays untouched; S01 adds new packages alongside it. Existing `go test ./...` passes today and must still pass after S01.

The existing `tasks.json` has 2 live tasks that must survive into the new schema. Migration logic belongs in a standalone `MigrateFromJSON` function (not inside `db.Open`) so it stays testable and optional.

## Recommendation

Use `modernc.org/sqlite` (pure Go, no CGO, confirmed working). Open the DB with WAL mode + `PRAGMA foreign_keys=ON` in a single connection-setup block. Schema: `CREATE TABLE IF NOT EXISTS` for all 5 tables — no migration table needed at this version, only `IF NOT EXISTS` idempotency. Auth middleware reads `Tailscale-User-Login`; falls back to `dev@local` when header is absent (localhost dev). Use an unexported struct context key type — never a string.

## Don't Hand-Roll

| Problem | Existing Solution | Why Use It |
|---------|------------------|------------|
| SQLite WAL + FK setup | `db.Exec("PRAGMA journal_mode=WAL; PRAGMA foreign_keys=ON")` at open time | Both pragmas must run before any query; do it in `Open()`, not lazily |
| Typed context key | `type contextKey struct{}` (unexported) | Prevents any external package from forging the key; standard Go idiom |
| Schema idempotency | `CREATE TABLE IF NOT EXISTS` | Cheap, correct, no version table needed for a first-version schema |

## Existing Code and Patterns

- `internal/kanban/store.go` — JSON store; **do not touch**. It stays as-is. `internal/db/` is a new package alongside it.
- `internal/server/server.go` — HTTP mux; S01 does not modify routes, only wires the auth middleware. The existing `CORS` headers logic stays in `ServeHTTP`.
- `internal/manager/manager.go` — tmux wrapper; `List()` parses `name:created:attached` by splitting on `:` with n=3. **This breaks in S02** when session names contain a colon (e.g. `project:session`). Flag this for S02 — do not fix in S01.
- `main.go` — Entry point. S01 wires `db.Open(dataDir+"/data.db")` and `auth.Middleware(db)` here. The existing `kanban.NewStore(dataDir)` and `manager.New()` stay untouched.
- `~/.local/share/workspace-manager/tasks.json` — **Exists** with 2 tasks (IDs 2 and 3, statuses `in_progress` and `planning`). Must be migrated in S01 to avoid data loss.

## Confirmed Deliverables for S01

Based on the milestone boundary map, S01 must produce exactly:

```
internal/db/db.go          — Open(path string) (*DB, error); WAL + FK pragmas; schema apply
internal/db/schema.go      — CREATE TABLE IF NOT EXISTS for all 5 tables + MigrateFromJSON
internal/db/users.go       — FindOrCreate(login, name string) (User, error); List() ([]User, error)
internal/auth/middleware.go — Middleware(db *db.DB) func(http.Handler) http.Handler
                              UserFromContext(ctx context.Context) (*db.User, bool)
```

Types exposed:
```go
type User struct {
    ID        int64
    Login     string
    Name      string
    CreatedAt int64
}
```

## SQLite Schema

```sql
CREATE TABLE IF NOT EXISTS users (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    login      TEXT    UNIQUE NOT NULL,
    name       TEXT    NOT NULL DEFAULT '',
    created_at INTEGER NOT NULL DEFAULT (unixepoch())
);

CREATE TABLE IF NOT EXISTS projects (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    name       TEXT    UNIQUE NOT NULL,
    path       TEXT    NOT NULL DEFAULT '',
    created_at INTEGER NOT NULL DEFAULT (unixepoch())
);

CREATE TABLE IF NOT EXISTS tasks (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    project_id  INTEGER NOT NULL REFERENCES projects(id),
    title       TEXT    NOT NULL,
    description TEXT    NOT NULL DEFAULT '',
    status      TEXT    NOT NULL DEFAULT 'planning',
    position    REAL    NOT NULL DEFAULT 0,
    assignee_id INTEGER REFERENCES users(id),
    due_date    TEXT,
    created_by  INTEGER REFERENCES users(id),
    created_at  INTEGER NOT NULL DEFAULT (unixepoch()),
    updated_at  INTEGER NOT NULL DEFAULT (unixepoch())
);

CREATE TABLE IF NOT EXISTS labels (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    project_id INTEGER NOT NULL REFERENCES projects(id),
    name       TEXT    NOT NULL,
    color      TEXT    NOT NULL DEFAULT '#808080',
    UNIQUE(project_id, name)
);

CREATE TABLE IF NOT EXISTS task_labels (
    task_id  INTEGER NOT NULL REFERENCES tasks(id)  ON DELETE CASCADE,
    label_id INTEGER NOT NULL REFERENCES labels(id) ON DELETE CASCADE,
    PRIMARY KEY (task_id, label_id)
);
```

## Auth Middleware Spec

```
Header: Tailscale-User-Login  →  login string
Header: Tailscale-User-Name   →  name string (optional; fallback: strip @domain from login)
Absent (localhost):             →  login = "dev@local", name = "Dev"

Flow:
  1. Extract login from header (or use fallback)
  2. db.FindOrCreate(login, name) → *User
  3. r = r.WithContext(context.WithValue(r.Context(), contextKey{}, user))
  4. next.ServeHTTP(w, r)

UserFromContext(ctx) → (*User, bool)
  → ctx.Value(contextKey{}).(*User)
```

No HTTP 401 / no redirect — this is always auto-provisioned. Unauthenticated is impossible in production (Caddy enforces Tailscale). Dev bypass via fallback.

## tasks.json Migration

Function: `MigrateFromJSON(db *DB, jsonPath string) error`  
Called from `main.go` after `db.Open()`.

```
1. If jsonPath does not exist → return nil (no-op)
2. Parse tasks.json into []legacyTask  
3. FindOrCreate project {name:"workspace", path:~/IdeaProjects/workspace}
4. For each task: INSERT into tasks with project_id, position=float64(i+1)*1000
5. Rename jsonPath → jsonPath+".migrated" to prevent re-run
```

Fields that don't exist in legacy: `assignee_id`=NULL, `due_date`=NULL, `created_by`=NULL. Status values match (planning/in_progress/testing/done — same strings).

## Constraints

- Driver import path: `_ "modernc.org/sqlite"` — driver name is `"sqlite"` (not `"sqlite3"`)
- `PRAGMA foreign_keys=ON` must be set **per connection**, not per DB file — use `sql.DB.SetMaxOpenConns(1)` or `ConnectHook` to ensure it applies; simpler: `db.Exec` it immediately after `sql.Open`
- `go test ./...` must pass before and after S01 — existing kanban and server tests do not change
- Go module is `workspace-manager` — new packages import as `workspace-manager/internal/db`, `workspace-manager/internal/auth`
- DB file path: `<dataDir>/data.db` — `os.MkdirAll(dataDir)` must happen before `sql.Open`
- `modernc.org/sqlite` is already in go.mod (added during research)

## Common Pitfalls

- **WAL mode ignored after first PRAGMA** — SQLite WAL pragma is a no-op if the file already exists in another mode; `PRAGMA journal_mode=WAL` returns the *actual* mode. Check the return value in `Open()` and log a warning if it isn't `"wal"`.
- **foreign_keys pragma per-connection** — `sql.DB` uses a connection pool. If you call `PRAGMA foreign_keys=ON` once on the pool, other connections won't have it. Use `sql.Open` with `_foreign_keys=on` in the DSN: `file:path.db?_foreign_keys=on&_journal_mode=WAL` — modernc supports this DSN format.
- **Context key string collision** — Never use `type contextKey = string` or a plain string value. Use `type contextKey struct{}` so external packages cannot forge the key.
- **manager.List() colon parsing** — The existing `SplitN(line, ":", 3)` in `manager.go` will silently misparse `project:session:created:attached` format. Don't call `manager.List()` from S01 code, and flag this for S02.
- **Concurrent writes** — WAL handles concurrent reads fine; concurrent writes serialize automatically. With `SetMaxOpenConns(1)` this is moot but adds clarity. The kanban.Store uses its own mutex — no interaction.

## Open Risks

- `modernc.org/sqlite` DSN `_journal_mode=WAL` — confirmed to work in the driver by documentation; validated in smoke test that `PRAGMA journal_mode=WAL` returns `"wal"`. The DSN form (`?_journal_mode=WAL`) is the safer approach since it applies at connection open, not as a separate statement.
- `MigrateFromJSON` running twice — rename to `.migrated` prevents it, but if the rename fails after insert, the next startup will attempt re-import and hit duplicate rows (project uniqueness constraint protects projects, but tasks will duplicate). Safest: do migration in a transaction; rename atomically after commit.
- Name field derivation — if `Tailscale-User-Name` is absent, strip `@domain` from login. If login has no `@`, use the full login as name.

## Skills Discovered

| Technology | Skill | Status |
|------------|-------|--------|
| Go / standard library | N/A | built-in |
| modernc.org/sqlite | N/A | none found — pure Go stdlib wrapper, no skill needed |

## Sources

- `modernc.org/sqlite` v1.46.1 confirmed: `go get` + WAL smoke test passed in isolated module (source: local execution)
- DSN format `file:path?_foreign_keys=on&_journal_mode=WAL`: supported by modernc driver (source: modernc.org/sqlite README via go module)
- Typed context keys: standard Go idiom from `context` package docs
- `tasks.json` content confirmed: 2 tasks, IDs 2 and 3, statuses `in_progress` and `planning` (source: `~/.local/share/workspace-manager/tasks.json`)
