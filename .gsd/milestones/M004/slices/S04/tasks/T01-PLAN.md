---
estimated_steps: 5
estimated_files: 2
---

# T01: Add subtask instructions injection to first agent prompt

**Slice:** S04 — Image Paste + Subtask Instructions + Panel Polish
**Milestone:** M004

## Description

When a user sends their first prompt to gsd for a task, the backend intercepts it, looks up any child tasks, and prepends a markdown subtask list to the message. This gives gsd the work breakdown as context without the user needing to repeat it. The injection is race-safe (checked and set inside `stdinMu`), happens once per session (gated by `firstPromptSent bool`), and is silent if the task has no children.

## Steps

1. **Add `ListChildTasks` to `internal/db/tasks.go`**: add a function `ListChildTasks(parentID int64) ([]Task, error)` that executes `SELECT id, title FROM tasks WHERE parent_id = ? ORDER BY position ASC` and returns the results. Reuse the existing `db.db.QueryContext` pattern from `CountChildren`. Return `nil, nil` (not an error) when there are no rows.

2. **Add `firstPromptSent bool` to `agentSession` struct** in `internal/server/server.go`: add the field immediately after `pendingUITimer *time.Timer`. No initialization needed — zero value is `false`.

3. **Intercept first prompt in `clientReaderGoroutine`**: currently the loop decodes into `map[string]any`, acquires `stdinMu`, encodes straight to stdin, then releases. Change the flow so that **inside `stdinMu.Lock()`** (after acquiring, before encoding):
   - Check: `cmdType, _ := cmd["type"].(string); if cmdType == "prompt" && !sess.firstPromptSent`
   - If true: set `sess.firstPromptSent = true`; fetch `s.db.ListChildTasks(sess.taskID)` (ignore errors — if it fails, proceed with the original message)
   - If children len > 0: build a markdown prefix:
     ```
     ## Subtasks\n\n- {title1}\n- {title2}\n...\n\n
     ```
     Prepend it to `cmd["message"]` string value
   - Log: `log.Printf("agentSession %d: prepended %d subtasks to first prompt", sess.taskID, len(children))`
   - Encode the (possibly modified) `cmd` to `sess.stdin`
   - Release `stdinMu`

4. **Verify** with `go test ./...` — all packages must pass with zero failures.

5. **Check race safety**: confirm in the code that `sess.firstPromptSent` is both read and written exclusively inside `sess.stdinMu.Lock()` — this is the only correctness constraint.

## Must-Haves

- [ ] `ListChildTasks(parentID int64) ([]Task, error)` in `internal/db/tasks.go`
- [ ] `firstPromptSent bool` field on `agentSession` struct
- [ ] Check-and-set of `firstPromptSent` occurs inside `sess.stdinMu.Lock()`
- [ ] Subtask injection only on first `type=="prompt"` command; all other commands unaffected
- [ ] DB errors from `ListChildTasks` are swallowed (log + continue with original message) — never block the prompt
- [ ] `go test ./...` exits 0

## Verification

- `cd /home/elendal/IdeaProjects/workspace/.gsd/worktrees/M004 && go test ./...` — all packages exit 0
- Manual code review: grep `firstPromptSent` in `server.go` — both the read and write must appear between `stdinMu.Lock()` and `stdinMu.Unlock()`

## Observability Impact

- **Happy path**: server stdout emits `agentSession <id>: prepended <N> subtasks to first prompt` when injection fires
- **Error path**: server stdout emits `agentSession <id>: ListChildTasks: <err> — continuing without subtask injection`; prompt is delivered unmodified — injection failure is never fatal
- **Inspect**: `grep "prepended.*subtasks\|ListChildTasks" server.log` shows injection history; absence of the log line on a task with children indicates `firstPromptSent` was already true (second session reconnect) or `type != "prompt"`
- **Race surface**: `firstPromptSent` is only ever touched inside `stdinMu.Lock()` — no separate mutex needed; verifiable by `grep -n firstPromptSent internal/server/server.go`

## Inputs

- `internal/db/tasks.go` — existing `CountChildren(parentID int64)` at line ~319 is the pattern to follow for `ListChildTasks`
- `internal/server/server.go` — `agentSession` struct (lines ~32–46), `clientReaderGoroutine` function (~line 1465) — current loop body acquires `stdinMu`, encodes, releases; injection wraps the encode step

## Expected Output

- `internal/db/tasks.go` — new exported `ListChildTasks` function
- `internal/server/server.go` — `firstPromptSent bool` field on `agentSession`; `clientReaderGoroutine` extended with subtask injection inside `stdinMu` block
