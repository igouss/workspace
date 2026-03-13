---
estimated_steps: 5
estimated_files: 6
---

# T01: Discovery package, DB projects layer, and manager slug helpers

**Slice:** S02 — Project System
**Milestone:** M001

## Description

Build and test three standalone components before any server wiring: the `internal/projects` discovery package, the `internal/db/projects.go` CRUD layer, and the manager slug helpers. None of these touch the HTTP server or real tmux — all fully testable in isolation. This task also records D014 in DECISIONS.md.

## Steps

1. **DECISIONS.md** — append D014 (supersedes D004): tmux session naming uses `{slug}_{session_name}`; `slug(s)` = lowercase + `[^a-z0-9]+` → `_`; colon is invalid in tmux 3.5a session names.

2. **`internal/projects/discovery.go`** — define `Project{Name, Path string}` type; implement `Discover(root string) ([]Project, error)` using `os.ReadDir(root)`, skipping non-dir entries, checking `os.Stat(filepath.Join(entry, ".git"))` for each dir, and appending `Project{Name: entry.Name(), Path: fullPath}` for matches; log `"projects: discovered N git repos in <root>"`.

3. **`internal/projects/discovery_test.go`** — use `t.TempDir()` root; create subdirs with and without `.git`; assert Discover returns exactly the `.git` dirs in alphabetical order; assert non-dirs and non-`.git` dirs are excluded; test empty root returns empty slice without error.

4. **`internal/db/projects.go`** — define `Project{ID int64, Name, Path string, CreatedAt int64}`; implement `FindOrCreate(name, path string) (Project, error)` using INSERT OR IGNORE + SELECT pattern (same as users.go); implement `List() ([]Project, error)` returning all rows ordered by `id`.

5. **`internal/db/projects_test.go`** — use `openTestDB(t)` helper (copy pattern from db_test.go, t.TempDir() real file); test `FindOrCreate` idempotency (second call with same name returns same ID); test `List` returns all inserted projects; test `FindOrCreate` for two distinct names produces distinct IDs.

6. **`internal/manager/manager.go`** — add package-level `slug(s string) string` function: `strings.ToLower` + `regexp.MustCompile("[^a-z0-9]+").ReplaceAllString(…, "_")`; add `ListForProject(projectName string) ([]Session, error)` that calls `m.List()` then filters and strips `slug(projectName)+"_"` prefix; add `CreateForProject(projectName, sessionName, cwd string) (Session, error)` that calls `m.Create(slug(projectName)+"_"+sessionName, cwd)` and returns a Session with `.Name = sessionName`; add `DeleteForProject(projectName, sessionName string) error` that calls `m.Delete(slug(projectName)+"_"+sessionName)`.
   - Add a `slug_test.go` alongside or table-driven test in a `manager_test` file asserting: `"os.old"→"os_old"`, `"ai-code-review"→"ai_code_review"`, `"MyProject"→"myproject"`, `"workspace"→"workspace"`.

## Must-Haves

- [ ] `Discover()` returns only dirs with `.git`; ignores files and non-git dirs
- [ ] `Discover()` returns results in `os.ReadDir` (alphabetical) order
- [ ] `db.Project` type matches schema columns: `id`, `name`, `path`, `created_at`
- [ ] `FindOrCreate` is idempotent — second call returns same row, not duplicate
- [ ] `slug()` lowercases and replaces any non-alphanumeric run with `_`
- [ ] `ListForProject` strips the `{slug}_` prefix from returned session names
- [ ] `CreateForProject` creates tmux session named `{slug}_{sessionName}`
- [ ] D014 recorded in DECISIONS.md
- [ ] All new tests pass; existing tests unaffected

## Verification

- `go test ./internal/projects/...` — all discovery tests pass
- `go test ./internal/db/...` — all db tests pass (including pre-existing S01 tests)
- `go build ./...` — exits 0 (manager changes don't break the build)

## Observability Impact

- Signals added: `"projects: discovered N git repos in <root>"` log line in `Discover()` — a future agent can grep this to verify discovery is running and confirm the count

## Inputs

- `internal/db/db_test.go` — `openTestDB(t)` helper pattern to copy (t.TempDir() real-file DB)
- `internal/db/users.go` — INSERT OR IGNORE + SELECT pattern to follow for `FindOrCreate`
- `internal/manager/manager.go` — `List()`/`Create()`/`Delete()` methods to wrap in project-scoped helpers
- `internal/db/schema.go` — `projects` table already exists (id, name, path, created_at); no schema changes needed
- S02-RESEARCH.md — D014 text, slug function spec, tmux colon pitfall confirmation

## Expected Output

- `internal/projects/discovery.go` — `Project` type + `Discover()` implementation
- `internal/projects/discovery_test.go` — 3+ tests covering happy path, exclusions, empty root
- `internal/db/projects.go` — `Project` type + `FindOrCreate` + `List`
- `internal/db/projects_test.go` — idempotency test + list test
- `internal/manager/manager.go` — `slug()` + `ListForProject()` + `CreateForProject()` + `DeleteForProject()` added; slug tests added
- `.gsd/DECISIONS.md` — D014 appended
