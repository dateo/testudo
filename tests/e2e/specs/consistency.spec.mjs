// pages: consistency
// Objects › Consistency (ADR I5 of docs/integration/adr-journeys.md): a
// record that answers an address no host or device has is a finding, and
// its fix deletes the record as one change.
import { test, expect, a11y } from '../fixtures.mjs';

test('a record to nowhere is found and fixed', async ({ page, api }) => {
  const name = 'e2e-gone-' + Date.now().toString(36);
  const ip = '203.0.113.' + Math.floor(Math.random() * 50 + 200);
  const rec = await api.send('POST', '/api/v1/dns-records', { name, host: `${name}.home.arpa`, type: 'A', value: ip });
  expect(rec.status).toBe(201);
  await api.send('POST', '/api/v1/apply/confirm');

  await page.evaluate(() => { location.hash = '#/live/consistency'; });
  const finding = page.locator('.pane.active .mismatch', { hasText: `${name}.home.arpa answers ${ip}` });
  await expect(finding).toBeVisible({ timeout: 15000 });
  await a11y(page, 'the consistency findings');
  await finding.getByRole('button', { name: 'Delete the record' }).click();
  await expect.poll(async () => (await api.send('GET', `/api/v1/dns-records/${rec.body.id}`)).status, { timeout: 10000 }).toBe(404);
  await expect(finding).toHaveCount(0);
  await api.send('POST', '/api/v1/apply/confirm');
});
