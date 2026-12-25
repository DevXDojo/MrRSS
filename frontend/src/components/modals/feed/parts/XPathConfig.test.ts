import { mount } from '@vue/test-utils';
import { expect, it, vi } from 'vitest';
import XPathConfig from './XPathConfig.vue';

vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }));
vi.mock('@/utils/browser', () => ({ openInBrowser: vi.fn() }));

it('allows the picker only for direct requests and the application proxy', async () => {
  const wrapper = mount(XPathConfig, {
    props: {
      mode: 'edit',
      url: 'https://example.com/',
      proxyMode: 'custom',
      xpathType: 'HTML+XPath',
      xpathItem: '',
      xpathItemTitle: '',
      xpathItemContent: '',
      xpathItemUri: '',
      xpathItemAuthor: '',
      xpathItemTimestamp: '',
      xpathItemTimeFormat: '',
      xpathItemThumbnail: '',
      xpathItemCategories: '',
      xpathItemUid: '',
    },
    global: { stubs: { BaseSelect: true, XPathPicker: true } },
  });
  try {
    const open = wrapper.get('button.overlay-secondary');
    expect(open.attributes('disabled')).toBeDefined();
    expect(wrapper.text()).toContain('modal.feed.picker.customProxy');
    await wrapper.setProps({ proxyMode: 'global' });
    expect(open.attributes('disabled')).toBeUndefined();
    await open.trigger('click');
    expect(wrapper.getComponent({ name: 'XPathPicker' }).props('proxyEnabled')).toBe(true);
    await wrapper.setProps({ proxyMode: 'none' });
    expect(wrapper.getComponent({ name: 'XPathPicker' }).props('proxyEnabled')).toBe(false);
    await wrapper.setProps({ proxyMode: 'custom' });
    expect(wrapper.findComponent({ name: 'XPathPicker' }).exists()).toBe(false);
  } finally {
    wrapper.unmount();
  }
});
