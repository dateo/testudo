// pages: objects/access-settings, objects/access-resources
// Access by name (docs/decisions/0036-access-by-name.md, DA1 and DA2): a
// resource with a DNS name gets a virtual address from the pool, the first
// such resource makes the access settings with the defaults, the address
// stays when the resource is edited, and both lists show it.
import { test, expect, a11y } from '../fixtures.mjs';

test('access by name: virtual address from the pool, settings made once', async ({ page, api }) => {
  const tag = Date.now().toString(36);
  const made = await api.send('POST', '/api/v1/access-resources', {
    name: 'e2e-db-' + tag, type: 'network', names: [`db-${tag}.corp.example`],
    target: '192.0.2.17', protocol: 'tcp', ports: '5432',
  });
  expect(made.status, JSON.stringify(made.body)).toBe(201);
  await api.send('POST', '/api/v1/apply/confirm');

  // The settings exist, with the default IPv4 pool and a unique local /64.
  const settings = (await api.send('GET', '/api/v1/access-settings')).body;
  const items = settings.items ?? settings;
  expect(items).toHaveLength(1);
  expect(items[0].virtual_pool_v4).toBe('100.70.0.0/16');
  expect(items[0].virtual_pool_v6).toMatch(/^fd[0-9a-f]{2}:[0-9a-f:]+\/64$/);

  // The resource has one address from each pool.
  let res = (await api.send('GET', `/api/v1/access-resources/${made.body.id}`)).body;
  expect(res.virtual_addresses).toHaveLength(2);
  expect(res.virtual_addresses[0]).toMatch(/^100\.70\./);
  const first = res.virtual_addresses;

  // An edit that sends other addresses keeps the assigned ones.
  const put = await api.send('PUT', `/api/v1/access-resources/${res.id}`,
    { ...res, ports: '5432-5433', virtual_addresses: ['100.70.9.9'] }, { 'If-Match': String(res.version) });
  expect(put.status, JSON.stringify(put.body)).toBe(200);
  await api.send('POST', '/api/v1/apply/confirm');
  res = (await api.send('GET', `/api/v1/access-resources/${res.id}`)).body;
  expect(res.virtual_addresses).toEqual(first);

  // Both lists show what was made.
  await page.evaluate(() => { location.hash = '#/access-resources'; });
  const row = page.locator('.pane.active tr', { hasText: 'e2e-db-' + tag });
  await expect(row).toHaveCount(1);
  await a11y(page, 'the access resources list');
  await page.evaluate(() => { location.hash = '#/access-settings'; });
  // The row as it is shown: its name links to the object.
  await expect(page.locator('.pane.active').getByRole('link', { name: items[0].name, exact: true })).toHaveCount(1);
  await expect(page.locator('.pane.active').getByRole('cell', { name: '100.70.0.0/16' })).toHaveCount(1);
  await a11y(page, 'the access settings list');

  expect((await api.send('DELETE', `/api/v1/access-resources/${res.id}`, undefined, { 'If-Match': String(res.version) })).status).toBe(204);
  await api.send('POST', '/api/v1/apply/confirm');
});
