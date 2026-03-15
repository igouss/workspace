import { marked } from 'marked';

// Configure marked with GFM (tables, task lists, strikethrough)
marked.setOptions({
  gfm: true,
  breaks: true,
});

/**
 * Render markdown to HTML using marked (GFM-flavored).
 * Handles: standard markdown + GitHub tables + task checkboxes + strikethrough.
 * Used for both task descriptions and GSD file content.
 */
export function renderMarkdown(text: string): string {
  if (!text) return '';
  // marked.parse is synchronous when no async extensions are used
  return marked.parse(text) as string;
}
