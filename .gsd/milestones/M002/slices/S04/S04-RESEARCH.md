# M002/S04 — GSD Doc Viewer + Navigation Panel — Research

**Date:** 2026-03-14

## Summary

S04 is a low-risk, independent slice with no upstream dependencies. It adds three backend endpoints that serve the `.gsd/` file tree, file content, and a parsed milestone/slice hierarchy — then wires these into a new GSD sidebar panel in the frontend. The existing codebase has everything needed: `db.Project.Path` is already stored and retrievable, `renderMarkdown()` handles the 6 markdown patterns the docs use, and the server handler pattern is fully established. The main work is mechanical: write three handlers, add the sidebar UI, and connect the state.

The backend is straightforward. The only real design question is the path traversal check — `filepath.Clean` + `strings.HasPrefix` is the correct idiom, and the implementation note in the roadmap is precise. The structure parser is a regex walk over `*-ROADMAP.md` files — no full markdown parser needed, just two regexes (one for the `# Title` line, one for `- [x]` / `- [ ]` slice entries).

The frontend involves adding a GSD panel to the sidebar. The cleanest implementation is a two-tab sidebar switch ("Board" | "GSD") that swaps the project list + session panel for the GSD file tree + structure. File content renders in a `#gsd-viewer` section in `#main` that replaces `#kanban-area` when active. Both reuse existing CSS patterns and `renderMarkdown()` — no new rendering infrastructure needed.

## Recommendation

Two tasks, same structure as S01 and S02:
- **T01**: Backend — three handlers in `server.go`, path-safety, structure parser, contract tests in `server_test.go`
- **T02**: Frontend — sidebar tab system, GSD file tree, structure panel, `#gsd-viewer` in main area, three new state fields

Total estimated time: ~1h. Risk is genuinely low — no new dependencies, no async complexity, no DB changes.

## Don't Hand-Roll

| Problem | Existing Solution | Why Use It |
|---------|------------------|------------|
| Recursive directory walk | `os.ReadDir` + recursion | Already used in `projects.Discover`; no `filepath.Walk` complexity needed |
| Path traversal protection | `filepath.Clean` + `strings.HasPrefix` | Standard Go idiom; used exactly this way in the implementation notes |
| Markdown rendering | `renderMarkdown()` in `web/index.html` | Already handles headers/bold/italic/code/lists; re-use directly for `.gsd/` file content |
| Project path lookup | `db.FindProjectByName(name)` → `p.Path` | Already returns the full disk path; same call used in all project-scoped handlers |
| Server handler pattern | `r.PathValue("name")` + `FindProjectByName` + `switch r.Method` | Established in every kanban v2 handler; follow exactly |
| Test server setup | `newTestServer(t)` in `server_test.go` | Creates temp DB + fake git repos; extend to also populate `.gsd/` content in the test repos |

## Existing Code and Patterns

- `internal/server/server.go:40-75` — `Server.New()` mux registration; add three `HandleFunc` calls here following the same `GET /workspace/api/projects/{name}/gsd/...` format
- `internal/server/server.go:188-218` — `handleProjects` — pattern for `FindProjectByName` call + `proj.Path` usage; the GSD handlers follow this exactly
- `internal/server/server.go:493-515` — `buildTaskJSON` / `taskJSON` — wire format pattern (struct → JSON encode); GSD responses use anonymous structs per the established pattern
- `internal/db/projects.go:59-69` — `FindProjectByName` — returns `Project{Path: ...}`; this is the only DB call needed in all three GSD handlers
- `internal/projects/discovery.go:20-40` — `os.ReadDir` usage pattern; replicate for the file tree walker
- `web/index.html:1279-1300` — `renderMarkdown(md)` — the existing micro-renderer; import nothing, call directly for `.gsd/` file content
- `web/index.html:618-631` — global `state` object; add `gsdFiles: []`, `gsdActiveFile: null`, `gsdStructure: null` following same pattern
- `web/index.html:651-707` — `loadProjects()` + `renderProjectList()` — pattern to follow for `loadGSDFiles()` + `renderGSDTree()`
- `internal/server/server_test.go:24-50` — `newTestServer(t)` — creates `projectsRoot` with `alpha` and `beta` dirs; GSD tests need to also create `.gsd/` content inside those dirs and call `FindOrCreateProject` to register them in the DB
- `internal/server/server_test.go` (lines 1000+) — `TestProjectTasks_Archive`, `TestProjectTasks_ParentChild` — pattern for project-scoped API contract tests; structure exactly the same for GSD tests

## Constraints

- **Path security is non-negotiable**: `gsdRoot := filepath.Clean(proj.Path + "/.gsd")` then `filepath.Clean(filepath.Join(proj.Path, requestedPath))` must `strings.HasPrefix` with `gsdRoot + "/"` (include trailing slash to prevent prefix collision attacks like `/.gsd_evil`)
- **`/gsd/file` uses query param**: `r.URL.Query().Get("path")` — not a path segment — because paths contain slashes that conflict with Go 1.22 route parsing
- **Empty `.gsd/` returns empty tree**: `os.ReadDir` on a missing dir returns an error; handler must check for `os.IsNotExist(err)` and return `{"tree": []}` with 200, not 500
- **Structure parser reads only `*-ROADMAP.md`**: Walk `<gsdRoot>/milestones/` looking for dirs matching `M\d+`; within each, read the single `*-ROADMAP.md` file if present; ignore everything else for structure
- **Project must exist in DB**: Like all project-scoped handlers, return 404 via `errors.Is(err, sql.ErrNoRows)` if project not found; the project is registered when GET /projects is called
- **CORS headers already set** in `ServeHTTP` via the global middleware — no per-handler header work needed
- **Go 1.22 method+pattern routing**: Register as `GET /workspace/api/projects/{name}/gsd/files`, `GET /workspace/api/projects/{name}/gsd/file`, `GET /workspace/api/projects/{name}/gsd/structure` — all GET-only
- **`modernc.org/sqlite` DSN**: No DB changes in this slice; no migration needed

## Common Pitfalls

- **Path traversal via `..`**: `filepath.Clean` alone is not enough — must compare the cleaned full path against `gsdRoot + string(os.PathSeparator)` or use `strings.HasPrefix(cleanedPath, gsdRoot+"/")`. Without the trailing separator, `.gsd_evil` would be a false positive prefix match.
- **Double-registering the route**: `s.mux.HandleFunc("GET /workspace/api/projects/{name}/gsd/file", ...)` and `"GET /workspace/api/projects/{name}/gsd/files"` are distinct — do not collapse. Register all three separately in `New()`.
- **Test DB missing project row**: `newTestServer` creates repos on disk but doesn't pre-populate the DB. GSD tests must call `GET /workspace/api/projects?active=alpha` first (which triggers `FindOrCreateProject` for all repos), or call `db.FindOrCreateProject("alpha", path)` directly on the test DB. The cleanest approach: expose the `db` field from `newTestServer` (or add a helper) to pre-register the test project.
- **Sidebar layout overflow**: The current sidebar uses `flex-direction: column` with `#project-list` as `flex: 1`. Adding a GSD panel requires proper flex sizing — do NOT give the GSD panel `flex: 1` without first constraining the other panels, or the sidebar will overflow vertically.
- **SSE reconnect during GSD navigation**: `connectSSE` is called per project switch. GSD file viewing does not trigger project switches — don't accidentally reconnect SSE when loading files.
- **File tree path format**: The boundary map specifies paths as `.gsd/milestones/M002/M002-ROADMAP.md` (relative to project root, starting with `.gsd/`). The tree walker must strip `proj.Path + "/"` prefix from absolute paths to produce the relative form.
- **Structure regex edge case**: Roadmap files contain `- [x]` and `- [ ]` slice lines. The regex must not match inline code that happens to contain `[x]`. Anchor to `^` (start of line) in multiline mode: `(?m)^- \[(x| )\] \*\*(S\d+): (.+?)\*\*`.

## Open Risks

- **Project path stale in DB**: The DB stores `path` at `FindOrCreateProject` time. If the project was moved on disk since first registration, the GSD handler serves from the old path. This is an existing limitation of the architecture (D003, D005) — acceptable for S04; just document it. The workaround is re-opening `/workspace?project=name` which triggers `FindOrCreateProject` with the current path.
- **Large `.gsd/` trees**: Projects with deep nesting could return large JSON trees. In practice, `.gsd/` structures are shallow (milestones/slices/tasks) — not a real concern. No pagination needed.
- **Sidebar real estate on narrow screens**: The sidebar is fixed at 280px. With project list + sessions + GSD tab, space is tight. The two-tab switch resolves this — only one section visible at a time.
- **`renderMarkdown()` fidelity**: The existing micro-renderer handles basic patterns. `.gsd/` docs use tables (DECISIONS.md has a full table). The current renderer does NOT handle markdown tables. The file viewer will display table source literally. Acceptable for S04 — the roadmap doesn't mention table rendering, and the micro-renderer note (D009) says "richer markdown" is deferred.

## Wire Formats (S04 → S05 boundary)

```json
// GET /workspace/api/projects/{name}/gsd/files
{
  "tree": [
    {"name": "DECISIONS.md", "path": ".gsd/DECISIONS.md", "type": "file"},
    {"name": "milestones", "path": ".gsd/milestones", "type": "dir", "children": [
      {"name": "M002", "path": ".gsd/milestones/M002", "type": "dir", "children": [
        {"name": "M002-ROADMAP.md", "path": ".gsd/milestones/M002/M002-ROADMAP.md", "type": "file"}
      ]}
    ]}
  ]
}

// GET /workspace/api/projects/{name}/gsd/file?path=.gsd/milestones/M002/M002-ROADMAP.md
{
  "path": ".gsd/milestones/M002/M002-ROADMAP.md",
  "content": "# M002: Enhanced Workspace..."
}

// GET /workspace/api/projects/{name}/gsd/structure
{
  "milestones": [
    {
      "id": "M002",
      "title": "M002: Enhanced Workspace — Task Hierarchy, Terminal UX, and GSD Integration",
      "slices": [
        {"id": "S01", "title": "Task Data Model Evolution", "done": true},
        {"id": "S02", "title": "Quake Terminal + Mode System", "done": true},
        {"id": "S04", "title": "GSD Doc Viewer + Navigation Panel", "done": false}
      ]
    }
  ]
}
```

## Frontend State Additions

```js
const state = {
  // ... existing fields ...
  gsdFiles: [],        // file tree nodes (array of tree node objects)
  gsdActiveFile: null, // path string of currently rendered file, null if none
  gsdStructure: null,  // parsed structure response or null
};
```

## Skills Discovered

| Technology | Skill | Status |
|------------|-------|--------|
| Go HTTP handlers | none needed | none found — pure stdlib |
| Vanilla JS frontend | none needed | none found — no framework |
| Regex parsing | none needed | builtin Go `regexp` |

No relevant skills — this is pure Go stdlib + vanilla JS. Nothing to install.

## Sources

- Project path stored in DB (source: `internal/db/projects.go:9` — `Path string` field in `Project` struct)
- `filepath.Clean` + `HasPrefix` traversal protection (source: Go stdlib docs; standard idiom)
- GSD file tree structure (source: `find .gsd -type f | sort` — 130+ files across milestones/slices/tasks dirs)
- Roadmap slice format confirmed (source: `.gsd/milestones/M002/M002-ROADMAP.md` lines 42-55 — `- [x]` / `- [ ]` prefix with `**SXX: Title**` bold format)
- `renderMarkdown()` patterns (source: `web/index.html:1279-1300` — handles `###`, `##`, `#`, `**`, `*`, `` ` ``, ` ``` `, `- ` lists, paragraphs)
- Server handler registration pattern (source: `internal/server/server.go:53-72` — Go 1.22 method+pattern strings)
- Test server pattern (source: `internal/server/server_test.go:24-50` — temp DB + fake git repos)
- All 7 tests passing with race detector (source: `go test ./... -count=1` run — 7 packages, 0 failures)
