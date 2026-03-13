# S02 Post-Slice Roadmap Assessment

**Verdict: Roadmap unchanged. Remaining slices S03 → S04 → S05 stand as written.**

## Success Criteria Coverage

| Criterion | Owner(s) | Status |
|---|---|---|
| Switch between git repos in ~/IdeaProjects/ | S04 (API live in S02) | covered |
| Per-project Kanban with full card detail | S03, S04 | covered |
| Drag reorder within columns, order persisted | S03, S04 | covered |
| Identity auto-provisioned from Tailscale header | S01 | ✅ validated |
| Two browser tabs see changes in ~1s | S05 | covered |
| Terminal sessions scoped to project directory | S04 (API live in S02) | covered |
| Service survives restart with data intact | S01 | ✅ validated |

All criteria have at least one remaining owning slice. Coverage check passes.

## Risk Retirement

- **SQLite driver** → retired in S01 ✓
- **tmux session naming** → retired in S02 ✓ (D014: colon silently becomes underscore; canonical separator is now `_`)
- **Markdown rendering** → still pending S04

## Boundary Map Accuracy

S02 delivered every contract artifact in the boundary map verbatim. One internal deviation: `newTestServer` returns `(*httptest.Server, string)` — all callers updated, no downstream effect.

## Forward Intelligence for S03

One implementation note (not a slice change): S03 task handlers must resolve project by name via DB and return 404 if not found. The warn-and-continue pattern in `handleProjects` is safe for listing but not for scoped writes. Add `FindProjectByName` or filter `ListProjects()` output — either works.

`slug()` is package-private in `internal/manager`. If S03 or S04 needs it outside that package, export it or move it to `internal/projects`.

## Requirement Coverage

| Req | Status | Change? |
|---|---|---|
| R001 | advanced (S02) | none |
| R002 | mapped → S03, S04 | none |
| R003 | advanced (S02) | none |
| R004 | validated (S01) | none |
| R005 | validated (S01) | none |
| R006 | mapped → S04 | none |
| R007 | mapped → S03, S04 | none |
| R008 | mapped → S03, S04 | none |
| R009 | validated (S01) | none |
| R010 | mapped → S05 | none |

No requirements invalidated, re-scoped, or newly surfaced. Coverage remains sound.
