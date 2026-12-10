// pages: live/dashboard
// The load guard (#176): a console script that fails to load (a network
// change aborts it) makes the console reload once; when the reload fails
// as well, the page says so instead of staying blank.
import { test, expect, console_ } from '../fixtures.mjs';

test('a script that failed to load: the console reloads once and works', async ({ page }) => {
  let loads = 0;
  await page.route('**/static/shell.js*', route => (loads++ === 0 ? route.abort('connectionreset') : route.continue()));
  await page.reload();
  await expect.poll(() => page.evaluate(() => typeof window.Testudo?.onLive).catch(() => 'reloading'), { timeout: 15_000 }).toBe('function');
  await expect(page.locator('.nav-group-label').first()).toBeAttached();
  expect(loads).toBe(2);
  await expect(page.locator('.load-failed')).toHaveCount(0);
});

test('a script that fails again: the page says so and offers a reload', async ({ browser }) => {
  const ctx = await browser.newContext({ viewport: { width: 1440, height: 900 } });
  const p = await ctx.newPage();
  await p.goto(console_().url + '/');
  await p.fill('input[name="username"]', 'testudo');
  await p.fill('input[type="password"]', console_().password);
  await p.keyboard.press('Enter');
  await p.waitForSelector('.nav-group-label', { state: 'attached' });
  let loads = 0;
  await p.route('**/static/shell.js*', route => { loads++; return route.abort('connectionreset'); });
  await p.reload();
  const alert = p.getByRole('alert').filter({ hasText: 'The console did not load completely' });
  await expect(alert).toBeVisible({ timeout: 15_000 });
  await expect(alert).toContainText('/static/shell.js');
  expect(loads).toBe(2);
  // Reload, once the connection is back, loads the console again.
  await p.unroute('**/static/shell.js*');
  await alert.getByRole('button', { name: 'Reload' }).click();
  await expect.poll(() => p.evaluate(() => typeof window.Testudo?.onLive).catch(() => 'reloading'), { timeout: 15_000 }).toBe('function');
  await expect(p.locator('.load-failed')).toHaveCount(0);
  await ctx.close();
});
