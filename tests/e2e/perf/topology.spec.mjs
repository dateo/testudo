// Performance budgets (ADR testing T1 layer 10, ADR topology R6) in the
// test runner. The full profile with idle cost and the long run is
// scripts/ui-topology-perf.mjs (TOPO_BUDGETS=fail), run nightly.
import { test, expect, until } from '../fixtures.mjs';

test('the scale map draws from cache within 400 ms', async ({ page }) => {
  const open = async hash => page.evaluate(h => new Promise(resolve => {
    const pane = document.querySelector('.pane[data-pane="topology"]');
    const prev = pane.topo?.cy;
    const t0 = performance.now();
    location.hash = h;
    const tick = () => {
      const c = pane.topo?.cy;
      if (c && c !== prev && !c.destroyed() && c.nodes().length) return requestAnimationFrame(() => resolve(performance.now() - t0));
      requestAnimationFrame(tick);
    };
    requestAnimationFrame(tick);
  }), hash);
  await open('#/live/topology?view=physical&fixture=perf-scale');
  const ms = [];
  for (let i = 0; i < 3; i++) {
    await open('#/live/topology?view=logical&fixture=perf-scale');
    ms.push(await open('#/live/topology?view=physical&fixture=perf-scale'));
  }
  ms.sort((a, b) => a - b);
  expect(ms[1], 'median first render from cache').toBeLessThan(400);
  expect(await until(page, () => true)).toBe(true);
});
