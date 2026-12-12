import { afterEach, expect, it, vi } from 'vitest';
import { mount } from '@vue/test-utils';
import { createI18n } from 'vue-i18n';
import { PhSpeakerHigh } from '@phosphor-icons/vue';
import ArticleSummary from './ArticleSummary.vue';

function testI18n() {
  return createI18n({
    legacy: false,
    locale: 'en',
    messages: { en: {} },
    missingWarn: false,
    fallbackWarn: false,
  });
}

afterEach(() => vi.useRealTimers());
it.each(['local', 'ai'])(
  'shows the translated %s summary beside the original',
  (summaryProvider) => {
    vi.useFakeTimers();
    const wrapper = mount(ArticleSummary, {
      props: {
        summaryProvider,
        translationEnabled: true,
        isLoadingSummary: false,
        summaryResult: {
          summary: 'Original English summary',
          sentence_count: 1,
          is_too_short: false,
        },
        translatedSummary: { text: '摘要译文', html: '<p>摘要译文</p>' },
      },
      global: { plugins: [testI18n()] },
    });
    try {
      expect(wrapper.text()).toContain('摘要译文');
      expect(wrapper.text()).toContain('Original English summary');
      expect(wrapper.findComponent(PhSpeakerHigh).exists()).toBe(false);
    } finally {
      wrapper.unmount();
    }
  }
);

it('starts manual generation from the header and lets the reader collapse the result', async () => {
  const wrapper = mount(ArticleSummary, {
    props: {
      summaryProvider: 'ai',
      summaryTriggerMode: 'manual',
      translationEnabled: false,
      isLoadingSummary: false,
      summaryResult: null,
    },
    global: { plugins: [testI18n()] },
  });

  try {
    const generate = wrapper.get('button');
    expect(generate.text()).toBe('setting.content.generateSummary');
    await generate.trigger('click');
    expect(wrapper.emitted('generate-summary')).toEqual([[]]);

    await wrapper.setProps({
      summaryResult: { summary: 'Generated summary', sentence_count: 1, is_too_short: false },
    });
    const toggle = wrapper.get('button[aria-expanded]');
    expect(toggle.attributes('aria-expanded')).toBe('true');
    expect(wrapper.text()).toContain('Generated summary');

    await toggle.trigger('click');
    expect(toggle.attributes('aria-expanded')).toBe('false');
    expect(wrapper.text()).not.toContain('Generated summary');
  } finally {
    wrapper.unmount();
  }
});
