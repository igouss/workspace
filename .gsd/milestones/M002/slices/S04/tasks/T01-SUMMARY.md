---
id: T01
parent: S04
milestone: M002
provides:
  - GET /workspace/api/projects/{name}/gsd/files — recursive .gsd/ file tree as relative-path JSON
  - GET /workspace/api/projects/{name}/gsd/file?path=... — file content with path-traversal guard
  - GET /workspace/api/projects/{name}/gsd/structure — parsed milestone/slice hierarchy with done booleans
key_files:
  - internal/server/server.go
  - internal/server/server_test.go
key_decisions:
  - Path security: `filepath.Clean(join) + gsdRoot + string(os.PathSeparator)` prefix check; trailing separator prevents prefix-collision attacks (`.gsd_evil`)
  - Empty .gsd/ or missing milestones dir returns 200 with empty collection, not 500
  - `os` and `path/filepath` added to imports; `regexp` was already imported
patterns_established:
  - `readDirTree(root, rel, projPath)` recursive helper strips proj.Path prefix for relative node paths
  - Same FindProjectByName + sql.ErrNoRows + log.Printf pattern as all other project-scoped handlers
  - Structure regex pair: `(?m)^# (.+)$` for title, `(?m)^- \[(x| )\] \*\*(S\d+): (.+?)\*\*` for slices
  - newTestServerWithDBAndPath test helper: returns server, DB, and temp repoPath for FS-level seeding
observability_surfaces:
  - log.Printf on FindProjectByName errors (all three handlers)
  - log.Printf on os.ReadFile errors before 404 (handleGSDFile)
  - log.Printf on os.ReadDir milestones errors (handleGSDStructure)
  - curl /gsd/files and /gsd/structure inspectable without auth
duration: 25m
verification_result: passed
completed_at: 2026-03-14
blocker_discovered: false
---

# T01: Backend GSD API — three handlers and contract tests

**Three read-only GSD endpoints implemented and contract-tested; all 5 new tests pass with -race, full suite green.**

## What Happened

Implemented `handleGSDFiles`, `handleGSDFile`, and `handleGSDStructure` in `internal/server/server.go` following the exact `FindProjectByName` + JSON-encode pattern of every other project-scoped handler. Added `os` and `path/filepath` imports (both needed by the new handlers; `regexp` was already present).

`handleGSDFiles` uses a recursive `readDirTree` helper that strips the `proj.Path + "/"` prefix from all node paths, producing relative paths suitable for use as `?path=` arguments in subsequent file requests. Missing `.gsd/` returns `{"tree":[]}`.

`handleGSDFile` validates the `path` query param then resolves `filepath.Clean(filepath.Join(proj.Path, requestedPath))` and checks `strings.HasPrefix(cleanedPath, gsdRoot+string(os.PathSeparator))`. Trailing separator is critical — prevents prefix-collision attacks like `.gsd_evil/`.

`handleGSDStructure` walks `milestones/M*/` entries (filtered by `^M\d+$`), finds `*-ROADMAP.md` files, and applies two compiled regexes for the H1 title and `[x]/[ ]` slice entries. Missing milestones dir returns `{"milestones":[]}`.

Added `newTestServerWithDBAndPath` test helper to `server_test.go` — like `newTestServerWithDB` but also returns the temp `repoPath` so tests can seed `.gsd/` content directly on the filesystem.

## Verification

```
go test ./internal/server/... -count=1 -race -run TestProjectGSD
```
```
--- PASS: TestProjectGSD_Files (0.03s)
--- PASS: TestProjectGSD_File (0.03s)
--- PASS: TestProjectGSD_FileTraversal (0.03s)
--- PASS: TestProjectGSD_FileMissingGSD (0.03s)
--- PASS: TestProjectGSD_Structure (0.03s)
PASS ok workspace-manager/internal/server 1.167s
```

```
go test ./... -count=1 -race
```
All packages pass, no data races.

```
go build ./...
```
Exits 0.

## Diagnostics

- `curl http://localhost:PORT/workspace/api/projects/NAME/gsd/files` — returns `{"tree":[...]}` or `{"tree":[]}`
- `curl "http://localhost:PORT/workspace/api/projects/NAME/gsd/file?path=.gsd/STATE.md"` — returns `{"path":"...","content":"..."}`
- `curl http://localhost:PORT/workspace/api/projects/NAME/gsd/structure` — returns `{"milestones":[...]}`
- Failure path: missing `path` param → 400 `path required`; traversal `?path=.gsd/../../etc/passwd` → 400 `path outside .gsd`; unknown project → 404

## Deviations

None. The `fmt` import was already in server.go so no net-new import churn beyond `os` and `path/filepath`.

## Known Issues

None.

## Files Created/Modified

- `internal/server/server.go` — added `os`, `path/filepath` imports; three route registrations in `New()`; `treeNode`, `gsdSlice`, `gsdMilestone` types; `readDirTree` helper; `handleGSDFiles`, `handleGSDFile`, `handleGSDStructure` handlers; two compiled package-level regexes
- `internal/server/server_test.go` — added `newTestServerWithDBAndPath` helper; five `TestProjectGSD_*` contract tests
