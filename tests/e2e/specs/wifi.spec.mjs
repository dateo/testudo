// pages: objects/wifi-radios, objects/wifi-networks
// Wi-Fi access points (docs/decisions/0037-wifi-access-point.md): a radio
// and its network are made through the API, the radio switched off so this
// unprivileged console has nothing to start; both lists show them in the
// Interfaces section, with the band and the security in words. The
// passphrase lives in a credential and never comes back from the API.
import { test, expect, a11y } from '../fixtures.mjs';

test('wifi: radio and network in the Interfaces section, passphrase never shown', async ({ page, api }) => {
  const tag = Date.now().toString(36);
  const list = async plural => { const b = (await api.send('GET', '/api/v1/' + plural)).body; return Array.isArray(b) ? b : b.items || []; };
  // make creates an object and confirms it: the next change waits for that.
  const make = async (plural, body) => {
    const r = await api.send('POST', '/api/v1/' + plural, body);
    expect(r.status, `POST ${plural}: ${JSON.stringify(r.body)}`).toBe(201);
    await api.send('POST', '/api/v1/apply/confirm');
    return r.body;
  };
  let node = (await list('cluster-nodes'))[0];
  if (!node) {
    const site = (await list('sites'))[0] || await make('sites', { name: 'wifi-e2e' });
    node = await make('cluster-nodes', { name: 'wifi-e2e', hostname: 'wifi-e2e', address: '192.168.1.1', site: site.id });
  }
  const scope = 'node:' + node.id;
  const secret = 'pass-' + tag + '-words';

  const cred = { body: await make('credentials', { name: 'e2e-wifi-' + tag, type: 'psk', value: secret }) };
  const radio = await api.send('POST', '/api/v1/wifi-radios', {
    name: 'e2e-radio-' + tag, scope, enabled: false, device: 'wifi0', band: '2.4ghz', channel: 6, country: 'DE',
  });
  expect(radio.status, JSON.stringify(radio.body)).toBe(201);
  await api.send('POST', '/api/v1/apply/confirm');
  // A channel of the other band is refused, with the reason.
  const bad = await api.send('POST', '/api/v1/wifi-radios', {
    name: 'e2e-bad-' + tag, scope, enabled: false, device: 'wifi1', band: '2.4ghz', channel: 36, country: 'DE',
  });
  expect(bad.status).toBe(422);
  expect(JSON.stringify(bad.body)).toContain('2.4 GHz channel');
  const net = await api.send('POST', '/api/v1/wifi-networks', {
    name: 'e2e-net-' + tag, scope, enabled: true, radio: radio.body.id, ssid: 'Office ' + tag, security: 'wpa2-wpa3', credential: cred.body.id,
  });
  expect(net.status, JSON.stringify(net.body)).toBe(201);
  await api.send('POST', '/api/v1/apply/confirm');
  expect(JSON.stringify(net.body)).not.toContain(secret);

  await page.evaluate(() => { location.hash = '#/wifi-radios'; });
  const rrow = page.locator('.pane.active tr', { hasText: 'e2e-radio-' + tag });
  await expect(rrow).toHaveCount(1);
  await expect(rrow).toContainText('2.4 GHz');
  await a11y(page, 'the Wi-Fi radios');

  await page.evaluate(() => { location.hash = '#/wifi-networks'; });
  const nrow = page.locator('.pane.active tr', { hasText: 'e2e-net-' + tag });
  await expect(nrow).toHaveCount(1);
  await expect(nrow).toContainText('WPA2 and WPA3');
  await a11y(page, 'the Wi-Fi networks');

  const got = await api.send('GET', `/api/v1/wifi-networks/${net.body.id}`);
  expect(JSON.stringify(got.body)).not.toContain(secret);

  for (const [plural, id] of [['wifi-networks', net.body.id], ['wifi-radios', radio.body.id], ['credentials', cred.body.id]]) {
    const cur = (await api.send('GET', `/api/v1/${plural}/${id}`)).body;
    expect((await api.send('DELETE', `/api/v1/${plural}/${id}`, undefined, { 'If-Match': String(cur.version) })).status).toBe(204);
    await api.send('POST', '/api/v1/apply/confirm');
  }
});
