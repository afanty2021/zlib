// The WeCom/Hermes skill-index router routes on the first 60 characters of a
// description alone. Three routing regressions happened this way (see the
// guard comment in check-docs.mjs); these checks pin two of them as fixtures
// so the trigger set cannot silently shrink again.
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { test } from 'node:test';
import { routingTriggerProblems, skillIndexWindow, englishOnly, cjkAllowed } from './check-docs.mjs';

const skillPath = '.agents/skills/zlib/SKILL.md';
const windowProblem = (label) =>
  `routing trigger (${label}) left the ${skillIndexWindow}-char skill-index window — front-load it in the description`;

const liveDescription = () =>
  readFileSync(new URL(`../${skillPath}`, import.meta.url), 'utf8')
    .split('\n')
    .find((line) => line.startsWith('description:'));

test('the live zlib description keeps every routing trigger inside the window', () => {
  assert.deepEqual(routingTriggerProblems(skillPath, liveDescription()), []);
});

// The description as merged by rebase-trial4 (eaaa6d3): the cover trigger sat
// past the clip, so cover photos stopped routing to zlib (fixed by 8ad53f8).
test('the merged description that lost the cover trigger fails the guard', () => {
  const line = 'description: Search and download Z-Library books and articles by keyword or DOI, browse saved books and recommendations, check download history and quota, import files into WeRead, and diagnose connectivity with the zlib CLI. A photo or screenshot of a book is a search request: identify the book from the image and search here instead of the web. Use the metadata skill for local e-book metadata and the kindle skill for Kindle delivery.';
  assert.deepEqual(routingTriggerProblems(skillPath, line), [windowProblem('photos/covers')]);
});

// The description written by 8ad53f8 itself: it re-front-loaded the cover
// trigger but pushed the article trigger past the clip.
test('the cover-fix description that lost the article trigger fails the guard', () => {
  const line = 'description: "Find and download Z-Library books; book photos/covers are search requests: identify the book from the image and search here instead of describing it or the web. Keyword or DOI search, saved books, recommendations, history and quota, WeRead import, connectivity diagnosis via the zlib CLI. For local e-book metadata use the metadata skill; for Kindle delivery use the kindle skill."';
  assert.deepEqual(routingTriggerProblems(skillPath, line), [windowProblem('articles/papers')]);
});

test('files outside the zlib skill are not routed on and never fail the guard', () => {
  assert.deepEqual(routingTriggerProblems('README.md', 'description: nothing routable here'), []);
  assert.deepEqual(routingTriggerProblems('.agents/skills/zlib/references/connection.md', 'description: "books"'), []);
});

// The cjkAllowed entries carry no test of their own inside check-docs.mjs;
// pin the file set they cover so the exemption cannot widen silently.
test('every zlib skill file quoting CJK is covered by its cjkAllowed entry', () => {
  const quoting = [
    '.agents/skills/zlib/references/acceptance.md',
    'plugins/zlib/skills/zlib/references/acceptance.md',
    '.agents/skills/zlib/references/book-image-search.md',
    'plugins/zlib/skills/zlib/references/book-image-search.md',
    '.agents/skills/zlib/references/decision-card.md',
    'plugins/zlib/skills/zlib/references/decision-card.md',
    '.agents/skills/zlib/references/edition-identity.md',
    'plugins/zlib/skills/zlib/references/edition-identity.md',
  ];
  for (const name of quoting) {
    assert.ok(englishOnly.some((re) => re.test(name)), `${name} must stay in English-only scope`);
    assert.ok(cjkAllowed.some((re) => re.test(name)), `${name} quotes CJK and needs its cjkAllowed entry`);
  }
});

test('the zlib cjkAllowed entries stay narrow', () => {
  // SKILL.md, connection.md and recovery.md are in scope and NOT exempt:
  // SKILL.md quotes no CJK since the search-flow terms moved to
  // book-image-search.md, and CJK in these files must keep failing.
  for (const name of [
    '.agents/skills/zlib/SKILL.md',
    'plugins/zlib/skills/zlib/SKILL.md',
    '.agents/skills/zlib/references/connection.md',
    '.agents/skills/zlib/references/recovery.md',
  ]) {
    assert.ok(englishOnly.some((re) => re.test(name)), `${name} must stay in English-only scope`);
    assert.ok(!cjkAllowed.some((re) => re.test(name)), `${name} must not be exempt`);
  }
  // Anchored entries: near-miss paths cannot ride the exemption.
  const nearMisses = [
    '.agents/skills/zlib/references/edition-identity.md.bak',
    '.agents/skills/zlib/references/edition-identity.md/extra.md',
    '.agents/skills/zlib/references/acceptance.md.bak',
    '.agents/skills/other/SKILL.md',
    'plugins/zlib2/skills/zlib/SKILL.md',
  ];
  for (const name of nearMisses) {
    assert.ok(!cjkAllowed.some((re) => re.test(name)), `${name} must not match any cjkAllowed entry`);
  }
});
