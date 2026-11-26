// The topology's performance profile (docs/design/topology/perf.md):
// time to first render, frame rate while panning and zooming, main-thread
// long tasks during live updates, the JS heap over a long run, what is
// drawn, and whether anything moves when live data arrives. It runs
// against the size fixtures built into the binary: start the console with
// --topology-fixtures (perf-small, perf-normal, perf-scale).
//
// Live data: the map loads its graph again every 30 s (topology.js, the
// setInterval at the end; skipped for a fixture) and on the event
// testudo:infra-changed, both through show({ reload: true }). The script
// dispatches that event and answers the reload through page.route with the
// fixture's graph changed the way live data changes it (traffic on the
// links, clients coming and going, a link going down), so the page takes
// exactly the path a live update takes.
//
// Run it like ui-smoke.mjs (TESTUDO_URL, TESTUDO_PASSWORD, TESTUDO_CHROMIUM,
// TESTUDO_USER). Further settings:
//   TOPO_FIXTURES        perf-small,perf-normal,perf-scale
//   TOPO_VIEW            physical
//   TOPO_LIVE_SECONDS    60      the live minute
//   TOPO_LIVE_EVERY      30000,2000   update periods (ms) of the live minute
//   TOPO_SOAK_MINUTES    10      the long run (0 skips it); the fixtures run side by side
//   TOPO_SOAK_EVERY      2000    update period (ms) of the long run
//   TOPO_CPU_THROTTLE    1       slow the page's CPU down by this factor (CDP), e.g. 4 for a slow laptop
//   TOPO_OUT             <tmpdir>/ui-topology-perf (results.json, screenshots)
//   TOPO_IDLE_SECONDS    30      the idle measurement (0 skips it)
//   TOPO_BUDGETS         warn    the budgets of ADR R6: warn prints them, fail also exits 1 on a breach
// It prints one table per fixture and writes every number to results.json.
// It fails (exit 1) only when the page throws or the map does not draw.
import { createRequire } from 'node:module';
import { mkdirSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
const pw = await import(createRequire(process.cwd() + '/').resolve('playwright'));
const { chromium } = pw.chromium ? pw : pw.default;
const env = (k, d) => process.env[k] ?? d;
const base = env('TESTUDO_URL', 'http://127.0.0.1:18778') + '/';
const fixtures = env('TOPO_FIXTURES', 'perf-small,perf-normal,perf-scale').split(',').filter(Boolean);
const view = env('TOPO_VIEW', 'physical');
const liveSeconds = +env('TOPO_LIVE_SECONDS', 60);
const liveEvery = env('TOPO_LIVE_EVERY', '30000,2000').split(',').map(Number).filter(Boolean);
const soakMinutes = +env('TOPO_SOAK_MINUTES', 10);
const soakEvery = +env('TOPO_SOAK_EVERY', 2000);
const throttle = +env('TOPO_CPU_THROTTLE', 1);
const out = env('TOPO_OUT', join(tmpdir(), 'ui-topology-perf'));
const idleSeconds = +env('TOPO_IDLE_SECONDS', 30);
const budgetMode = env('TOPO_BUDGETS', 'warn');
mkdirSync(out, { recursive: true });
const browser = await chromium.launch({ ...(process.env.TESTUDO_CHROMIUM ? { executablePath: process.env.TESTUDO_CHROMIUM } : {}), args: ['--enable-precise-memory-info'] });
const errs = [];
const results = { started: new Date().toISOString(), base, view, throttle, chromium: browser.version(), fixtures: {} };
// TOPO_DEBUG=1 says each step on stderr.
const step = m => { if (process.env.TOPO_DEBUG) console.error('  .. ' + m); };
const round = (v, d = 1) => (Number.isFinite(v) ? Math.round(v * 10 ** d) / 10 ** d : v);
const median = a => { const s = [...a].sort((x, y) => x - y); return s.length ? s[Math.floor(s.length / 2)] : NaN; };
const pct = (a, p) => { const s = [...a].sort((x, y) => x - y); return s.length ? s[Math.min(s.length - 1, Math.floor(s.length * p))] : NaN; };

// ---- a signed-in page with the probes installed ---------------------------
async function newPage() {
  const ctx = await browser.newContext({ viewport: { width: 1440, height: 900 }, ignoreHTTPSErrors: !!process.env.TESTUDO_INSECURE });
  await ctx.addInitScript(() => {
    // Long tasks of the main thread, from the start.
    window.__lt = [];
    try { new PerformanceObserver(l => { for (const e of l.getEntries()) window.__lt.push({ t: e.startTime, d: e.duration }); }).observe({ type: 'longtask', buffered: true }); } catch { /* no longtask */ }
    // Time spent in the layout (topolayout.js), wrapped once it is there.
    window.__layout = [];
    const wrap = () => {
      // topolayout.js declares TopoLayout at the top level of a classic
      // script: a global binding, not a property of window.
      // eslint-disable-next-line no-undef
      const T = typeof TopoLayout !== 'undefined' ? TopoLayout : window.TopoLayout;
      if (!T || T.__wrapped) return !!T;
      const f = T.layout;
      T.layout = function (...a) { const t = performance.now(); try { return f.apply(this, a); } finally { window.__layout.push(performance.now() - t); } };
      T.__wrapped = true;
      return true;
    };
    window.__wrapLayout = wrap;
    document.addEventListener('DOMContentLoaded', wrap);
  });
  const page = await ctx.newPage();
  page.on('pageerror', e => errs.push(e.message));
  const cdp = await ctx.newCDPSession(page);
  if (throttle > 1) await cdp.send('Emulation.setCPUThrottlingRate', { rate: throttle });
  await cdp.send('Performance.enable');
  page.metrics = async () => Object.fromEntries((await cdp.send('Performance.getMetrics')).metrics.map(m => [m.name, m.value]));
  // The live variation: every reload of the graph is answered with the
  // fixture's graph changed per window mode (set from here).
  const live = { mode: 'same', n: 0 };
  await page.route(u => u.pathname === '/api/v1/topology', async route => {
    const res = await route.fetch();
    const g = await res.json();
    live.n++;
    vary(g, live.mode, live.n);
    await route.fulfill({ response: res, json: g });
  });
  await page.goto(base);
  await page.fill('input[name="username"]', env('TESTUDO_USER', 'testudo'));
  await page.fill('input[type="password"]', process.env.TESTUDO_PASSWORD);
  await page.keyboard.press('Enter');
  await page.waitForSelector('.nav-group-label', { state: 'attached' });
  await page.evaluate(() => window.__wrapLayout());
  return { page, ctx, live };
}

// vary changes a graph the way live data does: traffic on every link,
// clients on the counted groups, and one link that goes down and up.
function vary(g, mode, n) {
  if (mode === 'same') return;
  if (mode === 'traffic' || mode === 'all') for (const [i, e] of (g.edges || []).entries()) e.mbps = 50 + ((n * 37 + i * 101) % 900);
  if (mode === 'clients' || mode === 'all') {
    for (const [i, x] of (g.nodes || []).entries()) {
      if (x.kind !== 'edge-group' || !x.counts) continue;
      x.counts.clients = (x.counts.clients || 0) + ((n + i) % 7) - 3;
      x.label = x.label.replace(/\d+ clients/, x.counts.clients + ' clients');
    }
  }
  if (mode === 'state' || mode === 'all') {
    const e = (g.edges || []).find(x => x.kind === 'link' && /sw-core/.test(x.from));
    if (e && n % 2) { e.state = 'down'; e.since = new Date().toISOString(); }
  }
}

// until polls a condition in the page (waitForFunction evaluates a string,
// which the console's CSP refuses).
const until = async (page, fn, arg, ms = 30000) => {
  const end = Date.now() + ms;
  for (;;) {
    if (await page.evaluate(fn, arg).catch(() => false)) return;
    if (Date.now() > end) throw new Error('timed out: ' + fn.toString().slice(0, 120));
    await page.waitForTimeout(50);
  }
};

// openMap switches to the topology and answers the milliseconds from the
// switch to the first frame painted after Cytoscape holds the nodes, with
// the share of the graph request and the layout.
async function openMap(page, hash) {
  return page.evaluate(hash => new Promise((resolve, reject) => {
    const pane = document.querySelector('.pane[data-pane="topology"]');
    const prev = pane.topo?.cy;
    const lay0 = window.__layout.length;
    performance.clearResourceTimings();
    const t0 = performance.now();
    location.hash = hash;
    const tick = () => {
      const t = pane.topo;
      if (t && t.cy && t.cy !== prev && !t.cy.destroyed() && t.cy.nodes().length) {
        requestAnimationFrame(() => setTimeout(() => {
          const t1 = performance.now();
          const req = performance.getEntriesByType('resource').filter(r => r.name.includes('/api/v1/topology'));
          const lib = performance.getEntriesByType('resource').filter(r => /cytoscape/.test(r.name));
          resolve({ ms: t1 - t0, fetch: req.reduce((s, r) => s + r.duration, 0), lib: lib.reduce((s, r) => s + r.duration, 0),
            layout: window.__layout.slice(lay0).reduce((s, v) => s + v, 0), layouts: window.__layout.length - lay0 });
        }, 0));
        return;
      }
      if (performance.now() - t0 > 30000) return reject(new Error('the map did not draw'));
      requestAnimationFrame(tick);
    };
    requestAnimationFrame(tick);
  }), hash);
}

// counts says what is drawn.
const counts = page => page.evaluate(() => {
  const { res, cy } = document.querySelector('.pane[data-pane="topology"]').topo;
  const by = sel => cy.elements(sel).length;
  const lbl = k => res.labels.filter(l => l.kind === k).length;
  const ortho = res.edges.filter(e => e.points.every((p, i) => !i || p[0] === e.points[i - 1][0] || p[1] === e.points[i - 1][1])).length;
  return { cyNodes: cy.nodes().length, cyEdges: cy.edges().length, cyElements: cy.elements().length,
    boxes: by('node.node'), frames: by('node.frame'), texts: by('node.text'), badges: by('node.badge'), labels: by('node.lbl'),
    edgeLabels: lbl('edge'), frameLabels: lbl('frame'), rankLabels: lbl('rank'),
    // The zoom the map opens at, and the node names' size on screen then.
    zoom: Math.round(cy.zoom() * 100) / 100, textPx: Math.round(12.5 * cy.zoom() * 10) / 10,
    graphNodes: res.nodes.length, collapsed: res.collapsed.length, edges: res.edges.length, orthogonalEdges: ortho,
    canvas: [...document.querySelectorAll('#topo-graph canvas')].map(c => c.width + 'x' + c.height).join(' '),
    minimap: !document.getElementById('topo-mini').hidden };
});

// update dispatches one live update and measures it: the time to the
// painted frame, which nodes moved, whether the viewport and Cytoscape's
// elements survived.
const update = page => page.evaluate(() => new Promise(resolve => {
  const pane = document.querySelector('.pane[data-pane="topology"]');
  const { res: r0, cy } = pane.topo;
  const pos = new Map(cy.nodes('.node').map(n => [n.id(), { ...n.position() }]));
  const sample = cy.nodes('.node')[0];
  const vp = { zoom: cy.zoom(), pan: { ...cy.pan() } };
  const lay0 = window.__layout.length;
  // The time Cytoscape spends replacing the elements (topology.js paint:
  // cy.batch(remove all; add all)).
  if (!cy.__timed) {
    const b = cy.batch.bind(cy);
    cy.batch = fn => { const t = performance.now(); try { return b(fn); } finally { (window.__batch ||= []).push(performance.now() - t); } };
    cy.__timed = true;
  }
  const bat0 = (window.__batch ||= []).length;
  performance.clearResourceTimings();
  const t0 = performance.now();
  document.dispatchEvent(new Event('testudo:infra-changed'));
  const tick = () => {
    const t = pane.topo;
    if (t.res !== r0) {
      requestAnimationFrame(() => setTimeout(() => {
        const ms = performance.now() - t0;
        let moved = 0, gone = 0;
        for (const [id, p] of pos) {
          const e = t.cy.getElementById(id);
          if (!e.length) { gone++; continue; }
          const q = e.position();
          if (Math.abs(q.x - p.x) > 0.5 || Math.abs(q.y - p.y) > 0.5) moved++;
        }
        resolve({ ms, moved, gone, nodes: pos.size, sameCy: t.cy === cy, replaced: sample ? sample.removed() : null,
          viewportKept: t.cy.zoom() === vp.zoom && t.cy.pan().x === vp.pan.x && t.cy.pan().y === vp.pan.y,
          layout: window.__layout.slice(lay0).reduce((s, v) => s + v, 0),
          batch: window.__batch.slice(bat0).reduce((s, v) => s + v, 0),
          fetch: performance.getEntriesByType('resource').filter(r => r.name.includes('/api/v1/topology') && r.startTime >= t0).reduce((s, r) => s + r.duration, 0) });
      }, 0));
      return;
    }
    if (performance.now() - t0 > 20000) return resolve({ ms: NaN, timeout: true });
    requestAnimationFrame(tick);
  };
  requestAnimationFrame(tick);
}));

// repaint sets the address (a selection, an expanded group) and answers
// the milliseconds to the painted frame of the new layout.
const repaint = (page, hash) => page.evaluate(hash => new Promise(resolve => {
  const pane = document.querySelector('.pane[data-pane="topology"]');
  const r0 = pane.topo.res, lay0 = window.__layout.length, t0 = performance.now();
  location.hash = hash;
  const tick = () => {
    if (pane.topo.res !== r0) return requestAnimationFrame(() => setTimeout(() => resolve({ ms: performance.now() - t0, layout: window.__layout.slice(lay0).reduce((s, v) => s + v, 0) }), 0));
    if (performance.now() - t0 > 20000) return resolve({ ms: NaN });
    requestAnimationFrame(tick);
  };
  requestAnimationFrame(tick);
}), hash);

// fps counts frames while the mouse pans and the wheel zooms the map.
async function fps(page) {
  const box = await page.locator('#topo-graph').boundingBox();
  await page.evaluate(() => {
    const f = window.__fps = { frames: [], run: true, renders: 0 };
    const cy = document.querySelector('.pane[data-pane="topology"]').topo.cy;
    f.off = () => cy.off('render', f.on);
    f.on = () => { f.renders++; };
    cy.on('render', f.on);
    let last = performance.now();
    const tick = now => { f.frames.push(now - last); last = now; if (f.run) requestAnimationFrame(tick); };
    requestAnimationFrame(tick);
  });
  const t0 = Date.now();
  const cx = box.x + box.width / 2, cy = box.y + box.height / 2;
  for (let round = 0; round < 2; round++) {
    // Pan: drag on empty space in a square.
    await page.mouse.move(cx, cy);
    await page.mouse.down();
    for (const [dx, dy] of [[1, 0], [0, 1], [-1, 0], [0, -1]]) {
      for (let i = 0; i < 30; i++) await page.mouse.move(cx + dx * i * 8, cy + dy * i * 8);
    }
    await page.mouse.up();
    // Zoom: the wheel in and out.
    for (let i = 0; i < 20; i++) { await page.mouse.wheel(0, i < 10 ? -120 : 120); await page.waitForTimeout(30); }
  }
  const wall = Date.now() - t0;
  const f = await page.evaluate(() => { const f = window.__fps; f.run = false; f.off(); return { frames: f.frames.slice(1), renders: f.renders }; });
  const total = f.frames.reduce((s, v) => s + v, 0);
  return { seconds: round(total / 1000, 2), fps: round(f.frames.length / (total / 1000)), p95: round(pct(f.frames, 0.95)), worst: round(Math.max(...f.frames)),
    over50: f.frames.filter(v => v > 50).length, renders: f.renders, wall };
}

// liveMinute runs the live updates for a while at one period: long tasks,
// the update times, what moved.
async function liveMinute(page, live, every, seconds) {
  const t0 = await page.evaluate(() => performance.now());
  const m0 = await page.metrics();
  const ups = [];
  const end = Date.now() + seconds * 1000;
  live.mode = 'all';
  while (Date.now() < end) {
    const t = Date.now();
    ups.push(await update(page));
    const wait = every - (Date.now() - t);
    if (wait > 0 && Date.now() + wait <= end) await page.waitForTimeout(wait); else if (wait > 0) await page.waitForTimeout(Math.max(0, end - Date.now()));
  }
  live.mode = 'same';
  const m1 = await page.metrics();
  const lt = await page.evaluate(t0 => window.__lt.filter(e => e.t >= t0), t0);
  const ms = ups.map(u => u.ms).filter(Number.isFinite);
  return { every, seconds, updates: ups.length, longTasks: lt.length, longTaskMs: round(lt.reduce((s, e) => s + e.d, 0)), longestTask: round(Math.max(0, ...lt.map(e => e.d))),
    // Main-thread time of the page over the run (CDP Performance metrics):
    // all tasks, and the share running script.
    busyMs: round((m1.TaskDuration - m0.TaskDuration) * 1000), scriptMs: round((m1.ScriptDuration - m0.ScriptDuration) * 1000),
    batchMedian: round(median(ups.map(u => u.batch))),
    updateMedian: round(median(ms)), updateMax: round(Math.max(...ms)), layoutMedian: round(median(ups.map(u => u.layout))), fetchMedian: round(median(ups.map(u => u.fetch))),
    moved: Math.max(...ups.map(u => u.moved || 0)), replacedEveryTime: ups.every(u => u.replaced), viewportKept: ups.every(u => u.viewportKept), sameCy: ups.every(u => u.sameCy) };
}

const heap = async page => {
  const s = await page.context().newCDPSession(page);
  await s.send('HeapProfiler.collectGarbage');
  const h = await s.send('Runtime.getHeapUsage');
  await s.detach();
  return h.usedSize / 1048576;
};

// ---- per fixture ---------------------------------------------------------------
const hashOf = (fx, v = view) => `#/live/topology?view=${v}&fixture=${fx}`;
for (const fx of fixtures) {
  console.log(`\n== ${fx} (${view})`);
  const { page, ctx, live } = await newPage();
  const r = results.fixtures[fx] = {};
  // First render: cold (the first map of this page: Cytoscape and the icons
  // load), then warm three times (another view in between, so the map is
  // built anew).
  r.cold = await openMap(page, hashOf(fx));
  const warm = [];
  for (let i = 0; i < 3; i++) {
    await openMap(page, hashOf(fx, view === 'logical' ? 'physical' : 'logical'));
    await page.waitForTimeout(300);
    warm.push(await openMap(page, hashOf(fx)));
  }
  r.warm = { ms: round(median(warm.map(w => w.ms))), fetch: round(median(warm.map(w => w.fetch))), layout: round(median(warm.map(w => w.layout))), layouts: warm[0].layouts };
  r.cold = { ms: round(r.cold.ms), fetch: round(r.cold.fetch), lib: round(r.cold.lib), layout: round(r.cold.layout), layouts: r.cold.layouts };
  await page.waitForTimeout(500);
  step('counts');
  r.drawn = await counts(page);
  await page.screenshot({ path: join(out, `${fx}.png`) });
  // Idle: does anything render or animate with no input and no data?
  step('idle');
  r.idle = await page.evaluate(() => new Promise(res => {
    const cy = document.querySelector('.pane[data-pane="topology"]').topo.cy;
    let n = 0; const on = () => n++;
    cy.on('render', on);
    const t0 = performance.now();
    setTimeout(() => { cy.off('render', on); res({ seconds: 5, renders: n, longTasks: window.__lt.filter(e => e.t >= t0).length }); }, 5000);
  }));
  // Positions under each kind of change, one update each.
  step('positions');
  r.positions = {};
  for (const mode of ['same', 'traffic', 'clients', 'state']) {
    live.mode = mode;
    const u = await update(page);
    r.positions[mode] = { moved: u.moved, of: u.nodes, gone: u.gone, ms: round(u.ms), fetch: round(u.fetch), layout: round(u.layout), batch: round(u.batch), replaced: u.replaced, viewportKept: u.viewportKept };
  }
  live.mode = 'same';
  step('pan');
  r.pan = await fps(page);
  // Back to the fitted view the operator opens on.
  await page.click('#topo-fit');
  await page.waitForTimeout(300);
  // Focus on the first switch: port names on its links only (T6).
  step('focus');
  r.focus = await page.evaluate(() => {
    const t = document.querySelector('.pane[data-pane="topology"]').topo;
    const sw = t.res.nodes.find(n => n.kind === 'switch') || t.res.nodes[0];
    t.cy.getElementById('N:' + sw.id).emit('tap');
    return sw.id;
  });
  await page.waitForTimeout(800);
  r.focused = await page.evaluate(() => {
    const t = document.querySelector('.pane[data-pane="topology"]').topo;
    const g = document.getElementById('topo-graph').getBoundingClientRect();
    const sheet = document.querySelector('aside.sheet')?.getBoundingClientRect();
    return { edgeLabels: t.res.labels.filter(l => l.kind === 'edge').length, focusedEdges: t.res.edges.filter(e => e.focused).length,
      faded: t.res.nodes.filter(n => n.faded).length, sheetOverMap: !!sheet && sheet.left < g.right && sheet.right > g.left, mapWidth: Math.round(g.width), sheetWidth: sheet ? Math.round(sheet.width) : 0 };
  });
  await page.screenshot({ path: join(out, `${fx}-focus.png`) });
  await page.keyboard.press('Escape');
  await page.waitForTimeout(400);
  await page.evaluate(() => { if (typeof Sheet !== 'undefined' && Sheet.isOpen()) Sheet.closeNow(); });
  step('expand');
  // Everything expanded: every collapsed group and "more" opened (the
  // operator's worst case; the budget no longer applies to opened groups).
  let groups = [];
  for (let i = 0; i < 4; i++) {
    const more = await page.evaluate(() => { const t = document.querySelector('.pane[data-pane="topology"]').topo; return [...t.res.collapsed, ...t.res.nodes.filter(n => n.type === 'more').map(n => n.id)]; });
    if (!more.length) break;
    groups = [...new Set([...groups, ...more])];
    r.expandMs = round((await repaint(page, hashOf(fx) + '&group=' + groups.join(','))).ms);
  }
  // An opened group keeps the viewport; Fit shows the whole map.
  await page.click('#topo-fit');
  await page.waitForTimeout(300);
  r.expanded = await counts(page);
  if (groups.length) {
    live.mode = 'all';
    const u = await update(page);
    live.mode = 'same';
    r.expandedUpdate = { ms: round(u.ms), layout: round(u.layout), batch: round(u.batch), moved: u.moved };
    await page.screenshot({ path: join(out, `${fx}-expanded.png`) });
    r.expandedPan = await fps(page);
  }
  await repaint(page, hashOf(fx) + '&group=');
  await page.evaluate(() => { if (typeof Sheet !== 'undefined' && Sheet.isOpen()) Sheet.closeNow(); });
  // A click on a node: focus is a new layout and a full redraw.
  step('select');
  r.select = await page.evaluate(() => new Promise(resolve => {
    const pane = document.querySelector('.pane[data-pane="topology"]');
    const t = pane.topo, r0 = t.res, n = t.res.nodes.find(x => x.kind === 'switch') || t.res.nodes[0];
    const t0 = performance.now();
    t.cy.getElementById('N:' + n.id).emit('tap');
    const tick = () => (pane.topo.res !== r0 ? requestAnimationFrame(() => setTimeout(() => resolve(Math.round(performance.now() - t0)), 0))
      : performance.now() - t0 > 20000 ? resolve(NaN) : requestAnimationFrame(tick));
    requestAnimationFrame(tick);
  }));
  await page.keyboard.press('Escape');
  await page.evaluate(() => { if (typeof Sheet !== 'undefined' && Sheet.isOpen()) Sheet.closeNow(); });
  await page.waitForTimeout(400);
  step('live');
  r.live = [];
  for (const every of liveEvery) r.live.push(await liveMinute(page, live, every, liveSeconds));
  r.heapAfterLive = round(await heap(page), 2);
  const c = r.drawn, w = r.warm;
  console.log(`first render   cold ${r.cold.ms} ms (lib ${r.cold.lib}, fetch ${r.cold.fetch}, layout ${r.cold.layout}); warm ${w.ms} ms (fetch ${w.fetch}, layout ${w.layout}, ${w.layouts} layout runs)`);
  console.log(`fitted zoom    ${c.zoom} (node names ${c.textPx} px on screen)`);
  console.log(`drawn          ${c.cyElements} Cytoscape elements (${c.cyNodes} nodes: ${c.boxes} boxes, ${c.frames} frames, ${c.texts} texts, ${c.labels} labels, ${c.badges} badges; ${c.cyEdges} edges); ${c.graphNodes} graph nodes, ${c.collapsed} groups collapsed; ${c.edgeLabels} edge labels; ${c.orthogonalEdges}/${c.edges} edges orthogonal; minimap ${c.minimap ? 'shown' : 'hidden'}`);
  console.log(`idle 5 s       ${r.idle.renders} renders, ${r.idle.longTasks} long tasks`);
  console.log(`pan and zoom   ${r.pan.fps} fps over ${r.pan.seconds} s, p95 frame ${r.pan.p95} ms, worst ${r.pan.worst} ms, ${r.pan.over50} frames > 50 ms, ${r.pan.renders} renders`);
  for (const [m, p] of Object.entries(r.positions)) console.log(`update ${m.padEnd(8)} ${p.moved}/${p.of} nodes moved, ${p.ms} ms (fetch ${p.fetch}, layout ${p.layout}, element replacement ${p.batch} ms), elements replaced ${p.replaced}, viewport kept ${p.viewportKept}`);
  for (const l of r.live) console.log(`live ${l.seconds} s @${l.every / 1000} s  ${l.updates} updates, median ${l.updateMedian} ms to the painted frame (fetch ${l.fetchMedian}, layout ${l.layoutMedian}, element replacement ${l.batchMedian}), max ${l.updateMax} ms; main thread busy ${l.busyMs} ms (script ${l.scriptMs} ms); ${l.longTasks} long tasks, ${l.longTaskMs} ms in them, longest ${l.longestTask} ms; up to ${l.moved} nodes moved`);
  console.log(`focus          ${r.focused.edgeLabels} edge labels with ${r.focused.focusedEdges} focused links; ${r.focused.faded} nodes faded; inspector ${r.focused.sheetOverMap ? 'over' : 'beside'} the map (${r.focused.sheetWidth} of ${r.focused.mapWidth} px)`);
  const e = r.expanded;
  console.log(`expanded       ${e.cyElements} Cytoscape elements, ${e.graphNodes} graph nodes, ${e.frames} frames, fitted zoom ${e.zoom} (names ${e.textPx} px); opened in ${r.expandMs ?? 0} ms; an update ${r.expandedUpdate?.ms ?? '-'} ms (layout ${r.expandedUpdate?.layout ?? '-'} ms, element replacement ${r.expandedUpdate?.batch ?? '-'} ms, ${r.expandedUpdate?.moved ?? '-'} moved); pan ${r.expandedPan?.fps ?? '-'} fps, worst frame ${r.expandedPan?.worst ?? '-'} ms`);
  console.log(`select a node  ${r.select} ms to the painted focus`);
  console.log(`heap           ${r.heapAfterLive} MB after the live runs`);
  await ctx.close();
}

// ---- idle: what the map costs once nobody looks at it (ADR R2) -------------------------
// Main-thread time over the same quiet stretch on Flows in a page that
// never opened the map, on the idle map, and on Flows after the map.
if (idleSeconds > 0) {
  const fx = fixtures[fixtures.length - 1];
  const quiet = async page => {
    await page.waitForTimeout(2000);
    const m0 = await page.metrics();
    await page.waitForTimeout(idleSeconds * 1000);
    const m1 = await page.metrics();
    return round((m1.TaskDuration - m0.TaskDuration) * 1000 * 60 / idleSeconds);
  };
  const a = await newPage();
  await a.page.evaluate(() => { location.hash = '#/live/flows'; });
  const never = await quiet(a.page);
  await a.ctx.close();
  const b = await newPage();
  await openMap(b.page, hashOf(fx));
  const onMap = await quiet(b.page);
  await b.page.evaluate(() => { location.hash = '#/live/flows'; });
  const after = await quiet(b.page);
  const cyAlive = await b.page.evaluate(() => { const c = document.querySelector('.pane[data-pane="topology"]').topo?.cy; return !!c && !c.destroyed(); });
  await b.ctx.close();
  results.idle = { fixture: fx, seconds: idleSeconds, neverMsPerMin: never, mapMsPerMin: onMap, afterMapMsPerMin: after, cytoscapeAliveAfterLeaving: cyAlive };
  console.log(`\n== idle (${fx}, ${idleSeconds} s each, main thread per minute)\nFlows, map never opened ${never} ms; the idle map ${onMap} ms; Flows after the map ${after} ms; Cytoscape after leaving: ${cyAlive ? 'running' : 'stopped'}`);
}

// ---- the long run: every fixture side by side ---------------------------------------
if (soakMinutes > 0) {
  console.log(`\n== long run: ${soakMinutes} min, an update every ${soakEvery / 1000} s`);
  const runs = await Promise.all(fixtures.map(async fx => {
    const { page, ctx, live } = await newPage();
    await openMap(page, hashOf(fx));
    await page.waitForTimeout(1000);
    const samples = [{ min: 0, mb: await heap(page), updates: 0 }];
    let updates = 0;
    const t0 = Date.now();
    live.mode = 'all';
    let next = t0 + 60000;
    while (Date.now() - t0 < soakMinutes * 60000) {
      const t = Date.now();
      await update(page);
      updates++;
      if (Date.now() >= next) { samples.push({ min: round((Date.now() - t0) / 60000, 2), mb: await heap(page), updates }); next += 60000; }
      const wait = soakEvery - (Date.now() - t);
      if (wait > 0) await page.waitForTimeout(wait);
    }
    samples.push({ min: round((Date.now() - t0) / 60000, 2), mb: await heap(page), updates });
    await ctx.close();
    return [fx, samples];
  }));
  for (const [fx, s] of runs) {
    // Least squares over the samples after the first minute (warm-up).
    const pts = s.filter(x => x.min >= 1);
    const n = pts.length, mx = pts.reduce((a, p) => a + p.updates, 0) / n, my = pts.reduce((a, p) => a + p.mb, 0) / n;
    const slope = pts.reduce((a, p) => a + (p.updates - mx) * (p.mb - my), 0) / (pts.reduce((a, p) => a + (p.updates - mx) ** 2, 0) || 1);
    const per = s[s.length - 1].updates / s[s.length - 1].min; // updates per minute in this run
    const soak = results.fixtures[fx] ||= {};
    soak.soak = { minutes: soakMinutes, every: soakEvery, samples: s.map(x => ({ ...x, mb: round(x.mb, 2) })), start: round(s[0].mb, 2), end: round(s[s.length - 1].mb, 2),
      kbPerUpdate: round(slope * 1024, 2), updates: s[s.length - 1].updates,
      // One hour of real live data is 120 reloads (every 30 s); the run did that many after this many minutes.
      at1hReal: round(s[s.length - 1].mb + slope * Math.max(0, 120 - s[s.length - 1].updates), 2),
      at1hThisRate: round(my + slope * (per * 60 - mx), 2) };
    console.log(`${fx.padEnd(12)} heap ${soak.soak.start} -> ${soak.soak.end} MB over ${soak.soak.updates} updates; trend ${soak.soak.kbPerUpdate} KB/update; at 1 h of live data (120 reloads) ${soak.soak.at1hReal} MB; at 1 h at this run's rate ${soak.soak.at1hThisRate} MB`);
  }
}

// ---- the budgets (ADR R6) ----------------------------------------------------------
const budgets = [];
const budget = (what, ok, got) => budgets.push({ what, ok: !!ok, got });
for (const [fx, r] of Object.entries(results.fixtures)) {
  if (!r.warm) continue;
  budget(`${fx}: first render from cache < 400 ms`, r.warm.ms < 400, r.warm.ms + ' ms');
  budget(`${fx}: pan and zoom at 60 fps, worst frame < 33 ms`, r.pan.fps >= 58 && r.pan.worst < 33, `${r.pan.fps} fps, ${r.pan.worst} ms`);
  for (const l of r.live || []) budget(`${fx}: no long task > 50 ms with an update every ${l.every / 1000} s`, l.longestTask <= 50, l.longestTask + ' ms');
  const same = Object.values(r.positions || {});
  budget(`${fx}: a data-only update adds and removes no element`, same.every(p => !p.replaced), same.map(p => p.replaced).join(','));
  budget(`${fx}: node names >= 10 px when fitted`, r.drawn.textPx >= 10, r.drawn.textPx + ' px');
  if (r.expandedUpdate) budget(`${fx}, everything open: layout <= 8 ms`, r.expandedUpdate.layout <= 8, r.expandedUpdate.layout + ' ms');
  if (r.soak) budget(`${fx}: heap < 16 MB over the long run`, r.soak.end < 16 && r.soak.at1hThisRate < 16, `${r.soak.end} MB, ${r.soak.at1hThisRate} MB at 1 h`);
}
if (results.idle) {
  const i = results.idle;
  budget('idle: Flows after the map costs what it does when the map was never opened (+10 %, +50 ms)', i.afterMapMsPerMin <= i.neverMsPerMin * 1.1 + 50 && !i.cytoscapeAliveAfterLeaving, `${i.afterMapMsPerMin} vs ${i.neverMsPerMin} ms/min`);
}
results.budgets = budgets;
console.log('\n== budgets (ADR R6)');
for (const b of budgets) console.log(`${b.ok ? 'ok  ' : 'FAIL'} ${b.what} (${b.got})`);
const breached = budgets.filter(b => !b.ok).length;

results.pageErrors = errs;
writeFileSync(join(out, 'results.json'), JSON.stringify(results, null, 2));
console.log(`\nresults: ${join(out, 'results.json')}`);
if (errs.length) console.log('page errors:\n  ' + [...new Set(errs)].join('\n  '));
await browser.close();
process.exit(errs.length || (budgetMode === 'fail' && breached) ? 1 : 0);
