// pages: firewall
// A sidebar entry picked while the console still starts is not lost: the
// console opens it, not the dashboard, once it is ready. A slow start
// (CI's runners) made extdata's tests click Firewall rules too early.
import { test, expect, console_ } from '../fixtures.mjs';

test('an entry picked during a slow start opens once the console is ready', async ({ browser, consoleURL }) => {
  const page = await browser.newPage();
  const errors = [];
  page.on('pageerror', e => errors.push(e.message));
  // The start waits for the apply state; hold it back for a while.
  await page.route('**/api/v1/apply', async r => { await new Promise(s => setTimeout(s, 3000)); await r.continue(); });
  await page.goto(consoleURL + '/');
  await page.fill('input[name="username"]', 'testudo');
  await page.fill('input[type="password"]', console_().password);
  await page.keyboard.press('Enter');
  await page.waitForSelector('.nav-group-label', { state: 'attached' });
  await page.locator('nav').getByRole('link', { name: 'Firewall rules', exact: true }).first().click();
  await expect(page.getByRole('tab', { name: 'Rules', exact: true })).toBeVisible({ timeout: 15000 });
  await expect.poll(() => page.evaluate(() => location.hash)).toBe('#/live/firewall-overview');
  expect(errors, 'no script errors in the page').toEqual([]);
  await page.close();
});
