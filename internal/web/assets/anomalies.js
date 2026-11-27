// Anomalies (docs/design/dashboards/Anomaly.dc.html, ADR O2 and O3): the
// list grouped by state (Open, Seen, Expected) and the inspector in the
// SideSheet: the chart against the usual range, the likely cause with
// "Expected: caused by #N" and "Not caused by this", top contributors,
// context, the decisions taken (each can be undone) and "Useful" /
// "Noise". Everything comes from /api/v1/anomalies; a decision is a POST
// that the server audits.
(function () {
  'use strict';
  const pane = document.querySelector('.pane[data-pane="anomalies"]');
  if (!pane) return;
  const mk = (tag, cls, text) => { const n = document.createElement(tag); if (cls) n.className = cls; if (text != null) n.textContent = text; return n; };
  const NS = 'http://www.w3.org/2000/svg';
  const icon = name => {
    const s = document.createElementNS(NS, 'svg');
    s.setAttribute('class', 'i'); s.setAttribute('aria-hidden', 'true');
    const u = document.createElementNS(NS, 'use');
    u.setAttribute('href', '/static/vendor/lucide/sprite.svg#' + name);
    s.append(u);
    return s;
  };
  const SEV = { warn: ['badge-warning', 'triangle-alert', 'Warning'], error: ['badge-danger', 'circle-alert', 'High'], critical: ['badge-danger badge-strong', 'circle-x', 'Critical'] };
  const STATES = [['open', 'Open'], ['seen', 'Seen'], ['expected', 'Expected']];
  const hhmm = t => new Date(t).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit', hourCycle: 'h23' });
  const dur = ms => { const m = Math.max(1, Math.round(ms / 60000)); return m < 60 ? `${m} min` : `${Math.floor(m / 60)} h${m % 60 ? ' ' + (m % 60) + ' min' : ''}`; };
  const getJSON = async url => { const r = await fetch(url, { credentials: 'same-origin' }); if (r.status === 401) window.toLogin?.(); if (!r.ok) throw new Error(await r.text() || `The server answered ${r.status}`); return r.json(); };

  const q = () => new URLSearchParams(location.hash.split('?')[1] || '');
  function setQuery(ch) {
    const [path, search = ''] = location.hash.split('?');
    const p = new URLSearchParams(search);
    for (const [k, v] of Object.entries(ch)) { if (v == null || v === '') p.delete(k); else p.set(k, v); }
    const s = p.toString();
    history.replaceState(history.state, '', path + (s ? '?' + s : ''));
  }

  let state = q().get('state') || 'open';
  let all = [];
  const head = mk('div', 'ovp-head');
  const title = mk('div', 'ovp-title');
  title.append(mk('h2', 'visually-hidden', 'Anomalies'));
  const tabs = mk('div', 'range-pick an-states');
  tabs.setAttribute('role', 'group');
  tabs.setAttribute('aria-label', 'State');
  head.append(title, tabs, mk('span', 'spacer'));
  const list = mk('div', 'card an-list');
  const foot = mk('p', 'an-foot');
  pane.append(head, list, foot);

  function paintList() {
    tabs.replaceChildren(...STATES.map(([v, label]) => {
      const n = all.filter(a => a.state === v).length;
      const b = mk('button', '', `${label} ${n}`);
      b.type = 'button';
      b.setAttribute('aria-pressed', String(v === state));
      b.addEventListener('click', () => { state = v; setQuery({ state: v }); paintList(); });
      return b;
    }));
    const rows = all.filter(a => a.state === state);
    list.replaceChildren();
    if (!rows.length) {
      list.append(Empty.node(state === 'open' ? 'anomalies.none' : 'anomalies.state', { vars: { state: STATES.find(s => s[0] === state)[1].toLowerCase() } }));
    }
    rows.forEach((a, i) => {
      const [, ic] = SEV[a.severity] || SEV.warn;
      const row = mk('a', 'an-row sev-' + a.severity);
      row.href = `#/live/anomalies?state=${state}&open=${a.id}`;
      row.addEventListener('click', e => { e.preventDefault(); inspect(a.id, rows, i); });
      const words = mk('span', 'ovp-item-words');
      const ctx = [areaWord(a.area), a.count > 1 ? `${a.count} alerts grouped` : '', a.causes?.length ? `likely cause: change ${a.causes[0].index}` : ''].filter(Boolean).join(' · ');
      words.append(mk('strong', '', a.title), mk('span', 'ovp-item-context', ctx));
      const ico = mk('span', 'ovp-item-icon'); ico.append(icon(ic));
      row.append(ico, words, mk('span', 'an-time', hhmm(a.start)));
      list.append(row);
    });
    const closed = all.filter(a => a.state === 'closed' && Date.now() - Date.parse(a.end || a.last) < 7 * 86400000).length;
    foot.textContent = closed ? `${closed} closed by themselves this week.` : '';
  }
  const areaWord = a => ({ firewall: 'Firewall', traffic: 'Traffic', sessions: 'Sessions', health: 'Health', logs: 'Alerts' }[a] || '');

  async function load() {
    try {
      all = await getJSON('/api/v1/anomalies?state=all');
    } catch (e) {
      list.replaceChildren(Empty.failed('The anomalies could not be read.', load));
      return;
    }
    paintList();
    const open = q().get('open');
    if (open && !Sheet.isOpen()) inspect(open, all.filter(a => a.state === state), 0);
  }

  // ---- the inspector ----
  async function decide(id, action, body) {
    const r = await fetch(`/api/v1/anomalies/${encodeURIComponent(id)}/${action}`, { method: 'POST', credentials: 'same-origin',
      headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body || {}) });
    if (!r.ok) { Feedback.error((await r.text()) || `Not recorded (HTTP ${r.status}).`); return null; }
    await load();
    return r.json();
  }

  function section(title) {
    const s = mk('section', 'an-sec');
    s.append(mk('h3', 'an-sec-title', title));
    return s;
  }

  async function inspect(id, rows, index) {
    let d;
    try { d = await getJSON('/api/v1/anomalies/' + encodeURIComponent(id)); } catch { Feedback.error('This anomaly could not be read.'); return; }
    const a = d.anomaly;
    setQuery({ open: a.id });
    const i = rows.findIndex(r => r.id === a.id);
    const sh = Sheet.open({ label: a.title, kind: 'Anomaly', icon: 'triangle-alert',
      position: i >= 0 ? { index: i + 1, total: rows.length } : undefined,
      step: delta => { const n = rows[i + delta]; if (n) inspect(n.id, rows, i + delta); },
      onClose: () => setQuery({ open: null }) });
    // Head: the fact, its state, when it began and how long.
    const [sevCls, sevIcon, sevWord] = SEV[a.severity] || SEV.warn;
    const stateWord = { open: 'Open', seen: 'Seen', expected: 'Expected', closed: 'Closed' }[a.state];
    const badges = mk('span', 'sheet-badges');
    const st = mk('span', 'badge ' + (a.state === 'open' ? 'badge-danger' : a.state === 'closed' ? 'badge-success' : 'badge-info'));
    st.append(icon(a.state === 'open' ? 'circle-x' : 'circle-check'), stateWord);
    const sv = mk('span', 'badge ' + sevCls); sv.append(icon(sevIcon), sevWord);
    badges.append(st, sv);
    const t = mk('div', 'sheet-title'); t.append(mk('h2', '', a.title));
    const facts = mk('div', 'sheet-facts');
    const end = a.end ? Date.parse(a.end) : Date.now();
    facts.append(mk('span', 'sheet-fact', `Started ${hhmm(a.start)}`), mk('span', 'sheet-fact', dur(end - Date.parse(a.start))));
    if (a.count > 1) facts.append(mk('span', 'sheet-fact', `${a.count} alerts grouped`));
    const actions = mk('div', 'sheet-actions');
    if (a.href) { const go = mk('a', 'btn btn-primary', 'Show in ' + (areaWord(a.area) || 'its list')); go.href = a.href; actions.append(go); }
    const cause = a.causes?.[0];
    if (cause && cause.latest) {
      const rb = mk('button', 'btn', `Roll back change ${cause.index}`);
      rb.type = 'button';
      rb.addEventListener('click', async () => {
        if (!await Feedback.confirm({ title: `Roll back change ${cause.index}?`, confirmLabel: `Roll back change ${cause.index}`, danger: true,
          body: `It undoes what ${cause.actor} changed at ${hhmm(cause.at)}: ${cause.objects?.join(', ') || 'its objects'}. The roll back applies with the usual 60 s confirmation.` })) return;
        const r = await fetch(`/api/v1/history/${cause.index}/revert`, { method: 'POST', credentials: 'same-origin', headers: { 'Content-Type': 'application/json' }, body: '{}' });
        if (!r.ok) return Feedback.error((await r.text()) || 'The change could not be rolled back.');
        Feedback.ok(`Change ${cause.index} rolled back; confirm it in the bar at the top.`);
      });
      actions.append(rb);
    }
    t.append(badges);
    sh.head.append(t, facts, actions);
    const later = new Date(Date.now() + 3600000).toISOString();
    sh.overflow([
      { label: 'Acknowledge', run: () => decide(a.id, 'acknowledge') },
      { label: 'Assign to me', run: () => decide(a.id, 'assign') },
      { label: 'Mute for an hour', run: () => decide(a.id, 'mute', { value: later }) },
      { label: 'Mute for a day', run: () => decide(a.id, 'mute', { value: new Date(Date.now() + 86400000).toISOString() }) },
      ...(window.Assistant?.isOn?.() ? [{ label: 'Ask about this', run: () => window.Assistant.about({ kind: 'anomaly', id: a.id, name: a.title, label: 'Anomaly' },
        'Why is this happening, and what can I do about it?') }] : []),
    ]);

    const body = sh.body;
    // Who it is about (J9): an address among the labels or in the title
    // leads to the device, its host, user, port and NAC endpoint.
    const addrRe = /\b(?:\d{1,3}\.){3}\d{1,3}\b/g;
    const addrs = [...new Set([...Object.values(a.labels || {}), ...(a.title.match(addrRe) || [])].filter(v => /^(?:\d{1,3}\.){3}\d{1,3}$/.test(v) || /^[0-9a-f:]+:[0-9a-f:]*$/i.test(v)))];
    if (window.whoIs) for (const ad of addrs.slice(0, 3)) window.whoIs(ad).then(sec => body.prepend(sec));
    // What is unusual: the series against its usual range.
    if (d.chart && d.chart.lines?.length) {
      const s = section('What is unusual');
      const p = Charts.panel({ id: 'anomaly-' + a.id, title: a.title, unit: a.unit || '', span: 12, height: 'chart' });
      p.el.classList.add('an-chart');
      s.append(p.el);
      const nums = mk('div', 'an-figs');
      const fig = (v, label) => { const f = mk('div', 'an-fig'); f.append(mk('strong', '', v), mk('span', '', label)); return f; };
      const u = a.unit ? ' ' + a.unit : '';
      nums.append(fig(fmt(a.value) + u, 'now'), fig(`${fmt(a.low)}–${fmt(a.high)}${u}`, 'usual at this hour'), fig(String(d.threshold ?? 3) + '×', 'band widths it must leave'));
      s.append(nums);
      body.append(s);
      const pts = d.chart.lines[0].points.map(x => [x[0], x[1]]);
      const low = d.chart.band.map(b => [b[0], b[1]]), high = d.chart.band.map(b => [b[0], b[3]]);
      const span = d.chart.to - d.chart.from;
      Charts.timeseries(p, { range: { key: 'anomaly', value: '24h', span, step: '5m', label: 'around it', on: () => () => {} },
        fmt: v => fmt(v) + u, fetch: () => Promise.resolve({ lines: [
          { label: 'value', points: pts },
          ...(low.length ? [{ label: 'usual, low', points: low, kind: 'base' }, { label: 'usual, high', points: high, kind: 'base' }] : []),
        ] }), note: 'Dashed: the usual range for this weekday and hour, from the four weeks before.' });
    }
    // Likely cause (ADR O3): never certainty.
    {
      const s = section('Likely cause');
      if (!cause) s.append(mk('p', 'an-none', 'No change was applied in the 15 minutes before it began.'));
      else {
        const box = mk('div', 'an-cause');
        const h = mk('div', 'an-cause-head');
        h.append(icon('git-compare-arrows'), mk('strong', '', `Change ${cause.index}`),
          mk('span', 'ovp-item-context', `${cause.actor} · applied ${hhmm(cause.at)} · ${dur(Date.parse(a.start) - Date.parse(cause.at))} before the start`));
        box.append(h);
        if (cause.note) box.append(mk('p', '', cause.note));
        if (cause.overlap?.length) box.append(mk('p', 'ovp-item-context', 'Why it is likely: ' + cause.overlap.join('; ') + '.'));
        if (cause.objects?.length) box.append(mk('p', 'ovp-item-context', 'It changed ' + cause.objects.join(', ') + '.'));
        const row = mk('div', 'row');
        const yes = mk('button', 'btn btn-sm', `Expected: caused by change ${cause.index}`);
        yes.type = 'button';
        yes.addEventListener('click', async () => { if (await decide(a.id, 'expected', { change: cause.index, reason: `caused by change ${cause.index}` })) inspect(a.id, rows, index); });
        const no = mk('button', 'btn btn-sm', 'Not caused by this');
        no.type = 'button';
        no.addEventListener('click', async () => { if (await decide(a.id, 'not-caused', { change: cause.index })) inspect(a.id, rows, index); });
        row.append(yes, no);
        box.append(row);
        s.append(box);
      }
      body.append(s);
    }
    // Top contributors: for blocked traffic, the sources the log store
    // counted in its window.
    if (a.area === 'firewall' && a.series === 'drops') {
      const s = section('Top contributors');
      body.append(s);
      getJSON(`/api/v1/logs/top?category=traffic&field=src&n=5&from=${Date.parse(a.start)}&to=${end}&q=action:drop`).then(rows => {
        if (!Array.isArray(rows) || !rows.length) { s.append(mk('p', 'an-none', 'No logged packets in its window: switch logging on for the rules that block.')); return; }
        const p = Charts.panel({ id: 'contrib-' + a.id, title: 'Sources', unit: 'packets', span: 12, height: 'chart' });
        s.append(p.el);
        Charts.bars(p, rows.map(r => ({ label: r.value, value: r.count, href: '#/live/logs?q=src%3A' + encodeURIComponent(r.value) })), { top: 5 });
      }).catch(() => s.append(mk('p', 'an-none', 'The log store could not be read.')));
    }
    // Context.
    {
      const s = section('Context');
      const dl = mk('dl', 'an-dl');
      const add = (k, v) => { dl.append(mk('dt', '', k), mk('dd', '', v)); };
      if (a.area) add('Area', areaWord(a.area));
      for (const [k, v] of Object.entries(a.labels || {})) add({ iface: 'Interface', target: 'Target', zone: 'Zone', rule: 'Rule' }[k] || k, v);
      add('Owner', a.assignee || 'Not assigned');
      if (a.mute_till && Date.parse(a.mute_till) > Date.now()) add('Muted', 'until ' + new Date(a.mute_till).toLocaleString());
      if (a.expected) add('Expected', `${a.expected.by}: ${a.expected.reason || 'no reason given'}`);
      s.append(dl);
      body.append(s);
    }
    // Decisions, each one can be taken back.
    if (a.decisions?.length) {
      const s = section('Decisions');
      const ul = mk('ul', 'an-decisions');
      a.decisions.forEach((r, n) => {
        if (r.action === 'undo') return;
        const li = mk('li', r.undone ? 'undone' : '');
        li.append(mk('span', '', `${r.by} · ${actionWord(r.action)}${r.reason ? ': ' + r.reason : ''} · ${new Date(r.at).toLocaleString()}`));
        if (!r.undone) {
          const u = mk('button', 'btn btn-sm', 'Undo');
          u.type = 'button';
          u.addEventListener('click', async () => { if (await decide(a.id, 'undo', { value: String(n) })) inspect(a.id, rows, index); });
          li.append(u);
        }
        ul.append(li);
      });
      s.append(ul);
      body.append(s);
    }
    // Was this useful? Two words, as the prompt names them.
    {
      const s = mk('section', 'an-sec an-useful');
      const row = mk('div', 'row');
      row.append(mk('span', '', 'Was this anomaly useful?'));
      for (const [action, label] of [['useful', 'Useful'], ['noise', 'Noise']]) {
        const b = mk('button', 'btn btn-sm', label);
        b.type = 'button';
        b.addEventListener('click', async () => { if (await decide(a.id, action)) { Feedback.ok('Thank you: the detector adjusts how sensitive it is for this figure.'); inspect(a.id, rows, index); } });
        row.append(b);
      }
      s.append(row, mk('p', 'ovp-item-context', 'Your answer changes how far this figure must leave its usual range before it opens again.'));
      body.append(s);
    }
  }
  const actionWord = a => ({ acknowledge: 'acknowledged', expected: 'marked expected', 'not-caused': 'set the likely cause aside', useful: 'found it useful', noise: 'called it noise', assign: 'assigned', mute: 'muted' }[a] || a);
  const fmt = v => (v == null ? '–' : Math.abs(v) >= 100 ? Math.round(v).toLocaleString() : (+v.toFixed(2)).toLocaleString());

  load();
  setInterval(() => { if (pane.classList.contains('active') && !document.hidden && !Sheet.isOpen()) load(); }, 30000);
  document.addEventListener('testudo:pane', e => { if (e.detail === 'anomalies') load(); });
})();
