import DOMPurify from 'dompurify';

export function formatArticleExcerpt(html: string, title: string, limit: number): string {
  if (!html) return '';

  const fragment = DOMPurify.sanitize(html.slice(0, 8192), {
    ALLOWED_TAGS: ['p', 'div', 'li', 'br', 'blockquote'],
    ALLOWED_ATTR: [],
    FORBID_TAGS: ['noscript'],
    RETURN_DOM_FRAGMENT: true,
  });
  fragment.querySelectorAll('p, div, li, br, blockquote').forEach((block) => block.after(' '));
  const text = fragment.textContent?.replace(/\s+/g, ' ').trim() ?? '';
  if (text === title.replace(/\s+/g, ' ').trim()) return '';

  const characters = Array.from(text);
  return characters.length > limit ? characters.slice(0, limit).join('').trimEnd() + '…' : text;
}
