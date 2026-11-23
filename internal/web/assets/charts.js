// The dashboard's charts (uPlot, ADR 0005): throughput, drops, the
// connection table and the probes' latency over one time range the user
// picks, with one cursor across all of them, a dashed baseline (the same
// time a day or a week before) and a mark for every committed change, so
// "did we break it" is answered by looking.
(function () {
  'use strict';
  const pane = document.querySelector('.pane[data-pane="dashboard"]');
  const after = pane && pane.querySelector('.attention');
  if (!pane) return;
  const mk = (tag, cls, text) => { const n = document.createElement(tag); if (cls) n.className = cls; if (text != null) n.textContent = text; return n; };
  const active = () => pane.classList.contains('active');

  // Ranges and the bucket each is drawn in; the baseline is a day before,
  // or a week before for a week.
  const RANGES = { '15m': [15 * 60e3, '30s', '24h'], '1h': [3600e3, '30s', '24h'], '24h': [86400e3, '10m', '24h'], '7d': [7 * 86400e3, '1h', '168h'] };
  const RANGE_LABEL = { '15m': '15 min', '1h': '1 h', '24h': '24 h', '7d': '7 days' };
  const BASE_LABEL = { '24h': 'same time yesterday', '168h': 'same time last week' };
  let range = '1h';

  // Containers' bridges and veths carry the same bytes as the uplinks.
  const counted = l => !/^(lo|docker|br-|veth|virbr|cni|flannel|cilium|kube)/.test(l);
  const sum = lines => {
    const m = new Map();
    for (const l of lines) for (const [t, v] of l.points) m.set(t, (m.get(t) || 0) + v);
    return [...m].sort((a, b) => a[0] - b[0]);
  };
  const CHARTS = [
    { id: 'throughput', title: 'Throughput', unit: 'bit/s', fmt: v => TQ.bits(v), href: '#/live/ifaces',
      series: [{ name: 'throughput_rx', label: 'received', pick: ls => [{ label: 'received', points: sum(ls.filter(l => counted(l.label))) }] },
        { name: 'throughput_tx', label: 'sent', pick: ls => [{ label: 'sent', points: sum(ls.filter(l => counted(l.label))) }] }] },
    { id: 'drops', title: 'Dropped by the firewall', unit: 'packets/s', fmt: v => (v >= 100 ? Math.round(v) : v.toFixed(1)) + ' /s', href: '#/live/logs',
      series: [{ name: 'drops', label: 'dropped' }] },
    { id: 'conntrack', title: 'Connection table', unit: '% full', fmt: v => v.toFixed(v < 10 ? 1 : 0) + ' %', href: '#/live/sessions',
      series: [{ name: 'conntrack_pct', label: 'full' }] },
    { id: 'latency', title: 'Latency to the probe targets', unit: 'ms', fmt: v => (v >= 100 ? Math.round(v) : v.toFixed(1)) + ' ms', href: '#/live/probes',
      series: [{ name: 'sample:latency', scale: 1 / 1000, perLabel: true }] },
  ];

  // ---- the frame: range picker, four panels ----
  const section = mk('section', 'card dash-charts');
  section.setAttribute('aria-label', 'Over time');
  const head = mk('div', 'card-head');
  const picker = mk('div', 'range-pick');
  picker.setAttribute('role', 'group');
  picker.setAttribute('aria-label', 'Time range');
  for (const r of Object.keys(RANGES)) {
    const b = mk('button', '', RANGE_LABEL[r]);
    b.type = 'button';
    b.dataset.range = r;
    b.addEventListener('click', () => setRange(r));
    picker.append(b);
  }
  const updated = mk('span', 'muted');
  head.append(mk('h2', '', 'Over time'), mk('div', 'card-tools'));
  head.lastChild.append(updated, picker);
  const grid = mk('div', 'chart-grid');
  section.append(head, grid);
  if (after) after.after(section); else pane.prepend(section);
  const panels = {};
  for (const c of CHARTS) {
    const p = mk('div', 'chart-panel');
    p.dataset.chart = c.id;
    const h = mk('h3');
    const a = mk('a', '', c.title);
    a.href = c.href;
    h.append(a, mk('span', 'muted', ' ' + c.unit));
    const plot = mk('div', 'chart-plot');
    const note = mk('p', 'chart-note muted');
    p.append(h, plot, note);
    grid.append(p);
    panels[c.id] = { panel: p, plot, note, chart: null };
  }
  const tip = mk('div', 'chart-tip');
  tip.hidden = true;
  document.body.append(tip);

  // ---- data ----
  const json = async u => { try { const r = await fetch(u, { credentials: 'same-origin' }); return r.ok ? r.json() : null; } catch { return null; } };
  let markers = [];
  async function load() {
    if (!active()) return;
    // The charts keep what they show until the new answer is drawn.
    const stop = Feedback.updating(pane);
    try { await loadNow(); } finally { stop(); }
  }
  async function loadNow() {
    const [span, step, base] = RANGES[range];
    const to = Date.now(), from = to - span;
    const q = (name, withBase) => json(`/api/series?name=${encodeURIComponent(name)}&from=${from}&to=${to}&step=${step}` + (withBase ? '&baseline=' + base : ''));
    const hist = await json('/api/v1/history?limit=200');
    markers = (Array.isArray(hist) ? hist : []).filter(h => {
      const t = Date.parse(h.time);
      return t >= from && t <= to;
    }).map(h => ({ t: Date.parse(h.time), text: `Change ${h.index} by ${h.actor || 'someone'}: ` + (h.changes || []).slice(0, 3).map(c => `${c.type} ${c.kind} ${c.name || ''}`.trim()).join(', ')
      + ((h.changes || []).length > 3 ? ` and ${h.changes.length - 3} more` : '') }));
    await Promise.all(CHARTS.map(async c => {
      const res = await Promise.all(c.series.map(s => q(s.name, !s.perLabel)));
      const lines = [];
      c.series.forEach((s, i) => {
        const r = res[i];
        if (!r) return;
        const scale = s.scale || 1;
        const fix = ls => ls.map(l => ({ ...l, points: l.points.map(([t, v]) => [t, v * scale]) }));
        let main = s.pick ? s.pick(r.lines) : fix(r.lines).map(l => ({ label: s.perLabel ? l.label : s.label, points: l.points }));
        // Many targets: the five slowest lately, the rest on their page.
        if (s.perLabel && main.length > 5) {
          const late = l => { const p = l.points.slice(-5); return p.reduce((a, x) => a + x[1], 0) / (p.length || 1); };
          c.more = main.length - 5;
          main = main.sort((a, b) => late(b) - late(a)).slice(0, 5);
        } else if (s.perLabel) c.more = 0;
        lines.push(...main.map(l => ({ ...l, kind: 'main' })));
        if (r.baseline && !s.perLabel) {
          const b = s.pick ? s.pick(r.baseline) : fix(r.baseline).map(l => ({ label: s.label, points: l.points }));
          lines.push(...b.map(l => ({ ...l, label: l.label + ', ' + BASE_LABEL[r.baseline_shift], kind: 'base' })));
        }
      });
      draw(c, lines, from, to, res.some(r => r === null));
    }));
    updated.textContent = 'Updated ' + new Date().toLocaleTimeString([], { hourCycle: 'h23' });
  }

  // ---- drawing ----
  const css = n => getComputedStyle(document.documentElement).getPropertyValue(n).trim();
  function draw(c, lines, from, to, failed) {
    const p = panels[c.id];
    const withData = lines.filter(l => l.kind === 'main' && l.points.length);
    if (!failed && !withData.length) p.note.replaceChildren(Empty.node('traffic.history', { vars: { range: RANGE_LABEL[range] }, compact: true }));
    else p.note.textContent = failed ? 'The history could not be read.' : c.more ? `The five slowest of ${c.more + 5} targets; all of them under Probes.` : '';
    // A refresh that failed keeps the last picture, and says so.
    if (failed && p.chart) { p.note.textContent = 'The history could not be updated; this is the last answer.'; return; }
    p.panel.classList.toggle('empty', !withData.length);
    if (p.chart) { p.chart.destroy(); p.chart = null; }
    if (!withData.length || !window.uPlot) return;
    // One time axis for every line: the union of their times.
    const xs = [...new Set(lines.flatMap(l => l.points.map(pt => pt[0])))].sort((a, b) => a - b);
    const idx = new Map(xs.map((x, i) => [x, i]));
    const data = [xs.map(x => x / 1000)];
    for (const l of lines) {
      const ys = new Array(xs.length).fill(null);
      for (const [t, v] of l.points) ys[idx.get(t)] = v;
      data.push(ys);
    }
    const palette = [css('--accent-blue'), css('--fg-dim'), css('--accent-pink'), css('--accent-orange'), css('--accent')];
    let n = 0;
    const series = [{}, ...lines.map(l => l.kind === 'base'
      ? { label: l.label, stroke: css('--fg-faint'), width: 1, dash: [4, 4], value: (u, v) => v == null ? '–' : c.fmt(v) }
      : { label: l.label, stroke: palette[n++ % palette.length], width: 1.5, value: (u, v) => v == null ? '–' : c.fmt(v), spanGaps: false })];
    const grid = { stroke: css('--border-soft'), width: 1 };
    const axisFont = '11px ' + css('--font-ui');
    const opts = {
      width: Math.max(260, p.plot.clientWidth), height: 160,
      scales: { x: { time: true, range: [from / 1000, to / 1000] }, y: { range: (u, min, max) => [0, max > 0 ? max * 1.1 : 1] } },
      axes: [
        // One clock everywhere: 24-hour times, the day for a week.
        { stroke: css('--fg-dim'), grid, ticks: { show: false }, font: axisFont,
          values: (u, ts) => ts.map(t => range === '7d'
            ? new Date(t * 1000).toLocaleDateString([], { weekday: 'short', day: 'numeric' })
            : new Date(t * 1000).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit', hourCycle: 'h23' })) },
        { stroke: css('--fg-dim'), grid, ticks: { show: false }, font: axisFont, size: 64, values: (u, vs) => vs.map(v => c.fmt(v)) },
      ],
      series,
      legend: { live: true },
      cursor: { sync: { key: 'testudo-dash' }, points: { size: 5 } },
      hooks: {
        // Changes as thin vertical marks over the plot.
        draw: [u => {
          const ctx = u.ctx;
          ctx.save();
          ctx.setLineDash([]);
          ctx.strokeStyle = css('--accent-yellow');
          ctx.lineWidth = Math.max(1, devicePixelRatio);
          for (const m of markers) {
            const x = Math.round(u.valToPos(m.t / 1000, 'x', true));
            if (x < u.bbox.left || x > u.bbox.left + u.bbox.width) continue;
            ctx.beginPath();
            ctx.moveTo(x, u.bbox.top);
            ctx.lineTo(x, u.bbox.top + u.bbox.height);
            ctx.stroke();
          }
          ctx.restore();
        }],
        // Near a mark, say which change it was.
        setCursor: [u => {
          const left = u.cursor.left;
          if (left == null || left < 0) { tip.hidden = true; return; }
          const near = markers.find(m => Math.abs(u.valToPos(m.t / 1000, 'x') - left) < 6);
          if (!near) { tip.hidden = true; return; }
          const r = u.over.getBoundingClientRect();
          tip.textContent = `${TQ.absolute(near.t)}: ${near.text}`;
          tip.hidden = false;
          tip.style.left = Math.min(innerWidth - 340, r.left + left + 12) + 'px';
          tip.style.top = (r.top + 8) + 'px';
        }],
      },
    };
    p.chart = new window.uPlot(opts, data, p.plot);
  }

  // ---- range, address, preferences ----
  function setRange(r, quiet) {
    if (!RANGES[r]) return;
    range = r;
    for (const b of picker.children) b.setAttribute('aria-pressed', String(b.dataset.range === r));
    if (!quiet) {
      if (typeof Prefs !== 'undefined') Prefs.set('dashboard:range', r);
      const [path, search = ''] = location.hash.split('?');
      const q = new URLSearchParams(search);
      q.set('range', r);
      history.replaceState(history.state, '', path + '?' + q.toString());
    }
    load();
  }
  function loadLib() {
    if (window.uPlot) return Promise.resolve();
    const meta = document.querySelector('meta[name="lazy-script"][data-lib="uplot"]');
    return new Promise((resolve, reject) => {
      const s = document.createElement('script');
      s.src = meta ? meta.content : '/static/vendor/uPlot.iife.min.js';
      s.onload = resolve;
      s.onerror = reject;
      document.head.append(s);
    });
  }
  const start = async () => {
    await loadLib().catch(() => {});
    const fromURL = new URLSearchParams(location.hash.split('?')[1] || '').get('range');
    if (typeof Prefs !== 'undefined') await Prefs.load();
    setRange(fromURL || (typeof Prefs !== 'undefined' && Prefs.get('dashboard:range')) || '1h', true);
  };
  start();
  setInterval(() => { if (active()) load(); }, 30000);
  document.querySelector('.tab[data-tab="dashboard"]')?.addEventListener('click', () => setTimeout(load, 50));
  // Colours come from the theme; a new theme redraws.
  new MutationObserver(() => load()).observe(document.documentElement, { attributes: true, attributeFilter: ['data-theme'] });
  let resizing = null;
  addEventListener('resize', () => { clearTimeout(resizing); resizing = setTimeout(() => { if (active()) load(); }, 200); });
})();
