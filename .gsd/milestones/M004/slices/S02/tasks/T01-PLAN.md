---
estimated_steps: 5
estimated_files: 3
---

# T01: Types, API additions, and diff renderer

**Slice:** S02 — Chat Panel + History + Rich Rendering
**Milestone:** M004

## Description

Establish the shared type contracts and API functions that every downstream task in S02 depends on, and extend the markdown renderer with unified diff support. Pure logic — no UI components, no signal state. This task is fully self-contained and unblocks T02, T03, and T04.

## Steps

1. **Add `Comment` type to `web/src/types.ts`** — mirrors `db.Comment` JSON shape from S01:
   ```ts
   export interface Comment {
     id: number;
     task_id: number;
     author: string;
     role: string;
     body: string;
     comment_type: 'agent' | 'tool' | 'user';
     created_at: string;
   }
   ```

2. **Add `ChatMessage`, `AgentEvent`, and `RpcCommand` types to `web/src/types.ts`**:
   ```ts
   export interface ChatMessage {
     id: number | string;  // DB id for seeded, Date.now() string for live
     role: 'user' | 'agent' | 'tool' | 'system';
     content: string;
     comment_type: 'agent' | 'tool' | 'user' | 'system';
   }

   // Discriminated union of all WS event types from the server
   export type AgentEvent =
     | { type: 'agent_start' }
     | { type: 'agent_end'; success: boolean }
     | { type: 'message_update'; delta: string }
     | { type: 'message_end'; message: { content: Array<{ type: string; text?: string }> } }
     | { type: 'tool_execution_start'; toolName: string; arguments: Record<string, unknown> }
     | { type: 'tool_execution_end'; toolName: string; isError: boolean }
     | { type: 'extension_ui_request'; id: string; method: 'select' | 'confirm' | 'input' | 'editor'; [key: string]: unknown };

   // Commands sent from the frontend to the server over WS
   export type RpcCommand =
     | { type: 'prompt'; message: string; images?: unknown[] }
     | { type: 'abort' }
     | { type: 'extension_ui_response'; id: string; value?: unknown; confirmed?: boolean; cancelled?: boolean };
   ```

3. **Add `getComments` and `postComment` to `web/src/api.ts`** — import `Comment` from types:
   ```ts
   export function getComments(project: string, taskId: number): Promise<Comment[]> {
     return req<Comment[]>(`${BASE}/projects/${encodeURIComponent(project)}/tasks/${taskId}/comments`);
   }

   export function postComment(
     project: string,
     taskId: number,
     body: string,
     commentType: 'user' | 'agent' | 'tool'
   ): Promise<Comment> {
     return req<Comment>(
       `${BASE}/projects/${encodeURIComponent(project)}/tasks/${taskId}/comments`,
       {
         method: 'POST',
         headers: { 'Content-Type': 'application/json' },
         body: JSON.stringify({ body, comment_type: commentType }),
       }
     );
   }
   ```

4. **Add `renderDiff` and override the `code` renderer in `web/src/lib/markdown.ts`**:

   The `marked` v15 `code` renderer receives a token object, not `(code, lang)` string params. Read the marked v15 API — the `Renderer.code` method receives `{ text, lang, escaped }`. Return a string to override, or `false` to fall through to default.

   Add after the existing `marked.use({ gfm: true, breaks: true })` call:
   ```ts
   marked.use({
     renderer: {
       code({ text, lang }: { text: string; lang?: string; escaped?: boolean }): string | false {
         if (lang === 'diff' || lang === 'patch') return renderDiff(text);
         return false; // fall through to default renderer
       },
     },
   });

   export function renderDiff(code: string): string {
     const lines = code.split('\n').map(line => {
       if (line.startsWith('+++') || line.startsWith('---')) {
         return `<span class="diff-header">${escapeHtml(line)}</span>`;
       } else if (line.startsWith('+')) {
         return `<span class="diff-added">${escapeHtml(line)}</span>`;
       } else if (line.startsWith('-')) {
         return `<span class="diff-removed">${escapeHtml(line)}</span>`;
       } else if (line.startsWith('@@')) {
         return `<span class="diff-hunk">${escapeHtml(line)}</span>`;
       }
       return `<span>${escapeHtml(line)}</span>`;
     });
     return `<pre class="diff-block">${lines.join('\n')}</pre>`;
   }

   function escapeHtml(s: string): string {
     return s.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;');
   }
   ```

   Place `renderDiff` and `escapeHtml` in the file, **after** `renderMarkdown` (they are exported utilities). The `marked.use` renderer override must be called at module load time, **before** any `renderMarkdown()` call — put it right after the first `marked.use({ gfm, breaks })`.

5. **Run build gate**: `cd web && npm run build` — must exit 0 with zero warnings. Fix any TypeScript errors (the `code` renderer signature must match marked's `Renderer` type exactly — check if `lang` is `string | undefined` or just `string` in the installed version).

## Must-Haves

- [ ] `Comment`, `ChatMessage`, `AgentEvent`, `RpcCommand` types in `web/src/types.ts`
- [ ] `getComments` and `postComment` functions in `web/src/api.ts`, typed with `Comment`
- [ ] `renderDiff(code: string): string` exported from `web/src/lib/markdown.ts`
- [ ] `marked.use` renderer override calls `renderDiff` for `lang === 'diff' || lang === 'patch'`
- [ ] `npm run build` exits 0 with zero warnings

## Verification

```bash
cd /home/elendal/IdeaProjects/workspace/.gsd/worktrees/M004/web && npm run build
# Expected: exit 0, no ESLint warnings, no TypeScript errors
```

## Inputs

- `web/src/types.ts` — extend with the four new interfaces/types listed above
- `web/src/api.ts` — add two new functions; import `Comment` from `./types`
- `web/src/lib/markdown.ts` — extend with renderDiff; existing `marked` and `DOMPurify` imports already present
- S01 Summary: `GET /comments` returns `[]Comment` with `comment_type: "agent" | "tool" | "user"` sorted by `created_at ASC`; `POST /comments` body is `{ body, comment_type }`, returns 201 with created Comment

## Expected Output

- `web/src/types.ts` — four new types added: `Comment`, `ChatMessage`, `AgentEvent`, `RpcCommand`
- `web/src/api.ts` — two new exports: `getComments`, `postComment`; `Comment` imported from types
- `web/src/lib/markdown.ts` — `renderDiff` exported; `escapeHtml` defined (non-exported); `marked.use` renderer override for diff/patch blocks

## Observability Impact

This task establishes type contracts and pure-logic utilities — no runtime signals or WS connections. Failure state is exclusively compile-time:

- **TypeScript errors**: if types are wrong, `npm run build` fails with explicit type mismatch messages in the vite/eslint output
- **Diff renderer correctness**: `renderDiff` output is inspectable at runtime via `import { renderDiff } from './lib/markdown'` in browser devtools console — call `renderDiff("- old\n+ new")` and inspect the returned HTML string
- **marked renderer override**: verify the code block override fires by rendering a markdown string containing ` ```diff\n- a\n+ b\n``` ` through `renderMarkdown(...)` in devtools console — output should contain `<pre class="diff-block">` not the default `<pre><code>` wrapper
- **API surface**: `getComments` and `postComment` are testable via `curl /workspace/api/projects/{name}/tasks/{id}/comments` — shape validated by TypeScript at compile time against the `Comment` interface
