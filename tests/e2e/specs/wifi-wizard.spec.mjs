// pages: wizard/Wi-Fi network
// The Wi-Fi network wizard (docs/decisions/0037-wifi-access-point.md) on a
// card with no zone yet: it makes the zone wifi, the card's interface with
// DHCP, the way out to the internet and nothing else (need-to-know), the
// radio, the passphrase as a credential (never in the model) and the
// network with its devices kept apart. A second network on the radio's own
// device is refused with the reason. Everything it made is removed again.
import { test, expect, a11y } from '../fixtures.mjs';

test('wifi wizard: a network that reaches the internet only', async ({ page, api }) => {
  const tag = Date.now().toString(36);
  const device = 'wl' + tag.slice(-8);
  const pass = 'lantern-' + tag + '-e2e';
  const list = async plural => { const b = (await api.send('GET', '/api/v1/' + plural)).body; return Array.isArray(b) ? b : b.items || []; };
  const make = async (plural, body) => {
    const r = await api.send('POST', '/api/v1/' + plural, body);
    expect(r.status, `POST ${plural}: ${JSON.stringify(r.body)}`).toBe(201);
    await api.send('POST', '/api/v1/apply/confirm');
    return r.body;
  };
  let node = (await list('cluster-nodes'))[0];
  if (!node) {
    const site = (await list('sites'))[0] || await make('sites', { name: 'wifi-wizard-e2e' });
    node = await make('cluster-nodes', { name: 'wifi-wizard-e2e', hostname: 'wifi-wizard-e2e', address: '192.168.1.1', site: site.id });
  }
  const scope = 'node:' + node.id;
  const zonesBefore = new Set((await list('zones')).map(z => z.id));
  const natBefore = new Set((await list('nat-rules')).map(n => n.id));
  const next = sheet => sheet.locator('.sheet-foot .btn-primary').click();

  try {
    await page.evaluate(() => { location.hash = '#/wifi-networks'; });
    await page.click('#cfg-main header button:has-text("Wi-Fi network…")');
    const sheet = page.locator('.wizard-sheet');
    await page.selectOption('select[aria-label="On the node"]', node.id);
    await page.fill('input[aria-label="Wi-Fi device"]', device);
    await next(sheet);
    // No open network is offered; devices are apart by default.
    await expect(page.locator('select[aria-label="Security"] option[value="open"]')).toHaveCount(0);
    await expect(page.locator('select[aria-label="Devices on this network"]')).toHaveValue('yes');
    await page.fill('input[aria-label="Network name (SSID)"]', 'Office ' + tag);
    await page.fill('input[aria-label="Passphrase"]', pass);
    await page.fill('input[aria-label="Country"]', 'DE');
    await a11y(page, 'the Wi-Fi network wizard');
    await next(sheet);
    await expect(page.locator('input[aria-label="The firewall\'s address on Wi-Fi"]')).toHaveValue('192.168.50.1/24');
    await expect(page.locator('select[aria-label="The internet"]')).toHaveValue('yes');
    await next(sheet);
    await page.waitForSelector('.wizard-body .wizard-review');
    await expect(sheet.locator('.wizard-review')).toContainText('office-' + tag);
    await next(sheet);
    await expect(sheet).toContainText('Wi-Fi network: applied');
    await api.send('POST', '/api/v1/apply/confirm');

    const zones = await list('zones');
    const wifiZ = zones.find(z => z.name === 'wifi');
    const lanZ = zones.find(z => z.name === 'lan');
    const iface = (await list('interfaces')).find(i => i.device === device);
    const radio = (await list('wifi-radios')).find(r => r.device === device);
    const net = (await list('wifi-networks')).find(n => n.name === 'office-' + tag);
    const cred = (await list('credentials')).find(c => c.name === 'wifi-office-' + tag);
    const dhcp = (await list('dhcp-scopes')).find(d => d.interface === iface?.id);
    expect(iface).toMatchObject({ zone: wifiZ.id, addresses: ['192.168.50.1/24'], scope });
    expect(dhcp).toMatchObject({ subnet: '192.168.50.0/24', pools: ['192.168.50.100-192.168.50.199'], router: '192.168.50.1' });
    expect(radio).toMatchObject({ enabled: true, band: '2.4ghz', channel: 6, country: 'DE', scope });
    expect(net).toMatchObject({ ssid: 'Office ' + tag, security: 'wpa2-wpa3', radio: radio.id, credential: cred.id, isolate: true });
    expect(cred.value_set).toBe(true);
    // Out to the uplink; into no other zone.
    const out = (await list('filter-rules')).filter(r => (r.from_zones || []).includes(wifiZ.id));
    expect(out.length).toBeGreaterThan(0);
    for (const r of out) expect((r.to_zones || []).every(z => zones.find(x => x.id === z)?.name === 'wan')).toBe(true);
    if (lanZ) expect(out.some(r => (r.to_zones || []).includes(lanZ.id))).toBe(false);
    const model = JSON.stringify(await Promise.all(['wifi-networks', 'wifi-radios', 'credentials', 'interfaces'].map(list)));
    expect(model).not.toContain(pass);

    // The radio's own device is taken: a second network there is refused.
    await next(sheet);
    await expect(sheet).toBeHidden();
    await page.click('#cfg-main header button:has-text("Wi-Fi network…")');
    await page.selectOption('select[aria-label="On the node"]', node.id);
    await page.fill('input[aria-label="Wi-Fi device"]', device);
    await next(sheet);
    await expect(sheet).toContainText('A further network needs a bridge of its own');
  } finally {
    // Everything the wizard made, the network first; the zone and the
    // masquerade only if they were new.
    const mine = o => o.labels?.wizard === 'wi-fi-network';
    const order = ['wifi-networks', 'credentials', 'wifi-radios', 'dhcp-scopes', 'filter-rules', 'nat-rules', 'interfaces', 'zones'];
    for (const plural of order) {
      if (plural === 'interfaces') {
        // The resolver the wizard added the interface to keeps its others.
        const gone = new Set((await list('interfaces')).filter(mine).map(i => i.id));
        for (const r of (await list('dns-resolvers')).filter(r => (r.interfaces || []).some(i => gone.has(i)))) {
          await api.send('PUT', `/api/v1/dns-resolvers/${r.id}`, { ...r, interfaces: r.interfaces.filter(i => !gone.has(i)) }, { 'If-Match': String(r.version) });
          await api.send('POST', '/api/v1/apply/confirm');
        }
      }
      for (const o of (await list(plural)).filter(mine)) {
        if (plural === 'zones' && zonesBefore.has(o.id) || plural === 'nat-rules' && natBefore.has(o.id)) continue;
        const cur = (await api.send('GET', `/api/v1/${plural}/${o.id}`)).body;
        await api.send('DELETE', `/api/v1/${plural}/${o.id}`, undefined, { 'If-Match': String(cur.version) });
        await api.send('POST', '/api/v1/apply/confirm');
      }
    }
  }
});
