// The chart module every Overview uses (ADR 0014). It owns what each
// chart must do the same way: one time range per page (kept per user and
// in the address), units printed, change marks on every time axis, colours
// from the theme's tokens, the states (loading, no data, collecting since,
// not enabled), "view as table", CSV export and click-through.
//
//   const range = Charts.range('traffic')       one store per page
//   head.append(Charts.picker(range))
//   const p = Charts.panel({ title, unit, href })
//   Charts.timeseries(p, { range, series: [{ name, labels, label, perLabel, pick, scale }], fmt })
//   Charts.bars(p, rows, { fmt, href })          rows: [{ label, value }]
//   Charts.empty(p, key)                          an Empty catalogue state
(function () {
  'use strict';
  const mk = (tag, cls, text) => { const n = document.createElement(tag); if (cls) n.className = cls; if (text != null) n.textContent = text; return n; };
  const css = n => getComputedStyle(document.documentElement).getPropertyValue(n).trim();

  // Ranges, the bucket each is drawn in, and its words.
  const RANGES = { '15m': [15 * 60e3, '30s'], '1h': [3600e3, '30s'], '24h': [86400e3, '10m'], '7d': [7 * 86400e3, '1h'] };
  const LABEL = { '15m': '15 min', '1h': '1 h', '24h': '24 h', '7d': '7 days' };

  // ---- range: one per page, kept in the user's preferences and the address ----
  function range(key) {
    const subs = new Set();
    const st = {
      key, value: '1h',
      get span() { return RANGES[st.value][0]; },
      get step() { return RANGES[st.value][1]; },
      get label() { return LABEL[st.value]; },
      set(r, quiet) {
        if (!RANGES[r]) return;
        st.value = r;
        if (!quiet) {
          try { Prefs.set(key + ':range', r); } catch { /* preferences unavailable */ }
          const [path, search = ''] = location.hash.split('?');
          const q = new URLSearchParams(search);
          q.set('range', r);
          history.replaceState(history.state, '', path + '?' + q);
        }
        for (const fn of subs) fn(r);
      },
      on(fn) { subs.add(fn); return () => subs.delete(fn); },
    };
    const fromURL = new URLSearchParams(location.hash.split('?')[1] || '').get('range');
    Promise.resolve(typeof Prefs !== 'undefined' ? Prefs.load() : null).then(() => {
      st.set(RANGES[fromURL] ? fromURL : (typeof Prefs !== 'undefined' && Prefs.get(key + ':range')) || '1h', true);
    });
    return st;
  }

  function picker(st) {
    const g = mk('div', 'range-pick');
    g.setAttribute('role', 'group');
    g.setAttribute('aria-label', 'Time range');
    for (const r of Object.keys(RANGES)) {
      const b = mk('button', '', LABEL[r]);
      b.type = 'button';
      b.dataset.range = r;
      b.onclick = () => st.set(r);
      g.append(b);
    }
    const mark = r => { for (const b of g.children) b.setAttribute('aria-pressed', String(b.dataset.range === r)); };
    mark(st.value);
    st.on(mark);
    return g;
  }

  // ---- data ----
  const json = async u => { try { const r = await fetch(u, { credentials: 'same-origin' }); return r.ok ? r.json() : null; } catch { return null; } };
  let markerCache = { at: 0, from: 0, list: [] };
  async function markers(from, to) {
    if (Date.now() - markerCache.at > 30e3 || markerCache.from > from) {
      const hist = await json('/api/v1/history?limit=200');
      markerCache = { at: Date.now(), from, list: (Array.isArray(hist) ? hist : []).map(h => ({ t: Date.parse(h.time),
        text: `Change ${h.index} by ${h.actor || 'someone'}: ` + (h.changes || []).slice(0, 3).map(c => `${c.type} ${c.kind} ${c.name || ''}`.trim()).join(', ')
          + ((h.changes || []).length > 3 ? ` and ${h.changes.length - 3} more` : '') })) };
    }
    return markerCache.list.filter(m => m.t >= from && m.t <= to);
  }

  // ---- the frame of a chart ----
  // panel is a titled box with its tools: Table (the numbers drawn, as a
  // table) and CSV (the same, as a file).
  // span (3, 4, 6, 8, 12 of the OverviewGrid's columns) and height
  // ('chart' 300 px, 'tall' 380 px) place it in a row (OverviewGrid).
  function panel({ title, unit = '', href = '', id = '', span = 6, height = 'chart' } = {}) {
    const el = mk('div', `chart-panel card panel s${span} h-${height}`);
    if (id) el.dataset.chart = id;
    const h = mk('h3');
    if (href) { const a = mk('a', '', title); a.href = href; h.append(a); } else h.append(title);
    if (unit) h.append(mk('span', 'muted', ' ' + unit));
    const tools = mk('span', 'chart-tools');
    const tableBtn = mk('button', 'chart-tool', 'Table');
    tableBtn.type = 'button';
    tableBtn.setAttribute('aria-pressed', 'false');
    const csvBtn = mk('button', 'chart-tool', 'CSV');
    csvBtn.type = 'button';
    tools.append(tableBtn, csvBtn);
    const head = mk('div', 'chart-head');
    head.append(h, tools);
    const body = mk('div', 'chart-plot');
    const table = mk('div', 'chart-table');
    table.hidden = true;
    const note = mk('p', 'chart-note muted');
    el.append(head, body, table, note);
    // hidden: the lines switched off in the legend, by label. It lives on the
    // panel, so a redraw with new data keeps them off (ADR UI state U2.4).
    const p = { el, body, table, note, title, unit, chart: null, rows: null, cols: null, hidden: new Set() };
    // rows: what is drawn, for the table and the file.
    p.data = (cols, rows) => { p.cols = cols; p.rows = rows; tools.hidden = !rows?.length; if (!table.hidden) paintTable(); };
    const paintTable = () => {
      const t = mk('table', 'cfg-table');
      const tr = mk('tr');
      for (const c of p.cols || []) tr.append(mk('th', '', c));
      const tb = mk('tbody');
      for (const r of (p.rows || []).slice(0, 2000)) { const row = mk('tr'); for (const v of r) row.append(mk('td', '', String(v ?? ''))); tb.append(row); }
      const thead = mk('thead');
      thead.append(tr);
      t.append(thead, tb);
      table.replaceChildren(t);
    };
    tableBtn.onclick = () => {
      table.hidden = !table.hidden;
      body.hidden = !table.hidden;
      tableBtn.setAttribute('aria-pressed', String(!table.hidden));
      if (!table.hidden) paintTable();
    };
    csvBtn.onclick = () => {
      const q = v => { const s = String(v ?? ''); return /[",\n]/.test(s) ? `"${s.replace(/"/g, '""')}"` : s; };
      const text = [p.cols, ...(p.rows || [])].map(r => r.map(q).join(',')).join('\n') + '\n';
      const a = mk('a');
      a.href = URL.createObjectURL(new Blob([text], { type: 'text/csv' }));
      a.download = `${(title || 'chart').toLowerCase().replace(/[^a-z0-9]+/g, '-')}.csv`;
      document.body.append(a);
      a.click();
      setTimeout(() => { URL.revokeObjectURL(a.href); a.remove(); }, 1000);
    };
    tools.hidden = true;
    return p;
  }

  function empty(p, key, vars) {
    if (p.chart) { p.chart.destroy?.(); p.chart = null; }
    p.body.replaceChildren(Empty.node(key, { vars, compact: true }));
    p.note.textContent = '';
    p.data(null, null);
  }

  // ---- time series (uPlot) ----
  function loadLib() {
    if (window.uPlot) return Promise.resolve();
    const meta = document.querySelector('meta[name="lazy-script"][data-lib="uplot"]');
    return new Promise((resolve, reject) => {
      const s = mk('script');
      s.src = meta ? meta.content : '/static/vendor/uPlot.iife.min.js';
      s.onload = resolve;
      s.onerror = reject;
      document.head.append(s);
    });
  }
  // Categories take chart-1 to chart-8 in a stable order (ChartPanel).
  const PALETTE = ['--chart-1', '--chart-2', '--chart-3', '--chart-4', '--chart-5', '--chart-6', '--chart-7', '--chart-8'];
  const tip = mk('div', 'chart-tip');
  tip.hidden = true;
  document.addEventListener('DOMContentLoaded', () => document.body.append(tip));

  // timeseries draws spec.series over the store's range and redraws when
  // it changes. A series: { name, label, perLabel, pick(lines), scale }.
  // It answers a function that loads again.
  function timeseries(p, spec) {
    const st = spec.range;
    const fmt = spec.fmt || (v => String(v));
    async function load() {
      if (!p.el.isConnected) return;
      const stop = p.chart ? Feedback.updating(p.el) : Feedback.later(p.body, 4);
      await loadLib().catch(() => {});
      const to = Date.now(), from = to - st.span;
      // A chart may bring its own lines (fetch), such as counts from the
      // log store; otherwise its series come from the series store
      // (/api/v1/metrics, ADR O1), which picks the resolution itself.
      const series = spec.fetch ? [{ name: 'own' }] : spec.series;
      // A series with baseline also brings the same time a day before (a
      // week before for a week), drawn dashed.
      const shift = st.value === '7d' ? '168h' : '24h';
      const two = ls => (ls || []).map(l => ({ label: l.label, labels: l.labels, points: l.points.map(p => [p[0], p[1]]) }));
      const metric = s => json(`/api/v1/metrics?series=${encodeURIComponent(s.name)}&from=${from}&to=${to}&step=${st.step}`
        + Object.entries(s.labels || {}).map(([k, v]) => `&label.${encodeURIComponent(k)}=${encodeURIComponent(v)}`).join('')
        + (s.baseline ? '&baseline=' + shift : '')).then(r => r && { ...r, lines: two(r.lines), baseline: r.baseline && two(r.baseline) });
      const res = spec.fetch ? [await spec.fetch(from, to, st.step)] : await Promise.all(series.map(metric));
      const marks = await markers(from, to);
      stop();
      const failed = res.every(r => r === null);
      if (failed && p.chart) { p.note.textContent = 'The history could not be updated; this is the last answer.'; return; }
      if (failed) { p.body.replaceChildren(Empty.failed('The history could not be read.', load)); return; }
      const lines = [];
      series.forEach((s, i) => {
        const r = res[i];
        if (!r) return;
        const scale = s.scale || 1;
        const fixed = (r.lines || []).map(l => ({ label: s.perLabel ? l.label : (s.label || l.label), points: l.points.map(([t, v]) => [t, v * scale]) }));
        lines.push(...(s.pick ? s.pick(fixed) : fixed));
        if (s.baseline && r.baseline) {
          const base = r.baseline.map(l => ({ label: s.perLabel ? l.label : (s.label || l.label), points: l.points.map(([t, v]) => [t, v * scale]) }));
          const when = r.baseline_shift === '168h' ? 'same time last week' : 'same time yesterday';
          lines.push(...(s.pick ? s.pick(base) : base).map(l => ({ ...l, label: `${l.label}, ${when}`, kind: 'base' })));
        }
      });
      const withData = lines.filter(l => l.points.length);
      if (!withData.some(l => l.kind !== 'base')) return empty(p, 'traffic.history', { range: st.label });
      draw(p, withData, from, to, fmt, marks, st.value, spec, stepMs(st.step));
      // Collecting since: the history is shorter than the range.
      const first = Math.min(...withData.map(l => l.points[0][0]));
      const own = typeof spec.note === 'function' ? spec.note() : spec.note;
      p.note.textContent = first - from > st.span * 0.2 ? `Collecting since ${TQ.absolute(first)}; the range reaches further back.` : (own || '');
      // The table: one row per time, one column per line.
      const xs = [...new Set(withData.flatMap(l => l.points.map(x => x[0])))].sort((a, b) => a - b);
      const byLine = withData.map(l => new Map(l.points));
      p.data(['time', ...withData.map(l => l.label)], xs.map(x => [new Date(x).toISOString(), ...byLine.map(m => m.has(x) ? m.get(x) : '')]));
    }
    st.on(load);
    p.reload = load;
    drawn.add(p);
    load();
    return load;
  }

  // Colours come from the theme and sizes from the panel: a new theme or
  // window size draws every chart on the page again.
  const drawn = new Set();
  const redraw = () => { for (const p of drawn) { if (!p.el.isConnected) drawn.delete(p); else if (p.el.offsetParent) p.reload(); } };
  new MutationObserver(redraw).observe(document.documentElement, { attributes: true, attributeFilter: ['data-theme'] });
  let resizing = 0;
  addEventListener('resize', () => { clearTimeout(resizing); resizing = setTimeout(redraw, 250); });

  // The legend (ChartPanel): one swatch per line next to the chart; a
  // click shows or hides that line. Change marks get a swatch of their own.
  function legend(u, lines, color, marks, p) {
    const lg = mk('div', 'legend');
    lg.setAttribute('role', 'group');
    lg.setAttribute('aria-label', 'Lines');
    lines.forEach((l, i) => {
      const b = mk('button', 'legend-item' + (l.kind === 'base' ? ' base' : ''));
      b.type = 'button';
      b.setAttribute('aria-pressed', String(!p.hidden.has(l.label)));
      const sw = mk('i');
      sw.style.setProperty('--sw', color(i));
      b.append(sw, mk('span', '', l.label));
      b.onclick = () => {
        const on = b.getAttribute('aria-pressed') !== 'true';
        u().setSeries(i + 1, { show: on });
        b.setAttribute('aria-pressed', String(on));
        if (on) p.hidden.delete(l.label); else p.hidden.add(l.label);
      };
      lg.append(b);
    });
    if (marks.length) {
      const m = mk('span', 'legend-mark');
      m.append(mk('i'), mk('span', '', marks.length === 1 ? '1 change' : `${marks.length} changes`));
      lg.append(m);
    }
    return lg;
  }

  // The tooltip: the time under the cursor and every shown line's value
  // there, and the change near it.
  function showTip(u, data, lines, fmtOwn, marks, color) {
    const i = u.cursor.idx, left = u.cursor.left;
    if (i == null || left == null || left < 0) { tip.hidden = true; return; }
    const r = u.over.getBoundingClientRect();
    const rows = [mk('strong', '', TQ.absolute(data[0][i] * 1000))];
    lines.forEach((l, k) => {
      if (!u.series[k + 1].show || data[k + 1][i] == null) return;
      const row = mk('span', 'tip-row');
      const sw = mk('i');
      sw.style.setProperty('--sw', color(k));
      row.append(sw, mk('span', 'tip-label', l.label), mk('span', 'tip-value', fmtOwn(k + 1, i)));
      rows.push(row);
    });
    const near = marks.find(m => Math.abs(u.valToPos(m.t / 1000, 'x') - left) < 6);
    if (near) rows.push(mk('span', 'tip-mark', `${TQ.absolute(near.t)}: ${near.text}`));
    tip.replaceChildren(...rows);
    tip.hidden = false;
    const w = tip.offsetWidth || 280;
    tip.style.left = Math.max(8, Math.min(innerWidth - w - 8, r.left + left + 14)) + 'px';
    tip.style.top = (r.top + 8) + 'px';
  }

  // stepMs reads a bucket ("30s", "10m", "1h") in milliseconds.
  const stepMs = s => (parseInt(s, 10) || 30) * (s.endsWith('h') ? 3600e3 : s.endsWith('m') ? 60e3 : 1e3);

  function draw(p, lines, from, to, fmt, marks, rangeKey, spec, step = 0) {
    if (p.chart) { p.chart.destroy(); p.chart = null; }
    p.body.replaceChildren();
    const xs = [...new Set(lines.flatMap(l => l.points.map(pt => pt[0])))].sort((a, b) => a - b);
    // Where nothing was recorded for more than two buckets the lines break
    // instead of joining across the gap.
    if (step) for (let i = xs.length - 1; i > 0; i--) if (xs[i] - xs[i - 1] > 2.5 * step) xs.splice(i, 0, xs[i - 1] + step);
    const idx = new Map(xs.map((x, i) => [x, i]));
    const data = [xs.map(x => x / 1000)];
    for (const l of lines) {
      const ys = new Array(xs.length).fill(null);
      for (const [t, v] of l.points) ys[idx.get(t)] = v;
      data.push(ys);
    }
    const stacked = spec.stacked && lines.length > 1;
    if (stacked) for (let i = 2; i < data.length; i++) data[i] = data[i].map((v, j) => v == null && data[i - 1][j] == null ? null : (v || 0) + (data[i - 1][j] || 0));
    // Colours in a stable order for the main lines; a baseline takes its
    // line's colour, dashed and lighter.
    const order = [];
    let n = 0;
    for (const l of lines) order.push(l.kind === 'base' ? null : n++);
    const color = i => {
      if (order[i] == null) return css('--fg-subtle');
      return css(spec.colors?.[order[i]] || PALETTE[order[i] % PALETTE.length]);
    };
    const own = (si, di) => { const v = data[si][di]; if (v == null) return '–'; return fmt(stacked && si > 1 && data[si - 1][di] != null ? v - data[si - 1][di] : v); };
    const series = [{}, ...lines.map((l, i) => l.kind === 'base'
      ? { label: l.label, stroke: color(i), width: 1, dash: [4, 4], spanGaps: false }
      : { label: l.label, stroke: color(i), width: 1.5, spanGaps: false, fill: stacked ? color(i) + '24' : undefined })];
    let chart = null;
    const lg = legend(() => chart, lines, color, marks, p);
    p.body.append(lg);
    const grid = { stroke: css('--border'), width: 1 };
    // Axis labels: 11 px, or what the page asks for (wall mode reads from
    // across a room: --chart-axis-size).
    const axisPx = parseFloat(css('--chart-axis-size')) || 11;
    const font = axisPx + 'px ' + css('--font-sans');
    const opts = {
      // The plot fills the panel under its head and legend (fixed panel
      // heights keep a row aligned).
      width: Math.max(240, (p.body.clientWidth || p.el.clientWidth) - 32),
      height: spec.height || Math.max(120, (p.body.clientHeight || 200) - lg.offsetHeight - 8),
      scales: { x: { time: true, range: [from / 1000, to / 1000] }, y: { range: (u, min, max) => [0, max > 0 ? max * 1.1 : 1] } },
      axes: [
        { stroke: css('--fg-muted'), grid, ticks: { show: false }, font, ...(axisPx > 11 ? { size: Math.round(axisPx * 3) } : {}),
          values: (u, ts) => ts.map(t => rangeKey === '7d' ? new Date(t * 1000).toLocaleDateString([], { weekday: 'short', day: 'numeric' })
            : new Date(t * 1000).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit', hourCycle: 'h23' })) },
        { stroke: css('--fg-muted'), grid, ticks: { show: false }, font, size: Math.round(axisPx * 5.8), values: (u, vs) => vs.map(v => fmt(v)) },
      ],
      series,
      legend: { show: false },
      cursor: { sync: { key: spec.range.key }, points: { size: 5 } },
      hooks: {
        draw: [u => {
          const ctx = u.ctx;
          // Change marks: dashed vertical lines (ChartPanel).
          ctx.save();
          ctx.strokeStyle = css('--fg-muted');
          ctx.lineWidth = Math.max(1, devicePixelRatio);
          ctx.setLineDash([3 * devicePixelRatio, 3 * devicePixelRatio]);
          for (const m of marks) {
            const x = Math.round(u.valToPos(m.t / 1000, 'x', true));
            if (x < u.bbox.left || x > u.bbox.left + u.bbox.width) continue;
            ctx.beginPath();
            ctx.moveTo(x, u.bbox.top);
            ctx.lineTo(x, u.bbox.top + u.bbox.height);
            ctx.stroke();
          }
          ctx.restore();
        }],
        setCursor: [u => showTip(u, data, lines, own, marks, color)],
      },
    };
    chart = p.chart = new window.uPlot(opts, data, p.body);
    lines.forEach((l, i) => { if (p.hidden.has(l.label)) chart.setSeries(i + 1, { show: false }); });
    chart.over.addEventListener('mouseleave', () => { tip.hidden = true; });
  }

  // ---- top-N bars (our own, no library) ----
  // rows: [{ label, value, text, href }]; the longest bar is the largest
  // value; a bar links where its row leads.
  function bars(p, rows, { fmt = v => v.toLocaleString(), top = 10, total, emptyKey = 'charts.none', vars } = {}) {
    if (p.chart) { p.chart.destroy?.(); p.chart = null; }
    const shown = rows.filter(r => r.value > 0).sort((a, b) => b.value - a.value).slice(0, top);
    if (!shown.length) return empty(p, emptyKey, vars);
    const maxV = shown[0].value;
    const list = mk('ol', 'chart-bars');
    for (const r of shown) {
      const li = mk('li');
      const name = r.href ? mk('a', 'bar-label', r.label) : mk('span', 'bar-label', r.label);
      if (r.href) name.href = r.href;
      name.title = r.title || r.label;
      const track = mk('span', 'bar-track');
      const fill = mk('span', 'bar-fill');
      fill.style.width = `${Math.max(1, (r.value / maxV) * 100)}%`;
      track.append(fill);
      li.append(name, track, mk('span', 'bar-value', r.text || fmt(r.value)));
      list.append(li);
    }
    p.body.replaceChildren(list);
    const sum = total ?? rows.reduce((a, r) => a + (r.value || 0), 0);
    p.note.textContent = rows.length > shown.length ? `The top ${shown.length} of ${rows.length}; ${fmt(sum)} in all.` : '';
    p.data(['name', 'value'], shown.map(r => [r.label, r.value]));
  }

  // ---- utilisation gauge ----
  // gauge shows value against max: a bar, the share and the numbers; it
  // turns warning from warn and critical from crit (shares, 0 to 1).
  function gauge(p, value, max, { fmt = v => v.toLocaleString(), warn = 0.8, crit = 0.95, what = '' } = {}) {
    if (!max) return empty(p, 'charts.none');
    const share = Math.min(1, value / max);
    const box = mk('div', 'chart-gauge' + (share >= crit ? ' gauge-crit' : share >= warn ? ' gauge-warn' : ''));
    const track = mk('span', 'bar-track');
    const fill = mk('span', 'bar-fill');
    fill.style.width = `${Math.max(0.5, share * 100)}%`;
    track.append(fill);
    track.setAttribute('role', 'meter');
    track.setAttribute('aria-valuemin', '0');
    track.setAttribute('aria-valuemax', String(max));
    track.setAttribute('aria-valuenow', String(value));
    track.setAttribute('aria-label', p.title);
    box.append(mk('strong', 'gauge-share', `${(share * 100).toFixed(share < 0.1 ? 1 : 0)} %`), track,
      mk('span', 'gauge-numbers', `${fmt(value)} of ${fmt(max)}${what ? ' ' + what : ''}`));
    p.body.replaceChildren(box);
    p.note.textContent = '';
    p.data(['value', 'max'], [[value, max]]);
  }

  // ---- from the log store (ADR 0011) ----
  // logLines turns a histogram of the log store into lines, one per
  // value of the grouping field, as counts per second.
  function logLines(category, q, by, rename = v => v) {
    return async (from, to, step) => {
      const u = `/api/v1/logs/histogram?category=${category}&from=${from}&to=${to}&step=${step}&by=${by}&q=${encodeURIComponent(q || '')}`;
      const h = await json(u);
      if (!Array.isArray(h)) return null;
      const secs = (parseInt(step, 10) || 30) * (step.endsWith('h') ? 3600 : step.endsWith('m') ? 60 : 1);
      const byKey = new Map();
      for (const b of h) for (const [k, n] of Object.entries(b.counts)) {
        if (!byKey.has(k)) byKey.set(k, []);
        byKey.get(k).push([Date.parse(b.start), n / secs]);
      }
      return { lines: [...byKey].map(([k, points]) => ({ label: rename(k || 'other'), points })) };
    };
  }

  // top draws the most frequent values of a field of the log store.
  async function top(p, { range: st, category, q = '', field, n = 10, label = v => v, href, fmt, emptyKey = 'charts.none' }) {
    const load = async () => {
      if (!p.el.isConnected) return;
      const stop = p.body.childElementCount ? Feedback.updating(p.el) : Feedback.later(p.body, 4);
      const to = Date.now(), from = to - st.span;
      const rows = await json(`/api/v1/logs/top?category=${category}&field=${field}&n=${n}&from=${from}&to=${to}&q=${encodeURIComponent(q)}`);
      stop();
      if (!Array.isArray(rows)) return p.body.replaceChildren(Empty.failed('The log store could not be read.', load));
      bars(p, rows.map(r => ({ label: label(r.value), value: r.count, href: href?.(r.value) })), { fmt, emptyKey, top: n });
    };
    st.on(load);
    p.reload = load;
    return load();
  }

  // tile is one number that says something, with what it means.
  function tile(p, value, text, href) {
    const box = mk('div', 'chart-tile');
    const num = href ? mk('a', 'tile-num', String(value)) : mk('strong', 'tile-num', String(value));
    if (href) num.href = href;
    box.append(num, mk('span', 'tile-text', text));
    p.body.replaceChildren(box);
    p.note.textContent = '';
    p.data(['value'], [[value]]);
  }

  // ---- status grid ----
  // grid shows one tile per thing with its state (ok, warn, bad, off),
  // a name, a line of text and where it leads (ports, tunnels, peers).
  function grid(p, items, { emptyKey = 'charts.none' } = {}) {
    if (!items.length) return empty(p, emptyKey);
    const ul = mk('ul', 'chart-grid-tiles');
    for (const it of items) {
      const li = mk('li', 'tile-' + (it.state || 'off'));
      const name = it.href ? mk('a', 'tile-name', it.label) : mk('span', 'tile-name', it.label);
      if (it.href) name.href = it.href;
      li.append(name, mk('span', 'tile-line', it.text || ''));
      li.title = `${it.label}: ${{ ok: 'fine', warn: 'look at it', bad: 'down or failing', off: 'off' }[it.state || 'off']}${it.text ? ' · ' + it.text : ''}`;
      ul.append(li);
    }
    p.body.replaceChildren(ul);
    const by = s => items.filter(i => (i.state || 'off') === s).length;
    p.note.textContent = [by('ok') && `${by('ok')} fine`, by('warn') && `${by('warn')} to look at`, by('bad') && `${by('bad')} down`, by('off') && `${by('off')} off`].filter(Boolean).join(' · ');
    p.data(['name', 'state', 'detail'], items.map(i => [i.label, i.state || 'off', i.text || '']));
  }

  // ---- KPI tiles (docs/design/components/KpiTile) ----
  // kpi is one number that answers one question: label with its icon, the
  // value with its unit, a foot with its baseline or limit; the whole tile
  // leads to the filtered page. set({ value, unit, foot, tone }) paints it;
  // no value yet shows "–" and the foot says when it comes.
  function kpi({ label, icon = 'activity', href = '', id = '' } = {}) {
    const el = href ? mk('a', 'card kpi s3') : mk('div', 'card kpi s3');
    if (href) el.href = href;
    if (id) el.dataset.kpi = id;
    const lab = mk('span', 'kpi-label');
    const ns = 'http://www.w3.org/2000/svg';
    const svg = document.createElementNS(ns, 'svg');
    svg.setAttribute('class', 'i'); svg.setAttribute('aria-hidden', 'true');
    const use = document.createElementNS(ns, 'use');
    use.setAttribute('href', '/static/vendor/lucide/sprite.svg#' + icon);
    svg.append(use);
    lab.append(svg, mk('span', '', label));
    const value = mk('span', 'kpi-value', '–');
    const foot = mk('span', 'kpi-foot', 'Waiting for the first value');
    el.append(lab, value, foot);
    const set = ({ value: v, unit, foot: f, tone } = {}) => {
      value.replaceChildren(v == null || v === '' ? '–' : String(v));
      if (unit) value.append(mk('small', '', unit));
      foot.textContent = f || '';
      foot.className = 'kpi-foot' + (tone ? ' delta-' + tone : '');
    };
    return { el, set };
  }

  window.Charts = { RANGES, LABEL, range, picker, panel, timeseries, bars, gauge, empty, logLines, top, tile, grid, kpi };
})();
