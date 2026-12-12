// Walk only the rendered, sanitized article or summary. Never parse the raw feed
// again or include controls, hidden sources, or both versions of a translation.
export function speechText(root: HTMLElement, translationOnly = false): string {
  const omit = [
    'script, style, noscript, iframe, audio, video, button, select, textarea, [hidden], [aria-hidden="true"]',
    translationOnly ? '.translation-source, .translation-source-content' : '.translation-text',
  ].join(', ');
  const walker = document.createTreeWalker(root, NodeFilter.SHOW_ELEMENT | NodeFilter.SHOW_TEXT, {
    acceptNode: (node) =>
      node instanceof Element && node.matches(omit)
        ? NodeFilter.FILTER_REJECT
        : NodeFilter.FILTER_ACCEPT,
  });
  const parts: string[] = [];
  for (let node = walker.nextNode(); node; node = walker.nextNode()) {
    if (node.nodeType === Node.TEXT_NODE) parts.push(node.nodeValue || '');
    else if (/^(P|DIV|H[1-6]|BR|LI|BLOCKQUOTE|PRE|TD|TH|FIGCAPTION)$/.test(node.nodeName))
      parts.push('\n');
  }
  return parts.join('').trim();
}

// Keep utterances short for engines with length limits and for changes to rate
// or voice. Prefer sentence and word boundaries, including unspaced CJK text.
export function speechChunks(text: string): string[] {
  const chunks: string[] = [];
  for (const paragraph of text.split(/\n+/)) {
    let current = '';
    for (const word of paragraph.trim().split(/\s+/)) {
      if (current && current.length + word.length >= 180) {
        chunks.push(current);
        current = '';
      }
      if (current) current += ' ';
      for (const char of word) {
        current += char;
        if (current.length >= 180 || /[。！？]/.test(char)) {
          chunks.push(current);
          current = '';
        }
      }
      if (/[.!?]$/.test(current)) {
        chunks.push(current);
        current = '';
      }
    }
    if (current) chunks.push(current);
  }
  return chunks;
}
