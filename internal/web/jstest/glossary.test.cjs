// The console says one thing one way (docs/webui.md, Glossary). This
// fails when a string the operator reads uses a word the glossary says
// not to: in the page's text and in the scripts' string literals.
'use strict';
const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');

const dir = path.join(__dirname, '..', 'assets');
// term to avoid -> what to say instead
const AVOID = [
  [/\bruleset\b/i, 'rules'],
  [/\bappliance\b/i, 'node'],
  [/\bSave and apply\b/, 'Apply'],
  [/\bCustomi[sz]e\b/, 'Arrange'],
  [/\bSubmit\b/, 'a verb and its object'],
  [/\bNo objects yet\b/, 'an empty state that names the kind and offers to create one'],
  [/\bRunning state\b/, 'the object\'s own row and detail; raw kernel state is Diagnostics'],
  [/\bIPS rules\b/, 'IPS signatures or signature sources'],
  [/\bnetops writes\b/, 'kernel writes'],
];

function strings(file) {
  const text = fs.readFileSync(path.join(dir, file), 'utf8');
  const out = [];
  if (file.endsWith('.html')) {
    // The page's visible text, without tags, scripts and comments.
    const visible = text.replace(/<script[\s\S]*?<\/script>/g, '').replace(/<!--[\s\S]*?-->/g, '').replace(/<[^>]+>/g, '\n');
    visible.split('\n').forEach((s, i) => { if (s.trim()) out.push([i + 1, s.trim()]); });
    return out;
  }
  text.split('\n').forEach((line, i) => {
    if (/^\s*\/\//.test(line)) return;
    for (const m of line.matchAll(/(['"`])((?:\\.|(?!\1).)*?)\1/g)) out.push([i + 1, m[2]]);
  });
  return out;
}

test('UI strings follow the glossary', () => {
  const bad = [];
  for (const f of fs.readdirSync(dir).filter(f => /^(index\.html|login\.html|[a-z]+\.js)$/.test(f))) {
    for (const [line, s] of strings(f)) {
      for (const [re, say] of AVOID) if (re.test(s)) bad.push(`${f}:${line}: "${s.slice(0, 80)}" (say: ${say})`);
    }
  }
  assert.deepEqual(bad, [], bad.join('\n'));
});

test('no bare "failed" as a message', () => {
  const bad = [];
  for (const f of fs.readdirSync(dir).filter(f => f.endsWith('.js'))) {
    fs.readFileSync(path.join(dir, f), 'utf8').split('\n').forEach((line, i) => {
      if (/\|\|\s*['"]failed['"]|(toast|textContent\s*=)\s*\(?\s*['"]failed['"]/.test(line)) bad.push(`${f}:${i + 1}: ${line.trim()}`);
    });
  }
  assert.deepEqual(bad, [], 'say what was being done and what to do (problem()):\n' + bad.join('\n'));
});
