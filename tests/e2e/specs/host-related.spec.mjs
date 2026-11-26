// pages: objects/hosts
// J1 of docs/integration/journeys.md: a new host offers its DNS record and
// reverse entry in the same form, says where the domain came from, and
// saves them with the host as one reviewed change; the record follows the
// host.
import { test, expect, a11y } from '../fixtures.mjs';

test('a new host brings its DNS record, reviewed and applied together', async ({ page, api }) => {
  const name = 'e2e-rel-' + Date.now().toString(36);
  const ip = '192.0.2.' + Math.floor(Math.random() * 200 + 20);
  await page.evaluate(() => { location.hash = '#/hosts/new'; });
  const form = page.locator('form.cfg-form');
  await form.getByLabel(/^Name/).first().fill(name);
  // The addresses are a list: type one and add it.
  const addr = form.getByRole('combobox', { name: /^Addresses/ });
  await addr.fill(ip);
  await addr.press('Enter');
  const panel = page.locator('.host-related');
  const rec = panel.locator('.hr-item', { hasText: `DNS A record ${name}.home.arpa` });
  await expect(rec).toBeVisible({ timeout: 10000 });
  await expect(rec.locator('input[type=checkbox]')).toBeChecked();
  await expect(rec).toContainText('From the domain home.arpa');
  await expect(panel.locator('.hr-item', { hasText: 'Reverse entries (PTR)' })).toContainText('in-addr.arpa');
  await a11y(page, 'the host form with what comes with it');

  await page.getByRole('button', { name: 'Apply', exact: true }).first().click();
  const dialog = page.getByRole('dialog', { name: /Apply the host and what comes with it/ });
  await expect(dialog).toBeVisible();
  await expect(dialog).toContainText(`New host ${name}`);
  await expect(dialog).toContainText('New dns record');
  await dialog.getByRole('button', { name: 'Apply all' }).click();

  // Both exist, and the record publishes the host rather than a copy.
  const list = async plural => { const r = await api.send('GET', '/api/v1/' + plural); return r.body.items || r.body || []; };
  await expect.poll(async () => (await list('hosts')).filter(h => h.name === name).length, { timeout: 10000 }).toBe(1);
  const host = (await list('hosts')).find(h => h.name === name);
  const r = (await list('dns-records')).find(x => x.host === `${name}.home.arpa`);
  expect(r?.target_host).toBe(host.id);
  expect(r?.value || '').toBe('');
  await api.send('POST', '/api/v1/apply/confirm');
});

// J6: a device found by discovery becomes a host through the same form,
// filled from the device, offering what comes with it.
test('a device becomes a host with its DNS record', async ({ page, api }) => {
  const n = Math.floor(Math.random() * 200 + 20), name = 'e2e-dev-' + Date.now().toString(36);
  const ip = '198.51.100.' + n, mac = '00:1B:21:7E:' + n.toString(16).padStart(2, '0').toUpperCase() + ':01';
  expect((await api.send('POST', '/api/test/observe', [{ IP: ip, MAC: mac, Hostname: name, Source: 'dhcp' }])).status).toBe(204);
  await page.evaluate(() => { location.hash = '#/live/devices'; });
  const table = page.locator('.pane.active .dt', { has: page.locator('th', { hasText: 'Plugged in' }) });
  await table.locator('input[aria-label="Filter rows"]').fill(name);
  const row = table.locator('tbody tr', { hasText: name });
  await expect(row).toHaveCount(1, { timeout: 15000 });
  await row.getByRole('button', { name: 'Actions' }).click();
  await page.getByRole('menuitem', { name: 'Make a host with DNS and DHCP…' }).click();
  const form = page.locator('form.cfg-form');
  await expect(form.getByLabel(/^Name/).first()).toHaveValue(name);
  await expect(page.locator('.host-related .hr-item', { hasText: `DNS A record ${name}.home.arpa` })).toBeVisible({ timeout: 10000 });
  // Saved, the host keeps the device it was made from.
  await page.getByRole('button', { name: 'Apply', exact: true }).first().click();
  await page.getByRole('dialog', { name: /Apply the host/ }).getByRole('button', { name: 'Apply all' }).click();
  const dev = (await api.send('GET', '/api/devices/' + ip)).body;
  await expect.poll(async () => {
    const r = await api.send('GET', '/api/v1/hosts');
    return (r.body.items || r.body || []).find(h => h.name === name)?.devices || [];
  }, { timeout: 10000 }).toEqual([dev.id]);
  await api.send('POST', '/api/v1/apply/confirm');
});

// J3: deleting a host offers to detach or delete what derives from it; the
// record keeps the host's address as its own value.
test('deleting a host releases its DNS record', async ({ page, api }) => {
  const name = 'e2e-del-' + Date.now().toString(36);
  const ip = '203.0.113.' + Math.floor(Math.random() * 200 + 20);
  const h = await api.send('POST', '/api/v1/hosts', { name, addresses: [ip] });
  expect(h.status, JSON.stringify(h.body)).toBe(201);
  const rec = await api.send('POST', '/api/v1/dns-records', { name: name + '-a', host: `${name}.home.arpa`, type: 'A', target_host: h.body.id });
  expect(rec.status).toBe(201);
  await api.send('POST', '/api/v1/apply/confirm');

  await page.evaluate(id => { location.hash = '#/hosts?open=' + id; }, h.body.id);
  const sheet = page.locator('aside.sheet');
  await expect(sheet).toBeVisible();
  await sheet.getByRole('button', { name: 'More actions' }).click();
  await page.getByRole('menuitem', { name: 'Delete' }).click();
  const rel = sheet.locator('.host-release');
  await expect(rel).toContainText(`A record ${name}.home.arpa`);
  await expect(rel.getByLabel(`Keep the record, answering ${ip}`)).toBeChecked();
  await a11y(page, 'releasing a host');
  await rel.getByRole('button', { name: `Delete ${name} with these` }).click();
  await expect.poll(async () => (await api.send('GET', `/api/v1/hosts/${h.body.id}`)).status, { timeout: 10000 }).toBe(404);
  const after = (await api.send('GET', `/api/v1/dns-records/${rec.body.id}`)).body;
  expect(after.value).toBe(ip);
  expect(after.target_host || '').toBe('');
  await api.send('POST', '/api/v1/apply/confirm');
});
