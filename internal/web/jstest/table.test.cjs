// Unit tests of the console table's logic without a DOM (assets/table.js).
// Run: node --test internal/web/jstest   (also run by `go test ./internal/web`).
'use strict';
const test = require('node:test');
const assert = require('node:assert/strict');
const { TQ } = require('../assets/table.js');

test('parse: free text, fields, exclusion, lists, quotes', () => {
  const t = TQ.parse('web zone:dmz -state:down port:443,8443 name:"two words" hits:>1000');
  assert.deepEqual(t.map(x => [x.field, x.neg, x.values]), [
    [null, false, ['web']],
    ['zone', false, ['dmz']],
    ['state', true, ['down']],
    ['port', false, ['443', '8443']],
    ['name', false, ['two words']],
    ['hits', false, ['>1000']],
  ]);
});

test('parse: excluded free text, empty input, stray spaces', () => {
  assert.deepEqual(TQ.parse(''), []);
  assert.deepEqual(TQ.parse('   '), []);
  assert.deepEqual(TQ.parse('  -noise ').map(x => [x.field, x.neg, x.values]), [[null, true, ['noise']]]);
});

test('format is the inverse of parse', () => {
  for (const q of ['web zone:dmz', '-state:down port:443,8443', 'name:"two words"', 'src:10.1.0.0/16']) {
    assert.equal(TQ.format(TQ.parse(q)), q);
  }
  assert.equal(TQ.format([TQ.token('zone', 'my zone', true)]), '-zone:"my zone"');
});

test('addresses: v4, v6, compressed, embedded v4, ports and brackets', () => {
  assert.equal(TQ.ip('10.1.2.3').v, 0x0a010203n);
  assert.equal(TQ.ip('256.1.1.1'), null);
  assert.equal(TQ.ip('2001:db8::1').v, 0x20010db8000000000000000000000001n);
  assert.equal(TQ.ip('::').v, 0n);
  assert.equal(TQ.ip('::ffff:10.0.0.1').v, 0xffff0a000001n);
  assert.equal(TQ.ip('1::2::3'), null);
  assert.equal(TQ.ip('1:2:3:4:5:6:7:8:9'), null);
  assert.equal(TQ.net('[2607:6bc0::10]:443').bits, 128);
  assert.equal(TQ.net('192.168.178.138:44740').v, TQ.ip('192.168.178.138').v);
  assert.equal(TQ.net('10.0.0.0/33'), null);
});

test('within: networks contain addresses and smaller networks of their family', () => {
  const n = TQ.net('10.1.0.0/16');
  assert.ok(TQ.within(TQ.net('10.1.200.7'), n));
  assert.ok(TQ.within(TQ.net('10.1.4.0/24'), n));
  assert.ok(!TQ.within(TQ.net('10.2.0.1'), n));
  assert.ok(!TQ.within(TQ.net('10.0.0.0/8'), n));
  assert.ok(!TQ.within(TQ.net('::1'), n));
  assert.ok(TQ.within(TQ.net('2a04:4540:7002:7400::1'), TQ.net('2a04:4540::/32')));
});

test('numbers, durations and comparisons', () => {
  assert.equal(TQ.number('1.5k'), 1500);
  assert.equal(TQ.number('2GiB'), 2 * 1024 ** 3);
  assert.equal(TQ.number('5m', 'duration'), 300);
  assert.ok(TQ.compare(1500, '>1000'));
  assert.ok(!TQ.compare(999, '>=1000'));
  assert.ok(TQ.compare(120, '<5m', 'duration'));
  assert.ok(TQ.compare(150, '100-200'));
  assert.ok(TQ.compare(7, '7'));
  assert.ok(!TQ.compare('x', '7'));
});

test('ports: single, ranges, overlaps', () => {
  assert.ok(TQ.portMatch('443', '443'));
  assert.ok(TQ.portMatch('1000-2000', '1500'));
  assert.ok(TQ.portMatch('1500', '1000-2000'));
  assert.ok(!TQ.portMatch('80', '443'));
});

const cols = [
  { key: 'name' },
  { key: 'src', type: 'address', aliases: ['addr'] },
  { key: 'dst', type: 'address', aliases: ['addr'] },
  { key: 'ports', type: 'port', aliases: ['port'] },
  { key: 'hits', type: 'number' },
  { key: 'zone', aliases: ['zone'], value: r => r.zone_id, text: r => ({ z1: 'dmz', z2: 'lan' })[r.zone_id] || '', type: 'exact' },
];
const rows = [
  { name: 'web-in', src: '0.0.0.0/0', dst: '10.1.0.10', ports: ['443'], hits: 5000, zone_id: 'z1' },
  { name: 'ssh-admin', src: '10.9.0.0/24', dst: '10.1.0.0/16', ports: ['22'], hits: 12, zone_id: 'z2' },
  { name: 'smb-block', src: '0.0.0.0/0', dst: '10.1.0.20', ports: ['445', '139'], hits: 0, zone_id: 'z2' },
];
const names = r => r.map(x => x.name);

test('filter: free text, fields by type, aliases, exclusion, references by name', () => {
  const f = q => names(TQ.filter(rows, TQ.parse(q), cols).rows);
  assert.deepEqual(f('smb'), ['smb-block']);
  assert.deepEqual(f('dst:10.1.0.0/24'), ['web-in', 'smb-block']);
  // A row matches when its address or network lies inside the term's, so a
  // filter narrows: 0.0.0.0/0 is not "inside" 10.9.0.0/16.
  assert.deepEqual(f('addr:10.9.0.0/16'), ['ssh-admin']);
  assert.deepEqual(f('addr:10.9.0.5'), []);
  assert.deepEqual(f('port:440-450'), ['web-in', 'smb-block']);
  assert.deepEqual(f('hits:>10 -name:web'), ['ssh-admin']);
  assert.deepEqual(f('zone:lan'), ['ssh-admin', 'smb-block']);
  assert.deepEqual(f('zone:z1'), ['web-in']);
  assert.deepEqual(f('zone:dmz,lan hits:0'), ['smb-block']);
});

test('filter: an unknown field matches nothing and is reported', () => {
  const r = TQ.filter(rows, TQ.parse('colour:red'), cols);
  assert.deepEqual(r.rows, []);
  assert.deepEqual(r.unknown, ['colour']);
});

test('facets count values, arrays per element, most frequent first', () => {
  assert.deepEqual(TQ.facets(rows, cols[5]), [['lan', 2], ['dmz', 1]]);
  assert.deepEqual(TQ.facets(rows, cols[3]).slice(0, 1), [['139', 1]]);
});

test('URL state round-trips terms, sort and the open row', () => {
  const s = TQ.writeState('tab=references', { q: 'zone:dmz port:443', sort: [{ id: 'hits', desc: true }, { id: 'name', desc: false }], open: 'abc' });
  assert.equal(s, 'tab=references&q=zone%3Admz%20port%3A443&sort=-hits%2Cname&open=abc');
  assert.deepEqual(TQ.readState(s), { q: 'zone:dmz port:443', sort: [{ id: 'hits', desc: true }, { id: 'name', desc: false }], open: 'abc' });
  assert.equal(TQ.writeState('q=x&open=1', { q: '', sort: [], open: '' }), '');
});

test('formatting: units, middle truncation, relative and absolute time', () => {
  assert.equal(TQ.bytes(512), '512 B');
  assert.equal(TQ.bytes(1536), '1.5 KiB');
  assert.equal(TQ.bits(1.2e9), '1.2 Gbit/s');
  assert.equal(TQ.count(31), '31');
  assert.equal(TQ.count(1200), '1.2 k');
  assert.equal(TQ.middle('2a04:4540:7002:7400:1bec:5441:ebdc:11c6', 21), '2a04:4540:…:ebdc:11c6');
  assert.equal(TQ.middle('short'), 'short');
  const now = Date.parse('2026-11-22T12:00:00Z');
  assert.equal(TQ.ago('2026-11-22T11:56:00Z', now), '4 min ago');
  assert.equal(TQ.ago('2026-11-22T12:00:30Z', now), 'in 30 s');
  assert.equal(TQ.absolute('2026-11-22T10:33:26Z', 'Europe/Berlin'), '2026-11-22 11:33:26 CET');
  assert.equal(TQ.absolute('2026-11-22T10:33:26Z', 'UTC'), '2026-11-22 10:33:26 UTC');
});
