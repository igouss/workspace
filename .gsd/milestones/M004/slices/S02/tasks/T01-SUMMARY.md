---
id: T01
parent: S02
milestone: M004
provides:
  - Comment, ChatMessage, AgentEvent, RpcCommand types in web/src/types.ts
  - getComments(project, taskId) and postComment(project, taskId, body, commentType) in web/src/api.ts
  - renderDiff(code: string): string exported from web/src/lib/markdown.ts
  - marked.use renderer override routing diff/patch code blocks through renderDiff
key_files:
  - web/src/types.ts
  - web/src/api.ts
  - web/src/lib/markdown.ts
key_decisions:
  - marked v15 RendererObject maps keys to ReturnType<RendererApi[K]> | false — returning false from the code renderer is valid and falls through to default; confirmed in marked.d.ts line 424-426
  - Renderer override uses Tokens.Code signature ({text, lang, escaped}) — not positional string params (v14 API); lang is string | undefined per the Tokens.Code interface
patterns_established:
  - RendererObject override pattern for marked v15 code blocks: return false to fall through, return string to override
observability_surfaces:
  - Compile-time: npm run build exits non-zero on any type mismatch (TypeScript strict mode)
  - Runtime: renderDiff inspectable via browser devtools console — import { renderDiff } from './lib/markdown'; renderDiff("- old\n+ new") returns HTML string with diff-* CSS classes
  - Runtime: marked override verifiable — renderMarkdown("```diff\n- a\n+ b\n```") should return <pre class="diff-block">...</pre> not default <pre><code>
  - API surface: getComments/postComment shape validated by TypeScript against Comment interface at compile time
duration: 15m
verification_result: passed
completed_at: 2026-03-16
blocker_discovered: false
---

# T01: Types, API additions, and diff renderer

**Added four shared types (`Comment`, `ChatMessage`, `AgentEvent`, `RpcCommand`), two API functions (`getComments`, `postComment`), and `renderDiff` with a marked v15 code renderer override — `npm run build` exits 0 with zero warnings.**

## What Happened

Read existing `types.ts`, `api.ts`, and `lib/markdown.ts` first to understand existing patterns.

Checked marked v15 type definitions at `node_modules/marked/lib/marked.d.ts` before writing the renderer override. Key finding: `RendererObject` type is `{ [K in keyof RendererApi]?: (...args) => ReturnType<K> | false }` — returning `false` IS valid and falls through to the default renderer. The `code` method signature is `code({ text, lang, escaped }: Tokens.Code): string`, where `lang` is `string | undefined`.

All three files were modified cleanly:
- `types.ts`: Appended `Comment`, `ChatMessage`, `AgentEvent`, `RpcCommand` after the existing `GSDStructure` interface
- `api.ts`: Added `Comment` to the type import and inserted `getComments` + `postComment` before `startAgent`
- `lib/markdown.ts`: Rewrote to add the `marked.use` renderer override block immediately after the first `marked.use({gfm, breaks})` call, then appended `renderDiff` and `escapeHtml` after `renderMarkdown`

Build ran in 3.6s with zero TypeScript errors and zero ESLint warnings.

## Verification

```
cd web && npm run build
# vite v7.3.1 building client environment for production...
# ✓ 46 modules transformed.
# dist/assets/index-CgRJRWAk.css  21.21 kB
# dist/assets/index-uJCn1Snk.js  112.48 kB
# ✓ built in 2.10s
# Exit: 0
```

All must-haves confirmed:
- ✅ `Comment`, `ChatMessage`, `AgentEvent`, `RpcCommand` in `web/src/types.ts`
- ✅ `getComments` and `postComment` in `web/src/api.ts`, typed with `Comment`
- ✅ `renderDiff(code: string): string` exported from `web/src/lib/markdown.ts`
- ✅ `marked.use` renderer override calls `renderDiff` for `lang === 'diff' || lang === 'patch'`
- ✅ `npm run build` exits 0 with zero warnings

Slice-level checks at T01 completion:
- ✅ Build gate: `npm run build` exits 0
- ⏳ Go tests: no Go changes in T01 (will run at slice end)
- ⏳ E2E: requires full UI integration (T04)
- ⏳ Browser smoke: requires ChatPanel (T03, T04)

## Diagnostics

**Diff renderer**: In browser devtools console after the app loads:
```js
// Verify renderDiff output
const mod = await import('/src/lib/markdown.ts');
mod.renderDiff("--- a/foo\n+++ b/foo\n@@ -1 +1 @@\n-old\n+new");
// Should return: <pre class="diff-block"><span class="diff-header">--- a/foo</span>...
```

**marked override**: `renderMarkdown("```diff\n- old\n+ new\n```")` should return HTML containing `<pre class="diff-block">` not `<pre><code class="language-diff">`.

**API shape**: `curl -sf http://localhost:7691/workspace/api/projects/workspace/tasks/1/comments` returns JSON array conforming to the `Comment` interface (fields: id, task_id, author, role, body, comment_type, created_at).

**TypeScript gate**: Any type mismatch between `Comment` interface and actual server JSON will cause `npm run build` to fail with an explicit TS error pointing to the mismatched field.

## Deviations

None. The marked v15 `RendererObject` type allows `false` return as planned. The `Tokens.Code` signature matched the plan exactly.

## Known Issues

None.

## Files Created/Modified

- `web/src/types.ts` — Added `Comment`, `ChatMessage`, `AgentEvent`, `RpcCommand` interfaces/types
- `web/src/api.ts` — Added `Comment` import; added `getComments` and `postComment` exports
- `web/src/lib/markdown.ts` — Added `marked.use` code renderer override; added exported `renderDiff`; added private `escapeHtml`
- `.gsd/milestones/M004/slices/S02/tasks/T01-PLAN.md` — Added `## Observability Impact` section (pre-flight fix)
- `.gsd/milestones/M004/slices/S02/S02-PLAN.md` — Added failure-path diagnostic check to Verification section (pre-flight fix); marked T01 `[x]`
