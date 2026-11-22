// The topology: sites and their nodes, the zones the nodes' interfaces
// are in, and the tunnels, as one graph. Live: the interfaces of this node
// carry their throughput and turn red when they count errors. A click opens
// the object behind a node or a link. Cytoscape is loaded when the page is
// first shown.
(function () {
  'use strict';
  const pane = document.querySelector('.pane[data-pane="topology"]');
  if (!pane) return;
  let cy = null, timer = null, last = {}, lastAt = 0;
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
  const rate = bps => bps >= 1e9 ? (bps / 1e9).toFixed(1) + ' Gb/s' : bps >= 1e6 ? (bps / 1e6).toFixed(1) + ' Mb/s'
    : bps >= 1e3 ? (bps / 1e3).toFixed(0) + ' kb/s' : Math.round(bps) + ' b/s';

  const graphEl = pane.querySelector('#topo-graph');
  const siteSel = pane.querySelector('#topo-site');
  const info = pane.querySelector('#topo-info');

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
    for (const s of m.sites) if (!site || s.id === site) els.push({ data: { id: s.id, label: s.name, kind: 'site', href: '#/sites/' + s.id } });
    // Without cluster nodes in the model this node is the one.
    const local = nodes.length ? null : { id: 'this-node', name: 'this node' };
    if (local) els.push({ data: { id: local.id, label: local.name, kind: 'node' } });
    for (const n of nodes) els.push({ data: { id: n.id, label: n.name, kind: 'node', parent: n.site || undefined, href: '#/cluster-nodes/' + n.id } });
    const zoneUsed = new Set();
    const link = (from, zone, data) => {
      if (!zone) return;
      zoneUsed.add(zone);
      els.push({ data: { source: from, target: zone, ...data } });
    };
    for (const i of m.ifaces) {
      const n = nodeOf(i.scope) || local?.id;
      if (!n || (!keep.has(n) && n !== local?.id) || !i.enabled) continue;
      link(n, i.zone, { id: 'if-' + i.id, device: i.device, label: i.device, kind: 'iface', href: '#/interfaces/' + i.id });
    }
    for (const t of m.wg) {
      const n = nodeOf(t.scope) || local?.id;
      if (!n || (!keep.has(n) && n !== local?.id)) continue;
      link(n, t.zone, { id: 'wg-' + t.id, device: t.device, label: t.device + ' (WireGuard)', kind: 'tunnel', href: '#/wg-tunnels/' + t.id });
    }
    for (const t of m.ipsec) {
      const n = nodeOf(t.scope) || local?.id;
      if (!n || (!keep.has(n) && n !== local?.id)) continue;
      link(n, t.zone, { id: 'ipsec-' + t.id, device: t.device, label: (t.device || t.name) + ' (IPsec)', kind: 'tunnel', href: '#/ipsec-tunnels/' + t.id });
    }
    for (const z of m.zones) {
      if (!zoneUsed.has(z.id) && site) continue;
      els.push({ data: { id: z.id, label: z.name, kind: 'zone', href: '#/zones/' + z.id } });
    }
    return els;
  }

  function style() {
    return [
      { selector: 'node', style: { label: 'data(label)', color: color('--fg'), 'font-size': 12, 'text-valign': 'bottom', 'text-margin-y': 6,
        'background-color': color('--bg-elevated'), 'border-width': 2, 'border-color': color('--border-strong'), width: 34, height: 34 } },
      { selector: 'node[kind="zone"]', style: { shape: 'round-rectangle', width: 46, height: 30, 'border-color': color('--brand'), 'background-color': color('--brand'), 'background-opacity': 0.16 } },
      { selector: 'node[kind="node"]', style: { shape: 'hexagon', 'border-color': color('--accent-blue') } },
      { selector: 'node[kind="site"]', style: { shape: 'round-rectangle', 'text-valign': 'top', 'text-margin-y': -6, 'background-opacity': 0.04,
        'border-style': 'dashed', 'border-color': color('--border'), padding: 18 } },
      { selector: 'edge', style: { width: 'data(w)', 'line-color': color('--border-strong'), 'curve-style': 'bezier', label: 'data(label)',
        'font-size': 10, color: color('--fg-dim'), 'text-rotation': 'autorotate', 'text-background-color': color('--bg'), 'text-background-opacity': 1,
        'text-background-padding': 2 } },
      { selector: 'edge[kind="tunnel"]', style: { 'line-style': 'dashed', 'line-color': color('--accent-blue') } },
      { selector: 'edge.err', style: { 'line-color': color('--accent-red') } },
      { selector: ':selected', style: { 'border-width': 4, 'line-color': color('--brand'), 'border-color': color('--brand') } },
    ];
  }

  // live puts this node's interface rates and errors on the links.
  async function live() {
    if (!cy || !pane.classList.contains('active')) return;
    const snap = await get('/api/snapshot');
    const now = Date.now();
    const dt = (now - lastAt) / 1000;
    for (const i of snap?.ifaces || []) {
      const prev = last[i.name];
      const bps = prev && dt > 0 ? ((i.rx_bytes + i.tx_bytes) - (prev.rx_bytes + prev.tx_bytes)) * 8 / dt : 0;
      const errs = prev ? (i.rx_errors + i.tx_errors) - (prev.rx_errors + prev.tx_errors) : 0;
      cy.edges().filter(e => e.data('device') === i.name).forEach(e => {
        e.data('label', prev ? `${i.name} · ${rate(bps)}` : i.name);
        e.data('w', 2 + Math.min(8, Math.log10(1 + bps / 1e3)));
        e.toggleClass('err', errs > 0);
        e.data('errors', errs);
        e.data('up', i.up && i.running);
      });
      last[i.name] = i;
    }
    lastAt = now;
  }

  async function draw() {
    try { await load(); } catch { graphEl.textContent = 'The graph library could not be loaded.'; return; }
    const m = await model();
    if (siteSel.options.length <= 1) for (const s of m.sites) siteSel.append(new Option(s.name, s.id));
    cy?.destroy();
    const els = elements(m, siteSel.value);
    for (const e of els) if (e.data.source) e.data.w = 2;
    cy = window.cytoscape({ container: graphEl, elements: els, style: style(), wheelSensitivity: 0.3,
      layout: { name: 'cose', animate: false, padding: 30, nodeRepulsion: 9000, idealEdgeLength: 110 } });
    cy.on('tap', 'node, edge', ev => {
      const d = ev.target.data();
      info.replaceChildren();
      const h = document.createElement('h3');
      h.textContent = `${d.label}`;
      const p = document.createElement('p');
      p.className = 'dim';
      p.textContent = { zone: 'Zone', node: 'Node', site: 'Site', iface: 'Interface', tunnel: 'Tunnel' }[d.kind] || '';
      info.append(h, p);
      if (d.errors) {
        const e = document.createElement('p');
        e.className = 'err';
        e.textContent = `⚠ ${d.errors} errors since the last look`;
        info.append(e);
      }
      const links = document.createElement('p');
      if (d.href) {
        const a = document.createElement('a');
        a.href = d.href;
        a.textContent = 'Open';
        links.append(a);
      }
      if (d.kind === 'zone') {
        const r = document.createElement('a');
        r.href = '#/filter-rules';
        r.textContent = 'Rules';
        links.append(' · ', r);
      }
      if (d.kind === 'iface' || d.kind === 'zone') {
        const f = document.createElement('button');
        f.type = 'button';
        f.textContent = 'Flows';
        f.addEventListener('click', () => document.querySelector('.tab[data-tab="flows"]')?.click());
        links.append(' · ', f);
      }
      info.append(links);
    });
    last = {};
    lastAt = 0;
    await live();
  }

  siteSel.addEventListener('change', draw);
  pane.querySelector('#topo-fit')?.addEventListener('click', () => cy?.fit(undefined, 30));
  // Drawn when the page is shown; live while it is.
  document.querySelector('.tab[data-tab="topology"]')?.addEventListener('click', () => {
    setTimeout(draw, 50);
    clearInterval(timer);
    timer = setInterval(live, 5000);
  });
  // The theme's colours follow a switch.
  new MutationObserver(() => cy?.style(style())).observe(document.documentElement, { attributes: true, attributeFilter: ['data-theme'] });
})();
