// Devices → Infrastructure (ADR 0018): what the switches and firewalls
// report over SNMP. The map (devices with an icon for what they are, the
// links LLDP and CDP report with both ports, hosts on their switch ports
// on request), the devices, and what changed between polls. A device or a
// host opens as a sheet; there it can be classified (model kind
// device_class), which the map then shows.
//
// The map stays where it is: it is redrawn only when its content changed
// (after a poll ends, or a classification), in place, and nodes keep their
// places. Dragged nodes are remembered in this browser; Arrange lays the
// map out afresh.
(function () {
  'use strict';
  const pane = document.querySelector('.pane[data-pane="infrastructure"]');
  if (!pane) return;
  const mk = (tag, cls, text) => { const n = document.createElement(tag); if (cls) n.className = cls; if (text != null) n.textContent = text; return n; };
  const get = async u => { const r = await fetch(u, { credentials: 'same-origin' }); const b = await r.json().catch(() => ({})); return { ok: r.ok, status: r.status, data: b }; };
  const load = () => new Promise((resolve, reject) => {
    if (window.cytoscape) return resolve();
    const meta = document.querySelector('meta[name="lazy-script"][data-lib="cytoscape"]');
    const s = document.createElement('script');
    s.src = meta.content;
    s.onload = resolve;
    s.onerror = reject;
    document.head.append(s);
  });
  const color = (name, fallback) => getComputedStyle(document.documentElement).getPropertyValue(name).trim() || fallback;
  const vlans = l => (l || []).join(', ');

  // ---- what a device is, and its icon (24×24 line drawings)
  const CLASSES = {
    router: ['Router', '<circle cx="12" cy="12" r="8"/><path d="M12 5v5M12 14v5M5 12h5M14 12h5M10 7l2-2 2 2M10 17l2 2 2-2M7 10l-2 2 2 2M17 10l2 2-2 2"/>'],
    switch: ['Switch', '<rect x="2.5" y="7" width="19" height="10" rx="2"/><path d="M6 10.5h9M13 8.5l2 2-2 2M18 13.5H9M11 11.5l-2 2 2 2"/>'],
    firewall: ['Firewall', '<rect x="3" y="4" width="18" height="16" rx="1"/><path d="M3 9.3h18M3 14.7h18M9 4v5.3M15 9.3v5.4M9 14.7V20"/>'],
    'access-point': ['Access point', '<path d="M5 9.5a10 10 0 0 1 14 0M8 12.5a5.5 5.5 0 0 1 8 0"/><circle cx="12" cy="15.5" r="1.3"/><path d="M12 17v3M8 20.5h8"/>'],
    'wireless-controller': ['Wireless controller', '<rect x="3" y="13" width="18" height="7" rx="1"/><path d="M7 16.5h.01M6.5 8.5a8 8 0 0 1 11 0M9.2 11a4 4 0 0 1 5.6 0"/>'],
    'load-balancer': ['Load balancer', '<circle cx="5" cy="12" r="2"/><path d="M7 12h4l6-6M11 12h6M11 12l6 6"/><circle cx="19" cy="6" r="1.6"/><circle cx="19" cy="12" r="1.6"/><circle cx="19" cy="18" r="1.6"/>'],
    server: ['Server', '<rect x="4" y="3.5" width="16" height="7" rx="1"/><rect x="4" y="13.5" width="16" height="7" rx="1"/><path d="M8 7h.01M8 17h.01M12 7h4M12 17h4"/>'],
    workstation: ['Workstation', '<rect x="3" y="4" width="18" height="12" rx="1"/><path d="M8 20h8M12 16v4"/>'],
    printer: ['Printer', '<path d="M7 9V3.5h10V9"/><rect x="3" y="9" width="18" height="8" rx="1"/><path d="M7 14h10v6.5H7z"/>'],
    phone: ['Phone', '<path d="M6 3.5h3.5l1.8 4.6-2.3 1.4a11 11 0 0 0 5.5 5.5l1.4-2.3 4.6 1.8V18a2.5 2.5 0 0 1-2.5 2.5A15 15 0 0 1 3.5 6 2.5 2.5 0 0 1 6 3.5z"/>'],
    camera: ['Camera', '<rect x="3" y="7" width="13" height="10" rx="1.5"/><path d="M16 10.5l5-3v9l-5-3"/>'],
    iot: ['IoT device', '<rect x="7" y="7" width="10" height="10" rx="1"/><path d="M10 3.5V7M14 3.5V7M10 17v3.5M14 17v3.5M3.5 10H7M3.5 14H7M17 10h3.5M17 14h3.5"/>'],
    'console-server': ['Console server', '<rect x="3" y="5" width="18" height="14" rx="1"/><path d="M7 10l3 2-3 2M12 15h5"/>'],
    storage: ['Storage', '<ellipse cx="12" cy="6" rx="8" ry="2.8"/><path d="M4 6v12c0 1.6 3.6 2.8 8 2.8s8-1.2 8-2.8V6M4 12c0 1.6 3.6 2.8 8 2.8s8-1.2 8-2.8"/>'],
    hypervisor: ['Hypervisor', '<path d="M12 3.5l8.5 4.5-8.5 4.5L3.5 8zM3.5 12.5l8.5 4.5 8.5-4.5M3.5 16.5l8.5 4.5 8.5-4.5"/>'],
    host: ['Host', '<rect x="5" y="5" width="14" height="10" rx="1"/><path d="M3 19h18"/>'],
    other: ['Other', '<circle cx="12" cy="12" r="8.5"/><path d="M9.6 9.4a2.5 2.5 0 1 1 3.3 2.3c-.6.3-.9.8-.9 1.5M12 16.5h.01"/>'],
  };
  const svg = (cls, stroke, size = 24) => `<svg xmlns="http://www.w3.org/2000/svg" width="${size}" height="${size}" viewBox="0 0 24 24" fill="none" stroke="${stroke}" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round">${(CLASSES[cls] || CLASSES.other)[1]}</svg>`;
  const iconURL = (cls, stroke) => 'data:image/svg+xml;utf8,' + encodeURIComponent(svg(cls, stroke));
  const className = c => (CLASSES[c] || CLASSES.other)[0];

  // ---- remembered places (this browser only)
  const POS = 'infra.positions';
  const places = () => { try { return JSON.parse(localStorage.getItem(POS) || '{}'); } catch { return {}; } };
  const remember = () => {
    if (!cy) return;
    const p = places();
    cy.nodes().forEach(n => { p[n.id()] = n.position(); });
    try { localStorage.setItem(POS, JSON.stringify(p)); } catch { /* private window: places are not kept */ }
  };

  let built = false, cy = null, devTable = null, chTable = null, map = null, showHosts = false, sig = '';
  let status, graph, legend, devs, changes, poll;

  function build() {
    built = true;
    const card = mk('section', 'card');
    const head = mk('div', 'card-head');
    head.append(mk('h2', '', 'Infrastructure'), mk('span', 'muted', 'what the switches and firewalls report over SNMP'));
    const hosts = mk('label', 'infra-toggle');
    const box = mk('input');
    box.type = 'checkbox';
    box.onchange = () => { showHosts = box.checked; draw(); };
    hosts.append(box, ' Hosts on their ports');
    const fit = mk('button', '', 'Fit');
    fit.type = 'button';
    fit.onclick = () => cy?.fit(undefined, 30);
    const arrange = mk('button', '', 'Arrange');
    arrange.type = 'button';
    arrange.title = 'Lay the map out afresh (forgets where nodes were dragged)';
    arrange.onclick = () => {
      try { localStorage.removeItem(POS); } catch { /* nothing kept */ }
      if (cy) layout(cy.nodes(), true);
    };
    poll = mk('button', 'primary', 'Poll now');
    poll.type = 'button';
    poll.onclick = () => Feedback.busy(poll, async () => {
      const r = await fetch('/api/v1/infra-poll', { method: 'POST', credentials: 'same-origin' });
      const b = await r.json().catch(() => ({}));
      if (!r.ok) return Feedback.error('The poll did not start: ' + (b.message || 'HTTP ' + r.status));
      Feedback.ok('Polling; it shows under Activity while it runs, and the map follows when it ends.');
    });
    const tools = mk('div', 'infra-tools');
    tools.append(hosts, fit, arrange, poll);
    head.append(tools);
    status = mk('p', 'dim');
    graph = mk('div', 'infra-graph');
    graph.setAttribute('role', 'img');
    graph.setAttribute('aria-label', 'Infrastructure map');
    legend = mk('div', 'infra-legend');
    card.append(head, status, graph, legend);
    devs = mk('section', 'card');
    const dh = mk('div', 'card-head');
    dh.append(mk('h2', '', 'Devices'), mk('span', 'muted', 'the newest poll of each'));
    devs.append(dh);
    changes = mk('section', 'card');
    const ch = mk('div', 'card-head');
    ch.append(mk('h2', '', 'Changes'), mk('span', 'muted', 'between polls, the last 7 days'));
    changes.append(ch);
    pane.append(card, devs, changes);
  }

  async function refresh() {
    const r = await get('/api/v1/infra');
    if (!r.ok) {
      status.replaceChildren(Empty.failed('The map could not be read: ' + (r.data.message || 'HTTP ' + r.status), refresh));
      return;
    }
    const m = r.data.map || {};
    map = { devices: m.devices || [], links: m.links || [], hosts: m.hosts || [] };
    const polled = map.devices.filter(d => d.polled);
    const newest = polled.map(d => d.polled_at).sort().pop();
    if (!polled.length) {
      const cfg = await get('/api/v1/infra-discoveries');
      graph.hidden = true;
      legend.replaceChildren();
      status.replaceChildren(Empty.node(cfg.ok && (cfg.data || []).some(d => d.enabled) ? 'infra.notyet' : 'infra.none'));
    } else {
      status.textContent = `${polled.length} ${polled.length === 1 ? 'device' : 'devices'} polled, ${map.devices.length - polled.length} only named by neighbours · ${map.links.length} ${map.links.length === 1 ? 'link' : 'links'} · ${map.hosts.length} hosts · polled ${TQ.ago(newest)}${r.data.running ? ' · a poll runs' : ''}`;
      graph.hidden = false;
      await draw();
    }
    devices();
    await recent();
  }

  // The elements the map should have now.
  function elements() {
    const fg = color('--fg', '#222');
    const els = [];
    for (const d of map.devices) {
      els.push({ group: 'nodes', data: { id: 'd:' + d.id, label: d.name || d.id, polled: d.polled ? 1 : 0, cls: d.class || 'other', dev: d.id,
        icon: iconURL(d.class || 'other', fg), set: d.class_set ? 1 : 0 } });
    }
    for (const l of map.links) {
      els.push({ group: 'edges', data: { id: 'l:' + [l.a, l.a_port, l.b, l.b_port].join('|'), source: 'd:' + l.a, target: 'd:' + l.b,
        label: `${l.a_port || '?'} – ${l.b_port || '?'}`, both: l.both ? 1 : 0 } });
    }
    if (showHosts) {
      for (const h of map.hosts) {
        els.push({ group: 'nodes', data: { id: 'h:' + h.mac, label: h.name || h.ip || h.mac, host: 1, mac: h.mac, cls: h.class || 'host',
          icon: iconURL(h.class || 'host', fg), set: h.class_set ? 1 : 0 } });
        els.push({ group: 'edges', data: { id: 'hl:' + h.mac, source: 'd:' + h.device, target: 'h:' + h.mac,
          label: h.port + (h.vlan ? ' · ' + h.vlan : ''), hostlink: 1 } });
      }
    }
    return els;
  }

  // Lays out nodes; with all, every node afresh, else only the given ones
  // around the others, which keep their places.
  function layout(nodes, all) {
    const fixed = all ? cy.collection() : cy.nodes().difference(nodes);
    fixed.lock();
    const l = cy.layout({ name: 'cose', animate: false, randomize: all, padding: 30, nodeRepulsion: 9000, idealEdgeLength: 120, fit: all });
    l.one('layoutstop', () => {
      fixed.unlock();
      remember();
    });
    l.run();
  }

  async function draw() {
    if (!map || graph.hidden) return;
    const els = elements();
    const next = JSON.stringify(els.map(e => [e.data.id, e.data.label, e.data.cls, e.data.polled, e.data.set]));
    if (cy && next === sig) return; // nothing changed: the map stays as it is
    sig = next;
    try { await load(); } catch { graph.replaceChildren(Empty.failed('The map library could not be loaded.')); return; }
    const fg = color('--fg', '#222'), dim = color('--dim', '#888'), bg = color('--bg', '#fff'), accent = color('--accent', '#2a6');
    if (!cy) {
      cy = window.cytoscape({ container: graph, elements: [], wheelSensitivity: 0.2, minZoom: 0.15, maxZoom: 2,
        style: [
          { selector: 'node', style: { label: 'data(label)', color: fg, 'font-size': 11, 'text-valign': 'bottom', 'text-margin-y': 5,
            'background-color': bg, 'background-image': 'data(icon)', 'background-fit': 'none', 'background-clip': 'none',
            'background-width': '70%', 'background-height': '70%', 'border-width': 1.5, 'border-color': accent,
            width: 34, height: 34, shape: 'round-rectangle' } },
          { selector: 'node[set = 1]', style: { 'border-width': 3 } },
          { selector: 'node[polled = 0]', style: { 'border-style': 'dashed', 'border-color': dim, color: dim } },
          { selector: 'node[host = 1]', style: { width: 24, height: 24, shape: 'ellipse', 'border-color': dim, 'font-size': 9 } },
          { selector: 'node:selected', style: { 'border-width': 3, 'border-color': fg } },
          { selector: 'edge', style: { label: 'data(label)', 'font-size': 9, color: dim, width: 1.8, 'line-color': dim, 'curve-style': 'bezier',
            'text-background-color': bg, 'text-background-opacity': 0.85, 'text-background-padding': 2, 'text-rotation': 'autorotate' } },
          { selector: 'edge[both = 0]', style: { 'line-style': 'dashed' } },
          { selector: 'edge[hostlink = 1]', style: { width: 1, 'font-size': 8 } },
        ] });
      cy.on('tap', 'node', ev => {
        const d = ev.target.data();
        if (d.dev) openDevice(d.dev);
        else if (d.mac) openHost(d.mac);
      });
      cy.on('dragfree', 'node', remember);
    }
    // In place: what left goes, what is new comes, the rest keeps its place.
    const want = new Map(els.map(e => [e.data.id, e]));
    cy.batch(() => {
      cy.elements().forEach(e => { if (!want.has(e.id())) e.remove(); });
      for (const e of els) {
        const have = cy.getElementById(e.data.id);
        if (have.nonempty()) have.data(e.data);
      }
    });
    const saved = places();
    const fresh = els.filter(e => cy.getElementById(e.data.id).empty());
    const added = cy.add(fresh.map(e => (e.group === 'nodes' && saved[e.data.id] ? { ...e, position: { ...saved[e.data.id] } } : e)));
    const unplaced = added.nodes().filter(n => !saved[n.id()]);
    if (unplaced.nonempty()) {
      // New nodes start beside a neighbour that has a place.
      unplaced.forEach(n => {
        const nb = n.neighborhood('node').filter(x => !unplaced.contains(x)).first();
        const p = nb.nonempty() ? nb.position() : { x: 0, y: 0 };
        n.position({ x: p.x + (Math.random() - 0.5) * 120, y: p.y + (Math.random() - 0.5) * 120 });
      });
      layout(unplaced, unplaced.length === cy.nodes().length);
    }
    if (added.length === cy.elements().length) cy.fit(undefined, 30);
    if (cy.zoom() > 1.4) { cy.zoom(1.4); cy.center(); }
    paintLegend();
  }

  function paintLegend() {
    const present = [...new Set([...map.devices.map(d => d.class || 'other'), ...(showHosts ? map.hosts.map(h => h.class || 'host') : [])])].sort();
    const fg = color('--fg', '#222');
    legend.replaceChildren(...present.map(c => {
      const item = mk('span', 'infra-legend-item');
      const img = mk('img');
      img.src = iconURL(c, fg);
      img.alt = '';
      item.append(img, ' ' + className(c));
      return item;
    }), mk('span', 'dim', '· dashed: only named by neighbours · thick border: classified by hand'));
  }

  function devices() {
    const rows = map.devices.map(d => ({ ...d, ports_text: d.ports ? `${d.ports_up}/${d.ports}` : '', class_text: className(d.class) + (d.class_set ? ' (set)' : '') }));
    if (!devTable) {
      devTable = dataTable({ id: 'infra-devices', rowKey: d => d.id, sort: [{ id: 'name', desc: false }], facets: ['class_text', 'model'],
        empty: { key: 'infra.devices' },
        href: d => '#/live/infrastructure?open=' + encodeURIComponent(d.id),
        onOpen: d => openDevice(d.id),
        columns: [
          { key: 'name', label: 'Name' },
          { key: 'class_text', label: 'Class' },
          { key: 'address', label: 'Address', type: 'address', copy: true },
          { key: 'polled', label: 'Polled', text: d => d.polled ? 'yes' : 'named by a neighbour' },
          { key: 'model', label: 'Model' },
          { key: 'ports_text', label: 'Ports up' },
          { key: 'descr', label: 'System' },
          { key: 'polled_at', label: 'Last poll', type: 'time' },
        ] });
      devs.append(devTable.el);
    }
    devTable.set(rows);
  }

  async function recent() {
    const r = await get('/api/v1/infra-changes?days=7');
    if (!chTable) {
      chTable = dataTable({ id: 'infra-changes', rowKey: c => c.time + c.device + c.detail, sort: [{ id: 'time', desc: true }], facets: ['kind', 'severity', 'name'],
        empty: { key: 'infra.changes' },
        columns: [
          { key: 'time', label: 'When', type: 'time' },
          { key: 'name', label: 'Device' },
          { key: 'kind', label: 'What' },
          { key: 'detail', label: 'Change' },
          { key: 'severity', label: 'Severity' },
        ] });
      changes.append(chTable.el);
    }
    chTable.set(r.ok ? r.data || [] : []);
  }

  // ---- classification: one device_class object per device or host,
  // matched by the key the map knows it by (a device's id, a host's MAC).
  async function classifier(match, current, isSet, name) {
    const wrap = el('section', { class: 'cfg-card' }, el('h3', { text: 'Classification' }));
    const sel = el('select', { 'aria-label': 'Class' }, Object.entries(CLASSES).map(([k, [label]]) => el('option', { value: k, text: label })));
    sel.value = current || 'other';
    const nameIn = el('input', { type: 'text', value: name || '', placeholder: 'as the device calls itself', 'aria-label': 'Name on the map' });
    const list = await api('GET', '/device-classes');
    const have = (list.ok ? list.data || [] : []).find(c => (c.match || '').toLowerCase() === match.toLowerCase());
    const save = el('button', { type: 'button', class: 'primary', text: 'Save' });
    const reset = el('button', { type: 'button', text: 'Derive it again', hidden: !have });
    const note = el('p', { class: 'dim', text: isSet ? 'Classified by hand.' : 'Derived from what the device reports; save to set it.' });
    save.onclick = () => Feedback.busy(save, async () => {
      const body = { name: ('class-' + match).toLowerCase().replace(/[^a-z0-9._-]+/g, '-').slice(0, 63), match, class: sel.value,
        display_name: nameIn.value.trim() };
      const res = have ? await api('PUT', '/device-classes/' + have.id, { ...have, ...body }, { 'If-Match': `"${have.version}"` })
        : await api('POST', '/device-classes', { id: uuid(), ...body });
      if (!res.ok) return toast(problem(res, 'The classification was not saved'), 'err');
      afterWrite(res);
      toast('Classified as ' + className(sel.value) + keep());
      refresh();
    });
    reset.onclick = () => Feedback.busy(reset, async () => {
      const res = await api('DELETE', '/device-classes/' + have.id, undefined, { 'If-Match': `"${have.version}"` });
      if (!res.ok) return toast(problem(res, 'The classification was not removed'), 'err');
      afterWrite(res);
      refresh();
    });
    wrap.append(el('div', { class: 'conv-fields' }, el('label', { class: 'cfg-field' }, el('span', { class: 'lbl', text: 'Class' }), sel),
      el('label', { class: 'cfg-field' }, el('span', { class: 'lbl', text: 'Name on the map' }), nameIn)), note, el('p', {}, save, ' ', reset));
    return wrap;
  }

  async function openHost(macAddr) {
    const h = map?.hosts.find(x => x.mac === macAddr);
    if (!h) return;
    const dev = map.devices.find(d => d.id === h.device);
    const title = h.name || h.ip || h.mac;
    const sh = Sheet.open({ label: title });
    sh.head.append(el('h2', { text: title }));
    const kv = (k, v) => v ? el('tr', {}, el('th', { text: k }), el('td', { text: v })) : null;
    sh.body.append(el('table', { class: 'cfg-table kv' }, el('tbody', {},
      kv('Class', className(h.class) + (h.class_set ? ' (set by hand)' : '')), kv('Hardware', h.mac), kv('Address', h.ip),
      kv('Switch', dev?.name || h.device), kv('Port', h.port), kv('VLAN', h.vlan ? String(h.vlan) : ''))),
    await classifier(h.mac, h.class, h.class_set, h.name));
  }

  // The device sheet: identity, classification, then the port table with
  // VLANs, the neighbour and the hosts of each port, then neighbours, VLANs
  // and ARP.
  async function openDevice(id) {
    const r = await get('/api/v1/infra-devices/' + encodeURIComponent(id));
    const node = map?.devices.find(d => d.id === id);
    const title = node?.name || id;
    const sh = Sheet.open({ label: title });
    sh.head.append(el('h2', { text: title }));
    if (!r.ok) {
      if (r.status === 404) {
        sh.body.append(Empty.node('infra.unpolled'));
        if (node) sh.body.append(await classifier(node.id, node.class, node.class_set, node.class_set ? node.name : ''));
      } else {
        sh.body.append(Empty.failed('The device could not be read: ' + (r.data.message || 'HTTP ' + r.status)));
      }
      return;
    }
    const d = r.data;
    const kv = (k, v) => v ? el('tr', {}, el('th', { text: k }), el('td', { text: v })) : null;
    sh.body.append(el('table', { class: 'cfg-table kv' }, el('tbody', {},
      kv('Class', node ? className(node.class) + (node.class_set ? ' (set by hand)' : ' (derived)') : ''),
      kv('Address', d.address), kv('System', d.system?.descr), kv('Object id', d.system?.object_id), kv('Location', d.system?.location),
      kv('Contact', d.system?.contact), kv('Up for', d.system?.uptime), kv('Chassis id', d.chassis_id),
      kv('Model', [d.chassis?.vendor, d.chassis?.model].filter(Boolean).join(' ')), kv('Serial', d.chassis?.serial),
      kv('Firmware', d.chassis?.firmware || d.chassis?.software), kv('Polled', `${TQ.absolute(d.polled_at)} with ${d.profile} in ${d.took || '?'}`),
      kv('Not reported', (d.missing || []).join(', ')))));
    if (node) sh.body.append(await classifier(node.id, node.class, node.class_set, node.class_set ? node.name : ''));
    const nbOf = {}, hostsOf = {};
    for (const n of d.neighbors || []) (nbOf[n.if_index] ||= []).push(`${n.sys_name || n.chassis_id} ${n.port_id || ''}`.trim());
    for (const h of (map?.hosts || []).filter(h => h.device === id)) (hostsOf[h.port] ||= []).push(h.name || h.ip || h.mac);
    const macs = {};
    for (const e of d.fdb || []) if (e.status !== 'self') macs[e.if_index] = (macs[e.if_index] || 0) + 1;
    const ports = (d.ports || []).filter(p => p.type !== 24).map(p => ({ ...p, state: `${p.admin || '?'}/${p.oper || '?'}`,
      neighbour: (nbOf[p.if_index] || []).join('; '), hosts: (hostsOf[p.name] || []).join(', '), macs: macs[p.if_index] || 0 }));
    const pt = dataTable({ id: 'infra-ports', rowKey: p => p.if_index, sort: [{ id: 'if_index', desc: false }], facets: ['oper'],
      empty: { key: 'infra.ports' },
      columns: [
        { key: 'name', label: 'Port' },
        { key: 'alias', label: 'Description' },
        { key: 'state', label: 'Admin/oper' },
        { key: 'speed_mbps', label: 'Mb/s', type: 'number' },
        { key: 'pvid', label: 'Native VLAN', type: 'number' },
        { key: 'untagged', label: 'Untagged', text: p => vlans(p.untagged) },
        { key: 'tagged', label: 'Tagged', text: p => vlans(p.tagged) },
        { key: 'neighbour', label: 'Neighbour' },
        { key: 'macs', label: 'MACs', type: 'number' },
        { key: 'hosts', label: 'Hosts' },
        { key: 'mac', label: 'Hardware', mono: true },
        { key: 'if_index', label: 'ifIndex', type: 'number' },
      ] });
    pt.set(ports);
    sh.body.append(el('h3', { text: 'Ports' }), pt.el);
    if ((d.neighbors || []).length) {
      sh.body.append(el('h3', { text: 'Neighbours' }), el('table', { class: 'cfg-table' }, el('tbody', {},
        ...d.neighbors.map(n => el('tr', {}, el('td', { text: n.local_port || '' }), el('td', { text: n.protocol }),
          el('td', { text: n.sys_name || n.chassis_id }), el('td', { text: n.port_id || n.port_descr || '' }),
          el('td', { class: 'mono', text: (n.management || []).join(', ') }))))));
    }
    if ((d.vlans || []).length) {
      sh.body.append(el('h3', { text: 'VLANs' }), el('p', { text: d.vlans.map(v => v.name ? `${v.id} ${v.name}` : String(v.id)).join(' · ') }));
    }
    if ((d.arp || []).length) {
      sh.body.append(el('h3', { text: `ARP and neighbour table (${d.arp.length})` }), el('p', { class: 'mono dim',
        text: d.arp.slice(0, 300).map(a => `${a.ip} ${a.mac}`).join(' · ') }));
    }
  }

  // #/live/infrastructure?open=<device id> opens that device.
  const fromHash = () => {
    if (!location.hash.startsWith('#/live/infrastructure')) return;
    const id = new URLSearchParams(location.hash.split('?')[1] || '').get('open');
    if (id && built) openDevice(id);
  };
  window.addEventListener('hashchange', fromHash);
  document.addEventListener('testudo:pane', async e => {
    if (e.detail !== 'infrastructure') return;
    if (!built) build();
    await refresh();
    fromHash();
  });
  // A poll that ended reloads the map, once. The job list changes with every
  // step of every job; following each step redrew the map hundreds of times
  // a poll, from a new random layout each time.
  let lastPoll = '', checking = false;
  document.addEventListener('testudo:snapshot', async e => {
    const rev = e.detail?.jobs?.rev;
    if (!built || !pane.classList.contains('active') || rev === pane.dataset.rev || checking) return;
    pane.dataset.rev = rev;
    checking = true;
    try {
      const r = await get('/api/v1/jobs?kind=infra');
      const list = Array.isArray(r.data) ? r.data : r.data?.jobs || [];
      const newest = list[0];
      const key = newest ? newest.id + ':' + newest.state : '';
      if (newest && newest.state !== 'running' && lastPoll && key !== lastPoll) {
        lastPoll = key;
        await refresh();
      } else {
        lastPoll = key;
      }
    } finally {
      checking = false;
    }
  });
})();
