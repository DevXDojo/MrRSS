import {
  articleImage as image,
  externalImageAction,
  offlineConnection,
} from './settingsSearchSignals';

interface SettingsSearchIntent {
  id: string;
  all: readonly RegExp[];
  exclude?: RegExp;
  semanticFallback?: boolean | RegExp;
}

const article = /文章|新闻|帖子|正文|段落|消息|\b(?:article|post|story|headline|body text)s?\b/u;
const feed = /订阅|源|站点|网站|rss|\b(?:feed|subscription|site|website)s?\b/u;
const interfaceSurface =
  /界面|介面|菜单|按钮|侧栏|侧边栏|工具栏|\b(?:menu|interface|ui|sidebar|side panel|toolbar)s?\b/u;
const interfaceText = /阅读器|软件|\b(?:app|reader)s?\b/u;
const brightness =
  /晃眼|太亮|刺眼|耀眼|反光|白得|亮瞎|亮到|亮得|太白|光线太强|\b(?:blinding|dazzling|glare|bright|brightness|dim|barely look at|hurts my eyes)\b/u;
const writing = /字|文字|字号|\b(?:font|type|text|print|letters?|lettering|labels?)\b/u;
const sizeSymptom =
  /太小|太大|字小|字大|小字|大字|放大|缩小|调[大小]|看不清|看不见|凑近|\b(?:tiny|too small|too large|bigger|larger|smaller|enlarg(?:e|ed)|zoom|small print|magnify|make out|squint)\b/u;
const defaultBrowser = /用浏览器|浏览器里|浏览器打开|\b(?:browser|external browser)\b/u;
const originalSite =
  /原站|原网页|原网站|原始网页|源网站|源网页|(?:去|点进|跳[到转出]?|转到|另开)(?:源)?(?:网站|网页)|\b(?:(?:original|publishers) (?:site|website|page)|visit(?:ing)? the site|go to the website|leav(?:e|ing) (?:the|this) reader|another tab)\b/u;
const fullTextGoal =
  /[看读]完|[看读]全|[前后]半[段篇]|最后.{0,3}一段|完整显示|读到.{0,5}开头|只(?:有|给|看).{0,5}(?:两|三|几|一小段|一点|开头)|不用跳|正文|全文|\b(?:keep reading|(?:rest|remainder) of (?:the )?(?:article|story|post|it)|read(?: the)? (?:whole|full|rest)|(?:full|entire|whole) (?:article|story|post|thing)|teaser|snippet|read more|cuts? off|ends? mid sentence|finish (?:reading|it|the (?:post|article|story))|(?:opening|few) (?:lines|sentences))\b/u;
const untranslated =
  /外语|外文|日文|英文|日语|看不懂|看懂|翻译|译文|\b(?:foreign|translated|translation|japanese|translate)\b/u;
const automatic =
  /点开|一打开|刚打开|自动|立刻|不用.{0,6}(?:手动|点|按)|每次.{0,6}(?:按|点)|\b(?:automatically|immediately|on open|without (?:clicking|pressing)|when i open)\b/u;
const oldData =
  /过期|以前|好久|很久以前|老旧|几个月前|几年前|旧文章|老文章|\b(?:old|older|months ago|outdated|stale)\b/u;
const savedStorage =
  /空间|容量|硬盘|占用|磁盘|存储|清理|\b(?:space|drive|disk|storage|clean up|cleaning|delete)\b/u;
const cache = /缓存|\b(?:cache|caching)\b/u;
const cacheCapacity =
  /上限|容量|最大.{0,5}(?:大小|空间|占用)|最多.{0,12}(?:空间|大小|多少|[gm]b)|大小限制|限.{0,6}(?:大小|空间)|占.{0,4}(?:多大|多少)|\b(?:quota|limit|cap|maximum|how much (?:disk )?(?:space|storage)|how big)\b/u;
const exportFile =
  /带到|拷[到贝]|搬到|转到|导出|打包|存成|另存|备份|文件|清单|\b(?:copy|export|backup|back up|file|new computer|new reader|another device)\b/u;
const importFile =
  /(?:搬|转|拿|带|收|读)进来|搬过来|拿过来|导入|迁入|从.{0,10}(?:搬|带|恢复)|\b(?:import|restore|bring in|from (?:the|a|my|another|an) (?:file|backup|old|reader)|gave me)\b/u;
const chat =
  /对话|聊天|问答|\b(?:chats?|conversations?|messages|(?:say|said|talk|write) to (?:the )?ai)\b/u;
const markedRead =
  /已读|消失|读过|不见|变灰|未读(?:数|计数|数量).{0,8}(?:少|减|降)|\b(?:(?:mark(?:s|ed|ing)?|count(?:s|ed)?) (?:(?:it|them|(?:the )?(?:post|article|story|entry|headline)) )?(?:as )?read|(?:turns?|became|becomes?|goes) read|disappear(?:s|ed)?|vanish(?:es|ed)?|drop(?:s|ped)? out of the list)\b/u;

const hasInterfaceText = new RegExp(interfaceSurface.source + '|' + interfaceText.source, 'u');
const interfaceWriting = new RegExp(writing.source + '|标签', 'u');
const systemStartup =
  /开机|电脑.{0,6}(?:启动|进桌面|登录)|刚进桌面|系统(?:刚|一)?启动|登录系统|桌面登录|\b(?:boot|log in|sign in|(?:computer|windows|system) starts?|startup)\b/u;
const previewDisplay =
  /隐藏|藏起来|不要|去掉|撤掉|关掉|太多|碍眼|太占|挤满|挤在|挤窄|拥挤|不想看|不显示|只留(?:字|文字|标题)|\b(?:hide|remove|strip|stop|disable|clutter|taking up|too much room|crowd(?:ed|ing)?|tak(?:e|ing)(?: \w+){1,6} away|just (?:the )?headlines?)\b/u;

/**
 * Each rule needs multiple independent signals. UI wording and named setting
 * matches still take precedence. Whole phrases in settingsSearchTerms cover
 * common aliases, while these combinations tolerate details and reordered words.
 */
export const settingsSearchIntents: readonly SettingsSearchIntent[] = [
  {
    id: 'general:setting.general.theme',
    all: [
      brightness,
      /晚上|夜里|夜晚|深夜|半夜|睡前|夜间|配色|白底|白屏|白色.{0,3}(?:窗口|背景)|\b(?:night|midnight|bedtime|white (?:background|screen)|dark mode)\b/u,
    ],
  },
  {
    id: 'general:setting.general.language',
    all: [
      hasInterfaceText,
      /看不懂|换成.{0,5}(?:中文|英文)|(?:英文|英语|中文|汉语).{0,5}(?:显示|看|字)|\b(?:display language|in chinese|in english|language|localized)\b/u,
    ],
    exclude: /译文|翻译成|\btranslation output\b/u,
  },
  {
    id: 'general:setting.general.uiFontSize',
    all: [hasInterfaceText, interfaceWriting, sizeSymptom],
    exclude: article,
  },
  {
    id: 'reading:setting.typography.contentFontSize',
    all: [article, writing, sizeSymptom],
  },
  {
    id: 'reading:setting.typography.contentLineHeight',
    all: [
      /每行|两行|行跟行|行与行|字行|文字行|行间|段落|正文|\b(?:lines|paragraphs|text lines|line spacing)\b/u,
      /挤|错行|离远点|间隔|空开|紧贴|贴得.{0,2}近|\b(?:cramped|squashed|packed|spacing|closely|more room|too close|spread out)\b/u,
    ],
    exclude: /文章列表|\barticle list\b/u,
  },
  {
    id: 'general:setting.general.startupOnBoot',
    semanticFallback: systemStartup,
    all: [
      systemStartup,
      /自行|自己|自动|一起|顺手|就.{0,6}(?:开|启动)|不用.{0,10}(?:另|再|手动).{0,4}(?:开|启动)|\b(?:automatically|launch|start|open|run)\b/u,
    ],
    exclude: /最小化|不弹窗|后台|\b(?:minimi[sz]ed|in the background)\b/u,
  },
  {
    id: 'general:setting.general.startupMinimized',
    all: [
      systemStartup,
      /最小化|后台|不弹窗|不显示.{0,3}窗口|\b(?:minimi[sz]ed|in the background|silently)\b/u,
    ],
  },
  {
    id: 'general:setting.general.closeToTray',
    semanticFallback: true,
    all: [
      /退出|关窗口|关掉窗口|关了|点[了下]?叉|关闭.{0,4}(?:阅读器|软件|程序|窗口|按钮)|\b(?:clos(?:e|ing)|quit|exit)\b/u,
      /后台|仍然|还想让|继续(?:跑|运行|收|更新|刷)|托盘|\b(?:background|still run|keep running|tray)\b/u,
    ],
  },
  {
    id: 'general:setting.update.autoUpdateInterval',
    all: [
      /新文章|新帖子|新消息|新内容|新闻.{0,10}(?:发表|发了|发出)|新闻发|网站.{0,6}(?:发|更)|订阅.{0,6}(?:刷新|更新)|\b(?:new (?:posts|articles|stories|items)|(?:feed|subscription) (?:refresh|update))\b/u,
      /过很久|隔很久|半天|太慢|延迟|才看得到|等.{0,14}(?:好久|很久|这么久|太久)|间隔|几分钟|一刻钟|隔多久|\b(?:forever|delay|minutes|how often|frequency|takes? too long|wait|for ages|sooner)\b/u,
    ],
    exclude: /清理|缓存|\b(?:cache|clean up)\b/u,
  },
  {
    id: 'general:setting.update.updateCheckEnabled',
    all: [
      /新版本|软件|应用|程序|mrrss|\b(?:app|application|software|new version)\b/u,
      /更新|版本|\b(?:updates?|versions?)\b/u,
      /自动|启动时|每次.{0,4}提示|\b(?:auto|automatically|automatic|on startup|at launch)\b/u,
    ],
    exclude: /订阅|刷新频率|\b(?:feeds?|subscriptions?|polling)\b/u,
  },
  {
    id: 'general:setting.feed.refreshMode',
    all: [
      /自动|后台|\b(?:auto|automatically|automatic|background|on its own)\b/u,
      /刷新|拉取|同步|\b(?:refresh(?:ing)?|fetch(?:ing)?|poll(?:ing)?|update)\b/u,
      /别|不要|不想|停止|关掉|手动|才(?:刷|更新)|有需要.{0,8}(?:刷|更新)|\b(?:stop|disable|manual(?:ly)?|never|turn off|on demand)\b/u,
    ],
    exclude: /版本|软件更新|翻译|\b(?:translation|versions?|app update)\b/u,
  },
  {
    id: 'general:setting.feed.refreshMode',
    all: [
      /(?:只在|只有).{0,10}[点击按].{0,3}刷新|\bonly (?:\w+ ){0,10}(?:when|if) i (?:click|hit|press|tap) (?:the )?refresh\b/u,
    ],
    exclude: /版本|软件更新|网页|\b(?:versions?|app update|web page)\b/u,
  },
  {
    id: 'general:setting.database.maxArticleAge',
    all: [oldData, savedStorage],
    exclude: image,
  },
  {
    id: 'general:setting.database.maxCacheSize',
    all: [
      cache,
      cacheCapacity,
      /数据库|文章|正文|全文|\b(?:database|sqlite|articles?|full text)\b/u,
    ],
    exclude: /媒体|照片|图片|配图|缩略图|\b(?:media|images?|photos?|pictures?|thumbnails?)\b/u,
  },
  {
    id: 'general:setting.database.mediaCacheMaxSize',
    all: [
      cache,
      cacheCapacity,
      /媒体|图片|照片|配图|图像|缩略图|\b(?:media|images?|photos?|pictures?|thumbnails?)\b/u,
    ],
    exclude: externalImageAction,
  },
  {
    id: 'general:setting.database.mediaCacheEnabled',
    all: [image, offlineConnection],
    exclude: externalImageAction,
  },
  {
    id: 'general:setting.database.mediaCacheCleanup',
    all: [
      image,
      /缓存|硬盘|磁盘|存储|占用|容量|\b(?:cache|drive|disk|storage)\b/u,
      /清|删|腾|释放|太多|旧|\b(?:remove|clear|delete|get rid|filling|free up|old)\b/u,
    ],
    exclude: offlineConnection,
  },
  {
    id: 'reading:setting.reading.showArticlePreviewImages',
    semanticFallback: previewDisplay,
    all: [
      image,
      /列表|标题(?:旁|边)|每条.{0,8}(?:旁|边)|预览|占地方|\b(?:list|next to|preview|beside|headline|clutter)\b/u,
      previewDisplay,
    ],
    exclude: externalImageAction,
  },
  {
    id: 'reading:setting.reading.showUnreadCounts',
    all: [
      interfaceSurface,
      /未读.{0,4}(?:计数|数量|数字|个数|角标|徽标)|\b(?:unread (?:count|badge|number)s?|number of unread)\b/u,
      previewDisplay,
    ],
  },
  {
    id: 'reading:setting.reading.defaultViewMode',
    all: [
      article,
      defaultBrowser,
      /默认|每次|一点击|直接|\b(?:default|every time|always|directly|straight to|when (?:i (?:select|click)|(?:a|the) (?:post|article) is selected))\b/u,
    ],
  },
  {
    id: 'reading:setting.feed.enableFullTextFetch',
    semanticFallback: fullTextGoal,
    all: [originalSite, fullTextGoal],
  },
  {
    id: 'reading:setting.reading.rememberArticlePosition',
    semanticFallback: true,
    all: [
      /半截|一半|断点|上回|上次|前一次|读到|继续读|从头|\b(?:halfway|midway|read half|the middle|left off|from the top|reading position|pick up)\b/u,
      /回来|下回|下次|重新|继续|别从头|接着|接不上|后[来面]打开|再打开|\b(?:restart|reopen(?:ing)?|return|later|resume|come back|go back|take me back|pick up)\b/u,
    ],
  },
  {
    id: 'reading:setting.reading.hoverMarkAsRead',
    all: [
      /鼠标|光标|指针|条目|文章|帖子|\b(?:cursor|pointer|mouse|posts?|articles?|entr(?:y|ies)|headlines?)\b/u,
      /经过|路过|掠过|擦过|没点|悬停|\b(?:hover(?:s|ed|ing)?|(?:pass(?:es|ed|ing)?|go(?:es|ing)?|went|mov(?:e[sd]?|ing)) over|(?:cursor|pointer|mouse)(?: \w+){0,3} over)\b/u,
      markedRead,
    ],
  },
  {
    id: 'reading:setting.reading.scrollMarkAsRead',
    semanticFallback: true,
    all: [
      /划过|滑过|划走|滚过|[往向]下滑|往下翻|\b(?:scroll(?:s|ed|ing)?|swip(?:e[sd]?|ing))\b/u,
      markedRead,
    ],
  },
  {
    id: 'reading:setting.reading.timeFormat',
    all: [
      /\b\d{1,2}\s+\d{2}\b|几点|钟点|小时制|上午|下午|\b(?:clock|hours?|pm|am|military time)\b/u,
      /\b2[0-4]\s*小时|十[三四五六七八九]点|上午|下午|instead|\b(?:clock|show|am|pm)\b/u,
    ],
    exclude: /订阅|保留|累计|\b(?:feed|refresh|elapsed)\b/u,
  },
  {
    id: 'content:setting.content.translationTriggerMode',
    all: [article, untranslated, automatic],
    exclude: /翻成.{0,6}(?:英文|中文|日文)|\btranslate into\b/u,
  },
  {
    id: 'content:setting.content.targetLanguage',
    all: [
      /(?:翻译[成到为]|翻[成到为]|译[成到为])\s*(?:简体中文|繁体中文|中文|英文|英语|日文|日语|法语|德语|韩语)|\btranslat(?:e|ion) (?:\w+ ){0,3}(?:into|to) (?:chinese|english|japanese|french|german|korean)\b/u,
    ],
    exclude: /界面|\b(?:interface|app language)\b/u,
  },
  {
    id: 'content:translationProfile',
    all: [/翻译|\btranslat(?:e|ion)\b/u, /\bai\b/u, /模型|配置|\b(?:models?|profiles?)\b/u],
  },
  {
    id: 'content:summaryProfile',
    all: [
      /摘要|总结|\b(?:summary|summari[sz]e)\b/u,
      /\bai\b/u,
      /模型|配置|\b(?:models?|profiles?)\b/u,
    ],
  },
  {
    id: 'content:setting.content.translationOnlyMode',
    all: [
      /译文|翻译.{0,3}后|\b(?:translation|translated)\b/u,
      /原文|原来.{0,5}(?:文字|段落)|原来的|\b(?:source|original|untranslated)\b/u,
      /不要|别|隐藏|只要|就够|只看|就行|\b(?:just|only|hide|no need|without)\b/u,
    ],
    exclude: /标题|\btitles?\b/u,
  },
  {
    id: 'content:setting.content.enableSummary',
    all: [
      article,
      /啰嗦|(?:文章|正文|帖子|篇幅)(?:实在|真的|有点|有些)?太长|太冗|哪几件事|关键点|大意|说什么|主要讲|讲什么|\b(?:too long to read|(?:is|are|was|were|looks?|seems?|feels?)(?: way| far| really)? too long|main points|key points|quick rundown|gist|short version|about in a few words)\b/u,
    ],
    exclude: /清理|缓存|\b(?:saved|cache)\b/u,
  },
  {
    id: 'feeds:modal.opml.import',
    all: [feed, exportFile, importFile],
    exclude: /导出|存成|另存|\b(?:export|save (?:a|to) file)\b/u,
  },
  {
    id: 'feeds:modal.opml.export',
    all: [
      /(?:所有|全部).{0,6}(?:订阅|站点|网站|源(?!代码))|订阅列表|追的.{0,8}(?:站点|网站)|\b(?:every|all|list of|my) (?:\w+ )?(?:feed|site|website|subscription)s?\b/u,
      exportFile,
    ],
    exclude: importFile,
  },
  {
    id: 'feeds:modal.discovery.discoverAllFeeds',
    all: [
      /网站|站点|\b(?:sites?|websites?|web address)\b/u,
      /查找|在哪里|找不到|没.{0,5}(?:按钮|链接)|怎么订|\b(?:find|locate|doesnt show|no (?:rss )?(?:button|link))\b/u,
      /rss|订阅|源|\bfeeds?\b/u,
    ],
  },
  {
    id: 'ai:setting.ai.saveChatHistory',
    all: [
      chat,
      /记录|历史|留存|留下|保留|记[住得]|忘[了掉]|跨会话|保存|\b(?:remember(?:ing|ed|s)?|retain(?:ing|ed|s)?|keep(?:ing|s)?|history|record(?:s|ing)?|sav(?:e[ds]?|ing)|forget|(?:across|between) sessions)\b/u,
    ],
    exclude: /已保存|清空|删掉|\b(?:clear|delete existing|wipe)\b/u,
  },
  {
    id: 'ai:setting.ai.setUsageLimit',
    all: [
      /\bai\b|大模型|问答|接口|聊天|\b(?:chat|model|tokens?|llm|prompts?)\b/u,
      /支出|花费|花.{0,5}钱|花多|账单|超支|预算|上限|最高金额|\b(?:spend|spending|budget|bill|cost|cap)\b/u,
    ],
  },
  {
    id: 'shortcuts:shortcut.nextArticle',
    all: [
      /不用鼠标|不点鼠标|不动鼠标|只用键盘|按键|什么键|快捷键|\b(?:keyboard|hotkey|key binding|shortcut|without (?:the )?mouse)\b/u,
      /下一(?:条|篇|则)|往后读|\b(?:next|advance to another)\b/u,
    ],
  },
  {
    id: 'plugins:miniflux.serverUrl',
    all: [
      /\bminiflux\b/u,
      /域名|链接|地址|搬家|换了服务器|\b(?:host|address|url|domain|server moved)\b/u,
    ],
  },
  {
    id: 'plugins:freshrss.serverUrl',
    all: [
      /\bfreshrss\b/u,
      /域名|链接|地址|搬家|换了服务器|\b(?:host|address|url|domain|server moved)\b/u,
    ],
  },
  {
    id: 'plugins:setting.plugins.obsidian.integration',
    all: [
      /黑曜石|\b(?:obsidian|markdown (?:vault|notes))\b/u,
      /剪藏|摘录|存下来|保存|推送|\b(?:clip|save|export|send)\b/u,
    ],
  },
  {
    id: 'network:setting.network.proxyUsername',
    all: [/代理|\bproxy\b/u, /账号|帐号|用户名|登录名|\b(?:username|user name|account name)\b/u],
  },
];
