// How the console answers goes through feedback.js
// (docs/webui-concept-4.md §3.7). This fails when a script goes around it:
// the browser's own dialogs, a "Loading…" text, an error shown as a note
// that leaves by itself.
'use strict';
const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');

const dir = path.join(__dirname, '..', 'assets');
const scripts = fs.readdirSync(dir).filter(f => f.endsWith('.js'));
const lines = f => fs.readFileSync(path.join(dir, f), 'utf8').split('\n').map((text, i) => ({ f, n: i + 1, text }));
const all = scripts.flatMap(lines);
const where = hits => hits.map(h => `${h.f}:${h.n}: ${h.text.trim()}`).join('\n');

test('no native confirm, alert or prompt', () => {
  const hits = all.filter(l => /(^|[^\w.])(confirm|alert|prompt)\(/.test(l.text) && !/^\s*(function|\/\/)/.test(l.text)
    && !(l.f === 'feedback.js' && /function confirm\(/.test(l.text)));
  assert.equal(hits.length, 0, 'use Feedback.confirm:\n' + where(hits));
});

test('no Loading text; a skeleton shows after 300 ms instead', () => {
  const hits = all.filter(l => /['"`]Loading(…|\.\.\.)['"`]/.test(l.text));
  assert.equal(hits.length, 0, 'use Feedback.later or Feedback.skeleton:\n' + where(hits));
});

test('an error is never a note that leaves by itself', () => {
  const failing = /\b(fail|failed|could not|cannot|error)\b/i;
  const hits = all.filter(l => {
    const m = /(Feedback\.ok|showToast)\(([^;]*)/.exec(l.text);
    if (!m) return false;
    // showToast(..., true) and toast(..., 'err') are errors and stay.
    if (/,\s*true\)\s*;?\s*$/.test(m[2])) return false;
    return failing.test(m[2].split(',')[0]);
  });
  assert.equal(hits.length, 0, 'pass the error kind so it stays until dismissed:\n' + where(hits));
});

test('one toast system', () => {
  const hits = all.filter(l => /cfg-toast|getElementById\('toast'\)/.test(l.text));
  assert.equal(hits.length, 0, where(hits));
});
