const segmenter =
  typeof Intl.Segmenter === 'function'
    ? new Intl.Segmenter(undefined, { granularity: 'sentence' })
    : null;
const blockSelector = 'p,div,li,dt,dd,h1,h2,h3,h4,h5,h6,blockquote,pre,td,th,figcaption,section';

interface SpeechSentence {
  text: string;
  spans: HTMLElement[];
}

// Group adjacent inline nodes before segmentation so an emphasized word or a
// link in the middle of a sentence does not create a separate utterance.
function textBlocks(root: HTMLElement, translationOnly: boolean): Text[][] {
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
  const blocks: Text[][] = [];
  let block: Element | null = null;
  for (let node = walker.nextNode(); node; node = walker.nextNode()) {
    if (node.nodeName === 'BR') block = null;
    if (!(node instanceof Text)) continue;
    const parent = node.parentElement?.closest(blockSelector) ?? root;
    if (parent !== block) {
      block = parent;
      blocks.push([]);
    }
    blocks[blocks.length - 1].push(node);
  }
  return blocks;
}

function splitSentences(text: string) {
  if (segmenter) return Array.from(segmenter.segment(text), (part) => part.segment);
  return text.match(/.+?(?:[。！？!?]+|\.+(?=\s|$)|$)/gu) ?? [];
}

// Only wrap text nodes in the sanitized body. Leave links, images, inline
// formatting and their existing event listeners in place.
function markBlock(nodes: Text[], sentences: SpeechSentence[]) {
  const text = nodes.map((node) => node.data).join('');
  if (!text.trim()) return;
  let nodeIndex = 0;
  let nodeStart = 0;
  let offset = 0;
  // Replace layout whitespace one code unit at a time to preserve DOM offsets.
  for (const part of splitSentences(text.replace(/\s/g, ' '))) {
    const start = offset + part.length - part.trimStart().length;
    const end = offset + part.trimEnd().length;
    offset += part.length;
    if (end <= start) continue;
    const sentence: SpeechSentence = { text: part.trim().replace(/ +/g, ' '), spans: [] };
    while (nodeIndex < nodes.length && nodeStart < end) {
      const node = nodes[nodeIndex];
      const nodeEnd = nodeStart + node.length;
      if (nodeEnd > start) {
        const from = Math.max(0, start - nodeStart);
        const to = Math.min(node.length, end - nodeStart);
        if (to < node.length) nodes[nodeIndex] = node.splitText(to);
        const content = from ? node.splitText(from) : node;
        const span = document.createElement('span');
        span.dataset.speechSentence = String(sentences.length);
        content.replaceWith(span);
        span.append(content);
        sentence.spans.push(span);
      }
      if (nodeEnd <= end) nodeIndex++;
      nodeStart = Math.min(nodeEnd, end);
    }
    sentences.push(sentence);
  }
}

export function prepareArticleSpeech(
  root: HTMLElement,
  translationOnly: boolean,
  seek: (index: number) => void
) {
  const sentences: SpeechSentence[] = [];
  for (const nodes of textBlocks(root, translationOnly)) markBlock(nodes, sentences);
  let active: SpeechSentence | undefined;

  function click(event: MouseEvent) {
    const target = event.target;
    if (
      !(target instanceof Element) ||
      event.defaultPrevented ||
      event.button !== 0 ||
      event.ctrlKey ||
      event.metaKey ||
      event.altKey ||
      event.shiftKey ||
      target.closest('a,button,input,textarea,select,summary,[role="button"],[contenteditable]') ||
      window.getSelection()?.isCollapsed === false
    )
      return;
    const span = target.closest<HTMLElement>('[data-speech-sentence]');
    if (!span) return;
    const index = Number(span.dataset.speechSentence);
    if (sentences[index]?.spans.includes(span)) seek(index);
  }
  root.addEventListener('click', click);

  function highlight(index: number) {
    if (active === sentences[index]) return;
    active?.spans.forEach((span) => span.removeAttribute('aria-current'));
    active = sentences[index];
    active.spans.forEach((span) => span.setAttribute('aria-current', 'true'));
    const viewport = root.closest<HTMLElement>('[data-article-content]');
    if (!viewport) return;
    const bounds = viewport.getBoundingClientRect();
    const rect = active.spans[0].getBoundingClientRect();
    if (rect.top < bounds.top || rect.bottom > bounds.bottom) {
      viewport.scrollTo({
        top: Math.max(0, viewport.scrollTop + rect.top - bounds.top - bounds.height / 3),
        behavior: window.matchMedia('(prefers-reduced-motion: reduce)').matches
          ? 'instant'
          : 'smooth',
      });
    }
  }

  function dispose() {
    root.removeEventListener('click', click);
    const parents = new Set<Node>();
    for (const { spans } of sentences) {
      for (const span of spans) {
        if (!span.parentNode) continue;
        parents.add(span.parentNode);
        span.replaceWith(...span.childNodes);
      }
    }
    parents.forEach((parent) => parent.normalize());
  }

  return { sentences, highlight, dispose };
}

// Subdivide long sentences for the speech engine without moving the highlight.
export function speechChunks(text: string): string[] {
  const chunks: string[] = [];
  let current = '';
  for (const word of text.split(' ')) {
    if (current && current.length + word.length >= 180) {
      chunks.push(current);
      current = '';
    }
    if (current) current += ' ';
    for (const char of word) {
      if (current.length + char.length > 180) {
        chunks.push(current);
        current = '';
      }
      current += char;
    }
  }
  if (current) chunks.push(current);
  return chunks;
}
