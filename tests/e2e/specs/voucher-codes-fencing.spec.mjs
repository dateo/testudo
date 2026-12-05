// pages: voucher_batch, fence_device
// A voucher batch shows its codes for printing (issue #70), and a fence
// device can be asked for its power state (issue #74). Everything made is
// removed again.
import { test, expect } from '../fixtures.mjs';

test('a voucher batch shows its codes, a fence device its power check', async ({ page, api }) => {
  const tag = Date.now().toString(36);
  const made = [];
  const make = async (plural, body) => {
    const r = await api.send('POST', '/api/v1/' + plural, body);
    expect(r.status, `POST ${plural}: ${JSON.stringify(r.body)}`).toBe(201);
    await api.send('POST', '/api/v1/apply/confirm');
    made.unshift([plural, r.body]);
    return r.body;
  };
  const list = async plural => { const b = (await api.send('GET', '/api/v1/' + plural)).body; return Array.isArray(b) ? b : b.items || []; };
  try {
    const zone = await make('zones', { name: 'vc-' + tag, default_action: 'drop' });
    const portal = await make('captive-portals', { name: 'vc-' + tag, enabled: true, zones: [zone.id], methods: ['vouchers'] });
    const batch = await make('voucher-batches', { name: 'lobby-' + tag, enabled: true, portal: portal.id, count: 3, duration: '24h' });

    await page.evaluate(id => { location.hash = '#/voucher-batches/' + id; }, batch.id);
    await page.click('button:has-text("Show the codes")');
    const codes = page.locator('.voucher-grid li');
    await expect(codes).toHaveCount(3);
    await expect(codes.first().locator('code')).toHaveText(/\S{4,}/);
    await expect(page.locator('.voucher-sheet')).toContainText('3 codes, 0 used');
    await expect(page.locator('.voucher-sheet button:has-text("Print")')).toBeVisible();

    let node = (await list('cluster-nodes'))[0];
    if (!node) {
      const site = (await list('sites'))[0] || await make('sites', { name: 'vc-' + tag });
      node = await make('cluster-nodes', { name: 'vc-' + tag, hostname: 'vc-' + tag, address: '192.0.2.10', site: site.id });
    }
    const dev = await make('fence-devices', { name: 'bmc-' + tag, enabled: true, node: node.id, type: 'redfish', address: 'https://192.0.2.250' });
    await page.evaluate(id => { location.hash = '#/fence-devices/' + id; }, dev.id);
    await expect(page.locator('button:has-text("Check the power state")')).toBeVisible();
  } finally {
    for (const [plural, o] of made) {
      const cur = (await api.send('GET', `/api/v1/${plural}/${o.id}`)).body;
      await api.send('DELETE', `/api/v1/${plural}/${o.id}`, undefined, { 'If-Match': `"${cur?.version ?? o.version}"` });
      await api.send('POST', '/api/v1/apply/confirm');
    }
  }
});
