import { computed } from 'vue';
import { t } from './site';
import { featureContent } from './featureContent';

export { chapterIds } from './featureContent';
export const features = computed(() => featureContent(t));

// The three examples follow the same article, with no remote model calls.
export function aiExample(active: number, choice: number) {
  if (active === 0) {
    if (choice === 3)
      return [
        t('阅读报告示例 · 两篇摄影手记', 'Sample report · Two field journals'),
        t(
          '两位作者都避开了城市灯光。《追光手记》还特意选在了新月夜。',
          'Both photographers left the city. In “Chasing starlight” the author also chose a moonless night.'
        ),
      ];
    return [
      t('摘要示例 · 追光手记', 'Sample summary · Chasing starlight'),
      choice === 0
        ? t('作者在新月夜拍下了银河。', 'The author photographed the Milky Way at new moon.')
        : choice === 1
          ? t(
              '时间 · 新月夜　地点 · 山脊　主题 · 银河',
              'When · New moon   Where · Ridge   Subject · Milky Way'
            )
          : t(
              '作者避开城市灯光，在新月夜登上山脊拍下银河。',
              'The author left the city lights behind to photograph the Milky Way from a ridge at new moon.'
            ),
    ];
  }
  if (active === 1) {
    const headline = choice === 0;
    const en = headline ? 'Chasing starlight' : 'The Milky Way rose above the ridge.';
    const zh = headline ? '追光手记' : '银河从山脊背后升起。';
    return [t(en, zh), t(zh, en)];
  }
  if (active === 2) {
    if (choice === 0)
      return [
        t('这篇文章讲了什么？', 'What is the story about?'),
        t(
          '一次远离城市灯光、登上山脊拍摄银河的经历。',
          'A night on a ridge photographing the Milky Way far from city lights.'
        ),
      ];
    if (choice === 1)
      return [
        t('那为什么还要离开城市？', 'Why leave the city, too?'),
        t(
          '即使没有月光，城市的灯光也会照亮夜空。',
          'Even on a moonless night, city lights brighten the sky.'
        ),
      ];
    return [
      t('作者为什么选在新月出发？', 'Why go at new moon?'),
      t(
        '那晚几乎没有月光，银河的细节更清晰。',
        'There was little moonlight to wash out the details of the Milky Way.'
      ),
    ];
  }
  return null;
}
