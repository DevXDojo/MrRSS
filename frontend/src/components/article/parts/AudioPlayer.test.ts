import { mount } from '@vue/test-utils';
import { createI18n } from 'vue-i18n';
import { afterEach, expect, it, vi } from 'vitest';
import en from '@/i18n/locales/en';
import AudioPlayer from './AudioPlayer.vue';

function player() {
  vi.spyOn(HTMLMediaElement.prototype, 'load').mockImplementation(() => {});
  return mount(AudioPlayer, {
    props: { audioUrl: 'https://example.test/track.mp3', articleTitle: 'Track' },
    global: { plugins: [createI18n({ legacy: false, locale: 'en', messages: { en } })] },
  });
}

afterEach(() => vi.restoreAllMocks());

it('uses the record icon for missing or broken covers and allows a new cover', async () => {
  const view = player();
  expect(view.find('.disc-icon').exists()).toBe(true);
  await view.setProps({ coverUrl: 'https://example.test/broken.jpg' });
  await view.get('.audio-cover img').trigger('error');
  expect(view.find('.disc-icon').exists()).toBe(true);
  await view.setProps({ coverUrl: 'https://example.test/cover.jpg' });
  expect(view.get('.audio-cover img').attributes('src')).toBe('https://example.test/cover.jpg');
  expect(view.find('.disc-icon').exists()).toBe(false);
  view.unmount();
});

it('only enables seeking after loading a finite duration and keeps volume independent', async () => {
  const view = player();
  const audio = view.get('audio');
  const slider = view.get<HTMLInputElement>('.audio-timeline input');
  expect(slider.element.disabled).toBe(true);
  Object.defineProperty(audio.element, 'duration', { configurable: true, value: Infinity });
  await audio.trigger('loadedmetadata');
  expect(slider.element.disabled).toBe(true);
  Object.defineProperty(audio.element, 'duration', { value: 90 });
  await audio.trigger('loadedmetadata');
  expect(slider.element.max).toBe('90');
  await slider.setValue('64');
  expect(audio.element.currentTime).toBe(64);
  expect(slider.attributes('aria-valuetext')).toBe('1:04');
  await view.get('.audio-volume').setValue('0.5');
  expect(audio.element.volume).toBe(0.5);
  expect(audio.element.currentTime).toBe(64);
  view.unmount();
});
