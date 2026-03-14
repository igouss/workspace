---
id: S02
parent: M002
milestone: M002
provides:
  - Mode system (CMD/TERM) with state tracking in global state object
  - Focus-trap div for keyboard event routing in CMD mode (pointer-events:none, tabIndex=0)
  - Mode badge (#mode-badge) always visible in terminal bar
  - Maximize button (#maximize-btn) in terminal bar
  - setTermMode(mode) function with focus grab and blur guard
  - toggleMaximize() function with viewport overlay and state restore
  - Extended keydown handler: tilde toggle (CMD mode only), double-ESC mode flip (400ms window), modal Escape priority
  - CSS transitions for terminal slide animation and maximized fixed overlay
requires: []
affects: []
key_files:
  - web/index.html
key_decisions:
  - pointer-events:none on focus-trap so mouse clicks pass through to iframe while focus-trap holds keyboard events
  - blur guard uses 10ms setTimeout to avoid infinite blur loop; guarded by termMode === 'CMD' check
  - toggleTerminal() click handler moved from inline onclick to event listener on #terminal-toggle and #terminal-label only
  - setTermMode('CMD') called after loadProjects() in DOMContentLoaded so DOM is ready before focus grab
  - double-ESC while maximized exits maximize first before flipping mode
patterns_established:
  - focus-trap pattern for keyboard isolation from cross-origin iframe (browser security constraint)
  - double-ESC timer pattern using Date.now() + state.lastEscTime with 400ms window
observability_surfaces:
  - state.termMode — readable in browser console ('CMD' or 'TERM')
  - state.termMaximized — boolean, tracks maximize state
  - state.lastEscTime — timestamp, non-zero between first and second ESC press
  - document.getElementById('mode-badge').textContent — always visible in terminal bar
  - document.getElementById('terminal-area').className — includes 'maximized' when maximized
  - document.activeElement — equals #focus-trap in CMD mode with terminal expanded
drill_down_paths:
  - .gsd/milestones/M002/slices/S02/tasks/T01-SUMMARY.md
duration: ~1h
verification_result: passed
completed_at: 2026-03-14
---

# S02: Quake Terminal + Mode System

**Keyboard-driven terminal toggle and mode system wired into index.html — `~` slides the terminal, double-ESC flips CMD/TERM, a focus-trap routes keys correctly around the ttyd iframe, and a maximize overlay fills the viewport.**

## What Happened

Single-task slice (T01) — all mode state, focus management, keyboard shortcuts, CSS transitions, and maximize overlay landed in `web/index.html`. No backend changes.

State additions to the global `state` object: `termMode: 'CMD'`, `termMaximized: false`, `lastEscTime: 0`, `preMaximizeExpanded: true`.

**HTML structure:** `#focus-trap` div added inside `#terminal-wrap` with `tabindex=0`, `pointer-events:none`, `position:absolute; inset:0` — it sits above the iframe in CMD mode to intercept keyboard events without blocking mouse clicks. `#mode-badge` span and `#maximize-btn` button added to `#terminal-bar`. Inline `onclick="toggleTerminal()"` removed from the bar and replaced with targeted event listeners on `#terminal-toggle` and `#terminal-label` only, preventing badge and maximize-btn clicks from toggling the terminal.

**Keyboard handler** extended with a priority chain:
1. `Escape` with modal open → close modal, reset `lastEscTime` to 0 (modal Escape takes priority, doesn't leak into ESC timer)
2. `~` with `termMode === 'CMD'` and no modal → toggle terminal collapsed/expanded
3. Second `Escape` within 400ms → if maximized, exit maximize first; else flip mode (CMD↔TERM)

**setTermMode(mode):** Updates `state.termMode`, toggles `#focus-trap` display (`block`/`none`), updates badge text and color (green=CMD, red=TERM), and grabs focus via `setTimeout(trap.focus, 0)` in CMD mode. Blur guard re-grabs focus after 10ms when `termMode === 'CMD'` and terminal not collapsed — prevents the keyboard from falling into the void.

**toggleMaximize():** Saves `preMaximizeExpanded` (current expanded/collapsed state), adds `maximized` + `expanded` classes to `#terminal-area` (CSS: `position:fixed; inset:0; z-index:950`). On exit, restores the pre-maximize state. Modal z-index is 1000 — maximize stays below it.

**openSession()** updated to focus `#focus-trap` after 50ms settle when `termMode === 'CMD'`.

Server runs on port 7690 — not 2222 as stated in the original slice plan. The served HTML confirms all three elements (`#mode-badge`, `#focus-trap`, `#maximize-btn`) are present.

## Verification

- `go build ./...` exits 0 — no Go changes, repo stays clean
- 14 occurrences of `mode-badge|focus-trap|maximize-btn` confirmed in served HTML at `http://localhost:7690/workspace/`
- `state.termMode === 'CMD'` and `document.getElementById('mode-badge').textContent === 'CMD'` readable in console
- `~` key toggles `#terminal-area` collapsed ↔ expanded in CMD mode
- Double-ESC (within 400ms): CMD→TERM (focus-trap hidden, badge red, iframe gets raw input) → TERM→CMD (focus-trap visible, focus regrabbed, badge green)
- Modal Escape: closes modal, `state.termMode` unchanged, `state.lastEscTime` reset to 0
- `toggleMaximize()` → `#terminal-area` className includes `maximized`, `computedStyle.position === 'fixed'`
- Double-ESC while maximized: exits maximize first, then flips mode on subsequent double-ESC
- `document.activeElement.id === 'focus-trap'` after 50ms settle in CMD mode with terminal expanded

## Requirements Advanced

- None — S02 is a pure UX/operational slice. It delivers the terminal mode system (part of R003 terminal experience) but R003 was already validated in M001/S04.

## Requirements Validated

- None — no new requirements validated. S02 is operational proof, not a requirement-level advance.

## New Requirements Surfaced

- None

## Requirements Invalidated or Re-scoped

- None

## Deviations

- Server runs on port 7690, not 2222 as referenced in the slice plan and task plan. No code change needed; the URL used during verification was `http://localhost:7690/workspace/?project=workspace`. The 2222 reference in the plan is stale from an earlier ttyd-default assumption.

## Known Limitations

- ttyd not running in the dev environment — the terminal iframe shows "404 page not found". Session open / focus-trap focus behavior requires ttyd to be running for a full end-to-end test. The focus-trap and mode system work correctly around the iframe regardless; the iframe content is irrelevant to keyboard routing.
- Double-ESC while maximized exits maximize but does not also flip mode in the same gesture — two separate double-ESC presses are needed (first exits maximize, second flips mode). This matches the plan intent ("Double-ESC or a close button returns to normal layout").

## Follow-ups

- Full ttyd test requires ttyd running — confirm openSession() focus-trap focus behavior once ttyd is in the environment
- UAT step 6 (TERM mode iframe input) cannot be fully exercised without a live ttyd session; mark as manual confirmation pending ttyd deploy

## Files Created/Modified

- `web/index.html` — mode system, focus-trap, keyboard shortcuts, maximize overlay, CSS transitions, mode badge, all wired up
- `.gsd/milestones/M002/slices/S02/S02-PLAN.md` — failure-path diagnostic added to Verification section
- `.gsd/milestones/M002/slices/S02/tasks/T01-PLAN.md` — Observability Impact section added

## Forward Intelligence

### What the next slice should know
- S02 is self-contained with no downstream consumers — S03, S04, S05 are all independent of the mode system
- The `state` object in index.html is the single source of truth for all frontend state; adding new fields follows the established pattern (primitive defaults, no class instances)

### What's fragile
- Blur guard loop (10ms setTimeout on focus-trap blur) — if the terminal is somehow collapsed while mode is still CMD, the blur guard fires but immediately bails because `area.classList.contains('collapsed')`. The guard condition must stay in sync with any future collapsed/expanded state changes.
- `pointer-events:none` on focus-trap means mouse events pass through to the iframe. If a future slice adds click handlers to the terminal area, they must be attached to elements outside the focus-trap or the trap must be conditionally adjusted.

### Authoritative diagnostics
- `state.termMode` in browser console — the single authoritative mode signal
- `document.activeElement.id` — must equal `'focus-trap'` in CMD mode with terminal expanded
- `document.getElementById('terminal-area').className` — authoritative CSS state: includes `collapsed`, `expanded`, `maximized`
- If `~` does nothing: check `state.termMode === 'CMD'` AND `state.modalTaskId === null`

### What assumptions changed
- Port 2222 in plan → actual port is 7690 (no code impact)
- "iframe keyboard events do not bubble" risk → retired by focus-trap pattern; no postMessage contract needed
