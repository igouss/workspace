---
id: T03
parent: S04
milestone: M004
provides:
  - bottomPanelHeight signal in state.ts (exported, drives #bottom-panel height)
  - panel-resize-handle div in App.tsx with mousedown→mousemove→mouseup + cleanup
  - inline style height on #bottom-panel wired to signal
key_files:
  - web/src/state.ts
  - web/src/components/App.tsx
  - web/src/components/App.css
key_decisions:
  - D080: bottomPanelHeight.value read in JSX render path so Preact establishes subscription
patterns_established:
  - Drag resize: mousedown captures startY+startH, document-level mousemove/mouseup listeners, mouseup removes both (no zombie listeners)
observability_surfaces:
  - Browser console: `bottomPanelHeight.value` → current height in px
  - DOM: `document.getElementById('bottom-panel').style.height` → confirms signal-driven inline style
  - DOM: `document.querySelector('.panel-resize-handle')` → confirms handle present; computed cursor = ns-resize
duration: ~10m
verification_result: passed
completed_at: 2026-03-16
blocker_discovered: false
---

# T03: Drag-resize handle + final E2E gate

**Added draggable resize handle between kanban and bottom panel with `bottomPanelHeight` signal; 16/16 E2E tests pass.**

## What Happened

Three files changed, exactly as the plan specified:

1. **state.ts**: Added `export const bottomPanelHeight = signal<number>(300)` after `bottomPanelTab`.

2. **App.tsx**: Imported `bottomPanelHeight`; added `handleResizeMouseDown` function that captures `startY`/`startH` on mousedown, registers `document.addEventListener('mousemove', onMove)` and `document.addEventListener('mouseup', onUp)`, updates `bottomPanelHeight.value = Math.max(100, Math.min(800, startH + delta))` on move, and removes both listeners on mouseup. Inserted `<div class="panel-resize-handle" onMouseDown={handleResizeMouseDown} />` between `<GSDViewer />` and `<div id="bottom-panel">`. Applied `style={{ height: \`${bottomPanelHeight.value}px\` }}` on `#bottom-panel` so Preact tracks the signal dependency during render (D080).

3. **App.css**: Added `.panel-resize-handle` block (4px height, `ns-resize` cursor, hover accent color). Replaced `#panel-chat-wrap` rule — removed `min-height: 200px` and `max-height: 400px`, replaced with `flex: 1; min-height: 0; overflow-y: auto`.

## Verification

- `npm --prefix web run build` → exits 0, zero warnings (47 modules, 2.38s)
- `npm --prefix web run e2e` → **16 passed** (9.7s), 0 failed

## Diagnostics

Inspect at runtime:
- `bottomPanelHeight.value` in browser console → current signal value in px
- `document.getElementById('bottom-panel').style.height` → confirms inline style is applied
- `document.querySelector('.panel-resize-handle')` → returns the handle div; `getComputedStyle(el).cursor === 'ns-resize'`

## Deviations

None. Plan followed exactly.

## Known Issues

None.

## Files Created/Modified

- `web/src/state.ts` — added `bottomPanelHeight = signal<number>(300)` export
- `web/src/components/App.tsx` — added `handleResizeMouseDown`, resize handle div, inline style on `#bottom-panel`, imported `bottomPanelHeight`
- `web/src/components/App.css` — added `.panel-resize-handle` styles; removed `max-height`/`min-height` from `#panel-chat-wrap`
