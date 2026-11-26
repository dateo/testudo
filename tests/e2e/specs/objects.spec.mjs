// pages: objects/hosts
// A list of objects and its sheet (ported from scripts/ui-sheet.mjs):
// create through the API, find it with the filter, open it in the sheet,
// edit and save, delete.
import { test, expect, a11y } from '../fixtures.mjs';

test('hosts: list, filter, sheet, edit, delete', async ({ page, api }) => {
  const name = 'e2e-host-' + Date.now().toString(36);
  const made = await api.send('POST', '/api/v1/hosts', { name, addresses: ['192.0.2.10'] });
  expect(made.status).toBe(201);
  await page.evaluate(() => { location.hash = '#/hosts'; });
  const filter = page.locator('.pane.active input[aria-label="Filter rows"]');
  await filter.fill(name);
  const row = page.locator('.pane.active tr', { hasText: name });
  await expect(row).toHaveCount(1);
  await a11y(page, 'the host list');

  await row.locator('a.dt-link, a').first().click();
  const sheet = page.locator('aside.sheet');
  await expect(sheet).toBeVisible();
  await expect(page).toHaveURL(/open=/);
  await sheet.getByRole('button', { name: 'Edit' }).click();
  const desc = sheet.getByLabel(/^Description/).first();
  await desc.fill('set by the browser test');
  // Apply puts it live at once (it rolls back unless confirmed when it
  // changes what runs; a host alone applies directly).
  await sheet.getByRole('button', { name: 'Apply', exact: true }).click();
  await expect.poll(async () => (await api.send('GET', `/api/v1/hosts/${made.body.id}`)).body.description).toBe('set by the browser test');

  await api.send('POST', '/api/v1/apply/confirm');
  const cur = (await api.send('GET', `/api/v1/hosts/${made.body.id}`)).body;
  expect((await api.send('DELETE', `/api/v1/hosts/${cur.id}`, undefined, { 'If-Match': String(cur.version) })).status).toBe(204);
});
