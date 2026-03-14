---
estimated_steps: 6
estimated_files: 2
---

# T01: Backend GSD API — three handlers and contract tests

**Slice:** S04 — GSD Doc Viewer + Navigation Panel
**Milestone:** M002

## Description

Implement three read-only GET endpoints that serve the `.gsd/` file system for a project. These form the S04→S05 boundary contract. The handlers follow the exact same `r.PathValue("name")` + `FindProjectByName` + JSON-encode pattern established in every other project-scoped handler. No DB changes — only the `proj.Path` field is needed, which `FindProjectByName` already returns.

Path security is the only non-trivial concern: the cleaned requested path must be strictly under `gsdRoot + "/"` (trailing slash prevents prefix-collision attacks like `.gsd_evil`). The structure parser uses two regexes — one for the milestone title, one for slice entries — and only reads `*-ROADMAP.md` files inside `<gsdRoot>/milestones/M*/` directories.

## Steps

1. Register three routes in `New()` after the existing label routes:
   ```go
   s.mux.HandleFunc("GET /workspace/api/projects/{name}/gsd/files", s.handleGSDFiles)
   s.mux.HandleFunc("GET /workspace/api/projects/{name}/gsd/file", s.handleGSDFile)
   s.mux.HandleFunc("GET /workspace/api/projects/{name}/gsd/structure", s.handleGSDStructure)
   ```

2. Implement `handleGSDFiles`: resolve `gsdRoot = filepath.Clean(proj.Path + "/.gsd")`, call a recursive helper `readDirTree(root, rel string) []treeNode` using `os.ReadDir`; if `os.IsNotExist(err)`, return `{"tree":[]}` with 200. Each node: `{"name", "path", "type", "children"}` where `path` is relative to project root (strip `proj.Path + "/"` prefix).

3. Implement `handleGSDFile`: read `path` query param; if empty → 400. Resolve `cleanedPath = filepath.Clean(filepath.Join(proj.Path, requestedPath))`; if `!strings.HasPrefix(cleanedPath, gsdRoot+string(os.PathSeparator))` → 400 "path outside .gsd". Read file bytes with `os.ReadFile`; return `{"path": requestedPath, "content": string(bytes)}`.

4. Implement `handleGSDStructure`: walk `gsdRoot/milestones/` with `os.ReadDir`; for each `M\d+` dir, `os.ReadDir` the dir and find any `*-ROADMAP.md` file. Read it, extract title with `regexp.MustCompile(`(?m)^# (.+)$`)`, extract slices with `regexp.MustCompile(`(?m)^- \[(x| )\] \*\*(S\d+): (.+?)\*\*`)`. Build struct, encode JSON. If milestones dir missing → `{"milestones":[]}`.

5. Write `TestProjectGSD_Files`, `TestProjectGSD_File`, `TestProjectGSD_FileTraversal`, `TestProjectGSD_FileMissingGSD`, `TestProjectGSD_Structure` in `server_test.go`. Use `newTestServerWithDB`; after creating the test server, write real `.gsd/` content into the temp project path using `database.FindOrCreateProject("myproj", repoPath)` and `os.MkdirAll` + `os.WriteFile`. Each test asserts HTTP status, JSON shape, and key field values.

6. Run `go test ./internal/server/... -count=1 -race -run TestProjectGSD` and `go test ./... -count=1 -race` to confirm all pass.

## Must-Haves

- [ ] All three routes registered in `New()`
- [ ] `handleGSDFiles`: recursive tree, relative paths, empty-gsd returns `{"tree":[]}`
- [ ] `handleGSDFile`: path traversal via `../` returns 400; missing file returns 404
- [ ] `handleGSDStructure`: parses `[x]` as `"done":true`, `[ ]` as `"done":false`; empty milestones dir returns `{"milestones":[]}`
- [ ] Five contract tests in `server_test.go`, all passing with `-race`
- [ ] `go test ./... -count=1 -race` fully green after changes

## Verification

- `go test ./internal/server/... -count=1 -race -run TestProjectGSD` — 5 tests pass
- `go test ./... -count=1 -race` — 0 failures, 0 races

## Observability Impact

- Signals added: `log.Printf` on `FindProjectByName` errors (same pattern as other handlers); `os.ReadFile` errors logged before 404
- How a future agent inspects this: `curl http://localhost:PORT/workspace/api/projects/NAME/gsd/files`, `curl http://localhost:PORT/workspace/api/projects/NAME/gsd/structure`
- Failure state exposed: 404 if project not in DB, 400 on path traversal, 500 only on unrecoverable fs errors

## Inputs

- `internal/server/server.go` — existing handler registration pattern and `FindProjectByName` call shape
- `internal/server/server_test.go` — `newTestServerWithDB` helper, existing contract test structure
- `internal/db/projects.go` — `FindProjectByName` returns `Project{Path: string}`

## Expected Output

- `internal/server/server.go` — three new handler methods + three route registrations
- `internal/server/server_test.go` — five new `TestProjectGSD_*` tests
