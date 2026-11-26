// pages: dashboard
// The Overview (ported from scripts/ui-smoke.mjs): it draws its header,
// attention line, four KPI tiles and panels, every panel says what it
// shows or why not, and the page passes the accessibility check.
import { test, expect, a11y } from '../fixtures.mjs';

test('the Overview draws its parts', async ({ page }) => {
  await page.evaluate(() => { location.hash = '#/live/dashboard'; });
  const pane = page.locator('.pane.active');
  await expect(pane.locator('.ovp-kpis .kpi')).toHaveCount(4);
  await expect(pane.locator('.ovp-attention')).toBeVisible();
  await expect(pane.locator('.ovp-row .chart-panel').first()).toBeVisible();
  // Every panel has content or a state that says why not.
  for (const p of await pane.locator('.ovp-row .chart-panel').all()) {
    await expect(p.locator('.chart-plot > *, .ovp-state, .ovp-list, .tbl-wrap, .tabs').first()).toBeAttached();
  }
  await a11y(page, 'the Overview');
});

test('the time range is in the address', async ({ page }) => {
  await page.evaluate(() => { location.hash = '#/live/dashboard'; });
  await page.locator('.pane.active .range-pick button[data-range="7d"]').click();
  await expect(page).toHaveURL(/range=7d/);
  await page.reload();
  await expect(page.locator('.pane.active .range-pick button[data-range="7d"]')).toHaveAttribute('aria-pressed', 'true');
});
