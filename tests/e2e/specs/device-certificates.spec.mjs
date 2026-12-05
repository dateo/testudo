// pages: objects/device-certificates
// Device certificates (docs/decisions/0037-wifi-access-point.md W14): a
// certificate is recorded when a person sets a device up at a captive
// portal. The list shows them under network access with no Create, and
// the configuration API refuses one made by hand: deleting a record
// revokes its serial, so a record made by hand could revoke any
// certificate of the authority.
import { test, expect, a11y } from '../fixtures.mjs';

test('device certificates: listed, never made by hand', async ({ page, api }) => {
  const who = await api.send('GET', '/api/v1/whoami');
  expect(who.status).toBe(200);
  expect(who.body.may.device_certificate.view).toBe(true);
  expect(who.body.may.device_certificate.create).toBe(false);

  const made = await api.send('POST', '/api/v1/device-certificates', {
    name: 'by-hand', user: '00000000-0000-4000-8000-000000000001', network: '00000000-0000-4000-8000-000000000002', serial: '0a1b2c3d',
  });
  expect(made.status).toBe(403);
  expect(JSON.stringify(made.body)).toContain('captive portal');

  await page.evaluate(() => { location.hash = '#/device-certificates'; });
  const pane = page.locator('.pane.active');
  await expect(pane.locator('h2, .tab.active, [aria-selected="true"]', { hasText: 'Device certificates' }).first()).toBeVisible();
  await expect(pane.getByRole('button', { name: /Create device certificate/ })).toHaveCount(0);
  await a11y(page, 'the device certificate list');
});
