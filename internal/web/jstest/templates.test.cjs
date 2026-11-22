// The service group templates (assets/templates.json) are ordinary model
// objects once copied: names, protocols, ports and ICMP types as the model
// accepts them (internal/model/objects.go).
'use strict';
const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');

const tpl = JSON.parse(fs.readFileSync(path.join(__dirname, '..', 'assets', 'templates.json'), 'utf8'));
const objname = /^[A-Za-z0-9][A-Za-z0-9._-]{0,62}$/;
const portrange = p => { const [a, b = a] = p.split('-').map(Number); return a >= 1 && b <= 65535 && a <= b; };

test('templates are objects the model accepts', () => {
  const bad = [];
  const seen = {};
  for (const g of tpl.service_groups) {
    if (!objname.test(g.name)) bad.push(`group ${g.name}: name`);
    if (!g.title || !g.description) bad.push(`group ${g.name}: title and description`);
    for (const s of g.services) {
      const where = `${g.name}/${s.name}`;
      if (!objname.test(s.name)) bad.push(`${where}: name`);
      if (!['tcp', 'udp', 'tcp+udp', 'sctp', 'icmp', 'icmpv6', 'any'].includes(s.protocol)) bad.push(`${where}: protocol`);
      const icmp = s.protocol.startsWith('icmp');
      if (icmp && (s.ports || []).length) bad.push(`${where}: ports on ICMP`);
      if (!icmp && s.icmp_type) bad.push(`${where}: an ICMP type on ${s.protocol}`);
      if (!icmp && !(s.ports || []).every(portrange)) bad.push(`${where}: ports`);
      // A service of the same name means the same in every template,
      // since templates reuse services by name.
      const sig = JSON.stringify([s.protocol, s.ports || [], s.icmp_type || '']);
      if (seen[s.name] && seen[s.name] !== sig) bad.push(`${where}: differs from another template's ${s.name}`);
      seen[s.name] = sig;
    }
  }
  assert.deepEqual(bad, []);
});
