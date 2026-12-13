import {
  PhGlobeHemisphereWest,
  PhPlugsConnected,
  PhSparkle,
  PhTranslate,
  PhChatCircleText,
} from '@phosphor-icons/vue';

export const chapterIds = ['features', 'translation', 'chat', 'integrations', 'sources'];
export const featureContent = (t: typeof import('./site').t) => [
  {
    icon: PhSparkle,
    name: t('AI 摘要', 'AI summaries'),
    short: t('摘要', 'Summary'),
    section: '01 / AI Summary',
    info: t(
      '读长文，先看 AI 提炼的要点。想知道不同作者的观点有何差异？选中几篇文章，生成带原文引文的阅读报告。',
      'Get the main ideas from a long read. To see where authors disagree, select several articles and generate a report with quotes from the sources.'
    ),
    notes: [
      [
        t('摘要长度', 'Length'),
        t(
          '快速浏览时用短摘要，深入研究时保留更多细节。你可以调整摘要长度和生成时机。',
          'Use shorter summaries for a quick scan and longer ones when you need the details.'
        ),
      ],
      [
        t('自定义提示词', 'Prompts'),
        t(
          '试试把“按时间、地点、主题列出要点”保存为提示词。下次生成摘要时，AI 就会按这个格式整理。',
          'Save a prompt asking for the time, place and subject. The next summary will use that structure.'
        ),
      ],
      [
        t('模型选择', 'Models'),
        t(
          '可以为摘要、翻译和对话分别选择 AI 配置，独立指定模型和服务地址。',
          'Give summaries, translations and chat separate AI profiles. Choose a model and endpoint for each task.'
        ),
      ],
      [
        t('阅读报告', 'Reports'),
        t(
          '选中多篇文章，预览取材范围，写下你关心的问题。AI 会整理出一份简报，附上引文，方便回到原文核对。',
          'Select articles, preview the sources and specify your focus. The report includes quotes you can check against the originals.'
        ),
      ],
    ],
  },
  {
    icon: PhTranslate,
    name: t('双语对照阅读', 'AI translation'),
    short: t('翻译', 'Translate'),
    section: '02 / AI Translation',
    info: t(
      '订阅外语博客，从标题到正文都能翻译。遇到值得推敲的表达，打开双语对照，逐段核对原文。',
      'Translate a headline or an entire post. Keep the original alongside the translation when a turn of phrase deserves a closer look.'
    ),
    notes: [
      [
        t('标题翻译', 'Headlines'),
        t(
          '在文章列表里直接看翻译后的标题，先判断哪些内容值得打开。',
          'Read translated headlines in the article list and decide which stories to open.'
        ),
      ],
      [
        t('原文对照', 'Bilingual'),
        t(
          '保留原文和译文，逐段比对细节。想连续阅读时，也可以切换到只看译文。',
          'Compare the original and translation paragraph by paragraph or switch to the translated text alone.'
        ),
      ],
      [
        t('全文翻译', 'Full text'),
        t(
          '为全文翻译选择独立的 AI 配置，用提示词说明专业术语、语气和格式偏好。',
          'Choose a dedicated translation model and use a prompt to specify terminology, tone and formatting.'
        ),
      ],
    ],
  },
  {
    icon: PhChatCircleText,
    name: t('与文章对话', 'Article chat'),
    short: t('问答', 'Ask'),
    section: '03 / AI Chat',
    info: t(
      '“作者的结论依赖哪些假设？”读到疑惑的地方，直接围绕文章提问。继续追问，让 AI 解释术语、梳理推理过程。',
      'What assumptions does the author make? Ask about the article, then follow up to unpack the terminology or trace the reasoning.'
    ),
    notes: [
      [
        t('快捷提问', 'Quick prompts'),
        t(
          '把“这篇文章的核心论点是什么？”保存为快捷问题，读下一篇时一键发问。',
          'Save “What is the central argument?” as a quick prompt and reuse it on the next article.'
        ),
      ],
      [
        t('连续追问', 'Follow-ups'),
        t(
          '先问结论，再追问论据。围绕同一篇文章连续对话，沿着感兴趣的线索深入阅读。',
          'Start with the conclusion and ask which evidence supports it. Continue the conversation with the article in context.'
        ),
      ],
      [
        t('对话历史', 'History'),
        t(
          '选择是否保存对话历史。重新打开文章时，可以回顾之前的问题和回答。',
          'Choose whether to save your conversations so you can revisit earlier questions and answers.'
        ),
      ],
    ],
  },
  {
    icon: PhPlugsConnected,
    name: t('扩展生态', 'Integrations'),
    short: t('扩展', 'Tools'),
    section: '04 / Integrations',
    info: t(
      '把好文章存进笔记和文献库，跨设备同步阅读状态。还可以用规则自动整理内容，或让 AI 助手通过本地 API 管理订阅。',
      'Save articles to your notes and reference library, sync reading progress and automate tasks with rules or an AI agent using the local API.'
    ),
    notes: [
      [
        'Obsidian',
        t(
          '将文章保存到指定的 Obsidian 仓库，让原文和你的笔记放在一起。',
          'Export an article directly to your chosen Obsidian vault.'
        ),
      ],
      [
        'Notion',
        t(
          '把文章导出到指定的 Notion 页面，在知识库中继续整理。',
          'Send an article to your chosen Notion page for further editing.'
        ),
      ],
      [
        'FreshRSS',
        t(
          '连接 FreshRSS，在多个设备之间同步阅读进度。',
          'Connect your FreshRSS account to sync reading progress across devices.'
        ),
      ],
      [
        'Zotero',
        t(
          '将值得引用的文章导出到 Zotero，放进文献管理流程。',
          'Export articles to Zotero for reference management.'
        ),
      ],
      [
        'Miniflux',
        t(
          '接入已有的 Miniflux 服务，在 MrRSS 中同步订阅与阅读状态。',
          'Connect your Miniflux server to synchronize feeds and reading status.'
        ),
      ],
      [
        t('思源笔记', 'SiYuan'),
        t(
          '把读到的文章保存到思源笔记，与相关资料一起整理。',
          'Save articles to SiYuan alongside your research notes.'
        ),
      ],
    ],
  },
  {
    icon: PhGlobeHemisphereWest,
    name: t('多种订阅方式', 'More ways to follow'),
    short: t('订阅', 'Feeds'),
    section: '05 / Sources',
    info: t(
      '从 RSS、Atom 到邮件简报，把喜欢的来源汇聚在一起。没有订阅链接的网页，也可以通过 RSSHub、XPath 或自定义脚本追踪更新。',
      'Bring RSS, Atom and newsletters together. For sites without a feed, follow updates using RSSHub, XPath or a custom script.'
    ),
    notes: [
      [
        'RSS / Atom',
        t(
          '粘贴网址发现可用订阅源，也可以通过 OPML 一次导入原有的订阅列表。',
          'Paste a URL to discover feeds or import your subscriptions from an OPML file.'
        ),
      ],
      [
        'Newsletter',
        t(
          '连接邮箱，将订阅的邮件简报和博客文章放在同一个阅读列表里。',
          'Connect a mailbox to read email newsletters alongside blog posts.'
        ),
      ],
      [
        'RSSHub',
        t(
          '配置你的 RSSHub 实例，用 rsshub:// 路由订阅更多网站。',
          'Configure your RSSHub instance and use rsshub:// routes to reach more sites.'
        ),
      ],
      [
        'XPath',
        t(
          '为列表、标题和正文指定 XPath，从没有 RSS 的网页提取更新。',
          'Pick the list, title and content with XPath to follow a site without a feed.'
        ),
      ],
      [
        t('自定义脚本', 'Scripts'),
        t(
          '复杂的数据来源可以用自己的脚本处理。脚本在本机执行，请只运行你信任的代码。',
          'Use your own script for unusual sources. Scripts run on your computer, so only run code you trust.'
        ),
      ],
    ],
  },
];
