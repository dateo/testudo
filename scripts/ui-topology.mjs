// The topology (prompt 12, docs/design/topology) in a real browser,
// against the scenarios built into the binary: start the console with
// --topology-fixtures. For each view it checks that Cytoscape draws what
// topolayout.js computed (node boxes and every edge's route, measured from
// Cytoscape's rendered geometry) and that the drawn picture passes the
// layout's own checks (no overlaps, no label over a node, no edge through
// a node); then focus, the inspector, search, As table, the keyboard and
// the redirect of the old physical map. Screenshots at 1440 x 900 in light
// and dark go to $TESTUDO_SHOTS (default ./ui-topology/), cut below the
// top bar. Run it like ui-smoke.mjs (TESTUDO_URL, TESTUDO_PASSWORD,
// TESTUDO_CHROMIUM, TESTUDO_USER).
import { createRequire } from 'node:module';
import { mkdirSync } from 'node:fs';
const pw = await import(createRequire(process.cwd() + '/').resolve('playwright'));
const { chromium } = pw.chromium ? pw : pw.default;
const browser = await chromium.launch(process.env.TESTUDO_CHROMIUM ? { executablePath: process.env.TESTUDO_CHROMIUM } : {});
const base = (process.env.TESTUDO_URL || 'http://127.0.0.1:18778') + '/';
const out = process.env.TESTUDO_SHOTS || 'ui-topology';
mkdirSync(out, { recursive: true });
let fails = 0;
const check = (ok, what) => { console.log((ok ? 'ok   ' : 'FAIL ') + what); if (!ok) fails++; };
const ctx = await browser.newContext({ viewport: { width: 1440, height: 900 }, ignoreHTTPSErrors: !!process.env.TESTUDO_INSECURE });
const page = await ctx.newPage();
const errs = [];
page.on('pageerror', e => errs.push(e.message));
const shot = async name => {
  const top = await page.evaluate(() => Math.ceil(document.querySelector('.topbar')?.getBoundingClientRect().bottom || 0));
  await page.screenshot({ path: `${out}/${name}.png`, clip: { x: 0, y: top, width: 1440, height: 900 - top } });
};
const theme = async dark => {
  await page.emulateMedia({ colorScheme: dark ? 'dark' : 'light' });
  await page.evaluate(d => document.documentElement.setAttribute('data-theme', d ? 'dark' : 'light'), dark);
  await page.waitForTimeout(400);
};
await page.goto(base);
await page.fill('input[name="username"]', process.env.TESTUDO_USER || 'testudo');
await page.fill('input[type="password"]', process.env.TESTUDO_PASSWORD);
await page.keyboard.press('Enter');
await page.waitForSelector('.nav-group-label', { state: 'attached' });

// until polls a condition in the page (waitForFunction evaluates a string,
// which the console's CSP refuses).
const until = async (fn, arg, ms = 15000) => {
  const end = Date.now() + ms;
  for (;;) {
    if (await page.evaluate(fn, arg).catch(() => false)) return;
    if (Date.now() > end) throw new Error('timed out: ' + fn.toString().slice(0, 120));
    await page.waitForTimeout(100);
  }
};
const open = async hash => {
  await page.goto(base + hash);
  await until(() => location.hash.startsWith('#/live/topology'));
  await until(() => {
    const t = document.querySelector('.pane[data-pane="topology"]')?.topo;
    return t && t.cy && !t.cy.destroyed() && t.cy.nodes().length > 0;
  });
  await page.waitForTimeout(600);
};

// drawn compares Cytoscape's geometry with the computed layout and runs the
// layout's checks on what is drawn.
const drawn = () => page.evaluate(() => {
  const { res, cy, layout } = document.querySelector('.pane[data-pane="topology"]').topo;
  const probs = [];
  const near = (a, b, tol = 1.5) => Math.abs(a - b) <= tol;
  const nodes = res.nodes.map(n => {
    const e = cy.getElementById('N:' + n.id);
    const p = e.position();
    const w = e.width(), h = e.height();
    if (!near(p.x, n.cx) || !near(p.y, n.cy) || !near(w, n.w) || !near(h, n.h)) probs.push(`node ${n.id} drawn at ${p.x},${p.y} ${w}x${h}, computed ${n.cx},${n.cy} ${n.w}x${n.h}`);
    return { ...n, x: p.x - w / 2, y: p.y - h / 2, w, h };
  });
  const edges = res.edges.map(ed => {
    const e = cy.getElementById('E:' + ed.id);
    const s = e.sourceEndpoint(), t = e.targetEndpoint();
    const mids = e.hasClass('bent') ? e.segmentPoints() || [] : [];
    const pts = [[s.x, s.y], ...mids.map(m => [m.x, m.y]), [t.x, t.y]].map(([x, y]) => [Math.round(x * 2) / 2, Math.round(y * 2) / 2]);
    if (pts.length !== ed.points.length || pts.some((p, i) => !near(p[0], ed.points[i][0]) || !near(p[1], ed.points[i][1]))) {
      probs.push(`edge ${ed.id} drawn ${JSON.stringify(pts)}, computed ${JSON.stringify(ed.points)}`);
    }
    // Snap to the computed lines within the tolerance, so the orthogonality
    // check measures the route, not rounding.
    return { ...ed, points: pts.map((p, i) => (ed.points[i] && near(p[0], ed.points[i][0]) && near(p[1], ed.points[i][1]) ? ed.points[i] : p)) };
  });
  probs.push(...layout.check({ ...res, nodes, edges }));
  return { probs, shapes: res.shapes, collapsed: res.collapsed, nodes: res.nodes.length, edges: res.edges.length };
});

const views = [
  ['logical', '#/live/topology?view=logical&fixture=logical'],
  ['sites', '#/live/topology?view=sites&fixture=logical'],
  ['physical', '#/live/topology?view=physical&fixture=physical'],
  ['scale', '#/live/topology?view=physical&fixture=scale'],
  ['scale-search', '#/live/topology?view=physical&fixture=scale&q=3c:7c:3f:12:9a:01'],
];
for (const [name, hash] of views) {
  await theme(false);
  await open(hash);
  const d = await drawn();
  check(!d.probs.length, `${name}: drawn as computed and clean (${d.nodes} nodes, ${d.edges} edges)${d.probs.length ? '\n     ' + d.probs.slice(0, 6).join('\n     ') : ''}`);
  if (name.startsWith('scale')) check(d.shapes <= 60, `${name}: ${d.shapes} shapes (at most 60)`);
  const miniShown = await page.evaluate(() => !document.querySelector('#topo-mini').hidden);
  if (name === 'logical' || name === 'physical') check(!miniShown, `${name}: no minimap while the whole map is in view`);
  if (name === 'scale-search') check(miniShown, `${name}: the minimap shows where the view is`);
  await shot(name + '-light');
  await theme(true);
  await page.waitForTimeout(300);
  const dd = await drawn();
  check(!dd.probs.length, `${name}: the same in dark`);
  await shot(name + '-dark');
}
await theme(false);

// Determinism: a reload gives the same positions.
await open('#/live/topology?view=physical&fixture=scale');
const pos1 = await page.evaluate(() => JSON.stringify(document.querySelector('.pane[data-pane="topology"]').topo.cy.nodes().map(n => [n.id(), n.position()])));
await page.reload();
await open('#/live/topology?view=physical&fixture=scale');
const pos2 = await page.evaluate(() => JSON.stringify(document.querySelector('.pane[data-pane="topology"]').topo.cy.nodes().map(n => [n.id(), n.position()])));
check(pos1 === pos2, 'a reload draws the same positions');

// Focus and the inspector: sw-floor2, its links and neighbours stay.
await open('#/live/topology?view=physical&fixture=physical');
await page.evaluate(() => document.querySelector('.pane[data-pane="topology"]').topo.cy.getElementById('N:d:sw-floor2').emit('tap'));
await page.waitForSelector('.sheet .topo-insp-title');
await page.waitForTimeout(500); // the sheet slides in
const focus = await page.evaluate(() => {
  const { cy } = document.querySelector('.pane[data-pane="topology"]').topo;
  return { hash: location.hash, faded: cy.nodes('.node.faded').map(n => n.id()).sort(), kept: cy.nodes('.node').not('.faded').map(n => n.id()).sort(),
    sheet: document.querySelector('.sheet .topo-insp-title h2')?.textContent, links: document.querySelectorAll('.sheet .topo-links li').length };
});
check(focus.hash.includes('focus=d%3Asw-floor2') || focus.hash.includes('focus=d:sw-floor2'), 'focus is in the address');
check(JSON.stringify(focus.kept) === JSON.stringify(['N:d:sw-core-01', 'N:d:sw-floor1', 'N:d:sw-floor2', 'N:edge:sw-floor2']), 'focus keeps the node and its neighbours: ' + focus.kept.join(' '));
check(focus.faded.length >= 4, `the rest fades (${focus.faded.length})`);
check(focus.sheet === 'sw-floor2' && focus.links >= 3, 'the inspector shows the switch and its links');
check(await page.evaluate(() => [...document.querySelectorAll('.pane[data-pane="topology"]')].some(p => p.topo.res.labels.some(l => l.text.startsWith('Gi1/0/49')))), 'port names show on the focused links');
await shot('physical-focus-light');
await theme(true);
await shot('physical-focus-dark');
await theme(false);
await page.keyboard.press('Escape'); // the sheet
await page.waitForTimeout(200);
await page.keyboard.press('Escape'); // the focus
await page.waitForTimeout(300);
check(await page.evaluate(() => !location.hash.includes('focus=') && document.querySelector('.pane[data-pane="topology"]').topo.cy.nodes('.faded').length === 0), 'Escape ends the focus');

// Search from the toolbar, on the scale scenario.
await open('#/live/topology?view=physical&fixture=scale');
await page.fill('#topo-q', '10.30.0.41');
await page.keyboard.press('Enter');
await until(() => !document.querySelector('#topo-result').hidden && /Found/.test(document.querySelector('#topo-result').textContent));
await page.waitForTimeout(500);
const found = await page.evaluate(() => ({
  text: document.querySelector('#topo-result').textContent, port: document.querySelector('#topo-result a')?.getAttribute('href'),
  lit: document.querySelector('.pane[data-pane="topology"]').topo.cy.edges('.path').length, hash: location.hash,
}));
check(/sw-b-floor1-1/.test(found.text) && /Gi1\/0\/14/.test(found.text), 'the search says where it is plugged in');
check(found.port === '#/live/netdev-port?id=sw-b-floor1-1&port=Gi1%2F0%2F14', 'Open port goes to the port: ' + found.port);
check(found.lit === 3, `the path's three links are highlighted (${found.lit})`);
check(found.hash.includes('q=10.30.0.41'), 'the search is in the address');
const sd = await drawn();
check(!sd.probs.length && sd.collapsed.includes('b:building a') && !sd.collapsed.includes('b:building b'), 'only the groups on the path open');

// As table follows the search.
await page.click('#topo-as-table');
await page.waitForSelector('#topo-table:not([hidden]) table');
const rows = await page.evaluate(() => document.querySelectorAll('#topo-table table:first-of-type tbody tr').length);
check(rows === 4, `As table lists the path's nodes (${rows})`);
await shot('scale-table-light');
await page.click('#topo-as-table');

// Keyboard: Tab walks the nodes in rank order.
await open('#/live/topology?view=physical&fixture=physical');
await page.focus('#topo-graph');
await page.keyboard.press('Tab');
const first = await page.evaluate(() => document.querySelector('#topo-announce').textContent);
check(/^fw-fra-01 · 02/.test(first), 'Tab starts at the firewalls: ' + first);
await page.keyboard.press('Tab');
await page.keyboard.press('Enter');
await page.waitForTimeout(300);
check(await page.evaluate(() => location.hash.includes('focus=')), 'Enter selects');

// Opening a group, and its address.
await open('#/live/topology?view=physical&fixture=scale');
await page.evaluate(() => document.querySelector('.pane[data-pane="topology"]').topo.cy.getElementById('N:b:building a').emit('tap'));
await until(() => location.hash.includes('group='));
await page.waitForTimeout(500);
const og = await drawn();
check(!og.probs.length && !og.collapsed.includes('b:building a') && og.shapes <= 60, `opening Building A keeps the budget (${og.shapes} shapes)`);

// The old physical map leads here, with its search.
await page.goto(base + '#/live/infrastructure?q=sw-core-01');
await until(() => location.hash.startsWith('#/live/topology'));
check(await page.evaluate(() => location.hash === '#/live/topology?view=physical&q=sw-core-01'), 'the old address redirects: ' + await page.evaluate(() => location.hash));

check(!errs.length, 'no page errors' + (errs.length ? ': ' + errs.join('; ') : ''));
await browser.close();
console.log(fails ? `${fails} failed` : 'all passed');
process.exit(fails ? 1 : 0);
