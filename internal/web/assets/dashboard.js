// The dashboard's own parts:
//
//   - the attention strip, first on the page: only what is not fine, the
//     worst and longest-standing first, each with where it is, since when
//     and one thing to do; one quiet line when everything is fine. It is
//     worked out on every live push (app.js announces each) and from the
//     model's state, read every 10 seconds;
//   - status tiles of the firewall and the cluster, each opening its page;
//   - the tiles' order and visibility, kept per user on the server.
(function () {
  'use strict';
  const pane = document.querySelector('.pane[data-pane="dashboard"]');
  const card = document.querySelector('.kpi-card');
  if (!pane || !card) return;
  const json = async p => { try { const r = await fetch(p, { credentials: 'same-origin' }); return r.ok ? r.json() : null; } catch { return null; } };
  const mk = (tag, cls, text) => { const n = document.createElement(tag); if (cls) n.className = cls; if (text != null) n.textContent = text; return n; };
  const active = () => pane.classList.contains('active');

  // ---- what the model's side says, every 10 s ----
  let apply = null, cluster = null, rt = null, snap = null;
  const names = {};
  // nameOf finds an object's name for the strip, from a list fetched at
  // most once a minute and only when something of that kind needs it.
  async function nameOf(plural, id) {
    const n = names[plural];
    if (!n || Date.now() - n.at > 60000) {
      const list = await json('/api/v1/' + plural);
      names[plural] = { at: Date.now(), byId: Object.fromEntries((list || []).map(o => [o.id, o.name])) };
    }
    return names[plural].byId[id] || id.slice(0, 8);
  }

  // ---- the attention strip ----
  const SEV = { CRITICAL: 4, ERROR: 3, WARN: 2 };
  const strip = mk('section', 'card attention');
  strip.setAttribute('aria-label', 'Attention');
  strip.append(mk('h2', '', 'Attention'), mk('ul', 'att-list'));
  pane.prepend(strip);
  const list = strip.querySelector('.att-list');
  let lastItems = '';

  async function attention() {
    const items = [];
    let checks = 0;
    const add = (sev, what, href, since, action) => items.push({ sev, what, href, since, action });
    // A change that is live and rolls back unless confirmed.
    checks++;
    const p = apply?.pending;
    // It rolls back by itself, so it ranks with errors; its time is the deadline.
    if (p) add(3, `Change ${p.index} by ${p.actor} is live and not confirmed`, '#/changesets', p.deadline,
      { label: 'Confirm', run: () => fetch('/api/v1/apply/confirm', { method: 'POST', credentials: 'same-origin' }).then(refresh) });
    // The cluster.
    if (cluster?.enabled) {
      checks++;
      if (!cluster.quorum) add(4, 'The cluster has no majority; changes cannot be committed', '#/cluster-overview');
    }
    // Alerts: the three worst on their own, the rest as one line.
    checks++;
    // A subsystem's own alert is said once, by the subsystem line below.
    const subs = new Set((snap?.subsystems || []).filter(s => s.state !== 'ok').map(s => s.name));
    const alerts = (snap?.anomalies || []).filter(a => SEV[a.severity] && !subs.has((/^subsystem (\S+)/.exec(a.message) || [])[1]))
      .sort((a, b) => SEV[b.severity] - SEV[a.severity] || String(a.ts).localeCompare(String(b.ts)));
    for (const a of alerts.slice(0, 3)) add(SEV[a.severity], a.message, '#/live/alerts', a.ts);
    if (alerts.length > 3) add(SEV[alerts[3].severity], `${alerts.length - 3} more ${alerts.length === 4 ? 'alert' : 'alerts'}`, '#/live/alerts');
    // Subsystems that are not fine.
    checks++;
    for (const s of snap?.subsystems || []) {
      if (s.state === 'failed') add(3, `${s.name} has failed${s.last_err ? ': ' + s.last_err : ''}`, '#/live/health');
      else if (s.state === 'degraded') add(2, `${s.name} is degraded${s.last_err ? ': ' + s.last_err : ''}`, '#/live/health');
    }
    // Tunnels.
    const peers = (snap?.wireguard || []).flatMap(d => (d.peers || []).map(x => ({ ...x, dev: d.label || d.name })));
    if (peers.length) {
      checks++;
      for (const x of peers) if (SEV[x.severity] >= 3) add(SEV[x.severity], `Peer ${x.name || x.short} on ${x.dev}: handshake ${x.handshake}`, '#/live/wireguard');
    }
    if ((snap?.ipsec || []).length) {
      checks++;
      for (const x of snap.ipsec) if (x.state !== 'ESTABLISHED') add(3, `IPsec tunnel ${x.name} is ${(x.state || 'down').toLowerCase()}`, '#/live/wireguard');
    }
    // The connection table.
    const ct = snap?.conntrack;
    if (ct?.max) {
      checks++;
      const pct = Math.round(100 * (ct.count || 0) / ct.max);
      if (pct >= 80) add(pct >= 95 ? 4 : 3, `The connection table is ${pct} % full (${(ct.count || 0).toLocaleString()} of ${ct.max.toLocaleString()})`, '#/live/nat');
    }
    // Certificates, gateways, intelligence sources: the model's side.
    const certs = Object.entries(rt?.certificates || {});
    if (certs.length) {
      checks++;
      for (const [id, c] of certs) {
        if (c.error) add(3, `Certificate ${await nameOf('certificates', id)}: ${c.error}`, `#/certificates?open=${id}`);
        else if (c.days_left < 21) add(c.days_left < 7 ? 3 : 2, `Certificate ${await nameOf('certificates', id)} ${c.days_left < 0 ? 'has expired' : 'expires in ' + c.days_left + ' days'}`,
          `#/certificates?open=${id}`, c.not_after);
      }
    }
    const gws = Object.entries(rt?.routing?.gateways || {});
    if (gws.length) {
      checks++;
      for (const [id, g] of gws) if (g.down) add(3, `Gateway ${await nameOf('gateways', id)} is down`, `#/gateways?open=${id}`, g.since);
    }
    const intel = Object.entries(rt?.intel || {});
    if (intel.length) {
      checks++;
      for (const [id, x] of intel) if (x.error) add(2, `Intelligence source ${await nameOf('intel-sources', id)} fails: ${x.error}`, `#/intel-sources?open=${id}`);
    }

    // The worst first; of equal ones, the longest-standing.
    items.sort((a, b) => b.sev - a.sev || (a.since ? Date.parse(a.since) : Infinity) - (b.since ? Date.parse(b.since) : Infinity));
    const sig = JSON.stringify(items.map(i => [i.sev, i.what, i.href, i.since]));
    if (sig === lastItems) return paintTimes();
    lastItems = sig;
    strip.classList.toggle('fine', !items.length);
    if (!items.length) {
      const li = mk('li', 'att-fine');
      li.append(mk('span', 'att-led ok'), mk('span', '', `All ${checks} checks are fine.`));
      list.replaceChildren(li);
      return;
    }
    list.replaceChildren(...items.map(i => {
      const li = mk('li', 'att-item sev-' + i.sev);
      const what = mk('a', 'att-what', i.what);
      what.href = i.href;
      const since = mk('span', 'att-since');
      if (i.since) { since.dataset.since = i.since; since.title = TQ.absolute(i.since); }
      li.append(mk('span', 'att-led'), what, since);
      if (i.action) {
        const b = mk('button', 'att-act', i.action.label);
        b.type = 'button';
        b.addEventListener('click', i.action.run);
        li.append(b);
      }
      return li;
    }));
    paintTimes();
  }
  function paintTimes() {
    for (const s of list.querySelectorAll('[data-since]')) {
      const t = Date.parse(s.dataset.since);
      s.textContent = t > Date.now() ? TQ.ago(s.dataset.since) : 'since ' + TQ.ago(s.dataset.since).replace(' ago', '');
    }
  }

  // ---- status tiles ----
  const group = document.createElement('div');
  group.className = 'kpi-group';
  group.append(mk('div', 'kpi-group-label', 'Firewall and cluster'), Object.assign(mk('div', 'kpi-strip'), { id: 'kpi-status' }));
  card.querySelector('.kpi-group')?.before(group);
  const tilesEl = group.querySelector('#kpi-status');
  let editing = false;
  const tile = (label, value, sub, state, go) => {
    const t = mk('button', 'kpi-tile kpi-link' + (state ? ' ' + state : '') + (/^(0|0 %|none)$/.test(value) ? ' quiet' : ''));
    t.type = 'button';
    t.append(mk('div', 'kpi-label', label), mk('div', 'kpi-value', value), mk('div', 'kpi-sub', sub || ''));
    t.addEventListener('click', () => { if (!editing) go(); });
    return t;
  };
  // Every view has an address; a tile goes to it.
  const open = (tab, hash) => () => { location.hash = hash || '#/live/' + tab; };
  function tiles() {
    const out = [];
    const p = apply?.pending;
    out.push(tile('Pending change', p ? `#${p.index}` : 'none', p ? `by ${p.actor}, waits for confirmation` : 'nothing waits for confirmation',
      p ? 'warn' : '', open('changes', '#/changesets')));
    if (cluster?.enabled) {
      const m = cluster.members || [];
      out.push(tile('Cluster', cluster.quorum ? `${m.length} members` : 'no majority', cluster.leader ? `led by ${cluster.leader}` : '',
        cluster.quorum ? '' : 'bad', open('cluster', '#/cluster-overview')));
    }
    const wg = snap?.wireguard || [], ipsec = snap?.ipsec || [];
    const peers = wg.flatMap(d => d.peers || []);
    const stale = peers.filter(x => x.severity && x.severity !== 'OK' && x.severity !== 'INFO').length;
    if (peers.length || ipsec.length) {
      out.push(tile('Tunnels', `${peers.length - stale + ipsec.filter(s => s.state === 'ESTABLISHED').length}/${peers.length + ipsec.length}`,
        stale ? `${stale} WireGuard peers without a recent handshake` : 'up', stale ? 'warn' : '', open('wireguard')));
    }
    const ct = snap?.conntrack;
    if (ct?.max) {
      const pct = Math.round(100 * (ct.count || 0) / ct.max);
      out.push(tile('Connection table', `${pct} %`, `${(ct.count || 0).toLocaleString()} of ${ct.max.toLocaleString()}`,
        pct > 80 ? 'bad' : pct > 60 ? 'warn' : '', open('nat')));
    }
    tilesEl.replaceChildren(...out);
    arrange();
  }

  // ---- the user's tiles: order and visibility, on the server ----
  const labelOf = t => t.querySelector('.kpi-label')?.textContent.replace(/[↑↓]/g, '').trim() || '';
  const layout = () => ({ hidden: [], order: [], ...(Prefs.get('dashboard:tiles') || {}) });
  const saveLayout = p => Prefs.set('dashboard:tiles', p);
  function arrange() {
    const p = layout();
    for (const t of card.querySelectorAll('.kpi-tile')) {
      const l = labelOf(t);
      t.hidden = !editing && p.hidden.includes(l);
      t.classList.toggle('kpi-hidden', editing && p.hidden.includes(l));
      const i = p.order.indexOf(l);
      t.style.order = i < 0 ? 1000 : String(i);
      t.querySelector('.kpi-tools')?.remove();
      if (!editing) continue;
      const tools = mk('span', 'kpi-tools');
      const b = (text, label, fn) => {
        const x = mk('button', '', text);
        x.type = 'button';
        x.setAttribute('aria-label', `${label} ${l}`);
        x.addEventListener('click', e => { e.stopPropagation(); fn(); });
        return x;
      };
      tools.append(b('←', 'Move earlier', () => move(t, -1)), b('→', 'Move later', () => move(t, 1)),
        b(p.hidden.includes(l) ? 'Show' : 'Hide', p.hidden.includes(l) ? 'Show' : 'Hide', () => {
          const q = layout();
          q.hidden = q.hidden.includes(l) ? q.hidden.filter(x => x !== l) : [...q.hidden, l];
          saveLayout(q);
          arrange();
        }));
      t.append(tools);
    }
  }
  function move(t, by) {
    const labels = [...t.parentElement.querySelectorAll('.kpi-tile')].sort((a, b) => (+a.style.order || 0) - (+b.style.order || 0)).map(labelOf);
    const i = labels.indexOf(labelOf(t)), j = i + by;
    if (j < 0 || j >= labels.length) return;
    [labels[i], labels[j]] = [labels[j], labels[i]];
    const p = layout();
    p.order = [...labels, ...p.order.filter(l => !labels.includes(l))];
    saveLayout(p);
    arrange();
  }
  const edit = mk('button', 'kpi-edit', 'Arrange tiles');
  edit.type = 'button';
  edit.setAttribute('aria-pressed', 'false');
  edit.addEventListener('click', () => {
    editing = !editing;
    edit.textContent = editing ? 'Done' : 'Arrange tiles';
    edit.setAttribute('aria-pressed', String(editing));
    card.classList.toggle('kpi-editing', editing);
    arrange();
  });
  card.querySelector('h2')?.append(' ', edit);
  // app.js rebuilds its tiles on every push; arrange them again after.
  let queued = false;
  const watch = () => obs.observe(card, { childList: true, subtree: true });
  const obs = new MutationObserver(() => {
    if (queued) return;
    queued = true;
    requestAnimationFrame(() => { obs.disconnect(); arrange(); watch(); queued = false; });
  });
  watch();
  Prefs.load().then(arrange);

  // ---- the most active: each row opens the list it came from, filtered ----
  const tops = mk('section', 'card dash-tops');
  tops.setAttribute('aria-label', 'Most active');
  tops.append(mk('h2', '', 'Most active'), mk('div', 'top-grid'));
  strip.after(tops);
  const topList = (key, title, unit, href) => {
    const box = mk('div', 'top-list');
    box.dataset.top = key;
    const h = mk('h3');
    const a = mk('a', '', title);
    a.href = href;
    h.append(a, mk('span', 'muted', ' ' + unit));
    box.append(h, mk('ol'));
    tops.querySelector('.top-grid').append(box);
    return box.querySelector('ol');
  };
  const lists = {
    talkers: topList('talkers', 'Talkers', 'bytes', '#/live/talkers'),
    blocked: topList('blocked', 'Blocked sources', 'logged drops', '#/live/firewall'),
    rules: topList('rules', 'Rules by hits', 'packets', '#/filter-rules'),
  };
  const fill = (ol, rows, empty) => {
    if (!rows.length) { const li = mk('li', 'top-empty'); li.append(Empty.node(empty, { compact: true })); ol.replaceChildren(li); return; }
    ol.replaceChildren(...rows.slice(0, 5).map(r => {
      const li = mk('li');
      const a = mk('a', '', r.name);
      a.href = r.href;
      li.append(a, mk('span', 'top-val', r.value));
      return li;
    }));
  };
  function topsPaint() {
    fill(lists.talkers, (snap?.top_hosts || []).map(h => ({ name: h.dns && h.dns !== h.host ? h.dns : h.host,
      href: '#/live/flows?q=' + encodeURIComponent('addr:' + h.host), value: TQ.bytes(h.bytes || 0) })), 'traffic.hosts');
    const blocked = new Map();
    for (const r of snap?.firewall_log || []) if (/drop|reject/i.test(r.action || '')) blocked.set(r.src, (blocked.get(r.src) || 0) + 1);
    fill(lists.blocked, [...blocked].sort((a, b) => b[1] - a[1]).map(([ip, n]) => ({ name: ip,
      href: '#/live/firewall?q=' + encodeURIComponent('src:' + ip), value: n.toLocaleString() })), 'firewall.dropped');
    fill(lists.rules, (snap?.model_rules || []).filter(r => r.packets > 0).sort((a, b) => b.packets - a.packets)
      .map(r => ({ name: r.name, href: '#/filter-rules/' + r.id, value: Number(r.packets).toLocaleString() })), 'firewall.hits');
  }

  // ---- layouts by role, kept for the user ----
  // A layout says which parts show; the attention strip always does.
  const LAYOUTS = {
    netops: { label: 'Network operations', charts: ['throughput', 'latency', 'conntrack', 'drops'], tops: ['talkers'], hide: [] },
    security: { label: 'Security', charts: ['drops', 'conntrack', 'throughput'], tops: ['blocked', 'rules'], hide: ['grade', 'links', 'probes', 'dns'] },
    overview: { label: 'Overview', charts: ['throughput', 'latency'], tops: [], hide: ['tiles', 'links', 'probes', 'dns'] },
  };
  const part = name => ({
    grade: pane.querySelector('.grade-card'), tiles: card, links: pane.querySelector('.card-grid'),
    probes: document.getElementById('targets-body')?.closest('.card'), dns: document.getElementById('dns-body')?.closest('.card'),
  })[name];
  const layoutPick = mk('select', 'layout-pick');
  layoutPick.setAttribute('aria-label', 'Dashboard layout');
  for (const [k, v] of Object.entries(LAYOUTS)) { const o = mk('option', '', v.label); o.value = k; layoutPick.append(o); }
  const reset = mk('button', 'kpi-edit', 'Reset to default');
  reset.type = 'button';
  reset.addEventListener('click', () => { Prefs.set('dashboard:layout', undefined); Prefs.set('dashboard:tiles', undefined); applyLayout(); arrange(); });
  layoutPick.addEventListener('change', () => { Prefs.set('dashboard:layout', layoutPick.value); applyLayout(); });
  const tools = mk('div', 'card-tools');
  tools.append(layoutPick, reset);
  const head = mk('div', 'card-head');
  strip.querySelector('h2').replaceWith(head);
  head.append(mk('h2', '', 'Attention'), tools);
  function applyLayout() {
    const k = LAYOUTS[Prefs.get('dashboard:layout')] ? Prefs.get('dashboard:layout') : 'netops';
    const l = LAYOUTS[k];
    layoutPick.value = k;
    for (const name of ['grade', 'tiles', 'links', 'probes', 'dns']) { const el = part(name); if (el) el.hidden = l.hide.includes(name); }
    for (const p of pane.querySelectorAll('.chart-panel')) p.hidden = !l.charts.includes(p.dataset.chart);
    for (const b of tops.querySelectorAll('.top-list')) b.hidden = !l.tops.includes(b.dataset.top);
    tops.hidden = !l.tops.length;
  }
  Prefs.load().then(applyLayout);
  // The charts arrive after this script; apply the layout to them too.
  new MutationObserver(() => applyLayout()).observe(pane, { childList: true });

  // ---- feeding it ----
  async function refresh() {
    [apply, cluster, rt] = await Promise.all([json('/api/v1/apply'), json('/api/v1/cluster'), json('/api/v1/runtime')]);
    if (active()) { tiles(); attention(); }
  }
  document.addEventListener('testudo:snapshot', e => {
    snap = e.detail;
    if (active()) { tiles(); attention(); topsPaint(); }
  });
  refresh();
  setInterval(() => { if (active()) refresh(); }, 10000);
  setInterval(() => { if (active()) paintTimes(); }, 15000);
  document.querySelector('.tab[data-tab="dashboard"]')?.addEventListener('click', () => setTimeout(refresh, 50));
})();
