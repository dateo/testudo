// Checks of the topology's layout on the fixtures' graphs (ADR T9 in
// docs/design/topology): the same picture every time, ranks in order, no
// overlaps, no label over a node or a label, no edge through a node, the
// shape budget, search and focus. The graphs are written by the Go tests
// of internal/topograph (go test ./internal/topograph -run TestGolden -update).
// Run: node --test internal/web/jstest   (also run by `go test ./internal/web`).
'use strict';
const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const { TopoLayout } = require('../assets/topolayout.js');

const graph = name => JSON.parse(fs.readFileSync(path.join(__dirname, 'testdata', 'topology-' + name + '.json'), 'utf8'));
const ALL = ['logical-logical', 'logical-sites', 'physical-physical', 'scale-physical', 'scale-physical-search'];
const geometry = r => JSON.stringify({ n: r.nodes.map(n => [n.id, n.x, n.y, n.w, n.h]), f: r.frames.map(f => [f.id, f.x, f.y, f.w, f.h]), e: r.edges.map(e => [e.id, e.points]), l: r.labels.map(l => [l.text, l.x, l.y]) });

test('determinism: the same graph, in any order, gives the same picture', () => {
  for (const name of ALL) {
    const g = graph(name);
    const a = TopoLayout.layout(g), b = TopoLayout.layout(g);
    assert.equal(geometry(a), geometry(b), name);
    const shuffled = { ...g, nodes: [...g.nodes].reverse(), edges: [...g.edges].reverse(), groups: [...(g.groups || [])].reverse() };
    const c = TopoLayout.layout(shuffled);
    const sortById = r => ({ ...r, nodes: [...r.nodes].sort((x, y) => (x.id < y.id ? -1 : 1)), frames: [...r.frames].sort((x, y) => (x.id < y.id ? -1 : 1)), edges: [...r.edges].sort((x, y) => (x.id < y.id ? -1 : 1)), labels: [...r.labels].sort((x, y) => (x.text + x.x < y.text + y.x ? -1 : 1)) });
    assert.equal(geometry(sortById(a)), geometry(sortById(c)), name + ' in reverse order');
  }
});

test('layer order: every rank lies wholly above the next', () => {
  for (const name of ALL) {
    const r = TopoLayout.layout(graph(name));
    const ranks = [...new Set(r.nodes.map(n => n.rank))].sort((x, y) => x - y);
    for (let i = 1; i < ranks.length; i++) {
      const upper = r.nodes.filter(n => n.rank === ranks[i - 1]), lower = r.nodes.filter(n => n.rank === ranks[i]);
      const bottom = Math.max(...upper.map(n => n.y + n.h)), top = Math.min(...lower.map(n => n.y));
      assert.ok(bottom < top, `${name}: rank ${ranks[i - 1]} reaches ${bottom}, rank ${ranks[i]} starts at ${top}`);
    }
  }
  // Physical: firewalls, core, access, edge; Logical: WAN, firewalls, zones.
  const p = TopoLayout.layout(graph('physical-physical'));
  const yOf = kind => p.nodes.filter(n => n.kind === kind).map(n => n.y);
  assert.ok(Math.max(...yOf('firewall')) < Math.min(...yOf('switch')));
  assert.ok(Math.max(...yOf('switch')) < Math.min(...yOf('edge-group')));
  const core = p.nodes.find(n => n.id === 'd:sw-core-01'), access = p.nodes.filter(n => n.rank === 3);
  assert.ok(access.every(n => n.y > core.y + core.h));
  const l = TopoLayout.layout(graph('logical-logical'));
  const wan = l.nodes.filter(n => n.kind === 'wan'), fw = l.nodes.filter(n => n.kind === 'firewall'), seg = l.nodes.filter(n => n.kind === 'segment');
  assert.ok(Math.max(...wan.map(n => n.y + n.h)) < Math.min(...fw.map(n => n.y)));
  assert.ok(Math.max(...fw.map(n => n.y + n.h)) < Math.min(...seg.map(n => n.y)));
});

test('geometry: no overlaps, no label over a node or a label, edges orthogonal and around nodes', () => {
  for (const name of ALL) {
    const g = graph(name);
    for (const opts of [{}, { ports: true }, { ports: true, traffic: false }]) {
      assert.deepEqual(TopoLayout.check(TopoLayout.layout(g, opts)), [], name + ' ' + JSON.stringify(opts));
    }
    // Focused on any node, and with every group opened.
    for (const n of g.nodes.slice(0, 30)) assert.deepEqual(TopoLayout.check(TopoLayout.layout(g, { focus: n.id, ports: true })), [], name + ' focus ' + n.id);
    const all = { expanded: (g.groups || []).map(x => x.id), budget: 1e9, maxWide: 1e9 };
    assert.deepEqual(TopoLayout.check(TopoLayout.layout(g, all)), [], name + ' all open');
  }
});

test('the scale scenario: 40 switches and 400 clients draw at most 60 shapes', () => {
  const g = graph('scale-physical');
  const switches = g.nodes.filter(n => n.kind === 'switch' && n.rank === 3).length;
  const clients = g.nodes.reduce((s, n) => s + ((n.counts || {}).clients || 0), 0);
  assert.ok(switches >= 40 && clients >= 400, `${switches} switches, ${clients} clients`);
  const r = TopoLayout.layout(g);
  assert.ok(r.shapes <= 60, `${r.shapes} shapes`);
  assert.ok(r.collapsed.length > 0);
  // Collapsed groups say what they hold and their problems.
  for (const id of r.collapsed) {
    const n = r.nodes.find(x => x.id === id);
    assert.ok(n && n.kind === 'group' && /switch/.test(n.sub), id);
  }
  // Opening a building shows its floors, the rest stays grouped; opening
  // a floor shows its switches.
  const open = TopoLayout.layout(g, { expanded: ['b:building a'] });
  assert.ok(!open.collapsed.includes('b:building a'));
  assert.ok(open.nodes.some(n => n.id.startsWith('b:building a/')), open.nodes.map(n => n.id).join(' '));
  assert.ok(open.collapsed.includes('b:building b') && open.collapsed.includes('b:data centre'));
  assert.deepEqual(TopoLayout.check(open), []);
  const floor = TopoLayout.layout(g, { expanded: ['b:building a', 'b:building a/floor 1'] });
  assert.ok(floor.nodes.some(n => n.id === 'd:sw-a-floor1-1'));
  assert.ok(floor.shapes <= 60);
  // A container shows eight of a rank and "N more devices".
  const dc = TopoLayout.layout(g, { expanded: ['b:data centre'], budget: 1e9, maxWide: 1e9 });
  const more = dc.nodes.find(n => n.id === 'more:b:data centre/floor 1');
  assert.ok(more && /^5 more devices$/.test(more.label), more && more.label);
  assert.equal(dc.nodes.filter(n => n.frames.includes('b:data centre/floor 1') && n.kind === 'switch').length, 8);
  const all = TopoLayout.layout(g, { expanded: ['b:data centre', 'more:b:data centre/floor 1'], budget: 1e9, maxWide: 1e9 });
  assert.equal(all.nodes.filter(n => n.kind === 'switch' && /^d:sw-c-/.test(n.id)).length, 13);
});

test('search: only the groups on the path open, exactly its edges are highlighted', () => {
  const g = graph('scale-physical-search');
  const p = g.path;
  assert.equal(p.node, 'edge:sw-b-floor1-1');
  const r = TopoLayout.layout(g);
  const groupsOnPath = new Set(p.nodes.flatMap(id => {
    const out = [];
    for (let x = (g.nodes.find(n => n.id === id) || {}).group; x; x = (g.groups.find(gr => gr.id === x) || {}).parent) out.push(x);
    return out;
  }));
  for (const gr of g.groups) {
    const shut = r.collapsed.includes(gr.id) || gr.parent && r.collapsed.includes(gr.parent);
    assert.equal(!shut, groupsOnPath.has(gr.id), gr.id);
  }
  const lit = r.edges.filter(e => e.onPath).flatMap(e => e.ids.filter(id => p.edges.includes(id))).sort();
  assert.deepEqual(lit, [...p.edges].sort());
  assert.ok(r.edges.filter(e => e.onPath).every(e => e.ids.some(id => p.edges.includes(id))));
  assert.deepEqual(r.nodes.filter(n => n.onPath).map(n => n.id).sort(), [...p.nodes].sort());
  // Its port is said on the client's link.
  assert.ok(r.labels.some(l => l.text === p.port + ' · VLAN ' + p.vlan), 'port label');
  assert.ok(r.shapes <= 60);
});

test('focus: the node, its links and neighbours stay; everything else fades', () => {
  const g = graph('physical-physical');
  const r = TopoLayout.layout(g, { focus: 'd:sw-floor2' });
  const near = new Set(['d:sw-floor2']);
  for (const e of g.edges) {
    if (e.from === 'd:sw-floor2') near.add(e.to);
    if (e.to === 'd:sw-floor2') near.add(e.from);
  }
  assert.deepEqual([...near].sort(), ['d:sw-core-01', 'd:sw-floor1', 'd:sw-floor2', 'edge:sw-floor2']);
  for (const n of r.nodes) assert.equal(n.faded, !near.has(n.id), n.id);
  for (const e of r.edges) assert.equal(!e.faded, e.from === 'd:sw-floor2' || e.to === 'd:sw-floor2', e.id);
  // Port names show on the focused links.
  assert.ok(r.labels.some(l => l.text.startsWith('Gi1/0/49')), r.labels.map(l => l.text).join(', '));
  // The down uplink says so, the backup link too.
  const down = r.edges.find(e => e.state === 'down'), backup = r.edges.find(e => e.state === 'backup');
  assert.ok(down && backup);
});

test('no force layout in the topology code', () => {
  const forbidden = /['"](cose|fcose|cola|euler|spread|cose-bilkent)['"]|d3-force|forceSimulation/;
  for (const f of ['topology.js', 'topolayout.js']) {
    const src = fs.readFileSync(path.join(__dirname, '..', 'assets', f), 'utf8');
    assert.ok(!forbidden.test(src), f + ' names a force layout: ' + (src.match(forbidden) || [])[0]);
  }
});
