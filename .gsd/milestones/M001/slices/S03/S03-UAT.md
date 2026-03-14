# S03: Kanban v2 Backend — UAT

**Milestone:** M001
**Written:** 2026-03-13

## UAT Type

- UAT mode: artifact-driven
- Why this mode is sufficient: S03 is a pure backend slice — DB contract + HTTP API with no UI. All behavior is verifiable via `go test` and `curl`/httptest. Human-observable proof deferred to S04 (frontend) and S05 (SSE). The test suite covers every route and every DB edge case.

## Preconditions

- Go toolchain available (`go version` ≥ 1.22)
- `modernc.org/sqlite` dependency present (`go mod tidy` clean)
- No running server required — all tests use httptest + temp-file SQLite DBs
- `go test ./... -count=1` baseline established (all 57 tests pass before any changes)

## Smoke Test

```bash
go test ./... -count=1
```

Expected: all 6 packages pass, zero failures, zero build errors. Output ends with all `ok` lines.

---

## Test Cases

### 1. Full test suite passes (regression gate)

```bash
go test ./... -count=1
```

1. Run the command from the repo root.
2. **Expected:** All 6 packages report `ok`:
   - `workspace-manager/internal/auth`
   - `workspace-manager/internal/db`
   - `workspace-manager/internal/kanban`
   - `workspace-manager/internal/manager`
   - `workspace-manager/internal/projects`
   - `workspace-manager/internal/server`
3. **Expected:** No `FAIL` lines, no build errors, no panics.
4. **Expected:** The `workspace-manager` root package shows `[no test files]` — that is normal.

---

### 2. DB layer — task CRUD (contract tests)

```bash
go test ./internal/db/... -v -count=1 -run "TestCreate|TestList|TestGet|TestUpdate|TestDelete"
```

1. Run the command.
2. **Expected:** `TestCreateTask` PASS — task inserted, ID > 0, default position = 1000.
3. **Expected:** `TestListTasks` PASS — returns tasks only for the target project, ordered by position ascending.
4. **Expected:** `TestGetTask_NotFound` PASS — returns `sql.ErrNoRows` on unknown ID.
5. **Expected:** `TestGetTask_WrongProject` PASS — returns `sql.ErrNoRows` when task ID exists but belongs to a different project.
6. **Expected:** `TestUpdateTask` PASS — title/description/status/assignee_id update persists; `updated_at` changes.
7. **Expected:** `TestDeleteTask` PASS — subsequent GetTask returns `sql.ErrNoRows`.

---

### 3. DB layer — position reorder edge cases

```bash
go test ./internal/db/... -v -count=1 -run TestRepositionTask
```

1. Run the command.
2. **Expected:** All four subtests pass:
   - `BothNil` — task moves to end of board (position > all existing)
   - `PrependBeforeFirst` — task position = afterCard.position / 2 (less than first card)
   - `AppendAfterLast` — task position = beforeCard.position + 1000 (greater than last card)
   - `Middle` — task position = (beforeCard.position + afterCard.position) / 2
3. **Expected:** No subtest reports `FAIL` or panics.

---

### 4. DB layer — label duplicate detection

```bash
go test ./internal/db/... -v -count=1 -run TestCreateLabel
```

1. Run the command.
2. **Expected:** `TestCreateLabel` PASS — label created, ID > 0, name and color match.
3. **Expected:** `TestCreateLabel_Duplicate` PASS — second create with same name+project returns `db.ErrLabelExists`; `errors.Is(err, db.ErrLabelExists)` is true.
4. **Expected:** `TestCreateLabel_DifferentProject` PASS — same label name on a different project succeeds (unique constraint is per project, not global).

---

### 5. DB layer — SetTaskLabels atomicity and bulk load

```bash
go test ./internal/db/... -v -count=1 -run "TestSetTaskLabels|TestListTaskLabels"
```

1. Run the command.
2. **Expected:** `TestSetTaskLabels` PASS — after SetTaskLabels([label1, label2]), ListTaskLabels returns exactly those two labels; after SetTaskLabels([label1]), only label1 remains (label2 removed atomically).
3. **Expected:** `TestListTaskLabels_Empty` PASS — calling ListTaskLabels with nil or empty slice returns empty map without querying SQLite.

---

### 6. DB layer — FindProjectByName

```bash
go test ./internal/db/... -v -count=1 -run TestFindProjectByName
```

1. Run the command.
2. **Expected:** `TestFindProjectByName` PASS — found project matches inserted name/path; unknown name returns `sql.ErrNoRows`; `errors.Is(err, sql.ErrNoRows)` is true.

---

### 7. Server — GET /workspace/api/users

```bash
go test ./internal/server/... -v -count=1 -run TestGetUsers
```

1. Run the command.
2. **Expected:** `TestGetUsers` PASS — response is HTTP 200, body is JSON array with at least the seeded user; each element has `id`, `login`, `name` fields.

---

### 8. Server — task list with embedded labels and assignee

```bash
go test ./internal/server/... -v -count=1 -run "TestProjectTasks_Empty|TestProjectTasks_Create|TestProjectTasks_CreateWithLabel"
```

1. Run the command.
2. **Expected:** `TestProjectTasks_Empty` PASS — GET tasks for a fresh project returns HTTP 200 with `[]` (empty JSON array, not null).
3. **Expected:** `TestProjectTasks_Create` PASS — POST creates task; GET returns it with `assignee: null` and `labels: []`.
4. **Expected:** `TestProjectTasks_CreateWithLabel` PASS — POST with `label_ids: [id]`; GET response task has `labels: [{id, name, color}]` with the correct label embedded.

---

### 9. Server — task update and delete

```bash
go test ./internal/server/... -v -count=1 -run "TestProjectTasks_Update|TestProjectTasks_Delete"
```

1. Run the command.
2. **Expected:** `TestProjectTasks_Update` PASS — PUT with new title/status returns HTTP 200; GET confirms new values; `updated_at` is greater than `created_at`.
3. **Expected:** `TestProjectTasks_Delete` PASS — DELETE returns HTTP 204; subsequent GET of the task ID returns 404.

---

### 10. Server — position reorder via PATCH

```bash
go test ./internal/server/... -v -count=1 -run TestProjectTasks_Position
```

1. Run the command.
2. **Expected:** `TestProjectTasks_Position` PASS — PATCH with `{before_id: X, after_id: null}` returns HTTP 200; subsequent GET confirms the task's position changed relative to the reference card.

---

### 11. Server — label CRUD

```bash
go test ./internal/server/... -v -count=1 -run "TestProjectLabels_CRUD|TestProjectLabels_Duplicate"
```

1. Run the command.
2. **Expected:** `TestProjectLabels_CRUD` PASS — POST creates label (HTTP 201); GET lists it; DELETE removes it (HTTP 204); second GET returns empty array.
3. **Expected:** `TestProjectLabels_Duplicate` PASS — second POST with the same name returns HTTP 409 with body `"label already exists\n"`.

---

### 12. Server — project-not-found 404 on all routes

```bash
go test ./internal/server/... -v -count=1 -run "TestProjectTasks_NotFound|TestProjectLabels_NotFound"
```

1. Run the command.
2. **Expected:** `TestProjectTasks_NotFound` PASS — GET/POST tasks for unknown project name returns HTTP 404 with body `"project not found\n"`.
3. **Expected:** `TestProjectLabels_NotFound` PASS — GET/POST labels for unknown project name returns HTTP 404 with body `"project not found\n"`.

---

## Edge Cases

### ErrLabelExists is errors.Is compatible (not a raw SQLite error)

```bash
go test ./internal/db/... -v -count=1 -run TestCreateLabel_Duplicate
```

1. **Expected:** Test passes, confirming the sentinel is a plain `errors.New` value that satisfies `errors.Is`. If this test failed, HTTP 409 responses would be broken because the handler checks `errors.Is(err, db.ErrLabelExists)`.

---

### Label update: nil label_ids does not clear existing labels

The server PUT handler checks `req.LabelIDs != nil`. A JSON body without `label_ids` field sends nil — labels are preserved. A body with `label_ids: []` sends an empty slice — all labels are cleared.

```bash
go test ./internal/server/... -v -count=1 -run TestProjectTasks_Update
```

1. **Expected:** Test covers this distinction explicitly. If it fails, existing label assignments would be silently wiped on every card update.

---

### CreateTaskPosition — position is per (project_id, status), not global

```bash
go test ./internal/db/... -v -count=1 -run TestCreateTaskPosition
```

1. **Expected:** Tasks created in different status columns get independent starting positions (each column starts at 1000). Tasks in the same column get 1000, 2000, 3000... — no cross-column interference.

---

### GetTask_WrongProject — cross-project task isolation

```bash
go test ./internal/db/... -v -count=1 -run TestGetTask_WrongProject
```

1. **Expected:** Fetching a valid task ID under the wrong project returns `sql.ErrNoRows`. This ensures no task can be accessed cross-project via a crafted URL.

---

## Failure Signals

- Any `FAIL` line in `go test ./...` output — a regression exists; check which package failed
- Build error mentioning missing import — likely `strconv` in server_test.go or a missing db method
- `TestRepositionTask` subtest failure — position midpoint math broken; check the switch case
- `TestCreateLabel_Duplicate` failure — ErrLabelExists sentinel not firing; check INSERT OR IGNORE + RowsAffected logic
- HTTP 500 where 404 expected — `errors.Is(err, sql.ErrNoRows)` check missing or error is wrapped
- HTTP 200 where 409 expected — `errors.Is(err, db.ErrLabelExists)` check not reached

---

## Requirements Proved By This UAT

- **R002** (Per-Project Kanban Board) — project-scoped task CRUD, list isolation, full field set all tested
- **R007** (Drag Reorder Within Columns) — all four RepositionTask edge cases tested; PATCH /position route returns correct HTTP responses
- **R008** (Card Labels / Tags) — label CRUD, duplicate 409, task_labels SET atomicity, N+1-free bulk load all tested

---

## Not Proven By This UAT

- Frontend rendering of task data (R002 full UX, R006 card modal) — requires S04
- Assignee picker UX and label color rendering — requires S04
- Drag-and-drop browser interaction calling PATCH /position — requires S04
- Real-time propagation of mutations to other tabs — requires S05
- `POST .../send` with a real tmux session (skipped in CI — requires tmux) — integration test is marked skip
- Service restart persistence (data survives restart) — operational verification; run against a real deployed instance

---

## Notes for Tester

- The two tmux-dependent server tests (`TestHandleTaskSend`, `TestSendToSession`) are **skipped** when tmux is not in PATH — this is expected and not a failure. They will run in the homelab environment.
- All tests create isolated temp-file SQLite DBs per test function — no shared state between tests.
- `go test ./... -count=1` is the canonical verification command. `-count=1` disables the test cache and forces a fresh run.
- If `go test` fails to build, run `go build ./...` first to isolate compilation errors from test logic failures.
