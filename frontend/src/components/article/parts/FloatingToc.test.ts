import { mount } from '@vue/test-utils';
import { createI18n } from 'vue-i18n';
import { expect, it, vi } from 'vitest';
import en from '@/i18n/locales/en';
import FloatingToc from './FloatingToc.vue';

it('navigates to the visible heading when its source text is hidden by translation-only mode', async () => {
  const scrollContainer = document.createElement('div');
  const prose = document.createElement('div');
  const source = document.createElement('h2');
  const translation = document.createElement('div');
  prose.className = 'prose-content';
  source.textContent = 'Source heading';
  translation.className = 'translation-text';
  translation.textContent = 'Translated heading';
  prose.append(source, translation);
  scrollContainer.append(prose);
  document.body.append(scrollContainer);

  const bounds = new DOMRect(0, 220, 100, 20);
  vi.spyOn(translation, 'getClientRects').mockReturnValue([bounds] as unknown as DOMRectList);
  vi.spyOn(translation, 'getBoundingClientRect').mockReturnValue(bounds);
  const scrollTo = vi.fn();
  scrollContainer.scrollTo = scrollTo;
  vi.stubGlobal('matchMedia', () => ({ matches: true }));

  const outline = mount(FloatingToc, {
    attachTo: document.body,
    props: {
      articleId: 1,
      autoDock: false,
      scrollContainer,
      showTranslations: true,
      translationOnly: true,
    },
    global: { plugins: [createI18n({ legacy: false, locale: 'en', messages: { en } })] },
  });

  try {
    await vi.waitFor(() => expect(outline.find('.outline-entry').exists()).toBe(true));
    await outline.get('.outline-toggle').trigger('click');
    expect(outline.get('.outline-entry').text()).toBe('Translated heading');
    await outline.get('.outline-entry').trigger('click');

    expect(document.activeElement).toBe(translation);
    expect(scrollTo).toHaveBeenCalledWith({ top: 208, behavior: 'instant' });
    expect(outline.get('.outline-toggle').attributes('aria-expanded')).toBe('false');
  } finally {
    outline.unmount();
    scrollContainer.remove();
    vi.unstubAllGlobals();
  }
});
