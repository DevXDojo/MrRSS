import { describe, expect, it, vi } from 'vitest';
import { mount } from '@vue/test-utils';
import { createI18n } from 'vue-i18n';
import { ref } from 'vue';
import ArticleMagazineItem from './ArticleMagazineItem.vue';
import type { Article } from '@/types/models';

vi.mock('@/composables/core/useSettings', () => ({
  useSettings: () => ({ settings: ref({ translation_skip_title: false }) }),
}));
vi.mock('@/composables/ui/useShowPreviewImages', () => ({
  useShowPreviewImages: () => ({ showPreviewImages: ref(true) }),
}));
vi.mock('@/composables/article/useArticleDateFormat', () => ({
  useArticleDateFormat: () => ({
    formatArticleDate: () => '2h',
    formatArticleDateTime: () => '2026-12-04 10:00',
  }),
}));
vi.mock('@/utils/mediaProxy', () => ({
  getProxiedMediaUrl: (url: string) => url,
  isMediaCacheEnabled: () => Promise.resolve(false),
}));
vi.mock('@/stores/app', () => ({
  useAppStore: () => ({
    feedMap: new Map([
      [
        2,
        {
          id: 2,
          title: 'Tech Blog',
          url: 'https://example.com/rss',
          link: 'https://example.com',
          category: 'Tech',
          last_fetched_at: '',
        },
      ],
    ]),
  }),
}));

describe('ArticleMagazineItem', () => {
  it('renders plain-text excerpt stripped of HTML, metadata, unread indicator, and emits actions', async () => {
    const article: Article = {
      id: 10,
      feed_id: 2,
      title: 'Magazine Article Title',
      feed_title: 'Tech Blog',
      author: 'Alice',
      url: 'https://example.com/post',
      original_summary: '<p>Hello <strong>world</strong><script>alert(1)</script> &amp; readers!</p>',
      published_at: '2026-12-04T10:00:00Z',
      is_read: false,
      is_favorite: true,
      is_read_later: false,
      is_hidden: false,
    };

    const wrapper = mount(ArticleMagazineItem, {
      props: { article, isActive: true },
      global: {
        plugins: [createI18n({ legacy: false, locale: 'en', messages: { en: {} } })],
      },
    });

    expect(wrapper.find('.magazine-title').text()).toBe('Magazine Article Title');
    expect(wrapper.find('.magazine-excerpt').text()).toBe('Hello world & readers!');
    expect(wrapper.find('.magazine-excerpt script').exists()).toBe(false);
    expect(wrapper.find('.magazine-feed-name').text()).toBe('Tech Blog');
    expect(wrapper.find('.magazine-unread-dot').exists()).toBe(true);
    expect(wrapper.classes()).toContain('active');

    await wrapper.trigger('click');
    expect(wrapper.emitted('click')).toHaveLength(1);
    await wrapper.trigger('contextmenu');
    expect(wrapper.emitted('contextmenu')).toHaveLength(1);

    await wrapper.setProps({ article: { ...article, is_read: true }, isActive: false });
    expect(wrapper.find('.magazine-unread-dot').exists()).toBe(false);
    expect(wrapper.classes()).toContain('read');
    wrapper.unmount();
  });
});
