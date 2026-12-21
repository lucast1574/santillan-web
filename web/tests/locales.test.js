// Run after npm run build to verify both the rendered pages and the sitemap.
import assert from 'node:assert/strict';
import { readFileSync, globSync } from 'node:fs';
import test from 'node:test';
import { englishPath, spanishPath } from '../src/lib/paths.js';
import { origin } from '../src/lib/seo.js';

const read = path => readFileSync('build' + path, 'utf8');
const paths = globSync('**/index.html', { cwd: 'build' }).map(file => '/' + file.slice(0, -10));
const sitemap = new Set(Array.from(read('/sitemap.xml').matchAll(/<loc>(.*?)<\/loc>/g), m => m[1]));

test('every Spanish route has a matching English page and a return link', () => {
  assert.ok(paths.length > 0);
  for (const path of paths) {
    const en = path.startsWith('/en/');
    const target = en ? spanishPath(path) : englishPath(path);
    assert.ok(paths.includes(target), path + ' → ' + target);
    assert.equal(en ? englishPath(target) : spanishPath(target), path);
    const html = read(path + 'index.html');
    assert.ok(html.includes('<html lang="' + (en ? 'en' : 'es-PE') + '">'), path);
    assert.ok(html.includes('href="' + target + '"'), path);
    assert.doesNotMatch(html, /\/undefined\/|>undefined</);
  }
});

test('public pages have reciprocal SEO links and private pages stay out of the sitemap', () => {
  for (const url of sitemap) assert.ok(paths.includes(url.slice(origin.length)), url);
  for (const path of paths) {
    const html = read(path + 'index.html');
    const privatePage = html.includes('content="noindex"');
    assert.equal(sitemap.has(origin + path), !privatePage, path);
    if (privatePage) continue;
    const es = path.startsWith('/en/') ? spanishPath(path) : path;
    assert.ok(html.includes('rel="canonical" href="' + origin + path + '"'), path);
    for (const [lang, route] of [['es-PE', es], ['en', englishPath(es)], ['x-default', es]]) {
      assert.ok(html.includes('hreflang="' + lang + '" href="' + origin + route + '"'), path);
    }
  }
});
