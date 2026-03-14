# S04: Frontend v2 — UAT

**Milestone:** M001
**Written:** 2026-03-13

## UAT Type

- UAT mode: live-runtime + human-experience
- Why this mode is sufficient: Drag-and-drop mechanics, modal interaction, live markdown preview, and ttyd iframe loading all require a real browser against a live Go server. Automated assertions can verify API calls and DOM state but cannot substitute for visual verification of drag indicators, markdown rendering, and iframe loading.

## Preconditions

1. Go server running: `go build -o workspace-manager . && ./workspace-manager -port 8080` (or on port 7690 behind Caddy)
2. At least one git repo exists in `~/IdeaProjects/` (any `.git` dir)
3. `~/IdeaProjects/workspace` exists and has `.git` (the "workspace" project must be discoverable)
4. tmux is running or available (`tmux new-session` works)
5. ttyd is running and accessible at `/ttyd/` via the reverse proxy
6. Browser DevTools Network tab open (for API verification)
7. `go test ./...` passes before starting

## Smoke Test

Navigate to `http://localhost:8080/workspace/` (or Caddy URL). Sidebar renders a list of projects. No JS console errors. Click "workspace" — board area shows 4 columns labeled Planning, In Progress, Testing, Done. URL updates to `?project=workspace`.

---

## Test Cases

### 1. Project Switcher Navigation

1. Open `http://localhost:8080/workspace/` with no `?project=` param
2. Verify: sidebar shows list of discovered git projects; board shows "← select a project" empty state
3. Click any project in the sidebar (e.g. "workspace")
4. **Expected:** URL updates to `?project=workspace`; active highlight on that project; 4 kanban columns appear; any existing tasks load; no JS console errors
5. Click a different project
6. **Expected:** URL param changes; active highlight moves; board reloads with that project's tasks
7. Reload the page with `?project=workspace` in the URL
8. **Expected:** "workspace" is pre-selected on load; board renders immediately without requiring a click

### 2. Per-Project Session Panel

1. With project "workspace" active, locate the session panel at the bottom of the sidebar
2. Type a session name (e.g. `my-session`) in the create input; click "New Session"
3. **Expected:** Session appears in the panel list; Network tab shows POST `/workspace/api/projects/workspace/sessions` → 201
4. Click the session name in the list
5. **Expected:** ttyd iframe loads; `document.getElementById('terminal').src` in console contains `workspace_my-session` (slug prefix + underscore + short name)
6. Click the delete (×) button on the session
7. **Expected:** Session removed from list; Network tab shows DELETE `/workspace/api/projects/workspace/sessions/my-session` → 204; iframe src cleared

### 3. Task Board Rendering

1. With project "workspace" active, verify board columns
2. **Expected:** 4 columns: Planning, In Progress, Testing, Done; each shows task count badge
3. If tasks exist, verify cards display: title (truncated at 2 lines if long), label chips (colored), assignee initials badge (if assigned), due date badge (if set)
4. **Expected:** Label chip background matches the label's stored color; text is white or black based on luminance

### 4. Quick-Create Task

1. In the board header, type a task title (e.g. `Test task`) in the quick-create input
2. Select a status (e.g. "Planning") from the status select
3. Click "Add"
4. **Expected:** Network tab shows POST `/workspace/api/projects/workspace/tasks` → 201; new card appears in Planning column

### 5. Within-Column Drag Reorder

1. Ensure at least 2 tasks exist in the same column (create them if needed)
2. Drag a card and drop it above another card in the same column
3. **Expected:** While dragging over a card's top half, a `drag-above` indicator (2px top border, accent color) appears; Network tab shows PATCH `/workspace/api/projects/workspace/tasks/:id/position` → 204; `before_id` is the card you dropped above, `after_id` is null or the card previously above it
4. Drag a card to the bottom of the column (below all others)
5. **Expected:** `drag-below` indicator appears; PATCH fires with `after_id` = last card's ID, `before_id` = null
6. Reload the page
7. **Expected:** Cards remain in the new order (position persisted)

### 6. Cross-Column Drag (Status Change)

1. Drag a task card from Planning column and drop it onto the In Progress column
2. **Expected:** Network tab shows PUT `/workspace/api/projects/workspace/tasks/:id` with body `{"status":"in_progress"}`; card moves to In Progress column; NO PATCH call fires
3. Verify Network tab: only one PUT, no PATCH for cross-column drops

### 7. Card Detail Modal — Basic Fields

1. Click on a task card (not on the Send or Delete buttons)
2. **Expected:** Modal overlay opens; title input populated with task title; status select shows current status; description textarea contains existing description (if any)
3. Edit the title to something new
4. Click "Save"
5. **Expected:** Network tab shows PUT `/workspace/api/projects/workspace/tasks/:id` → 200; modal closes; card on board shows new title

### 8. Live Markdown Preview

1. Open a card modal (or create a task and open it)
2. In the description textarea, type:
   ```
   # My Header

   **bold text** and *italic text*

   - item one
   - item two

   `inline code`

   ```code block```
   ```
3. **Expected:** Preview pane updates in real-time as you type; shows rendered h1, bold, italic, unordered list, inline code, code block — no raw markdown syntax visible in preview
4. **Expected (S04 proof risk retired):** Bold text renders as `<strong>`, italic as `<em>`, list items in `<ul>`, code in `<code>` — all 6 markdown patterns confirmed

### 9. XSS Safety in Markdown Renderer

1. Open card modal; type `<script>alert("xss")</script>**bold**` in description
2. **Expected:** Preview shows `&lt;script&gt;alert(&quot;xss&quot;)&lt;/script&gt;` (escaped) followed by rendered **bold**; no alert dialog; no raw `<script>` tag in preview DOM

### 10. Assignee Picker

1. Open card modal
2. Click the assignee select dropdown
3. **Expected:** List includes "Unassigned" and all users from `GET /workspace/api/users`
4. Select a user; click Save
5. **Expected:** PUT fires with `assignee_id` set to the user's ID; card on board shows assignee initials badge
6. Re-open modal; **Expected:** Assignee select shows the saved user
7. Select "Unassigned"; click Save; **Expected:** `assignee_id: null` in PUT body; initials badge removed from card

### 11. Label Assignment in Modal

1. Open card modal; find the Labels section
2. **Expected:** All labels for the project shown as chips with colored dots; currently assigned labels have checkboxes checked
3. Check a label; click Save
4. **Expected:** PUT fires with `label_ids: [id]` array; card on board shows colored label chip
5. Uncheck all labels; click Save
6. **Expected:** PUT fires with `label_ids: []` (empty array, not null); label chips removed from card
7. Re-open modal; **Expected:** All label checkboxes are unchecked

### 12. Create New Label in Modal

1. Open card modal; scroll to the new-label form (name input + color picker + Add button)
2. Type a label name (e.g. `feature`), optionally change the color, click Add
3. **Expected:** Network tab shows POST `/workspace/api/projects/workspace/labels` → 201; label chip appears in the chip list immediately; title/status/description fields in modal are unchanged
4. Attempt to create a label with the same name again
5. **Expected:** Network tab shows POST → 409; inline error "label already exists" appears briefly; no modal close

### 13. Due Date in Modal

1. Open card modal; set a due date using the date input
2. Click Save
3. **Expected:** PUT fires with `due_date` set; card on board shows orange due date badge with the date

### 14. Delete Task from Modal

1. Open card modal for any task
2. Click "Delete"
3. **Expected:** Network tab shows DELETE `/workspace/api/projects/workspace/tasks/:id` → 204; modal closes; card removed from board

### 15. Modal Close — Escape Key and Overlay Click

1. Open card modal
2. Press Escape key
3. **Expected:** Modal closes; `document.getElementById('modal-overlay').style.display` = `'none'`
4. Re-open modal; click the dark backdrop outside the modal panel
5. **Expected:** Modal closes

---

## Edge Cases

### Drag to Empty Column

1. Create a task in Planning. Drag it to Done column (which is empty).
2. **Expected:** Column shows `.drag-over` outline during hover; DROP fires PUT with `status:"done"`; task appears in Done column; no PATCH fires

### Switch Project While Modal Open

1. Open a card modal; then click a different project in the sidebar
2. **Expected:** Modal closes (or state resets); new project board loads; no stale modal data visible

### No Sessions Selected — Send Button

1. Ensure no session is currently selected (no ttyd iframe active)
2. **Expected:** Send button on task cards is visible but disabled (or hidden); clicking it does not fire a POST

### SSE Stub — 404 Silent Consume

1. Open DevTools Console; select project "workspace"
2. **Expected:** Console shows no errors from `/workspace/api/projects/workspace/events` returning 404; the SSE connection is silently closed

### Reload with Project in URL

1. Navigate to `http://localhost:8080/workspace/?project=workspace`
2. **Expected:** Page loads with workspace selected; board renders; no "select a project" empty state flash

---

## Failure Signals

- JS console errors on load → broken API wiring or missing state initialization
- `PATCH .../position` fires on cross-column drop → stopPropagation is broken in card.drop
- Both PATCH and PUT fire for the same drag → double-fire bug; drag event handler deduplication broken
- `label_ids: null` in PUT body → modal save is not coercing null to `[]`; D018 violated
- Cards show no label chips despite labels being assigned → renderBoard() not reading task.labels correctly
- Assignee badge shows wrong initials → slug or name derivation logic off
- Markdown preview doesn't update → textarea input listener not registered (clone/replaceChild broke)
- Modal fields blank on open → openModal() not reading from state.tasks correctly
- Session ttyd URL has wrong slug → slug() in JS diverged from serverSlug() in Go

---

## Requirements Proved By This UAT

- R001 (Project Workspace Switching) — project switcher navigates between repos, URL param drives state, board scoped per project
- R002 (Per-Project Kanban Board) — tasks scoped to project; all CRUD flows work in browser; isolation verified
- R003 (Per-Project Terminal Sessions) — session CRUD panel functional; ttyd iframe loads with correct namespaced slug
- R006 (Card Detail Modal) — full modal flow with all fields, markdown preview, save, delete
- R007 (Drag Reorder Within Columns) — within-column PATCH fires with correct before_id/after_id; order persists
- R008 (Card Labels / Tags) — label create/assign/clear all work; 409 duplicate handled; chips render on cards
- R009 (SQLite Persistence) — implicitly proved: all saved data survives page reload (board re-fetches from SQLite)

## Not Proven By This UAT

- R010 (Real-Time Board Updates) — SSE broker not live until S05; stub only silently closes on error
- R004 (Multi-User Support) — UAT is single-browser; concurrent multi-user write contention not exercised here
- R005 (User Auto-Provisioning) — requires Tailscale header injection; tested in S01 contract tests

## Notes for Tester

- The server binary must be rebuilt after any `web/index.html` edit (`go build -o workspace-manager .`) — `//go:embed` compiles the HTML into the binary at build time; the browser will serve stale HTML if you skip the rebuild.
- Caddyfile auth is currently **disabled** for `/workspace*` and `/ttyd*` (D020). Re-enable before testing on tailnet with real Tailscale headers.
- The SSE 404 in DevTools Network tab is expected and intentional — S05 will add the `/events` route.
- For drag-and-drop testing, slow drags work better than fast ones in automated contexts; real browser interaction is the authoritative test.
- If the board shows no projects, verify `~/IdeaProjects/` exists and contains at least one directory with a `.git` folder.
- `state` is globally accessible in the browser console — use `state.tasks`, `state.labels`, `state.users` to inspect live data without curl.
