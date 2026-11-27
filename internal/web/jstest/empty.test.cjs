// Empty states come from one catalogue (empty.js, docs/webui.md "Empty
// states"; docs/webui-concept-4.md §3.4). This fails when a script writes
// one of its own, names a key the catalogue lacks, or the docs drift.
'use strict';
const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');

const dir = path.join(__dirname, '..', 'assets');
global.window = {};
require(path.join(dir, 'empty.js'));
const cat = window.Empty.catalogue();
const keys = new Set(cat.map(e => e.key));
const scripts = fs.readdirSync(dir).filter(f => f.endsWith('.js') && f !== 'empty.js');
const src = Object.fromEntries(scripts.map(f => [f, fs.readFileSync(path.join(dir, f), 'utf8')]));
const lines = Object.entries(src).flatMap(([f, s]) => s.split('\n').map((text, i) => ({ f, n: i + 1, text })));
const where = hits => hits.map(h => `${h.f}:${h.n}: ${h.text.trim()}`).join('\n');

test('every entry has a variant, a title and a sentence', () => {
  const variants = new Set(['first', 'running', 'off', 'filtered', 'denied', 'error']);
  for (const e of cat) {
    assert.ok(variants.has(e.variant), `${e.key}: variant ${e.variant}`);
    assert.ok(e.title && !/\.$/.test(e.title), `${e.key}: a title without a full stop`);
    assert.ok(e.text, `${e.key}: one sentence`);
  }
});

test('no empty state outside the catalogue', () => {
  const own = /empty:\s*\{\s*text:|class:\s*'(dim|muted)',\s*text:\s*['"`](No|Nothing|Nobody|Waiting for)\b|'top-empty muted'/;
  const hits = lines.filter(l => own.test(l.text));
  assert.equal(hits.length, 0, 'name an empty.js key instead:\n' + where(hits));
});

test('every key named exists, and every entry is used', () => {
  const named = lines.flatMap(l => [...l.text.matchAll(/(?:empty:\s*\{\s*key:\s*|Empty\.node\()'([\w.]+)'/g)].map(m => ({ ...l, key: m[1] })));
  const missing = named.filter(h => !keys.has(h.key));
  assert.equal(missing.length, 0, 'not in the catalogue:\n' + where(missing));
  const all = Object.values(src).join('\n');
  const unused = [...keys].filter(k => !all.includes(`'${k}'`));
  assert.deepEqual(unused, [], 'entries nothing uses');
});

test('the docs list the catalogue as it is', () => {
  const md = fs.readFileSync(path.join(__dirname, '..', '..', '..', 'docs', 'development', 'design-system', 'empty-states.md'), 'utf8');
  const rows = md.split('\n').filter(l => /^\| `[\w.]+` \|/.test(l)).map(l => l.split('|').slice(1, -1).map(c => c.trim()));
  const doc = rows.map(([k, variant, title, text, action]) => ({ key: k.replace(/`/g, ''), variant, title, text, action }));
  assert.deepEqual(doc, cat, 'regenerate the table in docs/development/design-system/empty-states.md');
});
