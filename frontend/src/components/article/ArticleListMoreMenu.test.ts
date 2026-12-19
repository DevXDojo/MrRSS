import { DOMWrapper, mount } from '@vue/test-utils';
import { afterEach, describe, expect, it, vi } from 'vitest';
import ArticleListMoreMenu from './ArticleListMoreMenu.vue';
import { closeTopModal, openModalCount } from '@/composables/ui/useModalClose';
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }));

function createMenu() {
  return mount(ArticleListMoreMenu, {
    props: { sortOrder: 'newest', groupBy: 'none', filterCount: 2 },
    attachTo: document.body,
  });
}
function menuPanel() {
  return new DOMWrapper(document.body.querySelector<HTMLElement>('[role="dialog"]')!);
}

afterEach(() => {
  vi.restoreAllMocks();
  document.body.innerHTML = '';
});

describe('article list more menu', () => {
  it('participates in Back navigation only while open', async () => {
    const wrapper = createMenu();
    try {
      expect(openModalCount.value).toBe(0);
      await wrapper.get('button').trigger('click');
      expect(openModalCount.value).toBe(1);
      expect(closeTopModal()).toBe(true);
      await wrapper.vm.$nextTick();
      expect(openModalCount.value).toBe(0);
      expect(wrapper.get('button').element).toBe(document.activeElement);
    } finally {
      wrapper.unmount();
    }
  });
  it('highlights active filters without treating sort or group choices as filters', async () => {
    const wrapper = createMenu();
    try {
      const trigger = wrapper.get('button');
      expect(trigger.classes()).toContain('is-active');
      expect(trigger.find('span').exists()).toBe(false);

      await wrapper.setProps({ sortOrder: 'oldest', groupBy: 'date', filterCount: 0 });
      expect(trigger.classes()).not.toContain('is-active');
      expect(trigger.find('span').exists()).toBe(false);
    } finally {
      wrapper.unmount();
    }
  });

  it('applies sorting and grouping without closing, and opens filters as a separate action', async () => {
    const wrapper = createMenu();
    try {
      const trigger = wrapper.get('button');
      expect(document.querySelector('[role="dialog"]')).toBeNull();
      await trigger.trigger('click', { detail: 1 });
      const panel = menuPanel();
      expect(panel.findAll('input[type="radio"]')).toHaveLength(5);
      expect(panel.element).toBe(document.activeElement);
      const selectionButton = panel
        .findAll('button')
        .find((button) => button.text().includes('article.action.selectArticles'))!;
      await selectionButton.trigger('click', { detail: 1 });
      expect(wrapper.emitted('select')).toEqual([[false]]);
      expect(document.querySelector('[role="dialog"]')).toBeNull();

      await trigger.trigger('click');
      const reopenedPanel = menuPanel();
      await reopenedPanel.get('input[value="oldest"]').setValue(true);
      expect(wrapper.emitted('sort')).toEqual([['oldest']]);
      await wrapper.setProps({ sortOrder: 'oldest' });
      await reopenedPanel.get('input[value="feed"]').setValue(true);
      expect(wrapper.emitted('group')).toEqual([['feed']]);
      await wrapper.setProps({ groupBy: 'feed' });
      expect(
        reopenedPanel.findAll('input:checked').map((input) => input.attributes('value'))
      ).toEqual(['oldest', 'feed']);
      expect(trigger.attributes('aria-expanded')).toBe('true');
      const filterButton = reopenedPanel
        .findAll('button')
        .find((button) => button.text().includes('modal.filter.filter'))!;
      expect(filterButton.text()).toContain('2');
      await filterButton.trigger('click');
      expect(wrapper.emitted('filter')).toHaveLength(1);
      expect(document.querySelector('[role="dialog"]')).toBeNull();
    } finally {
      wrapper.unmount();
    }
  });

  it('supports keyboard opening and Escape, and dismisses when focus or pointer moves outside', async () => {
    const wrapper = createMenu();
    const outside = document.createElement('button');
    document.body.append(outside);
    try {
      const trigger = wrapper.get('button');
      await trigger.trigger('keydown', { key: 'ArrowDown' });
      expect(menuPanel().get('input[value="newest"]').element).toBe(document.activeElement);
      await menuPanel().get('input[value="newest"]').trigger('keydown', { key: 'Escape' });
      expect(document.querySelector('[role="dialog"]')).toBeNull();
      expect(document.activeElement).toBe(trigger.element);
      await trigger.trigger('click');
      outside.focus();
      await wrapper.vm.$nextTick();
      expect(trigger.attributes('aria-expanded')).toBe('false');
      await trigger.trigger('click');
      outside.dispatchEvent(new Event('pointerdown', { bubbles: true }));
      await wrapper.vm.$nextTick();
      expect(trigger.attributes('aria-expanded')).toBe('false');
    } finally {
      wrapper.unmount();
    }
  });

  it('fits near viewport edges, allows panel scrolling, and closes when its anchor scrolls', async () => {
    const wrapper = createMenu();
    vi.spyOn(HTMLElement.prototype, 'getBoundingClientRect').mockImplementation(function (
      this: HTMLElement
    ) {
      return this.tagName === 'BUTTON'
        ? ({
            left: 10,
            right: 40,
            top: window.innerHeight - 40,
            bottom: window.innerHeight - 10,
          } as DOMRect)
        : ({ height: 260 } as DOMRect);
    });
    vi.spyOn(HTMLElement.prototype, 'offsetWidth', 'get').mockReturnValue(288);
    try {
      await wrapper.get('button').trigger('click');
      const panel = menuPanel();
      expect(panel.element.style.left).toBe('8px');
      expect(panel.element.style.top).toBe(`${window.innerHeight - 40 - 6 - 260}px`);
      await panel.trigger('scroll');
      expect(wrapper.get('button').attributes('aria-expanded')).toBe('true');
      document.dispatchEvent(new Event('scroll'));
      await wrapper.vm.$nextTick();
      expect(wrapper.get('button').attributes('aria-expanded')).toBe('false');
    } finally {
      wrapper.unmount();
    }
  });
});
