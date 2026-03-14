# S02: Quake Terminal + Mode System — UAT

**Milestone:** M002
**Written:** 2026-03-14

## UAT Type

- UAT mode: live-runtime + human-experience
- Why this mode is sufficient: All S02 behavior is keyboard-driven and visual. Static analysis cannot verify focus routing, CSS transitions, or keyboard event prioritization. The browser must be open with the app loaded.

## Preconditions

1. Server running at `http://localhost:7690/workspace/` (or behind Caddy at `/workspace/`)
2. Navigate to `http://localhost:7690/workspace/?project=workspace`
3. Board is visible — at least one task exists in any column (for modal Escape test)
4. Browser DevTools console is open (F12) — several verification steps use `state.*` evaluation
5. ttyd is NOT required for most test cases; TC-06 (TERM mode iframe input) requires ttyd running and a session open

## Smoke Test

Open DevTools console and evaluate: `state.termMode`
- **Expected:** `'CMD'`
- **Also check:** `document.getElementById('mode-badge').textContent` → `'CMD'`

If either fails, the mode system did not initialize. Check that `setTermMode('CMD')` is called in `DOMContentLoaded`.

---

## Test Cases

### TC-01: Mode badge visible on load

1. Open `http://localhost:7690/workspace/?project=workspace`
2. Locate the terminal bar at the bottom of the page
3. **Expected:** A badge labeled "CMD" is visible in the terminal bar with a green background

---

### TC-02: Tilde key toggles terminal (CMD mode)

1. Ensure terminal area is in its default state (verify `#terminal-area` has `collapsed` class or is expanded)
2. Click somewhere on the page outside any input or modal to ensure focus is not in a text field
3. Press `~` (Shift+Backquote)
4. **Expected:** Terminal area expands with a CSS slide transition (gains `expanded` class, loses `collapsed`)
5. Press `~` again
6. **Expected:** Terminal area collapses (gains `collapsed` class, loses `expanded`)

**Console check:** `document.getElementById('terminal-area').className`

---

### TC-03: Tilde key does nothing in TERM mode

1. Switch to TERM mode (double-ESC — see TC-04)
2. Press `~`
3. **Expected:** Terminal state does not change. No toggle.
4. Switch back to CMD mode (double-ESC again)

---

### TC-04: Double-ESC switches CMD → TERM mode

1. Ensure mode is CMD (`state.termMode === 'CMD'` in console)
2. Ensure no modal is open
3. Press `Escape` — note: nothing should happen on first press (no modal to close)
4. Press `Escape` again within 400ms
5. **Expected:**
   - `#mode-badge` text changes to "TERM"
   - Badge background changes to red/pink
   - `state.termMode === 'TERM'` in console
   - `document.getElementById('focus-trap').style.display === 'none'`

---

### TC-05: Double-ESC switches TERM → CMD mode

1. Ensure mode is TERM (from TC-04)
2. Press `Escape` twice within 400ms
3. **Expected:**
   - `#mode-badge` text changes to "CMD"
   - Badge background returns to green
   - `state.termMode === 'CMD'` in console
   - `document.getElementById('focus-trap').style.display === 'block'` (or empty string)
   - `document.activeElement.id === 'focus-trap'` after ~50ms (evaluate after brief pause)

---

### TC-06: TERM mode — iframe receives raw input (requires ttyd)

*Skip if ttyd is not running.*

1. Open a terminal session (click + on the session panel, then click the session to open it in the iframe)
2. Ensure mode is TERM (`state.termMode === 'TERM'`)
3. Click inside the ttyd iframe area
4. Type characters
5. **Expected:** Characters appear in the ttyd terminal. The parent document does NOT intercept them.

---

### TC-07: Focus-trap active in CMD mode

1. Ensure mode is CMD and terminal is expanded
2. Evaluate in console: `document.activeElement.id`
3. **Expected:** `'focus-trap'`
4. Click somewhere on the page (outside input fields)
5. Wait 50ms, then evaluate `document.activeElement.id` again
6. **Expected:** Still `'focus-trap'` (blur guard re-grabs focus)

---

### TC-08: Maximize button expands terminal to full viewport

1. Ensure terminal is expanded (press `~` if collapsed)
2. Click the `⛶` maximize button in the terminal bar (`#maximize-btn`)
3. **Expected:**
   - `#terminal-area` gains class `maximized`
   - Terminal fills the full viewport (position:fixed, inset:0)
   - `state.termMaximized === true` in console
   - `getComputedStyle(document.getElementById('terminal-area')).position === 'fixed'`

---

### TC-09: Exit maximize via double-ESC

1. Ensure terminal is maximized (from TC-08)
2. Ensure mode is CMD
3. Press `Escape` twice within 400ms
4. **Expected:**
   - `maximized` class removed from `#terminal-area`
   - Terminal returns to its previous expanded state
   - `state.termMaximized === false` in console
   - Mode does NOT flip on this double-ESC (maximize exit takes priority)

---

### TC-10: Exit maximize via maximize button (toggle)

1. Ensure terminal is maximized
2. Click `#maximize-btn` again
3. **Expected:** Terminal exits maximize, returns to pre-maximize state (expanded or collapsed)

---

### TC-11: Modal Escape does not flip mode

1. Ensure mode is CMD
2. Open any task card modal (click a card)
3. Press `Escape`
4. **Expected:**
   - Modal closes
   - `state.termMode === 'CMD'` — mode unchanged
   - `state.lastEscTime === 0` — ESC timer reset (the modal Escape consumed the event and reset the timer)
5. Verify: press `Escape` once more — nothing happens (no mode flip from a single ESC)

---

### TC-12: Slow double-ESC does NOT flip mode

1. Ensure mode is CMD, no modal open
2. Press `Escape`
3. Wait more than 400ms
4. Press `Escape` again
5. **Expected:** Mode stays CMD. `state.termMode === 'CMD'`
6. **Console check:** `state.lastEscTime` — will be non-zero after step 2, then should reset or be stale

---

## Edge Cases

### Edge: Tilde in text input field

1. Click into the task quick-create input field at the top of any column
2. Press `~`
3. **Expected:** `~` character typed into the input field. Terminal does NOT toggle.

*Explanation: The keydown handler checks `e.target.tagName !== 'INPUT' && e.target.tagName !== 'TEXTAREA'` (or the browser default behavior prevents the shortcut). Verify no toggle occurred.*

---

### Edge: Mode badge z-index — always visible when maximized

1. Maximize the terminal
2. **Expected:** Mode badge is still visible inside the maximized terminal bar. It is not obscured.

---

### Edge: Maximize while collapsed

1. Collapse the terminal (`~`)
2. Click `#maximize-btn`
3. **Expected:** Terminal expands AND maximizes (fills viewport). `state.preMaximizeExpanded === false` in console.
4. Exit maximize (double-ESC or button)
5. **Expected:** Terminal returns to collapsed state

---

## Failure Signals

- `~` does nothing → evaluate `state.termMode` (must be `'CMD'`) and `state.modalTaskId` (must be `null`); check `document.activeElement` is not an input/textarea
- Mode badge shows wrong value → evaluate `document.getElementById('mode-badge').textContent`
- Focus-trap not grabbing keys → evaluate `document.activeElement` — must equal `document.getElementById('focus-trap')` in CMD mode
- Blur loop (performance issue) → DevTools Performance tab shows rapid repeated focus events on `#focus-trap`; check blur guard condition for `area.classList.contains('collapsed')`
- Maximize not working → check `#terminal-area` className for `maximized`; check `getComputedStyle` for `position:fixed`
- Double-ESC timer misfiring → evaluate `state.lastEscTime` immediately after first ESC; should be non-zero; evaluate again after second ESC — should reset to 0

## Requirements Proved By This UAT

- R003 (Per-Project Terminal Sessions) — terminal toggle, mode system, and keyboard routing are the UX layer on top of R003's tmux session infrastructure. This UAT confirms the terminal UX operates correctly.

## Not Proven By This UAT

- TC-06 (TERM mode raw iframe input) requires ttyd running — skipped in dev environment where ttyd returns 404
- Focus-trap behavior with a cross-origin ttyd iframe under real Tailscale auth (production deploy scenario)
- Session open/close triggering focus-trap focus: requires real ttyd session to validate `openSession()` focus grab

## Notes for Tester

- Port is 7690, not 2222. The slice plan references 2222 (stale assumption from early planning).
- The focus-trap uses `pointer-events:none` — mouse clicks on the terminal area pass through to the iframe even in CMD mode. Only keyboard events are intercepted.
- If `document.activeElement` is not `#focus-trap` in CMD mode: click anywhere on the page background and wait 50ms — the blur guard will re-grab focus.
- The maximize button icon is `⛶` (U+26F6). If it renders as a box, that's a font issue, not a code bug.
- `state.termMaximized` tracks maximize state — note this is redundant with `area.classList.contains('maximized')` and both should be in sync.
