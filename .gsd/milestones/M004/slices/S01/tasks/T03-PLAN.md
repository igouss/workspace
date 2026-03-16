---
estimated_steps: 5
estimated_files: 2
---

# T03: Comments REST endpoints + route wiring + regression

**Slice:** S01 — WebSocket Proxy + Comments + Workflow Backend
**Milestone:** M004

## Description

Wire `GET` and `POST` `/comments` REST endpoints into the server. These close the S01 boundary contract: S02 (Chat Panel) loads history via `GET /comments` and user-authored notes via `POST /comments`. Also serves as the regression gate — run all 16 Playwright E2E tests to confirm nothing broke in T01/T02.

## Steps

1. **Implement handleProjectTaskCommentsList** — `GET /workspace/api/projects/{name}/tasks/{id}/comments`:
   - Parse `{name}` and `{id}`; resolve project via `db.FindProjectByName` (404 on not found); verify task belongs to project via `db.GetTask` (404 on not found)
   - Call `db.ListComments(taskID)`
   - Return `200` + JSON array (empty array `[]` if none — never `null`); set `Content-Type: application/json`

2. **Implement handleProjectTaskCommentsCreate** — `POST /workspace/api/projects/{name}/tasks/{id}/comments`:
   - Parse path values; resolve project + task (404 on not found)
   - Decode request body: `{"body": "...", "comment_type": "user"}` — `comment_type` defaults to `"user"` if empty/omitted
   - Extract author from `Tailscale-User-Login` header (same pattern as task handlers — `r.Header.Get("Tailscale-User-Login")`, fallback `"dev@local"`)
   - Validate: `body` must be non-empty (return 400 if blank)
   - Call `db.CreateComment(taskID, author, "user", body, commentType)`
   - Return `201` + JSON of created comment

3. **Register routes in server.New()**:
   ```go
   s.mux.HandleFunc("GET /workspace/api/projects/{name}/tasks/{id}/comments", s.handleProjectTaskCommentsList)
   s.mux.HandleFunc("POST /workspace/api/projects/{name}/tasks/{id}/comments", s.handleProjectTaskCommentsCreate)
   ```

4. **Write tests** in `server_test.go` — `TestProjectTaskComments`:
   - `TestProjectTaskComments_ListEmpty` — GET on task with no comments returns `[]` (not null)
   - `TestProjectTaskComments_CreateAndList` — POST a comment, GET returns it with correct fields (body, comment_type, author)
   - `TestProjectTaskComments_Create400` — POST with empty body returns 400
   - `TestProjectTaskComments_TaskNotFound` — GET/POST on non-existent task returns 404
   - Use `newTestServer(t)` + project/task setup from existing test patterns

5. **Run E2E regression** — confirm all 16 Playwright tests pass unchanged:
   ```bash
   cd /home/elendal/IdeaProjects/workspace/.gsd/worktrees/M004
   go build ./...
   # Start server in background on :7690
   go run . &
   SERVER_PID=$!
   npm --prefix web run e2e
   kill $SERVER_PID
   ```
   (The Playwright config uses `webServer` to start/reuse the server, so `npm --prefix web run e2e` handles this automatically if the server isn't already running.)

## Must-Haves

- [ ] `GET /comments` returns `Content-Type: application/json` + JSON array (never null)
- [ ] `POST /comments` creates comment, returns 201 with created comment body
- [ ] `POST /comments` with empty body returns 400
- [ ] Author extracted from `Tailscale-User-Login` header with `dev@local` fallback
- [ ] Both routes return 404 when project or task not found
- [ ] `TestProjectTaskComments` tests pass
- [ ] All 16 Playwright E2E tests remain green

## Verification

```bash
cd /home/elendal/IdeaProjects/workspace/.gsd/worktrees/M004
go test ./internal/server/... -run TestProjectTaskComments -v
go test ./...
npm --prefix web run e2e
```

All three commands exit 0.

## Inputs

- `internal/db/comments.go` (from T01) — `db.CreateComment`, `db.ListComments`
- `internal/server/server.go` (from T02) — existing handler patterns for project/task resolution, Tailscale header extraction, JSON response helpers
- `internal/server/server_test.go` — `newTestServer` + existing test setup patterns

## Expected Output

- `internal/server/server.go` — two new route handlers + registrations in `New()`
- `internal/server/server_test.go` — `TestProjectTaskComments` with 4 sub-tests all passing
- Confirmation: `npm --prefix web run e2e` exits 0, 16/16 tests green
