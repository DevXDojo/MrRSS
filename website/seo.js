import { readFileSync } from 'node:fs';
import { URL } from 'node:url';
import { h } from 'vue';
import { renderToString } from 'vue/server-renderer';
import { featureContent, chapterIds } from './src/featureContent.ts';
import { latest, repo } from './src/site.ts';

const origin = 'https://' + readFileSync(new URL('./CNAME', import.meta.url), 'utf8').trim();
const image = origin + '/mrrss.png';

// Ship an accessible reading view with the same content as the interactive
// chapters. It remains useful on its own if scripts cannot be loaded.
function readingView(features, t) {
  return h('main', { class: 'reading-view wrap' }, [
    h('nav', [
      h('a', { href: repo }, 'MrRSS'),
      h('a', { href: t('/en/', '/'), hreflang: t('en', 'zh-CN') }, t('English', '中文')),
      h('a', { href: '#download' }, t('下载', 'Download')),
    ]),
    h('section', { id: 'overview' }, [
      h('h1', { lang: 'en' }, 'Read Smarter With AI'),
      h(
        'p',
        t(
          '开源 RSS 阅读器，支持 AI 摘要、翻译与问答。',
          'An open-source RSS reader with AI summaries, translation and chat.'
        )
      ),
      h('a', { href: '#features' }, t('探索功能', 'Features')),
    ]),
    ...features.map(({ name, info, notes }, i) =>
      h('section', { id: chapterIds[i] }, [
        h('h2', name),
        h('p', info),
        ...notes.map(([title, description]) =>
          h('details', [h('summary', title), h('p', description)])
        ),
      ])
    ),
    h('section', { id: 'download' }, [
      h('h2', t('下载 MrRSS', 'Get MrRSS')),
      h('a', { href: latest }, 'Windows · macOS · Linux'),
      h('a', { href: repo + '/tree/main/docs/SERVER_MODE' }, t('自托管指南', 'Self-hosting guide')),
    ]),
  ]);
}

export async function renderPage(html) {
  const english = html.includes('<html lang="en">');
  const t = (zh, en) => (english ? en : zh);
  const url = origin + t('/', '/en/');
  const title = t(
    'MrRSS – 开源 AI RSS 阅读器，支持摘要、翻译和文章问答',
    'MrRSS – Open-source AI RSS Reader | Read Smarter With AI'
  );
  const description = t(
    '用 MrRSS 订阅 RSS、Atom、邮件简报和网页。生成 AI 摘要与阅读报告，双语对照阅读，围绕文章追问。支持 Obsidian、Notion、FreshRSS 等扩展，适用于 Windows、macOS 和 Linux。',
    'Read RSS feeds, blogs and newsletters with AI summaries, bilingual translation and article chat. Integrate Obsidian and Notion on Windows, macOS and Linux.'
  );
  const features = featureContent(t);
  const schema = {
    '@context': 'https://schema.org',
    '@type': 'SoftwareApplication',
    name: 'MrRSS',
    slogan: 'Read Smarter With AI',
    url,
    description,
    image,
    inLanguage: t('zh-CN', 'en'),
    operatingSystem: ['Windows', 'macOS', 'Linux'],
    applicationCategory: 'ProductivityApplication',
    isAccessibleForFree: true,
    offers: { '@type': 'Offer', price: '0', priceCurrency: 'USD' },
    downloadUrl: latest,
    license: repo + '/blob/main/LICENSE',
    sameAs: repo,
    featureList: features.map((item) => item.name),
  };
  const tags = [
    { tag: 'title', children: title },
    { tag: 'link', attrs: { rel: 'canonical', href: url } },
    ...[
      ['zh-CN', '/'],
      ['en', '/en/'],
      ['x-default', '/'],
    ].map(([hreflang, path]) => ({
      tag: 'link',
      attrs: { rel: 'alternate', hreflang, href: origin + path },
    })),
    ...Object.entries({
      description,
      'og:site_name': 'MrRSS',
      'og:type': 'website',
      'og:title': title,
      'og:description': description,
      'og:url': url,
      'og:image': image,
      'og:image:alt': t('MrRSS 应用图标', 'MrRSS app icon'),
      'og:locale': t('zh_CN', 'en_US'),
      'og:locale:alternate': t('en_US', 'zh_CN'),
      'twitter:card': 'summary',
      'twitter:title': title,
      'twitter:description': description,
      'twitter:image': image,
    }).map(([name, content]) => ({
      tag: 'meta',
      attrs: { [name.startsWith('og:') ? 'property' : 'name']: name, content },
    })),
    {
      tag: 'script',
      attrs: { type: 'application/ld+json' },
      children: JSON.stringify(schema).replaceAll('<', '\\u003c'),
    },
    {
      tag: 'style',
      children: `
      .reading-view{max-width:70ch;margin:auto;padding:2rem 1rem;line-height:1.7;color:#f8f9ff;background:#07090d;font-family:system-ui,sans-serif}
      .reading-view section{padding-block:2rem}
      .reading-view a,.reading-view summary{color:#4daafc;margin:1em 1em 1em 0;cursor:pointer}
      body:has(.reading-view){background:#07090d}
    `,
    },
  ];
  const body = await renderToString(readingView(features, t));
  return {
    html: html.replace('<div id="app"></div>', () => '<div id="app">' + body + '</div>'),
    tags: tags.map((tag) => ({ ...tag, injectTo: 'head' })),
  };
}
