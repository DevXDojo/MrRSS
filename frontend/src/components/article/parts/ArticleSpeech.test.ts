import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { mount, type VueWrapper } from '@vue/test-utils';
import { createI18n } from 'vue-i18n';
import { Call, System } from '@wailsio/runtime';
import ArticleSpeech from './ArticleSpeech.vue';
import en from '@/i18n/locales/en';
import { prepareArticleSpeech, speechChunks } from '@/utils/articleSpeech';

const english = { voiceURI: 'local-en', name: 'English', lang: 'en-US', localService: true };
const chinese = { voiceURI: 'local-zh', name: '中文', lang: 'zh-CN', localService: true };
const remote = { ...english, voiceURI: 'cloud', name: 'Cloud', localService: false, default: true };

vi.mock('@wailsio/runtime', () => ({
  System: { IsDesktop: vi.fn(() => false), IsWindows: () => true },
  Call: { ByName: vi.fn() },
}));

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
function body(text: string) {
  const root = document.createElement('div');
  root.textContent = text;
  return root;
}
function highlighted(root: HTMLElement) {
  return Array.from(
    root.querySelectorAll('[aria-current="true"]'),
    (item) => item.textContent
  ).join('');
}
const originalToast = window.showToast;
const originalConfirm = window.showConfirm;
beforeEach(() => {
  localStorage.removeItem('articleSpeechVoice');
  vi.useFakeTimers();
  window.showToast = vi.fn();
});
afterEach(() => {
  wrapper?.unmount();
  wrapper = undefined;
  vi.useRealTimers();
  vi.unstubAllGlobals();
  window.showToast = originalToast;
  window.showConfirm = originalConfirm;
  vi.mocked(Call.ByName).mockReset();
});

describe('article speech', () => {
  it('reads one language at a time, skipping controls and hidden text', () => {
    const root = document.createElement('div');
    root.innerHTML =
      '<p class="translation-source">An <em>article</em></p>' +
      '<p class="translation-text">文章</p><button>Copy</button><p hidden>Hidden</p><p>End.</p>';
    const original = root.innerHTML;
    const reading = prepareArticleSpeech(root, false, vi.fn());
    expect(reading.sentences.map((item) => item.text)).toEqual(['An article', 'End.']);
    reading.dispose();
    expect(root.innerHTML).toBe(original);
    const translated = prepareArticleSpeech(root, true, vi.fn());
    expect(translated.sentences.map((item) => item.text)).toEqual(['文章', 'End.']);
    translated.dispose();
    expect(root.innerHTML).toBe(original);
  });

  it('keeps a long sentence highlighted across speech engine chunks', () => {
    const text = '长'.repeat(179) + '😀' + '文'.repeat(200);
    const pieces = speechChunks(text);
    expect(pieces.join('')).toBe(text);
    expect(pieces.every((piece) => Array.from(piece).length <= 180)).toBe(true);
    const { view, engine } = setup();
    const root = body(text + '。下一句。');
    view.vm.start(root);
    expect(highlighted(root)).toBe(text + '。');
    engine.speak.mock.calls[0][0].onend?.();
    expect(highlighted(root)).toBe(text + '。');
  });

  it('highlights inline content as one sentence, seeks both ways and cleans up at the end', async () => {
    const { view, engine } = setup();
    const root = document.createElement('div');
    root.innerHTML = '<p>第一句。第二<strong>句话</strong>。第三句！</p><p>Next.</p>';
    const original = root.innerHTML;
    view.vm.start(root);
    expect(highlighted(root)).toBe('第一句。');
    const first = engine.speak.mock.calls[0][0];
    root.querySelector<HTMLElement>('[data-speech-sentence="2"]')!.click();
    expect(highlighted(root)).toBe('第三句！');
    expect(engine.speak.mock.lastCall?.[0].text).toBe('第三句！');
    first.onend?.();
    first.onerror?.();
    expect(highlighted(root)).toBe('第三句！');
    root.querySelector<HTMLElement>('strong span')!.click();
    expect(highlighted(root)).toBe('第二句话。');
    expect(engine.speak.mock.lastCall?.[0].text).toBe('第二句话。');
    await view.vm.$nextTick();
    expect(view.text()).toContain('2 / 4');
    for (const next of ['第三句！', 'Next.', '']) {
      engine.speak.mock.lastCall?.[0].onend?.();
      expect(highlighted(root)).toBe(next);
    }
    expect(root.innerHTML).toBe(original);
    expect(window.showToast).not.toHaveBeenCalled();
  });

  it('keeps a seek paused and leaves selections, links and modifier clicks alone', async () => {
    const { view, engine } = setup();
    const root = document.createElement('div');
    root.innerHTML = '<p>One. <a>Linked</a> sentence. Three.</p>';
    const link = root.querySelector('a')!;
    const linked = vi.fn();
    link.addEventListener('click', linked);
    view.vm.start(root);
    await view.vm.$nextTick();
    const last = root.querySelector<HTMLElement>('[data-speech-sentence="2"]')!;
    root.querySelector<HTMLElement>('a span')!.click();
    expect(linked).toHaveBeenCalledOnce();
    last.dispatchEvent(new MouseEvent('click', { bubbles: true, ctrlKey: true }));
    const selection = vi
      .spyOn(window, 'getSelection')
      .mockReturnValue({ isCollapsed: false } as Selection);
    last.click();
    selection.mockRestore();
    expect(engine.speak).toHaveBeenCalledOnce();
    const [pause, stop] = view.findAll('button');
    await pause.trigger('click');
    last.click();
    expect(highlighted(root)).toBe('Three.');
    expect(engine.speak).toHaveBeenCalledOnce();
    await pause.trigger('click');
    expect(engine.speak.mock.lastCall?.[0].text).toBe('Three.');
    await stop.trigger('click');
    expect(root.querySelector('[data-speech-sentence]')).toBeNull();
    expect(root.querySelector('a')).toBe(link);
    expect(root.textContent).toBe('One. Linked sentence. Three.');
  });

  it('keeps the current sentence and voice picker available after a voice fails', async () => {
    const { view, engine } = setup();
    const viewport = document.createElement('div');
    viewport.dataset.articleContent = '';
    viewport.scrollTo = vi.fn();
    viewport.getBoundingClientRect = () => new DOMRect(0, 20, 400, 300);
    const root = body('First. Second.');
    viewport.append(root);
    view.vm.start(root);
    const next = root.querySelector<HTMLElement>('[data-speech-sentence="1"]')!;
    next.getBoundingClientRect = () => new DOMRect(0, 400, 100, 20);
    engine.speak.mock.calls[0][0].onend?.();
    expect(viewport.scrollTo).toHaveBeenLastCalledWith(expect.objectContaining({ top: 280 }));
    await view.vm.$nextTick();
    await view.get('select').setValue('local-en');
    engine.speak.mock.lastCall?.[0].onerror?.();
    expect(window.showToast).toHaveBeenCalledWith(en.article.speech.failed, 'error');
    await view.vm.$nextTick();
    expect(highlighted(root)).toBe('Second.');
    expect(view.get<HTMLSelectElement>('select').element.value).toBe('');
    await view.get('select').setValue('local-zh');
    expect(engine.speak.mock.lastCall?.[0]).toMatchObject({ text: 'Second.', voice: chinese });
    engine.speak.mock.lastCall?.[0].onend?.();
    expect(root.querySelector('[data-speech-sentence]')).toBeNull();
  });

  it('automatically matches only local voices and ignores late events from replaced playback', async () => {
    const { view, engine } = setup();
    expect(engine.speak).not.toHaveBeenCalled();
    const root = body('Hello. 你好。');
    view.vm.start(root);
    const first = engine.speak.mock.calls[0][0];
    expect(first.voice).toBe(english);
    first.onend?.();
    const second = engine.speak.mock.calls[1][0];
    expect(second.voice).toBe(chinese);
    view.vm.start(root);
    second.onend?.();
    second.onerror?.();
    await view.vm.$nextTick();
    expect(view.text()).toContain('Cloud');
    expect(engine.speak).toHaveBeenCalledTimes(3);
    expect(window.showToast).not.toHaveBeenCalled();
    await view.setProps({ articleId: 2 });
    expect(root.querySelector('[data-speech-sentence]')).toBeNull();
    engine.speak.mock.calls[2][0].onend?.();
    expect(engine.cancel).toHaveBeenCalledTimes(2);
    expect(view.find('[role="group"]').exists()).toBe(false);
  });

  it('pauses, resumes, changes voice and speed and stops explicitly', async () => {
    const { view, engine } = setup();
    view.vm.start(body('First. Second.'));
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

  it('previews the sentence while dragging and commits a seek without resuming', async () => {
    const { view, engine } = setup();
    const root = body('One. Two. Three.');
    view.vm.start(root);
    await view.vm.$nextTick();
    const slider = view.get<HTMLInputElement>('input[type="range"]');
    const pause = view.get('button');
    await pause.trigger('click');
    slider.element.value = '2';
    await slider.trigger('input');
    expect(slider.attributes('aria-valuetext')).toBe('Sentence 3 of 3');
    expect(highlighted(root)).toBe('One.');
    await slider.trigger('change');
    expect(highlighted(root)).toBe('Three.');
    expect(engine.speak).toHaveBeenCalledOnce();
    await pause.trigger('click');
    expect(engine.speak.mock.lastCall?.[0].text).toBe('Three.');
    view.vm.start(body('Just one.'));
    await view.vm.$nextTick();
    expect(view.find('input[type="range"]').exists()).toBe(false);
  });

  it('waits for local voices and cleans up on unmount', async () => {
    const { view, engine } = setup([]);
    const root = body('Hello.');
    view.vm.start(root);
    expect(engine.speak).not.toHaveBeenCalled();
    engine.getVoices.mockReturnValue([english]);
    engine.dispatchEvent(new Event('voiceschanged'));
    expect(engine.speak).toHaveBeenCalledOnce();
    view.unmount();
    expect(root.querySelector('[data-speech-sentence]')).toBeNull();
    wrapper = undefined;
    engine.dispatchEvent(new Event('voiceschanged'));
    await vi.runAllTimersAsync();
    expect(engine.cancel).toHaveBeenCalledOnce();
    expect(engine.getVoices).toHaveBeenCalledTimes(2);
    expect(window.showToast).not.toHaveBeenCalled();
  });

  it('only sends text to an online voice after confirmation for this session', async () => {
    const { view, engine } = setup([remote]);
    window.showConfirm = vi.fn().mockResolvedValueOnce(false).mockResolvedValueOnce(true);
    view.vm.start(body('Hello.'));
    await vi.runAllTimersAsync();
    expect(engine.speak).not.toHaveBeenCalled();
    await view.get('select').setValue('online:cloud');
    expect(engine.speak).not.toHaveBeenCalled();
    await view.get('select').setValue('online:cloud');
    expect(engine.speak.mock.lastCall?.[0].voice).toBe(remote);
    view.vm.start(body('Next.'));
    expect(engine.speak).toHaveBeenCalledOnce();
  });

  it('lists SAPI adapters, pauses them and cancels native playback on article change', async () => {
    vi.mocked(System.IsDesktop).mockReturnValueOnce(true);
    const cancel = vi.fn();
    vi.mocked(Call.ByName)
      .mockResolvedValueOnce([{ id: 'one', name: 'Windows voice' }])
      .mockReturnValueOnce(Object.assign(new Promise<void>(() => {}), { cancel }) as ReturnType<typeof Call.ByName>)
      .mockResolvedValueOnce(undefined);
    window.showConfirm = vi.fn().mockResolvedValue(true);
    const { view, engine } = setup();
    view.vm.start(body('Hello.'));
    await vi.advanceTimersByTimeAsync(0);
    expect(view.text()).toContain('Windows voice');
    await view.get('select').setValue('sapi:one');
    expect(engine.cancel).toHaveBeenCalledOnce();
    expect(Call.ByName).toHaveBeenLastCalledWith(expect.stringMatching(/SpeakWindows$/), 'one', 'Hello.', 1);
    await view.get('button').trigger('click');
    expect(Call.ByName).toHaveBeenLastCalledWith(expect.stringMatching(/PauseWindowsSpeech$/), true);
    await view.setProps({ articleId: 2 });
    expect(cancel).toHaveBeenCalledOnce();
  });

  it('remembers a local choice across articles and lets automatic mode clear it', async () => {
    const { view, engine } = setup();
    view.vm.start(body('Hello.'));
    await view.vm.$nextTick();
    await view.get('select').setValue('local-zh');
    await view.setProps({ articleId: 2 });
    view.vm.start(body('Next.'));
    expect(engine.speak.mock.lastCall?.[0].voice).toBe(chinese);
    await view.vm.$nextTick();
    await view.get('select').setValue('');
    view.vm.stop();
    view.vm.start(body('Next.'));
    expect(engine.speak.mock.lastCall?.[0].voice).toBe(english);
  });

  it('waits for a saved SAPI voice and asks again before sending text', async () => {
    localStorage.setItem('articleSpeechVoice', 'sapi:one');
    vi.mocked(System.IsDesktop).mockReturnValueOnce(true);
    vi.mocked(Call.ByName).mockResolvedValueOnce([{ id: 'one', name: 'Voice' }]);
    window.showConfirm = vi.fn().mockResolvedValue(false);
    const { view, engine } = setup();
    view.vm.start(body('Hello.'));
    await vi.runAllTimersAsync();
    expect(window.showConfirm).toHaveBeenCalledOnce();
    expect(engine.speak).not.toHaveBeenCalled();
    expect(Call.ByName).toHaveBeenCalledOnce();
    expect(localStorage.getItem('articleSpeechVoice')).toBe('sapi:one');
  });

  it('reports missing voices or an unavailable API', async () => {
    const { view, engine } = setup([]);
    const root = body('Hello.');
    view.vm.start(root);
    await vi.runAllTimersAsync();
    expect(root.querySelector('[data-speech-sentence]')).toBeNull();
    expect(window.showToast).toHaveBeenCalledWith(en.article.speech.noVoices, 'error');
    vi.stubGlobal('speechSynthesis', undefined);
    view.vm.start(root);
    expect(window.showToast).toHaveBeenCalledWith(en.article.speech.unsupported, 'error');
    expect(engine.speak).not.toHaveBeenCalled();
  });
});
