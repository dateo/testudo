// A walk over the console's main paths in a real browser, in light and
// dark, with screenshots. It changes the model of the console it runs
// against: use a throwaway one.
//
//   testudo web --listen 127.0.0.1:18778 --storage /tmp/t --db /tmp/t/testudo.db --privsep=false
//   mkdir /tmp/smoke && cd /tmp/smoke && npm i playwright && npx playwright install chromium
//   TESTUDO_URL=http://127.0.0.1:18778 TESTUDO_PASSWORD=<printed at first start> \
//     node <repo>/scripts/ui-smoke.mjs
//
// TESTUDO_CHROMIUM may name a Chromium already installed; it has to be the
// one that Playwright version expects (a mismatch drops input events).
//
// Playwright is taken from the working directory's node_modules. Screenshots
// go to ./ui-smoke/ (or $TESTUDO_SHOTS). It exits non-zero on a failed
// check or a script error in the page.
import { createRequire } from 'node:module';
const pw = await import(createRequire(process.cwd() + '/').resolve('playwright'));
const { chromium } = pw.chromium ? pw : pw.default;
import { mkdirSync } from 'node:fs';

const base = process.env.TESTUDO_URL || 'http://127.0.0.1:18778';
const pass = process.env.TESTUDO_PASSWORD;
const shots = process.env.TESTUDO_SHOTS || 'ui-smoke';
if (!pass) { console.error('set TESTUDO_PASSWORD'); process.exit(2); }
mkdirSync(shots, { recursive: true });

// TESTUDO_CHROMIUM names a browser already installed (no download).
const browser = await chromium.launch(process.env.TESTUDO_CHROMIUM ? { executablePath: process.env.TESTUDO_CHROMIUM } : {});
const page = await browser.newPage({ viewport: { width: 1440, height: 900 } });
const errors = [];
page.on('pageerror', e => errors.push(e.message));
const check = (ok, what) => { if (!ok) { console.error('FAIL:', what); process.exitCode = 1; } else console.log('ok:', what); };

await page.goto(base + '/');
await page.fill('input[name="username"]', 'testudo');
await page.fill('input[type="password"]', pass);
await page.keyboard.press('Enter');
await page.waitForSelector('.nav-group-label');

// api makes an object, or takes the one of that name an earlier walk made.
const api = (path, body) => page.evaluate(async ([p, b]) => {
  const have = (await (await fetch('/api/v1' + p)).json()).find(o => o.name === b.name);
  if (have) return have;
  const r = await fetch('/api/v1' + p, { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(b) });
  const j = await r.json();
  await fetch('/api/v1/apply/confirm', { method: 'POST' });
  return j;
}, [path, body]);
const lan = await api('/zones', { name: 'smoke-lan', default_action: 'accept' });
const web = await api('/hosts', { name: 'smoke-web', addresses: ['10.9.0.10'] });
await api('/filter-rules', { name: 'smoke-to-web', enabled: true, action: 'accept', direction: 'forward', protocol: 'tcp', ports: ['443'],
  destination_zone: lan.id, destination: [web.id] });

// Old addresses keep working: each lands on the view that took its place,
// with its sidebar entry marked and the query kept.
for (const [from, to, entry] of [
  ['#/live/nat', '#/live/sessions', 'Sessions'], ['#/live/connections', '#/live/sessions', 'Sessions'],
  ['#/live/firewall?q=src%3A10.0.0.1', '#/live/logs?q=src%3A10.0.0.1', 'Logs'], ['#/live/routes', '#/live/kroutes', 'Routing'],
  ['#/live/talkers', '#/live/talkers', 'Traffic'], ['#/live/alerts', '#/live/alerts', 'Logs'], ['#/live/probes', '#/live/probes', 'Diagnostics'],
  ['#/live/wireguard', '#/wg-tunnels', 'VPN'], ['#/credentials', '#/credentials', 'Certificates & credentials'],
  ['#/aliases', '#/aliases', 'Dynamic lists'], ['#/services-overview', '#/dhcp-overview', 'DHCP'], ['#/dns-resolvers', '#/dns-resolvers', 'DNS'], ['#/roles', '#/roles', 'Users & authentication'], ['#/oidc-providers', '#/oidc-providers', 'Users & authentication'],
]) {
  await page.evaluate(h => { location.hash = h; }, from);
  await page.waitForTimeout(700);
  const got = await page.evaluate(() => [location.hash, document.querySelector('.sidebar-nav .nav-item.active')?.textContent.trim()]);
  check((to.includes('?') ? got[0] === to : got[0].split('?')[0] === to) && got[1] === entry, `old address ${from} lands on ${to} under ${entry} ${JSON.stringify(got)}`);
}
// Diagnose: an address with the question asks it, and the answer names
// the rule that lets the smoke host's web port in.
await page.evaluate(() => { location.hash = '#/live/diagnose?src=10.9.0.5&dst=10.9.0.10&proto=tcp&port=443'; });
await page.waitForSelector('.diag-verdict', { timeout: 15000 }).catch(() => {});
check((await page.locator('#diag-out').innerText().catch(() => '')).includes('Rule base'), 'diagnose: an address with the question shows the steps');
await page.evaluate(() => { location.hash = '#/live/dashboard'; });
await page.waitForTimeout(500);

for (const theme of ['light', 'dark']) {
  await page.evaluate(t => { document.documentElement.dataset.theme = t; }, theme);
  // Navigation by task.
  const groups = await page.$$eval('.nav-group-label', g => g.map(x => x.textContent));
  check(groups.join('|') === 'Policy|Objects|Logs & monitoring|Network|Inventory|System',
    `${theme}: the Dashboard, then six groups of navigation, Policy first (AppShell)`);
  // One place per thing: no tab mirrors its section as "Running state", and
  // no two pages or tabs carry the same name.
  // (A section's first tab may carry the section's own name.)
  const names = await page.evaluate(() => [
    ...[...document.querySelectorAll('.sidebar-nav .nav-item')].map(b => [b.dataset.tab, b.textContent.trim()]),
    ...[...document.querySelectorAll('.cfg-bar[data-section] button')].map(b => [b.closest('.cfg-bar').dataset.section, b.textContent.trim()])]);
  const where = {};
  for (const [section, name] of names) (where[name] ||= new Set()).add(section);
  // Every entry may open on its own Overview (docs/webui-concept-4.md §4).
  const twice = Object.entries(where).filter(([n, w]) => w.size > 1 && n !== 'Overview').map(([n]) => n);
  check(!where['Running state'] && !twice.length, `${theme}: every page and tab has a name of its own ${JSON.stringify(twice)}`);
  await page.screenshot({ path: `${shots}/dashboard-${theme}.png` });
  // Search.
  await page.keyboard.press('Control+k');
  await page.waitForSelector('.palette input');
  await page.fill('.palette input', 'smoke-web');
  // Pages show at once; objects when they are loaded.
  const found = await page.waitForFunction(() => document.querySelector('.palette ul')?.textContent.includes('smoke-web'), null, { timeout: 90000 })
    .then(() => true, () => false);
  check(found, `${theme}: search finds an object` + (found ? '' : ` (the palette shows: ${await page.textContent('.palette ul').catch(() => 'no palette')})`));
  await page.keyboard.press('Enter');
  // The object opens in the side sheet, in view mode; its references.
  await page.waitForSelector('.sheet .sheet-tabs');
  await page.click('.sheet .sheet-tabs button[data-tab="References"]');
  await page.waitForSelector('.refs-list .pill');
  check((await page.textContent('.refs-list')).includes('smoke-to-web'), `${theme}: the alias shows the rule that uses it`);
  await page.screenshot({ path: `${shots}/detail-${theme}.png` });
  await page.keyboard.press('Escape');
  // The rule table and the lookup.
  // The entry opens on its overview (ADR O5); the rules are the next tab.
  await page.click('.nav-item[data-tab="firewall"]');
  await page.waitForFunction(() => location.hash.startsWith('#/live/firewall-overview') || location.hash.startsWith('#/filter-rules'))
    .catch(async () => { throw new Error('the Firewall entry opened ' + await page.evaluate(() => location.hash)); });
  await page.evaluate(() => { location.hash = '#/filter-rules'; });
  await page.waitForSelector('.rule-table');
  await page.fill('.lookup input[aria-label="Source address"]', '192.0.2.1');
  await page.fill('.lookup input[aria-label="Destination address"]', '10.9.0.10');
  await page.fill('.lookup input[aria-label="Destination port"]', '443');
  await page.selectOption('.lookup select[aria-label="Destination zone"]', lan.id);
  await page.click('.lookup button[type="submit"]');
  await page.waitForSelector('.rule-row.hit');
  check((await page.textContent('.lookup-out')).includes('smoke-to-web'), `${theme}: the lookup finds the rule`);
  await page.screenshot({ path: `${shots}/rules-${theme}.png` });
  // A wizard starts where its task does: on the NAT page, and from the
  // search. To its summary, then away without applying.
  if (theme === 'light') {
    await page.evaluate(() => { location.hash = '#/nat-rules'; });
    await page.click('#cfg-main header button:has-text("Port forward…")');
  } else {
    await page.keyboard.press('Control+k');
    await page.fill('.palette input', 'port forward');
    await page.click('.palette li:has-text("Port forward")');
  }
  await page.fill('input[aria-label="Name"]', 'smoke-fwd');
  await page.fill('input[aria-label="Port outside"]', '8443');
  await page.fill('input[aria-label="Server inside"]', '10.9.0.10');
  // The wizard runs in the side sheet: Next in its footer, then the review.
  for (let i = 0; i < 3; i++) await page.click('.wizard-sheet .sheet-foot .btn-primary');
  await page.waitForSelector('.wizard-body .wizard-review');
  check((await page.textContent('.wizard-body')).includes('smoke-fwd'), `${theme}: the wizard's review lists the objects`);
  check((await page.textContent('.wizard-sheet .sheet-foot .btn-primary')) === 'Create and apply', `${theme}: the review's action says what happens`);
  await page.screenshot({ path: `${shots}/wizard-${theme}.png` });
  // Leaving asks in the footer, then the change set is dropped.
  await page.keyboard.press('Escape');
  await page.click('.sheet .sheet-ask .btn-danger');
}
// An object list: a term becomes a chip and goes into the address; the
// keyboard alone reaches a row and opens it beside the list; back closes
// it; a reload keeps the filter.
await page.evaluate(() => { location.hash = '#/hosts'; });
await page.waitForSelector('#cfg-main .dt-table tbody tr[data-key]');
await page.fill('#cfg-main .dt-input', 'name:smoke-web ');
const one = await page.waitForFunction(() => document.querySelectorAll('#cfg-main .dt-table tbody tr[data-key]').length === 1, null, { timeout: 5000 }).then(() => true, () => false);
check(one && (await page.evaluate(() => location.hash)).includes('q=name%3Asmoke-web'), 'list: a filter term narrows the rows and is in the address');
await page.focus('#cfg-main .dt-input');
await page.keyboard.press('ArrowDown');
await page.keyboard.press('Enter');
await page.waitForSelector('.sheet .sheet-title h2');
check((await page.textContent('.sheet .sheet-title h2')).includes('smoke-web') && (await page.evaluate(() => location.hash)).includes('open='),
  'list: arrow and Enter open the row in the side sheet');
await page.screenshot({ path: `${shots}/list-detail.png` });
await page.goBack();
const closed = await page.waitForFunction(() => !document.querySelector('.sheet'), null, { timeout: 5000 }).then(() => true, () => false);
check(closed, 'list: back closes the detail and keeps the list');
await page.reload();
await page.waitForSelector('#cfg-main .dt-table tbody tr[data-key]');
check((await page.$$eval('#cfg-main .dt-chip', c => c.map(x => x.textContent))).some(t => t.includes('name:smoke-web')), 'list: a reload keeps the filter');
// A live table under 50 updates a second keeps its scroll position, the
// selected text and the selected row, and only the rows in view exist.
const stable = await page.evaluate(async () => {
  const host = document.createElement('div');
  host.style.cssText = 'position:fixed;inset:80px 40px 40px 300px;z-index:500;background:var(--bg);padding:8px';
  document.body.append(host);
  const rows = n => Array.from({ length: 2000 }, (_, i) => ({ id: 'f' + i, addr: `10.0.${i >> 8}.${i & 255}`, bytes: (i * 7919 + n * 104729) % 1e9 }));
  let ran = null;
  const t = dataTable({ id: 'smoke-live', live: true, bulk: [{ label: 'Nothing', run(rows) { ran = rows.length; } }], sort: [{ id: 'bytes', desc: true }],
    columns: [{ key: 'addr', label: 'Address', type: 'address' }, { key: 'bytes', label: 'Bytes', type: 'bytes' }] });
  host.append(t.el);
  t.set(rows(0));
  await new Promise(r => setTimeout(r, 300));
  t.fit();
  const scroll = host.querySelector('.dt-scroll');
  scroll.scrollTop = 4000;
  await new Promise(r => setTimeout(r, 200));
  const first = host.querySelector('tbody tr[data-key]:not(.dt-spacer)');
  const before = { top: scroll.scrollTop, first: first?.dataset.key };
  first.querySelector('.dt-check input').click();
  const cell = first.querySelector('td[data-col="addr"]');
  const range = document.createRange();
  range.selectNodeContents(cell);
  getSelection().removeAllRanges();
  getSelection().addRange(range);
  const text = getSelection().toString();
  for (let n = 1; n <= 100; n++) { t.set(rows(n)); await new Promise(r => setTimeout(r, 20)); }
  const after = { top: scroll.scrollTop, selected: getSelection().toString(), still: first.isConnected && first.classList.contains('dt-selected'),
    rendered: host.querySelectorAll('tbody tr[data-key]').length };
  getSelection().removeAllRanges();
  // The bulk bar's action is a button that runs on the selected rows.
  [...host.querySelectorAll('.dt-bulk button')].find(b => b.textContent === 'Nothing')?.click();
  after.bulk = ran;
  host.remove();
  return { ok: after.top === before.top && after.selected === text && text !== '' && after.still && after.rendered < 400 && ran === 1, before, after, text };
});
check(stable.ok, 'live table: 100 updates at 50/s keep scroll, selected text and the selected row; the bulk action runs on it' + (stable.ok ? '' : ' ' + JSON.stringify(stable)));
// A list too large for the browser asks the server for each filter and
// sort, by the column's key, and says how many matched.
const remote = await page.evaluate(async () => {
  const host = document.createElement('div');
  document.body.append(host);
  const calls = [];
  const t = dataTable({ id: 'smoke-remote', columns: [{ key: 'name' }, { key: 'used_by', type: 'number', aliases: ['used'] }],
    remote: async (q, sort) => { calls.push(q + ' | ' + sort.map(s => (s.desc ? '-' : '') + s.id).join(',')); return { rows: [{ id: 'a', name: 'only', used_by: 0 }], total: 1 }; } });
  host.append(t.el);
  t.set(Array.from({ length: 50 }, (_, i) => ({ id: 'r' + i, name: 'n' + i, used_by: i })), 25000);
  const before = host.querySelector('.dt-count').textContent;
  const input = host.querySelector('.dt-input');
  input.value = 'used:0 ';
  input.dispatchEvent(new Event('input'));
  await new Promise(r => setTimeout(r, 400));
  const after = { rows: host.querySelectorAll('tbody tr[data-key]').length, count: host.querySelector('.dt-count').textContent };
  host.remove();
  return { before, after, calls };
});
check(remote.before.includes('of 25,000') && remote.calls[0]?.startsWith('used_by:0') && remote.after.rows === 1,
  'large list: the server filters by the column\'s key and the table says how many matched' + ' ' + JSON.stringify(remote));
check(errors.length === 0, 'no script errors: ' + errors.join('; '));
await browser.close();
