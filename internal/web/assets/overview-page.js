// OverviewPage (docs/design/components/OverviewPage): the one template of
// every overview. It asks the server for one overview
// (GET /api/v1/overviews/<area>?scope=&range=) and draws its header (title,
// main action, scope, time range, when it was updated), its attention line
// (only this scope's problems, or one green line), exactly four KPI tiles
// and at most two rows of panels, each panel with its states (data, empty
// with the reason, collecting, error). Scope and range live in the address;
// a refresh keeps what is shown until the new answer is drawn.
//
//   OverviewPage.mount(pane, area)   builds it into pane, live while shown
//   OverviewPage.mount(pane, area, { wall: true, range, onUnauthorized })
//                                    wall mode (ADR O6): read-only, no
//                                    controls, no drill-down links
(function () {
  'use strict';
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
  const SEV_ICON = { bad: 'circle-x', warn: 'triangle-alert', info: 'info', ok: 'circle-check' };
  const RANGES = [['1h', '1 h'], ['24h', '24 h'], ['7d', '7 days']];
  // The session's rights (/api/me), asked once: which overviews it may
  // open and which sites its permissions are limited to.
  let meP = null;
  const me = () => (meP ||= fetch('/api/me', { credentials: 'same-origin' }).then(r => (r.ok ? r.json() : null)).catch(() => null));
  // ownSites: the sites every permission is limited to, or null when some
  // permission is not limited to sites (the picker offers them all).
  const ownSites = perms => {
    const ids = new Set();
    for (const p of perms || []) {
      const m = /@site:([^@\s]+)$/.exec(p);
      if (!m) return null;
      ids.add(m[1]);
    }
    return ids.size ? ids : null;
  };
  const hhmmss = d => d.toLocaleTimeString([], { hour: '2-digit', minute: '2-digit', second: '2-digit', hourCycle: 'h23' });

  // ---- the address: scope, range, custom from and to ----
  const query = () => new URLSearchParams(location.hash.split('?')[1] || '');
  function setQuery(changes) {
    const [path, search = ''] = location.hash.split('?');
    const q = new URLSearchParams(search);
    for (const [k, v] of Object.entries(changes)) { if (v == null || v === '') q.delete(k); else q.set(k, v); }
    const s = q.toString();
    history.replaceState(history.state, '', path + (s ? '?' + s : ''));
  }
  // carry adds the overview's scope and range to a drill-down address, so
  // the list it opens shows the same slice.
  function carry(href, st) {
    if (!href || !href.startsWith('#/')) return href;
    const [path, search = ''] = href.split('?');
    const q = new URLSearchParams(search);
    if (st.scope && !q.has('scope')) q.set('scope', st.scope);
    if (st.range && !q.has('range')) q.set('range', st.range);
    return path + '?' + q.toString();
  }

  // ---- panels by kind ----
  const fmtFor = unit => (/^bit\/s/.test(unit || '') ? v => TQ.bits(v) : v => (Math.abs(v) >= 100 ? Math.round(v).toLocaleString() : (+v.toFixed(1)).toLocaleString()));

  function stateBox(p, kind, text) {
    p.body.replaceChildren(Object.assign(mk('div', 'state ovp-state ovp-' + kind), { textContent: text }));
    p.note.textContent = '';
  }

  function itemRow(it, st) {
    // On a wall an item neither leads anywhere nor offers its action
    // ("Save as host" would be a write on a screen without an account).
    const href = st.wall ? '' : it.href;
    const row = mk(href ? 'a' : 'div', 'ovp-item sev-' + (it.severity || 'info'));
    if (href) row.href = carry(href, st);
    const ic = mk('span', 'ovp-item-icon');
    ic.append(icon(it.icon || SEV_ICON[it.severity] || 'info'));
    const words = mk('span', 'ovp-item-words');
    words.append(mk('strong', '', it.text));
    if (it.context) words.append(mk('span', 'ovp-item-context', it.context));
    row.append(ic, words);
    if (it.action && !st.wall) {
      const a = mk('a', 'btn btn-sm', it.action.label);
      a.href = carry(it.action.href, st);
      a.addEventListener('click', e => e.stopPropagation());
      row.append(a);
    }
    return row;
  }

  const KINDS = {
    list(p, data, st) {
      const box = mk('div', 'ovp-list');
      for (const it of data.items || []) box.append(itemRow(it, st));
      p.body.replaceChildren(box);
      p.note.textContent = data.total > (data.items || []).length ? `${data.total - data.items.length} more under ${p.title}` : '';
    },
    sites(p, data, st) {
      const box = mk('div', 'ovp-list');
      for (const r of data.rows || []) {
        const row = mk('a', 'ovp-site tone-' + r.tone);
        row.href = carry(r.href, st);
        const words = mk('span', 'ovp-item-words');
        words.append(mk('strong', '', r.name), mk('span', 'ovp-item-context', r.context));
        const badge = mk('span', 'badge ' + ({ ok: 'badge-success', warn: 'badge-warning', bad: 'badge-danger' }[r.tone] || ''), r.state);
        row.append(mk('span', 'ovp-grade', r.grade), words, badge);
        box.append(row);
      }
      p.body.replaceChildren(box);
      p.note.textContent = '';
    },
    table(p, data, st) {
      const t = mk('table', 'tbl');
      const thead = mk('thead'), tr = mk('tr');
      for (const c of data.columns || []) tr.append(mk('th', '', c));
      thead.append(tr);
      const tb = mk('tbody');
      for (const r of data.rows || []) {
        const row = mk('tr', 'tone-' + (r.tone || ''));
        (r.cells || []).forEach((c, i) => {
          const td = mk('td');
          if (i === 0 && r.href) { const a = mk('a', 'name', c); a.href = carry(r.href, st); td.append(a); } else td.textContent = c;
          row.append(td);
        });
        tb.append(row);
      }
      t.append(thead, tb);
      const wrap = mk('div', 'tbl-wrap');
      wrap.append(t);
      p.body.replaceChildren(wrap);
      p.note.textContent = '';
    },
    timeseries(p, data, st, panel) {
      // The lines came with the overview; the chart module draws them
      // with its legend, tooltip, change marks, table and CSV.
      const span = st.to - st.from;
      const range = { key: 'overview-' + st.area, value: st.range === '7d' ? '7d' : '24h', span, step: '1m', label: st.rangeLabel, on: () => () => {} };
      Charts.timeseries(p, { range, fetch: () => Promise.resolve({ lines: data.lines || [] }), fmt: fmtFor(panel.unit), note: panel.note });
    },
    // Tabs (What is different): New, Gone, Policy hygiene, three items
    // each; "Mark all as seen" moves the comparison to now. The chosen tab
    // is in the address (?tab.<panel>=<tab>) and a new answer updates the
    // tabs in place, so neither the choice nor the focus is lost.
    tabs(p, data, st, panel) {
      const key = 'tab.' + (panel?.id || 'tabs');
      const tabs = data.tabs || [];
      const same = p.tabs && p.tabs.ids === tabs.map(t => t.id).join(',');
      if (!same) {
        const bar = mk('div', 'tabs ovp-tabs');
        bar.setAttribute('role', 'tablist');
        const box = mk('div', 'ovp-list');
        p.tabs = { bar, box, ids: tabs.map(t => t.id).join(','), byId: new Map(), shown: '' };
        for (const t of tabs) {
          const b = mk('button', 'tab');
          b.type = 'button'; b.dataset.id = t.id;
          b.setAttribute('role', 'tab');
          const count = mk('span', 'count');
          b.append(mk('span', 'tab-label', t.label), count);
          b.addEventListener('click', () => {
            p.tabs.sel = t.id;
            if (!st.wall) setQuery({ [key]: t.id === tabs[0]?.id ? null : t.id });
            show();
          });
          bar.append(b);
        }
        p.body.replaceChildren(bar, box);
      }
      const T = p.tabs;
      for (const t of tabs) T.byId.set(t.id, t);
      for (const b of T.bar.children) {
        const t = T.byId.get(b.dataset.id);
        b.querySelector('.tab-label').textContent = t.label;
        b.querySelector('.count').textContent = String(t.count);
      }
      const want = (!st.wall && query().get(key)) || T.sel;
      T.sel = T.byId.has(want) ? want : tabs[0]?.id;
      function show() {
        const t = T.byId.get(T.sel);
        for (const b of T.bar.children) b.setAttribute('aria-selected', String(b.dataset.id === T.sel));
        if (!t) { T.box.replaceChildren(); return; }
        // The items are drawn again only when they changed.
        const sig = T.sel + JSON.stringify(t.items || []) + (t.empty || '');
        if (sig === T.shown) return;
        T.shown = sig;
        T.box.replaceChildren(...(t.items?.length ? t.items.map(it => itemRow(it, st)) : [mk('p', 'ovp-empty-line', t.empty)]));
      }
      show();
      if (data.seen && !p.el.querySelector('.ovp-seen')) {
        const seen = mk('button', 'btn btn-sm ovp-seen', 'Mark all as seen');
        seen.type = 'button';
        seen.addEventListener('click', async () => {
          const r = await fetch(data.seen, { method: 'POST', credentials: 'same-origin' });
          if (r.ok) { Feedback.ok('Marked as seen: New and Gone compare with now from here on.'); st.reload?.(); } else Feedback.error('Not marked as seen.');
        });
        p.el.querySelector('.chart-tools')?.before(seen);
      }
    },
    // Status (Area overviews): one line and dot per area.
    status(p, data, st) {
      const box = mk('div', 'ovp-list');
      for (const it of data.items || []) {
        const row = mk(it.href ? 'a' : 'div', 'ovp-status sev-' + it.severity);
        if (it.href) row.href = carry(it.href, st);
        const words = mk('span', 'ovp-item-words');
        words.append(mk('strong', '', it.text), mk('span', 'ovp-item-context', it.context || ''));
        const dot = mk('i', 'dot ' + ({ ok: 'dot-success', warn: 'dot-warning', bad: 'dot-danger' }[it.severity] || ''));
        dot.setAttribute('aria-hidden', 'true');
        row.setAttribute('aria-label', `${it.text}: ${it.context || ''}`);
        row.append(words, dot);
        box.append(row);
      }
      p.body.replaceChildren(box);
      p.note.textContent = '';
    },
    bars(p, data) {
      Charts.bars(p, data.rows || [], {});
    },
  };

  function drawPanel(p, panel, st) {
    if (panel.kind !== 'tabs' || panel.state !== 'data' && panel.state) p.tabs = null;
    if (panel.state === 'error') return stateBox(p, 'error', panel.note || 'This panel could not be read.');
    if (panel.state === 'empty') return stateBox(p, 'empty', panel.note || 'Nothing to show.');
    if (panel.state === 'collecting') return stateBox(p, 'collecting', panel.note || 'Collecting.');
    const draw = KINDS[panel.kind];
    if (!draw) return stateBox(p, 'error', `This kind of panel (${panel.kind}) is not drawn yet.`);
    draw(p, panel.data || {}, st, panel);
    if (panel.note && panel.kind !== 'timeseries') p.note.textContent = panel.note;
  }

  // ---- the page ----
  function mount(pane, area, opts = {}) {
    const wall = !!opts.wall;
    const q = wall ? new URLSearchParams() : query();
    const st = { area, wall, range: opts.range || q.get('range') || '24h', scope: q.get('scope') || '', from: 0, to: 0, rangeLabel: '24 h', answer: null, at: null };
    if (q.get('from') && q.get('to')) { st.range = 'custom'; st.customFrom = +q.get('from'); st.customTo = +q.get('to'); }

    const root = mk('section', 'ovp');
    const head = mk('div', 'ovp-head');
    const titleBox = mk('div', 'ovp-title');
    const crumb = mk('span', 'ovp-crumb');
    const h2 = mk('h2', '', '');
    titleBox.append(crumb, h2);
    const tools = mk('div', 'ovp-tools');
    const updated = mk('span', 'ovp-updated');
    updated.setAttribute('role', 'status');
    const scopeSel = mk('select', 'input ovp-scope');
    scopeSel.setAttribute('aria-label', 'Scope');
    scopeSel.hidden = true;
    const ranges = mk('div', 'range-pick');
    ranges.setAttribute('role', 'group');
    ranges.setAttribute('aria-label', 'Time range');
    for (const [v, label] of [...RANGES, ['custom', 'Custom']]) {
      const b = mk('button', '', label);
      b.type = 'button';
      b.dataset.range = v;
      b.addEventListener('click', () => (v === 'custom' ? openCustom(b) : setRange(v)));
      ranges.append(b);
    }
    const action = mk('a', 'btn btn-primary');
    action.hidden = true;
    tools.append(updated, scopeSel, ranges, action);
    if (wall) {
      ranges.hidden = true; root.classList.add('ovp-wall');
      // A wall shows; it does not lead anywhere. Whatever a panel draws or
      // draws again later (charts redraw on resize) loses its links too.
      const strip = () => root.querySelectorAll('a[href]').forEach(n => n.removeAttribute('href'));
      new MutationObserver(strip).observe(root, { subtree: true, childList: true, attributes: true, attributeFilter: ['href'] });
    }
    head.append(titleBox, mk('span', 'spacer'), tools);
    const att = mk('div', 'ovp-attention');
    att.setAttribute('aria-label', 'Attention');
    const kpiRow = mk('div', 'ov ovp-kpis');
    const kpis = [0, 1, 2, 3].map(() => Charts.kpi({ label: '', icon: 'activity', href: '#/' }));
    for (const k of kpis) kpiRow.append(k.el);
    const rowsBox = mk('div', 'ovp-rows');
    root.append(head, att, kpiRow, rowsBox);
    pane.replaceChildren(root);

    function markRange() { for (const b of ranges.children) b.setAttribute('aria-pressed', String(b.dataset.range === st.range)); }
    function setRange(v) {
      st.range = v;
      setQuery({ range: v, from: null, to: null });
      markRange();
      load();
    }
    // Custom: two times in a small popover; Apply loads that range.
    function openCustom(btn) {
      document.querySelector('.ovp-custom')?.remove();
      const pop = mk('div', 'pop ovp-custom');
      const toLocal = ms => new Date(ms - new Date(ms).getTimezoneOffset() * 60000).toISOString().slice(0, 16);
      const now = Date.now();
      const f = Object.assign(mk('input', 'input'), { type: 'datetime-local', value: toLocal(st.customFrom || now - 86400000) });
      const t = Object.assign(mk('input', 'input'), { type: 'datetime-local', value: toLocal(st.customTo || now) });
      const lf = mk('label', 'field'); lf.append(mk('span', 'lbl', 'From'), f);
      const lt = mk('label', 'field'); lt.append(mk('span', 'lbl', 'To'), t);
      const apply = mk('button', 'btn btn-primary', 'Apply');
      apply.type = 'button';
      apply.addEventListener('click', () => {
        const a = new Date(f.value).getTime(), z = new Date(t.value).getTime();
        if (!(a < z)) { f.setAttribute('aria-invalid', 'true'); return; }
        st.range = 'custom'; st.customFrom = a; st.customTo = z;
        setQuery({ range: null, from: a, to: z });
        markRange(); pop.remove(); load();
      });
      const cancel = mk('button', 'btn', 'Cancel');
      cancel.type = 'button';
      cancel.addEventListener('click', () => pop.remove());
      const row = mk('div', 'row'); row.append(cancel, apply);
      pop.append(lf, lt, row);
      const r = btn.getBoundingClientRect();
      pop.style.top = (r.bottom + 6) + 'px';
      pop.style.right = Math.max(8, innerWidth - r.right) + 'px';
      document.body.append(pop);
      f.focus();
      pop.addEventListener('keydown', e => { if (e.key === 'Escape') { pop.remove(); btn.focus(); } });
    }
    scopeSel.addEventListener('change', () => { st.scope = scopeSel.value; setQuery({ scope: st.scope }); load(); });

    let attSig = null;
    function paintAttention(a) {
      // Drawn again only when it changed: a link the operator focused stays.
      const sig = JSON.stringify([a.quiet, a.attention, a.def.normal, st.scope, st.range]);
      if (sig === attSig) return;
      attSig = sig;
      att.replaceChildren();
      att.className = 'ovp-attention';
      if (a.quiet || !a.attention.length) {
        att.classList.add('ovp-normal');
        att.append(icon('circle-check'), mk('strong', '', a.def.normal || 'All normal'));
        return;
      }
      // One line: the items that fit, then "+N more" leading to the list.
      const list = mk('div', 'ovp-att-items');
      a.attention.forEach(it => {
        const link = mk('a', 'ovp-att sev-' + it.severity);
        link.href = carry(it.href, st);
        link.append(icon(it.icon || SEV_ICON[it.severity] || 'info'), mk('span', '', it.text));
        list.append(link);
      });
      const more = mk('span', 'ovp-att-more');
      att.append(list, more);
      requestAnimationFrame(() => {
        const items = [...list.children];
        let hidden = 0;
        for (let i = items.length - 1; i > 0 && list.scrollWidth > list.clientWidth + 1; i--) { items[i].hidden = true; hidden++; }
        more.textContent = hidden ? `+${hidden} more` : '';
      });
    }

    const shown = { layout: '', panels: new Map() };
    function paint(a) {
      st.answer = a;
      st.from = a.from; st.to = a.to;
      st.rangeLabel = (RANGES.find(r => r[0] === a.range) || [, 'the range'])[1];
      crumb.textContent = a.def.group || '';
      crumb.hidden = !a.def.group;
      h2.textContent = a.def.title;
      // The top bar already names the page: the heading stays for screen
      // readers only.
      h2.classList.toggle('visually-hidden', !a.def.group && document.getElementById('view-title')?.textContent.trim() === a.def.title);
      if (a.def.action && !wall) { action.hidden = false; action.textContent = a.def.action.label; action.href = a.def.action.href; } else action.hidden = true;
      paintAttention(a);
      a.kpis.forEach((k, i) => {
        const tile = kpis[i];
        if (!tile) return;
        const lab = tile.el.querySelector('.kpi-label');
        lab.querySelector('use')?.setAttribute('href', '/static/vendor/lucide/sprite.svg#' + (k.icon || 'activity'));
        lab.lastChild.textContent = k.label;
        // The tile leads to the filtered list, with scope and range.
        tile.el.setAttribute('href', carry(k.href, st));
        tile.set({ value: k.value, unit: k.unit, foot: k.foot, tone: k.tone });
        tile.el.setAttribute('aria-label', `${k.label}: ${k.value}${k.unit ? ' ' + k.unit : ''}, ${k.foot}`);
      });
      // The grid is built once for a set of panels (and a scope and
      // range); a new answer then draws again only the panels whose data
      // changed, into the same panels, so a panel shown as its table, the
      // lines switched off, a chosen tab and the focus stay (ADR UI state
      // U2.4).
      const layout = JSON.stringify([st.scope, st.range, st.customFrom, st.customTo,
        a.rows.map(r => r.map(x => [x.id, x.title, x.unit, x.span, x.height, x.href]))]);
      if (layout !== shown.layout) {
        shown.layout = layout;
        shown.panels = new Map();
        rowsBox.replaceChildren();
        for (const row of a.rows) {
          // The row is in the page before its panels draw: charts measure
          // the panel they fill.
          const grid = mk('div', 'ov ovp-row');
          rowsBox.append(grid);
          for (const panel of row) {
            const p = Charts.panel({ id: panel.id, title: panel.title, unit: panel.unit, href: carry(panel.href, st), span: panel.span, height: panel.height || 'chart' });
            grid.append(p.el);
            shown.panels.set(panel.id, { p, sig: '' });
          }
        }
      }
      for (const row of a.rows) {
        for (const panel of row) {
          const it = shown.panels.get(panel.id);
          const sig = JSON.stringify(panel);
          if (!it || it.sig === sig) continue;
          it.sig = sig;
          drawPanel(it.p, panel, st);
        }
      }
      // A wall shows; it does not lead anywhere.
      if (wall) root.querySelectorAll('a[href]').forEach(n => n.removeAttribute('href'));
      st.at = new Date();
      paintUpdated();
    }
    function paintUpdated() {
      if (!st.at) return;
      const stale = Date.now() - st.at.getTime() > 120000;
      updated.textContent = (stale ? 'Not updated since ' : 'Updated ') + hhmmss(st.at);
      updated.classList.toggle('stale', stale);
    }

    let loading = null, closed = false, scopesAsked = false;
    async function load() {
      if (loading) return loading;
      if (!wall) {
        const m = await me();
        // An overview the role may not read is not asked for (#155, #162).
        if (m?.overviews?.[area] === false) {
          if (!closed) { closed = true; rowsBox.replaceChildren(Empty.node('objects.denied')); }
          return;
        }
        // The first answer is for a scope the user may pick.
        if (!scopesAsked) { scopesAsked = true; await loadScopes(m); }
      }
      const params = new URLSearchParams();
      if (st.scope) params.set('scope', st.scope);
      if (st.range === 'custom') { params.set('from', st.customFrom); params.set('to', st.customTo); } else params.set('range', st.range);
      const stop = st.answer ? Feedback.updating(root) : Feedback.later(rowsBox, 4);
      loading = (async () => {
        try {
          const r = await fetch(`/api/v1/overviews/${encodeURIComponent(area)}?${params}`, { credentials: 'same-origin' });
          if (r.status === 401 || (wall && r.status === 403)) { (opts.onUnauthorized || window.toLogin)?.(); return; }
          if (!r.ok) throw new Error(`The server answered ${r.status}`);
          paint(await r.json());
        } catch (e) {
          if (!st.answer) rowsBox.replaceChildren(Empty.failed('This overview could not be read.', load));
          else paintUpdated();
        } finally {
          stop();
          loading = null;
        }
      })();
      return loading;
    }

    // Scopes: the sites of the model, when there is more than one; to a
    // user whose permissions are limited to some sites, those (#161).
    const loadScopes = m => fetch('/api/v1/sites', { credentials: 'same-origin' }).then(r => (r.ok ? r.json() : [])).then(all => {
      const own = ownSites(m?.permissions);
      const sites = Array.isArray(all) ? (own ? all.filter(x => own.has(x.id)) : all) : [];
      if (sites.length < 2 && !own) return;
      if (!sites.length) return;
      if (own) {
        scopeSel.replaceChildren(...sites.map(x => Object.assign(mk('option', '', x.name), { value: x.id, selected: x.id === st.scope })));
        if (!sites.some(x => x.id === st.scope)) { st.scope = sites[0].id; setQuery({ scope: st.scope }); scopeSel.value = st.scope; }
        scopeSel.hidden = sites.length < 2;
        return;
      }
      // More than one site: Sites gets its sidebar entry (audit D1).
      const entry = document.querySelector('.nav-item[data-tab="sites"]');
      if (entry) entry.hidden = false;
      scopeSel.replaceChildren(Object.assign(mk('option', '', 'All sites'), { value: '' }),
        ...sites.map(s => Object.assign(mk('option', '', s.name), { value: s.id, selected: s.id === st.scope })));
      scopeSel.hidden = false;
    }).catch(() => {});

    st.reload = load;
    markRange();
    const active = () => (wall ? !pane.hidden : pane.classList.contains('active'));
    // An overview is asked for when it shows, not with the page.
    if (wall || active()) load();
    // Live: the overview answers again every 30 s while it shows, and on
    // a pushed update at most every 15 s.
    let lastPush = 0;
    setInterval(() => { if (active() && (wall || !document.hidden) && !window.Testudo?.paused) load(); paintUpdated(); }, 30000);
    window.Testudo?.onLive?.(() => { if (active() && Date.now() - lastPush > 15000) { lastPush = Date.now(); load(); } });
    document.addEventListener('testudo:pane', e => { if (e.detail === pane.dataset.pane) load(); });
    window.Testudo?.onResume?.(() => { if (active()) load(); });
    return { reload: load };
  }

  window.OverviewPage = { mount };

  // The Overview (home) and Sites are overviews of their own panes.
  document.addEventListener('DOMContentLoaded', () => {
    const PANES = [['dashboard', 'home'], ['sites', 'sites'], ['traffic', 'traffic'], ['sessions-overview', 'sessions'],
      ['firewall-overview', 'firewall'], ['vpn-overview', 'vpn'], ['ifaces-overview', 'interfaces'], ['routing-overview', 'routing'],
      ['devices-overview', 'devices'], ['health-overview', 'health'], ['netdev-overview', 'netdev'], ['nac-overview', 'nac'],
      ...['threat', 'nat', 'hosts', 'services', 'lists', 'logs', 'dhcp', 'dns', 'lb', 'users', 'certs', 'integrations', 'access', 'guest'].map(a => ['ov-' + a, a])];
    for (const [paneName, area] of PANES) {
      const pane = document.querySelector(`.pane[data-pane="${paneName}"]`);
      if (pane) mount(pane, area);
    }
  });
})();
