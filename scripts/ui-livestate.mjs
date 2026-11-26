// Live data must not take the page from under the operator (defect 1 in
// docs/testing/defects.md). For pages with sub-tabs it selects a tab that
// is not the first, scrolls, puts the focus on a control and types into a
// field; then it lets live data arrive and checks that the tab, the
// address, the scroll position, the focus and the typed text are what
// they were. Two kinds of live data reach the console:
//   * /api/live (app.js connectLive): the engine's snapshot and patches,
//     about one a second. The script waits for real pushes (counted through
//     Testudo.onLive, the subscription every live view uses); when the
//     console sends none it pushes the last snapshot again through the live
//     store, which is what app.js does with every message.
//   * /api/v1/events (config.js listen): model changes. The script makes
//     one from outside the page (a host object written through the API in
//     the same session, as another tab would), and removes it afterwards.
// The SideSheet cases open an object, select a tab or start editing it,
// type, and check that nothing typed is lost and the sheet stays.
//
// Run it like ui-smoke.mjs (TESTUDO_URL, TESTUDO_PASSWORD, TESTUDO_CHROMIUM,
// TESTUDO_USER). It needs a console with the engine running (testudo web);
// the Overview's reload on a push waits up to 15 s, so the run takes about
// two minutes. Exit 1 when a check fails.
import { createRequire } from 'node:module';
const pw = await import(createRequire(process.cwd() + '/').resolve('playwright'));
const { chromium } = pw.chromium ? pw : pw.default;
const browser = await chromium.launch(process.env.TESTUDO_CHROMIUM ? { executablePath: process.env.TESTUDO_CHROMIUM } : {});
const base = (process.env.TESTUDO_URL || 'http://127.0.0.1:18778') + '/';
let fails = 0;
const check = (ok, what) => { console.log((ok ? 'ok   ' : 'FAIL ') + what); if (!ok) fails++; };
const ctx = await browser.newContext({ viewport: { width: 1440, height: 760 }, ignoreHTTPSErrors: !!process.env.TESTUDO_INSECURE });
// A sheet with unsaved input asks before it closes; the walk never wants
// the native dialog to stall it.
await ctx.addInitScript(() => { window.confirm = () => false; });
const page = await ctx.newPage();
const errs = [];
page.on('pageerror', e => errs.push(e.message));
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
    if (await page.evaluate(fn, arg).catch(() => false)) return true;
    if (Date.now() > end) return false;
    await page.waitForTimeout(100);
  }
};
// Count the pushes as every live view sees them.
await until(() => !!window.Testudo?.onLive);
// The counter is never paused ({ always: true }), so it counts pushes
// while the page is paused too.
await page.evaluate(() => { window.__pushes = 0; window.Testudo.onLive(() => { window.__pushes++; }, { always: true }); });

// state says what the operator has in front of them: the address, the
// selected tabs of the view (the section's bar and any tabs inside it),
// the scroll position of whatever scrolls the view, the focused control
// and what is typed in it, and the sheet.
const state = () => page.evaluate(() => {
  const pane = document.querySelector('.pane.active');
  const scroller = (() => {
    for (let n = pane; n && n !== document.documentElement; n = n.parentElement) {
      if (n.scrollHeight > n.clientHeight + 4 && /auto|scroll/.test(getComputedStyle(n).overflowY)) return n;
    }
    return document.scrollingElement;
  })();
  const sel = root => [...(root?.querySelectorAll('[role=tab][aria-selected=true], .cfg-bar button.active') || [])].map(t => t.textContent.trim().replace(/\s+/g, ' '));
  const a = document.activeElement;
  const sheet = document.querySelector('aside.sheet');
  return {
    hash: location.hash,
    pane: pane?.dataset.pane,
    tabs: sel(pane),
    sheetTabs: sel(sheet),
    scroll: Math.round(scroller.scrollTop),
    focus: a && a !== document.body ? (a.getAttribute('aria-label') || a.name || a.id || a.textContent.trim().slice(0, 30) || a.tagName) : 'body',
    focusConnected: !!a && a.isConnected && a !== document.body,
    typed: a && 'value' in a ? a.value : null,
    filter: pane?.querySelector('input[aria-label="Filter rows"], input[type=search]')?.value ?? null,
    sheet: !!sheet && !sheet.hidden,
    // A panel shown as its table, series switched off in a legend.
    panelTables: [...(pane?.querySelectorAll('.chart-tool[aria-pressed=true]') || [])].length,
    seriesOff: [...(pane?.querySelectorAll('.legend-item[aria-pressed=false]') || [])].length,
  };
});
// scrollMid scrolls the view's scroller half way (the page must be taller
// than the window to say anything about scroll).
const scrollMid = () => page.evaluate(() => {
  const pane = document.querySelector('.pane.active');
  for (let n = pane; n && n !== document.documentElement; n = n.parentElement) {
    if (n.scrollHeight > n.clientHeight + 4 && /auto|scroll/.test(getComputedStyle(n).overflowY)) { n.scrollTop = Math.round((n.scrollHeight - n.clientHeight) / 2); return n.scrollTop; }
  }
  const s = document.scrollingElement;
  s.scrollTop = Math.round((s.scrollHeight - s.clientHeight) / 2);
  return s.scrollTop;
});
// pushes waits for n live pushes from now; without any it pushes the last
// snapshot again through the live store, as app.js does.
async function pushes(n) {
  const at = await page.evaluate(() => window.__pushes);
  if (await until(k => window.__pushes >= k, at + n, 8000)) return 'real';
  await page.evaluate(k => { for (let i = 0; i < k; i++) window.Testudo.stores.live.set({ ...window.Testudo.liveState() }); }, n);
  return 'simulated';
}
// overviewReload waits for the Overview to answer again after a push (at
// most every 15 s on a push, and every 30 s anyway).
async function overviewReload(area) {
  const seen = await page.evaluate(a => performance.getEntriesByType('resource').filter(r => r.name.includes('/api/v1/overviews/' + a)).length, area);
  const how = await pushes(1);
  const ok = await until(([a, k]) => performance.getEntriesByType('resource').filter(r => r.name.includes('/api/v1/overviews/' + a)).length > k, [area, seen], 35000);
  await page.waitForTimeout(800);
  return ok ? how : 'none';
}
// modelChange writes a host object from outside the page; the change event
// reaches every open console.
const made = [];
async function modelChange() {
  const name = 'livestate-' + Date.now().toString(36) + '-' + made.length;
  const r = await page.request.post(base + 'api/v1/hosts', { data: { name, addresses: ['192.0.2.' + (10 + made.length)] } });
  if (r.ok()) made.push((await r.json()).id);
  await page.waitForTimeout(2500);
  return r.ok();
}
const compare = (label, a, b, keys) => {
  for (const k of keys) check(JSON.stringify(a[k]) === JSON.stringify(b[k]), `${label}: ${k} kept (${JSON.stringify(a[k])} -> ${JSON.stringify(b[k])})`);
};
const go = async hash => {
  await page.evaluate(h => { location.hash = h; }, hash);
  await page.waitForTimeout(1500);
};

// ---- 1. Overview: the "What is different" tabs ----------------------------------
// The Overview reloads on a push (overview-page.js) and draws every panel
// again: the panel's tabs start on the first, a panel shown as its table
// and a series switched off come back as they started.
{
  await go('#/live/dashboard');
  await until(() => document.querySelectorAll('.pane.active .ovp-tabs [role=tab]').length > 1, null, 20000);
  // Wait for the first reload after opening, so the next one is the push's.
  await overviewReload('home');
  // A panel as its table, one series off, the second tab, scrolled, the
  // focus on that tab.
  // (The panel tools show on hover; a click from the page is the same.)
  await page.evaluate(() => {
    [...document.querySelectorAll('.pane.active .chart-tool')].find(b => b.textContent === 'Table')?.click();
    document.querySelector('.pane.active .legend-item')?.click();
  });
  const tab = page.locator('.pane.active .ovp-tabs [role=tab]').nth(1);
  await tab.click();
  await tab.focus();
  await scrollMid();
  const a = await state();
  const how = await overviewReload('home');
  const b = await state();
  console.log(`  Overview: live push ${how}`);
  compare('Overview, second tab of What is different', a, b, ['hash', 'tabs', 'scroll', 'focus', 'panelTables', 'seriesOff']);
  check(b.focusConnected, 'Overview: the focused tab is still in the page');
  // The chosen tab is in the address and comes back with it.
  check(/[?&]tab\.[^=]+=/.test(b.hash), `Overview: the chosen tab is in the address (${b.hash})`);
  await page.reload();
  await until(() => document.querySelectorAll('.pane.active .ovp-tabs [role=tab]').length > 1, null, 20000);
  await page.waitForTimeout(500);
  const c = await state();
  check(JSON.stringify(c.tabs) === JSON.stringify(a.tabs), `Overview: the chosen tab comes back with the address (${JSON.stringify(c.tabs)})`);
  await page.evaluate(() => { window.__pushes = 0; window.Testudo.onLive(() => { window.__pushes++; }, { always: true }); });
}

// ---- 2. Live views with sub-tabs: the second tab, a filter typed ------------------
// Tabs that are views (Traffic › Flows, Sessions › Sessions, Logs ›
// Authentication) are in the address; the view is drawn again on every push.
for (const [label, hash] of [['Traffic › Flows', '#/live/flows'], ['Sessions › Sessions', '#/live/sessions'], ['Health › Subsystems', '#/live/health'],
  ['Logs › Authentication & access', '#/live/logs?cat=access'], ['Devices › Devices', '#/live/devices']]) {
  await go(hash);
  const box = page.locator('.pane.active input[type=search]:visible, .pane.active .dt-search input:visible').first();
  if (await box.count()) { await box.click(); await page.keyboard.type('10.', { delay: 20 }); }
  // The table writes its filter into the address and filters after a
  // pause; the state is taken once that has settled.
  await page.waitForTimeout(1200);
  await scrollMid();
  const a = await state();
  const how = await pushes(3);
  await page.waitForTimeout(300);
  const b = await state();
  console.log(`  ${label}: live push ${how}`);
  compare(label, a, b, ['hash', 'tabs', 'scroll', 'focus', 'typed', 'filter']);
}

// ---- 3. A list of objects while the model changes elsewhere -----------------------
// config.js answers a change event with route(), which draws the view again.
{
  // An empty list has no filter box: one host first.
  await modelChange();
  await go('#/hosts');
  const box = page.locator('.pane.active input[aria-label="Filter rows"]:visible').first();
  await box.waitFor({ timeout: 10000 }).catch(() => {});
  check(await box.count() > 0, 'Hosts: the list has its filter box');
  if (await box.count()) { await box.click(); await page.keyboard.type('liv', { delay: 20 }); }
  await page.waitForTimeout(1200);
  await scrollMid();
  const a = await state();
  check(await modelChange(), 'Hosts: a host written from outside the page');
  const b = await state();
  compare('Objects › Hosts, model changed elsewhere', a, b, ['hash', 'tabs', 'scroll', 'focus', 'typed', 'filter']);
}

// ---- 4. SideSheet: an object's tab, then the form in edit --------------------------
{
  if (!made.length) await modelChange();
  await go('#/hosts?open=' + made[0]);
  await until(() => !!document.querySelector('aside.sheet [role=tab]'), null, 10000);
  const hist = page.locator('aside.sheet [role=tab]', { hasText: 'History' }).first();
  if (await hist.count()) await hist.click();
  await page.waitForTimeout(400);
  const a = await state();
  await pushes(3);
  check(await modelChange(), 'Sheet: another host written from outside the page');
  const b = await state();
  compare('SideSheet, History tab of a host', a, b, ['hash', 'sheet', 'sheetTabs']);

  // Edit: type into the description and keep the focus there.
  const edit = page.locator('aside.sheet button', { hasText: 'Edit' }).first();
  if (await edit.count()) await edit.click();
  const field = page.locator('aside.sheet textarea:visible, aside.sheet input[name=description]:visible, aside.sheet input[type=text]:visible').first();
  await field.waitFor({ timeout: 5000 }).catch(() => {});
  if (await field.count()) { await field.click(); await page.keyboard.press('End'); await page.keyboard.type(' typed while live', { delay: 15 }); }
  const c = await state();
  await pushes(3);
  check(await modelChange(), 'Edit: another host written from outside the page');
  const d = await state();
  compare('SideSheet, form in edit', c, d, ['hash', 'sheet', 'focus', 'typed']);
  check(!!c.typed && c.typed === d.typed, 'SideSheet, form in edit: nothing typed is lost');
  await page.keyboard.press('Escape');
}

// ---- 5. Pause: views get nothing until Resume, then the newest once --------------
{
  await go('#/live/flows');
  await page.evaluate(() => { window.__probe = 0; window.Testudo.onLive(() => { window.__probe++; }); });
  await page.click('#ctx-pause');
  check(await page.evaluate(() => window.Testudo.paused), 'Pause: the page is paused');
  const before = await page.evaluate(() => window.__probe);
  await pushes(2);
  await page.waitForTimeout(300);
  const held = await page.evaluate(() => ({ probe: window.__probe, text: document.getElementById('pause-state')?.textContent || '', shown: !document.getElementById('pause-state')?.hidden }));
  check(held.probe === before, `Pause: views get no updates while paused (${before} -> ${held.probe})`);
  check(held.shown && /Paused at .*\d+ updates? waiting/.test(held.text), `Pause: the bar says how many wait ("${held.text}")`);
  // Read right at the click: the next real push follows within a second.
  const after = await page.evaluate(() => {
    document.getElementById('ctx-pause').click();
    return { probe: window.__probe, paused: window.Testudo.paused, shown: !document.getElementById('pause-state')?.hidden };
  });
  check(!after.paused && after.probe === before + 1 && !after.shown, `Pause: Resume hands the newest state once (${before} -> ${after.probe})`);
}

// ---- 6. The object in the sheet changed or deleted elsewhere ---------------------
{
  await modelChange();
  const id = made[made.length - 1];
  await go('#/hosts?open=' + id);
  await until(() => !!document.querySelector('aside.sheet'), null, 10000);
  await page.waitForTimeout(500);
  const cur = await (await page.request.get(base + 'api/v1/hosts/' + id)).json();
  await page.request.put(base + 'api/v1/hosts/' + id, { data: { ...cur, description: 'changed elsewhere' }, headers: { 'If-Match': String(cur.version) } });
  const changed = await until(() => /Changed by .* at \d\d:\d\d/.test(document.querySelector('aside.sheet .sheet-notice')?.textContent || ''), null, 8000);
  check(changed, 'Sheet: an object changed elsewhere says by whom and when');
  check(await page.evaluate(() => [...document.querySelectorAll('aside.sheet .sheet-notice button')].some(b => b.textContent === 'Show changes')), 'Sheet: it offers Show changes');
  const now = await (await page.request.get(base + 'api/v1/hosts/' + id)).json();
  await page.request.delete(base + 'api/v1/hosts/' + id, { headers: { 'If-Match': String(now.version) } });
  const gone = await until(() => /Deleted by .* at \d\d:\d\d/.test(document.querySelector('aside.sheet .sheet-notice')?.textContent || ''), null, 8000);
  check(gone, 'Sheet: an object deleted elsewhere says so and stays open');
  check(await page.evaluate(() => !!document.querySelector('aside.sheet')), 'Sheet: the sheet is still open');
  await page.keyboard.press('Escape');
}

// ---- clean up --------------------------------------------------------------------------
// A delete names the version it removes (If-Match).
for (const id of made) {
  const r = await page.request.get(base + 'api/v1/hosts/' + id);
  if (r.ok()) await page.request.delete(base + 'api/v1/hosts/' + id, { headers: { 'If-Match': String((await r.json()).version) } });
}
check(errs.length === 0, 'no page errors' + (errs.length ? ': ' + [...new Set(errs)].join(' | ') : ''));
console.log(fails ? `${fails} checks failed` : 'all checks passed');
await browser.close();
process.exit(fails ? 1 : 0);
