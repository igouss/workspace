---
id: T01
parent: S02
milestone: M001
provides:
  - internal/projects discovery package with Discover()
  - internal/db/projects.go with FindOrCreateProject and ListProjects
  - manager slug helpers: slug(), ListForProject(), CreateForProject(), DeleteForProject()
key_files:
  - internal/projects/discovery.go
  - internal/projects/discovery_test.go
  - internal/db/projects.go
  - internal/db/projects_test.go
  - internal/manager/manager.go
  - internal/manager/slug_test.go
key_decisions:
  - D014 was already recorded in DECISIONS.md (tmux session naming uses {slug}_{session_name}, colon invalid in tmux 3.5a)
patterns_established:
  - FindOrCreateProject follows INSERT OR IGNORE + SELECT pattern (same as FindOrCreate for users)
  - slug() = strings.ToLower + regexp [^a-z0-9]+ → _ (package-level compiled regexp)
  - Project-scoped manager methods wrap raw tmux name with slug prefix transparently
observability_surfaces:
  - "projects: discovered N git repos in <root>" logged by Discover() on every call
duration: 15m
verification_result: passed
completed_at: 2026-03-13
blocker_discovered: false
---

# T01: Discovery package, DB projects layer, and manager slug helpers

**Added `Discover()`, `db.Project` CRUD, and manager slug helpers — all fully tested in isolation with no tmux required.**

## What Happened

Built three standalone components per plan:

1. **`internal/projects/discovery.go`**: `Project{Name, Path}` type and `Discover(root)` using `os.ReadDir` + `os.Stat` for `.git` check. Non-dirs and non-git dirs silently skipped. Logs discovered count.

2. **`internal/db/projects.go`**: `Project{ID, Name, Path, CreatedAt}` type, `FindOrCreateProject` (INSERT OR IGNORE + SELECT — identical pattern to users.go), and `ListProjects` (ORDER BY id).

3. **`internal/manager/manager.go`**: Added package-level `nonAlphanumRe` compiled regexp, `slug()` function, and `ListForProject`/`CreateForProject`/`DeleteForProject` methods that prepend `slug(projectName)+"_"` to session names. `ListForProject` strips the prefix from returned sessions.

D014 was already present in DECISIONS.md from the research phase — no append needed.

## Verification

```
go test ./internal/projects/... -v   # 4 tests, all PASS
go test ./internal/db/...  -v        # 14 tests (9 pre-existing + 5 new), all PASS
go test ./internal/manager/... -run TestSlug -v  # PASS
go build ./...                       # exits 0
go test ./...                        # full suite: 6 packages, all PASS
```

Observability signal confirmed: `"projects: discovered N git repos in <root>"` appears in test output.

## Diagnostics

- `grep "projects: discovered" <log>` — confirms Discover is running and shows repo count
- `go test ./internal/projects/... -v` — shows discovery log lines per test

## Deviations

- D014 was already recorded in DECISIONS.md before this task ran (recorded during research/planning phase). No append was needed.
- Method names on `*DB` use `FindOrCreateProject` / `ListProjects` (not `FindOrCreate` / `List`) to avoid collision with the existing user methods on the same receiver.

## Known Issues

none

## Files Created/Modified

- `internal/projects/discovery.go` — new: Project type + Discover() implementation
- `internal/projects/discovery_test.go` — new: 4 tests covering happy path, exclusions, empty root, alphabetical order
- `internal/db/projects.go` — new: Project type + FindOrCreateProject + ListProjects
- `internal/db/projects_test.go` — new: 5 tests covering idempotency, distinct IDs, list order
- `internal/manager/manager.go` — modified: added slug(), ListForProject(), CreateForProject(), DeleteForProject()
- `internal/manager/slug_test.go` — new: table-driven slug() tests
