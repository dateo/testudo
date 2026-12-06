// Phones with the Testudo app (docs/decisions/0042-ios-app.md): every
// user pairs their own phone in Settings, My account, with a QR code that
// carries the console's address, a code good for five minutes and the
// pins of its certificate. The console under test serves plain HTTP, so
// the server refuses a code there (a phone pins the certificate); the QR
// code itself is drawn from a code the test hands the page.
import { test, expect, a11y, NOW } from '../fixtures.mjs';

test('my phones: none paired, no code without HTTPS, the QR code drawn', async ({ page, api }) => {
  const me = await api.send('GET', '/api/v1/me');
  expect(me.status).toBe(200);
  expect(me.body.devices).toEqual([]);

  const refused = await api.send('POST', '/api/v1/me/devices/pair', {}, { Origin: new URL(page.url()).origin });
  expect(refused.status).toBe(409);
  expect(String(refused.body)).toContain('HTTPS');

  // Nobody creates a phone by hand, the administrator neither.
  const who = await api.send('GET', '/api/v1/whoami');
  expect(who.body.may.mobile_device.create).toBe(false);

  await page.evaluate(() => { location.hash = '#/live/settings'; });
  const card = page.locator('#account-card');
  await expect(card.getByRole('heading', { name: 'My phones' })).toBeVisible();
  await expect(card.locator('#me-phones')).toContainText('No phone is paired.');

  const code = 'K7QX2M9PZR4TWB3N';
  await page.route('**/api/v1/me/devices/pair', route => route.fulfill({
    status: 201, contentType: 'application/json',
    body: JSON.stringify({ code, server: 'https://fw.example', pins: ['n4bQgYhMfWWaL+qgxVrQFaO/TxsrC4Is0V1sFbDwCgg='],
      expires_at: new Date(NOW.getTime() + 5 * 60_000).toISOString(),
      uri: `testudo://pair?code=${code}&pin=n4bQgYhMfWWaL%2BqgxVrQFaO%2FTxsrC4Is0V1sFbDwCgg%3D&server=https%3A%2F%2Ffw.example` }),
  }));
  await card.getByRole('button', { name: 'Pair a phone' }).click();
  await expect(card.locator('#phone-pair')).toBeVisible();
  await expect(card.locator('#phone-pair-qr svg')).toBeVisible();
  await expect(card.locator('#phone-pair-code')).toHaveText(code);
  await expect(card.getByRole('timer')).toContainText('good for');
  await a11y(page, 'my account with a pairing code');
});
