import type { SettingsData } from '@/types/settings';
import { articleImage, externalImageAction, offlineConnection } from './settingsSearchSignals';

export type SettingsSearchContext = Partial<
  Pick<
    SettingsData,
    | 'translation_enabled'
    | 'translation_provider'
    | 'summary_enabled'
    | 'summary_provider'
    | 'proxy_enabled'
    | 'ai_chat_enabled'
    | 'ai_search_enabled'
  >
>;

interface RelatedSetting {
  id: string;
  hintKey?: string;
}

interface TroubleshootingIntent {
  feature: RegExp;
  symptom?: RegExp;
  exclude?: RegExp;
  controls: (context?: SettingsSearchContext) => RelatedSetting[];
}

const failure =
  /报错|报.{0,5}错误|失败|出错|异常|故障|(?:无|没(?:有)?)(?:反应|响应)|用不了|不能用|打不开|不生效|不起作用|不触发|无法|不能翻|译不出|翻不出|连不[上到]|超时|卡住|不工作|失灵|失效|(?:一直|迟迟|始终).{0,6}(?:没|未|不)|\b(?:errors?|fail(?:s|ed|ing|ure)?|went wrong|timeout|timed out|stuck|unavailable|(?:doesnt|dont|didnt|wont|no longer|never) (?:work|respond|apply|run|fire|trigger|take effect)|not working|stop(?:s|ped)? working|(?:wont|cant) (?:translate|connect|sync|update|load|import|export)|unauthorized|rate limit|40[01349]|429|50[0234])\b/u;

const translationSubject =
  /翻译|译文|译不出|翻不出|\b(?:translat(?:e|es|ed|ing|ion|or)|deepl|google translate|baidu translate)\b/u;
const summarySubject = /摘要|总结|概括|\b(?:summar(?:y|ies|ize|izi?ng)|synopsis)\b/u;
const readerProviders = {
  freshrss: /\bfresh\s?rss\b/u,
  miniflux: /\bminiflux\b/u,
};
const readerSyncFailure = new RegExp(
  `${failure.source}|登不[上进]|无法登录|登录失败|\\b(?:cant|wont) (?:log|sign) in\\b`,
  'u'
);

const translationProviderSettings: Readonly<Record<string, readonly string[]>> = {
  google: ['setting.content.googleTranslateEndpoint'],
  deepl: ['setting.content.deeplApiKey', 'setting.content.deeplEndpoint'],
  baidu: ['setting.content.baiduAppId', 'setting.content.baiduSecretKey'],
  microsoft: ['setting.content.microsoftApiKey', 'setting.content.microsoftRegion'],
  tencent: ['setting.content.tencentSecretId', 'setting.content.tencentSecretKey'],
  custom: ['setting.translation.custom.endpoint', 'setting.translation.custom.method'],
};

function target(id: string, reason?: string): RelatedSetting {
  return reason ? { id, hintKey: 'setting.search.' + reason } : { id };
}

function networkProxy(context?: SettingsSearchContext): RelatedSetting {
  return target(
    context?.proxy_enabled
      ? 'network:setting.network.proxyHost'
      : 'network:setting.network.enableProxy',
    'connectionProxyHint'
  );
}

const aiProfiles = 'ai:setting.ai.aiProfiles';
const aiTest = 'ai:setting.ai.testAllProfiles';

function translationControls(context?: SettingsSearchContext): RelatedSetting[] {
  const service = target('content:setting.content.translationProvider', 'translationServiceHint');
  const proxy = networkProxy(context);

  if (context?.translation_enabled === false) {
    return [
      target('content:setting.content.enableTranslation', 'translationDisabledHint'),
      service,
      proxy,
    ];
  }
  if (context?.translation_enabled && context.translation_provider === 'ai') {
    return [
      service,
      proxy,
      target('content:translationProfile', 'translationAIHint'),
      target(aiProfiles, 'translationAIHint'),
      target(aiTest, 'translationAITestHint'),
    ];
  }

  const fields = translationProviderSettings[context?.translation_provider ?? ''] ?? [];
  return [
    service,
    proxy,
    ...fields.map((label) => target('content:' + label, 'translationProviderHint')),
  ];
}

function aiFeatureControls(feature: 'Chat' | 'Search', context?: SettingsSearchContext) {
  const enabled = feature === 'Chat' ? context?.ai_chat_enabled : context?.ai_search_enabled;
  const toggle = target('ai:setting.ai.ai' + feature + 'Enabled');
  if (enabled === false) return [toggle];
  return [
    toggle,
    target('ai:ai' + feature + 'Profile'),
    target(aiProfiles),
    target(aiTest),
    networkProxy(context),
  ];
}

// Order more specific feature signatures before general ones. Each clause must
// supply both the feature and a symptom, so an error in another clause cannot
// expand an otherwise ordinary settings query.
const troubleshooting: readonly TroubleshootingIntent[] = [
  { feature: translationSubject, controls: translationControls },
  {
    feature: summarySubject,
    controls: (context) => {
      const toggle = target('content:setting.content.enableSummary');
      if (context?.summary_enabled === false) return [toggle];
      const provider = target('content:setting.content.summaryProvider');
      if (context?.summary_enabled && context.summary_provider === 'ai') {
        return [
          provider,
          target('content:summaryProfile'),
          target(aiProfiles),
          target(aiTest),
          networkProxy(context),
        ];
      }
      return [provider, target('content:setting.content.summaryTriggerMode')];
    },
  },
  {
    feature:
      /ai.{0,4}(?:聊天|对话)|文章问答|\b(?:ai chat|ai conversation|chat with (?:this|an) article)\b/u,
    controls: (context) => aiFeatureControls('Chat', context),
  },
  {
    feature: /ai.{0,4}搜索|语义搜索|\b(?:ai search|semantic search)\b/u,
    controls: (context) => aiFeatureControls('Search', context),
  },
  {
    feature:
      /ai.{0,4}(?:配置|接口|连接|模型)|(?:大模型|openai|ollama|deepseek).{0,4}(?:配置|连接|接口)|\b(?:ai|llm|openai|ollama|deepseek) (?:profile|connection|endpoint|model)\b/u,
    controls: (context) => [target(aiProfiles), target(aiTest), networkProxy(context)],
  },
  {
    feature: /rsshub/u,
    controls: (context) => [
      target('plugins:setting.rsshub.enabled'),
      target('plugins:setting.rsshub.endpoint'),
      target('plugins:setting.rsshub.testConnection'),
      networkProxy(context),
    ],
  },
  ...Object.entries(readerProviders).map(([provider, feature]) => ({
    feature,
    symptom: readerSyncFailure,
    controls: (context?: SettingsSearchContext) => [
      target('plugins:' + provider + 'Integration'),
      target('plugins:' + provider + '.serverUrl'),
      target('plugins:' + provider + '.apiPassword'),
      networkProxy(context),
    ],
  })),
  ...(
    [
      ['notion', /\bnotion\b/u, 'apiKey'],
      ['obsidian', /黑曜石|\bobsidian\b/u, 'vaultPath'],
      ['siyuan', /思源|\bsiyuan\b/u, 'endpoint'],
      ['zotero', /\bzotero\b/u, 'apiKey'],
    ] as const
  ).map(([provider, feature, field]) => ({
    feature,
    controls: () => [
      target('plugins:setting.plugins.' + provider + '.integration'),
      target('plugins:setting.plugins.' + provider + '.' + field),
    ],
  })),
  {
    feature:
      /(?:导入|恢复).{0,8}(?:订阅|opml)|opml.{0,5}导入|\b(?:(?:import(?:ing)?|restor(?:e|ing)) (?:\w+ ){0,2}(?:opml|feeds|subscriptions)|opml import)\b/u,
    controls: () => [target('feeds:modal.opml.import'), target('feeds:modal.feed.manageFeeds')],
  },
  {
    feature:
      /(?:导出|备份).{0,8}(?:订阅|opml)|opml.{0,5}导出|\b(?:(?:export(?:ing)?|back up) (?:\w+ ){0,2}(?:opml|feeds|subscriptions)|opml export)\b/u,
    controls: () => [target('feeds:modal.opml.export'), target('feeds:modal.feed.manageFeeds')],
  },
  {
    feature: /opml/u,
    controls: () => [
      target('feeds:setting.database.dataManagement'),
      target('feeds:modal.feed.manageFeeds'),
    ],
  },
  {
    feature: /全文|抓取正文|读取正文|\b(?:full text|full article|fetch (?:the )?article body)\b/u,
    controls: (context) => [
      target('reading:setting.feed.enableFullTextFetch'),
      networkProxy(context),
      target('network:setting.feed.retryTimeout'),
    ],
  },
  {
    feature:
      /(?:订阅|rss).{0,6}(?:刷新|更新|拉取)|(?:更新|刷新|拉取).{0,6}(?:订阅|源)|\b(?:feeds? (?:refresh|updates?)|refresh(?:ing)? (?:my |the )?feeds?|(?:rss|subscriptions?) (?:stopped|wont))\b/u,
    controls: (context) => [
      target('general:setting.feed.refreshMode'),
      target('network:setting.feed.retryTimeout'),
      networkProxy(context),
      target('feeds:modal.feed.manageFeeds'),
    ],
  },
  {
    feature: /代理|socks5|\bproxy\b/u,
    controls: (context) => [
      networkProxy(context),
      target('network:setting.network.proxyType'),
      target('network:setting.network.reDetectNetwork'),
    ],
  },
  {
    feature: articleImage,
    exclude: externalImageAction,
    symptom:
      /空白|裂图|打不开|加载不出来|无法加载|断网|离线|加载失败|一直不出|\b(?:broken|blank|offline|wont load|cant load|not loading)\b/u,
    controls: (context) => [
      target('general:setting.database.mediaCacheEnabled'),
      networkProxy(context),
      target('reading:setting.reading.showArticlePreviewImages'),
    ],
  },
  {
    feature: /规则|\b(?:rules?|automations?)\b/u,
    controls: () => [
      target('rules:modal.rule.rules'),
      target('rules:modal.rule.condition'),
      target('rules:modal.rule.actions'),
    ],
  },
  {
    feature: /快捷键|热键|按键绑定|\b(?:keyboard shortcuts?|hotkeys?|key bindings?)\b/u,
    controls: () => [
      target('shortcuts:setting.shortcut.shortcutsEnabled'),
      target('shortcuts:common.action.resetToDefault'),
    ],
  },
  {
    feature:
      /阅读统计|用量统计|统计页|统计数据|\b(?:reading statistics|usage statistics|stats page)\b/u,
    controls: () => [
      target('statistics:setting.statistic.statistics'),
      target('statistics:setting.statistic.customRange'),
    ],
  },
  {
    feature:
      /软件更新|新版本|应用更新|升级阅读器|检查更新|\b(?:app update|software update|new version|update checker|updat(?:e|ing) (?:the )?app)\b/u,
    controls: (context) => [
      target('about:setting.update.checkForUpdates'),
      target('general:setting.update.updateCheckEnabled'),
      networkProxy(context),
    ],
  },
  {
    feature:
      /数据目录|数据库|存储位置|\b(?:data (?:folder|directory)|database|storage location)\b/u,
    controls: () => [
      target('general:setting.database.dataDirectory'),
      target('general:setting.database.dataManagement'),
    ],
  },
  {
    feature: /自定义.{0,3}(?:css|样式)|(?:\bcss\b)|样式表|\bstylesheet\b/u,
    controls: () => [
      target('reading:setting.customization.css'),
      target('reading:setting.typography.layoutMode'),
    ],
  },
  {
    feature: /桌面滚动条|跑马灯|桌面新闻条|\b(?:desktop|news) ticker\b/u,
    symptom: new RegExp(failure.source + '|只(?:弹|出现|显示)一次|一闪而过', 'u'),
    controls: () => [
      target('general:setting.ticker.title'),
      target('general:setting.ticker.position'),
      target('shortcuts:shortcut.toggleTicker'),
    ],
  },
];

interface SettingWorkflow {
  all: readonly RegExp[];
  exclude?: RegExp;
  controls: (query: string, context?: SettingsSearchContext) => RelatedSetting[];
}

const readingArticles =
  /[看读](?:文章|新闻|订阅|全文)|阅读(?:文章)?|\b(?:read(?:ing)?|full text|full articles?)\b/u;
const migration =
  /换(?:[一另]?[台部个])?(?:电脑|设备|机器)|新电脑|重(?:新)?装|新装.{0,4}系统|搬家|迁移|\b(?:another|new|different) (?:pc|computer|device|reader)\b|\breinstall(?:ing)?\b/u;
const subscriptions =
  /订阅|订阅源|订阅列表|所有源|所关注的网站|\b(?:subscriptions?|rss feeds?|feeds? (?:i follow|list|backup)|feeds)\b/u;
const foreignLanguage =
  /外文|外语|日文|英语|英文|译文|日语|\b(?:foreign(?: language)?|japanese|french|german|translations?)\b/u;
const translationGoal = /翻译|翻成|译成|看懂|想读|阅读|\b(?:translate|read|understand)\b/u;
const autoTranslation =
  /一打开|刚打开|点开|自动|立刻|每次.{0,6}(?:按|点)|\b(?:automatically|immediately|on open|as soon as|without pressing)\b/u;
const targetLanguage =
  /(?:翻[译成]|译成).{0,6}(?:中文|英文|日文|英语|日语|法语)|\b(?:translate(?:d)?|translation) (?:to|into) \w+\b/u;
const restore =
  /从.{0,14}(?:恢复|导入|导进)|恢复|导入|搬过来|\b(?:restore|import|recover)\b|\bfrom (?:another|my old|the previous) (?:reader|app|computer|device)\b/u;

const workflows: readonly SettingWorkflow[] = [
  {
    all: [offlineConnection, readingArticles],
    exclude: externalImageAction,
    controls: (query) => {
      const text = target('reading:setting.feed.enableFullTextFetch');
      const media = target('general:setting.database.mediaCacheEnabled');
      return [
        ...(articleImage.test(query) ? [media, text] : [text, media]),
        target('reading:setting.reading.autoShowAllContent'),
      ];
    },
  },
  {
    all: [migration, subscriptions],
    controls: (query) => {
      const exporting = target('feeds:modal.opml.export');
      const importing = target('feeds:modal.opml.import');
      return restore.test(query) ? [importing, exporting] : [exporting, importing];
    },
  },
  {
    all: [
      translationSubject,
      /中英对照|(?:原文|原来的(?:文字|段落)).{0,8}(?:也要|也想|保留|一起|并排)|只(?:留|看|要|显示)译文|\b(?:two languages side by side|both (?:the )?original and (?:the )?translation|original (?:text|wording) side by side|keep (?:the )?original (?:text|wording) visible|only (?:keep|show|see) (?:the )?(?:translation|translated text))\b/u,
    ],
    controls: () => [
      target('content:setting.content.translationOnlyMode'),
      target('content:setting.content.targetLanguage'),
    ],
  },
  {
    all: [
      foreignLanguage,
      translationGoal,
      /想|希望|能不能|怎么|不用|别|自动|需要|一打开|立刻|\b(?:want|can|how|need|automatically|would|without|immediately)\b/u,
    ],
    controls: (query, context) => {
      const enable = target('content:setting.content.enableTranslation');
      const trigger = target('content:setting.content.translationTriggerMode');
      const language = target('content:setting.content.targetLanguage');
      const primary = autoTranslation.test(query)
        ? trigger
        : targetLanguage.test(query)
          ? language
          : enable;
      return [
        primary,
        ...[enable, language, trigger].filter(({ id }) => id !== primary.id),
        target('content:setting.content.translationProvider'),
        ...(context?.translation_enabled && context.translation_provider === 'ai'
          ? [target('content:translationProfile', 'translationAIHint')]
          : []),
      ];
    },
  },
  {
    all: [
      /订阅.{0,6}(?:更新|刷新)|(?:更新|刷新).{0,6}订阅|新(?:文章|帖子|消息|内容)|\b(?:feeds?|subscriptions?|new (?:posts|articles|stories|items))\b/u,
      /每隔|多久一次|间隔|频率|每.{0,3}(?:分钟|小时)|更频繁|勤[快]一点|\b(?:how often|more often|more frequently|frequency|every \d+|every [a-z]+(?: [a-z]+)? (?:minutes?|hours?)|interval)\b/u,
    ],
    controls: () => [
      target('general:setting.update.autoUpdateInterval'),
      target('general:setting.feed.refreshMode'),
    ],
  },
  {
    all: [
      /文章|帖子|新闻|未读|\b(?:articles?|posts?|unread)\b/u,
      /(?:过|隔).{0,8}(?:自动|天|周)|多久|超过.{0,6}(?:天|周)|[几一二两三四五六七八九十\d]+(?:个)?(?:天|周).{0,4}(?:[没未不]看|[没未不]读)|\b(?:after|older than) (?:\w+ ){0,2}(?:days?|weeks?)\b/u,
      /已读|读过|\bmark (?:\w+ ){0,4}(?:as )?read\b/u,
    ],
    controls: () => [
      target('reading:setting.reading.autoMarkRead'),
      target('reading:setting.reading.autoMarkReadAfter'),
    ],
  },
  {
    all: [
      /不用鼠标|不动鼠标|(?:只|全程|全都|完全|仅).{0,3}用键盘|键盘阅读|\b(?:without (?:a|the) mouse|keyboard only|keyboard navigation)\b/u,
      /读|看|翻|下一|新闻|\b(?:read|browse|navigate|articles?|headlines?)\b/u,
    ],
    controls: (query) => {
      const toggle = target('shortcuts:setting.shortcut.shortcutsEnabled');
      const next = target('shortcuts:shortcut.nextArticle');
      return [
        ...(/下一|\bnext\b/u.test(query) ? [next, toggle] : [toggle, next]),
        target('shortcuts:shortcut.previousArticle'),
        target('shortcuts:shortcut.openArticle'),
      ];
    },
  },
  ...Object.entries(readerProviders).map(([provider, feature]) => ({
    all: [feature, /同步|接入|连接|绑定|\b(?:sync|connect|link|set up|configure|follow)\b/u],
    controls: () => [
      target('plugins:' + provider + 'Integration'),
      target('plugins:' + provider + '.serverUrl'),
      target('plugins:' + provider + '.username'),
      target('plugins:' + provider + '.apiPassword'),
      target('plugins:' + provider + '.syncNow'),
    ],
  })),
  {
    all: [
      /openai|ollama|deepseek|大模型|自建.{0,6}ai|\b(?:llm|language model)\b/u,
      /接入|连接|添加|配置|\b(?:connect|add|set up|configure)\b/u,
    ],
    controls: () => [target('ai:setting.ai.addProfile'), target(aiProfiles), target(aiTest)],
  },
];

export function hasSettingFailure(clause: string): boolean {
  return failure.test(clause);
}

export function hasSettingGoal(clause: string): boolean {
  return /怎么|如何|想|希望|设在哪|哪里|能不能|\b(?:how|where|i want|i need|can i|let me)\b/u.test(
    clause
  );
}

function matchTroubleshooting(clause: string): TroubleshootingIntent | undefined {
  const match = (part: string) =>
    troubleshooting.find(
      ({ feature, symptom = failure, exclude }) =>
        feature.test(part) && symptom.test(part) && !exclude?.test(clause)
    );
  // Temporal details can mention a second feature, for example rules that stop
  // working after a feed refresh. Start with the part that names the symptom.
  const parts = clause.split(/之后|以后|\b(?:after|before|when|whenever|once|while)\b/u);
  for (const part of parts) {
    const intent = match(part);
    if (intent) return intent;
  }
  return parts.length > 1 ? match(clause) : undefined;
}

export function findRelatedSettings(
  clauses: readonly string[],
  context?: SettingsSearchContext
): RelatedSetting[] {
  const entries = new Map<string, RelatedSetting>();
  for (const clause of clauses) {
    const intent = matchTroubleshooting(clause);
    for (const setting of intent?.controls(context) ?? []) {
      if (!entries.has(setting.id)) entries.set(setting.id, setting);
    }
  }
  if (entries.size) return [...entries.values()];
  const query = clauses.join(' ');
  const workflow = workflows.find(
    ({ all, exclude }) => !exclude?.test(query) && all.every((signal) => signal.test(query))
  );
  return workflow?.controls(query, context) ?? [];
}
