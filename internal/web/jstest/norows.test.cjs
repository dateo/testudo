// Every list of the console uses the one table (ADR 0006): no script
// writes table rows as HTML strings any more. This fails when one does.
'use strict';
const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');

const dir = path.join(__dirname, '..', 'assets');
const scripts = fs.readdirSync(dir).filter(f => f.endsWith('.js'));

test('no table rows written with innerHTML', () => {
  const bad = [];
  const patterns = [
    /getElementById\(['"][\w-]*body[\w-]*['"]\)\.innerHTML\s*=/,      // a table body by id
    /setHTML\(\s*document\.getElementById\(['"][\w-]*body[\w-]*['"]/, // the same through setHTML
    /\b\w*[bB]ody\.innerHTML\s*=/,                                     // a body kept in a variable
    /innerHTML\s*=[^;]*<tr[\s>]/,                                      // rows as markup
  ];
  for (const f of scripts) {
    fs.readFileSync(path.join(dir, f), 'utf8').split('\n').forEach((line, i) => {
      if (patterns.some(p => p.test(line))) bad.push(`${f}:${i + 1}: ${line.trim()}`);
    });
  }
  assert.deepEqual(bad, [], 'rows belong to dataTable():\n' + bad.join('\n'));
});
