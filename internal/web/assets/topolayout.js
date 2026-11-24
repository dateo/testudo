// The topology's layout (ADR T2 in docs/design/topology): a pure function
// from the graph GET /api/v1/topology answers to positions, frames and
// orthogonal edge routes. No DOM, no randomness, no clock: the same graph
// and options give the same picture, so a refresh never moves anything.
// Cytoscape draws the result as it is (topology.js); Node's test runner
// checks it on the fixtures' graphs (jstest/topolayout.test.cjs).
//
// The ranks are semantic and come with the data (Logical: internet,
// firewalls, zones; Physical: firewalls, core, distribution, access, edge),
// so what is left is the classic layered work:
//   1. collapse groups until the picture fits the shape budget,
//   2. order the members of every container (the page, a building, a
//      floor, a zone) by the barycenter of their neighbours, ties by name,
//   3. place them left to right with parents centred over their children,
//   4. stack the ranks with room for frame headers and edge channels,
//   5. route each edge down, along a channel lane and down again.
'use strict';

const TopoLayout = (() => {
  // Fixed sizes per kind: [width, height].
  const SIZE = {
    wan: [176, 52], firewall: [184, 52], switch: [176, 48], router: [176, 48], device: [176, 48],
    segment: [176, 52], host: [176, 52], site: [184, 48], tunnel: [184, 48], 'edge-group': [176, 44],
    group: [248, 56], more: [176, 40],
  };
  const DEF = [176, 48];
  const GAP = 24;        // between neighbours in a row
  const STACK_GAP = 10;  // between members of a column (zone, sites)
  const PAD = 14;        // frame padding (sides, bottom)
  const HEAD = 30;       // frame header (its label)
  const CHANNEL = 44;    // the least room for edges between two ranks
  const LANE = 9;        // between lanes of one channel
  const RANK_W = 96;     // the rank labels' column (Physical)
  const MARGIN = 24;
  const LABEL_H = 14, CHAR_W = 6.6;
  const BUDGET = 60, MAX_ROW = 8, MAX_WIDE = 12; // shapes; per container and rank; per rank
  const STACKED = new Set(['zone', 'sites']);       // members in a column
  const FRAMED = new Set(['ha', 'zone', 'sites', 'site']);
  const LOCATION = new Set(['building', 'floor']);  // collapsed off the search path
  const KIND_ORDER = { segment: 0, host: 1, site: 2, tunnel: 3, more: 9 };

  // natural compares names with their numbers as numbers: sw-2 < sw-10.
  function natural(a, b) {
    const re = /(\d+)|(\D+)/g;
    const as = String(a ?? '').toLowerCase().match(re) || [], bs = String(b ?? '').toLowerCase().match(re) || [];
    for (let i = 0; i < Math.min(as.length, bs.length); i++) {
      const x = as[i], y = bs[i];
      if (x === y) continue;
      if (/^\d/.test(x) && /^\d/.test(y)) return (Number(x) - Number(y)) || (x.length - y.length);
      return x < y ? -1 : 1;
    }
    return as.length - bs.length;
  }
  const cmp = (a, b) => (a < b ? -1 : a > b ? 1 : 0);
  const mean = xs => xs.reduce((s, x) => s + x, 0) / xs.length;

  function fmtMbps(m) {
    if (!m) return '';
    if (m >= 1000) return (Math.round(m / 100) / 10).toString().replace(/\.0$/, '') + ' G';
    return Math.round(m) + ' M';
  }
  const hhmm = iso => (iso ? String(iso).slice(11, 16) : '');

  function layout(graph, options = {}) {
    const o = { budget: BUDGET, maxWide: MAX_WIDE, expanded: [], collapsed: [], focus: '', ports: false, traffic: true, rankLabels: graph.view === 'physical', fmtTime: hhmm, ...options };
    const path = o.path !== undefined ? o.path : graph.path;
    const nodes = new Map((graph.nodes || []).map(n => [n.id, n]));
    const groups = new Map((graph.groups || []).map(g => [g.id, g]));
    const allEdges = graph.edges || [];

    // ---- the group tree -------------------------------------------------
    const parentOf = id => (nodes.has(id) ? (nodes.get(id).group || '') : (groups.get(id)?.parent || ''));
    const ancCache = new Map();
    const ancestors = id => { // innermost first
      if (ancCache.has(id)) return ancCache.get(id);
      const out = [];
      for (let g = parentOf(id); g && groups.has(g) && !out.includes(g); g = groups.get(g).parent || '') out.push(g);
      ancCache.set(id, out);
      return out;
    };
    const depth = gid => ancestors(gid).length;
    const sizeOf = new Map();
    for (const n of nodes.values()) for (const g of ancestors(n.id)) sizeOf.set(g, (sizeOf.get(g) || 0) + 1);
    const groupsOuterFirst = [...groups.values()].sort((a, b) => depth(a.id) - depth(b.id) || natural(a.label, b.label) || cmp(a.id, b.id));
    const buildings = [...groups.values()].filter(g => g.kind === 'building' && !g.parent).length;

    // ---- collapse: the search path, the focus, the budget ---------------
    const expanded = new Set(o.expanded);
    const pathNodes = new Set(path && path.node ? path.nodes || [] : []);
    const pathEdges = new Set(path && path.node ? path.edges || [] : []);
    const keepOpen = new Set();
    for (const id of pathNodes) {
      if (groups.has(id)) keepOpen.add(id);
      for (const g of ancestors(id)) keepOpen.add(g);
    }
    if (o.focus) for (const g of ancestors(o.focus)) keepOpen.add(g);
    const collapsed = new Set(o.collapsed.filter(id => groups.has(id) && !keepOpen.has(id)));
    const hiddenBy = id => ancestors(id).some(g => collapsed.has(g));
    if (pathNodes.size) {
      // Search expands only the groups on its path (ADR T6).
      for (const g of groupsOuterFirst) {
        if (LOCATION.has(g.kind) && g.collapsible && !keepOpen.has(g.id) && !expanded.has(g.id) && !hiddenBy(g.id)) collapsed.add(g.id);
      }
    }

    // build works out what is visible under a set of collapsed groups.
    function build() {
      const rep = new Map(); // node or group id -> the visible id standing for it, '' when hidden
      const outer = id => { let r = ''; for (const g of ancestors(id)) if (collapsed.has(g)) r = g; return r; };
      for (const n of nodes.values()) rep.set(n.id, outer(n.id) || n.id);
      for (const g of groups.values()) rep.set(g.id, outer(g.id) || g.id);
      const open = g => !collapsed.has(g) && !hiddenBy(g);
      // "N more devices": a container shows at most eight of a rank.
      const more = [];
      const byContainer = new Map();
      for (const n of nodes.values()) {
        if (rep.get(n.id) !== n.id || n.kind === 'edge-group') continue;
        const key = (n.group || '') + '\u0000' + n.rank;
        if (!byContainer.has(key)) byContainer.set(key, []);
        byContainer.get(key).push(n);
      }
      for (const [key, list] of [...byContainer].sort((a, b) => cmp(a[0], b[0]))) {
        const gid = key.split('\u0000')[0];
        if (!gid || list.length <= MAX_ROW || expanded.has('more:' + gid)) continue;
        const pri = n => (pathNodes.has(n.id) || n.id === o.focus ? 0 : n.state && n.state !== 'ok' ? 1 : 2);
        list.sort((a, b) => pri(a) - pri(b) || natural(a.label, b.label) || cmp(a.id, b.id));
        const hide = list.slice(MAX_ROW);
        for (const n of hide) rep.set(n.id, '');
        more.push({ id: 'more:' + gid, kind: 'more', label: hide.length + ' more devices', sub: 'expand to show them', rank: list[0].rank, group: gid, count: hide.length, state: 'ok' });
      }
      // What hangs only from hidden devices is hidden with them.
      for (const n of [...nodes.values()].sort((a, b) => a.rank - b.rank || cmp(a.id, b.id))) {
        if (rep.get(n.id) !== n.id) continue;
        const ups = allEdges.filter(e => (e.to === n.id && nodes.get(e.from)?.rank < n.rank) || (e.from === n.id && nodes.get(e.to)?.rank < n.rank));
        if (ups.length && ups.every(e => rep.get(e.to === n.id ? e.from : e.to) === '')) rep.set(n.id, '');
      }
      const visibleNodes = [...nodes.values()].filter(n => rep.get(n.id) === n.id);
      const boxes = groupsOuterFirst.filter(g => collapsed.has(g.id) && !hiddenBy(g.id));
      const containers = groupsOuterFirst.filter(g => open(g.id));
      const countDirect = gid => visibleNodes.filter(n => n.group === gid && n.kind !== 'edge-group').length + more.filter(m => m.group === gid).length;
      const drawn = g => FRAMED.has(g.kind) || (g.kind === 'building' && buildings > 1) || (g.kind === 'floor' && countDirect(g.id) > 1) || (!LOCATION.has(g.kind) && !FRAMED.has(g.kind));
      const framed = containers.filter(g => drawn(g) && (sizeOf.get(g.id) || 0) > 0);
      const shapes = visibleNodes.length + boxes.length + more.length + framed.length;
      const perRank = new Map();
      for (const n of [...visibleNodes, ...more]) perRank.set(n.rank, (perRank.get(n.rank) || 0) + 1);
      for (const g of boxes) perRank.set(g.rank, (perRank.get(g.rank) || 0) + 1);
      const widest = Math.max(0, ...perRank.values());
      return { rep, more, visibleNodes, boxes, containers, framed: new Set(framed.map(g => g.id)), shapes, widest };
    }

    let vis = build();
    if (!pathNodes.size) {
      for (;;) {
        if (vis.shapes <= o.budget && vis.widest <= o.maxWide) break;
        const cand = groupsOuterFirst.filter(g => g.collapsible && !collapsed.has(g.id) && !hiddenBy(g.id) && !keepOpen.has(g.id) && !expanded.has(g.id) && (sizeOf.get(g.id) || 0) > 1);
        if (!cand.length) break;
        cand.sort((a, b) => depth(a.id) - depth(b.id) || (sizeOf.get(b.id) || 0) - (sizeOf.get(a.id) || 0) || natural(a.label, b.label) || cmp(a.id, b.id));
        collapsed.add(cand[0].id);
        vis = build();
      }
    }

    // ---- units and containers -------------------------------------------
    // A unit is what a container places: a node, a collapsed group's box,
    // a "more" node, or a child container.
    const units = new Map();
    const unit = (id, kind, data, w, h, rank) => { const u = { id, kind, data, w, h, lo: rank, hi: rank, x: 0, dy: 0, container: '' }; units.set(id, u); return u; };
    for (const n of vis.visibleNodes) {
      const [w, h] = SIZE[n.kind] || DEF;
      unit(n.id, 'node', n, w, h, n.rank).container = n.group || '';
    }
    for (const g of vis.boxes) {
      const ranks = [...nodes.values()].filter(n => ancestors(n.id).includes(g.id)).map(n => n.rank);
      const r = ranks.length ? Math.min(...ranks) : g.rank;
      unit(g.id, 'box', g, SIZE.group[0], SIZE.group[1], r).container = g.parent || '';
    }
    for (const m of vis.more) unit(m.id, 'more', m, SIZE.more[0], SIZE.more[1], m.rank).container = m.group;
    const conts = new Map([['', { id: '', kind: 'root', data: null, children: [], drawn: false, stacked: false }]]);
    for (const g of vis.containers) conts.set(g.id, { id: g.id, kind: 'container', data: g, children: [], drawn: vis.framed.has(g.id), stacked: STACKED.has(g.kind), container: g.parent || '' });
    for (const u of units.values()) conts.get(conts.has(u.container) ? u.container : '').children.push(u);
    for (const c of conts.values()) if (c.id) conts.get(conts.has(c.container) ? c.container : '').children.push(c);
    // Containers without anything visible inside take no room.
    const live = c => c.kind !== 'root' && c.kind !== 'container' ? true : c.children.some(live);
    for (const c of conts.values()) c.children = c.children.filter(live);
    const padOf = c => (c.drawn ? PAD : 0);

    // The visible ends of an edge: a node, a box, a "more", or an open
    // group's frame; parallel edges between collapsed boxes merge.
    const endOf = id => {
      const r = vis.rep.get(id);
      if (!r) return '';
      return units.has(r) || conts.has(r) ? r : '';
    };
    const vEdges = [];
    const merged = new Map();
    for (const e of allEdges) {
      const a = endOf(e.from), b = endOf(e.to);
      if (!a || !b || a === b) continue;
      const direct = a === e.from && b === e.to;
      const key = direct ? e.id : 'm:' + [a, b].sort().join('|');
      if (!direct && merged.has(key)) {
        const m = merged.get(key);
        m.ids.push(e.id);
        if (e.state === 'down' || (e.state !== 'ok' && m.state === 'ok')) m.state = e.state;
        continue;
      }
      const v = { id: direct ? e.id : key, ids: [e.id], from: a, to: b, kind: e.kind, state: e.state || 'ok', data: e, merged: !direct };
      if (!direct) merged.set(key, v);
      vEdges.push(v);
    }

    // ---- x: every container, inside out ----------------------------------
    const contOf = id => (units.has(id) ? units.get(id).container : conts.get(id)?.container ?? '');
    const containerChain = id => { const out = []; for (let c = contOf(id); ; c = conts.get(c)?.container ?? '') { out.push(conts.has(c) ? c : ''); if (!c || !conts.has(c)) break; } return out; };
    const thing = id => units.get(id) || conts.get(id);
    // offsetIn: which child of container c holds the visible end id, and the
    // end's centre within that child.
    function offsetIn(id, c) {
      let u = thing(id);
      let off = u.w / 2;
      for (let guard = 0; guard < 64; guard++) {
        const p = units.has(u.id) ? u.container : u.container ?? '';
        const pid = conts.has(p) ? p : '';
        if (pid === c) return { u, off };
        if (!pid) return null;
        const pc = conts.get(pid);
        off += u.x + padOf(pc);
        u = pc;
      }
      return null;
    }
    const keyOf = u => {
      const d = u.data || {};
      const last = (u.kind === 'container' && d.kind === 'sites') || u.kind === 'more' ? 1 : 0;
      return { last, label: d.label || u.id };
    };
    const byKey = (a, b) => keyOf(a).last - keyOf(b).last || natural(keyOf(a).label, keyOf(b).label) || cmp(a.id, b.id);

    function place(row, desired, weight) {
      // Least squares under the row's order and gaps (pool adjacent violators).
      const off = [];
      let acc = 0;
      for (const u of row) { off.push(acc); acc += u.w + GAP; }
      const blocks = [];
      let prev = 0;
      row.forEach((u, i) => {
        const t = desired[i] != null ? desired[i] - off[i] : prev;
        const w = desired[i] != null ? weight[i] : 1e-3;
        prev = t;
        blocks.push({ v: t, w, s: i, e: i });
        while (blocks.length > 1 && blocks[blocks.length - 2].v > blocks[blocks.length - 1].v) {
          const b = blocks.pop(), a = blocks.pop();
          blocks.push({ v: (a.v * a.w + b.v * b.w) / (a.w + b.w), w: a.w + b.w, s: a.s, e: b.e });
        }
      });
      for (const b of blocks) for (let i = b.s; i <= b.e; i++) row[i].x = b.v + off[i];
    }

    function layoutContainer(c) {
      for (const ch of c.children) if (conts.has(ch.id) && ch !== c) layoutContainer(ch);
      for (const ch of c.children) if (conts.has(ch.id)) {
        const spans = ch.children.map(x => [x.lo, x.hi]);
        ch.lo = Math.min(...spans.map(s => s[0]));
        ch.hi = Math.max(...spans.map(s => s[1]));
      }
      const kids = c.children;
      if (!kids.length) { c.contentW = 0; c.w = 0; return; }
      if (c.stacked) {
        kids.sort((a, b) => (KIND_ORDER[a.data?.kind] ?? 5) - (KIND_ORDER[b.data?.kind] ?? 5) || byKey(a, b));
        let y = 0;
        for (const u of kids) { u.x = 0; u.dy = y; y += u.h + STACK_GAP; }
        c.contentW = Math.max(...kids.map(u => u.w));
        for (const u of kids) u.x = (c.contentW - u.w) / 2;
        c.stackH = y - STACK_GAP;
        c.w = c.contentW + 2 * padOf(c);
        return;
      }
      // Neighbours inside this container, with where on each unit they attach.
      const pairs = [];
      for (const e of vEdges) {
        const a = offsetIn(e.from, c.id), b = offsetIn(e.to, c.id);
        if (!a || !b || a.u === b.u) continue;
        pairs.push({ a: a.u, ao: a.off, b: b.u, bo: b.off });
      }
      const los = [...new Set(kids.map(u => u.lo))].sort((x, y) => x - y);
      const rows = los.map(r => kids.filter(u => u.lo === r).sort(byKey));
      const rowIdx = u => los.indexOf(u.lo);
      // Barycenter sweeps: down, up, down; ties keep the name order.
      const pos = new Map();
      const index = () => rows.forEach(row => row.forEach((u, i) => pos.set(u, (i + 0.5) / row.length)));
      index();
      for (const dir of [1, -1, 1]) {
        const seq = dir > 0 ? rows.map((_, i) => i).slice(1) : rows.map((_, i) => i).slice(0, -1).reverse();
        for (const i of seq) {
          const bc = new Map();
          for (const u of rows[i]) {
            const nb = [];
            for (const p of pairs) {
              const other = p.a === u ? p.b : p.b === u ? p.a : null;
              if (other && (dir > 0 ? rowIdx(other) < i : rowIdx(other) > i)) nb.push(pos.get(other));
            }
            bc.set(u, nb.length ? mean(nb) : pos.get(u));
          }
          rows[i].sort((a, b) => keyOf(a).last - keyOf(b).last || bc.get(a) - bc.get(b));
          index();
        }
      }
      // Bottom up: parents over their children; then top down: what hangs
      // from something above goes under it.
      const want = (u, below) => {
        const xs = [];
        for (const p of pairs) {
          let mine, other, oOff;
          if (p.a === u) { mine = p.ao; other = p.b; oOff = p.bo; } else if (p.b === u) { mine = p.bo; other = p.a; oOff = p.ao; } else continue;
          if (below ? rowIdx(other) > rowIdx(u) : rowIdx(other) < rowIdx(u)) xs.push(other.x + oOff - mine);
        }
        return xs.length ? mean(xs) : null;
      };
      for (let i = rows.length - 1; i >= 0; i--) {
        const d = rows[i].map(u => (i === rows.length - 1 ? null : want(u, true)));
        place(rows[i], d, d.map(() => 1));
      }
      for (let i = 1; i < rows.length; i++) {
        const d = rows[i].map(u => { const down = want(u, true); return down != null ? u.x : want(u, false); });
        const w = rows[i].map(u => (want(u, true) != null ? 2 : 1));
        if (d.some(x => x != null)) place(rows[i], d, w);
      }
      // A unit spanning several ranks keeps its room in every one.
      for (let guard = 0; guard < 200; guard++) {
        let moved = false;
        const flat = rows.flat();
        for (let i = 0; i < flat.length && !moved; i++) {
          for (let j = 0; j < i && !moved; j++) {
            const u = flat[i], v = flat[j];
            if (u.lo > v.hi || v.lo > u.hi) continue;
            if (u.x < v.x + v.w + GAP && v.x < u.x + u.w + GAP) {
              const dx = v.x + v.w + GAP - u.x;
              const row = rows[rowIdx(u)];
              for (const w of row.slice(row.indexOf(u))) w.x += dx;
              moved = true;
            }
          }
        }
        if (!moved) break;
      }
      const minX = Math.min(...kids.map(u => u.x));
      for (const u of kids) u.x -= minX;
      c.contentW = Math.max(...kids.map(u => u.x + u.w));
      c.w = c.contentW + 2 * padOf(c);
    }
    const root = conts.get('');
    layoutContainer(root);
    if (root.children.length) {
      root.lo = Math.min(...root.children.map(u => u.lo));
      root.hi = Math.max(...root.children.map(u => u.hi));
    }

    // Absolute x.
    const left0 = MARGIN + (o.rankLabels ? RANK_W : 0);
    const absX = new Map();
    (function walk(c, cx) {
      for (const u of c.children) {
        absX.set(u.id, cx + u.x);
        if (conts.has(u.id) && u !== c) walk(u, cx + u.x + padOf(u));
      }
    })(root, left0);

    // ---- y: the ranks -------------------------------------------------------
    const leafUnits = [...units.values()];
    const usedRanks = [...new Set(leafUnits.map(u => u.lo))].sort((a, b) => a - b);
    const ri = new Map(usedRanks.map((r, i) => [r, i]));
    const nRows = usedRanks.length;
    const stackOf = u => (conts.get(u.container)?.stacked ? conts.get(u.container) : null);
    const rowH = usedRanks.map(r => Math.max(0, ...leafUnits.filter(u => u.lo === r).map(u => (stackOf(u) ? stackOf(u).stackH : u.h))));
    const contList = [...conts.values()].filter(c => c.id && live(c));
    const levelTop = c => (c.drawn ? 1 : 0) + Math.max(0, ...c.children.filter(x => conts.has(x.id) && x.lo === c.lo).map(levelTop));
    const headAt = usedRanks.map(r => HEAD * Math.max(0, ...contList.filter(c => c.lo === r).map(levelTop)));

    // ---- routing plan (x only) ---------------------------------------------
    const box = id => { const t = thing(id); return { x: absX.get(id), w: t.w, lo: ri.get(t.lo), hi: ri.get(t.hi), frame: conts.has(id) }; };
    const isAncestor = (g, id) => containerChain(id).includes(g);
    const plans = [];
    const downCount = new Map(), upCount = new Map();
    const orient = e => {
      const A = box(e.from), B = box(e.to);
      if (A.hi < B.lo) return { up: e.from, lo: e.to, A, B, kind: 'v' };
      if (B.hi < A.lo) return { up: e.to, lo: e.from, A: B, B: A, kind: 'v' };
      return { up: e.from, lo: e.to, A, B, kind: 's' };
    };
    for (const e of vEdges) {
      const p = orient(e);
      p.e = e;
      plans.push(p);
      if (p.kind === 'v') {
        downCount.set(p.up, (downCount.get(p.up) || 0) + 1);
        upCount.set(p.lo, (upCount.get(p.lo) || 0) + 1);
      }
    }
    const centre = b => b.x + b.w / 2;
    const obstaclesIn = (r0, r1, except) => {
      const out = [];
      for (const u of leafUnits) {
        const r = ri.get(u.lo);
        if (r < r0 || r > r1 || except.includes(u.id)) continue;
        out.push([absX.get(u.id), absX.get(u.id) + u.w]);
      }
      return out;
    };
    const buses = new Map(); // gap -> key -> {xs:[], plans:[]}
    const addBus = (gap, key, xs, p) => {
      if (!buses.has(gap)) buses.set(gap, new Map());
      const g = buses.get(gap);
      if (!g.has(key)) g.set(key, { key, xs: [], plans: [] });
      const b = g.get(key);
      b.xs.push(...xs);
      b.plans.push(p);
      return b;
    };
    for (const p of plans) {
      const { A, B } = p;
      if (p.kind === 'v') {
        const ax = centre(A);
        let bx = centre(B);
        if (B.frame && ax > B.x + PAD + 8 && ax < B.x + B.w - PAD - 8) bx = ax;
        p.ax = ax;
        p.bx = bx;
        const g1 = A.hi + 1, g2 = B.lo;
        p.g1 = g1;
        p.g2 = g2;
        const busKey = gap => ((downCount.get(p.up) || 0) > 1 ? 'S:' + p.up : (upCount.get(p.lo) || 0) > 1 && !B.frame ? 'T:' + p.lo : 'E:' + p.e.id) + '@' + gap;
        if (g1 === g2) {
          p.bus1 = addBus(g1, busKey(g1), [ax, bx], p);
        } else {
          // Through the ranks in between at a free x, nearest the target.
          const obs = obstaclesIn(g1, g2 - 1, [p.up, p.lo]);
          const free = x => obs.every(([l, r]) => x < l - 6 || x > r + 6);
          const cands = [bx, ax, ...obs.flatMap(([l, r]) => [l - GAP / 2, r + GAP / 2])];
          let best = null;
          for (const x of cands) if (free(x) && (best === null || Math.abs(x - bx) + 0.5 * Math.abs(x - ax) < Math.abs(best - bx) + 0.5 * Math.abs(best - ax))) best = x;
          p.tx = best ?? bx;
          p.bus1 = addBus(g1, busKey(g1), [ax, p.tx], p);
          p.bus2 = addBus(g2, 'T2:' + p.e.id + '@' + g2, [p.tx, bx], p);
        }
      } else {
        // The same rank: side by side when nothing is between them, else
        // underneath through the channel below.
        let L = p.A, R = p.B, lid = p.up, rid = p.lo;
        if (centre(L) > centre(R)) { [L, R] = [R, L]; [lid, rid] = [rid, lid]; }
        p.left = lid;
        p.right = rid;
        const r0 = Math.max(L.lo, R.lo), r1 = Math.min(L.hi, R.hi);
        const between = obstaclesIn(r0, r1, [lid, rid]).filter(([l, r]) => r > L.x + L.w && l < R.x);
        const anc = [...containerChain(rid)].filter(c => c && conts.get(c).drawn && !isAncestor(c, lid) && c !== lid);
        const rEdge = anc.length ? absX.get(anc[anc.length - 1]) : R.x;
        if (!between.length && R.x >= L.x + L.w) {
          p.side = true;
          p.trunk = (L.x + L.w + Math.min(rEdge, R.x)) / 2;
        } else {
          p.side = false;
          const gap = Math.max(L.hi, R.hi) + 1;
          p.ax = centre(L);
          p.bx = centre(R);
          p.bus1 = addBus(gap, 'U:' + p.e.id + '@' + gap, [p.ax, p.bx], p);
        }
      }
    }
    // Lanes: buses that overlap in a channel get their own.
    const lanes = new Map(); // gap -> count
    for (const [gap, g] of buses) {
      const list = [...g.values()].map(b => ({ b, l: Math.min(...b.xs), r: Math.max(...b.xs) })).filter(x => x.r - x.l > 0.5);
      list.sort((x, y) => x.l - y.l || x.r - y.r || cmp(x.b.key, y.b.key));
      const ends = [];
      for (const x of list) {
        let k = ends.findIndex(end => end + 10 < x.l);
        if (k < 0) { k = ends.length; ends.push(x.r); } else ends[k] = x.r;
        x.b.lane = k;
      }
      for (const b of g.values()) if (b.lane === undefined) b.lane = 0;
      lanes.set(gap, Math.max(1, ends.length));
    }
    const channelH = gap => Math.max(CHANNEL, (lanes.get(gap) || 1) * LANE + 28);

    // ---- y positions ---------------------------------------------------------
    const rowTop = [], rowBottom = [], chanTop = [], padAt = [];
    const bottomOf = new Map();
    const topOf = c => rowTop[ri.get(c.lo)] - levelTop(c) * HEAD;
    let y = MARGIN;
    for (let i = 0; i < nRows; i++) {
      chanTop[i] = y;
      if (i > 0) y += channelH(i);
      y += headAt[i];
      rowTop[i] = y;
      rowBottom[i] = y + rowH[i];
      // Frames that end here.
      let pad = 0;
      const ending = contList.filter(c => ri.get(c.hi) === i).sort((a, b) => depth(b.id) - depth(a.id));
      for (const c of ending) {
        let b = -Infinity;
        for (const u of c.children) {
          if (conts.has(u.id)) b = Math.max(b, bottomOf.get(u.id) ?? -Infinity);
          else b = Math.max(b, rowTop[ri.get(u.lo)] + (c.stacked ? u.dy : 0) + u.h);
        }
        b += padOf(c);
        bottomOf.set(c.id, b);
        pad = Math.max(pad, b - rowBottom[i]);
      }
      padAt[i] = pad;
      y = rowBottom[i] + pad;
    }
    chanTop[nRows] = y;
    const bottomGap = buses.has(nRows);
    const height = y + (bottomGap ? channelH(nRows) : 0) + MARGIN;
    const laneY = (gap, lane) => {
      const top = gap === 0 ? MARGIN : gap >= nRows ? chanTop[nRows] : rowBottom[gap - 1] + padAt[gap - 1];
      const n = lanes.get(gap) || 1;
      const h = channelH(gap);
      return Math.round(top + h / 2 + (lane - (n - 1) / 2) * LANE);
    };

    // ---- output: nodes, frames -----------------------------------------------
    const outNodes = [];
    const rect = new Map();
    for (const u of leafUnits) {
      const st = stackOf(u);
      const x = absX.get(u.id), yy = rowTop[ri.get(u.lo)] + (st ? u.dy : 0);
      rect.set(u.id, { x, y: yy, w: u.w, h: u.h });
      const d = u.data;
      outNodes.push({
        id: u.id, type: u.kind, kind: u.kind === 'box' ? 'group' : d.kind, label: d.label, sub: u.kind === 'box' ? (d.sub || summary(d)) : d.sub || '',
        state: u.kind === 'box' ? (d.problems ? 'degraded' : 'ok') : d.state || 'ok', why: d.why || '', rank: u.lo,
        x, y: yy, w: u.w, h: u.h, cx: x + u.w / 2, cy: yy + u.h / 2, problems: d.problems || 0, counts: d.counts || null,
        frames: containerChain(u.id).filter(c => c && conts.get(c).drawn), data: d,
      });
    }
    const outFrames = [];
    for (const c of contList) {
      if (!c.drawn) continue;
      const x = absX.get(c.id), top = topOf(c), bot = bottomOf.get(c.id);
      rect.set(c.id, { x, y: top, w: c.w, h: bot - top });
      const d = c.data;
      outFrames.push({ id: c.id, kind: d.kind, label: d.label, sub: d.sub || '', color: d.color || 0, x, y: top, w: c.w, h: bot - top, depth: depth(c.id), problems: d.problems || 0, counts: d.counts || null, frames: containerChain(c.id).filter(x => x && conts.get(x).drawn), data: d });
    }
    outFrames.sort((a, b) => a.depth - b.depth || cmp(a.id, b.id));

    // ---- output: edges ---------------------------------------------------------
    const maxMbps = Math.max(1, ...vEdges.map(e => e.data.mbps || 0));
    const outEdges = [];
    for (const p of plans) {
      const e = p.e;
      const A = rect.get(p.up), B = rect.get(p.lo);
      let pts;
      if (p.kind === 'v') {
        const y1 = A.y + A.h, y2 = B.y;
        if (p.bus2) {
          const l1 = laneY(p.g1, p.bus1.lane), l2 = laneY(p.g2, p.bus2.lane);
          pts = [[p.ax, y1], [p.ax, l1], [p.tx, l1], [p.tx, l2], [p.bx, l2], [p.bx, y2]];
        } else {
          const l1 = laneY(p.g1, p.bus1.lane);
          pts = [[p.ax, y1], [p.ax, l1], [p.bx, l1], [p.bx, y2]];
        }
      } else if (p.side) {
        const L = rect.get(p.left), R = rect.get(p.right);
        const ly = sideY(p.left, L), ry = sideY(p.right, R);
        pts = [[L.x + L.w, ly], [p.trunk, ly], [p.trunk, ry], [R.x, ry]];
      } else {
        const L = rect.get(p.left), R = rect.get(p.right);
        const gap = Math.max(ri.get(thing(p.left).hi), ri.get(thing(p.right).hi)) + 1;
        const ly = laneY(gap, p.bus1.lane);
        pts = [[p.ax, L.y + L.h], [p.ax, ly], [p.bx, ly], [p.bx, R.y + R.h]];
      }
      pts = simplify(pts.map(([x, yy]) => [Math.round(x * 2) / 2, Math.round(yy * 2) / 2]));
      const w = o.traffic && e.data.mbps ? 1.5 + 4 * Math.sqrt(e.data.mbps / maxMbps) : 1.5;
      outEdges.push({ id: e.id, ids: e.ids, from: e.from, to: e.to, up: p.up, low: p.lo, kind: e.kind, state: e.state, data: e.data, merged: e.merged, points: pts, width: Math.round(w * 10) / 10, labels: [] });
    }
    // Parallel edges between the same two ends: side by side.
    const par = new Map();
    for (const e of outEdges) {
      const k = [e.from, e.to].sort().join('|');
      if (!par.has(k)) par.set(k, []);
      par.get(k).push(e);
    }
    for (const list of par.values()) {
      if (list.length < 2) continue;
      list.sort((a, b) => cmp(a.id, b.id));
      list.forEach((e, i) => {
        const d = (i - (list.length - 1) / 2) * 7;
        e.points = e.points.map(([x, yy], j) => {
          const first = j === 0, last = j === e.points.length - 1;
          const vertPrev = j > 0 && e.points[j - 1][0] === x, vertNext = j < e.points.length - 1 && e.points[j + 1][0] === x;
          const nx = vertPrev || vertNext ? x + d : x;
          const ny = first || last ? yy : yy + d;
          return [nx, ny];
        });
      });
    }

    // ---- focus and the search path -------------------------------------------
    const focusId = o.focus && (units.has(o.focus) || conts.has(o.focus)) ? o.focus : o.focus ? endOf(o.focus) : '';
    const near = new Set();
    if (focusId) {
      near.add(focusId);
      for (const e of outEdges) {
        if (e.from === focusId || e.to === focusId) { near.add(e.from); near.add(e.to); e.focused = true; }
      }
    }
    const onPathIds = new Set([...pathNodes].map(endOf).filter(Boolean));
    for (const e of outEdges) e.onPath = e.ids.some(id => pathEdges.has(id));
    for (const n of outNodes) {
      n.onPath = onPathIds.has(n.id);
      n.focus = n.id === focusId;
      n.faded = !!focusId && !near.has(n.id) && !n.frames.includes(focusId);
    }
    for (const f of outFrames) f.faded = !!focusId && !near.has(f.id) && f.id !== focusId && !outNodes.some(n => near.has(n.id) && n.frames.includes(f.id));
    for (const e of outEdges) e.faded = !!focusId && !e.focused;

    // ---- labels: frame headers, ranks, ports ---------------------------------
    const labels = [];
    const textW = s => Math.ceil(String(s).length * CHAR_W) + 8;
    for (const f of outFrames) {
      const text = (f.label || '').toUpperCase() + (f.kind === 'ha' && f.sub ? ' · ' + f.sub : '');
      f.header = { text, x: f.x + 10, y: f.y + 8, w: Math.min(textW(text), f.w - 20), h: LABEL_H };
      labels.push({ kind: 'frame', owner: f.id, ...f.header });
    }
    const rows = usedRanks.map((r, i) => ({ rank: r, label: (graph.ranks || [])[r] || '', y: rowTop[i], h: rowH[i] }));
    if (o.rankLabels) for (const r of rows) labels.push({ kind: 'rank', owner: 'rank:' + r.rank, text: r.label.toUpperCase(), x: MARGIN, y: r.y + 4, w: Math.min(textW(r.label), RANK_W - 8), h: LABEL_H });
    const nodeBoxes = outNodes.map(n => ({ id: n.id, x: n.x, y: n.y, w: n.w, h: n.h }));
    const free = b => !nodeBoxes.some(n => hit(n, b)) && !labels.some(l => hit(l, b));
    const placeLabel = (e, text, x, yy, below) => {
      const w = textW(text);
      const tries = below
        ? [[x + 4, yy + 3], [x - 4 - w, yy + 3], [x + 4, yy + 3 + LABEL_H], [x - 4 - w, yy + 3 + LABEL_H]]
        : [[x + 4, yy - 3 - LABEL_H], [x - 4 - w, yy - 3 - LABEL_H], [x + 4, yy - 3 - 2 * LABEL_H], [x - 4 - w, yy - 3 - 2 * LABEL_H]];
      for (const [lx, ly] of tries) {
        const b = { x: lx, y: ly, w, h: LABEL_H };
        if (free(b)) {
          const l = { kind: 'edge', owner: e.id, text, ...b };
          labels.push(l);
          e.labels.push(l);
          return;
        }
      }
      e.hiddenLabels = (e.hiddenLabels || 0) + 1;
    };
    const sorted = [...outEdges].sort((a, b) => (b.onPath || b.focused ? 1 : 0) - (a.onPath || a.focused ? 1 : 0) || cmp(a.id, b.id));
    for (const e of sorted) {
      if (e.points.length < 2 || e.kind === 'sync') continue;
      const d = e.data;
      const show = o.ports || e.onPath || e.focused || graph.view === 'logical';
      const flip = e.from !== e.up; // the data's "from" is the lower end
      const upPort = flip ? d.to_port : d.from_port, lowPort = flip ? d.from_port : d.to_port;
      const p0 = e.points[0], pn = e.points[e.points.length - 1];
      const vertical = p0[0] === e.points[1][0];
      if (!vertical) continue; // side links: the node says it
      const down = ('down ' + o.fmtTime(d.since)).trim();
      let low = show ? lowPort || '' : '';
      // The searched client's port is on the link to its switch's group.
      if (path && path.port && e.onPath && e.ids.includes((path.edges || [])[0])) low = [path.port, path.vlan ? 'VLAN ' + path.vlan : ''].filter(Boolean).join(' · ');
      if (show && o.traffic && graph.view === 'logical' && d.mbps) low = [low, fmtMbps(d.mbps)].filter(Boolean).join(' · ');
      if (e.state === 'down') low = [low, down].filter(Boolean).join(' · ');
      else if (e.state === 'backup' && show) low = [low, 'backup'].filter(Boolean).join(' · ');
      if (show && upPort) placeLabel(e, upPort, p0[0], p0[1], true);
      if (low) placeLabel(e, low, pn[0], pn[1], false);
    }

    const width = Math.max(left0 + (root.w || 0) + MARGIN, ...outFrames.map(f => f.x + f.w + MARGIN), ...labels.map(l => l.x + l.w + MARGIN));
    return {
      view: graph.view, width: Math.ceil(width), height: Math.ceil(height), rows, nodes: outNodes, frames: outFrames, edges: outEdges, labels,
      shapes: outNodes.length + outFrames.length, collapsed: [...collapsed].filter(id => !hiddenBy(id)).sort(), focus: focusId, path: path && path.node ? path : null,
    };

    function sideY(id, r) {
      // A frame's side edge leaves at the height of its first rank's nodes.
      if (conts.has(id)) return Math.round(rowTop[ri.get(thing(id).lo)] + Math.min(rowH[ri.get(thing(id).lo)], SIZE.firewall[1]) / 2);
      return r.y + r.h / 2;
    }
  }

  function summary(g) {
    const c = g.counts || {};
    const parts = [];
    if (c.floors) parts.push(c.floors + (c.floors === 1 ? ' floor' : ' floors'));
    if (c.switches) parts.push(c.switches + (c.switches === 1 ? ' switch' : ' switches'));
    if (c.aps) parts.push(c.aps + (c.aps === 1 ? ' AP' : ' APs'));
    if (!c.aps && c.clients) parts.push(c.clients + (c.clients === 1 ? ' client' : ' clients'));
    if (c.devices) parts.push(c.devices + ' devices');
    return parts.join(' · ');
  }

  function simplify(pts) {
    const out = [];
    for (const p of pts) {
      const q = out[out.length - 1];
      if (q && q[0] === p[0] && q[1] === p[1]) continue;
      out.push(p);
      while (out.length >= 3) {
        const [a, b, c] = out.slice(-3);
        if ((a[0] === b[0] && b[0] === c[0]) || (a[1] === b[1] && b[1] === c[1])) out.splice(out.length - 2, 1);
        else break;
      }
    }
    return out;
  }

  // hit: two boxes overlap (touching is fine).
  function hit(a, b) {
    return a.x < b.x + b.w - 0.5 && b.x < a.x + a.w - 0.5 && a.y < b.y + b.h - 0.5 && b.y < a.y + a.h - 0.5;
  }
  const inside = (a, f) => a.x >= f.x - 0.5 && a.y >= f.y - 0.5 && a.x + a.w <= f.x + f.w + 0.5 && a.y + a.h <= f.y + f.h + 0.5;

  // segHits: an axis-parallel segment passes through a box's inside.
  function segHits([x1, y1], [x2, y2], b) {
    const e = 1;
    const l = b.x + e, r = b.x + b.w - e, t = b.y + e, btm = b.y + b.h - e;
    if (x1 === x2) return x1 > l && x1 < r && Math.max(y1, y2) > t && Math.min(y1, y2) < btm;
    if (y1 === y2) return y1 > t && y1 < btm && Math.max(x1, x2) > l && Math.min(x1, x2) < r;
    return true;
  }

  // check lists what is wrong with a laid-out picture (ADR T9): boxes that
  // overlap, frames that cut through what they do not hold, labels over
  // nodes or labels, edges through nodes or not orthogonal.
  function check(res) {
    const out = [];
    const N = res.nodes, F = res.frames;
    for (let i = 0; i < N.length; i++) for (let j = 0; j < i; j++) if (hit(N[i], N[j])) out.push(`nodes overlap: ${N[i].id} ${N[j].id}`);
    for (const f of F) {
      for (const n of N) {
        const member = n.frames.includes(f.id);
        if (member && !inside(n, f)) out.push(`node ${n.id} sticks out of its frame ${f.id}`);
        if (!member && hit(n, f)) out.push(`frame ${f.id} covers node ${n.id}`);
      }
      for (const g of F) {
        if (g === f || !hit(f, g)) continue;
        if (!(g.frames.includes(f.id) && inside(g, f)) && !(f.frames.includes(g.id) && inside(f, g))) out.push(`frames cross: ${f.id} ${g.id}`);
      }
    }
    const L = res.labels;
    for (let i = 0; i < L.length; i++) {
      for (const n of N) if (hit(L[i], n)) out.push(`label "${L[i].text}" over node ${n.id}`);
      for (let j = 0; j < i; j++) if (hit(L[i], L[j])) out.push(`labels overlap: "${L[i].text}" "${L[j].text}"`);
    }
    for (const e of res.edges) {
      for (let k = 1; k < e.points.length; k++) {
        const a = e.points[k - 1], b = e.points[k];
        if (a[0] !== b[0] && a[1] !== b[1]) out.push(`edge ${e.id} is not orthogonal`);
        for (const n of N) {
          if (n.id === e.from || n.id === e.to) continue;
          if (segHits(a, b, n)) out.push(`edge ${e.id} passes through ${n.id}`);
        }
      }
    }
    return out;
  }

  return { layout, check, natural, hit, segHits, SIZE, BUDGET, MAX_WIDE };
})();

if (typeof module !== 'undefined' && module.exports) module.exports = { TopoLayout };
