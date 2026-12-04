// Shared by seed.mjs and shots.mjs: a signed-in page on the demo console
// and its API in the page's session.
import { createRequire } from 'node:module';
import { resolve } from 'node:path';

// Playwright from tests/e2e (make e2e-deps), or the working directory's.
const req = createRequire(resolve(import.meta.dirname, '../../tests/e2e') + '/');
let pw;
try { pw = await import(req.resolve('playwright')); } catch { pw = await import(createRequire(process.cwd() + '/').resolve('playwright')); }
const { chromium } = pw.chromium ? pw : pw.default;

export const base = process.env.TESTUDO_URL || 'http://127.0.0.1:18778';
const pass = process.env.TESTUDO_PASSWORD;
const user = process.env.TESTUDO_USER || 'testudo';
if (!pass) { console.error('set TESTUDO_PASSWORD'); process.exit(2); }

export async function open() {
  const browser = await chromium.launch(process.env.TESTUDO_CHROMIUM ? { executablePath: process.env.TESTUDO_CHROMIUM } : {});
  const page = await browser.newPage({ viewport: { width: 1440, height: 900 }, colorScheme: 'light' });
  page.on('dialog', d => d.dismiss());
  await page.goto(base + '/');
  await page.fill('input[name="username"]', user);
  await page.fill('input[type="password"]', pass);
  await page.keyboard.press('Enter');
  await page.waitForSelector('.nav-group-label', { state: 'attached' });
  const api = async (method, path, data) => {
    const r = await page.request.fetch(base + path, { method, data });
    const body = (r.headers()['content-type'] || '').includes('json') ? await r.json() : await r.text();
    return { status: r.status(), body };
  };
  return { browser, page, api };
}
