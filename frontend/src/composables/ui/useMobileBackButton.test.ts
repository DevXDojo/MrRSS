import { afterEach, describe, expect, it, vi } from 'vitest';
import { defineComponent, nextTick, ref } from 'vue';
import { mount } from '@vue/test-utils';
import { useMobileBackButton } from './useMobileBackButton';
import { notificationZIndex, useModalClose } from './useModalClose';

afterEach(() => vi.restoreAllMocks());

describe('mobile reader navigation', () => {
  it('returns one Android layer at a time without depending on WebView history', async () => {
    const meta = document.createElement('meta');
    meta.name = 'mrrss-mobile';
    meta.content = 'android';
    document.head.append(meta);
    const push = vi.spyOn(history, 'pushState');
    const layers = ref(2);
    const back = () => window.dispatchEvent(new Event('mrrss-native-back', { cancelable: true }));
    const wrapper = mount({
      setup() {
        useMobileBackButton(() => layers.value, () => { layers.value--; }, () => true);
        return () => null;
      },
    });
    meta.remove();
    expect(back()).toBe(false);
    expect(layers.value).toBe(1);
    expect(back()).toBe(false);
    expect(back()).toBe(true);
    expect(push).not.toHaveBeenCalled();
    wrapper.unmount();
    layers.value = 1;
    expect(back()).toBe(true);
  });

  it('closes the highest modal before the reader on Back', async () => {
    const article = ref(false);
    const modal = ref(false);
    const push = vi.spyOn(history, 'pushState').mockImplementation(() => {});
    const TestModal = defineComponent({
      setup() {
        useModalClose(() => {
          modal.value = false;
        }, 110);
      },
      template: '<div />',
    });
    const wrapper = mount(
      defineComponent({
        components: { TestModal },
        setup() {
          useMobileBackButton(
            () => Number(article.value),
            () => {
              article.value = false;
            },
            () => true
          );
          return { modal };
        },
        template: '<TestModal v-if="modal" />',
      })
    );
    article.value = true;
    await nextTick();
    const articleState = push.mock.calls[0][0];
    modal.value = true;
    await nextTick();
    await nextTick();
    expect(push).toHaveBeenCalledTimes(2);
    expect(notificationZIndex.value).toBe(120);
    window.dispatchEvent(new PopStateEvent('popstate', { state: articleState }));
    await nextTick();
    await nextTick();
    expect(modal.value).toBe(false);
    expect(article.value).toBe(true);
    window.dispatchEvent(new PopStateEvent('popstate', { state: null }));
    await nextTick();
    expect(article.value).toBe(false);
    wrapper.unmount();
  });

  it('does not add history for desktop selections', async () => {
    const article = ref(false);
    const push = vi.spyOn(history, 'pushState');
    const wrapper = mount(
      defineComponent({
        setup() {
          useMobileBackButton(
            () => Number(article.value),
            () => {
              article.value = false;
            },
            () => false
          );
        },
        template: '<div />',
      })
    );
    article.value = true;
    await nextTick();
    expect(push).not.toHaveBeenCalled();
    wrapper.unmount();
  });

  it('preserves the reader when a resize removes its history entry and another overlay opens', async () => {
    const layers = ref(1);
    const enabled = ref(true);
    const close = vi.fn();
    const push = vi.spyOn(history, 'pushState').mockImplementation(() => {});
    const go = vi.spyOn(history, 'go').mockImplementation(() => {});
    const wrapper = mount({
      setup() {
        useMobileBackButton(
          () => layers.value,
          close,
          () => enabled.value
        );
        return () => null;
      },
    });
    expect(push).toHaveBeenCalledOnce();
    enabled.value = false;
    await nextTick();
    expect(go).toHaveBeenCalledWith(-1);
    enabled.value = true;
    layers.value = 2;
    await nextTick();
    window.dispatchEvent(new PopStateEvent('popstate', { state: null }));
    await nextTick();
    expect(close).not.toHaveBeenCalled();
    expect(push).toHaveBeenCalledTimes(3);
    wrapper.unmount();
  });
});
