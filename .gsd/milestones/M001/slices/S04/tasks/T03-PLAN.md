---
estimated_steps: 10
estimated_files: 1
---

# T03: Card detail modal, markdown renderer, and label management

**Slice:** S04 — Frontend v2
**Milestone:** M001

## Description

Implements the card detail modal (R006) and label management UI (R008). The modal wires to `PUT /tasks/:id` with all fields — title, description, status, assignee, labels, due date. The markdown micro-renderer (~80 lines, inline) provides live preview as the user types. Label creation within the modal handles 409 duplicate gracefully. This task retires the markdown proof risk from the S04 research doc and completes the full browser integration flow required by the milestone.

## Steps

1. Implement `renderMarkdown(md)`:
   ```js
   function renderMarkdown(md) {
     if (!md) return '';
     let html = escapeHtml(md);
     // Code blocks (must run before inline code)
     html = html.replace(/```([\s\S]*?)```/g, (_, code) => '<pre><code>' + code.trim() + '</code></pre>');
     // Inline code
     html = html.replace(/`([^`]+)`/g, '<code>$1</code>');
     // Headers
     html = html.replace(/^### (.+)$/gm, '<h3>$1</h3>');
     html = html.replace(/^## (.+)$/gm, '<h2>$1</h2>');
     html = html.replace(/^# (.+)$/gm, '<h1>$1</h1>');
     // Bold / italic
     html = html.replace(/\*\*(.+?)\*\*/g, '<strong>$1</strong>');
     html = html.replace(/\*(.+?)\*/g, '<em>$1</em>');
     // Unordered lists
     html = html.replace(/^- (.+)$/gm, '<li>$1</li>');
     html = html.replace(/(<li>[\s\S]*?<\/li>)/g, '<ul>$1</ul>');
     // Paragraphs
     html = html.replace(/\n\n+/g, '</p><p>');
     return '<p>' + html + '</p>';
   }
   ```
   Critical: `escapeHtml` runs FIRST on raw `md` input. This prevents XSS via `<script>` in descriptions.

2. Add modal HTML inside `#modal-overlay`:
   ```html
   <div id="modal">
     <div id="modal-header">
       <input id="modal-title" type="text" placeholder="Task title">
       <button id="modal-close" onclick="closeModal()">×</button>
     </div>
     <div id="modal-body">
       <div id="modal-meta">
         <label>Status <select id="modal-status">...</select></label>
         <label>Assignee <select id="modal-assignee"><option value="">Unassigned</option></select></label>
         <label>Due Date <input id="modal-due-date" type="date"></label>
       </div>
       <div id="modal-desc-row">
         <textarea id="modal-desc" placeholder="Description (markdown supported)"></textarea>
         <div id="modal-preview"></div>
       </div>
       <div id="modal-labels">
         <div id="label-chips"></div>
         <div id="new-label-form">
           <input id="new-label-name" placeholder="Label name">
           <input id="new-label-color" type="color" value="#5599aa">
           <button onclick="createLabel()">Add</button>
           <span id="label-error" style="display:none;color:#e55"></span>
         </div>
       </div>
     </div>
     <div id="modal-footer">
       <button id="modal-delete" onclick="deleteFromModal()">Delete</button>
       <button id="modal-save" onclick="saveModal()">Save</button>
     </div>
   </div>
   ```

3. Add `loadUsers()`: fetch `GET /workspace/api/users`. Store `state.users = data`. Call once on init before first `switchProject`.

4. Implement `openModal(taskId)`: Find task in `state.tasks` by id. Store `state.modalTaskId = taskId`. Populate:
   - `#modal-title`.value = task.title
   - `#modal-status`.value = task.status
   - `#modal-due-date`.value = task.due_date || ''
   - Rebuild `#modal-assignee` options from `state.users` with "Unassigned" first; set `.value` = `task.assignee?.id || ''`
   - Render `#modal-preview` with `renderMarkdown(task.description || '')`
   - Wire `#modal-desc` `input` event → `document.getElementById('modal-preview').innerHTML = renderMarkdown(this.value)`
   - `#modal-desc`.value = task.description || ''
   - Render label chips in `#label-chips`: for each label in `state.labels`, render a chip `<label class="label-chip"><input type="checkbox" value="{l.id}"> <span style="background:{l.color}" class="label-dot"></span> {l.name}</label>`; check boxes where label is in `task.labels`
   - Show modal: `document.getElementById('modal-overlay').style.display = 'flex'`

5. Implement `saveModal()`: collect fields:
   ```js
   const title = document.getElementById('modal-title').value.trim();
   const status = document.getElementById('modal-status').value;
   const description = document.getElementById('modal-desc').value;
   const assigneeVal = document.getElementById('modal-assignee').value;
   const assignee_id = assigneeVal ? parseInt(assigneeVal) : null;
   const due_date = document.getElementById('modal-due-date').value || null;
   const checkedBoxes = document.querySelectorAll('#label-chips input[type=checkbox]:checked');
   const label_ids = Array.from(checkedBoxes).map(cb => parseInt(cb.value));
   // Always send label_ids array (never null) — [] clears all labels per D018
   ```
   PUT `/workspace/api/projects/{name}/tasks/{id}` with `{title, description, status, assignee_id, due_date, label_ids}`. On 200: call `loadTasks()`, `closeModal()`. On error: log.

6. Implement `deleteFromModal()`: DELETE `/workspace/api/projects/{name}/tasks/{id}`. On 204: `loadTasks()`, `closeModal()`.

7. Implement `closeModal()`: `document.getElementById('modal-overlay').style.display = 'none'`. Also close on overlay click (but NOT on modal inner div click — use `e.target === overlay` check) and on `keydown` Escape.

8. Implement `createLabel()`: POST `/workspace/api/projects/{name}/labels` with `{name: inputVal, color: colorVal}`. On 201: clear inputs, call `loadLabels()`, then re-render label chips in open modal (call the chips render part of `openModal` logic without resetting other fields). On 409: show `#label-error` "label already exists", hide after 3 seconds. On other error: log.

9. Add modal CSS: `#modal-overlay { position:fixed; inset:0; background:rgba(0,0,0,0.7); display:flex; align-items:center; justify-content:center; z-index:1000; }`. `#modal { background:#252525; border-radius:8px; width:min(720px,95vw); max-height:85vh; overflow-y:auto; padding:24px; display:flex; flex-direction:column; gap:16px; }`. `#modal-desc-row { display:flex; gap:12px; }`. `#modal-desc, #modal-preview { flex:1; min-height:160px; }`. `#modal-desc { background:#1a1a1a; border:1px solid #444; border-radius:4px; color:#e0e0e0; padding:8px; font-family:monospace; resize:vertical; }`. `#modal-preview { background:#1e2a1e; border:1px solid #3a4a3a; border-radius:4px; padding:8px; overflow-y:auto; }`. Label chip styles: `.label-chip { display:inline-flex; align-items:center; gap:6px; padding:3px 8px; border:1px solid #444; border-radius:12px; margin:3px; cursor:pointer; }`. `.label-dot { width:10px; height:10px; border-radius:50%; display:inline-block; }`.

10. Wire `openModal` into card click in T02's renderBoard (replace the `console.log` stub): cards already have click handler calling `openModal(id)`. Confirm T02's card element construction calls `openModal(parseInt(card.dataset.id))` on click (not on button clicks — use `e.target` check to avoid triggering modal from Delete/Send buttons).

## Must-Haves

- [ ] `escapeHtml` runs before any regex in `renderMarkdown` — XSS-safe
- [ ] Markdown renders all 6 patterns: `**bold**`, `*italic*`, `# header`, `- list item`, `` `code` ``, code blocks
- [ ] `label_ids` in PUT body is always an array, never null or absent
- [ ] Assignee select populated from `state.users`; saving with "Unassigned" sends `assignee_id: null`
- [ ] Label chips reflect task's current labels on modal open
- [ ] Creating a new label updates chip list without losing other modal field values
- [ ] 409 duplicate label shows inline error, does not crash
- [ ] Modal close on overlay click and Escape key
- [ ] Delete removes task and closes modal
- [ ] `go test ./...` still green after this task

## Verification

- Open modal for a task with `**bold** and *italic*` in description → preview shows rendered HTML
- Save modal with changed title → card on board shows new title
- Set assignee → card shows assignee badge; re-open modal → assignee select shows same user
- Add a label → chip appears checked; save → card shows label chip
- Clear all labels (uncheck all) → save → re-open modal → no labels checked
- Create a label with duplicate name → inline error "label already exists"
- Delete a task from modal → card disappears from board
- `go test ./...` passes — no Go regressions
- S04 proof risk retired: "Markdown rendering → bold, italic, lists, code blocks rendered in-browser" ✓

## Inputs

- `web/index.html` from T02 — `escapeHtml()`, `state` object, `loadTasks()`, `loadLabels()`, `openModal` stub to replace
- `internal/server/server.go` PUT task handler — `label_ids` pointer semantics (D018): nil=skip, []=clear; must always send array from frontend
- S04-RESEARCH.md markdown renderer spec, modal field list, label_ids nil vs [] pitfall, escapeHtml-first warning

## Expected Output

- `web/index.html` — complete, production-quality single-file app; full browser flow works end-to-end; markdown proof retired; all R006 and R008 requirements delivered
