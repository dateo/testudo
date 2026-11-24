// Wall mode (ADR O6) in a real browser: a screen shows a pairing code, an
// administrator pairs it, the screen shows its overviews in turn, large
// and without links, and its cookie reads nothing else; removing the
// display signs the screen out. It changes the model of the console it
// runs against: use a throwaway one (see ui-smoke.mjs for the setup).
//
//   TESTUDO_URL=http://127.0.0.1:18778 TESTUDO_PASSWORD=<printed at first start> \
//     node <repo>/scripts/ui-wall.mjs
//
// Screenshots go to ./ui-wall/ (or $TESTUDO_SHOTS). It exits non-zero on a
// failed check or a script error in the page. TESTUDO_INSECURE=1 accepts
// the console's own (self-signed) certificate, TESTUDO_USER signs in as
// another administrator than testudo.
import { createRequire } from 'node:module';
const pw = await import(createRequire(process.cwd() + '/').resolve('playwright'));
const { chromium } = pw.chromium ? pw : pw.default;
import { mkdirSync } from 'node:fs';

const base = process.env.TESTUDO_URL || 'http://127.0.0.1:18778';
const out = process.env.TESTUDO_SHOTS || 'ui-wall';
if (!process.env.TESTUDO_PASSWORD) { console.error('set TESTUDO_PASSWORD'); process.exit(2); }
mkdirSync(out, { recursive: true });
const b = await chromium.launch(process.env.TESTUDO_CHROMIUM ? { executablePath: process.env.TESTUDO_CHROMIUM } : {});
const tls = { ignoreHTTPSErrors: !!process.env.TESTUDO_INSECURE };
const check = (ok, what) => { console.log((ok ? 'ok: ' : 'FAIL: ') + what); if (!ok) process.exitCode = 1; };
// The screen.
const screen = await b.newContext({ ...tls, viewport: { width: 1920, height: 1080 }, colorScheme: 'dark' });
const wall = await screen.newPage();
const errs = []; wall.on('pageerror', e => errs.push(e.message));
await wall.goto(base + '/console/wall');
await wall.waitForSelector('.wall-code');
const code = (await wall.textContent('.wall-code')).trim();
check(/^[A-Z0-9]{4}-[A-Z0-9]{4}$/.test(code), 'the screen shows a code ' + code);
await wall.screenshot({ path: out + '/wall-pair.png' });
// The admin.
const admin = await (await b.newContext({ ...tls, viewport: { width: 1440, height: 900 } })).newPage();
await admin.goto(base + '/');
await admin.fill('input[name="username"]', process.env.TESTUDO_USER || 'testudo'); await admin.fill('input[type="password"]', process.env.TESTUDO_PASSWORD);
await admin.keyboard.press('Enter'); await admin.waitForSelector('.nav-group-label');
await admin.goto(base + '/console/wall');
await admin.waitForSelector('.wall-notice h1');
check((await admin.textContent('.wall-notice h1')).includes('session that can change things'), 'an admin session is asked to pair a display');
await admin.goto(base + '/#/wall-displays/new');
await admin.waitForSelector('input[placeholder="KD4M-7XQA"]');
await admin.fill('input[placeholder="KD4M-7XQA"]', code.toLowerCase().replace('-', ''));
await admin.fill('input[placeholder="noc-wall"]', 'e2e-wall');
await admin.check('label.inline:has-text("Firewall rules") input');
await admin.fill('input[type="number"][min="15"]', '15');
await admin.screenshot({ path: out + '/wall-pair-form.png' });
await admin.click('button:has-text("Pair display")');
await admin.waitForFunction(() => location.hash.startsWith('#/wall-displays') && !location.hash.includes('new'));
// The screen shows the overview.
await wall.waitForSelector('.ovp-wall .kpi-value', { timeout: 15000 });
await wall.waitForTimeout(2500);
check(await wall.$('.ovp-wall a[href]') === null, 'the wall has no drill-down links');
check((await wall.$$('.wall-dot')).length === 2, 'two overviews rotate');
const fs = await wall.$eval('.ovp-wall .kpi-foot', n => parseFloat(getComputedStyle(n).fontSize));
check(fs >= 18, 'the smallest wall text is at least 18 px (' + fs + ')');
await wall.screenshot({ path: out + '/wall-home.png' });
await wall.waitForTimeout(16000);
check(/Firewall/.test(await wall.textContent('.wall-pane:not([hidden]) .ovp-title h2')), 'it turns to the firewall overview');
await wall.screenshot({ path: out + '/wall-firewall.png' });
// What the wall cookie may read.
const st = async p => wall.evaluate(async u => (await fetch(u)).status, p);
check(await st('/api/v1/overviews/home') === 200, 'reads its overview');
check(await st('/api/v1/overviews/users') === 403, 'not an overview it does not show');
for (const p of ['/api/snapshot', '/api/v1/filter-rules', '/api/v1/metrics', '/api/live', '/api/me'])
  check(await st(p) === 401, 'refused ' + p);
check((await wall.evaluate(async () => (await fetch('/api/v1/overviews/home', { method: 'POST' })).status)) !== 200, 'no writes');
// Revoking: remove the display; the screen is signed out.
const id = await admin.evaluate(async () => (await (await fetch('/api/v1/wall-displays')).json()).find(d => d.name === 'e2e-wall')?.id);
const shown = await admin.evaluate(async i => JSON.stringify(await (await fetch('/api/v1/wall-displays/' + i)).json()), id);
check(!/[0-9a-f]{64}/.test(shown), 'the API does not show the secret hash');
const del = await admin.evaluate(async i => {
  const etag = (await fetch('/api/v1/wall-displays/' + i)).headers.get('ETag');
  const r = await fetch('/api/v1/wall-displays/' + i, { method: 'DELETE', headers: { 'If-Match': etag } });
  await fetch('/api/v1/apply/confirm', { method: 'POST' });
  return r.status;
}, id);
check(del < 300, 'the display is removed (' + del + ')');
check(await st('/api/v1/overviews/home') === 401, 'a removed display is signed out');
check(errs.length === 0, 'no script errors ' + JSON.stringify(errs));
await b.close();
