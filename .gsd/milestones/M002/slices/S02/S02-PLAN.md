# S02: Quake Terminal + Mode System

**Goal:** Keyboard-driven terminal toggle and mode switching — `~` slides the terminal up/down, a persistent mode badge shows CMD/TERM, double-ESC flips the mode, a maximize button expands to full viewport. Focus is managed so keyboard events land correctly when the ttyd iframe is visible.

**Demo:** With the app open at `?project=workspace` and ttyd loaded, press `~` — terminal slides open. Mode badge reads "CMD". Double-ESC — badge flips to "TERM", iframe now receives raw input. Double-ESC again — back to CMD. Click maximize button — terminal fills viewport. Double-ESC — restores to previous state. No Go changes, no backend work.

## Must-Haves

- Mode badge always visible in terminal bar showing "CMD" or "TERM"
- `~` key (Shift+Backquote, `e.key === '~'`) toggles terminal open/closed when in CMD mode and no modal is open
- Double-ESC within 400ms switches mode (CMD ↔ TERM); modal Escape still works first and resets the ESC timer
- In CMD mode: focus-trap div sits over `#terminal-wrap` with `tabIndex=0` so keydown events land in the parent document; on `blur`, re-focuses itself while mode is CMD
- In TERM mode: focus-trap is `display:none` so the iframe receives raw keyboard input
- Maximize button expands `#terminal-area` to `position:fixed; inset:0; z-index:950` (below modal z-index 1000)
- Double-ESC or a visible close/restore button exits maximize; terminal returns to its pre-maximize state (expanded or collapsed)
- `openSession()` focuses the focus-trap when mode is CMD
- CSS transition on terminal area for smooth open/close

## Proof Level

- This slice proves: operational (keyboard behavior, focus management, CSS state transitions)
- Real runtime required: yes — browser with ttyd iframe loaded
- Human/UAT required: yes — keyboard interaction cannot be reliably verified by static analysis alone

## Verification

- Open `http://localhost:2222/?project=workspace` in browser
- Mode badge `#mode-badge` is visible with text "CMD"
- Press `~` → `#terminal-area` gains `collapsed` class; press again → gains `expanded` class
- Press `Esc` twice within 400ms with no modal open → `#mode-badge` text is "TERM"
- Press `Esc` twice again → `#mode-badge` text is "CMD"
- Click `#maximize-btn` → `#terminal-area` has class `maximized` and `position:fixed`
- Double-ESC while maximized → `maximized` class removed
- With a modal open, Escape closes the modal; mode does NOT flip
- With `#terminal` iframe loaded (session open), CMD mode → keypress in parent; TERM mode → iframe gets input
- **Failure-path diagnostic:** Open DevTools console; if `~` does nothing, evaluate `state.termMode` (must be `'CMD'`) and `state.modalTaskId` (must be `null`); if mode badge shows wrong value, evaluate `document.getElementById('mode-badge').textContent`; if focus-trap not grabbing keys, evaluate `document.activeElement` — it must equal `document.getElementById('focus-trap')` in CMD mode when terminal is expanded

## Observability / Diagnostics

- Runtime signals: `state.termMode` readable in browser console; `document.activeElement` shows focus-trap vs iframe vs other
- Inspection surfaces: browser DevTools console → `state.termMode`, `state.termMaximized`, `state.lastEscTime`; `document.getElementById('terminal-area').className` shows current CSS state
- Failure visibility: if focus-trap blur loop fires infinitely, DevTools Performance shows repeated focus events; if `~` does nothing, check `state.termMode` is `'CMD'` and `state.modalTaskId` is `null`

## Tasks

- [x] **T01: Wire mode system, focus-trap, keyboard shortcuts, and maximize overlay into index.html** `est:1.5h`
  - Why: S02 is entirely frontend. All mode state, focus management, keyboard shortcuts, CSS transitions, and maximize overlay land in `web/index.html`. Everything is interdependent — mode state drives focus-trap visibility drives keyboard routing — so one task is the right granularity.
  - Files: `web/index.html`
  - Do: Add `termMode`, `termMaximized`, `lastEscTime`, `preMaximizeExpanded` to state; add `#focus-trap` div and `#mode-badge` span and `#maximize-btn` to HTML; add CSS for focus-trap positioning, mode badge, maximized overlay, and terminal slide transition; implement `setTermMode(mode)` with focus logic and blur guard; extend keydown handler for tilde and double-ESC; implement `toggleMaximize()`; update `openSession()` to focus trap in CMD mode; remove inline `onclick` from `#terminal-bar` (convert to listener to coexist with keyboard handler cleanly)
  - Verify: browser interaction per the slice Verification section above; `state.termMode` readable in console; `document.activeElement` confirms focus-trap is active in CMD mode
  - Done when: mode badge shows CMD/TERM, `~` toggles terminal, double-ESC switches modes, maximize fills viewport, all with ttyd iframe loaded and modal Escape priority preserved

## Files Likely Touched

- `web/index.html`
