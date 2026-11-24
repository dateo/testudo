// Screenshots of every page of the console in light and dark, for reviews
// and docs/webui-audit.md. It only reads; run it against any console.
//
//   TESTUDO_URL=http://127.0.0.1:18778 TESTUDO_PASSWORD=<password> \
//     node <repo>/scripts/ui-shots.mjs
//
// Playwright is taken from the working directory's node_modules (see
// scripts/ui-smoke.mjs). Pictures go to docs/images/audit/ (or
// $TESTUDO_SHOTS), named <page>-<theme>.png.
import { createRequire } from 'node:module';
import { mkdirSync } from 'node:fs';
const pw = await import(createRequire(process.cwd() + '/').resolve('playwright'));
const { chromium } = pw.chromium ? pw : pw.default;

const base = process.env.TESTUDO_URL || 'http://127.0.0.1:18778';
const pass = process.env.TESTUDO_PASSWORD;
const user = process.env.TESTUDO_USER || 'testudo';
const out = process.env.TESTUDO_SHOTS || new URL('../docs/images/audit/', import.meta.url).pathname;
if (!pass) { console.error('set TESTUDO_PASSWORD'); process.exit(2); }
mkdirSync(out, { recursive: true });

const browser = await chromium.launch(process.env.TESTUDO_CHROMIUM ? { executablePath: process.env.TESTUDO_CHROMIUM } : {});
// TESTUDO_INSECURE=1 accepts the console's own (self-signed) certificate.
const page = await browser.newPage({ ignoreHTTPSErrors: !!process.env.TESTUDO_INSECURE, viewport: { width: 1440, height: 900 } });
page.on('dialog', d => d.dismiss());
await page.goto(base + '/');
await page.fill('input[name="username"]', user);
await page.fill('input[type="password"]', pass);
await page.keyboard.press('Enter');
await page.waitForSelector('.nav-group-label');

const settle = () => page.waitForTimeout(1500);
const shot = async (name, theme) => {
  await page.screenshot({ path: `${out}/${name}-${theme}.png` });
  console.log(`${name}-${theme}`);
};

// The states a page list does not reach: an object list, a detail, a new
// object's form, the change sets, a wizard, the search.
const extras = [
  ['objects-list', async () => { location.hash = '#/aliases'; }],
  ['object-detail', async () => {
    const r = await fetch('/api/v1/aliases', { credentials: 'same-origin' });
    const a = r.ok ? await r.json() : [];
    location.hash = a[0] ? `#/aliases/${a[0].id}` : '#/aliases';
  }],
  ['object-new', async () => { location.hash = '#/filter-rules/new'; }],
  ['change-sets', async () => { location.hash = '#/changesets'; }],
];

for (const theme of ['light', 'dark']) {
  await page.evaluate(t => { document.documentElement.dataset.theme = t; }, theme);
  const tabs = await page.$$eval('.nav-item[data-tab]', t => t.map(x => x.dataset.tab));
  for (const t of tabs) {
    await page.click(`.nav-item[data-tab="${t}"]`);
    await settle();
    await shot(t, theme);
  }
  for (const [name, go] of extras) {
    await page.evaluate(go);
    await settle();
    await shot(name, theme);
  }
  // Wizards open from their kinds' pages and the search; the first one
  // stands for all.
  await page.evaluate(() => window.Wizards.list[0].run());
  await page.waitForSelector('.wizard-sheet');
  await settle();
  await shot('wizard', theme);
  await page.keyboard.press('Escape');
  await page.keyboard.press('Control+k');
  await page.fill('.palette input', 'a');
  await settle();
  await shot('search', theme);
  await page.keyboard.press('Escape');
}
await browser.close();
