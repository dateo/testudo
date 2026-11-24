// The topology (docs/design/components/TopologyView): sites and their
// nodes, the zones the nodes' interfaces are in, and the tunnels, as one
// map. The firewall is a dark tile, zones carry their fixed chart colour,
// links are neutral at rest; this node's links carry their throughput as
// width and turn red and dashed when down or counting errors. A click
// selects and opens the object in the SideSheet beside the map. Live data
// comes from the live store and can be paused; "View as table" lists the
// same nodes and links. Cytoscape is loaded when the page is first shown.
(function () {
  'use strict';
  const pane = document.querySelector('.pane[data-pane="topology"]');
  if (!pane) return;
  let cy = null, last = {}, lastAt = 0, paused = false, model0 = null;
  const $ = s => pane.querySelector(s);
  const get = async path => {
    const r = await fetch(path, { credentials: 'same-origin' });
    return r.ok ? r.json() : null;
  };
  const load = () => new Promise((resolve, reject) => {
    if (window.cytoscape) return resolve();
    const meta = document.querySelector('meta[name="lazy-script"][data-lib="cytoscape"]');
    const s = document.createElement('script');
    s.src = meta.content;
    s.onload = resolve;
    s.onerror = reject;
    document.head.append(s);
  });
  const color = name => getComputedStyle(document.documentElement).getPropertyValue(name).trim();
  const rate = bps => (typeof TQ !== 'undefined' && TQ.bits ? TQ.bits(bps) : Math.round(bps) + ' bit/s');
  const mk = (tag, attrs = {}, ...kids) => { const n = document.createElement(tag); for (const [k, v] of Object.entries(attrs)) { if (v == null) continue; if (k === 'text') n.textContent = v; else n.setAttribute(k, v); } n.append(...kids.flat().filter(x => x != null)); return n; };

  const graphEl = $('#topo-graph'), siteSel = $('#topo-site'), tableEl = $('#topo-table'), legendEl = $('#topo-legend'), liveEl = $('#topo-live');

  // The view's state lives in the address: #/live/topology?site=…&view=table.
  const query = () => new URLSearchParams(location.hash.split('?')[1] || '');
  const setQuery = (k, v) => {
    if (!location.hash.startsWith('#/live/topology')) return;
    const q = query();
    if (v) q.set(k, v); else q.delete(k);
    history.replaceState(null, '', '#/live/topology' + (q.toString() ? '?' + q : ''));
  };

  async function model() {
    const [sites, nodes, zones, ifaces, wg, ipsec] = await Promise.all(['sites', 'cluster-nodes', 'zones', 'interfaces', 'wg-tunnels', 'ipsec-tunnels']
      .map(p => get('/api/v1/' + p)));
    return { sites: sites || [], nodes: nodes || [], zones: zones || [], ifaces: ifaces || [], wg: wg || [], ipsec: ipsec || [] };
  }

  function elements(m, site) {
    const els = [];
    const nodeOf = scope => (scope || '').startsWith('node:') ? scope.slice(5) : '';
    const nodes = m.nodes.filter(n => !site || n.site === site);
    const keep = new Set(nodes.map(n => n.id));
    for (const s of m.sites) if (!site || s.id === site) els.push({ data: { id: s.id, label: s.name, kind: 'site', okind: 'site', oid: s.id } });
    // Without cluster nodes in the model this node is the one.
    const local = nodes.length ? null : { id: 'this-node', name: 'This firewall' };
    if (local) els.push({ data: { id: local.id, label: local.name, kind: 'node' } });
    for (const n of nodes) els.push({ data: { id: n.id, label: n.name, kind: 'node', parent: n.site || undefined, okind: 'cluster_node', oid: n.id } });
    const zoneUsed = new Set();
    const link = (from, zone, data) => {
      if (!zone) return;
      zoneUsed.add(zone);
      els.push({ data: { source: from, target: zone, ...data } });
    };
    for (const i of m.ifaces) {
      const n = nodeOf(i.scope) || local?.id;
      if (!n || (!keep.has(n) && n !== local?.id) || !i.enabled) continue;
      link(n, i.zone, { id: 'if-' + i.id, device: i.device, label: i.device, kind: 'iface', okind: 'interface', oid: i.id });
    }
    for (const t of m.wg) {
      const n = nodeOf(t.scope) || local?.id;
      if (!n || (!keep.has(n) && n !== local?.id)) continue;
      link(n, t.zone, { id: 'wg-' + t.id, device: t.device, label: t.device + ' (WireGuard)', kind: 'tunnel', okind: 'wg_tunnel', oid: t.id });
    }
    for (const t of m.ipsec) {
      const n = nodeOf(t.scope) || local?.id;
      if (!n || (!keep.has(n) && n !== local?.id)) continue;
      link(n, t.zone, { id: 'ipsec-' + t.id, device: t.device, label: (t.device || t.name) + ' (IPsec)', kind: 'tunnel', okind: 'ipsec_tunnel', oid: t.id });
    }
    // Zones keep one chart colour each, in name order, as in every chart.
    const sorted = [...m.zones].sort((a, b) => a.name.localeCompare(b.name));
    for (const z of sorted) {
      if (!zoneUsed.has(z.id) && site) continue;
      els.push({ data: { id: z.id, label: z.name, kind: 'zone', okind: 'zone', oid: z.id, chart: '--chart-' + (sorted.indexOf(z) % 8 + 1) } });
    }
    return els;
  }

  function style() {
    const font = color('--font-sans') || 'sans-serif';
    return [
      { selector: 'node', style: { label: 'data(label)', color: color('--fg'), 'font-family': font, 'font-size': 12, 'text-valign': 'bottom', 'text-margin-y': 6,
        'background-color': color('--bg-surface'), 'border-width': 2, 'border-color': color('--border-strong'), width: 44, height: 44 } },
      { selector: 'node[kind="zone"]', style: { 'background-color': ele => color(ele.data('chart')) || color('--brand'), 'background-opacity': 0.14,
        'border-color': ele => color(ele.data('chart')) || color('--brand') } },
      { selector: 'node[kind="node"]', style: { shape: 'round-rectangle', width: 120, height: 44, 'background-color': color('--nav-bg'), 'border-color': color('--nav-bg'),
        color: color('--nav-fg-active'), 'text-valign': 'center', 'text-margin-y': 0, 'font-weight': 600 } },
      { selector: 'node[kind="site"]', style: { shape: 'round-rectangle', 'text-valign': 'top', 'text-margin-y': -6, 'background-opacity': 0.04,
        'border-style': 'dashed', 'border-color': color('--border'), padding: 18 } },
      { selector: 'edge', style: { width: 'data(w)', 'line-color': color('--border-strong'), 'curve-style': 'bezier', label: 'data(label)', 'font-family': font,
        'font-size': 10, color: color('--fg-muted'), 'text-rotation': 'autorotate', 'text-background-color': color('--bg-surface'), 'text-background-opacity': 1,
        'text-background-padding': 2 } },
      { selector: 'edge[kind="tunnel"]', style: { 'line-style': 'dashed', 'target-arrow-shape': 'triangle', 'target-arrow-color': color('--border-strong') } },
      { selector: 'edge.err, edge.down', style: { 'line-color': color('--danger'), 'line-style': 'dashed' } },
      { selector: ':selected', style: { 'border-width': 3, 'border-color': color('--brand'), 'line-color': color('--brand') } },
    ];
  }

  // The legend says what colours, widths and dashes mean.
  function legend(m) {
    const sorted = [...(m?.zones || [])].sort((a, b) => a.name.localeCompare(b.name));
    legendEl.replaceChildren(
      ...sorted.slice(0, 8).map((z, i) => mk('span', {}, mk('i', { class: 'topo-swatch', style: `background: var(--chart-${i % 8 + 1})` }), z.name)),
      mk('span', {}, mk('i', { class: 'topo-swatch topo-fw' }), 'Firewall'),
      mk('span', {}, mk('i', { class: 'topo-line topo-line-down' }), 'Down or errors'),
      mk('span', {}, mk('i', { class: 'topo-line topo-line-tunnel' }), 'Tunnel'));
  }

  // The same nodes and links as a table (accessibility, and for copying).
  function table() {
    if (!cy) return;
    const row = (...cells) => mk('tr', {}, cells.map(c => mk('td', {}, c)));
    const kindName = { zone: 'Zone', node: 'Node', site: 'Site', iface: 'Interface', tunnel: 'Tunnel' };
    tableEl.replaceChildren(mk('table', { class: 'rule-table' },
      mk('thead', {}, mk('tr', {}, ['Kind', 'Name', 'Between', 'Now'].map(t => mk('th', { text: t })))),
      mk('tbody', {},
        cy.nodes().map(n => row(kindName[n.data('kind')] || '', n.data('label'), '', '')),
        cy.edges().map(e => row(kindName[e.data('kind')] || 'Link', e.data('device') || e.data('label'), `${e.source().data('label')} › ${e.target().data('label')}`,
          e.data('down') ? 'Down' : e.data('errors') ? `${e.data('errors')} errors` : e.data('bps') != null ? rate(e.data('bps')) : '')))));
  }

  // live puts this node's interface rates and errors on the links; from
  // the live store's snapshot.
  function live(snap) {
    if (!cy || paused || !snap || !pane.classList.contains('active')) return;
    const now = Date.now();
    const dt = (now - lastAt) / 1000;
    for (const i of snap.ifaces || []) {
      const prev = last[i.name];
      const bps = prev && dt > 0 ? ((i.rx_bytes + i.tx_bytes) - (prev.rx_bytes + prev.tx_bytes)) * 8 / dt : 0;
      const errs = prev ? (i.rx_errors + i.tx_errors) - (prev.rx_errors + prev.tx_errors) : 0;
      cy.edges().filter(e => e.data('device') === i.name).forEach(e => {
        e.data('label', prev ? `${i.name} · ${rate(bps)}` : i.name);
        e.data('w', 2 + Math.min(8, Math.log10(1 + bps / 1e3)));
        e.data('bps', prev ? bps : null);
        e.toggleClass('err', errs > 0);
        e.toggleClass('down', !(i.up && i.running));
        e.data('errors', errs);
        e.data('down', !(i.up && i.running));
      });
      last[i.name] = i;
    }
    lastAt = now;
    liveEl.textContent = `Live · updated ${new Date().toLocaleTimeString([], { hour: '2-digit', minute: '2-digit', second: '2-digit' })}`;
    if (!tableEl.hidden) table();
  }

  async function draw() {
    try { await load(); } catch { graphEl.replaceChildren(window.Empty ? Empty.failed('The map library could not be loaded.', draw) : 'The map library could not be loaded.'); return; }
    model0 = await model();
    if (siteSel.options.length <= 1) for (const s of model0.sites) siteSel.append(new Option(s.name, s.id));
    const want = query().get('site') || '';
    if ([...siteSel.options].some(o => o.value === want)) siteSel.value = want;
    cy?.destroy();
    const els = elements(model0, siteSel.value);
    for (const e of els) if (e.data.source) e.data.w = 2;
    if (!els.some(e => e.data.kind === 'zone')) {
      graphEl.replaceChildren(window.Empty?.node ? Empty.node('topology.none') : 'No interfaces yet.');
      legendEl.replaceChildren();
      return;
    }
    cy = window.cytoscape({ container: graphEl, elements: els, style: style(), wheelSensitivity: 0.3,
      layout: { name: 'cose', animate: false, padding: 70, nodeRepulsion: 9000, idealEdgeLength: 110 } });
    cy.on('tap', 'node, edge', ev => {
      const d = ev.target.data();
      if (d.okind && window.openInspector) window.openInspector(d.okind, d.oid);
    });
    legend(model0);
    last = {};
    lastAt = 0;
    live(window.Testudo.liveState());
    if (query().get('view') === 'table') showTable(true);
  }
  function showTable(on) {
    tableEl.hidden = !on;
    graphEl.hidden = on;
    $('#topo-as-table').setAttribute('aria-pressed', String(on));
    $('#topo-as-map').setAttribute('aria-pressed', String(!on));
    setQuery('view', on ? 'table' : '');
    if (on) table();
  }

  siteSel.addEventListener('change', () => { setQuery('site', siteSel.value); draw(); });
  $('#topo-fit')?.addEventListener('click', () => cy?.fit(undefined, 30));
  $('#topo-in')?.addEventListener('click', () => cy?.zoom({ level: cy.zoom() * 1.25, renderedPosition: { x: graphEl.clientWidth / 2, y: graphEl.clientHeight / 2 } }));
  $('#topo-out')?.addEventListener('click', () => cy?.zoom({ level: cy.zoom() / 1.25, renderedPosition: { x: graphEl.clientWidth / 2, y: graphEl.clientHeight / 2 } }));
  $('#topo-as-table')?.addEventListener('click', () => showTable(true));
  $('#topo-as-map')?.addEventListener('click', () => showTable(false));
  $('#topo-pause')?.addEventListener('click', e => {
    paused = !paused;
    const b = e.currentTarget;
    b.setAttribute('aria-pressed', String(paused));
    b.querySelector('span').textContent = paused ? 'Resume' : 'Pause';
    b.querySelector('use')?.setAttribute('href', '/static/vendor/lucide/sprite.svg#' + (paused ? 'play' : 'pause'));
    if (paused) liveEl.textContent = `Paused · last ${liveEl.textContent.replace(/^.*updated /, '')}`;
  });
  // Drawn when the page is shown; live from the live store while it is.
  document.addEventListener('testudo:pane', e => { if (e.detail === 'topology') setTimeout(draw, 50); });
  window.Testudo.onLive(live);
  // The theme's colours follow a switch.
  new MutationObserver(() => cy?.style(style())).observe(document.documentElement, { attributes: true, attributeFilter: ['data-theme'] });
})();
