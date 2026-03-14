---
id: S04-ASSESSMENT
slice: S04
milestone: M001
assessed_at: 2026-03-13
verdict: roadmap_unchanged
---

# Roadmap Assessment After S04

## Verdict: No changes needed.

S05 is the only remaining slice. It was already well-specified and S04 made it easier, not harder.

## Success Criteria Coverage

- User can switch between git repos → **proven S04** (project switcher, URL state machine)
- Each project has its own Kanban board with full card detail → **proven S04** (modal, markdown, assignee, labels, due date)
- Cards can be reordered within columns by drag-and-drop, order persisted → **proven S04** (PATCH /position, midpoint algorithm)
- Identity auto-provisioned from Tailscale-User-Login on first visit → **proven S01**
- Multiple browser tabs see board changes in ~1 second without a page reload → **S05** (sole remaining owner — valid)
- Terminal sessions are scoped to the active project's directory → **proven S04** (slug-prefixed sessions, ttyd iframe)
- Service survives restart with all data intact (SQLite) → **proven S01** (WAL mode, schema migration)

All 7 criteria have at least one owning slice. Coverage check passes.

## Risk Retirement Check

S04 carried `risk:medium`. The markdown rendering proof risk (retire by S04/T02) was retired: bold, italic, headers, lists, code blocks, inline code all render correctly in-browser. XSS safety confirmed via `escapeHtml`-first pattern. No residual risk bleeds into S05.

## S05 Boundary Map — Still Accurate

S04 delivered a clean handoff:

- `connectSSE(projectName)` is already wired in `web/index.html`; `EventSource` instantiated, `onerror` stubs a safe close (D021 — "S05 replaces this")
- `renderBoard()` exists and does a full column rebuild — S05 can call it after applying SSE mutations without any new rendering infrastructure
- `state.tasks`, `state.labels`, `state.users` are the single source of truth and accessible from the console; SSE event handlers can mutate state then call `renderBoard()`
- All S03 mutation handlers are the correct injection points for `broker.Publish()` calls — no S04 changes introduced new mutation paths

The S05 boundary map in M001-ROADMAP.md is accurate as written.

## S05 Implementation Notes (forward intelligence from S04)

1. Replace `onerror` close-and-null with a reconnect (exponential backoff or simple 3s retry) once `/events` route is live
2. Add `message` event handler: parse `{type, payload}`, apply to `state`, call `renderBoard()` (or surgical card update)
3. Wire `broker.Publish(projectName, event)` into each S03 mutation handler (POST/PUT/DELETE tasks, POST/DELETE labels)
4. `label_ids: []` vs `nil` distinction (D018) must be preserved in any SSE payload that carries task state — absent field ≠ empty array

## Requirement Coverage

- R001–R009: all validated through S04 or prior slices. No change.
- R010 (Real-Time Board Updates): advanced in S04 (stub wired); S05 is the sole remaining owner and the coverage is credible. No change needed.
- Deferred/out-of-scope: unchanged.

## What Changed

Nothing. Roadmap is fine.
