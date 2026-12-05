// pages: wizard/Guest Wi-Fi
// The Guest Wi-Fi wizard (docs/decisions/0037-wifi-access-point.md, W10
// and W11) on a card with no radio yet: it makes the zone guest on the
// bridge br-guest with DHCP, the way out to the internet and nothing else
// (need-to-know), the radio, the passphrase as a credential (never in the
// model), the network on the bridge with its devices always apart, the
// captive portal on the zone and a first batch of vouchers. Everything it
// made is removed again.
import { test, expect, a11y } from '../fixtures.mjs';

test('guest wifi: its own zone, internet only, behind the portal', async ({ page, api }) => {
  const tag = Date.now().toString(36);
  const device = 'wg' + tag.slice(-8);
  const pass = 'welcome-' + tag + '-e2e';
  const ssid = 'Guests ' + tag;
  const list = async plural => { const b = (await api.send('GET', '/api/v1/' + plural)).body; return Array.isArray(b) ? b : b.items || []; };
  const make = async (plural, body) => {
    const r = await api.send('POST', '/api/v1/' + plural, body);
    expect(r.status, `POST ${plural}: ${JSON.stringify(r.body)}`).toBe(201);
    await api.send('POST', '/api/v1/apply/confirm');
    return r.body;
  };
  let node = (await list('cluster-nodes'))[0];
  if (!node) {
    const site = (await list('sites'))[0] || await make('sites', { name: 'guest-wifi-e2e' });
    node = await make('cluster-nodes', { name: 'guest-wifi-e2e', hostname: 'guest-wifi-e2e', address: '192.168.1.1', site: site.id });
  }
  const scope = 'node:' + node.id;
  // The way out needs an uplink zone; the first-setup spec makes one, but
  // this spec must not depend on running after it.
  const madeWan = (await list('zones')).some(z => z.name === 'wan') ? null : await make('zones', { name: 'wan', default_action: 'drop' });
  const before = {};
  for (const p of ['zones', 'nat-rules', 'bridges', 'captive-portals']) before[p] = new Set((await list(p)).map(o => o.id));
  const next = sheet => sheet.locator('.sheet-foot .btn-primary').click();

  try {
    await page.evaluate(() => { location.hash = '#/wifi-networks'; });
    await page.click('#cfg-main header button:has-text("Guest Wi-Fi…")');
    const sheet = page.locator('.wizard-sheet');
    await page.selectOption('select[aria-label="On the node"]', node.id);
    await page.fill('input[aria-label="Wi-Fi device"]', device);
    await page.fill('input[aria-label="Country"]', 'DE');
    await next(sheet);
    // With a passphrase by default; open is offered, the portal being the door.
    await expect(page.locator('select[aria-label="Joining"]')).toHaveValue('wpa2-wpa3');
    await expect(sheet).toContainText('always apart');
    await page.fill('input[aria-label="Network name (SSID)"]', ssid);
    await page.fill('input[aria-label="Passphrase"]', pass);
    await a11y(page, 'the Guest Wi-Fi wizard');
    await next(sheet);
    await expect(page.locator('select[aria-label="Guests get in with"]')).toHaveValue('vouchers');
    await expect(sheet).toContainText('internet only');
    if (await page.locator('input[aria-label="The firewall\'s address for guests"]').count()) {
      await expect(page.locator('input[aria-label="The firewall\'s address for guests"]')).toHaveValue('192.168.60.1/24');
    }
    await next(sheet);
    await page.waitForSelector('.wizard-body .wizard-review');
    await next(sheet);
    await expect(sheet).toContainText('Guest Wi-Fi: applied');
    await api.send('POST', '/api/v1/apply/confirm');

    const zones = await list('zones');
    const guestZ = zones.find(z => z.name === 'guest');
    const bridge = (await list('bridges')).find(b => b.device === 'br-guest' && b.scope === scope);
    const iface = (await list('interfaces')).find(i => i.device === 'br-guest' && i.scope === scope);
    const radio = (await list('wifi-radios')).find(r => r.device === device);
    const net = (await list('wifi-networks')).find(n => n.ssid === ssid);
    const cred = (await list('credentials')).find(c => c.id === net?.credential);
    const portal = (await list('captive-portals')).find(p => (p.zones || []).includes(guestZ?.id));
    const batch = (await list('voucher-batches')).find(b => b.portal === portal?.id && b.labels?.wizard === 'guest-wi-fi');
    expect(guestZ).toMatchObject({ default_action: 'drop' });
    expect(bridge).toMatchObject({ enabled: true });
    expect(iface).toMatchObject({ zone: guestZ.id });
    expect(radio).toMatchObject({ enabled: true, band: '2.4ghz', country: 'DE', scope });
    expect(net).toMatchObject({ security: 'wpa2-wpa3', radio: radio.id, bridge: bridge.id, isolate: true, scope });
    expect(cred.value_set).toBe(true);
    expect(portal).toMatchObject({ enabled: true, methods: ['vouchers'] });
    expect(batch).toMatchObject({ count: 20, duration: '24h' });
    // Out to the uplink; into no other zone.
    const out = (await list('filter-rules')).filter(r => (r.from_zones || []).includes(guestZ.id));
    expect(out.length).toBeGreaterThan(0);
    for (const r of out) expect((r.to_zones || []).every(z => zones.find(x => x.id === z)?.name === 'wan')).toBe(true);
    const model = JSON.stringify(await Promise.all(['wifi-networks', 'wifi-radios', 'credentials', 'captive-portals'].map(list)));
    expect(model).not.toContain(pass);
    await next(sheet);
    await expect(sheet).toBeHidden();
  } finally {
    // Everything the wizard made, in the order the references allow; what
    // existed before stays.
    const mine = o => o.labels?.wizard === 'guest-wi-fi';
    const order = ['voucher-batches', 'captive-portals', 'wifi-networks', 'credentials', 'wifi-radios', 'dhcp-scopes', 'filter-rules', 'nat-rules',
      'interfaces', 'bridges', 'zones'];
    for (const plural of order) {
      if (plural === 'interfaces') {
        const gone = new Set((await list('interfaces')).filter(mine).map(i => i.id));
        for (const r of (await list('dns-resolvers')).filter(r => (r.interfaces || []).some(i => gone.has(i)))) {
          await api.send('PUT', `/api/v1/dns-resolvers/${r.id}`, { ...r, interfaces: r.interfaces.filter(i => !gone.has(i)) }, { 'If-Match': String(r.version) });
          await api.send('POST', '/api/v1/apply/confirm');
        }
      }
      for (const o of (await list(plural)).filter(mine)) {
        if (before[plural]?.has(o.id)) continue;
        const cur = (await api.send('GET', `/api/v1/${plural}/${o.id}`)).body;
        await api.send('DELETE', `/api/v1/${plural}/${o.id}`, undefined, { 'If-Match': String(cur.version) });
        await api.send('POST', '/api/v1/apply/confirm');
      }
    }
    if (madeWan) {
      const cur = (await api.send('GET', `/api/v1/zones/${madeWan.id}`)).body;
      await api.send('DELETE', `/api/v1/zones/${madeWan.id}`, undefined, { 'If-Match': String(cur.version) });
      await api.send('POST', '/api/v1/apply/confirm');
    }
  }
});
