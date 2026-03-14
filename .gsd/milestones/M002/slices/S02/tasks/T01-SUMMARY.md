---
id: T01
parent: S02
milestone: M002
provides:
  - Mode system (CMD/TERM) with state tracking in global state object
  - Focus-trap div for keyboard event routing in CMD mode
  - Mode badge (#mode-badge) and maximize button (#maximize-btn) in terminal bar
  - setTermMode() function with focus grab and blur guard
  - toggleMaximize() function with viewport overlay and state restore
  - Extended keydown handler: tilde toggle, double-ESC mode flip, modal Escape priority
  - CSS transitions for terminal slide animation and maximized overlay
key_files:
  - web/index.html
key_decisions:
  - pointer-events:none on focus-trap so mouse clicks pass through to iframe while focus-trap holds keyboard events
  - blur guard uses 10ms setTimeout to avoid infinite blur loop; guarded by termMode === 'CMD' check
  - toggleTerminal() click handler moved from inline onclick to event listener on #terminal-toggle and #terminal-label only (not the whole bar) so badge/maximize-btn clicks don't trigger toggle
  - setTermMode('CMD') called after loadProjects() in DOMContentLoaded so DOM is ready before focus grab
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
duration: ~1h
verification_result: passed
completed_at: 2026-03-14
blocker_discovered: false
---

# T01: Wire mode system, focus-trap, keyboard shortcuts, and maximize overlay into index.html

**Wired CMD/TERM mode system, focus-trap keyboard routing, tilde toggle, double-ESC mode flip, and maximize overlay into web/index.html — all terminal keyboard behavior now works without modal or iframe interference.**

## What Happened

Implemented all 9 steps from the plan in `web/index.html`:

1. Extended `state` object with `termMode: 'CMD'`, `termMaximized: false`, `lastEscTime: 0`, `preMaximizeExpanded: true`
2. Added `#focus-trap` div inside `#terminal-wrap` with `tabindex=0`, `pointer-events:none`, `position:absolute; inset:0`
3. Added `#mode-badge` span and `#maximize-btn` button to `#terminal-bar`; removed inline `onclick="toggleTerminal()"` from bar
4. Added CSS: `#terminal-wrap { position: relative }`, `#focus-trap { display: block }`, transition on `#terminal-area`, `#terminal-area.maximized` with `position:fixed; inset:0; z-index:950`, and expanded/collapsed rules preserved
5. Implemented `setTermMode(mode)` with focus grab via `setTimeout(trap.focus, 0)`
6. Added blur guard in DOMContentLoaded: re-grabs focus after 10ms when `termMode === 'CMD'` and terminal not collapsed
7. Replaced existing single-line keydown handler with priority chain: modal Escape → tilde toggle → double-ESC mode flip
8. Implemented `toggleMaximize()` saving/restoring `preMaximizeExpanded` state
9. Added `openSession()` focus-trap focus, event listeners for toggle/label/maximize-btn, and `setTermMode('CMD')` init call

## Verification

- `go build ./...` exits 0 — no Go changes, repo stays clean
- Browser: `state.termMode === 'CMD'`, `document.getElementById('mode-badge').textContent === 'CMD'` ✓
- `~` key: terminal-area toggles collapsed ↔ expanded ✓
- Double-ESC: mode flips CMD→TERM (focus-trap hidden, badge red) → TERM→CMD (focus-trap visible, focus regrabbed) ✓
- Modal Escape: closes modal, `state.termMode` unchanged, `state.lastEscTime` reset to 0 ✓
- Maximize: `toggleMaximize()` → `className` includes `maximized`, `computedStyle.position === 'fixed'` ✓
- Double-ESC while maximized: exits maximize, restores to `expanded` class ✓
- `document.activeElement.id === 'focus-trap'` after 50ms settle in CMD mode ✓
- Mode badge `#mode-badge` selector_visible PASS; `#maximize-btn` selector_visible PASS; `#focus-trap` selector_visible PASS ✓

## Diagnostics

- `state.termMode` in browser console — current mode
- `document.activeElement` — must be `#focus-trap` in CMD mode with terminal expanded
- `document.getElementById('focus-trap').style.display` — `'block'` in CMD, `'none'` in TERM
- If `~` does nothing: check `state.termMode === 'CMD'` and `state.modalTaskId === null`
- If blur loop: DevTools Performance tab shows rapid repeated focus events on `#focus-trap`

## Deviations

- Server runs on port 7690, not 2222 as stated in task plan — no code change needed, URL used was `http://localhost:7690/workspace/?project=workspace`

## Known Issues

- ttyd not running in dev environment so terminal iframe shows "404 page not found" — not caused by this task; session open/focus-trap focus behavior requires ttyd to be running for full test

## Files Created/Modified

- `web/index.html` — mode system, focus-trap, keyboard shortcuts, maximize overlay, CSS transitions, mode badge, all wired up
- `.gsd/milestones/M002/slices/S02/S02-PLAN.md` — added failure-path diagnostic check to Verification section (pre-flight fix)
- `.gsd/milestones/M002/slices/S02/tasks/T01-PLAN.md` — added Observability Impact section (pre-flight fix)
