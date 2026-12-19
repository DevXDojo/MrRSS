import { afterEach, describe, expect, it, vi } from 'vitest';
import { mount } from '@vue/test-utils';
import { useReaderLayout } from './useReaderLayout';

function resize(width: number) {
  vi.stubGlobal('innerWidth', width);
  window.dispatchEvent(new Event('resize'));
}

afterEach(() => {
  vi.unstubAllGlobals();
  localStorage.removeItem('FeedListExpanded');
});

describe('reader layout', () => {
  it('suppresses hover for taps and restores it for a real mouse on hybrid displays', () => {
    const root = document.documentElement;
    const wrapper = mount({
      setup() {
        useReaderLayout();
        return () => null;
      },
    });
    const button = document.body.appendChild(document.createElement('button'));
    button.dispatchEvent(new PointerEvent('pointerdown', { pointerType: 'touch', isPrimary: true }));
    expect(root.hasAttribute('data-touch-input')).toBe(true);
    expect(button.hasAttribute('data-pressing')).toBe(true);
    window.dispatchEvent(new PointerEvent('pointercancel', { pointerType: 'touch' }));
    expect(button.hasAttribute('data-pressing')).toBe(false);
    button.remove();
    window.dispatchEvent(new MouseEvent('mouseover'));
    expect(root.hasAttribute('data-touch-input')).toBe(true);
    window.dispatchEvent(new PointerEvent('pointerover', { pointerType: 'mouse' }));
    expect(root.hasAttribute('data-touch-input')).toBe(false);
    window.dispatchEvent(new PointerEvent('pointerover', { pointerType: 'touch' }));
    wrapper.unmount();
    expect(root.hasAttribute('data-touch-input')).toBe(false);
  });

  it.each([true, false])(
    'keeps the wide sidebar preference (%s) independent of overlays',
    (expanded) => {
      localStorage.setItem('FeedListExpanded', String(expanded));
      resize(767);
      let reader!: ReturnType<typeof useReaderLayout>;
      const wrapper = mount({
        setup() {
          reader = useReaderLayout();
          return () => null;
        },
      });
      expect(reader.singlePane.value).toBe(true);
      expect(reader.sidebarOpen.value).toBe(false);
      reader.toggleSidebar();
      expect(reader.drawerOpen.value).toBe(true);
      resize(768);
      expect(reader.layout.value).toBe('split');
      expect(reader.drawerOpen.value).toBe(true);
      resize(1119);
      expect(reader.overlay.value).toBe(true);
      resize(1120);
      expect(reader.layout.value).toBe('wide');
      expect(reader.drawerOpen.value).toBe(false);
      expect(reader.sidebarOpen.value).toBe(expanded);
      reader.toggleSidebar();
      resize(390);
      expect(reader.sidebarOpen.value).toBe(false);
      expect(localStorage.getItem('FeedListExpanded')).toBe(String(!expanded));
      wrapper.unmount();
      resize(1440);
      expect(reader.layout.value).toBe('single');
    }
  );
});
