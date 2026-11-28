import assert from 'node:assert/strict';
import { readFile } from 'node:fs/promises';
import { test } from 'node:test';

const entryPoints = [
  ['metodologia', '00-prefacio/prefacio'],
  ['en/metodologia', 'introducao'],
];

async function readPage(path) {
  return readFile(new URL('../dist/' + path + '/index.html', import.meta.url), 'utf8');
}

for (const [section, firstChapter] of entryPoints) {
  test(section + ' renders the first chapter without a timed redirect', async () => {
    const page = await readPage(section);
    const chapter = await readPage(section + '/' + firstChapter);
    const article = /<article\b[^>]*>([\s\S]*?)<\/article>/i;

    assert.doesNotMatch(page, /http-equiv\s*=\s*['"]?refresh/i);
    const chapterContent = chapter.match(article)?.[1];
    assert.ok(chapterContent);
    assert.equal(page.match(article)?.[1], chapterContent);
  });
}
