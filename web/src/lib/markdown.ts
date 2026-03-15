import { marked } from 'marked';
import DOMPurify from 'dompurify';

// Configure marked with GFM (tables, task lists, strikethrough)
marked.use({
  gfm: true,
  breaks: true,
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
