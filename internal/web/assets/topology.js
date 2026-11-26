// Inventory › Topology (docs/design/topology, ADR T1–T9): one map with the
// views Logical, Physical and Sites. The server builds the graph from the
// model and what this node observes (GET /api/v1/topology); topolayout.js
// lays it out in ranks; Cytoscape draws exactly that and nothing else (the
// preset positions, the computed routes as round segments, frames and
// labels as their own shapes). Everything the page shows is in the address:
//   #/live/topology?view=physical&focus=<node>&q=<search>&show=traffic,problems,ports&group=<opened,…>&table=1
// Selecting opens the inspector in the SideSheet beside the map; As table
// lists the same nodes and links. A console started with
// --topology-fixtures passes ?fixture= through (the screen checks).
(function () {
  'use strict';
  const pane = document.querySelector('.pane[data-pane="topology"]');
  if (!pane || typeof TopoLayout === 'undefined') return;
  const $ = s => pane.querySelector(s);
  const mk = (tag, attrs = {}, ...kids) => {
    const n = document.createElement(tag);
    for (const [k, v] of Object.entries(attrs)) {
      if (v == null || v === false) continue;
      if (k === 'text') n.textContent = v;
      else if (k === 'class') n.className = v;
      else if (k.startsWith('on')) n.addEventListener(k.slice(2), v);
      else n.setAttribute(k, v);
    }
    n.append(...kids.flat().filter(x => x != null && x !== false));
    return n;
  };
  const ic = name => {
    const s = document.createElementNS('http://www.w3.org/2000/svg', 'svg');
    s.setAttribute('class', 'i');
    s.setAttribute('aria-hidden', 'true');
    const u = document.createElementNS('http://www.w3.org/2000/svg', 'use');
    u.setAttribute('href', '/static/vendor/lucide/sprite.svg#' + name);
    s.append(u);
    return s;
  };
  const css = name => getComputedStyle(document.documentElement).getPropertyValue(name).trim();
  const graphEl = $('#topo-graph'), stage = $('#topo-stage'), tableEl = $('#topo-table'), mini = $('#topo-mini');
  const liveEl = $('#topo-live'), resultEl = $('#topo-result'), problemsEl = $('#topo-problems'), legendEl = $('#topo-legend'), announce = $('#topo-announce');

  // ---- the address ----------------------------------------------------------
  const HASH = '#/live/topology';
  const query = () => new URLSearchParams(location.hash.startsWith(HASH) ? location.hash.split('?')[1] || '' : '');
  const list = v => (v ? v.split(',').filter(Boolean) : []);
  function state() {
    const q = query();
    const view = ['logical', 'physical', 'sites'].includes(q.get('view')) ? q.get('view') : 'logical';
    const show = q.has('show') ? new Set(list(q.get('show'))) : new Set(['traffic', 'problems']);
    const range = ['1h', '24h', '7d'].includes(q.get('range')) ? q.get('range') : 'now';
    return { view, show, focus: q.get('focus') || '', q: q.get('q') || '', groups: list(q.get('group')), table: q.get('table') === '1', fixture: q.get('fixture') || '', site: q.get('site') || '', range };
  }
  // The viewport is kept in the address too (?z=&x=&y=), so the map comes
  // back where it was after the operator left it (ADR R2).
  function viewport() {
    const q = query();
    if (!q.has('z')) return null;
    return { zoom: +q.get('z'), pan: { x: +q.get('x') || 0, y: +q.get('y') || 0 } };
  }
  let vpTimer = 0;
  function saveViewport() {
    clearTimeout(vpTimer);
    vpTimer = setTimeout(() => {
      if (!cy || !pane.classList.contains('active')) return;
      const p = cy.pan();
      setState({ z: cy.zoom().toFixed(3), x: Math.round(p.x), y: Math.round(p.y) });
    }, 300);
  }
  function setState(patch, push) {
    if (!location.hash.startsWith(HASH)) return;
    const q = query();
    for (const [k, v] of Object.entries(patch)) {
      const s = Array.isArray(v) ? v.join(',') : v instanceof Set ? [...v].join(',') : v === true ? '1' : v || '';
      if (s || (k === 'show' && v instanceof Set)) q.set(k, s); else q.delete(k);
    }
    const h = HASH + (q.toString() ? '?' + q.toString().replace(/%2C/g, ',') : '');
    if (push) history.pushState(null, '', h); else history.replaceState(null, '', h);
  }

  // ---- data -------------------------------------------------------------------
  let graph = null, res = null, cy = null, paused = false, loading = 0, lastKey = '', order = [], tabAt = -1;
  // roleSubs: with Show › Access roles, a switch's or access point's
  // second line says its network access sessions by role.
  let roleSubs = new Map();
  async function accessRoles(st) {
    roleSubs = new Map();
    if (!st.show.has('roles') || !window.NACViews || !graph) return;
    for (const n of (graph.nodes || []).filter(x => ['switch', 'ap', 'device', 'router'].includes(x.kind))) {
      const na = await NACViews.forDevice({ id: n.id, address: n.detail?.address });
      if (!na.client) continue;
      const by = {};
      for (const s of na.sessions) by[s.decision.role || 'no role'] = (by[s.decision.role || 'no role'] || 0) + 1;
      roleSubs.set(n.id, na.sessions.length ? Object.entries(by).map(([r, c]) => `${r} ${c}`).join(' · ') : 'network access: no session');
    }
  }
  async function fetchGraph(st) {
    const p = new URLSearchParams({ view: st.view });
    if (st.q) p.set('q', st.q);
    if (st.fixture) p.set('fixture', st.fixture);
    if (st.site) p.set('site', st.site);
    if (st.range !== 'now') p.set('range', st.range);
    const r = await fetch('/api/v1/topology?' + p, { credentials: 'same-origin' });
    if (!r.ok) throw new Error((await r.text()).trim() || 'HTTP ' + r.status);
    return r.json();
  }
  const load = () => new Promise((resolve, reject) => {
    if (window.cytoscape) return resolve();
    const meta = document.querySelector('meta[name="lazy-script"][data-lib="cytoscape"]');
    const s = document.createElement('script');
    s.src = meta.content;
    s.onload = resolve;
    s.onerror = reject;
    document.head.append(s);
  });

  // ---- icons drawn into the canvas, in the theme's colour -----------------
  const glyphs = {};
  let glyphsLoaded = null;
  const loadGlyphs = () => glyphsLoaded ||= fetch('/static/vendor/lucide/sprite.svg').then(r => (r.ok ? r.text() : '')).then(t => {
    const doc = new DOMParser().parseFromString(t, 'image/svg+xml');
    for (const sym of doc.querySelectorAll('symbol')) glyphs[sym.id] = { box: sym.getAttribute('viewBox'), inner: sym.innerHTML };
  }).catch(() => {});
  const iconCache = new Map();
  const iconURL = (name, stroke) => {
    const k = name + stroke;
    if (!iconCache.has(k)) {
      const g = glyphs[name] || { box: '', inner: '' };
      iconCache.set(k, 'data:image/svg+xml;utf8,' + encodeURIComponent(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="${g.box}">${g.inner.replaceAll('currentColor', stroke)}</svg>`));
    }
    return iconCache.get(k);
  };
  const KIND_ICON = { wan: 'globe', firewall: 'shield', switch: 'network', router: 'router', device: 'server', segment: 'ethernet-port', host: 'server',
    site: 'building-2', tunnel: 'lock-keyhole', 'edge-group': 'wifi', group: 'chevron-right', more: 'ellipsis' };
  const iconOf = n => (n.kind === 'edge-group' && !(n.counts || {}).aps ? ((n.counts || {}).servers ? 'server' : 'monitor') : KIND_ICON[n.kind] || 'circle-help');

  // ---- drawing ------------------------------------------------------------------
  const fmtTime = iso => (iso ? new Date(iso).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' }) : '');
  // compute lays the graph out. The map opens readable (ADR R5): groups
  // the operator did not open are collapsed further until node names are
  // at least 10 px when the map is fitted (names are 12.5 px at zoom 1).
  // The budget is worked out once per graph, opened groups and width of
  // the page, so a focus or the inspector does not collapse anything.
  const MIN_FIT_ZOOM = 10 / 12.5;
  let fitMemo = { key: '', budget: 0, wide: 0 };
  function compute(st) {
    const base = { focus: st.focus, expanded: st.groups, ports: st.show.has('ports'), traffic: st.show.has('traffic'), fmtTime };
    const W = (pane.clientWidth || 1200) - 48, H = Math.max(320, graphEl.clientHeight || 600);
    const key = [lastKey, st.groups.join(','), Math.round(W / 50), Math.round(H / 50), graph.nodes.length].join('|');
    if (fitMemo.key === key) return TopoLayout.layout(graph, { ...base, budget: fitMemo.budget, maxWide: fitMemo.wide });
    let budget = TopoLayout.BUDGET, wide = TopoLayout.MAX_WIDE;
    let r = TopoLayout.layout(graph, { ...base, budget, maxWide: wide });
    const fits = x => Math.min(W / x.width, H / x.height) >= MIN_FIT_ZOOM;
    while (!graph.path?.node && !fits(r) && budget > 8) {
      const next = TopoLayout.layout(graph, { ...base, budget: Math.floor(budget * 0.7), maxWide: Math.max(3, Math.floor(wide * 0.75)) });
      budget = Math.floor(budget * 0.7);
      wide = Math.max(3, Math.floor(wide * 0.75));
      if (next.shapes >= r.shapes && next.width >= r.width) continue;
      r = next;
    }
    fitMemo = { key, budget, wide };
    return r;
  }

  // Cytoscape's segments are given relative to the line between the two
  // endpoints: a weight along it and a distance off it.
  function segments(pts) {
    const [x0, y0] = pts[0], [x1, y1] = pts[pts.length - 1];
    const dx = x1 - x0, dy = y1 - y0, l2 = dx * dx + dy * dy, l = Math.sqrt(l2) || 1;
    const w = [], d = [];
    for (const [x, y] of pts.slice(1, -1)) {
      w.push(l2 ? ((x - x0) * dx + (y - y0) * dy) / l2 : 0.5);
      d.push((dx * (y - y0) - dy * (x - x0)) / l);
    }
    return { w: w.map(v => +v.toFixed(5)).join(' '), d: d.map(v => +v.toFixed(2)).join(' ') };
  }

  function elements(st) {
    const els = [];
    const inkDark = css('--nav-fg-active') || '#fff', muted = css('--fg-muted');
    const problems = st.show.has('problems');
    const cls = (...c) => c.filter(Boolean).join(' ');
    for (const f of res.frames) {
      els.push({ group: 'nodes', data: { id: 'F:' + f.id, w: f.w, h: f.h, chart: f.kind === 'zone' ? '--chart-' + (((f.color || 1) - 1) % 8 + 1) : '' },
        position: { x: f.x + f.w / 2, y: f.y + f.h / 2 }, classes: cls('frame', 'f-' + f.kind, f.faded && 'faded'), selectable: false, grabbable: false });
    }
    for (const n of res.nodes) {
      const dark = n.kind === 'firewall';
      els.push({ group: 'nodes', data: { id: 'N:' + n.id, nid: n.id, w: n.w, h: n.h, icon: iconURL(iconOf(n), dark ? inkDark : muted) },
        position: { x: n.cx, y: n.cy }, grabbable: false,
        classes: cls('node', 'k-' + n.kind, problems && 's-' + n.state, !problems && n.state === 'partial' && 's-partial', n.faded && 'faded', n.onPath && 'path', n.focus && 'focus') });
      // The text sits left-aligned after the icon: its own shape, so the
      // box stays exactly the computed one.
      if (roleSubs.has(n.id)) n.sub = roleSubs.get(n.id);
      const two = !!n.sub;
      els.push({ group: 'nodes', data: { id: 'T:' + n.id, label: n.label, maxw: n.w - 44 }, position: { x: n.x + 34, y: n.cy - (two ? 8 : 0) },
        classes: cls('text', dark && 'on-dark', n.faded && 'faded'), selectable: false, grabbable: false });
      if (two) els.push({ group: 'nodes', data: { id: 'S:' + n.id, label: n.sub, maxw: n.w - 44 }, position: { x: n.x + 34, y: n.cy + 9 },
        classes: cls('text', 'sub', dark && 'on-dark', n.state === 'down' && problems && 'bad', n.faded && 'faded'), selectable: false, grabbable: false });
      if (n.problems && problems) {
        els.push({ group: 'nodes', data: { id: 'B:' + n.id, label: String(n.problems) }, position: { x: n.x + n.w - 18, y: n.y + 14 }, classes: 'badge', selectable: false, grabbable: false });
      }
    }
    const endId = id => (res.frames.some(f => f.id === id) ? 'F:' + id : 'N:' + id);
    for (const e of res.edges) {
      const src = endId(e.up), dst = endId(e.low);
      const pts = e.points;
      const a = cy0pos(src), b = cy0pos(dst);
      const seg = segments(pts);
      els.push({ group: 'edges', data: { id: 'E:' + e.id, eid: e.id, source: src, target: dst, width: e.width,
        se: `${(pts[0][0] - a.x).toFixed(1)}px ${(pts[0][1] - a.y).toFixed(1)}px`, te: `${(pts[pts.length - 1][0] - b.x).toFixed(1)}px ${(pts[pts.length - 1][1] - b.y).toFixed(1)}px`,
        sw: seg.w, sd: seg.d },
        classes: cls('link', pts.length > 2 ? 'bent' : 'straight', 'k-' + e.kind, (problems || e.state === 'down') && 's-' + e.state, e.faded && 'faded', e.onPath && 'path', e.focused && 'focused') });
    }
    for (const l of res.labels) {
      els.push({ group: 'nodes', data: { id: 'L:' + l.kind + ':' + l.owner + ':' + l.x + ':' + l.y, label: l.text }, position: { x: l.x, y: l.y + l.h / 2 },
        classes: cls('lbl', 'l-' + l.kind, isFaded(l) && 'faded'), selectable: false, grabbable: false });
    }
    return els;
    function cy0pos(id) {
      const f = res.frames.find(x => 'F:' + x.id === id);
      if (f) return { x: f.x + f.w / 2, y: f.y + f.h / 2 };
      const n = res.nodes.find(x => 'N:' + x.id === id);
      return { x: n.cx, y: n.cy };
    }
    function isFaded(l) {
      if (l.kind === 'frame') return res.frames.find(f => f.id === l.owner)?.faded;
      if (l.kind === 'edge') return res.edges.find(e => e.id === l.owner)?.faded;
      return false;
    }
  }

  function style() {
    const font = css('--font-sans') || 'sans-serif', mono = css('--font-mono') || 'monospace';
    const c = n => css(n);
    return [
      { selector: 'node', style: { 'border-width': 0, 'background-opacity': 0, label: '', events: 'no', 'z-index-compare': 'manual' } },
      { selector: '.frame', style: { shape: 'round-rectangle', width: 'data(w)', height: 'data(h)', 'background-opacity': 1, 'background-color': c('--bg-subtle'),
        'border-width': 1, 'border-color': c('--border-strong'), 'corner-radius': 10, events: 'yes', 'z-index': 1 } },
      { selector: '.f-zone', style: { 'background-color': ele => c(ele.data('chart')) || c('--brand'), 'background-opacity': 0.08, 'border-color': ele => c(ele.data('chart')) || c('--brand'), 'border-opacity': 0.55 } },
      { selector: '.f-ha, .f-building', style: { 'background-opacity': 0, 'border-style': 'dashed' } },
      { selector: '.f-floor', style: { 'background-color': c('--bg-surface'), 'border-color': c('--border') } },
      { selector: '.node', style: { shape: 'round-rectangle', width: 'data(w)', height: 'data(h)', 'background-opacity': 1, 'background-color': c('--bg-surface'),
        'border-width': 1, 'border-color': c('--border-strong'), 'corner-radius': 6, events: 'yes', 'z-index': 10,
        'background-image': 'data(icon)', 'background-width': 16, 'background-height': 16, 'background-position-x': 12, 'background-position-y': '50%', 'background-clip': 'none' } },
      { selector: '.k-firewall', style: { 'background-color': c('--nav-bg'), 'border-color': c('--border-strong') } },
      { selector: '.k-group, .k-more', style: { 'border-color': c('--border-strong'), 'background-color': c('--bg-surface') } },
      { selector: '.s-degraded', style: { 'border-color': c('--warning'), 'border-width': 2 } },
      { selector: '.s-down', style: { 'border-color': c('--danger'), 'border-width': 2 } },
      { selector: '.s-partial', style: { 'border-style': 'dashed', 'background-color': c('--bg-subtle') } },
      { selector: '.node.path, .node.focus', style: { 'border-color': c('--brand'), 'border-width': 2 } },
      { selector: '.text', style: { label: 'data(label)', 'text-halign': 'right', 'text-valign': 'center', 'font-family': font, 'font-size': 12.5, 'font-weight': 600,
        color: c('--fg'), width: 1, height: 1, 'z-index': 11, 'text-wrap': 'ellipsis', 'text-max-width': 'data(maxw)' } },
      { selector: '.text.sub', style: { 'font-family': mono, 'font-size': 10.5, 'font-weight': 400, color: c('--fg-muted') } },
      { selector: '.text.sub.bad', style: { color: c('--danger') } },
      { selector: '.text.on-dark', style: { color: c('--nav-fg-active') || '#fff' } },
      { selector: '.text.sub.on-dark', style: { color: c('--nav-fg') || '#ccd' } },
      { selector: '.badge', style: { shape: 'round-rectangle', width: 22, height: 16, 'background-opacity': 1, 'background-color': c('--danger'), label: 'data(label)', color: '#fff',
        'font-size': 10, 'font-weight': 600, 'text-valign': 'center', 'text-halign': 'center', 'font-family': font, 'z-index': 12 } },
      { selector: '.lbl', style: { label: 'data(label)', 'text-halign': 'right', 'text-valign': 'center', width: 1, height: 1, 'font-family': mono, 'font-size': 10.5,
        color: c('--fg-muted'), 'text-background-color': c('--bg-surface'), 'text-background-opacity': 0.92, 'text-background-padding': 2, 'z-index': 12 } },
      { selector: '.l-frame', style: { 'font-family': font, 'font-size': 11, 'font-weight': 600, 'text-background-opacity': 0, color: c('--fg-muted') } },
      { selector: '.l-rank', style: { 'font-family': font, 'font-size': 10.5, 'font-weight': 600, 'text-background-opacity': 0, color: c('--fg-subtle') } },
      { selector: 'edge', style: { width: 'data(width)', 'line-color': c('--border-strong'), 'z-index': 5, 'z-index-compare': 'manual', 'source-endpoint': 'data(se)', 'target-endpoint': 'data(te)' } },
      { selector: 'edge.straight', style: { 'curve-style': 'straight' } },
      { selector: 'edge.bent', style: { 'curve-style': 'round-segments', 'edge-distances': 'endpoints', 'segment-weights': 'data(sw)', 'segment-distances': 'data(sd)', 'segment-radius': 6 } },
      { selector: 'edge.k-sync', style: { 'line-style': 'dotted', width: 2 } },
      { selector: 'edge.k-tunnel', style: { 'line-style': 'solid' } },
      { selector: 'edge.s-degraded', style: { 'line-color': c('--warning') } },
      { selector: 'edge.s-down', style: { 'line-color': c('--danger'), 'line-style': 'dashed', 'line-dash-pattern': [6, 4], width: 2 } },
      { selector: 'edge.s-blocked', style: { 'line-style': 'dotted' } },
      { selector: 'edge.s-backup', style: { 'line-color': c('--brand'), width: 2.5 } },
      { selector: 'edge.path, edge.focused', style: { 'line-color': c('--brand'), 'z-index': 8 } },
      { selector: 'edge.path.s-down, edge.focused.s-down', style: { 'line-color': c('--danger') } },
      { selector: '.faded', style: { opacity: 0.33 } },
    ];
  }

  // ---- the minimap: the layout's shapes, the view over them ----------------
  function drawMini() {
    if (!res || !cy) return;
    // Always shown, bottom left (draft): the map and the view over it.
    const ext = cy.extent();
    mini.hidden = false;
    const ctx = mini.getContext('2d');
    const W = mini.width, H = mini.height;
    const s = Math.min((W - 8) / res.width, (H - 8) / res.height);
    const ox = (W - res.width * s) / 2, oy = (H - res.height * s) / 2;
    ctx.clearRect(0, 0, W, H);
    ctx.fillStyle = css('--bg-surface');
    ctx.fillRect(0, 0, W, H);
    ctx.strokeStyle = css('--border-strong');
    for (const f of res.frames) ctx.strokeRect(ox + f.x * s, oy + f.y * s, f.w * s, f.h * s);
    for (const n of res.nodes) {
      ctx.fillStyle = n.kind === 'firewall' ? css('--nav-bg') : n.onPath || n.focus ? css('--brand') : n.state === 'down' ? css('--danger') : n.state === 'degraded' ? css('--warning') : css('--border-strong');
      ctx.fillRect(ox + n.x * s, oy + n.y * s, Math.max(2, n.w * s), Math.max(2, n.h * s));
    }
    ctx.strokeStyle = css('--brand');
    ctx.lineWidth = 1.5;
    ctx.strokeRect(ox + ext.x1 * s, oy + ext.y1 * s, (ext.x2 - ext.x1) * s, (ext.y2 - ext.y1) * s);
    mini.dataset.scale = String(s);
    mini.dataset.ox = String(ox);
    mini.dataset.oy = String(oy);
  }
  function miniJump(ev) {
    if (!cy) return;
    const r = mini.getBoundingClientRect();
    const s = Number(mini.dataset.scale) || 1;
    const x = ((ev.clientX - r.left) * (mini.width / r.width) - Number(mini.dataset.ox)) / s;
    const y = ((ev.clientY - r.top) * (mini.height / r.height) - Number(mini.dataset.oy)) / s;
    cy.center({ boundingBox: () => ({ x1: x, x2: x, y1: y, y2: y, w: 0, h: 0 }) });
    cy.pan({ x: cy.width() / 2 - x * cy.zoom(), y: cy.height() / 2 - y * cy.zoom() });
  }

  // ---- render -------------------------------------------------------------------
  function skeleton(view) {
    const rows = view === 'physical' ? [1, 1, 4, 4] : view === 'sites' ? [3] : [2, 1, 5];
    graphEl.replaceChildren(mk('div', { class: 'topo-skeleton', 'aria-busy': 'true', 'aria-label': 'Loading the map' },
      rows.map(n => mk('div', { class: 'topo-skel-row' }, Array.from({ length: n }, () => mk('span', { class: 'topo-skel-box' }))))));
  }

  async function show(opts = {}) {
    const st = state();
    for (const b of pane.querySelectorAll('[data-view]')) b.setAttribute('aria-pressed', String(b.dataset.view === st.view));
    for (const b of pane.querySelectorAll('[data-show]')) b.setAttribute('aria-pressed', String(st.show.has(b.dataset.show)));
    $('#topo-as-table').setAttribute('aria-pressed', String(st.table));
    const qIn = $('#topo-q');
    if (document.activeElement !== qIn) qIn.value = st.q;
    for (const b of pane.querySelectorAll('#topo-range [data-range]')) b.setAttribute('aria-pressed', String(b.dataset.range === st.range));
    const siteSel = $('#topo-site');
    if (siteSel.value !== st.site) siteSel.value = st.site;
    // The site is part of what the map is; the range only changes the
    // links' figures (a fetch, no new layout).
    const key = [st.view, st.q, st.fixture, st.site].join('|');
    if (graph && key === lastKey && !graph.fixture && st.range !== (graph.range || 'now') && graph.observed !== false) opts = { ...opts, reload: true };
    if (!graph || key !== lastKey || opts.reload) {
      const my = ++loading;
      if (key !== lastKey || !graph) {
        cy?.destroy(); cy = null; skeleton(st.view);
        if (lastKey && key !== lastKey) { setState({ z: '', x: '', y: '' }); opts = { ...opts, fit: true }; }
      }
      try {
        await Promise.all([load(), loadGlyphs()]);
        const g = await fetchGraph(st);
        if (my !== loading) return;
        graph = g;
        lastKey = key;
      } catch (err) {
        if (my !== loading) return;
        cy?.destroy();
        cy = null;
        graphEl.replaceChildren(window.Empty ? Empty.failed('The map could not be read: ' + err.message, () => show({ reload: true })) : String(err.message));
        return;
      }
    }
    await accessRoles(st);
    paint(st, opts);
  }

  function paint(st, opts = {}) {
    res = compute(st);
    status(st);
    problemsLine();
    searchLine(st);
    legend(st);
    tableEl.hidden = !st.table;
    stage.hidden = st.table;
    if (st.table) table(st);
    if (!graph.nodes.length) {
      cy?.destroy();
      cy = null;
      graphEl.replaceChildren(window.Empty?.node ? Empty.node(st.view === 'physical' ? 'infra.none' : 'topology.none') : 'Nothing to show yet.');
      // Discovery set up but nothing polled yet says so.
      if (st.view === 'physical') fetch('/api/v1/infra-discoveries', { credentials: 'same-origin' }).then(r => (r.ok ? r.json() : [])).then(ds => {
        if ((ds || []).some(d => d.enabled) && !cy && window.Empty?.node) graphEl.replaceChildren(Empty.node('infra.notyet'));
      }).catch(() => {});
      mini.hidden = true;
      return;
    }
    const els = elements(st);
    const fresh = !cy;
    if (fresh) {
      graphEl.replaceChildren();
      cy = window.cytoscape({ container: graphEl, elements: els, style: style(), layout: { name: 'preset' }, minZoom: 0.15, maxZoom: 2.5,
        boxSelectionEnabled: false, autoungrabify: true, autounselectify: true });
      cy.on('tap', ev => { if (ev.target === cy) select(''); });
      cy.on('tap', 'node.node', ev => activate(ev.target.data('nid')));
      cy.on('tap', 'node.frame', ev => select(ev.target.id().slice(2)));
      cy.on('viewport', () => { drawMini(); saveViewport(); });
    } else {
      // An update, a focus or an opened group patches the drawing: the
      // elements that stay keep their identity and only their data,
      // position and classes change; nothing is removed and added again
      // for the same shape (ADR R3).
      patchElements(els);
    }
    const vp = viewport();
    if (opts.fitTo) fitTo(opts.fitTo);
    else if (opts.fit || (fresh && !vp)) fitView();
    else if (fresh && vp) { cy.zoom(vp.zoom); cy.pan(vp.pan); }
    drawMini();
    order = [...res.nodes].sort((a, b) => a.rank - b.rank || a.x - b.x).map(n => n.id);
    // What is drawn, for the screen checks (scripts/ui-topology.mjs).
    pane.topo = { res, cy, layout: TopoLayout, patch: patchStats, budget: fitMemo.budget };
    graphEl.setAttribute('aria-label', `${viewName(st.view)} topology: ${res.nodes.length} shapes${res.collapsed.length ? ', ' + res.collapsed.length + ' groups collapsed' : ''}. Tab walks the nodes in rank order, Enter selects or opens a group, Escape leaves focus.`);
  }
  // patchElements makes the drawing match els: removes what went, adds
  // what came, and sets data, position and classes of what stayed.
  let patchStats = { added: 0, removed: 0, changed: 0 };
  function patchElements(els) {
    const want = new Map(els.map(e => [e.data.id, e]));
    const stats = { added: 0, removed: 0, changed: 0 };
    cy.batch(() => {
      cy.elements().forEach(ele => { if (!want.has(ele.id())) { ele.remove(); stats.removed++; } });
      const add = [];
      for (const [id, e] of want) {
        const ele = cy.getElementById(id);
        if (!ele.length || (e.group === 'edges' && (ele.data('source') !== e.data.source || ele.data('target') !== e.data.target))) {
          if (ele.length) { ele.remove(); stats.removed++; }
          add.push(e);
          continue;
        }
        let changed = false;
        for (const [k, v] of Object.entries(e.data)) {
          if (k === 'id' || k === 'source' || k === 'target') continue;
          if (JSON.stringify(ele.data(k)) !== JSON.stringify(v)) { ele.data(k, v); changed = true; }
        }
        if (e.position) {
          const p = ele.position();
          if (p.x !== e.position.x || p.y !== e.position.y) { ele.position(e.position); changed = true; }
        }
        const cls = (e.classes || '').split(' ').filter(Boolean).sort().join(' ');
        if (ele.classes().slice().sort().join(' ') !== cls) { ele.classes(e.classes || ''); changed = true; }
        if (changed) stats.changed++;
      }
      if (add.length) { cy.add(add); stats.added += add.length; }
    });
    patchStats = stats;
  }
  // fitTo shows an opened group whole (ADR R5: the view follows).
  function fitTo(id) {
    const ele = cy.getElementById('F:' + id);
    const kids = res.nodes.filter(n => n.group === id || (n.group || '').startsWith(id)).map(n => cy.getElementById('N:' + n.id));
    const target = ele.length ? ele : kids.reduce((a, b) => a.union(b), cy.collection());
    if (!target.length) return fitView();
    cy.fit(target, 40);
    if (cy.zoom() > 1) { cy.zoom(1); cy.center(target); }
  }
  // teardown stops Cytoscape when nobody looks: its render loop would run
  // on every page until the tab closes (ADR R2). The graph and the
  // viewport stay; the map comes back from them.
  function teardown() {
    if (!cy) return;
    clearTimeout(vpTimer);
    cy.destroy();
    cy = null;
    graphEl.replaceChildren();
  }
  const viewName = v => ({ logical: 'Logical', physical: 'Physical', sites: 'Sites' })[v];

  // fitView fits the map, or centres the search's find.
  function fitView() {
    if (!cy) return;
    cy.fit(undefined, 24);
    if (cy.zoom() > 1) { cy.zoom(1); cy.center(); }
    // A search's find: the whole path in view, at a readable size.
    const onPath = cy.nodes('.node.path');
    if (graph.path?.node && onPath.length && cy.zoom() < 0.7) {
      cy.fit(onPath, 60);
      if (cy.zoom() > 1) { cy.zoom(1); cy.center(onPath); }
    }
  }

  // ---- selection: focus, groups, the inspector -----------------------------
  function activate(id) {
    const n = res.nodes.find(x => x.id === id);
    if (!n) return;
    const st = state();
    if (n.type === 'box') return setState({ group: [...st.groups.filter(g => g !== id), id], focus: '' }, true), show({ fitTo: id });
    if (n.type === 'more') return setState({ group: [...st.groups, id] }, true), show({ fitTo: id.slice(5) });
    select(id);
  }
  function select(id) {
    const st = state();
    if (st.focus === id) { if (id) inspect(id); return; }
    setState({ focus: id });
    paint(state());
    if (id) inspect(id); else if ((typeof Sheet !== 'undefined' && Sheet.isOpen())) Sheet.closeNow();
    const n = res.nodes.find(x => x.id === id) || res.frames.find(x => x.id === id);
    announce.textContent = id && n ? `Focused on ${n.label}.` : 'Showing everything.';
  }

  function inspect(id) {
    const n = graph.nodes.find(x => x.id === id), g = (graph.groups || []).find(x => x.id === id);
    const it = n || g;
    if (!it || typeof Sheet === 'undefined') return;
    const st = state();
    const kindName = { wan: 'WAN uplink', firewall: 'Firewall', switch: 'Switch', router: 'Router', device: 'Device', segment: 'Segment', host: 'Host', site: 'Site',
      tunnel: 'Tunnel', 'edge-group': 'Behind a switch', ha: 'HA pair', zone: 'Zone', building: 'Building', floor: 'Floor', sites: 'Sites' }[it.kind] || 'Node';
    const sh = Sheet.open({ label: it.label, kind: kindName, icon: KIND_ICON[it.kind] || 'circle-help', onClose: () => {
      stage.style.marginRight = '';
      if (state().focus === id) { setState({ focus: '' }); paint(state()); }
    } });
    // The inspector sits beside the map: the map narrows to its left
    // (draft) and the selection moves into what stays in view.
    requestAnimationFrame(() => {
      const aside = document.querySelector('aside.sheet');
      if (!aside) return;
      // The sheet slides in from the right edge: its final left is the
      // window's width less its own width, not where it is now.
      const right0 = stage.getBoundingClientRect().right + (parseFloat(stage.style.marginRight) || 0);
      const over = right0 - (window.innerWidth - (parseFloat(aside.style.width) || aside.offsetWidth));
      stage.style.marginRight = over > 0 ? Math.round(over + 8) + 'px' : '';
      requestAnimationFrame(() => {
        const ele = cy?.getElementById((n ? 'N:' : 'F:') + id);
        if (!ele || !ele.length) return;
        cy.resize();
        const p = ele.renderedPosition(), w = cy.width();
        if (p.x < 40 || p.x > w - 40) cy.panBy({ x: w / 2 - p.x, y: 0 });
      });
    });
    const stateWord = { ok: '', degraded: 'Degraded', down: 'Down', partial: 'No SNMP', blocked: 'Blocked' }[it.state || 'ok'];
    sh.head.append(mk('div', { class: 'topo-insp-title' }, mk('h2', { text: it.label }), stateWord ? mk('span', { class: 'badge ' + (it.state === 'down' ? 'bad' : 'warn'), text: stateWord }) : null));
    const facts = [it.sub, (it.detail || {}).address].filter(Boolean).join(' · ');
    if (facts) sh.head.append(mk('p', { class: 'subtle mono', text: facts }));
    const acts = mk('div', { class: 'sheet-actions' });
    const o = it.object;
    if (o && o.kind === 'infra_device') {
      acts.append(mk('a', { class: 'btn btn-primary btn-sm', href: '#/live/netdev-device?id=' + encodeURIComponent(o.id), text: 'Open device' }),
        mk('a', { class: 'btn btn-sm', href: '#/live/netdev-device?id=' + encodeURIComponent(o.id) + '&tab=ports', text: 'Ports' }));
      if (window.InfraSheet) acts.append(mk('button', { type: 'button', class: 'btn btn-sm', text: 'SNMP details', onclick: () => InfraSheet.device(o.id) }));
    } else if (o && window.openInspector) {
      acts.append(mk('button', { type: 'button', class: 'btn btn-primary btn-sm', text: 'Open ' + kindName.toLowerCase(), onclick: () => window.openInspector(o.kind, o.id) }));
    }
    if (g && g.collapsible) {
      const shut = res.collapsed.includes(g.id);
      acts.append(mk('button', { type: 'button', class: 'btn btn-sm', text: shut ? 'Expand' : 'Collapse', onclick: () => {
        const rest = st.groups.filter(x => x !== g.id);
        setState({ group: shut ? [...rest, g.id] : rest }, true);
        show();
      } }));
    }
    if (acts.childNodes.length) sh.head.append(acts);
    const kv = (k, v) => (v ? mk('tr', {}, mk('th', { text: k }), mk('td', { text: String(v) })) : null);
    const rows = [];
    if (it.why) rows.push(kv('State', it.why));
    for (const [k, v] of Object.entries(it.detail || {})) if (k !== 'address') rows.push(kv(k[0].toUpperCase() + k.slice(1), v));
    if (it.counts) for (const [k, v] of Object.entries(it.counts)) if (v) rows.push(kv(k[0].toUpperCase() + k.slice(1), v));
    if (rows.some(Boolean)) sh.body.append(mk('table', { class: 'cfg-table kv' }, mk('tbody', {}, rows)));
    // The links, uplinks first.
    const rank = x => (graph.nodes.find(y => y.id === x) || (graph.groups || []).find(y => y.id === x) || {}).rank ?? 99;
    const links = graph.edges.filter(e => e.from === id || e.to === id).sort((a, b) => rank(a.from === id ? a.to : a.from) - rank(b.from === id ? b.to : b.from));
    if (links.length) {
      const name = x => (graph.nodes.find(y => y.id === x) || (graph.groups || []).find(y => y.id === x) || { label: x }).label;
      sh.body.append(mk('h3', { text: 'Links' }), mk('ul', { class: 'topo-links' }, links.map(e => {
        const mine = e.from === id ? e.from_port : e.to_port, theirs = e.from === id ? e.to_port : e.from_port, other = e.from === id ? e.to : e.from;
        const word = { down: 'Down', backup: 'Backup', blocked: 'Blocked', degraded: 'Degraded' }[e.state] || '';
        return mk('li', {}, mk('span', { class: 'mono', text: mine || '' }), mine ? ' to ' : '', mk('strong', { text: name(other) }), theirs ? mk('span', { class: 'mono', text: ' · ' + theirs }) : null,
          word ? mk('span', { class: 'badge ' + (e.state === 'down' ? 'bad' : e.state === 'backup' ? 'info' : 'warn'), text: word }) : null,
          e.since || e.why || e.speed_mbps || e.mbps ? mk('div', { class: 'subtle', text: [e.since && 'since ' + fmtTime(e.since), e.why, e.speed_mbps && e.speed_mbps + ' Mbit/s', e.mbps && 'carries ' + Math.round(e.mbps) + ' Mbit/s'].filter(Boolean).join(' · ') }) : null);
      })));
    }
  }

  // ---- the lines around the map -----------------------------------------------
  function status(st) {
    const t = graph.updated_at ? fmtTime(graph.updated_at) : '';
    const fixture = graph.fixture ? ` · fixture ${graph.fixture}` : '';
    const over = { '1h': 'the last hour', '24h': 'the last 24 h', '7d': 'the last 7 days' }[graph.range];
    const what = graph.observed === false && !graph.fixture ? ' · this node knows this site from the model only: no traffic or link state'
      : over ? ` · traffic: average over ${over}` : '';
    liveEl.textContent = (paused ? `Paused · last ${t}` : graph.stale ? `Stale · updated ${t}` : t ? `Updated ${t}` : '') + what + fixture;
    liveEl.classList.toggle('warn', !!graph.stale);
  }
  function problemsLine() {
    const ps = graph.problems || [];
    problemsEl.hidden = !ps.length || !state().show.has('problems');
    problemsEl.replaceChildren(...ps.slice(0, 4).map(p => mk('button', { type: 'button', class: 'topo-problem ' + (p.severity === 'error' ? 'bad' : 'warn'), onclick: () => p.node && select(p.node) },
      ic(p.icon || 'triangle-alert'), mk('span', { text: p.text }))), ...(ps.length > 4 ? [mk('span', { class: 'subtle', text: `and ${ps.length - 4} more` })] : []));
  }
  function searchLine(st) {
    const p = graph.path;
    resultEl.hidden = !st.q;
    if (!st.q) return;
    if (!p || !p.node) {
      resultEl.replaceChildren(ic('search'), mk('span', { text: `Nothing on the map has “${st.q}”: no device, address or MAC the switches report.` }), clearBtn());
      return;
    }
    const where = (graph.groups || []).filter(g => (graph.nodes.find(n => n.id === (p.device ? 'd:' + p.device : p.node)) || {}).group?.startsWith(g.id) && g.kind === 'building').map(g => g.label)[0];
    const at = p.device ? mk('strong', { class: 'mono', text: `${p.device}${p.port ? ' · ' + p.port : ''}` }) : mk('strong', { text: (graph.nodes.find(n => n.id === p.node) || {}).label || p.node });
    const kids = [ic('search'), mk('span', { text: `Found ${p.name || p.ip || p.mac || st.q} on ` }), at, mk('span', { text: (where ? ` in ${where}` : '') + '. The path is highlighted' + (res.collapsed.length ? '; the other groups stay grouped.' : '.') })];
    const spacer = mk('span', { class: 'spacer' });
    const open = p.device && p.port ? mk('a', { class: 'btn btn-sm btn-ghost', href: `#/live/netdev-port?id=${encodeURIComponent(p.device)}&port=${encodeURIComponent(p.port)}`, text: 'Open port' }) : null;
    resultEl.replaceChildren(...kids, spacer, open, clearBtn());
  }
  const clearBtn = () => mk('button', { type: 'button', class: 'btn btn-sm btn-ghost btn-icon', 'aria-label': 'Clear the search', title: 'Clear the search',
    onclick: () => { setState({ q: '', group: [] }, true); show({ fit: true }); } }, ic('x'));
  function legend(st) {
    const items = [];
    if (st.show.has('traffic') && st.view === 'logical') items.push(['topo-l-width', 'Throughput (width)']);
    items.push(['topo-l-degraded', 'Degraded'], ['topo-l-down', 'Down']);
    if (st.view === 'logical' || st.view === 'sites') items.push(['topo-l-sync', 'HA sync']);
    if (st.view === 'physical') items.push(['topo-l-backup', 'Backup link'], ['topo-l-partial', 'No SNMP']);
    legendEl.replaceChildren(...items.map(([c, t]) => mk('span', {}, mk('i', { class: 'topo-l ' + c }), t)));
  }

  // ---- As table: the same nodes and links ----------------------------------------
  function table(st) {
    const p = graph.path && graph.path.node ? graph.path : null;
    const onPath = id => !p || p.nodes.includes(id);
    const rankName = r => (graph.ranks || [])[r] || '';
    const groupName = id => ((graph.groups || []).find(g => g.id === id) || {}).label || '';
    const word = s => ({ ok: 'OK', degraded: 'Degraded', down: 'Down', partial: 'No SNMP', blocked: 'Blocked', backup: 'Backup' })[s] || s || '';
    const nodes = graph.nodes.filter(n => onPath(n.id));
    const edges = graph.edges.filter(e => !p || p.edges.includes(e.id));
    const name = x => (graph.nodes.find(y => y.id === x) || (graph.groups || []).find(y => y.id === x) || { label: x }).label;
    const th = t => mk('th', { scope: 'col', text: t });
    tableEl.replaceChildren(
      mk('h3', { text: p ? `On the path of “${st.q}”` : `${viewName(st.view)}: ${nodes.length} nodes, ${edges.length} links` }),
      mk('table', { class: 'rule-table topo-tbl' }, mk('thead', {}, mk('tr', {}, ['Rank', 'Name', 'Kind', 'Group', 'State', 'Why'].map(th))),
        mk('tbody', {}, nodes.map(n => mk('tr', { class: n.state && n.state !== 'ok' ? 'row-' + n.state : null },
          mk('td', { text: rankName(n.rank) }), mk('td', {}, mk('button', { type: 'button', class: 'linkish', text: n.label, onclick: () => inspect(n.id) })), mk('td', { text: n.kind }),
          mk('td', { text: groupName(n.group) }), mk('td', { text: word(n.state) }), mk('td', { text: [n.sub, n.why].filter(Boolean).join(' · ') }))))),
      mk('table', { class: 'rule-table topo-tbl' }, mk('thead', {}, mk('tr', {}, ['From', 'Port', 'To', 'Port', 'State', 'Speed / now'].map(th))),
        mk('tbody', {}, edges.map(e => mk('tr', {}, mk('td', { text: name(e.from) }), mk('td', { class: 'mono', text: e.from_port || '' }), mk('td', { text: name(e.to) }),
          mk('td', { class: 'mono', text: e.to_port || '' }), mk('td', { text: [word(e.state), e.since && 'since ' + fmtTime(e.since), e.why].filter(Boolean).join(' · ') }),
          mk('td', { text: [e.speed_mbps && e.speed_mbps + ' Mbit/s', e.mbps && Math.round(e.mbps) + ' Mbit/s now'].filter(Boolean).join(' · ') }))))));
  }

  // ---- the toolbar ------------------------------------------------------------------
  for (const b of pane.querySelectorAll('[data-view]')) b.addEventListener('click', () => { setState({ view: b.dataset.view, focus: '', group: [] }, true); show(); });
  for (const b of pane.querySelectorAll('[data-show]')) b.addEventListener('click', () => {
    const s = state().show;
    if (s.has(b.dataset.show)) s.delete(b.dataset.show); else s.add(b.dataset.show);
    setState({ show: s });
    show();
  });
  $('#topo-search').addEventListener('submit', e => {
    e.preventDefault();
    setState({ q: $('#topo-q').value.trim(), focus: '', group: [] }, true);
    show({ fit: true });
  });
  for (const b of pane.querySelectorAll('#topo-range [data-range]')) b.addEventListener('click', () => { setState({ range: b.dataset.range === 'now' ? '' : b.dataset.range }); show(); });
  $('#topo-site').addEventListener('change', e => { setState({ site: e.target.value, focus: '', group: [] }, true); show({ fit: true }); });
  // Sites: the picker shows when the model has more than one.
  fetch('/api/v1/sites', { credentials: 'same-origin' }).then(r => (r.ok ? r.json() : [])).then(sites => {
    if (!Array.isArray(sites) || sites.length < 2) return;
    const sel = $('#topo-site');
    sel.replaceChildren(mk('option', { value: '', text: 'This site' }), ...sites.map(s => mk('option', { value: s.id, text: s.name })));
    sel.value = state().site;
    sel.hidden = false;
  }).catch(() => {});
  $('#topo-as-table').addEventListener('click', () => { setState({ table: !state().table }); show(); });
  $('#topo-fit').addEventListener('click', () => fitView());
  const zoomBy = f => cy?.zoom({ level: cy.zoom() * f, renderedPosition: { x: cy.width() / 2, y: cy.height() / 2 } });
  $('#topo-in').addEventListener('click', () => zoomBy(1.25));
  $('#topo-out').addEventListener('click', () => zoomBy(0.8));
  mini.addEventListener('click', miniJump);
  $('#topo-pause').addEventListener('click', e => {
    paused = !paused;
    const b = e.currentTarget;
    b.setAttribute('aria-pressed', String(paused));
    b.querySelector('span').textContent = paused ? 'Resume' : 'Pause';
    b.querySelector('use')?.setAttribute('href', '/static/vendor/lucide/sprite.svg#' + (paused ? 'play' : 'pause'));
    if (graph) status(state());
    if (!paused) show({ reload: true });
  });

  // Keyboard: Tab walks the nodes in rank order, Enter selects or opens a
  // group, Escape leaves focus.
  graphEl.addEventListener('keydown', e => {
    if (!res || !order.length) return;
    if (e.key === 'Tab') {
      const next = tabAt + (e.shiftKey ? -1 : 1);
      if (next < 0 || next >= order.length) { tabAt = -1; return; } // leave the map
      e.preventDefault();
      tabAt = next;
      const n = res.nodes.find(x => x.id === order[tabAt]);
      cy.$('.kbd').removeClass('kbd');
      const ele = cy.getElementById('N:' + n.id);
      ele.addClass('kbd');
      cy.style().selector('.kbd').style({ 'border-color': css('--focus') || css('--brand'), 'border-width': 3 }).update();
      if (!cy.extent().x1 || n.cx < cy.extent().x1 || n.cx > cy.extent().x2 || n.cy < cy.extent().y1 || n.cy > cy.extent().y2) cy.center(ele);
      announce.textContent = `${n.label}${n.sub ? ', ' + n.sub : ''}${n.state && n.state !== 'ok' ? ', ' + n.state : ''}. ${tabAt + 1} of ${order.length}.`;
    } else if (e.key === 'Enter' && tabAt >= 0) {
      e.preventDefault();
      activate(order[tabAt]);
    } else if (e.key === 'Escape' && state().focus) {
      e.preventDefault();
      select('');
    }
  });
  graphEl.addEventListener('blur', () => { tabAt = -1; cy?.$('.kbd').removeClass('kbd'); });
  document.addEventListener('keydown', e => {
    if (e.key === 'Escape' && pane.classList.contains('active') && state().focus && !(typeof Sheet !== 'undefined' && Sheet.isOpen()) && !e.defaultPrevented) select('');
  });

  // ---- when it shows, and while it does ---------------------------------------
  document.addEventListener('testudo:pane', e => { if (e.detail === 'topology') setTimeout(() => show({ fit: !viewport() }), 30); else teardown(); });
  // Leaving the map, by whatever way, stops Cytoscape; a hidden tab too.
  new MutationObserver(() => { if (!pane.classList.contains('active')) teardown(); }).observe(pane, { attributes: true, attributeFilter: ['class'] });
  document.addEventListener('visibilitychange', () => {
    if (document.hidden) teardown();
    else if (pane.classList.contains('active') && graph) paint(state());
  });
  window.addEventListener('hashchange', () => { if (location.hash.startsWith(HASH) && pane.classList.contains('active')) show(); });
  // Live updates come at most twice a second (ADR R3).
  let liveTimer = 0, liveAt = 0;
  function liveUpdate() {
    if (paused || window.Testudo?.paused || !pane.classList.contains('active') || !graph || document.hidden) return;
    const wait = Math.max(0, 500 - (Date.now() - liveAt));
    clearTimeout(liveTimer);
    liveTimer = setTimeout(() => { liveAt = Date.now(); show({ reload: true }); }, wait);
  }
  document.addEventListener('testudo:infra-changed', liveUpdate);
  // Live: the graph again every 30 s; positions never move for the same data.
  setInterval(() => { if (!graph?.fixture) liveUpdate(); }, 30000);
  window.Testudo?.onResume?.(() => liveUpdate());
  // The theme's colours follow a switch.
  new MutationObserver(() => { if (cy && res) { iconCache.clear(); paint(state()); cy.style(style()); } })
    .observe(document.documentElement, { attributes: true, attributeFilter: ['data-theme'] });
  // The docked inspector narrows the map: Cytoscape measures again.
  new ResizeObserver(() => { if (cy) { cy.resize(); drawMini(); } }).observe(graphEl);
})();
