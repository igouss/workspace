---
estimated_steps: 9
estimated_files: 1
---

# T01: Wire mode system, focus-trap, keyboard shortcuts, and maximize overlay into index.html

**Slice:** S02 — Quake Terminal + Mode System
**Milestone:** M002

## Description

All S02 work is in a single file: `web/index.html`. The terminal area already has `#terminal-area`, `#terminal-bar`, `#terminal-wrap`, `#terminal-toggle`, and a functioning `toggleTerminal()` function. This task extends that structure with:

- Mode state (`CMD` / `TERM`) tracked in the global `state` object
- A focus-trap `div` positioned over `#terminal-wrap` so keyboard events land in the parent document while in CMD mode (workaround for iframe keyboard isolation — a browser security constraint)
- A visible mode badge (`#mode-badge`) and maximize button (`#maximize-btn`) in the terminal bar
- `~` key (`e.key === '~'`, Shift+Backquote on US layout) toggles terminal open/closed when in CMD mode with no modal open
- Double-ESC within 400ms flips CMD ↔ TERM; modal Escape retains highest priority
- `setTermMode(mode)` manages focus-trap visibility and focus grab
- `toggleMaximize()` adds/removes a `maximized` CSS class that uses `position:fixed; inset:0` to cover the full viewport (z-index 950, below modal at 1000)
- Double-ESC or a restore button exits maximize; terminal returns to pre-maximize expanded/collapsed state
- CSS transition for a smooth terminal slide animation

## Steps

1. **Extend `state` object** — add `termMode: 'CMD'`, `termMaximized: false`, `lastEscTime: 0`, `preMaximizeExpanded: true` after `modalTaskId: null`.

2. **Add focus-trap div to HTML** — inside `#terminal-wrap`, before `#terminal-empty-state`:
   ```html
   <div id="focus-trap" tabindex="0" style="position:absolute;inset:0;z-index:1;outline:none;"></div>
   ```
   The div is transparent (no background, no pointer-events for mouse so clicks pass through to iframe and session list). In CMD mode it is `display:block` and focused; in TERM mode `display:none`.

   Note on pointer-events: set `pointer-events: none` on the focus-trap so mouse clicks still reach the iframe (scrolling, copy). Keyboard events still land in focus-trap because it holds focus programmatically.

3. **Add mode badge and maximize button to `#terminal-bar` HTML** — inside `#terminal-bar`, after `#terminal-toggle`:
   ```html
   <span id="mode-badge" style="font-size:11px;padding:2px 6px;border-radius:3px;background:#2a4a3a;color:#5a9;font-weight:700;letter-spacing:1px;margin-left:8px;">CMD</span>
   <button id="maximize-btn" class="toggle-btn" title="Maximize terminal">&#9974;</button>
   ```
   Remove the inline `onclick="toggleTerminal()"` from `#terminal-bar` — convert to an event listener in the init block to avoid interference with badge/button clicks inside the bar.

4. **Add CSS** — in the `<style>` block, after the existing `#terminal-wrap` rule:
   ```css
   #focus-trap { display: block; }
   #terminal-wrap { position: relative; }  /* so absolute focus-trap is contained */
   #terminal-area { transition: flex 0.2s ease; }
   #terminal-area.maximized {
     position: fixed; inset: 0; z-index: 950;
     flex: none !important; height: 100vh !important;
     border-top: none;
   }
   #terminal-area.maximized #terminal-bar { border-radius: 0; }
   ```
   Note: `#terminal-wrap` may already have `position` set — check and only add `position: relative` if missing.

5. **Implement `setTermMode(mode)`** — new function after `toggleTerminal()`:
   ```js
   function setTermMode(mode) {
     state.termMode = mode;
     const trap = document.getElementById('focus-trap');
     const badge = document.getElementById('mode-badge');
     if (mode === 'CMD') {
       trap.style.display = 'block';
       badge.textContent = 'CMD';
       badge.style.background = '#2a4a3a';
       badge.style.color = '#5a9';
       // Focus after microtask to avoid stealing from active inputs
       setTimeout(() => { if (state.termMode === 'CMD') trap.focus(); }, 0);
     } else {
       trap.style.display = 'none';
       badge.textContent = 'TERM';
       badge.style.background = '#4a2a2a';
       badge.style.color = '#c55';
     }
   }
   ```

6. **Add blur guard on focus-trap** — in the DOMContentLoaded init block, after the focus-trap element is available:
   ```js
   document.getElementById('focus-trap').addEventListener('blur', () => {
     if (state.termMode === 'CMD') {
       const area = document.getElementById('terminal-area');
       if (!area.classList.contains('collapsed')) {
         setTimeout(() => { if (state.termMode === 'CMD') document.getElementById('focus-trap').focus(); }, 10);
       }
     }
   });
   ```
   The `setTimeout` with 10ms prevents an infinite blur loop by letting the browser settle focus before re-grabbing. Guard with `state.termMode === 'CMD'` check.

7. **Extend the keydown handler** — replace the existing single-line `keydown` listener (at line ~1436) with an extended version:
   ```js
   document.addEventListener('keydown', (e) => {
     // 1. Modal Escape — highest priority
     if (e.key === 'Escape' && state.modalTaskId !== null) {
       closeModal();
       state.lastEscTime = 0; // reset double-ESC timer after modal close
       return;
     }
     // 2. Tilde — toggle terminal (CMD mode only, no modal)
     if (e.key === '~' && state.termMode === 'CMD' && state.modalTaskId === null) {
       e.preventDefault();
       if (!state.termMaximized) toggleTerminal();
       return;
     }
     // 3. Double-ESC — mode flip (no modal open)
     if (e.key === 'Escape' && state.modalTaskId === null) {
       const now = Date.now();
       if (now - state.lastEscTime < 400) {
         state.lastEscTime = 0;
         if (state.termMaximized) {
           // Exit maximize first on double-ESC
           toggleMaximize();
         } else {
           setTermMode(state.termMode === 'CMD' ? 'TERM' : 'CMD');
         }
       } else {
         state.lastEscTime = now;
       }
       return;
     }
   });
   ```

8. **Implement `toggleMaximize()`** — new function after `setTermMode()`:
   ```js
   function toggleMaximize() {
     const area = document.getElementById('terminal-area');
     const btn = document.getElementById('maximize-btn');
     if (state.termMaximized) {
       state.termMaximized = false;
       area.classList.remove('maximized');
       // Restore pre-maximize expanded/collapsed state
       if (state.preMaximizeExpanded) {
         area.classList.add('expanded');
         area.classList.remove('collapsed');
         document.getElementById('terminal-toggle').innerHTML = '&#9660;';
       } else {
         area.classList.add('collapsed');
         area.classList.remove('expanded');
         document.getElementById('terminal-toggle').innerHTML = '&#9650;';
       }
       btn.innerHTML = '&#9974;';
     } else {
       state.preMaximizeExpanded = !area.classList.contains('collapsed');
       state.termMaximized = true;
       area.classList.add('maximized', 'expanded');
       area.classList.remove('collapsed');
       document.getElementById('terminal-toggle').innerHTML = '&#9660;';
       btn.innerHTML = '&#9660;&#9660;'; // or another restore icon
     }
   }
   ```
   Wire `#maximize-btn` click via event listener in init: `document.getElementById('maximize-btn').addEventListener('click', toggleMaximize)`.

9. **Update `openSession()` and init wiring** — at the end of `openSession()`, after expanding terminal, add:
   ```js
   if (state.termMode === 'CMD') {
     setTimeout(() => document.getElementById('focus-trap').focus(), 50);
   }
   ```
   In DOMContentLoaded, replace the inline `onclick` on `#terminal-bar` with an event listener on `#terminal-label` and `#terminal-toggle` (not the whole bar, to avoid capturing badge/maximize-btn clicks):
   ```js
   document.getElementById('terminal-toggle').addEventListener('click', toggleTerminal);
   document.getElementById('terminal-label').addEventListener('click', toggleTerminal);
   ```
   And set initial mode on page load: `setTermMode('CMD')` (no-op for display, but ensures badge is initialized).

## Must-Haves

- [ ] `state.termMode`, `state.termMaximized`, `state.lastEscTime`, `state.preMaximizeExpanded` present in state object
- [ ] `#focus-trap` div present in `#terminal-wrap` with `tabIndex=0`, `pointer-events:none`, `position:absolute; inset:0`
- [ ] `#mode-badge` span visible in terminal bar, initialized to "CMD"
- [ ] `#maximize-btn` button present in terminal bar
- [ ] `setTermMode('CMD')` shows focus-trap, grabs focus, sets badge to "CMD" (green tint)
- [ ] `setTermMode('TERM')` hides focus-trap, sets badge to "TERM" (red tint)
- [ ] Focus-trap blur guard re-grabs focus after 10ms when `termMode === 'CMD'` and terminal not collapsed
- [ ] Keydown: `~` toggles terminal in CMD mode when no modal is open, `e.preventDefault()` called
- [ ] Keydown: double-ESC within 400ms flips mode when no modal is open; single ESC resets timer only
- [ ] Keydown: modal Escape fires first, resets lastEscTime to 0
- [ ] `toggleMaximize()` adds/removes `maximized` class; restores correct expanded/collapsed state on exit
- [ ] `openSession()` focuses focus-trap when mode is CMD
- [ ] CSS: `#terminal-area.maximized` is `position:fixed; inset:0; z-index:950`
- [ ] Existing `toggleTerminal()` behavior preserved (mouse click on bar still works)

## Verification

- Load `http://localhost:2222/?project=workspace` in browser
- Open DevTools console; confirm `state.termMode === 'CMD'` and `document.getElementById('mode-badge').textContent === 'CMD'`
- Press `~` → `document.getElementById('terminal-area').classList` shows `collapsed`; press again → `expanded`
- Press Escape twice quickly (< 400ms) → badge shows "TERM"; `document.getElementById('focus-trap').style.display === 'none'`
- Press Escape twice again → badge shows "CMD"; focus-trap visible; `document.activeElement === document.getElementById('focus-trap')`
- Open a task modal, press Escape → modal closes; `state.termMode` unchanged
- Open a session → iframe loads; in CMD mode, type a character → `document.activeElement` is focus-trap, not iframe
- Click maximize button → `document.getElementById('terminal-area').className` includes `maximized`; terminal fills viewport
- Press double-ESC → maximize removed; terminal back to previous state
- `go build ./...` exits 0 (no Go changes, but confirm repo stays clean)

## Inputs

- `web/index.html` — existing terminal HTML structure (lines ~549–557), `state` object (line ~608), `toggleTerminal()` (line ~835), `openSession()` (line ~815), existing keydown handler (line ~1436)
- S02-RESEARCH.md — focus-trap pattern, blur-refocus guard, tilde key decision, z-index stacking, double-ESC timing

## Observability Impact

**Signals that change after this task:**
- `state.termMode` — readable in browser console at any time; `'CMD'` or `'TERM'`
- `state.termMaximized` — boolean, tracks maximize state
- `state.lastEscTime` — timestamp; non-zero between first and second ESC press (window < 400ms)
- `document.getElementById('mode-badge').textContent` — "CMD" or "TERM", always visible in terminal bar
- `document.getElementById('terminal-area').className` — includes `maximized` when maximized, `expanded`/`collapsed` otherwise
- `document.activeElement` — equals `#focus-trap` in CMD mode with terminal expanded; equals `#terminal` iframe in TERM mode

**How a future agent inspects this task:**
- Check `state.termMode` in console to see current mode
- Check `document.activeElement` to see where keyboard events land
- `document.getElementById('focus-trap').style.display` — `'block'` in CMD, `'none'` in TERM

**Failure states and their visibility:**
- Blur loop: DevTools Performance tab shows repeated rapid focus events on `#focus-trap`
- `~` key inert: `state.termMode !== 'CMD'` or `state.modalTaskId !== null`
- Mode flip not working: `state.lastEscTime` stuck at 0 or timer gap > 400ms
- Maximize not working: `#maximize-btn` event listener not wired; check `state.termMaximized`

## Expected Output

- `web/index.html` — modified with mode system, focus-trap, keyboard shortcuts, maximize overlay, mode badge; all existing terminal and modal behavior preserved
