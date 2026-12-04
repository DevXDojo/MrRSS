export interface TocItem {
  id: string;
  text: string;
  depth: number;
  offsetTop: number;
  domIndex: number;
}

export interface HeadingSnapshot {
  level: number;
  offsetTop: number;
  rawText: string;
  translatedText?: string;
  domIndex: number;
}

export interface TocProgressResult {
  activeIndex: number;
  sectionProgress: number;
  articleProgress: number;
}

export function sanitizeHeadingText(text: string): string {
  return text
    .replace(/^\s*#+\s*/, '')
    .replace(/\s+/g, ' ')
    .trim();
}

export function resolveHeadingDisplayText(rawText: string, translatedText = ''): string {
  return sanitizeHeadingText(translatedText) || sanitizeHeadingText(rawText);
}

export function buildTocItems(headings: HeadingSnapshot[], articleId: number): TocItem[] {
  const ancestors: number[] = [];
  const items: TocItem[] = [];
  for (const heading of headings) {
    const text = resolveHeadingDisplayText(heading.rawText, heading.translatedText);
    if (!text) continue;

    while (ancestors.length && ancestors[ancestors.length - 1] >= heading.level) {
      ancestors.pop();
    }
    ancestors.push(heading.level);

    items.push({
      id: `toc-heading-${articleId}-${heading.domIndex}`,
      text,
      depth: ancestors.length - 1,
      offsetTop: Math.max(0, heading.offsetTop),
      domIndex: heading.domIndex,
    });
  }
  return items;
}

export function calcTocProgress(
  scrollTop: number,
  scrollHeight: number,
  clientHeight: number,
  items: TocItem[],
  pointerOffset = 12
): TocProgressResult {
  const maxScrollTop = Math.max(0, scrollHeight - clientHeight);
  const scrollRatio = maxScrollTop > 0 ? Math.max(0, Math.min(1, scrollTop / maxScrollTop)) : 1;
  const articleProgress = Math.round(scrollRatio * 100);
  if (items.length > 0 && maxScrollTop > 0 && scrollTop >= maxScrollTop - 1) {
    return { activeIndex: items.length - 1, sectionProgress: 100, articleProgress: 100 };
  }

  const pointer = scrollTop + pointerOffset;
  let activeIndex = -1;
  for (let index = 0; index < items.length; index++) {
    if (items[index].offsetTop > pointer + 0.5) break;
    activeIndex = index;
  }
  if (activeIndex < 0) return { activeIndex, sectionProgress: 0, articleProgress };

  const start = items[activeIndex].offsetTop;
  const end = items[activeIndex + 1]?.offsetTop ?? scrollHeight;
  const segmentSize = Math.max(1, end - start);
  const sectionProgress = Math.round(Math.max(0, Math.min(1, (pointer - start) / segmentSize)) * 100);
  return { activeIndex, sectionProgress, articleProgress };
}
