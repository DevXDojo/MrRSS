import { describe, expect, it } from 'vitest';
import { createI18n } from 'vue-i18n';
import en from '@/i18n/locales/en';
import zh from '@/i18n/locales/zh';
import { parseShortcutSettings } from '@/composables/ui/shortcutBindings';
import {
  buildSettingsSearchIndex,
  buildSettingsSimilarityRequest,
  findSettings,
} from '@/utils/settingsSearch';
import { settingsSearchCatalog, settingsTabLabels } from './settingsSearch';

const { global } = createI18n({
  legacy: false,
  locale: 'en-US',
  messages: { 'en-US': en, 'zh-CN': zh },
});
const translate = (key: string, locale?: string, params = {}) => global.t(key, params, { locale });
const desktopIndex = buildSettingsSearchIndex(settingsTabLabels, translate, true);
const indexEntries = Object.entries(settingsSearchCatalog);
const settingsTemplates = import.meta.glob<string>('../components/modals/settings/*/*.vue', {
  eager: true,
  import: 'default',
  query: '?raw',
});

describe('settings search catalog', () => {
  it('maps each static setting anchor to one search result in its tab', () => {
    for (const [tab, entries] of indexEntries) {
      const sources = Object.entries(settingsTemplates)
        .filter(([path]) => path.includes('/settings/' + tab + '/'))
        .map(([, source]) => source);
      const anchors = sources.flatMap((source) =>
        Array.from(source.matchAll(/(?<!:)data-setting-id="([\w.]+)"/g), ([, id]) => id)
      );
      const ids = entries
        .filter((entry) => !entry.indirect)
        .map((entry) => entry.id ?? entry.label);

      expect(new Set(anchors).size, tab).toBe(anchors.length);
      expect(ids, tab).toEqual(expect.arrayContaining(anchors));
      expect(anchors, tab).toEqual(
        expect.arrayContaining(
          ids.filter(
            (id) =>
              !/^(ticker_|tableColumn\.|shortcut\.|statistic\.|(?:freshrss|miniflux)(?:\.|Integration))/.test(
                id
              )
          )
        )
      );
    }
  });

  it('uses unique stable targets, valid parent paths and bilingual translations', () => {
    for (const [tab, entries] of indexEntries) {
      const ids = new Set(entries.map((entry) => entry.id ?? entry.label));
      expect(ids.size, tab).toBe(entries.length);
      for (const entry of entries) {
        if (entry.parent) expect(ids.has(entry.parent), entry.label).toBe(true);
        const keys = [
          entry.label,
          entry.description,
          entry.option,
          ...(entry.options ?? []),
          ...Object.values(entry.paramLabels ?? {}),
        ];
        for (const key of keys) {
          if (!key) continue;
          expect(global.te(key, 'en-US'), key).toBe(true);
          expect(global.te(key, 'zh-CN'), key).toBe(true);
        }
      }
    }
  });

  it('can find every indexed setting by its display name in either language', () => {
    const chineseIndex = buildSettingsSearchIndex(
      settingsTabLabels,
      (key, locale, params) => translate(key, locale ?? 'zh-CN', params),
      true
    );
    for (const source of [desktopIndex, chineseIndex]) {
      const labels = new Map<string, string[]>();
      for (const result of source)
        labels.set(result.label, [...(labels.get(result.label) ?? []), result.id]);
      for (const [label, ids] of labels) {
        const results = findSettings(desktopIndex, label).map(({ id }) => id);
        expect(results, label).toEqual(expect.arrayContaining(ids));
        if (ids.length === 1) expect(results[0], label).toBe(ids[0]);
      }
    }
  });

  it('provides ordered fallback targets for hidden controls and form fields', () => {
    const endpoint = findSettings(desktopIndex, 'DeepL endpoint')[0];
    expect(endpoint?.target).toBe('setting.content.deeplEndpoint');
    expect(endpoint?.fallback.slice(0, 2)).toEqual([
      'setting.content.translationProvider',
      'setting.content.enableTranslation',
    ]);
    expect(endpoint?.path).toMatch(/Translation.*DeepL/);

    const profile = findSettings(desktopIndex, 'openai base url')[0];
    expect(profile?.id).toBe('ai:setting.ai.aiEndpoint');
    expect(profile?.target).toBeUndefined();
    expect(profile?.fallback[0]).toBe('setting.ai.addProfile');
  });

  it('hides desktop-only settings and nested desktop controls in server mode', () => {
    const serverIndex = buildSettingsSearchIndex(settingsTabLabels, translate, false);
    expect(serverIndex.some(({ id }) => id === 'general:setting.database.backup')).toBe(false);
    expect(serverIndex.some(({ id }) => id === 'general:setting.ticker.fontSize')).toBe(false);
    expect(serverIndex.some(({ id }) => id === 'shortcuts:shortcut.toggleTicker')).toBe(false);
    expect(serverIndex.some(({ id }) => id === 'general:setting.database.dataDirectory')).toBe(
      false
    );
    expect(findSettings(desktopIndex, '桌面新闻滚动条')[0]?.target).toBe('setting.ticker.title');
  });
});

describe('searching by keyboard shortcut', () => {
  it.each([
    ['Shift+R', 'refreshFeeds', 'Shift+r'],
    ['shift r', 'refreshFeeds', 'Shift+r'],
    ['/', 'focusSearch', '/'],
    ['1', 'goToAllArticles', '1'],
    ['↵', 'openArticle', 'Enter'],
  ])('finds the current binding for %s', (query, action, shortcut) => {
    expect(findSettings(desktopIndex, query)).toMatchObject([
      { id: 'shortcuts:shortcut.' + action, shortcut },
    ]);
  });

  it('uses saved bindings, including cleared shortcuts, and accepts common modifier spellings', () => {
    const shortcuts = parseShortcutSettings(
      '{"refreshFeeds":"Ctrl+Shift+k","focusSearch":"","toggleFavoriteStatus":"Meta++","nextArticle":42}'
    );
    const index = buildSettingsSearchIndex(settingsTabLabels, translate, true, shortcuts);

    expect(findSettings(index, '⇧⌃K')[0]?.id).toBe('shortcuts:shortcut.refreshFeeds');
    expect(findSettings(index, 'Shift + Control + K')[0]?.id).toBe(
      'shortcuts:shortcut.refreshFeeds'
    );
    expect(findSettings(index, 'Cmd++')[0]?.id).toBe('shortcuts:shortcut.toggleFavoriteStatus');
    expect(findSettings(index, 'j')[0]?.id).toBe('shortcuts:shortcut.nextArticle');
    expect(findSettings(index, '/')).toEqual([]);
    expect(findSettings(index, 'shift+r')).toEqual([]);
    expect(parseShortcutSettings('{broken').refreshFeeds).toBe('Shift+r');
  });

  it('respects desktop-only bindings on the server', () => {
    const index = buildSettingsSearchIndex(settingsTabLabels, translate, false);
    expect(findSettings(index, 'Shift+T')).toEqual([]);
  });
});

describe('settings intent ranking', () => {
  it.each([
    ['怎么切换到深色模式？', 'general:setting.general.theme'],
    ['关掉暗黑模式', 'general:setting.general.theme'],
    ['主题色', 'general:setting.general.themeColor'],
    ['accent color', 'general:setting.general.themeColor'],
    ['科技蓝', 'general:setting.general.themeColor'],
    ['深色模试', 'general:setting.general.theme'],
    ['怎么把文章里的字放大？', 'reading:setting.typography.contentFontSize'],
    ['我想放大界面字体', 'general:setting.general.uiFontSize'],
    ['能不能每隔几分钟检查新文章', 'general:setting.update.autoUpdateInterval'],
    ['不要再自动刷新订阅了', 'general:setting.feed.refreshMode'],
    ['翻译后不显示原文', 'content:setting.content.translationOnlyMode'],
    ['关掉AI对话的历史记录', 'ai:setting.ai.saveChatHistory'],
    ['订阅连不上走代理', 'network:setting.network.enableProxy'],
    ['设置ＳＯＣＫＳ５代理', 'network:setting.network.proxyType'],
    ['porxy host', 'network:setting.network.proxyHost'],
    ['change miniflux server url', 'plugins:miniflux.serverUrl'],
    ['go to next article shortcut', 'shortcuts:shortcut.nextArticle'],
    ['ui_font_size', 'general:setting.general.uiFontSize'],
    ['where can i back up my subscriptions', 'feeds:modal.opml.export'],
    ['make article text bigger please', 'reading:setting.typography.contentFontSize'],
  ])('interprets %s', (query, id) => {
    expect(findSettings(desktopIndex, query)[0]?.id).toBe(id);
  });

  it.each([
    ['Fresh RSS 地址', 'plugins:freshrss.serverUrl'],
    ['fresh rss server address', 'plugins:freshrss.serverUrl'],
    ['RSSHub token', 'plugins:setting.rsshub.apiKey'],
    ['离线缓存图片大小', 'general:setting.database.mediaCacheMaxSize'],
    ['24h', 'reading:setting.reading.timeFormat'],
    ['侧栏不想看未读数字', 'reading:setting.reading.showUnreadCounts'],
    ['关闭自动更新软件', 'general:setting.update.updateCheckEnabled'],
    [
      'Stop the app from automatically checking for new versions',
      'general:setting.update.updateCheckEnabled',
    ],
  ])('prioritizes qualified setting names and common shorthand in %s', (query, id) => {
    expect(findSettings(desktopIndex, query)[0]?.id).toBe(id);
  });

  it.each([
    ['prxoy prt', 'network:setting.network.proxyPort'],
    ['代理端囗', 'network:setting.network.proxyPort'],
    ['AI 翻译 model', 'content:translationProfile'],
    ['AI 摘要模型', 'content:summaryProfile'],
    ['日文翻成中文', 'content:setting.content.targetLanguage'],
    ['Open AI API address', 'ai:setting.ai.aiEndpoint'],
    ['弹幕速度', 'general:setting.ticker.speed'],
    ['跑马灯位置', 'general:setting.ticker.position'],
    ['电脑开机之后在后台自动打开', 'general:setting.general.startupMinimized'],
    ['检查 RSSHub 是否连通', 'plugins:setting.rsshub.testConnection'],
  ])('recognizes abbreviated, colloquial, or mistyped queries for %s', (query, id) => {
    expect(findSettings(desktopIndex, query)[0]?.id).toBe(id);
  });

  it.each([
    ['文章 font size', 'reading:setting.typography.contentFontSize'],
    ['正文 font family', 'reading:setting.typography.contentFontFamily'],
    ['Miniflux API 密码', 'plugins:miniflux.apiPassword'],
  ])('drops partial matches that ignore part of the mixed-language query %s', (query, id) => {
    expect(findSettings(desktopIndex, query).map((result) => result.id)).toEqual([id]);
  });

  it('finds the database backup action when searching for settings backups', () => {
    expect(findSettings(desktopIndex, '备份设置文件')[0]?.id).toBe('general:setting.database.backup');
  });

  it.each(['文章 font rocket', '打印设置文件', 'Fresh RSS moon landing'])(
    'does not infer a setting from an isolated familiar word in %s',
    (query) => expect(findSettings(desktopIndex, query)).toEqual([])
  );

  it.each([
    ['睡前刷资讯页面白得刺眼', 'general:setting.general.theme'],
    ['鼠标路过标题没点，怎么一下就变成读过了', 'reading:setting.reading.hoverMarkAsRead'],
    ['新闻里的文字看不清，能调大一些吗', 'reading:setting.typography.contentFontSize'],
    ['想把旧阅读器的订阅文件搬过来', 'feeds:modal.opml.import'],
    ['The menu labels are too small to make out', 'general:setting.general.uiFontSize'],
    [
      'Can it translate a story immediately when I view it?',
      'content:setting.content.translationTriggerMode',
    ],
    ['I would like a monthly budget for my prompts', 'ai:setting.ai.setUsageLimit'],
  ])('matches a description of what the user wants to do: %s', (query, expected) => {
    expect(findSettings(desktopIndex, query)[0]?.id).toBe(expected);
  });

  it('only considers settings with intent clues for semantic search', () => {
    const query = '点窗口右上角的叉之后别退出，能留在系统里吗';
    expect(findSettings(desktopIndex, query)).toEqual([]);
    expect(
      buildSettingsSimilarityRequest(desktopIndex, query)?.candidates.map(({ id }) => id)
    ).toContain('general:setting.general.closeToTray');
    expect(buildSettingsSimilarityRequest(desktopIndex, '能给每篇文章手写批注吗')).toBeNull();
    expect(
      buildSettingsSimilarityRequest(
        desktopIndex,
        'How can I tell how long I have been reading an article?'
      )
    ).toBeNull();
  });

  it.each([
    ['白天也被那个白色窗口亮瞎了，主要是睡前看', 'general:setting.general.theme'],
    ['能把阅读器侧栏的字弄得醒目一点吗？太小了', 'general:setting.general.uiFontSize'],
    [
      '小图挤在每条新闻旁边，看标题有点烦，想隐藏',
      'reading:setting.reading.showArticlePreviewImages',
    ],
    ['跳到网页才能看到后半段，能不能直接在这读完全篇', 'reading:setting.feed.enableFullTextFetch'],
    [
      '页面读了一半就合上电脑了，后面打开的位置接不上',
      'reading:setting.reading.rememberArticlePosition',
    ],
    [
      'I accidentally moved my cursor over a post and it was marked read',
      'reading:setting.reading.hoverMarkAsRead',
    ],
    ['我点关闭按钮但希望软件留在后台继续刷订阅', 'general:setting.general.closeToTray'],
    ['不想让它自己在后台拉取更新，有需要我才刷', 'general:setting.feed.refreshMode'],
    ['我这儿一离线，列表里的图就都看不到了', 'general:setting.database.mediaCacheEnabled'],
    ['我要换电脑了，导出所有源的清单', 'feeds:modal.opml.export'],
    ['别让它记得我的聊天对话', 'ai:setting.ai.saveChatHistory'],
  ])('recognizes intent clues spread across the query: %s', (query, expected) => {
    expect(findSettings(desktopIndex, query)[0]?.id).toBe(expected);
  });

  it.each([
    [
      '首页列表有一堆封面把文字挤窄了，能关掉它们吗',
      'reading:setting.reading.showArticlePreviewImages',
    ],
    [
      'Take the pictures away from beside the headlines in my list',
      'reading:setting.reading.showArticlePreviewImages',
    ],
    [
      'The story cuts off, and visiting the original website is the only way to finish it',
      'reading:setting.feed.enableFullTextFetch',
    ],
    [
      'If I hover without clicking the post is marked as read anyway',
      'reading:setting.reading.hoverMarkAsRead',
    ],
    ['出门网络没了，那些图也想照常看到', 'general:setting.database.mediaCacheEnabled'],
    [
      'Let the post photos stay available when I have no signal',
      'general:setting.database.mediaCacheEnabled',
    ],
    ['Please stop retaining old chat messages between sessions', 'ai:setting.ai.saveChatHistory'],
    ['Don’t keep a record of what I say to the AI next time', 'ai:setting.ai.saveChatHistory'],
    [
      '这条新闻几小时前就发了，等它出现在订阅里怎么这么久',
      'general:setting.update.autoUpdateInterval',
    ],
    ['想把工具栏的标签再调大一点', 'general:setting.general.uiFontSize'],
    ['系统一启动这个阅读器就自动打开，可以设置吗', 'general:setting.general.startupOnBoot'],
    [
      'The article here ends mid-sentence. The full story is on the original page',
      'reading:setting.feed.enableFullTextFetch',
    ],
    ['I only want it to fetch new posts when I hit refresh', 'general:setting.feed.refreshMode'],
    ['The post itself is way too long', 'content:setting.content.enableSummary'],
  ])('distinguishes the requested outcome in %s', (query, expected) => {
    expect(findSettings(desktopIndex, query)[0]?.id).toBe(expected);
  });

  it('returns distinct settings for distinct clauses', () => {
    expect(
      findSettings(desktopIndex, '深色模式和翻译完只看中文')
        .slice(0, 2)
        .map(({ id }) => id)
    ).toEqual(['general:setting.general.theme', 'content:setting.content.translationOnlyMode']);
    expect(
      findSettings(desktopIndex, 'dark mode and import OPML')
        .slice(0, 2)
        .map(({ id }) => id)
    ).toEqual(['general:setting.general.theme', 'feeds:modal.opml.import']);
    expect(
      findSettings(desktopIndex, '想把旧阅读器的订阅文件搬过来，再切到深色模式')
        .slice(0, 2)
        .map(({ id }) => id)
    ).toEqual(['feeds:modal.opml.import', 'general:setting.general.theme']);
    expect(
      findSettings(desktopIndex, '关掉缩略图。订阅多久更新？')
        .slice(0, 2)
        .map(({ id }) => id)
    ).toEqual([
      'reading:setting.reading.showArticlePreviewImages',
      'general:setting.update.autoUpdateInterval',
    ]);
  });

  it.each([
    ['导入和导出订阅', ['feeds:modal.opml.import', 'feeds:modal.opml.export']],
    ['import and export subscriptions', ['feeds:modal.opml.import', 'feeds:modal.opml.export']],
    ['OPML 导出和导入', ['feeds:modal.opml.export', 'feeds:modal.opml.import']],
    ['导入或导出规则', ['rules:setting.rule.importRules', 'rules:setting.rule.exportRules']],
    ['Miniflux 用户名和密码', ['plugins:miniflux.username', 'plugins:miniflux.apiPassword']],
    [
      'proxy host or port',
      ['network:setting.network.proxyHost', 'network:setting.network.proxyPort'],
    ],
    [
      'API key and endpoint DeepL',
      ['content:setting.content.deeplApiKey', 'content:setting.content.deeplEndpoint'],
    ],
  ])('uses the shared subject for coordinated settings in %s', (query, ids) => {
    expect(findSettings(desktopIndex, query).map(({ id }) => id)).toEqual(ids);
  });

  it.each([
    [
      '关闭翻译和摘要',
      ['content:setting.content.enableTranslation', 'content:setting.content.enableSummary'],
    ],
    [
      'enable summary and translation',
      ['content:setting.content.enableSummary', 'content:setting.content.enableTranslation'],
    ],
    [
      '启用翻译、摘要和 AI 聊天',
      [
        'content:setting.content.enableTranslation',
        'content:setting.content.enableSummary',
        'ai:setting.ai.aiChatEnabled',
      ],
    ],
    [
      '正文大小和行距',
      [
        'reading:setting.typography.contentFontSize',
        'reading:setting.typography.contentLineHeight',
      ],
    ],
    [
      '导入和导出订阅。主题色。',
      ['feeds:modal.opml.import', 'feeds:modal.opml.export', 'general:setting.general.themeColor'],
    ],
    ['在哪里导入或导出订阅数据', ['feeds:modal.opml.import', 'feeds:modal.opml.export']],
  ])('keeps the named controls and omits unrelated partial results in %s', (query, ids) => {
    expect(findSettings(desktopIndex, query).map(({ id }) => id)).toEqual(ids);
  });

  it.each([
    ['导入订阅和导出规则', ['feeds:modal.opml.import', 'rules:setting.rule.exportRules']],
    [
      '导入和导出订阅，然后切到深色模式',
      ['feeds:modal.opml.import', 'feeds:modal.opml.export', 'general:setting.general.theme'],
    ],
    [
      'dark mode. proxy port.',
      ['general:setting.general.theme', 'network:setting.network.proxyPort'],
    ],
  ])('keeps independently qualified settings in %s', (query, ids) => {
    expect(
      findSettings(desktopIndex, query)
        .slice(0, ids.length)
        .map(({ id }) => id)
    ).toEqual(ids);
  });

  it('does not take a standalone action from a query about an unsupported subject', () => {
    expect(findSettings(desktopIndex, 'import and export photos')).toEqual([]);
    expect(findSettings(desktopIndex, '导入和导出木星文件')).toEqual([]);
  });

  it.each([
    ['最多给图片缓存多少磁盘空间', 'general:setting.database.mediaCacheMaxSize'],
    ['set a cap on image cache storage', 'general:setting.database.mediaCacheMaxSize'],
    ['给数据库缓存设置大小限制', 'general:setting.database.maxCacheSize'],
    ['文章缓存上限', 'general:setting.database.maxCacheSize'],
    ['清理图片缓存', 'general:setting.database.mediaCacheCleanup'],
  ])('distinguishes cache capacity and cleanup controls in %s', (query, id) => {
    expect(findSettings(desktopIndex, query)[0]?.id).toBe(id);
  });

  it.each(['最大缓存大小', 'max cache size'])(
    'keeps both distinct controls findable by %s',
    (query) => {
      expect(
        findSettings(desktopIndex, query)
          .slice(0, 2)
          .map(({ label }) => label)
      ).toEqual(['Max Database Size', 'Max Media Cache Size']);
    }
  );

  it('keeps the exact match ahead of unrelated popular entries and rejects noise', () => {
    expect(
      findSettings(desktopIndex, 'dark mode', (id) => (id.startsWith('feeds:') ? 100 : 0))[0]?.id
    ).toBe('general:setting.general.theme');
    expect(findSettings(desktopIndex, '量子火箭发射器')).toEqual([]);
    expect(findSettings(desktopIndex, 'xkqdjfpl')).toEqual([]);
    expect(findSettings(desktopIndex, '  ??  ')).toEqual([]);
  });

  it.each([
    'Can I crop a landscape photo offline and upload it to the original website?',
    '能把列表里的图片自动发给所有订阅者收藏吗',
  ])('leaves image editing and distribution requests without a result: %s', (query) => {
    expect(findSettings(desktopIndex, query)).toEqual([]);
    expect(buildSettingsSimilarityRequest(desktopIndex, query)).toBeNull();
  });
});

describe('settings related to a reported translation failure', () => {
  const aiTranslation = {
    translation_enabled: true,
    translation_provider: 'ai',
    proxy_enabled: true,
  };
  const search = (query: string, context = aiTranslation) =>
    findSettings(desktopIndex, query, undefined, context);

  it('finds translation, active proxy and AI profile controls together', () => {
    const results = search('翻译报错');
    expect(results.map(({ id }) => id)).toEqual([
      'content:setting.content.translationProvider',
      'network:setting.network.proxyHost',
      'content:translationProfile',
      'ai:setting.ai.aiProfiles',
      'ai:setting.ai.testAllProfiles',
    ]);
    expect(
      results.every(
        ({ hintKey }) => hintKey && global.te(hintKey, 'en-US') && global.te(hintKey, 'zh-CN')
      )
    ).toBe(true);
  });

  it('offers to enable translation when the saved AI provider is inactive', () => {
    expect(
      search('Article translation keeps failing', {
        ...aiTranslation,
        translation_enabled: false,
        proxy_enabled: false,
      }).map(({ id }) => id)
    ).toEqual([
      'content:setting.content.enableTranslation',
      'content:setting.content.translationProvider',
      'network:setting.network.enableProxy',
    ]);
  });

  it('suggests the current non-AI provider fields without AI controls', () => {
    expect(
      search('DeepL gives me an error every time', {
        ...aiTranslation,
        translation_provider: 'deepl',
      }).map(({ id }) => id)
    ).toEqual([
      'content:setting.content.translationProvider',
      'network:setting.network.proxyHost',
      'content:setting.content.deeplApiKey',
      'content:setting.content.deeplEndpoint',
    ]);
  });

  it('does not treat a display preference or an unrelated error as a translation failure', () => {
    expect(search('翻译后不显示原文')[0]?.id).toBe('content:setting.content.translationOnlyMode');
    expect(search('翻译正常，但是 RSS 刷新失败')[0]?.id).toBe('general:setting.feed.refreshMode');
    expect(
      search('翻译正常，但是 RSS 刷新失败').some(({ tab }) => tab === 'content' || tab === 'ai')
    ).toBe(false);
  });

  it('keeps the troubleshooting hint when a second clause names the same control', () => {
    expect(search('Translation failed. Proxy Host.').slice(0, 2)).toMatchObject([
      {
        id: 'content:setting.content.translationProvider',
        hintKey: 'setting.search.translationServiceHint',
      },
      { id: 'network:setting.network.proxyHost', hintKey: 'setting.search.connectionProxyHint' },
    ]);
  });

  it('shows an unrelated preference named after a troubleshooting request', () => {
    expect(
      search('Translation failed but I want to hide thumbnails')
        .slice(0, 2)
        .map(({ id }) => id)
    ).toEqual([
      'content:setting.content.translationProvider',
      'reading:setting.reading.showArticlePreviewImages',
    ]);
  });
});

describe('functionally related troubleshooting settings', () => {
  it.each([
    [
      '全文抓取一直超时',
      ['reading:setting.feed.enableFullTextFetch', 'network:setting.network.enableProxy'],
    ],
    [
      '订阅拉取失败',
      [
        'general:setting.feed.refreshMode',
        'network:setting.feed.retryTimeout',
        'feeds:modal.feed.manageFeeds',
      ],
    ],
    [
      'AI 聊天一直卡住',
      ['ai:setting.ai.aiChatEnabled', 'ai:aiChatProfile', 'ai:setting.ai.testAllProfiles'],
    ],
    [
      'AI 摘要服务出错',
      [
        'content:setting.content.summaryProvider',
        'content:summaryProfile',
        'ai:setting.ai.testAllProfiles',
      ],
    ],
    [
      '规则不起作用怎么检查',
      ['rules:modal.rule.rules', 'rules:modal.rule.condition', 'rules:modal.rule.actions'],
    ],
    [
      "Filters defined in my automation rules don't work anymore",
      ['rules:modal.rule.rules', 'rules:modal.rule.condition', 'rules:modal.rule.actions'],
    ],
    [
      'FreshRSS keeps failing to sync',
      [
        'plugins:freshrssIntegration',
        'plugins:freshrss.serverUrl',
        'network:setting.network.enableProxy',
      ],
    ],
    ['Fresh RSS 同步失败', ['plugins:freshrssIntegration', 'plugins:freshrss.serverUrl']],
    ['Miniflux 登不上', ['plugins:minifluxIntegration', 'plugins:miniflux.apiPassword']],
    [
      'The keyboard shortcuts stopped working',
      ['shortcuts:setting.shortcut.shortcutsEnabled', 'shortcuts:common.action.resetToDefault'],
    ],
    [
      '统计页打不开了，一直没反应',
      ['statistics:setting.statistic.statistics', 'statistics:setting.statistic.customRange'],
    ],
    [
      '检查新版本失败',
      ['about:setting.update.checkForUpdates', 'general:setting.update.updateCheckEnabled'],
    ],
  ])('connects controls that can help with %s', (query, expected) => {
    expect(
      findSettings(desktopIndex, query, undefined, {
        ai_chat_enabled: true,
        summary_enabled: true,
        summary_provider: 'ai',
      }).map(({ id }) => id)
    ).toEqual(expect.arrayContaining(expected));
  });

  it.each([
    'Translation is fine, but my automation rules no longer apply',
    'The automation rules I added no longer apply after the feed refresh',
  ])('keeps symptoms with the feature whose behavior was reported: %s', (query) => {
    expect(findSettings(desktopIndex, query).map(({ id }) => id)).toEqual([
      'rules:modal.rule.rules',
      'rules:modal.rule.condition',
      'rules:modal.rule.actions',
    ]);
  });
});

describe('settings related to completing a task', () => {
  it.each([
    [
      '我想在没网的地方读文章',
      [
        'reading:setting.feed.enableFullTextFetch',
        'general:setting.database.mediaCacheEnabled',
        'reading:setting.reading.autoShowAllContent',
      ],
    ],
    ['我要换台电脑，想带走订阅列表', ['feeds:modal.opml.export', 'feeds:modal.opml.import']],
    ['刚重装系统想恢复备份里的订阅', ['feeds:modal.opml.import', 'feeds:modal.opml.export']],
    [
      '重新装系统后想把订阅从之前的文件恢复进来',
      ['feeds:modal.opml.import', 'feeds:modal.opml.export'],
    ],
    [
      '怎么阅读外文新闻',
      [
        'content:setting.content.enableTranslation',
        'content:setting.content.targetLanguage',
        'content:setting.content.translationTriggerMode',
      ],
    ],
    [
      'Can the reader check for new posts every 30 minutes?',
      ['general:setting.update.autoUpdateInterval', 'general:setting.feed.refreshMode'],
    ],
    [
      'The new posts take too long to arrive. How do I check for them more often?',
      ['general:setting.update.autoUpdateInterval', 'general:setting.feed.refreshMode'],
    ],
    [
      '在没有信号的地方读文章也想看到配图',
      [
        'general:setting.database.mediaCacheEnabled',
        'reading:setting.feed.enableFullTextFetch',
        'reading:setting.reading.autoShowAllContent',
      ],
    ],
    [
      '我只用键盘翻新闻',
      [
        'shortcuts:setting.shortcut.shortcutsEnabled',
        'shortcuts:shortcut.nextArticle',
        'shortcuts:shortcut.previousArticle',
      ],
    ],
    [
      '全程用键盘翻新闻和打开文章',
      [
        'shortcuts:setting.shortcut.shortcutsEnabled',
        'shortcuts:shortcut.nextArticle',
        'shortcuts:shortcut.openArticle',
      ],
    ],
    [
      'I want to follow a FreshRSS instance in this reader',
      ['plugins:freshrssIntegration', 'plugins:freshrss.serverUrl', 'plugins:freshrss.apiPassword'],
    ],
    [
      'How do I connect Miniflux to my reader?',
      [
        'plugins:minifluxIntegration',
        'plugins:miniflux.serverUrl',
        'plugins:miniflux.apiPassword',
        'plugins:miniflux.syncNow',
      ],
    ],
  ])('shows the controls needed for %s', (query, expected) => {
    const ids = findSettings(desktopIndex, query).map(({ id }) => id);
    expect(ids[0]).toBe(expected[0]);
    expect(ids).toEqual(expect.arrayContaining(expected));
  });

  it('adds an actual prerequisite for a named control without a dedicated workflow', () => {
    const results = findSettings(desktopIndex, 'Where can I change Proxy Port?');
    expect(results.slice(0, 2).map(({ id }) => id)).toEqual([
      'network:setting.network.proxyPort',
      'network:setting.network.enableProxy',
    ]);
  });
});
