// pages: wizard/Port forward
// The port-forward wizard on a line whose address changes (ADR 0035, DD4):
// the zone's interface takes its address by DHCP, so the forward names the
// interface and no address, with reflection, and an address typed for it
// is refused with the reason.
import { test, expect, a11y } from '../fixtures.mjs';

test('port forward on a DHCP line: no address, the interface, reflection', async ({ page, api }) => {
  const tag = Date.now().toString(36);
  const zone = await api.send('POST', '/api/v1/zones', { name: 'line-' + tag, default_action: 'drop' });
  expect(zone.status, JSON.stringify(zone.body)).toBe(201);
  await api.send('POST', '/api/v1/apply/confirm');
  // The console under test has no DHCP client to apply a DHCP interface
  // with: the interface is made plain, and the page is told it takes its
  // address by DHCP (the wizard reads the list of interfaces).
  const iface = await api.send('POST', '/api/v1/interfaces', { name: 'line-' + tag, device: 'e2e' + tag.slice(-6), zone: zone.body.id, enabled: true });
  expect(iface.status, JSON.stringify(iface.body)).toBe(201);
  await api.send('POST', '/api/v1/apply/confirm');
  await page.route(/\/api\/v1\/interfaces(\?.*)?$/, async route => {
    if (route.request().method() !== 'GET') return route.continue();
    const res = await route.fetch();
    const body = await res.json();
    const mark = l => l.map(i => (i.id === iface.body.id ? { ...i, dhcp: true } : i));
    return route.fulfill({ response: res, json: Array.isArray(body) ? mark(body) : { ...body, items: mark(body.items || []) } });
  });

  await page.evaluate(() => { location.hash = '#/nat-rules'; });
  await page.click('#cfg-main header button:has-text("Port forward…")');
  const sheet = page.locator('.wizard-sheet');
  await page.fill('input[aria-label="Name"]', 'fwd-' + tag);
  await page.fill('input[aria-label="Port outside"]', '2222');
  await page.fill('input[aria-label="Server inside"]', '10.9.0.22');
  await page.fill('input[aria-label="Port on the server"]', '22');
  await sheet.locator('.sheet-foot .btn-primary').click();
  await page.selectOption('select[aria-label="From the zone"]', zone.body.id);
  // A typed address is refused: the line's address changes.
  await page.fill('input[aria-label="Address outside"]', '203.0.113.5');
  await sheet.locator('.sheet-foot .btn-primary').click();
  await expect(sheet).toContainText('gets its address by DHCP');
  await a11y(page, 'the port-forward wizard');
  await page.fill('input[aria-label="Address outside"]', '');
  await sheet.locator('.sheet-foot .btn-primary').click();
  await sheet.locator('.sheet-foot .btn-primary').click();
  await page.waitForSelector('.wizard-body .wizard-review');
  await sheet.locator('.sheet-foot .btn-primary').click();

  let rule;
  await expect.poll(async () => {
    const all = (await api.send('GET', '/api/v1/nat-rules')).body;
    rule = (Array.isArray(all) ? all : all.items || []).find(r => r.name === 'fwd-' + tag);
    return !!rule;
  }).toBe(true);
  expect(rule.destination || '').toBe('');
  expect(rule.interface).toBe(iface.body.id);
  expect(rule.reflection).toBe(true);
  await api.send('POST', '/api/v1/apply/confirm');
});
