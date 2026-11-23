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

  const BUILD = { traffic, 'sessions-overview': sessions };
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
