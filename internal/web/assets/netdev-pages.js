// Network devices (docs/design/network-devices, ADR N10): All devices, the
// device page (#/live/netdev-device?id=&tab=&port=) with its tabs, and the
// port (in the SideSheet, or as a page: #/live/netdev-port?id=&port=).
// The overview is an OverviewPage definition (netdev); the physical
// topology is infra.js. Built from the components of netdev.js.
(function () {
  'use strict';
  // put fills a page and keeps the section's tab bar on top (config.js
  // places it there when the page shows).
  const put = (p, ...kids) => p.replaceChildren(...[p.querySelector(':scope > .cfg-bar'), ...kids].filter(Boolean));
  const N = window.NetDev;
  const mk = (tag, cls, text) => { const n = document.createElement(tag); if (cls) n.className = cls; if (text != null) n.textContent = text; return n; };
  const get = async u => { const r = await fetch(u, { credentials: 'same-origin' }); const b = await r.json().catch(() => null); return { ok: r.ok, status: r.status, data: b }; };
  const q = () => new URLSearchParams(location.hash.split('?')[1] || '');
  const esc = encodeURIComponent;
  const EVERY = { state: 60, addresses: 300, configuration: 900, inventory: 3600 };
  const kindOf = (d, map) => map?.devices?.find(n => n.id === d.id)?.class || '';
  const nameOf = d => d.system?.name || d.address || d.id;
  const physical = d => (d.ports || []).filter(p => p.position);
  // As printed: member, uplinks after the access ports, slot, number.
  const byPosition = (a, b) => ((a.position.member || 1) - (b.position.member || 1)) || (N.isUplink(a) - N.isUplink(b))
    || ((a.position.slot || 0) - (b.position.slot || 0)) || (a.position.number - b.position.number);
  const portLabel = p => p.name + (p.alias ? ' · ' + p.alias : '');
  const cardHead = (title, sub, ...tools) => {
    const h = mk('div', 'card-head');
    h.append(mk('h2', '', title));
    if (sub) h.append(mk('span', 'muted', sub));
    if (tools.length) { const t = mk('span', 'spacer'); h.append(t, ...tools); }
    return h;
  };
  const card = (...kids) => { const c = mk('section', 'card'); c.append(...kids.filter(Boolean)); return c; };
  const kvTable = rows => {
    const t = mk('table', 'cfg-table kv');
    const tb = mk('tbody');
    for (const [k, v] of rows) {
      if (v == null || v === '') continue;
      const tr = mk('tr');
      const td = mk('td');
      if (v instanceof Node) td.append(v); else td.textContent = v;
      tr.append(mk('th', '', k), td);
      tb.append(tr);
    }
    t.append(tb);
    return t;
  };
  const method = d => (d.profile === '' ? 'lldp' : /v2c/i.test(d.profile) ? 'snmpv2c' : 'snmpv3');

  // ---- All devices
  const devPane = document.querySelector('.pane[data-pane="netdev-devices"]');
  async function allDevices() {
    const [r, m, f] = await Promise.all([get('/api/v1/infra'), get('/api/v1/infra-findings'), null]);
    const map = r.data?.map || { devices: [] };
    const findings = Array.isArray(m.data) ? m.data : [];
    const kind = q().get('kind') || '';
    const rows = (map.devices || []).filter(n => n.polled && (!kind || n.class === kind));
    const worst = id => findings.filter(x => x.device === id && !x.intended).reduce((a, x) => Math.max(a, { error: 2, warn: 1 }[x.severity] || 0), 0);
    rows.sort((a, b) => worst(b.id) - worst(a.id) || a.name.localeCompare(b.name));
    const t = mk('table', 'tbl');
    const head = mk('tr');
    for (const c of ['Device', 'Kind', 'Model', 'Ports up', 'Findings', 'Read']) head.append(mk('th', '', c));
    const thead = mk('thead');
    thead.append(head);
    const tb = mk('tbody');
    for (const n of rows) {
      const tr = mk('tr', 'tone-' + ({ 2: 'bad', 1: 'warn' }[worst(n.id)] || ''));
      const a = mk('a', 'name', n.name);
      a.href = '#/live/netdev-device?id=' + esc(n.id);
      const nf = findings.filter(x => x.device === n.id && !x.intended).length;
      const cells = [a, N.kindName(n.class), n.model || '–', n.ports ? `${n.ports_up} of ${n.ports}` : '–', nf ? String(nf) : '–', n.polled_at ? N.ago(n.polled_at) : '–'];
      for (const c of cells) { const td = mk('td'); if (c instanceof Node) td.append(c); else td.textContent = c; tr.append(td); }
      tb.append(tr);
    }
    t.append(thead, tb);
    const wrap = mk('div', 'tbl-wrap');
    wrap.append(t);
    const body = rows.length ? wrap : (window.Empty?.node?.('netdev.none') || mk('p', 'muted', 'No network device found yet. A discovery (Discovery, under Network devices) finds them over SNMP and LLDP.'));
    put(devPane, card(cardHead('All devices', kind ? N.kindName(kind) + ' · the newest read of each' : 'the newest read of each, worst first'), body));
  }

  // ---- the device page
  const pane = document.querySelector('.pane[data-pane="netdev-device"]');
  let cur = null; // { dev, map, findings, id }

  const SWITCH_TABS = [['overview', 'Overview'], ['ports', 'Ports'], ['neighbours', 'Neighbours'], ['vlans', 'VLANs'], ['addresses', 'Addresses'], ['configuration', 'Configuration'], ['history', 'History']];
  const AP_TABS = [['overview', 'Overview'], ['radios', 'Radios'], ['clients', 'Clients'], ['neighbours', 'Neighbours'], ['configuration', 'Configuration'], ['history', 'History']];

  function setTab(tab) {
    const p = q();
    p.set('tab', tab);
    p.delete('port');
    history.replaceState(history.state, '', '#/live/netdev-device?' + p.toString());
    renderDevice();
  }

  // A device as SNMP reads it; an access point also (or only) as its
  // controller reports it (ADR N9).
  async function loadDevice(id) {
    const [d, m, f, w] = await Promise.all([get('/api/v1/infra-devices/' + esc(id)), get('/api/v1/infra'), get('/api/v1/infra-findings?device=' + esc(id)), get('/api/v1/wlc')]);
    const map = m.data?.map || { devices: [], links: [] };
    const findings = Array.isArray(f.data) ? f.data : [];
    const macs = d.ok ? [d.data.chassis_id, ...(d.data.ports || []).map(p => p.mac)].filter(Boolean) : [id];
    let ap = null, ctl = null;
    for (const s of Array.isArray(w.data) ? w.data : []) {
      for (const a of s.aps || []) if (macs.includes(a.mac) || a.name === id) { ap = a; ctl = s; }
    }
    // Wireless findings name the access point, not a device id.
    if (ap) {
      const all = await get('/api/v1/infra-findings');
      for (const x of Array.isArray(all.data) ? all.data : []) if (x.check === 'wlan-vlan-unreachable' && x.subject.startsWith(ap.name + '|')) findings.push(x);
    }
    if (d.ok) return { id, dev: d.data, map, findings, ap, ctl };
    if (!ap) return null;
    // Known only to its controller.
    const dev = { id, system: { name: ap.name }, chassis: { model: ap.model, software: ap.version }, address: ap.ip, profile: 'controller',
      polled_at: ctl.read_at, ports: [], neighbors: [], fdb: [], arp: [], vlans: [], sections: {}, controllerOnly: true };
    return { id, dev, map, findings, ap, ctl };
  }

  async function renderDevice() {
    const id = q().get('id');
    if (!id) return put(pane, mk('p', 'muted', 'Choose a device under All devices.'));
    if (!cur || cur.id !== id) {
      put(pane, mk('p', 'muted', 'Reading the device…'));
      cur = await loadDevice(id);
    }
    if (!cur) return put(pane, window.Empty?.failed?.('This device is not known (any more).') || mk('p', 'err', 'This device is not known.'));
    const { dev } = cur;
    const kind = cur.ap ? 'access-point' : kindOf(dev, cur.map);
    const tabs = kind === 'access-point' ? AP_TABS : SWITCH_TABS;
    const tab = q().get('tab') || 'overview';
    const t = document.getElementById('view-title');
    if (t) t.textContent = nameOf(dev);
    // Header: what it is, whether it answers, how it is read.
    const head = mk('div', 'nd-head');
    const health = dev.health;
    const reach = health?.misses >= 3 ? mk('span', 'badge badge-danger', 'Unreachable since ' + new Date(health.unreachable_since).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' }))
      : mk('span', 'badge badge-success', 'Reachable');
    const fw = dev.chassis?.software || dev.chassis?.firmware || '';
    head.append(mk('span', 'badge', N.kindName(kind)), reach,
      mk('span', '', [dev.chassis?.model, fw].filter(Boolean).join(' · ') || (dev.system?.descr || '').split('\n')[0]),
      dev.system?.location ? mk('span', 'muted', dev.system.location) : '', dev.address ? mk('span', 'mono', dev.address) : '',
      dev.controllerOnly ? N.sourceChip('controller', cur.ctl?.read_at, 60) : N.sourceChip(method(dev), dev.polled_at, EVERY.state));
    if (cur.ap && !dev.controllerOnly) head.append(N.sourceChip('controller', cur.ctl?.read_at, 60));
    const read = mk('button', 'btn', 'Read now');
    read.type = 'button';
    read.addEventListener('click', () => Feedback.busy(read, async () => {
      const r = await fetch('/api/v1/infra-devices/' + esc(id) + '/read', { method: 'POST', credentials: 'same-origin' });
      if (!r.ok) return Feedback.error('This node does not read that device yet; a discovery or adopting it does.');
      Feedback.ok('Reading every section of ' + nameOf(dev) + '.');
      setTimeout(async () => { cur = await loadDevice(id); renderDevice(); }, 4000);
    }));
    head.append(mk('span', 'spacer'), read);
    const nav = mk('div', 'tabs nd-tabs');
    nav.setAttribute('role', 'tablist');
    for (const [k, label] of tabs) {
      const b = mk('button', 'tab', label);
      b.type = 'button';
      b.setAttribute('role', 'tab');
      b.setAttribute('aria-selected', String(k === tab));
      b.addEventListener('click', () => setTab(k));
      nav.append(b);
    }
    const body = mk('div', 'nd-body');
    put(pane, head, nav, body);
    const apTabs = cur.ap ? { overview: apOverview, radios: apRadios, clients: apClients } : { radios: needController, clients: needController };
    const draw = { overview, ports, neighbours, vlans, addresses, configuration, history: historyTab, ...apTabs }[tab] || overview;
    await draw(body, cur);
    const port = q().get('port');
    if (port && tab === 'ports') openPort(port);
  }

  // Overview: the numbers, the checks.
  async function overview(body, c) {
    const d = c.dev;
    const ph = physical(d);
    const up = ph.filter(p => p.oper === 'up').length;
    const facts = kvTable([
      ['Ports', ph.length ? `${up} of ${ph.length} up` : '–'],
      ['VLANs', (d.vlans || []).map(v => v.id).join(', ') || '–'],
      ['MAC addresses', String((d.fdb || []).length)],
      ['Neighbours', String((d.neighbors || []).length)],
      ['Spanning tree', d.stp ? (d.stp.is_root ? 'root bridge' : 'root via ' + (d.ports.find(p => p.if_index === d.stp.root_port)?.name || '–')) + ' · priority ' + d.stp.priority : ''],
      ['PoE', (d.poe || []).length ? (() => { const s = mk('span'); d.poe.forEach(b => s.append(N.poeMeter(b.consumption_w, b.power_w, b.threshold_pct))); return s; })() : ''],
      ['Stack', (d.stack || []).map(m => `${m.number}: ${m.model || ''} ${m.role || ''}`.trim()).join(' · ')],
      ['Uptime', d.system?.uptime],
      ['Read with', d.profile || 'LLDP only'],
    ]);
    body.append(card(cardHead('What it reports', 'the newest read'), facts), findingsCard(c.findings));
    // Network access: the switch as a RADIUS client and its sessions.
    if (window.NACViews) body.append(NACViews.deviceCard(await NACViews.forDevice(d)));
  }

  function findingsCard(findings, port) {
    const list = port ? findings.filter(f => f.port === port) : findings;
    const box = mk('div', 'nd-findings');
    if (!list.length) box.append(mk('p', 'muted', 'Nothing where this device and Testudo disagree.'));
    for (const f of list) box.append(N.mismatch(f, { onIntended: markIntended }));
    return card(cardHead('Checks against Testudo', 'where the device and the firewall disagree'), box);
  }

  // "Mark as intended" writes a check_exception (a model change that alters
  // nothing running).
  async function markIntended(f) {
    const a = await Feedback.ask({ title: 'Mark as intended', confirmLabel: 'Mark as intended',
      body: 'The finding stays visible, marked as intended. Nothing on the device or the firewall changes.',
      fields: [{ name: 'reason', label: 'Why is this intended?', type: 'textarea' }] });
    if (!a) return;
    const reason = a.reason;
    const r = await fetch('/api/v1/check-exceptions', { method: 'POST', credentials: 'same-origin', headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ name: (f.check + '-' + f.subject).toLowerCase().replace(/[^a-z0-9._-]+/g, '-').slice(0, 60), check: f.check, subject: f.subject, reason }) });
    if (!r.ok) { const b = await r.json().catch(() => ({})); return Feedback.error('Not marked: ' + (b.message || r.status)); }
    await fetch('/api/v1/apply/confirm', { method: 'POST', credentials: 'same-origin' }).catch(() => {});
    Feedback.ok('Marked as intended; the finding stays visible, marked so.');
    cur = await loadDevice(cur.id);
    renderDevice();
  }

  // Ports: the front panel with Colour by, the port table.
  async function ports(body, c) {
    const d = c.dev;
    let colourBy = q().get('by') || 'status';
    const na = window.NACViews ? await NACViews.forDevice(d) : { sessions: [] };
    const roles = na.client && window.NACViews ? NACViews.roleColour(na) : null;
    const panelBox = mk('div');
    const tableBox = mk('div');
    const seg = mk('div', 'range-pick');
    seg.setAttribute('role', 'group');
    seg.setAttribute('aria-label', 'Colour by');
    for (const [k, label] of [['status', 'Status'], ['vlan', 'VLAN'], ['poe', 'PoE'], ['speed', 'Speed'], ['traffic', 'Traffic'], ...(roles ? [['role', 'Access role']] : [])]) {
      const b = mk('button', '', label);
      b.type = 'button';
      b.dataset.by = k;
      b.addEventListener('click', () => { colourBy = k; const p = q(); p.set('by', k); history.replaceState(history.state, '', '#/live/netdev-device?' + p); draw(); });
      seg.append(b);
    }
    let traffic = {};
    const r = await get(`/api/v1/infra-devices/${esc(d.id)}/traffic?from=${Math.floor(Date.now() / 1000) - 600}`);
    for (const l of [...(r.data?.in || []), ...(r.data?.out || [])]) traffic[l.labels.port] = (traffic[l.labels.port] || 0) + (l.points.at(-1)?.[1] || 0);
    const levelOf = p => {
      if (colourBy === 'speed') return p.speed_mbps >= 25000 ? 4 : p.speed_mbps >= 10000 ? 3 : p.speed_mbps >= 1000 ? 2 : p.speed_mbps ? 1 : 0;
      if (colourBy === 'traffic') { const pct = p.speed_mbps ? (traffic[p.if_index] || 0) / (p.speed_mbps * 1e6) : 0; return pct > 0.8 ? 4 : pct > 0.4 ? 3 : pct > 0.1 ? 2 : pct > 0 ? 1 : 0; }
      return 0;
    };
    function draw() {
      for (const b of seg.children) b.setAttribute('aria-pressed', String(b.dataset.by === colourBy));
      const sel = Number(q().get('port')) || 0;
      const errorPorts = new Set(c.findings.filter(f => ['errors-rising', 'half-duplex'].includes(f.check) && !f.intended).map(f => f.port));
      const fp = N.frontPanel(physical(d), { colourBy, selected: sel, levelOf, errorPorts, roleOf: roles?.of, onSelect: p => openPort(String(p.if_index)) });
      const vl = colourBy === 'vlan' || colourBy === 'status' ? (d.vlans || []).filter(v => v.id > 1).slice(0, 8) : [];
      const note = fp.order === 'entity' ? '' : fp.order === 'name' ? 'Order read from the port names' : 'Order by interface number: the device does not say where its ports are';
      panelBox.replaceChildren(card(cardHead('Front panel', [physical(d).length + ' ports', note].filter(Boolean).join(' · '), seg), fp.el, N.frontLegend(colourBy, vl, roles?.legend)));
    }
    draw();
    // The port table.
    const t = mk('table', 'tbl');
    const tr = mk('tr');
    for (const h of ['Port', 'Description', 'Link', 'VLAN', 'PoE', 'Connected to', 'In / out']) tr.append(mk('th', '', h));
    const thead = mk('thead');
    thead.append(tr);
    const tb = mk('tbody');
    const nbOn = idx => (d.neighbors || []).find(n => n.if_index === idx);
    const macsOn = idx => (d.fdb || []).filter(e => e.if_index === idx && e.status !== 'self');
    for (const p of physical(d).sort(byPosition)) {
      const row = mk('tr');
      const a = mk('a', 'name mono', p.name);
      a.href = `#/live/netdev-device?id=${esc(d.id)}&tab=ports&port=${p.if_index}`;
      a.addEventListener('click', e => { e.preventDefault(); openPort(String(p.if_index)); });
      const nb = nbOn(p.if_index);
      const macs = macsOn(p.if_index);
      const conn = nb ? (nb.sys_name || nb.chassis_id) + (nb.port_id ? ' · ' + nb.port_id : '') : macs.length === 1 ? macs[0].mac : macs.length ? macs.length + ' MACs' : '–';
      const vlan = p.tagged?.length ? mk('span', '', 'trunk ' + p.tagged.join(', ')) : p.pvid ? N.vlanChip(p.pvid, (d.vlans || []).find(v => v.id === p.pvid)?.name) : '–';
      const rate = traffic[p.if_index] ? N.speedWords(Math.round(traffic[p.if_index] / 1e6)) || '< 1 Mbit/s' : '–';
      const poe = p.poe ? (p.poe.power_mw ? (p.poe.power_mw / 1000).toFixed(1) + ' W' : p.poe.status) : '–';
      for (const cell of [a, p.alias || '–', N.linkBadge(p), vlan, poe, conn, rate]) { const td = mk('td'); if (cell instanceof Node) td.append(cell); else td.textContent = cell; row.append(td); }
      tb.append(row);
    }
    t.append(thead, tb);
    const wrap = mk('div', 'tbl-wrap');
    wrap.append(t);
    tableBox.append(card(cardHead('Ports', 'as the device reports them'), wrap));
    body.append(panelBox, tableBox);
  }

  // The port in the SideSheet.
  async function openPort(ifIndex) {
    const d = cur.dev;
    const p = d.ports.find(x => String(x.if_index) === String(ifIndex) || x.name === ifIndex);
    if (!p) return;
    const pq = q();
    pq.set('tab', 'ports');
    pq.set('port', p.if_index);
    history.replaceState(history.state, '', '#/live/netdev-device?' + pq);
    const sh = Sheet.open({ label: p.name, pageHref: `#/live/netdev-port?id=${esc(d.id)}&port=${p.if_index}`, onClose: () => {
      const z = q(); z.delete('port'); history.replaceState(history.state, '', '#/live/netdev-device?' + z);
    } });
    sh.head.append(mk('h2', '', portLabel(p)));
    await portBody(sh.body, d, p, false);
  }

  // What a port page and a port sheet show.
  async function portBody(box, d, p, page) {
    const vName = id => (d.vlans || []).find(v => v.id === id)?.name;
    const chips = mk('div', 'row');
    chips.append(N.linkBadge(p));
    if (p.tagged?.length) chips.append(mk('span', 'badge', 'Trunk · native ' + (p.pvid || '–')));
    else if (p.pvid) chips.append(N.vlanChip(p.pvid, vName(p.pvid)));
    if (p.stp_state) chips.append(mk('span', 'badge', 'Spanning tree: ' + p.stp_state + (p.stp_role ? ' · ' + p.stp_role : '')));
    chips.append(N.sourceChip(method(d), d.sections?.state?.read_at || d.polled_at, EVERY.state));
    box.append(chips);
    for (const f of (cur?.findings || []).filter(f => f.port === p.name)) box.append(N.mismatch(f, { onIntended: markIntended }));
    // Network access: the session on this port, Re-authenticate, Disconnect.
    if (window.NACViews) { const nb = NACViews.portBlock(await NACViews.forDevice(d), p); if (nb) box.append(nb); }
    // Who is on it.
    const nb = (d.neighbors || []).find(n => n.if_index === p.if_index);
    const macs = (d.fdb || []).filter(e => e.if_index === p.if_index && e.status !== 'self');
    if (nb) {
      box.append(mk('h3', '', 'Neighbour'), N.neighbourRow({ name: nb.sys_name || nb.chassis_id, kind: (nb.caps || []).includes('wlan-access-point') ? 'access-point' : (nb.caps || []).includes('router') ? 'router' : 'switch',
        what: (nb.caps || []).join(', '), localPort: p.name, remotePort: nb.port_id, known: true,
        href: cur.map.devices.some(n => n.id === nb.chassis_id && n.polled) ? '#/live/netdev-device?id=' + esc(nb.chassis_id) : '' }));
    }
    if (macs.length) {
      const ul = mk('ul', 'plain');
      for (const e of macs.slice(0, 20)) {
        const arp = (d.arp || []).find(a => a.mac === e.mac);
        const li = mk('li', 'mono', e.mac + (arp ? ' · ' + arp.ip : '') + (e.vlan ? ' · VLAN ' + e.vlan : ''));
        ul.append(li);
      }
      box.append(mk('h3', '', macs.length === 1 ? 'Behind this port' : `${macs.length} MACs behind this port`), ul);
      if (macs.length === 1) {
        const loc = await get('/api/v1/infra-locate?q=' + esc(macs[0].mac));
        if (loc.ok) box.append(mk('h3', '', 'Path to the firewall'), N.pathHops(loc.data));
      }
    }
    // Settings as the device reports them.
    box.append(mk('h3', '', 'Settings'), kvTable([
      ['Description', p.alias || '–'], ['Admin state', p.admin], ['Mode', p.tagged?.length ? 'trunk' : p.pvid ? 'access' : ''],
      [p.tagged?.length ? 'Native VLAN' : 'Access VLAN', p.pvid ? String(p.pvid) : ''], ['Tagged VLANs', (p.tagged || []).join(', ')],
      ['Voice VLAN', p.voice_vlan ? String(p.voice_vlan) : ''], ['Edge port', p.stp_edge ? 'yes (PortFast)' : ''], ['BPDU guard', p.bpdu_guard],
      ['PoE', p.poe ? `${p.poe.enabled ? 'enabled' : 'disabled'} · ${p.poe.status}${p.poe.class != null ? ' · class ' + p.poe.class : ''}${p.poe.power_mw ? ' · ' + (p.poe.power_mw / 1000).toFixed(1) + ' W' : ''}` : ''],
      ['LAG', p.aggregator ? 'member of ' + (d.ports.find(x => x.if_index === p.aggregator)?.name || p.aggregator) : p.members?.length ? 'members ' + p.members.map(m => d.ports.find(x => x.if_index === m)?.name || m).join(', ') : ''],
    ]));
    box.append(mk('p', 'fp-note', 'Sources: IF-MIB, Q-BRIDGE-MIB, BRIDGE-MIB, POWER-ETHERNET-MIB' + (d.adapter ? ' and the vendor\'s own MIBs' : '') + '. Settings outside these (port security, storm control) need a read-only SSH or API connection, which is not there yet.'));
    box.append(mk('h3', '', 'Errors'), kvTable([['In errors', String(p.in_errors || 0)], ['Out errors', String(p.out_errors || 0)], ['CRC errors', String(p.fcs_errors || 0)],
      ['Discards', `${p.in_discards || 0} in · ${p.out_discards || 0} out`]]));
    if (page) await portTraffic(box, d, p);
  }

  async function portTraffic(box, d, p) {
    const pct = v => p.speed_mbps ? v * 100 / (p.speed_mbps * 1e6) : v;
    const range = Charts.range('netdev-port');
    const panel = Charts.panel({ title: 'Traffic', unit: p.speed_mbps ? '% of ' + N.speedWords(p.speed_mbps) : 'bit/s', span: 12 });
    panel.el.querySelector('.chart-head')?.append(Charts.picker(range));
    box.append(panel.el);
    Charts.timeseries(panel, { range, fmt: v => (Math.round(v * 10) / 10) + (p.speed_mbps ? ' %' : ''), fetch: async (from, to) => {
      const r = await get(`/api/v1/infra-devices/${esc(d.id)}/traffic?port=${p.if_index}&from=${Math.floor(from / 1000)}&to=${Math.ceil(to / 1000)}`);
      if (!r.ok) return null;
      const line = (l, label) => ({ label, points: (l?.points || []).map(x => [x[0], pct(x[1])]) });
      return { lines: [line((r.data.in || [])[0], 'In'), line((r.data.out || [])[0], 'Out')] };
    } });
  }

  // Neighbours.
  async function neighbours(body, c) {
    const d = c.dev;
    const box = mk('div', 'nd-list');
    for (const nb of d.neighbors || []) {
      const p = d.ports.find(x => x.if_index === nb.if_index);
      const polled = c.map.devices.find(n => n.polled && (n.id === nb.chassis_id || n.name === nb.sys_name));
      box.append(N.neighbourRow({ name: nb.sys_name || nb.chassis_id, kind: polled?.class || ((nb.caps || []).includes('wlan-access-point') ? 'access-point' : (nb.caps || []).includes('bridge') ? 'switch' : ''),
        model: (nb.sys_descr || '').split('\n')[0].slice(0, 40), what: (nb.caps || []).join(', '), localPort: nb.local_port, remotePort: nb.port_id,
        down: p && p.oper !== 'up', known: !!polled, href: polled ? '#/live/netdev-device?id=' + esc(polled.id) : '' }));
    }
    if (!box.children.length) box.append(mk('p', 'muted', 'No neighbour: the device reports none over LLDP or CDP, or does not speak them.'));
    body.append(card(cardHead('Neighbours', 'from LLDP and CDP on this device'), box));
  }

  // VLANs: the VLAN × port matrix and what Testudo has for each VLAN.
  async function vlans(body, c) {
    const d = c.dev;
    const r = await get('/api/v1/vlans');
    const tv = Array.isArray(r.data) ? r.data : [];
    const missing = new Set(c.findings.filter(f => f.check === 'vlan-missing-on-trunk').map(f => f.port + '|' + (f.subject.split('|vlan ')[1] || '')));
    const ps = physical(d).sort(byPosition);
    const page = Number(q().get('page') || 0);
    const per = 24;
    const shown = ps.slice(page * per, page * per + per);
    const seg = mk('div', 'range-pick');
    for (let i = 0; i * per < ps.length; i++) {
      const b = mk('button', '', `Ports ${i * per + 1}–${Math.min(ps.length, (i + 1) * per)}`);
      b.type = 'button';
      b.setAttribute('aria-pressed', String(i === page));
      b.addEventListener('click', () => { const z = q(); z.set('page', i); history.replaceState(history.state, '', '#/live/netdev-device?' + z); renderDevice(); });
      seg.append(b);
    }
    const t = mk('table', 'tbl vlan-matrix');
    const hr = mk('tr');
    hr.append(mk('th', '', 'VLAN'));
    for (const p of shown) hr.append(mk('th', 'mono', String(p.position.number)));
    hr.append(mk('th', '', 'In Testudo'));
    const thead = mk('thead');
    thead.append(hr);
    const tb = mk('tbody');
    for (const v of (d.vlans || []).filter(v => v.id > 1)) {
      const row = mk('tr');
      const th = mk('th');
      th.append(N.vlanChip(v.id, v.name));
      row.append(th);
      for (const p of shown) {
        const st = (p.untagged || []).includes(v.id) || (p.pvid === v.id && !p.tagged?.length) ? 'untagged' : (p.tagged || []).includes(v.id) ? 'tagged'
          : missing.has(p.name + '|' + v.id) ? 'missing' : 'none';
        const td = mk('td');
        td.append(N.vlanCell(st, v.id, p.name, () => openPort(String(p.if_index))));
        row.append(td);
      }
      const mine = tv.find(x => x.vid === v.id);
      row.append(mk('td', mine ? 'mono' : 'muted', mine ? mine.device : 'not defined'));
      tb.append(row);
    }
    t.append(thead, tb);
    const wrap = mk('div', 'tbl-wrap');
    wrap.append(t);
    const legend = mk('div', 'fp-legend');
    for (const [st, words] of [['untagged', 'Untagged (access)'], ['tagged', 'Tagged (trunk)'], ['missing', 'Needed by Testudo, missing on the switch']]) {
      const s = mk('span');
      const cell = N.vlanCell(st, 1, '', null);
      cell.tabIndex = -1;
      cell.setAttribute('aria-hidden', 'true');
      s.append(cell, ' ' + words);
      legend.append(s);
    }
    body.append(card(cardHead('VLAN membership', 'which VLAN each port carries · a cell opens the port', seg), wrap, legend),
      findingsCard(c.findings.filter(f => /^vlan-|host-vlan/.test(f.check))));
  }

  // Addresses: the MAC table joined with ARP and hosts.
  async function addresses(body, c) {
    const d = c.dev;
    const [m, h] = await Promise.all([get(`/api/v1/infra-devices/${esc(d.id)}/macs`), get('/api/v1/hosts')]);
    const macs = Array.isArray(m.data) ? m.data : [];
    const hosts = Array.isArray(h.data) ? h.data : [];
    const ipOf = mac => (d.arp || []).find(a => a.mac === mac)?.ip || '';
    const hostOf = (mac, ip) => hosts.find(x => (x.mac || '').toLowerCase() === mac || (x.addresses || []).includes(ip));
    const filter = q().get('filter') || 'all';
    const perPort = {};
    for (const e of macs) perPort[e.port] = (perPort[e.port] || 0) + 1;
    const rows = macs.map(e => ({ e, ip: ipOf(e.mac), host: hostOf(e.mac, ipOf(e.mac)), several: perPort[e.port] > 1 && !(d.ports.find(p => p.if_index === e.port)?.tagged?.length) }))
      .filter(x => filter === 'all' || (filter === 'unknown' && !x.host) || (filter === 'several' && x.several));
    const seg = mk('div', 'range-pick');
    for (const [k, label] of [['all', `All ${macs.length}`], ['unknown', 'Unknown'], ['several', 'Several on one access port']]) {
      const b = mk('button', '', label);
      b.type = 'button';
      b.setAttribute('aria-pressed', String(k === filter));
      b.addEventListener('click', () => { const z = q(); z.set('filter', k); history.replaceState(history.state, '', '#/live/netdev-device?' + z); renderDevice(); });
      seg.append(b);
    }
    const t = mk('table', 'tbl');
    const hr = mk('tr');
    for (const x of ['MAC', 'Address', 'Host', 'Port', 'VLAN', 'First seen', 'Last seen', '']) hr.append(mk('th', '', x));
    const thead = mk('thead');
    thead.append(hr);
    const tb = mk('tbody');
    for (const x of rows.slice(0, 500)) {
      const tr = mk('tr');
      const port = d.ports.find(p => p.if_index === x.e.port)?.name || x.e.port;
      let act = '';
      if (!x.host) {
        act = mk('button', 'btn btn-sm', 'Save as host');
        act.type = 'button';
        act.addEventListener('click', () => window.convertToHosts?.([{ ip: x.ip, mac: x.e.mac }]));
      }
      const hostCell = x.host ? (() => { const a = mk('a', '', x.host.name); a.href = '#/hosts?open=' + x.host.id; return a; })() : mk('span', 'badge', 'unknown');
      for (const cell of [mk('span', 'mono', x.e.mac), x.ip || '–', hostCell, port, String(x.e.vlan || '–'), new Date(x.e.first_seen).toLocaleString(), N.ago(x.e.last_seen), act]) {
        const td = mk('td'); if (cell instanceof Node) td.append(cell); else td.textContent = cell; tr.append(td);
      }
      tb.append(tr);
    }
    t.append(thead, tb);
    const wrap = mk('div', 'tbl-wrap');
    wrap.append(t);
    body.append(card(cardHead('MAC addresses', 'the forwarding table joined with ARP and Testudo hosts', seg), rows.length ? wrap : mk('p', 'muted', macs.length ? 'None of these.' : 'No MAC learned yet: the addresses are read every 5 minutes.')));
  }

  // Configuration: the honest note, the reported settings, snapshots, diff, checks.
  async function configuration(body, c) {
    const d = c.dev;
    const note = mk('div', 'banner banner-info');
    note.append(N.icon('info'), mk('div', '', 'Shown: what the device reports over SNMP and LLDP: port settings, VLANs, spanning tree, PoE and system data. The full running configuration needs a read-only SSH or API connection, which Testudo does not have yet.'));
    const [snaps, cfg] = await Promise.all([get(`/api/v1/infra-devices/${esc(d.id)}/snapshots`), get(`/api/v1/infra-devices/${esc(d.id)}/config`)]);
    const sec = (title, mib, readAt, every, rows) => {
      const s = mk('div', 'nd-section');
      const h = mk('div', 'row');
      h.append(mk('h3', '', title), mk('span', 'spacer'), mk('span', 'fp-note', mib), N.sourceChip(method(d), readAt, every));
      s.append(h, kvTable(rows));
      return s;
    };
    const s = d.sections || {};
    const conf = card(cardHead('Configuration', 'as read now'),
      sec('System', 'SNMPv2-MIB', s.inventory?.read_at, EVERY.inventory, [['Name', d.system?.name], ['Location', d.system?.location], ['Contact', d.system?.contact],
        ['Model and firmware', [d.chassis?.model, d.chassis?.software || d.chassis?.firmware, d.chassis?.serial ? 'serial ' + d.chassis.serial : ''].filter(Boolean).join(' · ')]]),
      sec('VLANs', 'Q-BRIDGE-MIB', s.configuration?.read_at, EVERY.configuration, (d.vlans || []).filter(v => v.id > 1).map(v => [String(v.id), v.name || ''])),
      d.stp ? sec('Spanning tree', 'BRIDGE-MIB', s.state?.read_at, EVERY.state, [['Root bridge', d.stp.is_root ? 'this switch' : d.stp.designated_root], ['Priority', String(d.stp.priority)],
        ['Blocked ports', (d.ports || []).filter(p => p.stp_state === 'blocking').map(p => p.name).join(', ') || 'none']]) : null,
      (d.poe || []).length ? sec('Power over Ethernet', 'POWER-ETHERNET-MIB', s.state?.read_at, EVERY.state, d.poe.map(b => ['Budget ' + b.group, N.poeMeter(b.consumption_w, b.power_w, b.threshold_pct)])) : null,
      sec('Management', 'SNMP and LLDP', d.public_checked_at || s.inventory?.read_at, 86400, [['SNMP', (d.profile || 'not read') + (d.public_community === 'open' ? ' · v2c "public" also open' : d.public_community === 'closed' ? ' · "public" closed' : ' · "public" not checked')]]));
    // Snapshots and compare.
    const ts = Array.isArray(snaps.data) ? snaps.data.slice().reverse() : [];
    const pick = new Set(ts.slice(0, 2).map(t => t));
    const list = mk('ul', 'plain nd-snaps');
    for (const t of ts.slice(0, 20)) {
      const li = mk('li');
      const lab = mk('label', 'inline');
      const box = mk('input');
      box.type = 'checkbox';
      box.checked = pick.has(t);
      box.addEventListener('change', () => { if (box.checked) pick.add(t); else pick.delete(t); });
      lab.append(box, ' ' + new Date(t).toLocaleString([], { weekday: 'short', day: 'numeric', month: 'short', hour: '2-digit', minute: '2-digit' }));
      li.append(lab);
      list.append(li);
    }
    const diffBox = mk('div');
    const cmp = mk('button', 'btn btn-primary', 'Compare selected');
    cmp.type = 'button';
    cmp.addEventListener('click', async () => {
      const sel = [...pick].sort();
      if (sel.length !== 2) return Feedback.error('Choose two snapshots to compare.');
      const [a, b] = sel.map(t => Math.floor(new Date(t).getTime() / 1000));
      const r = await get(`/api/v1/infra-devices/${esc(d.id)}/diff?from=${a}&to=${b}`);
      if (!r.ok) return Feedback.error('Those snapshots could not be compared.');
      diffBox.replaceChildren(card(cardHead(`Changes: ${new Date(r.data.from).toLocaleString()} › ${new Date(r.data.to).toLocaleString()}`, `${r.data.rows.length} changes · made on the device, not through Testudo`),
        r.data.rows.length ? N.diffRows(r.data.rows, '') : mk('p', 'muted', 'No difference.')));
    });
    const snapCard = card(cardHead('Snapshots', 'taken on every change, kept 90 days'), ts.length ? list : mk('p', 'muted', 'No snapshot yet: the first comes with the next configuration read.'), ts.length > 1 ? cmp : null);
    const grid = mk('div', 'nd-config');
    grid.append(conf, snapCard);
    body.append(note, grid, diffBox, findingsCard(c.findings));
  }

  // History: what changed between reads.
  // historyTab: named so it does not hide window.history, which every
  // replaceState of this file needs.
  async function historyTab(body, c) {
    const r = await get('/api/v1/infra-changes?days=30&device=' + esc(c.dev.id));
    const list = Array.isArray(r.data) ? r.data : [];
    const ul = mk('ul', 'plain nd-history');
    for (const ch of list.slice(0, 200)) {
      const li = mk('li');
      li.append(mk('span', 'mono muted', new Date(ch.time).toLocaleString([], { month: 'short', day: 'numeric', hour: '2-digit', minute: '2-digit' }) + '  '), mk('span', ch.severity === 'warning' ? 'warn' : '', ch.detail));
      ul.append(li);
    }
    const more = mk('a', '', 'All of it in Logs › Network devices');
    more.href = '#/logs?category=netdev&q=' + esc(nameOf(c.dev));
    body.append(card(cardHead('History', 'links, VLANs, neighbours and MACs, 30 days'), list.length ? ul : mk('p', 'muted', 'Nothing changed yet.'), more));
  }

  // ---- access points (from the controller)
  function radioCard(r) {
    const busy = r.utilisation_pct >= 50;
    const c = card(cardHead(r.band, '', mk('span', 'badge ' + (busy ? 'badge-warning' : 'badge-success'), busy ? 'Busy' : 'Normal')),
      kvTable([['Channel', String(r.channel)], ['Width', r.width_mhz ? r.width_mhz + ' MHz' : ''], ['Power', r.tx_power_dbm ? r.tx_power_dbm + ' dBm' : ''],
        ['Channel utilisation', (() => { const m = N.poeMeter(r.utilisation_pct, 100, 50); m.lastChild.textContent = r.utilisation_pct + ' %'; m.querySelector('.pm-track').setAttribute('aria-label', r.utilisation_pct + ' % channel utilisation'); return m; })()],
        ['Clients', String(r.clients)]]));
    return c;
  }
  async function apOverview(body, c) {
    const ap = c.ap;
    const radios = mk('div', 'nd-radios');
    for (const r of ap.radios || []) radios.append(radioCard(r));
    body.append(radios);
    // Wireless networks and where they arrive at Testudo.
    const vl = await get('/api/v1/vlans');
    const tv = Array.isArray(vl.data) ? vl.data : [];
    const unreachable = new Set(c.findings.filter(f => f.check === 'wlan-vlan-unreachable').map(f => f.subject.split('|')[1]));
    const t = mk('table', 'tbl');
    const hr = mk('tr');
    for (const x of ['Wireless network', 'Clients', 'VLAN on the AP', 'Arrives at Testudo', 'State']) hr.append(mk('th', '', x));
    const thead = mk('thead');
    thead.append(hr);
    const tb = mk('tbody');
    for (const w of ap.wlans || []) {
      const tr = mk('tr');
      const mine = tv.find(x => x.vid === w.vlan);
      const state = unreachable.has(w.ssid) ? mk('span', 'badge badge-warning', 'Goes nowhere') : w.vlan && !mine ? mk('span', 'badge', 'No Testudo interface') : mk('span', 'badge badge-success', 'Matches');
      const arrives = mine ? mk('span', 'mono', mine.device) : !w.vlan ? 'the access point\'s own network'
        : unreachable.has(w.ssid) ? 'not carried to the firewall' : 'reaches the firewall; no interface for VLAN ' + w.vlan;
      for (const cell of [w.ssid, String(w.clients), w.vlan ? N.vlanChip(w.vlan) : 'untagged', arrives, state]) {
        const td = mk('td'); if (cell instanceof Node) td.append(cell); else td.textContent = cell; tr.append(td);
      }
      tb.append(tr);
    }
    t.append(thead, tb);
    const wrap = mk('div', 'tbl-wrap');
    wrap.append(t);
    const up = ap.uplink || {};
    const sw = c.map.devices.find(n => n.id === up.switch_mac);
    const swLink = sw ? (() => { const a = mk('a', 'mono', sw.name + (up.switch_port ? ' · port ' + up.switch_port : '')); a.href = '#/live/netdev-device?id=' + esc(sw.id) + '&tab=ports'; return a; })() : up.switch_mac || '';
    const grid = mk('div', 'nd-config');
    grid.append(card(cardHead('Wireless networks', 'where each network\'s traffic lands in Testudo'), wrap),
      card(cardHead('Uplink', 'wired side'), kvTable([['Switch port', swLink], ['Link', up.speed_mbps ? N.speedWords(up.speed_mbps) + (up.full_duplex ? ' full' : ' half') : ''],
        ['Address', ap.ip], ['Firmware', ap.version]])));
    body.append(grid);
    await apClientsChart(body, ap);
  }
  async function apClientsChart(body, ap) {
    const range = Charts.range('netdev-ap');
    const panel = Charts.panel({ title: 'Clients over the day', unit: 'all radios', span: 12 });
    panel.el.querySelector('.chart-head')?.append(Charts.picker(range));
    body.append(panel.el);
    Charts.timeseries(panel, { range, series: [{ name: 'ap_clients', labels: { ap: ap.mac }, label: 'Clients' }] });
  }
  async function apRadios(body, c) {
    const radios = mk('div', 'nd-radios');
    for (const r of c.ap.radios || []) radios.append(radioCard(r));
    body.append(radios, mk('p', 'fp-note', 'As the controller reports them: ' + (c.ctl?.controller || '') + ', read ' + N.ago(c.ctl?.read_at) + '.'));
  }
  async function apClients(body, c) {
    const t = mk('table', 'tbl');
    const hr = mk('tr');
    for (const x of ['Wireless network', 'VLAN', 'Clients']) hr.append(mk('th', '', x));
    const thead = mk('thead');
    thead.append(hr);
    const tb = mk('tbody');
    for (const w of c.ap.wlans || []) {
      const tr = mk('tr');
      for (const cell of [w.ssid, w.vlan ? N.vlanChip(w.vlan) : 'untagged', String(w.clients)]) { const td = mk('td'); if (cell instanceof Node) td.append(cell); else td.textContent = cell; tr.append(td); }
      tb.append(tr);
    }
    t.append(thead, tb);
    body.append(card(cardHead('Clients', `${c.ap.clients} now, by wireless network`), t));
    await apClientsChart(body, c.ap);
  }

  async function needController(body) {
    const a = mk('a', 'btn', 'Add a controller');
    a.href = '#/wireless-controllers/new';
    body.append(card(cardHead('Radios and clients', ''), mk('p', 'muted', 'An access point says its radios, channels and clients only through its controller. Add the controller as an integration (read-only) and this page shows them.'), a));
  }

  // ---- the port page
  const portPane = document.querySelector('.pane[data-pane="netdev-port"]');
  async function renderPortPage() {
    const p = q();
    const id = p.get('id'), idx = p.get('port');
    if (!cur || cur.id !== id) cur = await loadDevice(id);
    if (!cur) return put(portPane, mk('p', 'err', 'This device is not known.'));
    const d = cur.dev;
    const ps = physical(d).sort(byPosition);
    // The port by ifIndex, or by its name (the topology's search links by name).
    const same = x => String(x.if_index) === String(idx) || x.name === idx;
    const i = ps.findIndex(same);
    const port = ps[i] || d.ports.find(same);
    if (!port) return put(portPane, mk('p', 'err', 'No such port.'));
    const t = document.getElementById('view-title');
    if (t) t.textContent = portLabel(port);
    const nav = mk('div', 'row nd-head');
    const link = (x, label) => { const a = mk('a', 'btn btn-sm', label); a.href = `#/live/netdev-port?id=${esc(d.id)}&port=${x.if_index}`; return a; };
    if (i > 0) nav.append(link(ps[i - 1], '‹ ' + ps[i - 1].name));
    if (i >= 0 && i < ps.length - 1) nav.append(link(ps[i + 1], ps[i + 1].name + ' ›'));
    const back = mk('a', 'btn btn-sm', 'Open ' + nameOf(d));
    back.href = '#/live/netdev-device?id=' + esc(d.id) + '&tab=ports';
    nav.append(mk('span', 'spacer'), back);
    const errorPorts = new Set(cur.findings.filter(f => ['errors-rising', 'half-duplex'].includes(f.check) && !f.intended).map(f => f.port));
    const fp = N.frontPanel(ps, { selected: port.if_index, errorPorts, onSelect: x => { location.hash = `#/live/netdev-port?id=${esc(d.id)}&port=${x.if_index}`; } });
    const body = mk('div', 'nd-port');
    put(portPane, nav, card(cardHead('Position on the device', nameOf(d)), fp.el), body);
    await portBody(body, d, port, true);
  }

  document.addEventListener('testudo:pane', e => {
    if (e.detail === 'netdev-devices') allDevices();
    if (e.detail === 'netdev-device') { cur = null; renderDevice(); }
    if (e.detail === 'netdev-port') renderPortPage();
  });
  // A link within a page (another tab, device or port) changes the
  // address; the page follows it.
  window.addEventListener('hashchange', () => {
    if (location.hash.startsWith('#/live/netdev-port') && portPane?.classList.contains('active')) renderPortPage();
    if (location.hash.startsWith('#/live/netdev-device?') && pane?.classList.contains('active')) {
      if (cur && cur.id !== q().get('id')) cur = null;
      renderDevice();
    }
    if (location.hash.startsWith('#/live/netdev-devices') && devPane?.classList.contains('active')) allDevices();
  });
})();
