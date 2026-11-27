// The identity screens of prompt 11 (docs/design/identity) in a real
// browser: Signed-in addresses (bindings, sources, the peer bound to
// nobody, rules that use users and how many they match), a user's Access
// tab with Check a connection, a group's members, and the rule editor's
// live line on who matches. Screenshots in light and dark go to
// $TESTUDO_SHOTS (default ./ui-identity/), cut below the top bar. Run it
// like ui-smoke.mjs (TESTUDO_URL, TESTUDO_PASSWORD, TESTUDO_CHROMIUM).
// It makes objects named idwalk-*: a site without nodes (so its tunnel
// is never applied anywhere), a zone, a tunnel, two peers, a group, two
// users and a rule, and deletes them at the end.
import { createRequire } from 'node:module';
import { mkdirSync } from 'node:fs';
const pw = await import(createRequire(process.cwd() + '/').resolve('playwright'));
const { chromium } = pw.chromium ? pw : pw.default;
const browser = await chromium.launch(process.env.TESTUDO_CHROMIUM ? { executablePath: process.env.TESTUDO_CHROMIUM } : {});
const base = (process.env.TESTUDO_URL || 'http://127.0.0.1:18778') + '/';
const out = process.env.TESTUDO_SHOTS || 'ui-identity';
mkdirSync(out, { recursive: true });
let fails = 0;
const check = (ok, what) => { console.log((ok ? 'ok   ' : 'FAIL ') + what); if (!ok) fails++; };
// TESTUDO_INSECURE=1 accepts the console's own (self-signed) certificate.
const page = await browser.newPage({ ignoreHTTPSErrors: !!process.env.TESTUDO_INSECURE, viewport: { width: 1440, height: 1300 } });
const errs = [];
page.on('pageerror', e => errs.push(e.message));
const shot = async (name, fullPage = false) => {
  const top = await page.evaluate(() => Math.ceil(document.querySelector('.topbar')?.getBoundingClientRect().bottom || 0));
  const h = fullPage ? await page.evaluate(() => document.documentElement.scrollHeight) : page.viewportSize().height;
  await page.screenshot({ path: `${out}/${name}.png`, fullPage, clip: { x: 0, y: top, width: page.viewportSize().width, height: h - top } });
};
await page.goto(base);
await page.fill('input[name="username"]', process.env.TESTUDO_USER || 'testudo');
await page.fill('input[type="password"]', process.env.TESTUDO_PASSWORD);
await page.keyboard.press('Enter');
await page.waitForSelector('.nav-group-label', { state: 'attached' });

// ---- seed ----
const seeded = await page.evaluate(async () => {
  const made = [];
  const call = async (m, p, body) => {
    const r = await fetch('/api/v1' + p, { method: m, headers: { 'Content-Type': 'application/json' }, body: body ? JSON.stringify(body) : undefined });
    const j = await r.json().catch(() => null);
    await fetch('/api/v1/apply/confirm', { method: 'POST' });
    if (r.status >= 300) throw new Error(`${m} ${p}: ${r.status} ${JSON.stringify(j)}`);
    return j;
  };
  const make = async (p, body) => {
    const have = (await (await fetch('/api/v1' + p)).json()).find(o => o.name === body.name);
    const o = have || await call('POST', p, body);
    made.push([p, o.id]);
    return o;
  };
  const site = await make('/sites', { name: 'idwalk-site' });
  const vpn = await make('/zones', { name: 'idwalk-vpn', default_action: 'drop' });
  const srv = await make('/zones', { name: 'idwalk-servers', default_action: 'drop' });
  const tun = await make('/wg-tunnels', { name: 'idwalk-wg', scope: 'site:' + site.id, enabled: true, device: 'idwalk0', mode: 'road_warrior', listen_port: 51877,
    addresses: ['10.231.0.1/24'], public_key: 'AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=', zone: vpn.id });
  const fin = await make('/groups', { name: 'idwalk-finance', mappings: [{ source: 'oidc', value: 'idwalk-finance-claim', label: 'Entra ID: Finance' }] });
  const t = new Date().toISOString();
  const jane = await make('/users', { name: 'idwalk-jane', username: 'idwalk-jane', source: 'oidc', subject: 'idwalk-sub-1', remote: true, mapped_groups: [fin.id], mapped_at: t, last_sign_in: t });
  await make('/users', { name: 'idwalk-weber', username: 'idwalk-weber', source: 'oidc', subject: 'idwalk-sub-2', remote: true, mapped_groups: [fin.id], mapped_at: t, last_sign_in: t });
  await make('/wg-peers', { name: 'idwalk-laptop', enabled: true, tunnel: tun.id, public_key: 'BBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBB=', allowed_ips: ['10.231.0.14/32'], user: jane.id });
  await make('/wg-peers', { name: 'idwalk-unbound', enabled: true, tunnel: tun.id, public_key: 'CCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCC=', allowed_ips: ['10.231.0.61/32'] });
  await make('/filter-rules', { name: 'idwalk-finance-db', enabled: true, sequence: 9200, action: 'accept', protocol: 'tcp', log: true,
    from_zones: [vpn.id], from_identities: [fin.id], to_zones: [srv.id], to_addresses: [{ literal: '203.0.113.20' }], services: [{ literal: '1433' }] });
  return made;
});

// A step that throws is a failure, and the clean-up still runs.
try {
// ---- Signed-in addresses ----
await page.goto(base + '#/live/signed-in');
await page.waitForSelector('.id-page');
const map = await page.locator('.id-page').innerText();
check(/10\.231\.0\.14\s+idwalk-jane/.test(map) && map.includes('exact'), 'the peer\'s address is its user\'s, exactly');
check(/idwalk-unbound\s+is bound to no user/.test(map), 'a peer without a user is a finding');
check(/idwalk-finance-db[\s\S]*1 user · 1 device[\s\S]*idwalk-weber[\s\S]*no device/.test(map), 'a rule for a group says who matches now and who cannot');
await shot('signed-in-light', true);

// ---- a user's Access tab and Check a connection ----
await page.goto(base + '#/users');
await page.locator('#cfg-main a', { hasText: 'idwalk-jane' }).first().click();
await page.getByRole('tab', { name: 'Access' }).click();
await page.waitForSelector('.id-access');
check((await page.locator('.id-access').innerText()).includes('idwalk-finance-db'), 'what she can reach names the rule and the group');
// The connection check's card (a user's Access tab also has Check access).
const conn = page.locator('.id-card', { has: page.locator('input[aria-label="Destination address"]') });
await conn.locator('input[aria-label="Destination address"]').fill('203.0.113.20');
await conn.locator('input[aria-label="Port"]').fill('1433');
await conn.locator('select[aria-label="From device"]').selectOption({ index: 1 });
await conn.locator('button[type=submit]').click();
await conn.locator('.id-check-out .banner').waitFor();
const answer = await conn.locator('.id-check-out').innerText();
check(/Allowed|Blocked/.test(answer) && /idwalk-finance-db/.test(answer), 'Check a connection answers with the rule: ' + answer.split('\n')[0]);
await shot('user-access-light');

// ---- the group ----
await page.goto(base + '#/groups');
await page.locator('#cfg-main a', { hasText: 'idwalk-finance' }).first().click();
await page.getByRole('tab', { name: 'Members' }).click();
await page.waitForSelector('.id-access');
const g = await page.locator('.id-access').innerText();
check(g.includes('2 members') && /1 member has no device bound/.test(g), 'the group lists its members and who cannot match');

// ---- the rule editor's live line ----
await page.goto(base + '#/filter-rules');
await page.waitForSelector('.rule-row');
await page.locator('.rule-row a', { hasText: 'idwalk-finance-db' }).click();
await page.getByRole('button', { name: 'Edit', exact: true }).click();
await page.waitForSelector('.rule-id-line:not([hidden])');
await page.waitForFunction(() => /Right now/.test(document.querySelector('.rule-id-line')?.textContent || ''));
const line = await page.locator('.rule-id-line').innerText();
check(/1 user on 1 device; 1 member has no device bound and cannot match \(idwalk-weber\)/.test(line), 'the editor says who matches now: ' + line);
// The sentence is drawn once the names it says are read (12 lists).
await page.locator('.rule-words-text', { hasText: /^Allow traffic of idwalk-finance/ }).waitFor({ timeout: 30000 }).catch(() => {});
const sentence = await page.locator('.rule-words-text').innerText();
check(sentence.startsWith('Allow traffic of idwalk-finance from idwalk-vpn'), 'the sentence names the group: ' + sentence);
await shot('editor-light');
await page.evaluate(() => document.documentElement.setAttribute('data-theme', 'dark'));
await shot('editor-dark');
await page.keyboard.press('Escape');
await page.waitForTimeout(300);
const discard = page.getByRole('button', { name: /Discard/ });
if (await discard.count()) await discard.first().click();
await page.goto(base + '#/live/signed-in');
await page.waitForSelector('.id-page');
await shot('signed-in-dark', true);

} catch (e) {
  check(false, 'the walk ran to its end: ' + String(e.message).split('\n')[0]);
}

// ---- clean up, newest first ----
await page.evaluate(async made => {
  for (const [p, id] of made.reverse()) {
    const o = await (await fetch(`/api/v1${p}/${id}`)).json().catch(() => null);
    if (!o?.version) continue;
    await fetch(`/api/v1${p}/${id}`, { method: 'DELETE', headers: { 'If-Match': `"${o.version}"` } });
    await fetch('/api/v1/apply/confirm', { method: 'POST' });
  }
}, seeded);
const left = await page.evaluate(async () => (await (await fetch('/api/v1/users')).json()).filter(u => u.name.startsWith('idwalk-')).length);
check(left === 0, 'the walk leaves nothing behind');
check(errs.length === 0, 'no script errors: ' + errs.join('; '));
await browser.close();
process.exit(fails ? 1 : 0);
