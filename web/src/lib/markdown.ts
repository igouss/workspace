/**
 * XSS-safe micro markdown renderer.
 * Ported from e39df8e:web/index.html lines 1546–1567, extended with ordered lists.
 *
 * Order matters:
 *  1. Escape raw HTML first (XSS guard)
 *  2. Fenced code blocks (before inline code to avoid double-processing)
 *  3. Inline code
 *  4. Headers (H3 before H2 before H1 to avoid partial matches)
 *  5. Bold before italic (** before *)
 *  6. Lists (ordered then unordered — both share <li>)
 *  7. Paragraphs last
 */
export function renderMarkdown(text: string): string {
  if (!text) return '';

  // 1. Escape HTML to prevent XSS
  let html = text
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;');

  // 2. Fenced code blocks (before inline code)
  html = html.replace(/```([\s\S]*?)```/g, (_, code: string) =>
    '<pre><code>' + code.trim() + '</code></pre>'
  );

  // 3. Inline code
  html = html.replace(/`([^`]+)`/g, '<code>$1</code>');

  // 4. Headers (H3 first to avoid ## matching H3)
  html = html.replace(/^### (.+)$/gm, '<h3>$1</h3>');
  html = html.replace(/^## (.+)$/gm, '<h2>$1</h2>');
  html = html.replace(/^# (.+)$/gm, '<h1>$1</h1>');

  // 5. Bold / italic
  html = html.replace(/\*\*(.+?)\*\*/g, '<strong>$1</strong>');
  html = html.replace(/\*(.+?)\*/g, '<em>$1</em>');

  // 6. Ordered lists (1. 2. 3. etc) — convert to <li> then wrap in <ol>
  html = html.replace(/^\d+\. (.+)$/gm, '<li>$1</li>');
  html = html.replace(/(<li>(?:.*?)<\/li>(?:\n<li>(?:.*?)<\/li>)*)/g, '<ol>$1</ol>');

  // 7. Unordered lists (- item) — convert to <li> then wrap in <ul>
  html = html.replace(/^- (.+)$/gm, '<li>$1</li>');
  html = html.replace(/(<li>(?:.*?)<\/li>(?:\n<li>(?:.*?)<\/li>)*)/g, '<ul>$1</ul>');

  // 8. Paragraphs
  html = html.replace(/\n\n+/g, '</p><p>');

  return '<p>' + html + '</p>';
}
