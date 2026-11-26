// pages: inventory/devices
// A device is what every source said about it (docs/integration/
// adr-journeys.md, step 3.4): the list shows the resolved fields and says
// on hover where each comes from; the sheet lists every evidence entry.
// Observations come in through the test hook POST /api/test/observe.
import { test, expect, a11y } from '../fixtures.mjs';

test('a device shows where its fields come from, and keeps its row when its address changes', async ({ page, api }) => {
  // The light and dark runs share one console: each its own device.
  const n = Math.floor(Math.random() * 200 + 20), name = 'e2e-nas-' + Date.now().toString(36);
  const mac = '00:1B:21:3A:' + n.toString(16).padStart(2, '0').toUpperCase() + ':10';
  const [ip, ip2] = ['192.0.2.' + n, '198.51.100.' + n];
  const obs = list => api.send('POST', '/api/test/observe', list);
  expect((await obs([
    { IP: ip, MAC: mac, Hostname: name, Source: 'dhcp' },
    { IP: ip, OSHint: 'Linux 5.0 - 5.14', OSFamily: 'Linux 5.X', OSConfidence: 96, OpenPorts: [22, 2049], Source: 'nmap' },
    { IP: ip, Hostname: 'Living-Room-TV', Source: 'mdns' },
  ])).status).toBe(204);

  await page.evaluate(() => { location.hash = '#/live/devices'; });
  // The pane has the neighbour table too: the device table is the one
  // with the "Plugged in" column.
  const table = page.locator('.pane.active .dt', { has: page.locator('th', { hasText: 'Plugged in' }) });
  await table.locator('input[aria-label="Filter rows"]').fill(name);
  const row = table.locator('tr', { hasText: name });
  await expect(row).toHaveCount(1, { timeout: 15000 });
  // The DHCP name outranks the mDNS one; the OS says it is nmap's guess.
  await expect(row.locator('span[title^="from nmap"]')).toHaveText('Linux 5.0 - 5.14');
  await expect(row.locator('span[title^="from DHCP"]')).toHaveText(name);
  await a11y(page, 'the device list');

  await row.locator('a.dt-link').click();
  const sheet = page.locator('aside.sheet');
  await expect(sheet).toBeVisible();
  await expect(sheet.locator('tr', { hasText: 'Operating system' }).getByText(/from nmap, .*96 %/)).toBeVisible();
  // Every statement is listed, the mDNS name too.
  await expect(sheet.locator('table.cfg-table:not(.kv) tr', { hasText: 'Living-Room-TV' })).toHaveCount(1);
  await a11y(page, 'the device sheet');
  await page.keyboard.press('Escape');

  // A new lease: the same device, a new address.
  expect((await obs([{ IP: ip2, MAC: mac, Source: 'arp' }])).status).toBe(204);
  await expect(row).toHaveCount(1, { timeout: 15000 });
  await expect(row).toContainText(ip2, { timeout: 15000 });
});
