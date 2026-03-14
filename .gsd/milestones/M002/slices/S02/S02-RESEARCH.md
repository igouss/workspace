# M002/S02: Quake Terminal + Mode System — Research

**Date:** 2026-03-14

## Summary

S02 is a pure frontend slice — no Go changes, no new routes, no schema migration. Everything lands in `web/index.html`. The existing terminal structure already has `expanded`/`collapsed` CSS classes, a `toggleTerminal()` function, and a live ttyd iframe (`/ttyd/?arg=...`). S02 extends this with a mode badge, keyboard-driven toggle, double-ESC mode flip, and a full-viewport maximize overlay.

The primary implementation risk is the iframe keyboard isolation problem: when the ttyd iframe is focused, `document.keydown` does not fire in the parent. The focus-trap overlay approach (described in the roadmap notes) is the correct solution — a `div#focus-trap` with `tabIndex=0` positioned over the iframe, explicitly focused in CMD mode, with a `blur → refocus` loop to prevent the iframe from stealing keyboard events permanently. This has been confirmed as the standard approach for this problem class.

The secondary risk is Escape key conflict: the existing keydown handler already handles `Escape` for modal close. S02 must extend this handler carefully — modal Escape takes priority; mode-flip ESC only fires when no modal is open.

Recommendation: implement in a single task covering all frontend changes to `web/index.html`.

## Recommendation

Single-task implementation: extend `web/index.html` with mode state, focus-trap div, keyboard handlers, maximize CSS, and mode badge. No backend work needed. The focus-trap + blur-refocus pattern is the approach — it's well-understood and the roadmap notes explicitly call it out.

## Don't Hand-Roll

| Problem | Existing Solution | Why Use It |
|---------|------------------|------------|
| Terminal toggle | `toggleTerminal()` + `expanded`/`collapsed` classes already exist | Extend, don't replace — preserves existing mouse-click toggle behavior |
| CSS transition for slide | Already implicit in the `collapsed`/`expanded` class swap | Add `transition: height 0.2s` or `flex 0.2s` to make it smooth |
| Markdown rendering | `renderMarkdown()` already in index.html | N/A for S02, but confirms pattern: stay inline, no CDN |
| ttyd iframe | Already at `/ttyd/?arg={session}`, working in Caddy with `header -X-Frame-Options` removed | No changes needed to ttyd config |

## Existing Code and Patterns

- `web/index.html` — **the only file that changes**. Single-file frontend, all state in `const state = {}`, all DOM manipulation via `createElement`. No build system, no bundler. Add to this file only.

- `state` object (line ~608) — global singleton. Add: `termMode: 'CMD'`, `termMaximized: false`, `lastEscTime: 0`. Pattern already established for all UI state.

- `#terminal-area` div (line ~549) — has `class="expanded"` by default. Already handles `expanded`/`collapsed` via `toggleTerminal()`. S02 adds a third state via a CSS class `maximized` for the full-viewport overlay.

- `#terminal-bar` (line ~550) — has `onclick="toggleTerminal()"` inline. Contains `#terminal-label` span and `#terminal-toggle` button. S02 adds a mode badge and maximize button inside this bar, and removes the inline `onclick` in favour of an event listener (to coexist with keyboard handling without confusion).

- `#terminal-wrap` (line ~554) — contains `#terminal-empty-state` and `#terminal` iframe. The focus-trap div slots in here, positioned absolutely over the iframe.

- `#terminal` iframe (line ~556) — `src=""` initially; loaded with ttyd URL when session is opened. `style="display:none"` until session active.

- `document.addEventListener('keydown', ...)` (line ~1436) — currently handles `Escape` for modal close only. S02 extends this handler (or registers a separate one) to handle tilde and double-ESC. **Modal Escape must remain highest priority.**

- `openSession(shortName)` (line ~815) — already ensures terminal is expanded when a session opens. S02 must also focus the focus-trap div here when in CMD mode.

- CSS stacking: `#modal-overlay` is `z-index: 1000`. Maximize overlay must be `z-index: 950` (below modal so modal still works on top of a maximized terminal).

## Constraints

- **No Go changes** — the roadmap boundary map explicitly states "S02 → (nothing downstream). Self-contained terminal UX feature."
- **No external JS libraries** — project is CDN-free (D009). Everything inline.
- **ttyd version 1.7.7** at `localhost:7681`, proxied at `/ttyd*` via Caddy. The `header -X-Frame-Options` directive is already removed in the Caddyfile — iframe embedding already works. No changes to Caddy or ttyd required.
- **iframe isolation** — `document.keydown` does NOT fire in the parent when the iframe has focus. This is a browser security constraint. The focus-trap approach is the only viable workaround without postMessage (which would require ttyd modification).
- **CSS maximize, not browser fullscreen API** — the roadmap explicitly requires a CSS overlay approach (fixed position, full viewport) NOT `element.requestFullscreen()`. This keeps the app chrome visible and avoids the browser's fullscreen overlay UI.
- **Double-ESC timing window** — 400ms is specified in the roadmap notes. This matches human reaction time for intentional double-key without being so tight that accidental double fires.
- **Tilde key**: Use `e.code === 'Backquote'` for layout-independence (physical key, not character). Check `!e.shiftKey && !e.ctrlKey && !e.altKey && !e.metaKey` to avoid capturing `~` (which requires shift on US keyboard). Wait — `~` IS `Shift+Backquote`. So the toggle should fire on `e.key === '~'` (which implies shift is held) OR on bare backtick `e.key === '\`'`? The roadmap says "tilde key (`e.key === '~'` or `e.code === 'Backquote'` with no modifiers)". This is contradictory since `~` requires Shift on US layout. **Decision needed in planning**: use `e.key === '~'` (catches the actual tilde character regardless of keyboard layout, requires Shift on US) OR `e.code === 'Backquote'` with no modifier check (fires on backtick). The quake-terminal convention is the tilde key — `e.key === '~'` is correct. Accept that Shift is required.
- **Modal-vs-ESC priority**: When `state.modalTaskId !== null`, Escape closes the modal (existing behavior). The mode-flip double-ESC should NOT fire while a modal is open.

## Common Pitfalls

- **Forgetting to focus the trap on mode switch** — if you set `mode = 'CMD'` but don't call `focusTrap.focus()`, the first keypress after switching goes to whatever was previously focused (likely the iframe). Always call `focusTrap.focus()` synchronously after setting CMD mode.

- **Blur event infinite loop** — the focus-trap's `blur → refocus` pattern can create an infinite loop if the refocus itself causes another blur. Guard with `if (state.termMode === 'CMD')` inside the blur handler. Also, `focus()` is synchronous — the blur fires immediately when the iframe steals focus, but `focusTrap.focus()` should pull it back without re-triggering blur on the trap.

- **Maximize vs. flex layout** — the existing layout uses flexbox (`#main` is `display: flex; flex-direction: column`). A `position: fixed; inset: 0` maximize overlay breaks OUT of the flex layout entirely, which is correct and desired. Don't fight flex — use fixed positioning.

- **Double-ESC fires across modal open/close** — if the user closes the modal with ESC and then immediately presses ESC again, the second ESC could trigger mode flip. Guard: only start the double-ESC detection if no modal is open.

- **`toggleTerminal()` is inline onclick** — the terminal bar has `onclick="toggleTerminal()"` directly on the HTML element. This function is defined later in the script. When adding keyboard shortcuts, don't duplicate logic — have both the onclick and the keyboard handler call the same `toggleTerminal()` function.

- **CSS class conflict on maximize exit** — when exiting maximize with double-ESC, the terminal must return to its previous state (expanded or collapsed, not always expanded). Store `state.preMaximizeExpanded` before entering maximize mode.

- **Focus trap in empty terminal state** — if no session is loaded, the `#terminal-empty-state` div is showing and the iframe is `display:none`. The focus-trap should still be present (positioned over the terminal-wrap area), but clicking the empty state shouldn't accidentally cause issues. Make sure the focus-trap covers `#terminal-wrap` not just the iframe.

- **The `~` tilde requires Shift on US QWERTY** — `e.key === '~'` fires when Shift+Backquote is pressed. `e.key === '\`'` fires on bare Backquote. The quake-convention tilde requires checking `e.key === '~'`. Don't check `!e.shiftKey` or you'll never get it.

## Open Risks

- **Focus-trap blur-refocus timing** — in some browsers, `focus()` called in a `blur` handler can be unreliable or race with browser's own focus management. If this proves flaky in practice, fallback: in CMD mode, set `pointer-events: none` on the iframe itself instead of relying on blur-refocus. This is a stronger guarantee but prevents scrolling the terminal with the mouse in CMD mode.

- **ttyd postMessage** — ttyd 1.7.7 may support a postMessage interface for sending input. If so, a cleaner TERM mode implementation could use postMessage instead of removing the focus-trap. Not investigated — not needed for this slice.

- **CSS transition smoothness** — the existing `expanded`/`collapsed` toggle has no CSS transition defined (it's an instant show/hide). Adding `transition: flex 0.2s ease` or `transition: max-height 0.2s ease` requires knowing the explicit height to transition TO, which is tricky with flex. Use `max-height` with a large upper bound, or accept instant toggle and add a slide animation only on the maximize/restore path where dimensions are known (`100vh` → previous height).

- **Maximize + scroll position** — when maximizing, the iframe's scroll position is preserved (it's just repositioned, not recreated). When restoring, same. No risk here, just confirming.

## Skills Discovered

| Technology | Skill | Status |
|------------|-------|--------|
| Vanilla JS / HTML | none needed | n/a — no framework |
| CSS (focus, z-index) | none needed | n/a — standard CSS |

## Sources

- iframe focus isolation: standard browser security model — confirmed by roadmap notes (S02 implementation strategy section)
- ttyd version confirmed: `ttyd --version` → 1.7.7 installed at `/usr/bin/ttyd`
- Caddy config: `/home/elendal/IdeaProjects/infra/Caddyfile` — `handle /ttyd*` with `header -X-Frame-Options` removed, confirming iframe works
- Existing code: `web/index.html` — full audit of terminal area, state object, keyboard handler, modal z-index
- S01 forward intelligence: S01-SUMMARY.md — confirms all tests pass, no backend changes needed for S02
