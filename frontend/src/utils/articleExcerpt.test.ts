import { expect, it } from 'vitest';
import { formatArticleExcerpt } from './articleExcerpt';

it('extracts readable source text without copying images or script content', () => {
  expect(
    formatArticleExcerpt(
      '<p>First &amp; second</p><p>Third<br>fourth</p><img src="https://example.test/a"><script>hidden</script>',
      'Story',
      240
    )
  ).toBe('First & second Third fourth');
});

it('drops a repeated title and truncates by complete characters', () => {
  expect(formatArticleExcerpt('<p>Same&nbsp; title</p>', 'Same title', 240)).toBe('');
  expect(formatArticleExcerpt('<p>甲乙𠀀丁</p>', 'Story', 3)).toBe('甲乙𠀀…');
});
