---
estimated_steps: 6
estimated_files: 3
---

# T01: Add task_comments DB layer

**Slice:** S01 — WebSocket Proxy + Comments + Workflow Backend
**Milestone:** M004

## Description

Add the `task_comments` SQLite table plus `Comment` struct, `CreateComment`, and `ListComments` functions to the `internal/db` package. This is a pure database layer task — no server code touched. T02 (agentSession goroutine) calls `CreateComment` to persist `message_end` and `tool_execution_end` events; T03 (REST handlers) calls both functions. The DB layer must exist before either can be implemented.

Follow the exact patterns established by `internal/db/tasks.go` — same struct tags, same `db.db.QueryRow`/`db.db.Exec` idioms, same table-driven test structure in `internal/db/tasks_test.go`.

## Steps

1. **Add the table to schema.go** — in the `migrations[]` slice, add a new entry:
   ```sql
   CREATE TABLE IF NOT EXISTS task_comments (
       id           INTEGER PRIMARY KEY,
       task_id      INTEGER NOT NULL REFERENCES tasks(id) ON DELETE CASCADE,
       author       TEXT    NOT NULL DEFAULT '',
       role         TEXT    NOT NULL DEFAULT 'user',
       body         TEXT    NOT NULL DEFAULT '',
       comment_type TEXT    NOT NULL DEFAULT 'user',
       created_at   INTEGER NOT NULL DEFAULT (unixepoch())
   )
   ```
   Use `CREATE TABLE IF NOT EXISTS` (not ALTER TABLE) inside the migrations loop. The existing loop already silently skips `duplicate column name` errors — add a guard for `table already exists` too (check `strings.Contains(err.Error(), "already exists")`). No AUTOINCREMENT (D013).

2. **Define the Comment struct in comments.go** — create `internal/db/comments.go`:
   ```go
   package db
   
   import "time"
   
   // Comment represents a row in task_comments.
   type Comment struct {
       ID          int64     `json:"id"`
       TaskID      int64     `json:"task_id"`
       Author      string    `json:"author"`
       Role        string    `json:"role"`
       Body        string    `json:"body"`
       CommentType string    `json:"comment_type"`
       CreatedAt   time.Time `json:"created_at"`
   }
   ```

3. **Implement CreateComment** in `internal/db/comments.go`:
   ```go
   func (db *DB) CreateComment(taskID int64, author, role, body, commentType string) (Comment, error)
   ```
   Use `db.db.QueryRow` with `INSERT INTO task_comments (...) VALUES (?) RETURNING id, created_at` pattern — matches CreateTask exactly. `created_at` is a Unix timestamp from SQLite — scan as `int64`, convert to `time.Unix(ts, 0)`.

4. **Implement ListComments** in `internal/db/comments.go`:
   ```go
   func (db *DB) ListComments(taskID int64) ([]Comment, error)
   ```
   `SELECT id, task_id, author, role, body, comment_type, created_at FROM task_comments WHERE task_id = ? ORDER BY id ASC`. Scan `created_at` as `int64` → `time.Unix`. Return empty slice (not nil) on no rows.

5. **Write comments_test.go** — create `internal/db/comments_test.go` with table-driven tests:
   - `TestCreateComment` — insert a comment, verify all fields round-trip correctly
   - `TestListComments` — insert 3 comments, verify order=ASC, correct task_id filtering
   - `TestListComments_Empty` — list on task with no comments returns empty slice, no error
   - `TestListComments_TaskIsolation` — two tasks in same project; comments on task 1 don't appear in task 2 list
   - Use the DB setup pattern from `tasks_test.go`: `db.Open(":memory:")` + `db.FindOrCreateProject` + `db.CreateTask`

6. **Verify schema test still passes** — the existing `TestOpenCreatesSchema` in `db_test.go` checks that exactly 5 tables exist. Adding `task_comments` changes the count to 6. Update the expected count in that test from `5` to `6`.

## Must-Haves

- [ ] `task_comments` table created idempotently via `migrations[]` slice — no AUTOINCREMENT keyword
- [ ] `Comment` struct with correct JSON tags: `id`, `task_id`, `author`, `role`, `body`, `comment_type`, `created_at`
- [ ] `CreateComment` returns the full `Comment` with populated `ID` and `CreatedAt`
- [ ] `ListComments` returns `[]Comment` (never nil) ordered by id ASC
- [ ] All comment tests pass
- [ ] `TestOpenCreatesSchema` updated to expect 6 tables and passes
- [ ] `go test ./internal/db/...` exits 0

## Verification

```bash
cd /home/elendal/IdeaProjects/workspace/.gsd/worktrees/M004
go test ./internal/db/... -run TestComment -v
go test ./internal/db/... -v
```

Both commands must exit 0.

## Inputs

- `internal/db/schema.go` — existing `applySchema` + `migrations[]` pattern to extend
- `internal/db/tasks.go` — `CreateTask`/`ListTasks` patterns to follow exactly
- `internal/db/tasks_test.go` — DB setup pattern (`db.Open(":memory:")`) and table-driven structure to replicate
- `internal/db/db_test.go` — `TestOpenCreatesSchema` table count to update from 5 → 6

## Expected Output

- `internal/db/comments.go` — new file: Comment struct, CreateComment, ListComments
- `internal/db/comments_test.go` — new file: 4 table-driven tests, all passing
- `internal/db/schema.go` — `task_comments` added to migrations slice; existing `duplicate column name` skip condition extended to also skip `already exists`
- `internal/db/db_test.go` — table count assertion updated from 5 to 6
