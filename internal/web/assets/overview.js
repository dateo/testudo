// The Overview of each area (docs/webui-concept-4.md §4): a range picker,
// then the charts that answer the area's questions, from the chart module
// (chart.js). An Overview is built when its view first shows and follows
// the live stream while it shows.
(function () {
  'use strict';
  const mk = (tag, cls, text) => { const n = document.createElement(tag); if (cls) n.className = cls; if (text != null) n.textContent = text; return n; };
  const built = {};
  const live = {}; // view -> function painting from a snapshot

  // A grid of panels under a heading with the range picker.
  function frame(view, title, range) {
    const pane = document.querySelector(`.pane[data-pane="${view}"]`);
    const card = mk('section', 'card overview');
    const head = mk('div', 'card-head');
    const tools = mk('div', 'card-tools');
    if (range) tools.append(Charts.picker(range));
    head.append(mk('h2', '', title), tools);
    const grid = mk('div', 'chart-grid');
    card.append(head, grid);
    pane.append(card);
    return grid;
  }

  // Interfaces that carry what the uplinks carry again (containers).
  const counted = l => !/^(lo|docker|br-|veth|virbr|cni|flannel|cilium|kube)/.test(l);

  // ---- Traffic ----
  function traffic() {
    const range = Charts.range('traffic');
    const grid = frame('traffic', 'Traffic', range);
    const rx = Charts.panel({ id: 'traffic-rx', title: 'Received by interface', unit: 'bit/s', href: '#/interfaces' });
    const tx = Charts.panel({ id: 'traffic-tx', title: 'Sent by interface', unit: 'bit/s', href: '#/interfaces' });
    const proto = Charts.panel({ id: 'traffic-proto', title: 'Protocol mix', unit: 'bytes, flows now', href: '#/live/flows' });
    const hosts = Charts.panel({ id: 'traffic-hosts', title: 'Top talkers', unit: 'bytes, flows now', href: '#/live/talkers' });
    const svcs = Charts.panel({ id: 'traffic-services', title: 'Top services', unit: 'bytes, flows now', href: '#/live/talkers' });
    const where = mk('div', 'chart-panel chart-link');
    const a = mk('a', '', 'Where it goes: the Sankey of zones, services and destinations');
    a.href = '#/live/flows';
    where.append(mk('h3', '', 'Paths'), mk('p', 'muted', 'Who talks to whom, weighted by bytes or sessions, with each path a filter of the flow table.'), a);
    grid.append(rx.el, tx.el, proto.el, hosts.el, svcs.el, where);
    const perIface = name => ({ name, perLabel: true, pick: ls => ls.filter(l => counted(l.label)) });
    Charts.timeseries(rx, { range, series: [perIface('throughput_rx')], fmt: v => TQ.bits(v), stacked: true });
    Charts.timeseries(tx, { range, series: [perIface('throughput_tx')], fmt: v => TQ.bits(v), stacked: true });
    live.traffic = s => {
      const byProto = new Map();
      for (const f of s.flows || []) byProto.set(f.proto || '?', (byProto.get(f.proto || '?') || 0) + (f.bytes || 0));
      Charts.bars(proto, [...byProto].map(([p, v]) => ({ label: p.toUpperCase(), value: v, href: '#/live/flows?q=' + encodeURIComponent('proto:' + p) })),
        { fmt: v => TQ.bytes(v), emptyKey: 'traffic.hosts' });
      Charts.bars(hosts, (s.top_hosts || []).map(h => ({ label: h.dns && h.dns !== h.host ? h.dns : h.host, title: h.host, value: h.bytes,
        href: '#/live/flows?q=' + encodeURIComponent('addr:' + h.host) })), { fmt: v => TQ.bytes(v), emptyKey: 'traffic.hosts' });
      Charts.bars(svcs, (s.top_services || []).map(x => ({ label: x.service || `${x.proto}/${x.port}`, value: x.bytes,
        href: '#/live/flows?q=' + encodeURIComponent(`port:${x.port}`) })), { fmt: v => TQ.bytes(v), emptyKey: 'traffic.services' });
    };
  }

  // ---- Sessions ----
  function sessions() {
    const range = Charts.range('sessions');
    const grid = frame('sessions-overview', 'Sessions', range);
    const now = Charts.panel({ id: 'sessions-table', title: 'Connection table now', href: '#/live/sessions' });
    const count = Charts.panel({ id: 'sessions-count', title: 'Concurrent sessions', unit: 'sessions' });
    const pct = Charts.panel({ id: 'sessions-pct', title: 'Table use', unit: '% of its limit' });
    const states = Charts.panel({ id: 'sessions-states', title: 'By state', unit: 'sessions shown now', href: '#/live/sessions' });
    const protos = Charts.panel({ id: 'sessions-protos', title: 'By protocol', unit: 'sessions shown now', href: '#/live/sessions' });
    grid.append(now.el, count.el, pct.el, states.el, protos.el);
    Charts.timeseries(count, { range, series: [{ name: 'conntrack', label: 'sessions' }], fmt: v => Math.round(v).toLocaleString() });
    Charts.timeseries(pct, { range, series: [{ name: 'conntrack_pct', label: 'in use' }], fmt: v => v.toFixed(v < 10 ? 1 : 0) + ' %' });
    live['sessions-overview'] = s => {
      const ct = s.conntrack || {};
      Charts.gauge(now, ct.count || 0, ct.max || 0, { what: 'sessions' });
      const by = key => { const m = new Map(); for (const f of ct.flows || []) { const k = f[key] || '?'; m.set(k, (m.get(k) || 0) + 1); } return m; };
      const shown = (ct.flows || []).length;
      // Counted but not listed: the node may not read the table's rows.
      const emptyKey = !shown && ct.count ? 'traffic.unlisted' : 'traffic.connections';
      Charts.bars(states, [...by('state')].map(([k, v]) => ({ label: k, value: v, href: '#/live/sessions?q=' + encodeURIComponent('state:' + k) })), { emptyKey });
      Charts.bars(protos, [...by('proto')].map(([k, v]) => ({ label: k.toUpperCase(), value: v, href: '#/live/sessions?q=' + encodeURIComponent('proto:' + k) })), { emptyKey });
      if (shown && shown < (ct.count || 0)) states.note.textContent = `Of the ${shown.toLocaleString()} sessions the table view holds; ${(ct.count || 0).toLocaleString()} in all.`;
    };
  }

  // ---- Firewall rules ----
  // What the rule base does: packets the rules and the default drop log,
  // by verdict over time; who knocks and where; which rules carry the
  // traffic and which never match.
  function firewall() {
    const range = Charts.range('firewall');
    const grid = frame('firewall-overview', 'Firewall rules', range);
    const verdicts = Charts.panel({ id: 'fw-verdicts', title: 'Logged packets by verdict', unit: 'packets/s', href: '#/live/logs' });
    const drops = Charts.panel({ id: 'fw-drops', title: 'Dropped by the firewall', unit: 'packets/s, all rules' });
    const sources = Charts.panel({ id: 'fw-sources', title: 'Top blocked sources', unit: 'logged packets', href: '#/live/logs' });
    const ports = Charts.panel({ id: 'fw-ports', title: 'Top blocked ports', unit: 'logged packets', href: '#/live/logs' });
    const hits = Charts.panel({ id: 'fw-rules', title: 'Rules by hits', unit: 'packets since the rules were loaded', href: '#/filter-rules' });
    const never = Charts.panel({ id: 'fw-never', title: 'Never matched', href: '#/filter-rules?q=' + encodeURIComponent('hits:0') });
    grid.append(verdicts.el, drops.el, sources.el, ports.el, hits.el, never.el);
    const VERDICT = { accept: 'allowed', drop: 'dropped', reject: 'rejected' };
    Charts.timeseries(verdicts, { range, fetch: Charts.logLines('traffic', '', 'action', v => VERDICT[v] || v), fmt: v => (v >= 10 ? Math.round(v) : v.toFixed(2)) + ' /s',
      stacked: true, colors: ['--accent', '--accent-red', '--accent-orange'],
      note: 'Only rules that log, and the default drop when its logging is on.' });
    Charts.timeseries(drops, { range, series: [{ name: 'drops', label: 'dropped' }], fmt: v => (v >= 100 ? Math.round(v) : v.toFixed(1)) + ' /s' });
    const blocked = 'action:drop,reject';
    const logs = q => '#/live/logs?q=' + encodeURIComponent(q);
    Charts.top(sources, { range, category: 'traffic', q: blocked, field: 'src', href: v => logs(`src:${v}`), emptyKey: 'firewall.dropped' });
    Charts.top(ports, { range, category: 'traffic', q: blocked, field: 'dport', label: v => 'port ' + v, href: v => logs(`dport:${v}`), emptyKey: 'firewall.dropped' });
    // Hits come from the kernel's counters, by rule.
    (async () => {
      const [rt, rules] = await Promise.all([fetch('/api/v1/runtime').then(r => r.ok ? r.json() : {}), fetch('/api/v1/filter-rules').then(r => r.ok ? r.json() : [])]);
      const counters = rt.counters || {};
      const on = (rules || []).filter(r => r.enabled);
      Charts.bars(hits, on.map(r => ({ label: r.name, value: counters[r.id]?.packets || 0, href: '#/filter-rules/' + r.id })), { emptyKey: 'firewall.hits' });
      const idle = on.filter(r => !(counters[r.id]?.packets));
      if (rt.counters_error || !rt.counters) Charts.empty(never, 'firewall.kernel');
      else Charts.tile(never, idle.length, idle.length === 1 ? 'enabled rule has not matched since the rules were loaded' : 'enabled rules have not matched since the rules were loaded',
        '#/filter-rules?q=' + encodeURIComponent('hits:0'));
    })();
  }

  const age = s => s == null || s < 0 ? 'never' : s < 90 ? `${Math.round(s)} s ago` : s < 5400 ? `${Math.round(s / 60)} min ago` : `${Math.round(s / 3600)} h ago`;

  // ---- VPN ----
  function vpn() {
    const range = Charts.range('vpn');
    const grid = frame('vpn-overview', 'VPN', range);
    const tunnels = Charts.panel({ id: 'vpn-tunnels', title: 'Tunnels', href: '#/wg-tunnels' });
    const online = Charts.panel({ id: 'vpn-online', title: 'Peers online', href: '#/wg-peers' });
    const peers = Charts.panel({ id: 'vpn-peers', title: 'Peers', href: '#/wg-peers' });
    const rx = Charts.panel({ id: 'vpn-rx', title: 'Received per tunnel', unit: 'bit/s' });
    const tx = Charts.panel({ id: 'vpn-tx', title: 'Sent per tunnel', unit: 'bit/s' });
    const hs = Charts.panel({ id: 'vpn-handshakes', title: 'Last handshake', unit: 'seconds ago, the stalest first', href: '#/wg-peers' });
    grid.append(tunnels.el, online.el, peers.el, rx.el, tx.el, hs.el);
    const wgNames = () => new Set((window.liveSnap?.wireguard || []).map(d => d.name));
    const perTunnel = name => ({ name, perLabel: true, pick: ls => { const n = wgNames(); return ls.filter(l => n.has(l.label) || /^(wg|tun)/.test(l.label)); } });
    Charts.timeseries(rx, { range, series: [perTunnel('throughput_rx')], fmt: v => TQ.bits(v), stacked: true });
    Charts.timeseries(tx, { range, series: [perTunnel('throughput_tx')], fmt: v => TQ.bits(v), stacked: true });
    const SEV = { OK: 'ok', WARN: 'warn', ERROR: 'bad', CRITICAL: 'bad' };
    live['vpn-overview'] = s => {
      const devs = s.wireguard || [];
      // A wg device the node may not read is not "no tunnel".
      const none = !devs.length && (s.ifaces || []).some(i => /^wg/.test(i.name)) ? 'vpn.unreadable' : 'vpn.none';
      const allPeers = devs.flatMap(d => (d.peers || []).map(p => ({ ...p, dev: d.name })));
      Charts.grid(tunnels, devs.map(d => ({ label: d.label || d.name, state: !d.up ? 'off' : (d.peers || []).some(p => SEV[p.severity] === 'bad') ? 'warn' : 'ok',
        text: `${d.up ? 'up' : 'down'}${d.listen_port ? ' · port ' + d.listen_port : ''} · ${(d.peers || []).length} peers`, href: '#/wg-tunnels?q=' + encodeURIComponent('device:' + d.name) })), { emptyKey: none });
      Charts.grid(peers, allPeers.map(p => ({ label: p.name || p.short, state: p.configured_only ? 'off' : SEV[p.severity] || 'ok',
        text: `${p.dev} · ${p.handshake_age_s > 0 ? 'handshake ' + age(p.handshake_age_s) : 'no handshake'}${p.endpoint ? ' · ' + p.endpoint : ''}` })), { emptyKey: none });
      const up = allPeers.filter(p => p.handshake_age_s > 0 && p.handshake_age_s < 180).length;
      if (allPeers.length) Charts.tile(online, up, `of ${allPeers.length} peers shook hands in the last three minutes`, '#/wg-peers');
      else Charts.empty(online, none);
      Charts.bars(hs, allPeers.filter(p => p.handshake_age_s > 0).map(p => ({ label: p.name || p.short, value: p.handshake_age_s, text: age(p.handshake_age_s) })),
        { emptyKey: none, fmt: v => age(v) });
    };
  }

  // ---- Interfaces ----
  const shown = n => !/^(lo|veth|docker|br-|virbr|cni|flannel|cilium|kube)/.test(n);
  function ifaces() {
    const range = Charts.range('ifaces');
    const grid = frame('ifaces-overview', 'Interfaces', range);
    const ports = Charts.panel({ id: 'if-ports', title: 'Ports', href: '#/interfaces' });
    const rx = Charts.panel({ id: 'if-rx', title: 'In per interface', unit: 'bit/s' });
    const tx = Charts.panel({ id: 'if-tx', title: 'Out per interface', unit: 'bit/s' });
    const errs = Charts.panel({ id: 'if-errors', title: 'Errors and drops', unit: 'since each came up' });
    grid.append(ports.el, rx.el, tx.el, errs.el);
    const per = name => ({ name, perLabel: true, pick: ls => ls.filter(l => shown(l.label)) });
    Charts.timeseries(rx, { range, series: [per('throughput_rx')], fmt: v => TQ.bits(v), stacked: true });
    Charts.timeseries(tx, { range, series: [per('throughput_tx')], fmt: v => TQ.bits(v), stacked: true });
    live['ifaces-overview'] = s => {
      const list = (s.ifaces || []).filter(i => shown(i.name));
      Charts.grid(ports, list.map(i => ({ label: i.name, state: !i.up ? 'off' : !i.running ? 'bad' : (i.rx_errors + i.tx_errors) > 0 ? 'warn' : 'ok',
        text: [!i.up ? 'down' : !i.running ? 'no link' : i.speed_mbps > 0 ? `${i.speed_mbps >= 1000 ? i.speed_mbps / 1000 + ' Gbit/s' : i.speed_mbps + ' Mbit/s'}` : 'up',
          (i.addrs || []).filter(a => !a.startsWith('fe80')).slice(0, 2).join(', ')].filter(Boolean).join(' · '),
        href: '#/interfaces?q=' + encodeURIComponent('device:' + i.name) })));
      Charts.bars(errs, list.map(i => ({ label: i.name, value: (i.rx_errors || 0) + (i.tx_errors || 0) + (i.rx_dropped || 0) + (i.tx_dropped || 0),
        title: `${i.name}: ${i.rx_errors || 0}/${i.tx_errors || 0} errors in/out, ${i.rx_dropped || 0}/${i.tx_dropped || 0} dropped in/out` })), { emptyKey: 'interfaces.clean' });
    };
  }

  const json = async u => { try { const r = await fetch(u, { credentials: 'same-origin' }); return r.ok ? r.json() : null; } catch { return null; } };
  const count = (rows, key) => { const m = new Map(); for (const r of rows) { const k = key(r) || '?'; m.set(k, (m.get(k) || 0) + 1); } return [...m]; };

  // ---- Routing ----
  // Gateways and BGP sessions from the node's runtime, routes in the
  // kernel by where they come from.
  function routing() {
    const grid = frame('routing-overview', 'Routing');
    const gws = Charts.panel({ id: 'rt-gateways', title: 'Gateways', href: '#/gateways' });
    const bgp = Charts.panel({ id: 'rt-bgp', title: 'BGP sessions', href: '#/bgp-neighbors' });
    const by = Charts.panel({ id: 'rt-protos', title: 'Routes in the kernel', unit: 'by where they come from', href: '#/live/kroutes' });
    const fams = Charts.panel({ id: 'rt-families', title: 'Routes by family', href: '#/live/kroutes' });
    grid.append(gws.el, bgp.el, by.el, fams.el);
    const refresh = async () => {
      const [rt, list] = await Promise.all([json('/api/v1/runtime'), json('/api/v1/gateways')]);
      const status = rt?.routing?.gateways || {};
      Charts.grid(gws, (list || []).map(g => { const st = status[g.id]; return { label: g.name, state: !g.enabled ? 'off' : !st ? 'off' : st.down ? 'bad' : 'ok',
        text: [g.address, st ? (st.down ? 'down' : 'up') + (st.since ? ' since ' + TQ.ago(st.since).replace(' ago', '') : '') : 'not watched', st?.error].filter(Boolean).join(' · '),
        href: '#/gateways/' + g.id }; }), { emptyKey: 'routing.nogateway' });
      const sessions = Object.entries(rt?.routing?.bgp || {});
      if (rt?.routing?.daemon === false || !rt?.routing) Charts.empty(bgp, 'routing.nofrr');
      else Charts.grid(bgp, sessions.map(([addr, s]) => ({ label: addr, state: s.state === 'Established' ? 'ok' : 'bad',
        text: `${s.state}${s.state === 'Established' ? ` · ${s.received} prefixes · ${s.uptime}` : ''}` })), { emptyKey: 'routing.nobgp' });
    };
    live['routing-overview'] = s => {
      const routes = s.routes || [];
      Charts.bars(by, count(routes, r => r.proto).map(([k, v]) => ({ label: k, value: v, href: '#/live/kroutes?q=' + encodeURIComponent('proto:' + k) })), { emptyKey: 'firewall.routes' });
      Charts.bars(fams, count(routes, r => r.family).map(([k, v]) => ({ label: k, value: v })), { emptyKey: 'firewall.routes' });
      if (Date.now() - (routing.at || 0) > 10e3) { routing.at = Date.now(); refresh(); }
    };
  }

  // ---- Devices ----
  // What is on the network: by vendor and by interface, and how much of
  // it the model knows as hosts.
  function devices() {
    const grid = frame('devices-overview', 'Devices');
    const managed = Charts.panel({ id: 'dev-managed', title: 'Known as hosts', href: '#/live/devices' });
    const vendors = Charts.panel({ id: 'dev-vendors', title: 'By vendor', href: '#/live/devices' });
    const where = Charts.panel({ id: 'dev-ifaces', title: 'By interface', href: '#/live/devices' });
    const types = Charts.panel({ id: 'dev-types', title: 'By kind', href: '#/live/devices' });
    grid.append(managed.el, vendors.el, where.el, types.el);
    live['devices-overview'] = s => {
      const list = s.devices || [];
      if (!list.length) return Charts.empty(managed, 'inventory.devices');
      const known = list.filter(d => window.hostFor?.(d.ip, d.mac)).length;
      Charts.tile(managed, `${known} of ${list.length}`, 'devices seen are hosts of the model; make hosts of the others under Devices', '#/live/devices');
      const devs = q => '#/live/devices?q=' + encodeURIComponent(q);
      Charts.bars(vendors, count(list, d => d.vendor || (d.mac_type === 'randomized' ? 'randomized MAC' : 'unknown')).map(([k, v]) => ({ label: k, value: v, href: devs(`vendor:"${k}"`) })));
      Charts.bars(where, count(list, d => d.iface).map(([k, v]) => ({ label: k, value: v })));
      Charts.bars(types, count(list, d => d.device_type || 'not told').map(([k, v]) => ({ label: k, value: v })));
    };
  }

  // ---- Health ----
  function health() {
    const grid = frame('health-overview', 'Health');
    const subs = Charts.panel({ id: 'hl-subsystems', title: 'Subsystems', href: '#/live/health' });
    const store = Charts.panel({ id: 'hl-logs', title: 'Log store', unit: 'on disk', href: '#/live/logs?cat=history' });
    grid.append(subs.el, store.el);
    const STATE = { ok: 'ok', degraded: 'warn', failed: 'bad', unprivileged: 'off' };
    live['health-overview'] = s => {
      Charts.grid(subs, (s.subsystems || []).map(x => ({ label: x.name, state: STATE[x.state] || 'warn',
        text: [x.state, x.restarts ? `${x.restarts} restarts` : '', x.last_err].filter(Boolean).join(' · ') })), { emptyKey: 'status.subsystems' });
      if (Date.now() - (health.at || 0) > 30e3) {
        health.at = Date.now();
        json('/api/v1/logs/stats').then(st => Charts.bars(store, (st || []).map(c => ({ label: c.category, value: c.bytes,
          text: `${TQ.bytes(c.bytes)} · ${c.days} ${c.days === 1 ? 'day' : 'days'}${c.dropped ? ` · ${c.dropped} dropped` : ''}` })), { fmt: v => TQ.bytes(v) }));
      }
    };
  }

  const BUILD = { traffic, 'sessions-overview': sessions, 'firewall-overview': firewall, 'vpn-overview': vpn, 'ifaces-overview': ifaces,
    'routing-overview': routing, 'devices-overview': devices, 'health-overview': health };
  function show(view) {
    if (!BUILD[view]) return;
    if (!built[view]) { built[view] = true; BUILD[view](); }
    if (window.liveSnap && live[view]) live[view](window.liveSnap);
  }
  document.addEventListener('testudo:pane', e => show(e.detail));
  // Live parts follow the stream while their view shows, at most every
  // two seconds.
  let last = 0;
  document.addEventListener('testudo:snapshot', e => {
    const view = document.querySelector('.pane.active')?.dataset.pane;
    if (!live[view] || Date.now() - last < 2000) return;
    last = Date.now();
    live[view](e.detail);
  });
})();
