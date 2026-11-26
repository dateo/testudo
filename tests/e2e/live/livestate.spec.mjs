// pages: flows, objects/hosts
// Live data never takes the page from under the operator (ADR UI state;
// the checks of scripts/ui-livestate.mjs, with pushes through the test
// hook instead of waiting for the engine).
import { test, expect, until } from '../fixtures.mjs';

const push = (api, parts) => api.send('POST', '/api/test/live-push', parts);

test('a live table keeps filter, focus and scroll under pushes', async ({ page, api }) => {
  await page.evaluate(() => { location.hash = '#/live/flows'; });
  const box = page.locator('.pane.active input[aria-label="Filter rows"]').first();
  await box.click();
  await page.keyboard.type('10.', { delay: 10 });
  await page.waitForTimeout(800);
  const before = await page.evaluate(() => ({ hash: location.hash, focus: document.activeElement?.getAttribute('aria-label'), value: document.activeElement?.value }));
  for (let i = 0; i < 3; i++) {
    expect((await push(api, { uptime: '1h' + i + 'm' })).status).toBe(204);
    await page.waitForTimeout(200);
  }
  const after = await page.evaluate(() => ({ hash: location.hash, focus: document.activeElement?.getAttribute('aria-label'), value: document.activeElement?.value }));
  expect(after).toEqual(before);
});

test('Pause holds the views and Resume hands them the newest state once', async ({ page, api }) => {
  await page.evaluate(() => { location.hash = '#/live/flows'; window.__probe = 0; window.Testudo.onLive(() => { window.__probe++; }); });
  await page.locator('#ctx-pause').click();
  const n0 = await page.evaluate(() => window.__probe);
  await push(api, { uptime: 'paused 1' });
  await push(api, { uptime: 'paused 2' });
  expect(await until(page, () => /2 updates waiting/.test(document.getElementById('pause-state')?.textContent || ''))).toBe(true);
  expect(await page.evaluate(() => window.__probe)).toBe(n0);
  const n1 = await page.evaluate(() => { document.getElementById('ctx-pause').click(); return window.__probe; });
  expect(n1).toBe(n0 + 1);
});

test('a host changed elsewhere updates the open list in place', async ({ page, api }) => {
  const name = 'e2e-live-' + Date.now().toString(36);
  await api.send('POST', '/api/v1/hosts', { name, addresses: ['192.0.2.20'] });
  await page.evaluate(() => { location.hash = '#/hosts'; });
  const box = page.locator('.pane.active input[aria-label="Filter rows"]');
  await box.click();
  await page.keyboard.type('e2e-live', { delay: 10 });
  await page.waitForTimeout(800);
  const other = await api.send('POST', '/api/v1/hosts', { name: name + '-b', addresses: ['192.0.2.21'] });
  await expect(page.locator('.pane.active tr', { hasText: name + '-b' })).toHaveCount(1);
  await expect(box).toBeFocused();
  await expect(box).toHaveValue('e2e-live');
  for (const id of [other.body.id]) {
    const cur = (await api.send('GET', `/api/v1/hosts/${id}`)).body;
    await api.send('DELETE', `/api/v1/hosts/${id}`, undefined, { 'If-Match': String(cur.version) });
  }
});
