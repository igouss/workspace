import { marked } from 'marked';
import DOMPurify from 'dompurify';

// Configure marked with GFM (tables, task lists, strikethrough)
marked.use({
  gfm: true,
  breaks: true,
});

// Override code block renderer: delegate diff/patch blocks to renderDiff,
// fall through to marked's default renderer for all other languages.
marked.use({
  renderer: {
    code({ text, lang }: { text: string; lang?: string; escaped?: boolean }): string | false {
      if (lang === 'diff' || lang === 'patch') return renderDiff(text);
      return false; // fall through to default renderer
    },
  },
});

/**
 * Render markdown to sanitized HTML using marked (GFM-flavored) + DOMPurify.
 * Handles: standard markdown + GitHub tables + task checkboxes + strikethrough.
 * DOMPurify strips any injected <script>, event handlers, and other XSS vectors.
 * Used for both task descriptions and GSD file content.
 */
export function renderMarkdown(text: string): string {
  if (!text) return '';
  // marked.parse is synchronous when no async extensions are used
  const raw = marked.parse(text) as string;
  return DOMPurify.sanitize(raw);
}

/**
 * Render a unified diff block as HTML with syntax-highlighted lines.
 * Lines are tagged with CSS classes:
 *   .diff-header  — +++ / --- file header lines
 *   .diff-added   — + added lines (green)
 *   .diff-removed — - removed lines (red)
 *   .diff-hunk    — @@ hunk headers (blue)
 *   plain span    — context lines
 *
 * Called by the marked code renderer override for lang=diff or lang=patch.
 * Output is wrapped in <pre class="diff-block"> for monospace rendering.
 */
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
