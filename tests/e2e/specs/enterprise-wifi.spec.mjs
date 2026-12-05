// pages: wizard/Enterprise Wi-Fi
// The Enterprise Wi-Fi wizard (docs/decisions/0037-wifi-access-point.md,
// W12) on a card with no radio yet: each user signs in through network
// access. It makes the shared secret as a credential (never in the model),
// the node's own RADIUS client on 127.0.0.1 for hostapd with CoA, a new
// bridge in the role's zone with its address and DHCP, the role's VLAN for
// this access point, the radio, the network with its VLANs, EAP-TTLS in
// network access, and a Monitor scope with the default role. Everything it
// made or changed is removed again.
import { test, expect, a11y } from '../fixtures.mjs';

test('enterprise wifi: sign-in through network access, the role onto its bridge', async ({ page, api }) => {
  const tag = Date.now().toString(36);
  const device = 'we' + tag.slice(-8);
  const ssid = 'Corp ' + tag;
  const vid = 300 + (parseInt(tag.slice(-3), 36) % 3000);
  const list = async plural => { const b = (await api.send('GET', '/api/v1/' + plural)).body; return Array.isArray(b) ? b : b.items || []; };
  const make = async (plural, body) => {
    const r = await api.send('POST', '/api/v1/' + plural, body);
    expect(r.status, `POST ${plural}: ${JSON.stringify(r.body)}`).toBe(201);
    await api.send('POST', '/api/v1/apply/confirm');
    return r.body;
  };
  const drop = async (plural, id) => {
    const cur = (await api.send('GET', `/api/v1/${plural}/${id}`)).body;
    if (!cur?.version) return;
    await api.send('DELETE', `/api/v1/${plural}/${id}`, undefined, { 'If-Match': String(cur.version) });
    await api.send('POST', '/api/v1/apply/confirm');
  };
  let node = (await list('cluster-nodes'))[0];
  if (!node) {
    const site = (await list('sites'))[0] || await make('sites', { name: 'enterprise-wifi-e2e' });
    node = await make('cluster-nodes', { name: 'enterprise-wifi-e2e', hostname: 'enterprise-wifi-e2e', address: '192.168.1.1', site: site.id });
  }
  const scope = 'node:' + node.id;
  // Network access with a server certificate, and a role of a zone of its
  // own: what an operator sets up before this wizard.
  const mine = [];
  const zone = await make('zones', { name: 'staff' + tag.slice(-5), default_action: 'drop' }); mine.push(['zones', zone.id]);
  const cert = await make('certificates', { name: 'radius-' + tag, source: 'internal_ca', domains: ['radius-' + tag + '.example.com'] }); mine.push(['certificates', cert.id]);
  let settings = (await list('nac-settings'))[0];
  const ownSettings = !settings;
  if (ownSettings) {
    settings = await make('nac-settings', { name: 'network-access', enabled: true, eap_tls: false, mab: true, server_certificate: cert.id });
    mine.push(['nac-settings', settings.id]);
  }
  const role = await make('nac-roles', { name: 'staff-' + tag, zone: zone.id, identity: true }); mine.push(['nac-roles', role.id]);
  const next = sheet => sheet.locator('.sheet-foot .btn-primary').click();

  try {
    await page.evaluate(() => { location.hash = '#/wifi-networks'; });
    await page.click('#cfg-main header button:has-text("Enterprise Wi-Fi…")');
    const sheet = page.locator('.wizard-sheet');
    await page.selectOption('select[aria-label="On the node"]', node.id);
    await page.fill('input[aria-label="Wi-Fi device"]', device);
    await page.fill('input[aria-label="Country"]', 'DE');
    await next(sheet);
    await expect(page.locator('select[aria-label="Security"]')).toHaveValue('wpa2-enterprise');
    await page.fill('input[aria-label="Network name (SSID)"]', ssid);
    await a11y(page, 'the Enterprise Wi-Fi wizard');
    await next(sheet);
    if (!settings.ttls) await expect(page.locator('select[aria-label="Their account and password"]')).toHaveValue('yes');
    await expect(page.locator('select[aria-label="At first"]')).toHaveValue('monitor');
    await page.selectOption('select[aria-label="Default role"]', role.id);
    await next(sheet);
    // Only this spec's role goes onto the network, on a new bridge.
    for (const sel of await page.locator('.wizard-group select').all()) {
      const label = await sel.getAttribute('aria-label');
      if (label !== `staff-${tag} (zone ${zone.name})`) await sel.selectOption('');
    }
    const group = page.locator('.wizard-group', { hasText: 'staff-' + tag });
    await expect(group.locator('select')).toHaveValue('new');
    await group.locator('input[aria-label="VLAN ID"]').fill(String(vid));
    await group.locator('input[aria-label="The firewall\'s address there"]').fill('10.231.7.1/24');
    await next(sheet);
    // The console under test has no FreeRADIUS package: network access
    // refuses to apply there, after every other stage has checked the
    // change. Where it is installed, the change is applied and checked.
    const refused = sheet.getByRole('alert').filter({ hasText: 'testudo-freeradius' });
    await expect(page.locator('.wizard-body .wizard-review').or(refused).first()).toBeVisible({ timeout: 30_000 });
    if (await refused.count()) {
      await expect(refused).toContainText('check failed in stage nac');
      test.info().annotations.push({ type: 'skipped-apply', description: 'FreeRADIUS is not installed in the console under test' });
      await sheet.getByRole('button', { name: 'Close (Esc)' }).click();
      return;
    }
    await next(sheet);
    await expect(sheet).toContainText('Enterprise Wi-Fi: applied');
    await api.send('POST', '/api/v1/apply/confirm');

    const net = (await list('wifi-networks')).find(n => n.ssid === ssid);
    const client = (await list('radius-clients')).find(c => c.id === net?.radius_client);
    const cred = (await list('credentials')).find(c => c.id === client?.secret);
    const bridge = (await list('bridges')).find(b => b.device === 'br-v' + vid && b.scope === scope);
    const iface = (await list('interfaces')).find(i => i.device === 'br-v' + vid && i.scope === scope);
    const dhcp = (await list('dhcp-scopes')).find(d => d.interface === iface?.id);
    const radio = (await list('wifi-radios')).find(r => r.device === device);
    const nacScope = (await list('nac-scopes')).find(x => x.client === client?.id);
    const roleNow = (await api.send('GET', '/api/v1/nac-roles/' + role.id)).body;
    const settingsNow = (await api.send('GET', '/api/v1/nac-settings/' + settings.id)).body;
    expect(net).toMatchObject({ security: 'wpa2-enterprise', radio: radio.id, isolate: true, bridge: bridge.id, vlans: [{ vid, bridge: bridge.id }], scope });
    expect(net.credential || '').toBe('');
    expect(client).toMatchObject({ enabled: true, addresses: ['127.0.0.1'], vendor: 'hostapd', coa: true });
    expect(cred.value_set).toBe(true);
    expect(iface).toMatchObject({ zone: zone.id, addresses: ['10.231.7.1/24'] });
    expect(dhcp).toMatchObject({ subnet: '10.231.7.0/24', router: '10.231.7.1' });
    expect(radio).toMatchObject({ enabled: true, country: 'DE', scope });
    expect(nacScope).toMatchObject({ mode: 'monitor', default_role: role.id, applies: 'switch' });
    expect(roleNow.vlans).toEqual([{ client: client.id, vid }]);
    expect(settingsNow.ttls).toBe(true);
    await next(sheet);
    await expect(sheet).toBeHidden();
  } finally {
    const wiz = o => o.labels?.wizard === 'enterprise-wi-fi';
    // The role's VLAN choice and EAP-TTLS go back to what they were.
    const r = (await api.send('GET', '/api/v1/nac-roles/' + role.id)).body;
    if (r?.vlans?.length) {
      await api.send('PUT', '/api/v1/nac-roles/' + role.id, { ...r, vlans: [] }, { 'If-Match': String(r.version) });
      await api.send('POST', '/api/v1/apply/confirm');
    }
    if (!ownSettings && !settings.ttls) {
      const cur = (await api.send('GET', '/api/v1/nac-settings/' + settings.id)).body;
      await api.send('PUT', '/api/v1/nac-settings/' + settings.id, { ...cur, ttls: false }, { 'If-Match': String(cur.version) });
      await api.send('POST', '/api/v1/apply/confirm');
    }
    for (const plural of ['nac-scopes', 'wifi-networks', 'wifi-radios', 'dhcp-scopes', 'interfaces', 'bridges', 'radius-clients', 'credentials']) {
      if (plural === 'interfaces') {
        const gone = new Set((await list('interfaces')).filter(wiz).map(i => i.id));
        for (const x of (await list('dns-resolvers')).filter(x => (x.interfaces || []).some(i => gone.has(i)))) {
          await api.send('PUT', `/api/v1/dns-resolvers/${x.id}`, { ...x, interfaces: x.interfaces.filter(i => !gone.has(i)) }, { 'If-Match': String(x.version) });
          await api.send('POST', '/api/v1/apply/confirm');
        }
      }
      for (const o of (await list(plural)).filter(wiz)) await drop(plural, o.id);
    }
    for (const [plural, id] of mine.reverse()) await drop(plural, id);
  }
});
