import { mount } from '@vue/test-utils';
import { h, nextTick } from 'vue';
import { createI18n } from 'vue-i18n';
import { expect, it, vi } from 'vitest';
import SettingGroup from './SettingGroup.vue';
import SettingItem from './SettingItem.vue';
import SubSettingItem from './SubSettingItem.vue';
import NestedSettingsContainer from './NestedSettingsContainer.vue';

const i18n = createI18n({
  legacy: false,
  locale: 'en',
  messages: { en: { setting: { helpFor: 'About {title}' } } },
});

it('keeps group actions in the header and shows dependent help on demand', async () => {
  const wrapper = mount(SettingGroup, {
    attachTo: document.body,
    props: { title: 'Data', description: 'Storage settings' },
    slots: {
      actions: () => h('button', { type: 'button' }, 'Manage'),
      default: () => h(NestedSettingsContainer, () =>
        h(SubSettingItem, { title: 'Retention', description: 'Favorites are excluded' })
      ),
    },
    global: { plugins: [i18n] },
  });

  expect(wrapper.get('header h3').text()).toBe('Data');
  expect(wrapper.get('header .setting-group-actions button').text()).toBe('Manage');
  const helpTrigger = wrapper.get('button[aria-label="About Retention"]');
  const help = document.getElementById(helpTrigger.attributes('aria-describedby'))!;
  expect(help.getAttribute('role')).toBe('tooltip');
  expect(help.hidden).toBe(true);
  helpTrigger.element.dispatchEvent(new PointerEvent('pointerenter', { pointerType: 'mouse' }));
  await nextTick();
  expect(help.hidden).toBe(false);
  expect(help.textContent).toContain('Favorites are excluded');
  const groupTooltipId = wrapper.get('button[aria-label="About Data"]').attributes('aria-describedby');
  expect(document.getElementById(groupTooltipId)?.hidden).toBe(true);
  helpTrigger.element.dispatchEvent(new PointerEvent('pointerleave', { pointerType: 'mouse' }));
  await vi.waitFor(() => expect(help.hidden).toBe(true));

  helpTrigger.element.dispatchEvent(new PointerEvent('pointerenter', { pointerType: 'mouse' }));
  await nextTick();
  expect(help.hidden).toBe(false);
  helpTrigger.element.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }));
  await nextTick();
  expect(help.hidden).toBe(true);
  wrapper.unmount();
});

it('keeps previews and other inline descriptions visible', () => {
  const wrapper = mount(SettingItem, {
    props: { title: 'Time format', description: 'Preview 18:00', descriptionDisplay: 'inline' },
    global: { plugins: [i18n] },
  });

  expect(wrapper.find('button[aria-label="About Time format"]').exists()).toBe(false);
  expect(wrapper.text()).toContain('Preview 18:00');
});
