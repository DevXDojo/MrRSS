import { shallowMount } from '@vue/test-utils';
import { createI18n } from 'vue-i18n';
import { expect, it } from 'vitest';
import ImageGalleryGrid from './ImageGalleryGrid.vue';
import ImageCard from './ImageCard.vue';

it('displays the empty state based on gallery contents independently of the bulk action', async () => {
  const gallery = shallowMount(ImageGalleryGrid, {
    props: {
      columns: [
        [
          {
            id: 1,
            feed_id: 1,
            title: 'A photo',
            url: 'https://example.test/photo',
            published_at: '2026-01-01T12:00:00Z',
            is_read: true,
            is_hidden: false,
            is_favorite: false,
            is_read_later: false,
          },
        ],
      ],
      imageDimensions: new Map(),
      isLoading: false,
      showOnlyUnread: false,
      showTextOverlay: true,
      imageCountCache: new Map(),
      showMarkAllRead: false,
    },
    global: {
      plugins: [createI18n({ legacy: false, missingWarn: false, fallbackWarn: false })],
    },
  });

  expect(gallery.findComponent(ImageCard).exists()).toBe(true);
  expect(gallery.find('[data-testid="gallery-empty"]').exists()).toBe(false);

  await gallery.setProps({ columns: [[]] });
  expect(gallery.find('[data-testid="gallery-empty"]').exists()).toBe(true);

  await gallery.setProps({ isLoading: true });
  expect(gallery.find('[data-testid="gallery-empty"]').exists()).toBe(false);
  gallery.unmount();
});
