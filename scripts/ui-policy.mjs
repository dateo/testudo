// The policy screens of prompt 10 (docs/design/policy) in a real browser:
// the ListInput by keyboard and paste (the component gallery), the one rule
// table with its traffic filter kept in the address and a country search,
// and the rule editor whose sentence follows the form. Screenshots of the
// table and the editor in light and dark go to $TESTUDO_SHOTS (default
// ./ui-policy/), to lay next to the drafts in docs/design/policy. Run it
// like ui-smoke.mjs (TESTUDO_URL, TESTUDO_PASSWORD, TESTUDO_CHROMIUM).
// It makes two zones and four rules named policy-walk-*, without
// interfaces (nothing on the host changes), and deletes them at the end.
import { createRequire } from 'node:module';
import { mkdirSync } from 'node:fs';
const pw = await import(createRequire(process.cwd() + '/').resolve('playwright'));
const { chromium } = pw.chromium ? pw : pw.default;
const browser = await chromium.launch(process.env.TESTUDO_CHROMIUM ? { executablePath: process.env.TESTUDO_CHROMIUM } : {});
const base = (process.env.TESTUDO_URL || 'http://127.0.0.1:18778') + '/';
const out = process.env.TESTUDO_SHOTS || 'ui-policy';
mkdirSync(out, { recursive: true });
let fails = 0;
// shot leaves out the top bar, which names the node the walk ran on.
const shot = async (name, fullPage = false) => {
  const top = await page.evaluate(() => Math.ceil(document.querySelector('.topbar')?.getBoundingClientRect().bottom || 0));
  const h = fullPage ? await page.evaluate(() => document.documentElement.scrollHeight) : page.viewportSize().height;
  await page.screenshot({ path: `${out}/${name}.png`, fullPage, clip: { x: 0, y: top, width: page.viewportSize().width, height: h - top } });
};
const check = (ok, what) => { console.log((ok ? 'ok   ' : 'FAIL ') + what); if (!ok) fails++; };
// TESTUDO_INSECURE=1 accepts the console's own (self-signed) certificate.
const page = await browser.newPage({ ignoreHTTPSErrors: !!process.env.TESTUDO_INSECURE, viewport: { width: 1440, height: 1400 } });
const errs = [];
page.on('pageerror', e => errs.push(e.message));
// The impact line's requests, for a line that does not answer: still open,
// failed, or slow.
const impacts = [];
page.on('request', r => { if (r.url().endsWith('/api/v1/rule-impact')) impacts.push({ r, at: Date.now() }); });
page.on('requestfinished', async r => {
  const x = impacts.find(i => i.r === r);
  if (x) { x.ms = Date.now() - x.at; x.status = (await r.response())?.status(); }
});
page.on('requestfailed', r => { const x = impacts.find(i => i.r === r); if (x) x.failed = r.failure()?.errorText || 'failed'; });
const impactSays = () => impacts.length
  ? impacts.map(x => x.failed ? `failed (${x.failed})` : x.ms !== undefined ? `${x.status} in ${x.ms} ms` : `open for ${Date.now() - x.at} ms`).join(', ')
  : 'no request';
await page.goto(base);
await page.fill('input[name="username"]', process.env.TESTUDO_USER || 'testudo');
await page.fill('input[type="password"]', process.env.TESTUDO_PASSWORD);
await page.keyboard.press('Enter');
await page.waitForSelector('.nav-group-label', { state: 'attached' });

// ---- ListInput: keyboard and paste ----
await page.goto(base + 'console/_gallery#listinput');
await page.waitForSelector('#listinput .li-chip');
const ports = page.locator('#listinput .field').first();
const chips = () => ports.locator('.li-chip .t').allTextContents();
const inp = page.locator('#gal-li-ports');
await inp.click();
await inp.type('8000:8100,');
check((await chips()).includes('8000-8100'), 'a typed range becomes a chip, normalised (8000:8100 → 8000-8100)');
await inp.type('22 ');
check((await chips()).includes('22'), 'space completes a value');
await page.evaluate(() => { const i = document.getElementById('gal-li-ports'); const dt = new DataTransfer(); dt.setData('text', '443, 443\n1194'); i.dispatchEvent(new ClipboardEvent('paste', { clipboardData: dt, bubbles: true, cancelable: true })); });
const msg = await ports.locator('.li-msg').innerText();
check(/Pasted "443, 443, 1194": 3 values, 0 invalid, 1 duplicate/.test(msg), 'a paste splits, checks and drops the duplicate: ' + msg.split('\n').pop());
check(/70000 is not a port\. Ports are 1–65535/.test(msg), 'a bad value stays with its reason');
const n0 = (await chips()).length;
await inp.press('Backspace');
check((await chips()).length === n0 - 1, 'Backspace on the empty input removes the last chip');
await inp.press('ArrowLeft');
check(await page.evaluate(() => document.activeElement?.classList.contains('li-chip')), '← moves into the chips');
await page.keyboard.press('Delete');
check((await chips()).length === n0 - 2, 'Delete removes the focused chip');
check(await page.locator('#listinput .li-summary:visible').count() === 1, 'a list above 20 values collapses into its summary');

// ---- seed: two zones and four rules, each change confirmed ----
await page.goto(base + '#/overview');
const api = (method, path, body) => page.evaluate(async ([m, p, b]) => {
  const r = await fetch('/api/v1' + p, { method: m, headers: { 'Content-Type': 'application/json' }, body: b ? JSON.stringify(b) : undefined });
  const j = r.status === 204 ? null : await r.json().catch(() => null);
  await fetch('/api/v1/apply/confirm', { method: 'POST' });
  return { status: r.status, j };
}, [method, path, body]);
const find = async (plural, name) => ((await page.evaluate(p => fetch('/api/v1' + p).then(r => r.json()), '/' + plural)) || []).find(o => o.name === name);
const made = [];
const make = async (plural, body) => {
  const have = await find(plural, body.name);
  if (have) { made.push([plural, have]); return have; }
  const r = await api('POST', '/' + plural, body);
  if (r.status >= 300) throw new Error(`${plural} ${body.name}: ${r.status} ${JSON.stringify(r.j)}`);
  made.push([plural, r.j]);
  return r.j;
};
const inet = await make('zones', { name: 'policy-walk-inet', default_action: 'drop' });
const dmz = await make('zones', { name: 'policy-walk-dmz', default_action: 'drop' });
const L = (...v) => v.map(literal => ({ literal }));
await make('filter-rules', { name: 'policy-walk-web', enabled: true, sequence: 9100, action: 'inspect', protocol: 'tcp', log: true,
  from_zones: [inet.id], from_locations: { mode: 'include', countries: ['DE', 'AT'] }, to_zones: [dmz.id], to_addresses: L('192.0.2.10'), services: L('443') });
await make('filter-rules', { name: 'policy-walk-block', enabled: true, sequence: 9110, action: 'drop', protocol: 'any',
  from_zones: [inet.id], from_locations: { mode: 'include', countries: ['RU', 'KP'] }, to_zones: [dmz.id] });
await make('filter-rules', { name: 'policy-walk-ssh', enabled: true, sequence: 9120, action: 'accept', protocol: 'tcp',
  from_zones: [dmz.id], to_zones: ['this-firewall'], services: L('22') });
await make('filter-rules', { name: 'policy-walk-updates', enabled: true, sequence: 9130, action: 'accept', protocol: 'tcp',
  from_zones: ['this-firewall'], to_zones: [inet.id], services: L('443') });

// ---- the one rule table ----
await page.goto(base + '#/filter-rules');
await page.waitForSelector('.rule-table .rule-row');
const pairs = () => page.locator('.rule-group:visible .rule-pair').allTextContents();
const all = await pairs();
check(all.includes('policy-walk-inet › policy-walk-dmz') && all.includes('policy-walk-dmz › This firewall') && all.includes('This firewall › policy-walk-inet'),
  'one table, sections by zone pair, This firewall a zone on either side');
check(await page.locator('.rule-table').count() === 1, 'there is one rule table');
check((await page.locator('.rule-row', { hasText: 'policy-walk-block' }).locator('.pill-loc').count()) === 2, 'countries are pills in the From column');
await shot('rules-light', true);
// The table keeps what it shows until every list it reads has answered:
// wait for the redrawn one (a cluster's console answers slower than a dev
// box), and say how long it took.
const redrawn = async (label, ms = 30000) => {
  const t0 = Date.now();
  for (;;) {
    const ok = await page.locator('.rule-tools .seg button[aria-pressed="true"]', { hasText: label }).count().catch(() => 0);
    if (ok) return Date.now() - t0;
    if (Date.now() - t0 > ms) return -1;
    await page.waitForTimeout(150);
  }
};
// stuck says what the page shows when a wait gives up.
const stuck = async what => {
  const main = await page.evaluate(() => (document.querySelector('#cfg-main')?.innerText || '').slice(0, 400)).catch(() => '?');
  console.log(`     ${what}: page errors: ${errs.join('; ') || 'none'}\n     #cfg-main: ${main.replace(/\n+/g, ' | ')}`);
};
await page.getByRole('button', { name: 'To this firewall', exact: true }).click();
const took = await redrawn('To this firewall');
check(took >= 0, `the table is drawn again for To this firewall (${took} ms)`);
if (took < 0) await stuck('not redrawn');
check(/traffic=to/.test(await page.evaluate(() => location.hash)), 'the traffic filter is kept in the address');
const to = await pairs();
check(to.length > 0 && to.every(p => p.endsWith('This firewall')), 'To this firewall shows only sections to the firewall: ' + to.join(', '));
await page.reload();
try {
  await page.waitForSelector('.rule-table .rule-row', { timeout: 60000 });
} catch (e) {
  await stuck('no rule rows after the reload');
  throw e;
}
check((await page.locator('.seg button[aria-pressed="true"]', { hasText: 'To this firewall' }).count()) === 1, 'the filter survives a reload');
await page.getByRole('button', { name: 'All traffic', exact: true }).click();
check(await redrawn('All traffic') >= 0, 'the table is drawn again for All traffic');
await page.fill('.rule-filter', 'country:germany');
await page.waitForTimeout(300);
const vis = await page.locator('.rule-row:visible a').allTextContents();
check(vis.includes('policy-walk-web') && !vis.includes('policy-walk-block'), 'Country: Germany finds the rules for Germany: ' + vis.join(', '));
check((await page.locator('.rule-chips .chip').allTextContents()).some(t => /Country\s*germany/i.test(t)), 'the search shows its filter chip');
await page.fill('.rule-filter', '');
await page.evaluate(() => document.querySelector('.rule-filter').dispatchEvent(new Event('input')));

// ---- the rule editor ----
await page.locator('.rule-row a', { hasText: 'policy-walk-web' }).click();
await page.getByRole('button', { name: 'Edit', exact: true }).click();
// The sentence is drawn once the names it says are read.
await page.locator('.rule-words-text', { hasText: /^(Allow|Block|Reject)/ }).waitFor({ timeout: 30000 });
const words = () => page.locator('.rule-words-text').innerText();
const w0 = await words();
check(/^Allow and inspect traffic from policy-walk-inet that comes from Germany or Austria, to 192\.0\.2\.10 in policy-walk-dmz, for 443\/TCP\. New connections are logged\.$/.test(w0), 'the rule in words: ' + w0);
await page.locator('.rule-action button', { hasText: 'Block' }).click();
check((await words()).startsWith('Block traffic'), 'the sentence follows the action');
await page.locator('.rule-block').first().locator('.seg-sm button', { hasText: 'Not from' }).click();
check((await words()).includes('does not come from Germany or Austria'), 'and the location');
await page.waitForSelector('.rule-impact .row, .rule-impact .empty', { timeout: 10000 }).catch(() => {});
const impactText = await page.locator('.rule-impact').innerText();
check(impactText !== '', 'the impact line answers: ' + (impactText ? impactText.split('\n')[0] : 'nothing; POST /rule-impact: ' + impactSays()));
await shot('editor-light');
await page.emulateMedia({ colorScheme: 'dark' });
await page.evaluate(() => document.documentElement.setAttribute('data-theme', 'dark'));
await shot('editor-dark');
await page.keyboard.press('Escape');
await page.waitForTimeout(300);
const discard = page.getByRole('button', { name: /Discard/ });
if (await discard.count()) await discard.first().click();
await page.goto(base + '#/filter-rules');
await page.waitForSelector('.rule-table .rule-row');
await shot('rules-dark', true);

// ---- clean up: rules first, then the zones ----
for (const [plural, o] of made.reverse()) {
  const cur = await find(plural, o.name);
  if (cur) await page.evaluate(async ([p, id, v]) => {
    await fetch(`/api/v1/${p}/${id}`, { method: 'DELETE', headers: { 'If-Match': `"${v}"` } });
    await fetch('/api/v1/apply/confirm', { method: 'POST' });
  }, [plural, cur.id, cur.version]);
}
check(!(await find('filter-rules', 'policy-walk-web')), 'the walk leaves nothing behind');
check(errs.length === 0, 'no script errors: ' + errs.join('; '));
await browser.close();
process.exit(fails ? 1 : 0);
