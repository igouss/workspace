---
estimated_steps: 5
estimated_files: 3
---

# T03: Drag-resize handle + final E2E gate

**Slice:** S04 — Image Paste + Subtask Instructions + Panel Polish
**Milestone:** M004

## Description

Adds a draggable resize handle between the kanban area and bottom panel, letting users adjust panel height. The current `max-height: 400px` hard constraint on `#panel-chat-wrap` is removed — height is now driven by a JS signal. This is purely CSS + mouse events in App.tsx and App.css, with `bottomPanelHeight` signal added to `state.ts`. This task also runs the final E2E gate: 16/16 must be green.

## Steps

1. **Add `bottomPanelHeight` signal to `web/src/state.ts`**:
   ```typescript
   export const bottomPanelHeight = signal<number>(300);
   ```
   Add it after the `bottomPanelTab` signal (around line 20). No other state.ts changes needed.

2. **Add resize handle and wire signal in `web/src/components/App.tsx`**:
   - Import `bottomPanelHeight` from `../state`
   - Add `<div class="panel-resize-handle" onMouseDown={handleResizeMouseDown} />` between `#kanban-area` and `#bottom-panel`. This div must be a direct sibling — placed immediately after the kanban content closes and before `#bottom-panel`.
   - Add `handleResizeMouseDown` function:
     ```typescript
     function handleResizeMouseDown(e: MouseEvent) {
       e.preventDefault();
       const startY = e.clientY;
       const startH = bottomPanelHeight.value;
       function onMove(ev: MouseEvent) {
         const delta = startY - ev.clientY; // drag up = bigger panel
         bottomPanelHeight.value = Math.max(100, Math.min(800, startH + delta));
       }
       function onUp() {
         document.removeEventListener('mousemove', onMove);
         document.removeEventListener('mouseup', onUp);
       }
       document.addEventListener('mousemove', onMove);
       document.addEventListener('mouseup', onUp);
     }
     ```
   - Apply `bottomPanelHeight.value` as inline style on `#bottom-panel`:
     ```tsx
     <div id="bottom-panel" style={{ height: `${bottomPanelHeight.value}px` }}>
     ```
   - **Important**: `bottomPanelHeight.value` must be read inside the JSX render path so Preact tracks the signal dependency. If it's only read inside the event handler, the panel won't update on drag.

3. **Update `web/src/components/App.css`**:
   - Add `.panel-resize-handle` styles:
     ```css
     .panel-resize-handle {
       height: 4px;
       background: var(--border, #333);
       cursor: ns-resize;
       position: relative;
       z-index: 10;
       flex-shrink: 0;
       transition: background 0.15s;
     }
     .panel-resize-handle:hover {
       background: var(--accent, #7aa2f7);
     }
     ```
   - Remove `max-height: 400px` from `#panel-chat-wrap` (replace with just `overflow-y: auto`):
     ```css
     #panel-chat-wrap {
       display: flex;
       flex-direction: column;
       flex: 1;
       min-height: 0;
       overflow-y: auto;
     }
     ```
   - Remove or update `min-height: 200px` on `#panel-chat-wrap` to `min-height: 0` since height is now controlled by the parent `#bottom-panel`

4. **Verify build**: `npm --prefix web run build` from the working directory exits 0, zero warnings. TypeScript must accept `style={{ height: ... }}` as JSX intrinsic prop.

5. **Run final E2E gate**: `npm --prefix web run e2e` from the working directory — must report 16 passed, 0 failed. If any test fails, diagnose and fix before marking done.

## Must-Haves

- [ ] `bottomPanelHeight = signal<number>(300)` in `state.ts`
- [ ] `<div class="panel-resize-handle">` between kanban and `#bottom-panel` in App.tsx
- [ ] `mousedown` → `document.addEventListener('mousemove', ...)` + `document.addEventListener('mouseup', ...)`
- [ ] `mouseup` handler removes both `mousemove` and `mouseup` listeners (no zombie listeners)
- [ ] `#bottom-panel` height driven by `bottomPanelHeight.value` inline style
- [ ] Drag up increases panel height; drag down decreases; clamped to `[100, 800]` px
- [ ] `max-height: 400px` removed from `#panel-chat-wrap` in App.css
- [ ] `npm --prefix web run build` exits 0, zero warnings
- [ ] `npm --prefix web run e2e` reports 16/16 passed

## Verification

- `cd /home/elendal/IdeaProjects/workspace/.gsd/worktrees/M004 && npm --prefix web run build` exits 0
- `cd /home/elendal/IdeaProjects/workspace/.gsd/worktrees/M004 && npm --prefix web run e2e` — 16 passed

## Inputs

- `web/src/state.ts` — add `bottomPanelHeight` after `bottomPanelTab` signal (~line 20)
- `web/src/components/App.tsx` — current `#bottom-panel` div (in JSX); the kanban content closes before it; import `bottomPanelHeight` from state
- `web/src/components/App.css` — `#panel-chat-wrap` rule currently at line ~44 with `max-height: 400px` and `min-height: 200px` — both must change

## Expected Output

- `web/src/state.ts` — `bottomPanelHeight` signal exported
- `web/src/components/App.tsx` — resize handle div + mouse handlers + inline style on `#bottom-panel`
- `web/src/components/App.css` — `.panel-resize-handle` styles; `#panel-chat-wrap` without hard max-height
