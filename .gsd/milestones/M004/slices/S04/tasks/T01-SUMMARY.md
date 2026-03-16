---
id: T01
parent: S04
milestone: M004
provides:
  - ListChildTasks DB function for querying subtask rows
  - firstPromptSent bool field on agentSession for one-shot injection gate
  - clientReaderGoroutine subtask injection logic inside stdinMu
key_files:
  - internal/db/tasks.go
  - internal/server/server.go
key_decisions:
  - Used db.db.Query (not QueryContext) to stay consistent with BulkCountChildren — context import not present in tasks.go
  - DB errors from ListChildTasks are logged and swallowed; prompt is never blocked
patterns_established:
  - Race-safe one-shot session state: bool field on agentSession, read+write only inside stdinMu.Lock()
observability_surfaces:
  - server stdout: "agentSession %d: prepended %d subtasks to first prompt"
  - server stdout: "agentSession %d: ListChildTasks: %v — continuing without subtask injection" on DB error
duration: ~10m
verification_result: passed
completed_at: 2026-03-16
blocker_discovered: false
---

# T01: Add subtask instructions injection to first agent prompt

**Added `ListChildTasks` to DB and wired one-shot subtask markdown injection into `clientReaderGoroutine` inside `stdinMu`.**

## What Happened

1. Added `ListChildTasks(parentID int64) ([]Task, error)` to `internal/db/tasks.go` using `db.db.Query` (consistent with `BulkCountChildren`; `context` not imported in that file). Returns `nil, nil` when no rows — not an error.

2. Added `firstPromptSent bool` field to `agentSession` struct immediately after `pendingUITimer`, with a comment documenting the race contract.

3. Extended `clientReaderGoroutine`: inside `stdinMu.Lock()`, before encoding to stdin, checks `type=="prompt" && !sess.firstPromptSent`. If true: sets flag, fetches children, builds `## Subtasks\n\n- title\n...\n\n` prefix, prepends to `cmd["message"]`. DB errors are logged and prompt continues unmodified.

## Verification

- `go build ./...` — clean, no errors
- `go test ./...` — all 6 packages pass (db: 1.234s, server: 1.006s, others cached), zero failures
- Code review: `grep -n "firstPromptSent\|stdinMu" server.go` confirms both read (line 1475) and write (line 1476) appear between `stdinMu.Lock()` (1473) and `stdinMu.Unlock()` (1497)

## Diagnostics

- **Injection fired**: `grep "prepended.*subtasks" server.log`
- **Injection error**: `grep "ListChildTasks" server.log`
- **Absence**: if no log line on first prompt of a task with children, check `firstPromptSent` wasn't set by a prior session (sessions are per-process start; `agentSessions` map keyed by taskID)

## Deviations

- Used `db.db.Query` instead of `db.db.QueryContext` as stated in step 1 — `context` is not imported in `tasks.go` and the rest of the file uses `Query`. Functionally equivalent for this use case.

## Known Issues

None.

## Files Created/Modified

- `internal/db/tasks.go` — added `ListChildTasks(parentID int64) ([]Task, error)` before `CountChildren`
- `internal/server/server.go` — added `firstPromptSent bool` to `agentSession`; extended `clientReaderGoroutine` with subtask injection block
