// pages: inventory/devices
// J9 of docs/integration/journeys.md: an address an anomaly or a threat
// hit names leads in one step to the device, its host, user, switch port
// and NAC role, and quarantine works from there.
import { test, expect, a11y } from '../fixtures.mjs';

test('who is an address, and quarantine it', async ({ page, api }) => {
  const n = Math.floor(Math.random() * 200 + 20), name = 'e2e-who-' + Date.now().toString(36);
  const ip = '192.0.2.' + n, mac = '00:1B:21:9A:' + n.toString(16).padStart(2, '0').toUpperCase() + ':07';
  expect((await api.send('POST', '/api/test/observe', [
    { IP: ip, MAC: mac, Hostname: name, Source: 'dhcp' },
    { MAC: mac, Switch: 'sw1', SwitchPort: 'Gi1/0/7', VLAN: 20, NACRole: 'staff', Source: 'nac' },
  ])).status).toBe(204);

  // The section another sheet shows for an address (an anomaly's).
  await page.evaluate(async addr => {
    const sec = await window.whoIs(addr);
    sec.id = 'who-test';
    document.querySelector('main, body').prepend(sec);
  }, ip);
  const who = page.locator('#who-test');
  await expect(who).toContainText(name);
  await expect(who).toContainText('sw1 Gi1/0/7 · VLAN 20');
  await expect(who).toContainText('NAC role staff');
  await a11y(page, 'who is an address');

  // Quarantine: the endpoint of the MAC is made and marked.
  await who.getByRole('button', { name: 'Quarantine' }).click();
  await page.getByRole('dialog').getByRole('button', { name: 'Quarantine' }).click();
  await expect.poll(async () => {
    const r = await api.send('GET', '/api/v1/nac-endpoints');
    return (r.body.items || r.body || []).find(e => e.mac === mac.toLowerCase())?.quarantined || false;
  }, { timeout: 10000 }).toBe(true);
  await api.send('POST', '/api/v1/apply/confirm');

  // An address nobody has seen offers Identify.
  await page.evaluate(async () => { const s = await window.whoIs('203.0.113.250'); s.id = 'who-unknown'; document.body.prepend(s); });
  await expect(page.locator('#who-unknown')).toContainText('Unknown device');
  await expect(page.locator('#who-unknown').getByRole('button', { name: 'Identify' })).toBeVisible();
});
