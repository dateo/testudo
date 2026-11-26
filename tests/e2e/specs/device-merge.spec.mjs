// pages: objects/device-merges
// Two devices that are one machine (docs/integration/adr-journeys.md, I2):
// the list suggests the merge with its reason, the merge sheet chooses a
// field, the merged device shows both, and Separate undoes it with
// nothing lost.
import { test, expect, a11y } from '../fixtures.mjs';

test('suggest, merge with a field choice, and separate', async ({ page, api }) => {
  const n = Math.floor(Math.random() * 200 + 20), tag = Date.now().toString(36);
  const hex = n.toString(16).padStart(2, '0').toUpperCase();
  const cert = `${tag}@E2E CA`;
  const [wired, wifi] = [`00:1B:21:${hex}:00:01`, `3C:52:82:${hex}:00:02`];
  expect((await api.send('POST', '/api/test/observe', [
    { IP: '192.0.2.' + n, MAC: wired, Hostname: 'm-' + tag, Certificate: cert, Source: 'nac' },
    { IP: '198.51.100.' + n, MAC: wifi, Hostname: 'm-' + tag + '-wlan', Certificate: cert, Source: 'nac' },
  ])).status).toBe(204);

  await page.evaluate(() => { location.hash = '#/live/devices'; });
  const banner = page.locator('#device-suggestions');
  await expect(banner).toBeVisible({ timeout: 15000 });
  const item = banner.locator('li', { hasText: 'm-' + tag });
  await expect(item).toContainText('the same client certificate');
  await a11y(page, 'the device list with suggestions');
  await item.getByRole('button', { name: 'Merge…' }).click();

  const sheet = page.locator('aside.sheet');
  await expect(sheet).toBeVisible();
  // The names disagree: choose the Wi-Fi one.
  await sheet.getByLabel('m-' + tag + '-wlan').check();
  await a11y(page, 'the merge sheet');
  await sheet.getByRole('button', { name: 'Merge', exact: true }).click();
  // A merge changes nothing running: it applies at once (ADR 0017).
  await expect(page.locator('.fb-toast', { hasText: /^Merged\.$/ })).toBeVisible();

  // One device, named by the choice, with both addresses.
  const table = page.locator('.pane.active .dt', { has: page.locator('th', { hasText: 'Plugged in' }) });
  await table.locator('input[aria-label="Filter rows"]').fill('m-' + tag);
  const rows = table.locator('tbody tr', { hasText: 'm-' + tag });
  await expect(rows).toHaveCount(1, { timeout: 15000 });
  await expect(rows).toContainText('m-' + tag + '-wlan');

  // The merge is a model object with its own list.
  await page.evaluate(() => { location.hash = '#/device-merges'; });
  await expect(page.locator('.pane.active tr', { hasText: 'merge-m-' + tag })).toHaveCount(1, { timeout: 15000 });

  // Separate from the merged device's sheet.
  await page.evaluate(() => { location.hash = '#/live/devices'; });
  await table.locator('input[aria-label="Filter rows"]').fill('m-' + tag);
  await rows.locator('a.dt-link').click();
  await sheet.getByRole('button', { name: 'Separate' }).click();
  await page.getByRole('button', { name: 'Separate', exact: true }).last().click();
  await expect(page.locator('.fb-toast', { hasText: /^Separated\.$/ })).toBeVisible();
  await expect(table.locator('tbody tr', { hasText: 'm-' + tag })).toHaveCount(2, { timeout: 15000 });
});
