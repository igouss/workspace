---
id: T01
parent: S04
milestone: M003
provides:
  - Full TaskModal component with all E2E-required fields and save/delete/close wiring
  - LabelManager with checkbox chips, create form, and 409 duplicate error handling
  - SubtaskPanel with subtask list, parent picker (cycle guard), and add-subtask two-step POST+PUT
  - api.ts getGSDFile fix (returns .content from JSON), startAgent, abortAgent
  - state.ts agentRunning and agentLogLines signals
key_files:
  - web/src/components/TaskModal.tsx
  - web/src/components/LabelManager.tsx
  - web/src/components/SubtaskPanel.tsx
  - web/src/components/App.tsx
  - web/src/api.ts
  - web/src/state.ts
key_decisions:
  - "#modal-overlay always in DOM (display:none vs conditional render) — E2E toBeHidden() requires element to exist"
  - "LabelManager task prop removed — selectedLabelIds passed from TaskModal as controlled state"
  - "SubtaskPanel receives parentId/onParentChange props from TaskModal so D032 diff-on-save lives in one place"
patterns_established:
  - "Modal form state: useState for all fields; useEffect on task?.id to repopulate on open"
  - "LabelManager is stateless re: which labels exist — reads labels.value signal directly"
  - "Signal replace-not-mutate: agentRunning.value = new Set([...agentRunning.value, id])"
observability_surfaces:
  - "document.getElementById('modal-overlay').style.display — 'flex'=open, 'none'=closed"
  - "document.getElementById('label-error') — visible for 3s on 409 duplicate label POST"
  - "npm run build 2>&1 | grep -E 'error|warning' — zero output = clean"
duration: 25m
verification_result: passed
completed_at: 2026-03-15
blocker_discovered: false
---

# T01: Full TaskModal, LabelManager, SubtaskPanel, and API/state fixes

**Full TaskModal with all E2E fields shipped; 3/3 tests pass; build clean.**

## What Happened

Replaced the read-only modal stub in App.tsx with a proper `TaskModal` component. The stub had `readOnly` on `#modal-title` and no save/delete wiring — three E2E tests failed for that reason.

Key implementation decisions:
- `#modal-overlay` is always rendered in the DOM (not conditionally rendered). `style={{ display: task ? 'flex' : 'none' }}` controls visibility. This is load-bearing: Playwright's `toBeHidden()` checks CSS display state, not DOM presence — the element must exist.
- `LabelManager` takes `selectedLabelIds`/`onLabelsChange` props (controlled), reads `labels.value` signal for the full label list. The `task` prop was removed after ESLint flagged it as unused — the selected IDs come from TaskModal's local state.
- `SubtaskPanel` takes `parentId`/`onParentChange` props so the D032 diff-on-save (original vs current parent_id) lives in TaskModal where `handleSave` is.
- `TaskModal` uses `useState` for all fields and a `useEffect(, [task?.id])` to repopulate when the modal opens for a different task.
- `renderMarkdown` is a local stub (escape + newline-to-br) for now; T03 replaces it with `lib/markdown.ts`.
- `getGSDFile` fixed: `r.text()` → `r.json().then((d) => d.content)` — server wraps content in `{"path":"...","content":"..."}`.
- `startAgent`/`abortAgent` added to api.ts; `agentRunning`/`agentLogLines` signals added to state.ts with replace-not-mutate comments.

## Verification

```bash
cd web && npm run build
# ✓ exits 0, zero output from grep -E 'error|warning'

npx playwright test task-modal-edit.spec.ts task-delete.spec.ts label-create.spec.ts --reporter=line
# 3 passed (3.1s)
```

All 3 target tests passed on first run after the build fix (removed unused `task` prop from LabelManager).

## Diagnostics

- Modal open/closed: `document.getElementById('modal-overlay').style.display` → `flex` / `none`
- Label error: `document.getElementById('label-error')` — appears 3s on duplicate name POST
- Build failures: `npm run build 2>&1 | grep error` — most common issue is unused props flagged by ESLint

## Deviations

- **LabelManager `task` prop removed**: the plan specified `takes task: Task and onLabelsChange props` but `task` was never used (selected IDs come from TaskModal's controlled state). ESLint `no-unused-vars` failed the build. Removed the prop and signature reference — no functional impact.
- **SubtaskPanel prop signature extended**: plan said `takes task: Task prop` only, but parentId/onParentChange were added to support D032 diff-on-save in TaskModal. Strictly a compatible extension.

## Known Issues

- `renderMarkdown` in TaskModal is a stub (HTML escape + br). T03 replaces this with the real `lib/markdown.ts` XSS-safe renderer.

## Files Created/Modified

- `web/src/components/TaskModal.tsx` — new: full modal, all fields, save/delete/close/Escape, always in DOM
- `web/src/components/LabelManager.tsx` — new: checkbox chips, create form with color picker, 409 error handling
- `web/src/components/SubtaskPanel.tsx` — new: subtask list, parent picker (cycle guard), add-subtask POST+PUT
- `web/src/components/App.tsx` — updated: inline stub removed, TaskModal imported and rendered
- `web/src/api.ts` — updated: getGSDFile returns .content from JSON; startAgent and abortAgent added
- `web/src/state.ts` — updated: agentRunning and agentLogLines signals added with replace-not-mutate comments
