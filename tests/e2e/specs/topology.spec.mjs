// pages: topology
// The topology on the built-in fixtures (ported from
// scripts/ui-topology.mjs): it draws, opens readable, keeps the minimap,
// and stops Cytoscape when the operator leaves it (ADR topology R2, R5).
import { test, expect, until } from '../fixtures.mjs';

test('the scale fixture opens readable and stops when left', async ({ page }) => {
  await page.evaluate(() => { location.hash = '#/live/topology?view=physical&fixture=perf-scale'; });
  expect(await until(page, () => document.querySelector('.pane[data-pane="topology"]').topo?.cy?.nodes().length > 0, null, 30_000)).toBe(true);
  const zoom = await page.evaluate(() => document.querySelector('.pane[data-pane="topology"]').topo.cy.zoom());
  expect(12.5 * zoom).toBeGreaterThanOrEqual(10);
  await expect(page.locator('#topo-mini')).toBeVisible();
  await page.evaluate(() => { location.hash = '#/live/flows'; });
  expect(await until(page, () => { const c = document.querySelector('.pane[data-pane="topology"]').topo?.cy; return !c || c.destroyed(); })).toBe(true);
});
