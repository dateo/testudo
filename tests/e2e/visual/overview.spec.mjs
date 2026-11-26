// Visual regression (ADR testing T1 layer 8): the shell and the Overview
// against the committed baselines, 0.2 % of pixels tolerated. Times and
// live figures are masked. Baselines change only with
// make test-update-snapshots, and the review shows the diff images.
import { test, expect } from '../fixtures.mjs';

test('the Overview looks as it did', async ({ page, api }) => {
  // The sidebar remembers pinned and recent pages for the user, and the
  // other specs share the user: forget them, so the picture does not
  // depend on which specs ran first.
  for (const k of ['nav.recent', 'nav.pins']) await api.send('DELETE', '/api/v1/preferences/' + k);
  await page.reload();
  await page.evaluate(() => { location.hash = '#/live/dashboard'; });
  await expect(page.locator('.pane.active .ovp-kpis .kpi')).toHaveCount(4);
  await page.waitForTimeout(1500);
  await expect(page).toHaveScreenshot('overview.png', {
    mask: [page.locator('.kpi-value, .kpi-foot, .ovp-updated, #uptime-top, .live-dot, .chart-plot, .ovp-list, .ovp-attention, .tbl-wrap, .count')],
  });
});
