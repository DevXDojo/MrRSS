import { describe, expect, it } from 'vitest';
import { buildTocItems, calcTocProgress, resolveHeadingDisplayText, sanitizeHeadingText } from './floatingToc';

describe('article outline', () => {
  it('keeps numbered headings and prefers the visible translation', () => {
    expect(sanitizeHeadingText(' ## 1.2.   Heading ')).toBe('1.2. Heading');
    expect(resolveHeadingDisplayText('Original heading', ' 翻译标题 ')).toBe('翻译标题');
    expect(resolveHeadingDisplayText('Original heading', ' ')).toBe('Original heading');
  });

  it('indents deeper headings, including skipped heading levels', () => {
    const items = buildTocItems([
      { level: 2, offsetTop: 50, rawText: 'First section', domIndex: 0 },
      { level: 4, offsetTop: 100, rawText: 'Nested details', domIndex: 1 },
      { level: 4, offsetTop: 150, rawText: '', domIndex: 2 },
      { level: 3, offsetTop: 250, rawText: 'Another subsection', domIndex: 3 },
      { level: 2, offsetTop: 400, rawText: 'Second section', domIndex: 4 },
    ], 42);
    expect(items.map(({ domIndex, depth }) => [domIndex, depth])).toEqual([
      [0, 0], [1, 1], [3, 1], [4, 0],
    ]);
    expect(buildTocItems([], 42)).toEqual([]);
  });

  it('tracks the active heading inside the viewport and reaches the last at the bottom', () => {
    const items = buildTocItems([
      { level: 2, offsetTop: 50, rawText: 'First', domIndex: 0 },
      { level: 2, offsetTop: 100, rawText: 'Second', domIndex: 1 },
      { level: 2, offsetTop: 900, rawText: 'Final', domIndex: 2 },
    ], 42);

    expect(calcTocProgress(0, 1000, 200, items)).toEqual({
      activeIndex: -1, sectionProgress: 0, articleProgress: 0,
    });
    expect(calcTocProgress(150, 1000, 200, items)).toEqual({
      activeIndex: 1, sectionProgress: 8, articleProgress: 19,
    });
    expect(calcTocProgress(800, 1000, 200, items)).toEqual({
      activeIndex: 2, sectionProgress: 100, articleProgress: 100,
    });
  });
});
