import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { mount, type VueWrapper } from '@vue/test-utils';
import { createI18n } from 'vue-i18n';
import ArticleSpeech from './ArticleSpeech.vue';
import en from '@/i18n/locales/en';
import { speechChunks, speechText } from '@/utils/articleSpeech';

const english = { voiceURI: 'local-en', name: 'English', lang: 'en-US', localService: true };
const chinese = { voiceURI: 'local-zh', name: '中文', lang: 'zh-CN', localService: true };
const remote = { ...english, voiceURI: 'cloud', name: 'Cloud', localService: false, default: true };

class Utterance {
  text: string;
  voice?: SpeechSynthesisVoice;
  rate?: number;
  onend?: () => void;
  onerror?: () => void;
  constructor(text: string) {
    this.text = text;
  }
}

function setup(voices = [remote, chinese, english]) {
  const engine = Object.assign(new EventTarget(), {
    getVoices: vi.fn(() => voices),
    speak: vi.fn<(utterance: Utterance) => void>(),
    cancel: vi.fn(),
    pause: vi.fn(),
    resume: vi.fn(),
  });
  vi.stubGlobal('speechSynthesis', engine);
  vi.stubGlobal('SpeechSynthesisUtterance', Utterance);
  const view = mount(ArticleSpeech, {
    props: { articleId: 1 },
    global: { plugins: [createI18n({ legacy: false, locale: 'en', messages: { en } })] },
  });
  wrapper = view;
  return { view, engine };
}

let wrapper: VueWrapper | undefined;
const originalToast = window.showToast;
beforeEach(() => {
  vi.useFakeTimers();
  window.showToast = vi.fn();
});
afterEach(() => {
  wrapper?.unmount();
  wrapper = undefined;
  vi.useRealTimers();
  vi.unstubAllGlobals();
  window.showToast = originalToast;
});

describe('article speech', () => {
  it('reads one language at a time, skipping controls and hidden text', () => {
    const root = document.createElement('div');
    root.innerHTML =
      '<p class="translation-source">An <em>article</em></p>' +
      '<p class="translation-text">文章</p><button>Copy</button><p hidden>Hidden</p><p>End.</p>';
    expect(speechText(root)).toBe('An article\nEnd.');
    expect(speechText(root, true)).toBe('文章\nEnd.');
    const text = '长'.repeat(179) + '😀' + '文'.repeat(200);
    const pieces = speechChunks(text);
    expect(pieces.join('')).toBe(text);
    expect(pieces.every((piece) => Array.from(piece).length <= 180)).toBe(true);
  });

  it('matches only local voices and ignores late events from replaced playback', async () => {
    const { view, engine } = setup();
    expect(engine.speak).not.toHaveBeenCalled();
    view.vm.start('body', 'Hello. 你好。');
    const first = engine.speak.mock.calls[0][0];
    expect(first.voice).toBe(english);
    first.onend?.();
    const second = engine.speak.mock.calls[1][0];
    expect(second.voice).toBe(chinese);
    view.vm.start('summary', 'Summary.');
    second.onend?.();
    second.onerror?.();
    await view.vm.$nextTick();
    expect(view.text()).not.toContain('Cloud');
    expect(engine.speak).toHaveBeenCalledTimes(3);
    expect(window.showToast).not.toHaveBeenCalled();
    await view.setProps({ articleId: 2 });
    engine.speak.mock.calls[2][0].onend?.();
    expect(engine.cancel).toHaveBeenCalledTimes(2);
    expect(view.find('[role="group"]').exists()).toBe(false);
  });

  it('pauses, resumes, changes voice and speed and stops explicitly', async () => {
    const { view, engine } = setup();
    view.vm.start('body', 'First. Second.');
    await view.vm.$nextTick();
    const [pause, stop] = view.findAll('button');
    await pause.trigger('click');
    expect(engine.pause).toHaveBeenCalledOnce();
    await pause.trigger('click');
    expect(engine.resume).toHaveBeenCalledOnce();
    const [voice, rate] = view.findAll('select');
    await voice.setValue('local-zh');
    await rate.setValue('1.5');
    expect(engine.speak.mock.lastCall?.[0]).toMatchObject({
      text: 'First.',
      voice: chinese,
      rate: 1.5,
    });
    await stop.trigger('click');
    expect(engine.cancel).toHaveBeenCalledTimes(3);
    expect(view.text()).toBe('');
  });

  it('waits for local voices and cleans up on unmount', async () => {
    const { view, engine } = setup([]);
    view.vm.start('body', 'Hello.');
    expect(engine.speak).not.toHaveBeenCalled();
    engine.getVoices.mockReturnValue([english]);
    engine.dispatchEvent(new Event('voiceschanged'));
    expect(engine.speak).toHaveBeenCalledOnce();
    view.unmount();
    wrapper = undefined;
    engine.dispatchEvent(new Event('voiceschanged'));
    await vi.runAllTimersAsync();
    expect(engine.cancel).toHaveBeenCalledOnce();
    expect(engine.getVoices).toHaveBeenCalledTimes(2);
    expect(window.showToast).not.toHaveBeenCalled();
  });

  it('reports a missing local voice or unavailable API without using a remote fallback', async () => {
    const { view, engine } = setup([remote]);
    view.vm.start('body', 'Hello.');
    await vi.runAllTimersAsync();
    expect(window.showToast).toHaveBeenCalledWith(en.article.speech.noVoices, 'error');
    vi.stubGlobal('speechSynthesis', undefined);
    view.vm.start('body', 'Hello.');
    expect(window.showToast).toHaveBeenCalledWith(en.article.speech.unsupported, 'error');
    expect(engine.speak).not.toHaveBeenCalled();
  });
});
