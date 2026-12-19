import { afterEach, describe, expect, it, vi } from 'vitest';
import { mount } from '@vue/test-utils';
import { useResizablePanels } from './useResizablePanels';

function setup() {
  let panels!: ReturnType<typeof useResizablePanels>;
  const wrapper = mount({
    setup() {
      panels = useResizablePanels();
    },
    template: '<div />',
  });
  return { panels, wrapper };
}

afterEach(() => {
  localStorage.removeItem('articleListWidth:normal');
  localStorage.removeItem('articleListWidth:compact');
  vi.restoreAllMocks();
});

describe('article list width', () => {
  it('ignores a second finger and stops on pointer cancellation', () => {
    const { panels, wrapper } = setup();
    panels.startResizeArticleList(new PointerEvent('pointerdown', { pointerId: 1, clientX: 300 }));
    window.dispatchEvent(new PointerEvent('pointermove', { pointerId: 2, clientX: 380 }));
    window.dispatchEvent(new PointerEvent('pointerup', { pointerId: 2 }));
    expect(panels.articleListWidth.value).toBe(350);
    window.dispatchEvent(new PointerEvent('pointermove', { pointerId: 1, clientX: 370 }));
    window.dispatchEvent(new PointerEvent('pointercancel', { pointerId: 1 }));
    window.dispatchEvent(new PointerEvent('pointermove', { pointerId: 1, clientX: 400 }));
    expect(panels.articleListWidth.value).toBe(420);
    wrapper.unmount();
  });

  it('remembers independent normal and compact widths across remounts', () => {
    const { panels, wrapper } = setup();
    panels.startResizeArticleList(new PointerEvent('pointerdown', { clientX: 500 }));
    window.dispatchEvent(new PointerEvent('pointermove', { clientX: 610 }));
    window.dispatchEvent(new PointerEvent('pointerup'));
    expect(localStorage.getItem('articleListWidth:normal')).toBe('460');
    panels.setCompactMode(true);
    panels.startResizeArticleList(new PointerEvent('pointerdown', { clientX: 500 }));
    window.dispatchEvent(new PointerEvent('pointermove', { clientX: 700 }));
    window.dispatchEvent(new Event('blur'));
    expect(localStorage.getItem('articleListWidth:compact')).toBe('700');
    wrapper.unmount();
    const remounted = setup();
    expect(remounted.panels.articleListWidth.value).toBe(460);
    remounted.panels.setCompactMode(true);
    expect(remounted.panels.articleListWidth.value).toBe(700);
    remounted.panels.setCompactMode(false);
    expect(remounted.panels.articleListWidth.value).toBe(460);
    remounted.wrapper.unmount();
  });

  it('bounds stored widths and restores document styles on unmount', () => {
    localStorage.setItem('articleListWidth:normal', '9000');
    localStorage.setItem('articleListWidth:compact', 'NaN');
    const { panels, wrapper } = setup();
    expect(panels.articleListWidth.value).toBe(600);
    panels.setCompactMode(true);
    expect(panels.articleListWidth.value).toBe(500);
    const cursor = document.body.style.cursor;
    panels.startResizeArticleList(new PointerEvent('pointerdown'));
    wrapper.unmount();
    expect(document.body.style.cursor).toBe(cursor);
    window.dispatchEvent(new PointerEvent('pointermove', { clientX: 200 }));
    expect(panels.articleListWidth.value).toBe(500);
  });
});
