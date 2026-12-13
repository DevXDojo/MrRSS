import { URL } from 'node:url';
import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';

const read = (name) => readFileSync(new URL('../dist/' + name, import.meta.url), 'utf8');
const origin = 'https://' + readFileSync(new URL('../CNAME', import.meta.url), 'utf8').trim();

for (const [locale, prefix, summary] of [
  ['zh-CN', '', 'AI 摘要'],
  ['en', 'en/', 'AI summaries'],
]) {
  test('built ' + locale + ' page exposes all chapters before JavaScript runs', () => {
    const html = read(prefix + 'index.html');
    const url = origin + '/' + prefix;
    assert.ok(
      html.indexOf('<meta charset="UTF-8"') > 0 && html.indexOf('<meta charset="UTF-8"') < 1024
    );
    assert.ok(html.includes('<html lang="' + locale + '">'));
    assert.ok(html.includes('rel="canonical" href="' + url + '"'));
    assert.ok(html.includes('property="og:url" content="' + url + '"'));
    assert.ok(html.includes('hreflang="en" href="' + origin + '/en/"'));
    assert.ok(html.includes('hreflang="zh-CN" href="' + origin + '/"'));
    assert.ok(html.includes('hreflang="x-default"'));
    assert.equal(html.match(/<h1\b/g)?.length, 1);
    assert.ok(html.includes('Read Smarter With AI'));
    const schema = JSON.parse(
      html.match(/<script type="application\/ld\+json">([^<]+)<\/script>/)[1]
    );
    assert.equal(schema.url, url);
    assert.equal(schema.inLanguage, locale);
    assert.equal(schema.featureList.length, 5);
    assert.equal(schema.featureList[0], summary);
    for (const name of schema.featureList) assert.ok(html.includes('<h2>' + name + '</h2>'));
    for (const token of ['Obsidian', 'RSSHub', 'Windows', 'macOS', 'Linux'])
      assert.ok(html.includes(token));
    assert.ok(read('sitemap.xml').includes('<loc>' + url + '</loc>'));
    assert.ok(read('robots.txt').includes('Sitemap: ' + origin + '/sitemap.xml'));
  });
}
