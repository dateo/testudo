// The DOM's append, prepend, replaceChildren, before, after and
// replaceWith take nodes one by one: an array passed as one argument
// shows as "[object HTMLButtonElement]". The console's own el() and mk()
// flatten; these do not, so a list goes in spread.
'use strict';
const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');

const dir = path.join(__dirname, '..', 'assets');

// args splits the arguments of the call that opens at i, at the top level.
function args(s, i) {
  const out = [];
  let depth = 1, start = i, quote = null;
  for (; i < s.length && depth; i++) {
    const c = s[i];
    if (quote) {
      if (c === '\\') i++;
      else if (c === quote) quote = null;
      continue;
    }
    if (c === '"' || c === "'" || c === '`') quote = c;
    else if ('([{'.includes(c)) depth++;
    else if (')]}'.includes(c)) {
      if (!--depth) out.push(s.slice(start, i));
    } else if (c === ',' && depth === 1) {
      out.push(s.slice(start, i));
      start = i + 1;
    }
  }
  return out;
}

test('no list passed whole to a DOM insertion', () => {
  const hits = [];
  for (const f of fs.readdirSync(dir).filter(f => f.endsWith('.js'))) {
    const s = fs.readFileSync(path.join(dir, f), 'utf8');
    const call = /\.(replaceChildren|append|prepend|before|after|replaceWith)\(/g;
    let m;
    while ((m = call.exec(s))) {
      for (const a of args(s, m.index + m[0].length).map(x => x.trim())) {
        if (a.startsWith('...')) continue;
        const list = a.startsWith('[') || (/^[\w$.?()[\]'" |&]*\.(map|filter|flatMap|slice)\(/.test(a) && !/^\w+\(/.test(a));
        if (list) hits.push(`${f}:${s.slice(0, m.index).split('\n').length}: ${a.slice(0, 80).replace(/\s+/g, ' ')}`);
      }
    }
  }
  assert.equal(hits.length, 0, 'spread the list (...list):\n' + hits.join('\n'));
});
