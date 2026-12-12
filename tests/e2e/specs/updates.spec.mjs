// pages: objects/update-policies
// System › Updates (docs/decisions/0047-appliance-updates.md): an update
// policy is a model object like any other, and the Updates view of the
// node says what runs here and what the policy offers. The test server
// runs without kernel writes, so the view says the node runs no update
// manager instead of failing; the appliance test (QEMU) drives the rest.
import { test, expect, a11y } from '../fixtures.mjs';

test('update policies: made, refused when wrong', async ({ page, api }) => {
  const bad = await api.send('POST', '/api/v1/update-policies', { name: 'bad', channel: 'nightly!', source: 'ftp://x' });
  expect(bad.status).toBe(422);
  const made = await api.send('POST', '/api/v1/update-policies', {
    name: 'stable-at-night', channel: 'stable', source: 'file:///srv/testudo-releases',
    window_days: ['sat', 'sun'], window_from: '02:00', window_to: '05:00', window_tz: 'Europe/Berlin', reboot: 'in_window',
  });
  expect([200, 201, 202]).toContain(made.status);

  await page.evaluate(() => { location.hash = '#/update-policies'; });
  const pane = page.locator('.pane.active');
  await expect(pane.getByText('stable-at-night').first()).toBeVisible();
  await a11y(page, 'the update policy list');
});

test('updates view: shows this node or says why not', async ({ page }) => {
  await page.evaluate(() => { location.hash = '#/updates'; });
  const main = page.locator('#cfg-main');
  await expect(main.locator('h2', { hasText: 'Updates' })).toBeVisible();
  await expect(main).toContainText(/Running|no update manager/);
  await a11y(page, 'the updates view');
});
