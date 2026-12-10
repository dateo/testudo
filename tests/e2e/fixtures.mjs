// What every spec shares: the console under test, a signed-in page, a
// fixed clock, no request to anywhere but the console, and the
// accessibility check (docs/testing/adr-testing.md T1 layer 9, T2).
import { test as base, expect } from '@playwright/test';
import AxeBuilder from '@axe-core/playwright';
import { readFileSync } from 'node:fs';
import { resolve } from 'node:path';

export const console_ = () => JSON.parse(readFileSync(resolve(import.meta.dirname, '.console.json'), 'utf8'));

// The time the page believes it is: fixed per test, timers still run.
export const NOW = new Date('2026-11-26T10:00:00Z');

export const test = base.extend({
  consoleURL: async ({}, use) => use(console_().url),
  page: async ({ page, consoleURL }, use, testInfo) => {
    const origin = new URL(consoleURL).origin;
    await page.context().route('**/*', route => (new URL(route.request().url()).origin === origin ? route.continue() : route.abort()));
    await page.clock.install({ time: NOW });
    // A sheet with unsaved input asks before closing; never stall on it.
    await page.addInitScript(() => { window.confirm = () => false; });
    const errors = [];
    page.on('pageerror', e => errors.push(e.message));
    // Requests to the console that failed, with the browser's reason
    // (net::ERR_NETWORK_CHANGED when the host's network changed, #176).
    // Aborts are the page's own (navigation, a closed stream).
    const lost = [];
    let broken = false;
    page.on('requestfailed', r => {
      const why = r.failure()?.errorText || '';
      if (new URL(r.url()).origin !== origin || why === 'net::ERR_ABORTED') return;
      lost.push(`${why} ${new URL(r.url()).pathname}`);
      if (new URL(r.url()).pathname.startsWith('/static/')) broken = true;
    });
    // The console reloads itself after a broken load (boot.js); the script
    // errors of that load have their cause, and are not the test's.
    page.on('framenavigated', f => {
      if (f !== page.mainFrame() || !broken) return;
      broken = false;
      errors.length = 0;
    });
    await page.goto(consoleURL + '/');
    await page.fill('input[name="username"]', 'testudo');
    await page.fill('input[type="password"]', console_().password);
    await page.keyboard.press('Enter');
    await page.waitForSelector('.nav-group-label', { state: 'attached' });
    await use(page);
    if (testInfo.status !== testInfo.expectedStatus && lost.length) {
      const counts = {};
      for (const l of lost) counts[l.split(' ')[0]] = (counts[l.split(' ')[0]] || 0) + 1;
      throw new Error(`the page lost ${lost.length} requests to the console (${Object.entries(counts).map(([k, n]) => `${n} × ${k}`).join(', ')}); first: ${lost.slice(0, 5).join(', ')}`);
    }
    expect(errors, 'no script errors in the page').toEqual([]);
  },
  // api calls the console's API in the page's session.
  api: async ({ page, consoleURL }, use) => {
    await use({
      async send(method, path, data, headers = {}) {
        const r = await page.request.fetch(consoleURL + path, { method, data, headers });
        const body = r.headers()['content-type']?.includes('json') ? await r.json() : await r.text();
        return { status: r.status(), body, headers: r.headers() };
      },
    });
  },
});

// a11y fails on serious and critical findings of axe in the page as shown.
export async function a11y(page, what) {
  const res = await new AxeBuilder({ page }).analyze();
  const bad = res.violations.filter(v => v.impact === 'serious' || v.impact === 'critical');
  // Each names the elements at fault (the first three).
  expect(bad.map(v => `${v.id} (${v.impact}): ${v.nodes.length} × ${v.help}: ${v.nodes.slice(0, 3).map(n => n.target.join(' ')).join(', ')}`),
    `accessibility of ${what}`).toEqual([]);
}

// until polls a condition in the page (the console's CSP refuses the
// string evaluation waitForFunction uses).
export async function until(page, fn, arg, ms = 15_000) {
  const end = Date.now() + ms;
  for (;;) {
    if (await page.evaluate(fn, arg).catch(() => false)) return true;
    if (Date.now() > end) return false;
    await page.waitForTimeout(100);
  }
}

export { expect };
