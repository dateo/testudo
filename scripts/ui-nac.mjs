// The network access screens of prompt 13 (docs/design/nac) in a real
// browser: the overview (attention, KPIs, scopes, Monitor, rejects), the
// seven tabs, Policies as sentences with the roles, Sessions and the
// endpoint inspector ("Why this role", Re-authenticate, Quarantine,
// Disconnect), Settings (scopes with Off / Monitor / Enforce, methods with
// the PEAP warning, the engine) and the Set up network access wizard.
// Screenshots in light and dark go to $TESTUDO_SHOTS (default ./ui-nac/).
// Run it like ui-smoke.mjs (TESTUDO_URL, TESTUDO_PASSWORD,
// TESTUDO_CHROMIUM); scripts/freeradius/ui-walk.sh runs it against a
// console with Testudo's FreeRADIUS and real sessions. It makes objects
// named nacwalk-* and deletes them at the end (sessions stay until their
// switch reports them gone).
import { createRequire } from 'node:module';
import { mkdirSync } from 'node:fs';
const pw = await import(createRequire(process.cwd() + '/').resolve('playwright'));
const { chromium } = pw.chromium ? pw : pw.default;
const browser = await chromium.launch(process.env.TESTUDO_CHROMIUM ? { executablePath: process.env.TESTUDO_CHROMIUM } : {});
const base = (process.env.TESTUDO_URL || 'http://127.0.0.1:18443') + '/';
const out = process.env.TESTUDO_SHOTS || 'ui-nac';
mkdirSync(out, { recursive: true });
let fails = 0;
const check = (ok, what) => { console.log((ok ? 'ok   ' : 'FAIL ') + what); if (!ok) fails++; };
const page = await browser.newPage({ ignoreHTTPSErrors: !!process.env.TESTUDO_INSECURE, viewport: { width: 1440, height: 1100 } });
const errs = [];
page.on('pageerror', e => errs.push(e.message));
const shot = async (name, fullPage = false) => {
  // The console keeps its own theme (light by default), as ui-shots.mjs sets it.
  for (const theme of ['light', 'dark']) {
    await page.evaluate(t => { document.documentElement.dataset.theme = t; }, theme);
    await page.waitForTimeout(150);
    await page.screenshot({ path: `${out}/${name}-${theme}.png`, fullPage });
  }
  await page.evaluate(() => { document.documentElement.dataset.theme = 'light'; });
};
await page.goto(base);
await page.fill('input[name="username"]', process.env.TESTUDO_USER || 'testudo');
await page.fill('input[type="password"]', process.env.TESTUDO_PASSWORD);
await page.keyboard.press('Enter');
await page.waitForSelector('.nav-group-label', { state: 'attached' });

// ---- seed (kept when it exists) ----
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
    if (!have) made.push([p, o.id]);
    return o;
  };
  const zone = await make('/zones', { name: 'nacwalk-clients', default_action: 'drop' });
  const reg = await make('/zones', { name: 'nacwalk-registration', default_action: 'drop' });
  const role = await make('/nac-roles', { name: 'nacwalk-corporate', zone: zone.id, vlans: [{ vid: 20 }], session_timeout: '8h' });
  const roles = await (await fetch('/api/v1/nac-roles')).json();
  if (!roles.some(r => r.builtin === 'registration')) await make('/nac-roles', { name: 'nacwalk-registration', zone: reg.id, vlans: [{ vid: 900 }], builtin: 'registration' });
  await make('/nac-policies', { name: 'nacwalk-staff', description: 'Staff get the Corporate role (walk).', enabled: true, sequence: 50,
    when: { methods: ['eap-tls'] }, result: 'role', role: role.id });
  await make('/nac-scopes', { name: 'nacwalk-wifi', applies: 'ssid', mode: 'monitor', ssid: 'nacwalk', default_role: role.id });
  return made;
});

// ---- overview and tabs ----
await page.goto(base + '#/live/nac-overview');
await page.waitForSelector('.pane[data-pane="nac-overview"] .ovp-head', { timeout: 15000 });
await page.waitForTimeout(1500);
const tabs = await page.locator('.pane[data-pane="nac-overview"] > .cfg-bar button').allInnerTexts();
check(tabs.join(',') === 'Overview,Policies,Roles,Endpoints,RADIUS clients,Sessions,Settings', 'seven tabs: ' + tabs.join(', '));
check(await page.locator('.sidebar-nav .nav-item[data-tab="nac"]').isVisible(), 'Policy › Network access in the sidebar');
for (const k of ['Authenticated', 'Rejected', 'Quarantined', 'Enforced']) check(await page.getByText(k, { exact: true }).first().isVisible(), `KPI ${k}`);
check(await page.getByText('Where network access applies').first().isVisible(), 'panel: where network access applies');
check(await page.getByText('Monitor: what would have happened').isVisible(), 'panel: Monitor would-have');
await shot('overview');

// ---- policies ----
await page.goto(base + '#/live/nac-policies');
await page.waitForSelector('.pane[data-pane="nac-policies"] .nac-page', { timeout: 15000 });
await page.waitForTimeout(800);
check(await page.getByText('First match wins').isVisible(), 'policies: first match wins');
check(await page.getByText('Staff get the Corporate role (walk).').isVisible(), 'policy shown as its sentence');
check(await page.locator('.nac-roles').getByText('nacwalk-corporate').isVisible(), 'roles beside the policies');
check(await page.getByText('Testudo resolves the VLAN per switch and site').isVisible(), 'roles explain the zone → VLAN');
await shot('policies');

// ---- settings ----
await page.goto(base + '#/live/nac-settings');
await page.waitForSelector('.pane[data-pane="nac-settings"] .nac-page', { timeout: 15000 });
await page.waitForTimeout(800);
const row = page.locator('.nac-scopes tbody tr').filter({ hasText: 'nacwalk-wifi' });
check(await row.locator('button[aria-pressed="true"]').innerText() === 'Monitor', 'scope shows its mode pressed');
check(await page.getByText('MSCHAPv2 can be cracked offline').isVisible(), 'PEAP warning');
check(await page.getByText('FreeRADIUS, managed by Testudo').isVisible(), 'engine card');
await shot('settings', true);
await row.getByRole('button', { name: 'Off' }).click();
await page.waitForTimeout(2500);
await page.goto(base + '#/live/nac-settings');
await page.waitForTimeout(1500);
check(await page.locator('.nac-scopes tbody tr').filter({ hasText: 'nacwalk-wifi' }).locator('button[aria-pressed="true"]').innerText() === 'Off', 'mode changed to Off');

// ---- the impact preview: a waiting change that moves sessions ----
// The mode change above may still wait for confirmation: confirm it first.
await page.evaluate(() => fetch('/api/v1/apply/confirm', { method: 'POST' }));
await page.goto(base + '#/live/nac-settings');
await page.waitForTimeout(1500);
const core = page.locator('.nac-scopes tbody tr').filter({ hasText: /^core/ });
if (await core.count()) {
  await core.getByRole('button', { name: 'Monitor' }).click();
  await page.waitForTimeout(2500);
  await page.goto(base + '#/live/nac-policies');
  await page.waitForTimeout(2000);
  check(await page.locator('.pane[data-pane="nac-policies"]').getByText(/Confirming re-authenticates \d+ session/).isVisible(), 'impact preview while the change waits');
  await shot('impact');
  await page.getByRole('button', { name: 'Roll back' }).first().click().catch(() => {});
  await page.waitForTimeout(2500);
}

// ---- sessions and the inspector ----
await page.goto(base + '#/live/nac-sessions');
await page.waitForSelector('.pane[data-pane="nac-sessions"] .nac-page', { timeout: 15000 });
await page.waitForTimeout(800);
const rows = await page.locator('.nac-sessions tbody tr').count();
if (rows) {
  await page.locator('.nac-sessions tbody tr').first().click();
  await page.waitForTimeout(600);
  check(await page.getByText('Why this role').isVisible(), 'inspector: Why this role');
  for (const b of ['Re-authenticate', 'Quarantine', 'Disconnect']) check(await page.getByRole('button', { name: b }).isVisible(), 'inspector action ' + b);
  await shot('endpoint');
  await page.keyboard.press('Escape');
} else {
  check(await page.getByText('No session on this node').isVisible(), 'sessions: empty state (no switch has asked yet)');
  await shot('sessions');
}

// ---- a host's Network access tab (ui-walk.sh seeds print-01 with a session) ----
const host = await page.evaluate(async () => (await (await fetch('/api/v1/hosts')).json()).find(h => h.mac));
if (host) {
  await page.goto(base + '#/hosts/' + host.id);
  await page.waitForTimeout(1500);
  const tab = page.getByRole('tab', { name: 'Network access' });
  check(await tab.count() > 0, 'host sheet has a Network access tab');
  if (await tab.count()) {
    await tab.first().click();
    await page.waitForTimeout(1200);
    check(await page.getByText('Every decision for this MAC in Logs').isVisible(), 'host tab: endpoint, session and decisions');
    await shot('host-tab');
  }
  await page.keyboard.press('Escape');
}

// ---- an endpoint's enrolment code ----
const ep = await page.evaluate(async () => (await (await fetch('/api/v1/nac-endpoints')).json())[0]);
if (ep) {
  await page.goto(base + '#/nac-endpoints/' + ep.id);
  await page.waitForTimeout(1500);
  await page.getByRole('tab', { name: 'Network access' }).first().click();
  await page.waitForTimeout(1000);
  await page.getByRole('button', { name: 'Enrol a certificate' }).click();
  await page.waitForTimeout(1500);
  check(await page.getByText('Enrolment code, shown once').isVisible(), 'endpoint: enrolment code shown once');
  await shot('enrol');
  await page.keyboard.press('Escape');
}

// ---- a recorded switch's pages (ui-walk.sh: snmpsim answers as a
// recorded ArubaOS-CX 6300M, the RADIUS client's network device) ----
if (process.env.TESTUDO_RECORDED) {
  const dev = await page.evaluate(async () => {
    for (let i = 0; i < 90; i++) {
      const r = await (await fetch('/api/v1/infra')).json().catch(() => null);
      const d = (r?.map?.devices || []).find(n => (n.address === '127.0.0.2' || n.id === '127.0.0.2') && n.polled);
      if (d) {
        const full = await (await fetch('/api/v1/infra-devices/' + encodeURIComponent(d.id))).json().catch(() => null);
        if (full?.ports?.length) return { id: d.id, port: full.ports.find(p => p.name === '1/1/7')?.if_index };
      }
      await new Promise(res => setTimeout(res, 1000));
    }
    return null;
  });
  check(!!dev, 'the recorded switch was polled');
  if (dev) {
    await page.goto(base + '#/live/netdev-device?id=' + encodeURIComponent(dev.id));
    await page.waitForTimeout(2500);
    const na = page.locator('.pane[data-pane="netdev-device"]').getByText('RADIUS client sw-core-01');
    check(await na.count() > 0, 'device page: Network access card names its RADIUS client');
    check(await page.locator('.pane[data-pane="netdev-device"]').getByText(/\d+ (Printers|Registration|Quarantine)/).count() > 0, 'device page: its sessions by role');
    await shot('device');
    await page.goto(base + '#/live/netdev-device?id=' + encodeURIComponent(dev.id) + '&tab=ports');
    await page.waitForTimeout(2500);
    const byRole = page.locator('.pane[data-pane="netdev-device"] button[data-by="role"]');
    check(await byRole.count() > 0, 'ports: Colour by Access role');
    if (await byRole.count()) {
      await byRole.first().click();
      await page.waitForTimeout(800);
      await shot('device-roles');
    }
    check(!!dev.port, 'the recording has port 1/1/7');
    if (dev.port) {
      await page.goto(base + `#/live/netdev-port?id=${encodeURIComponent(dev.id)}&port=${dev.port}`);
      await page.waitForTimeout(2500);
      const pane = page.locator('.pane[data-pane="netdev-port"]');
      check(await pane.getByRole('heading', { name: 'Network access' }).count() > 0, 'port 1/1/7: a Network access block');
      check(await pane.locator('.nac-port').getByText(/Printers|Registration|Quarantine/).count() > 0, 'port 1/1/7: its session with the role');
      check(await pane.getByRole('button', { name: 'Re-authenticate' }).count() > 0 && await pane.getByRole('button', { name: 'Disconnect' }).count() > 0, 'port 1/1/7: Re-authenticate and Disconnect');
      await shot('port');
    }
  }
}

// ---- wizard ----
await page.goto(base + '#/live/nac-settings');
await page.waitForTimeout(1200);
const setup = page.getByRole('button', { name: 'Set up network access' });
if (await setup.count()) {
  await setup.first().click();
  await page.waitForTimeout(800);
  check(await page.locator('.wizard-sheet').getByText('Shared secret').isVisible(), 'wizard: switches step');
  await page.locator('.wizard-sheet').getByRole('button', { name: 'Next' }).click();
  check(await page.locator('.wizard-sheet .wizard-err').innerText().then(t => t.includes('switch') || t.includes('address')), 'wizard: checks its step');
  await shot('wizard');
  await page.keyboard.press('Escape');
  await page.getByRole('button', { name: 'Discard' }).click().catch(() => {});
}

// ---- clean up ----
await page.evaluate(async made => {
  for (const [p, id] of made.reverse()) {
    const o = await (await fetch(`/api/v1${p}/${id}`)).json().catch(() => null);
    if (!o) continue;
    await fetch(`/api/v1${p}/${id}`, { method: 'DELETE', headers: { 'If-Match': `"${o.version}"` } });
    await fetch('/api/v1/apply/confirm', { method: 'POST' });
  }
}, seeded);
check(errs.length === 0, 'no page errors' + (errs.length ? ': ' + errs.join('; ') : ''));
await browser.close();
console.log(fails ? `${fails} failed` : 'all passed');
process.exit(fails ? 1 : 0);
