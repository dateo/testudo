// Holds the console's ListInput rules (internal/web/assets/components/
// list-input.js) to internal/model/testdata/listvalues.json, the file the
// server's validators are held to in model.TestListValues.
//
//   node scripts/listvalues.mjs
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const root = path.join(path.dirname(fileURLToPath(import.meta.url)), '..');
const { RULES, check, split } = await import(path.join(root, 'internal/web/assets/components/list-input.js'));
const v = JSON.parse(fs.readFileSync(path.join(root, 'internal/model/testdata/listvalues.json'), 'utf8'));
let bad = 0;
const fail = m => { bad++; console.log('FAIL', m); };
for (const [rule, c] of Object.entries(v.rules)) {
  if (!RULES[rule]) { fail(`no rule ${rule} in the console`); continue; }
  for (const s of c.good) if (!RULES[rule](s)) fail(`${rule} rejects ${JSON.stringify(s)}`);
  for (const s of c.bad) if (RULES[rule](s)) fail(`${rule} accepts ${JSON.stringify(s)}`);
}
for (const n of v.normalise) {
  const r = check(n.type, n.rule, n.in);
  if (!r.ok || r.value !== n.out) fail(`${n.type} ${JSON.stringify(n.in)} → ${JSON.stringify(r.value)} (${r.ok ? 'ok' : r.reason}), want ${JSON.stringify(n.out)}`);
}
for (const s of v.split) {
  const got = split(s.type, s.in);
  if (JSON.stringify(got) !== JSON.stringify(s.out)) fail(`split ${s.type} ${JSON.stringify(s.in)} → ${JSON.stringify(got)}`);
}
// The reason a bad port gives is the draft's.
const p = check('port-range', 'portrange', '70000');
if (p.ok || !/^70000 is not a port\. Ports are 1–65535/.test(p.reason)) fail('70000: ' + p.reason);
if (check('port-range', 'portrange', '4500').note !== 'IPsec NAT-T') fail('4500 has no name');
console.log(bad ? `${bad} failed` : 'listvalues: ok');
process.exit(bad ? 1 : 0);
