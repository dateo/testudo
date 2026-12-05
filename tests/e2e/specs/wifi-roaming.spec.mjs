// pages: objects/wifi-roaming-groups
// Wi-Fi roaming (docs/decisions/0039-wifi-roaming.md): a roaming group of
// the site ties one network of each node together. Two networks of one
// node, or networks with different names, are refused with the reason; a
// group over the same network on two nodes is listed in the Interfaces
// section. The radios stay off, so this unprivileged console starts nothing.
import { test, expect, a11y } from '../fixtures.mjs';

test('wifi roaming: one network of each node, the same network', async ({ page, api }) => {
  const tag = Date.now().toString(36);
  const list = async plural => { const b = (await api.send('GET', '/api/v1/' + plural)).body; return Array.isArray(b) ? b : b.items || []; };
  const made = [];
  const make = async (plural, body) => {
    const r = await api.send('POST', '/api/v1/' + plural, body);
    expect(r.status, `POST ${plural}: ${JSON.stringify(r.body)}`).toBe(201);
    await api.send('POST', '/api/v1/apply/confirm');
    made.unshift([plural, r.body.id]);
    return r.body;
  };
  const site = (await list('sites'))[0] || await make('sites', { name: 'roam-e2e' });
  const node = async name => (await list('cluster-nodes')).find(n => n.name === name && n.site === site.id)
    || await make('cluster-nodes', { name, hostname: name, address: '192.0.2.10', site: site.id });
  const a = await node('roam-e2e-a-' + tag), b = await node('roam-e2e-b-' + tag);
  const cred = await make('credentials', { name: 'e2e-roam-' + tag, type: 'psk', value: 'roam-' + tag + '-words' });
  const network = async (n, name, ssid) => {
    const radio = await make('wifi-radios', { name: name + '-radio', scope: 'node:' + n.id, enabled: false, device: 'wifi' + made.length, band: '2.4ghz', channel: 1, country: 'DE' });
    return make('wifi-networks', { name, scope: 'node:' + n.id, enabled: true, radio: radio.id, ssid, security: 'wpa2-wpa3', credential: cred.id });
  };
  const na = await network(a, 'e2e-roam-a-' + tag, 'Roam ' + tag);
  const nb = await network(b, 'e2e-roam-b-' + tag, 'Roam ' + tag);
  const na2 = await network(a, 'e2e-roam-a2-' + tag, 'Roam ' + tag);
  const nc = await network(b, 'e2e-roam-c-' + tag, 'Other ' + tag);

  const group = (name, nets) => api.send('POST', '/api/v1/wifi-roaming-groups', { name, scope: 'site:' + site.id, enabled: true, networks: nets.map(n => n.id) });
  const same = await group('e2e-same-' + tag, [na, na2]);
  expect(same.status).toBeGreaterThanOrEqual(400);
  expect(JSON.stringify(same.body)).toContain('same node');
  const differ = await group('e2e-differ-' + tag, [na, nc]);
  expect(differ.status).toBeGreaterThanOrEqual(400);
  expect(JSON.stringify(differ.body)).toContain('name (SSID)');
  const ok = await group('e2e-roam-' + tag, [na, nb]);
  expect(ok.status, JSON.stringify(ok.body)).toBe(201);
  await api.send('POST', '/api/v1/apply/confirm');
  made.unshift(['wifi-roaming-groups', ok.body.id]);

  await page.evaluate(() => { location.hash = '#/wifi-roaming-groups'; });
  await expect(page.locator('.pane.active tr', { hasText: 'e2e-roam-' + tag })).toHaveCount(1);
  await a11y(page, 'the Wi-Fi roaming groups');

  for (const [plural, id] of made) {
    const cur = (await api.send('GET', `/api/v1/${plural}/${id}`)).body;
    expect((await api.send('DELETE', `/api/v1/${plural}/${id}`, undefined, { 'If-Match': String(cur.version) })).status).toBe(204);
    await api.send('POST', '/api/v1/apply/confirm');
  }
});
