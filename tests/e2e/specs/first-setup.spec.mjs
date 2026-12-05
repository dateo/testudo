// pages: wizard/First setup
// The first-setup wizard of an appliance: it opens by itself where the
// setup-code sign-in leads (/?setup=1), finds the factory network's
// uplink, and makes a PPPoE uplink over VLAN 7: the VLAN, an interface on
// it, the credential with the password (never in the model), the PPPoE
// link and its ppp0 in the uplink's zone, as one change. Behind a home
// router (a FRITZ!Box) it keeps the uplink on DHCP, asks the router for an
// IPv6 prefix for the LAN and says what to set on the router. It starts by
// asking what the node is for, and ends with that purpose's best practices
// as checkboxes, made in the same change.
import { test, expect, a11y } from '../fixtures.mjs';

const next = sheet => sheet.locator('.sheet-foot .btn-primary').click();
// purpose answers the first step: what the node is for.
async function purpose(page, sheet, profile = 'home') {
  await expect(sheet).toContainText('What is this node for?');
  await page.selectOption('select[aria-label="Purpose"]', profile);
  await next(sheet);
}
// noPractices unticks every best practice, for a run about the uplink.
async function noPractices(sheet) {
  await expect(sheet).toContainText('Recommended, set up separately');
  // Every box, not the :checked ones: that list shrinks with each uncheck.
  for (const box of await sheet.locator('.wizard-practices input:not([disabled])').all()) await box.uncheck();
  await expect(sheet.locator('.wizard-practices input:checked')).toHaveCount(0);
  await next(sheet);
}

// factoryNetwork makes the factory network, as an appliance's first start
// makes it: a site, this node, zones wan and lan, and their interfaces on
// the node. Names are unique per kind: the tests of this file (one after
// the other, on one daemon) share it, the first makes it.
async function factoryNetwork(api) {
  const list = async plural => { const b = (await api.send('GET', '/api/v1/' + plural)).body; return Array.isArray(b) ? b : b.items || []; };
  const ensure = async (plural, body) => {
    const have = (await list(plural)).find(o => o.name === body.name);
    if (have) return have;
    const r = await api.send('POST', '/api/v1/' + plural, body);
    expect(r.status, `POST ${plural}: ${JSON.stringify(r.body)}`).toBeLessThan(300);
    await api.send('POST', '/api/v1/apply/confirm');
    return r.body;
  };
  const labels = { default: 'factory-network' };
  const site = await ensure('sites', { name: 'default', labels });
  const node = await ensure('cluster-nodes', { name: 'fw6d-e2e', hostname: 'fw6d-e2e', address: '192.168.1.1', site: site.id, labels });
  const wanZ = await ensure('zones', { name: 'wan', default_action: 'drop', labels });
  const lanZ = await ensure('zones', { name: 'lan', default_action: 'drop', labels });
  const scope = 'node:' + node.id;
  const wan = await ensure('interfaces', { name: 'wan', scope, device: 'port1', zone: wanZ.id, enabled: true, labels });
  const lan = await ensure('interfaces', { name: 'lan', scope, device: 'port2', zone: lanZ.id, addresses: ['192.168.1.1/24'], enabled: true, labels });
  return { scope, wan, lan, wanZ };
}

test('first setup: a PPPoE uplink over VLAN 7', async ({ page, api, consoleURL }) => {
  const { scope, wan, wanZ } = await factoryNetwork(api);

  // Where the sign-in with the setup code leads: the wizard opens.
  await page.goto(consoleURL + '/?setup=1');
  const sheet = page.locator('.wizard-sheet');
  await expect(page).toHaveURL(url => !url.search.includes('setup'));
  await purpose(page, sheet);
  await expect(sheet).toContainText('How does port1 reach the internet?');
  await page.selectOption('select[aria-label="Connection"]', 'pppoe');
  await sheet.locator('.sheet-foot .btn-primary').click();
  // Nothing typed: the user name is asked for.
  await sheet.locator('.sheet-foot .btn-primary').click();
  await expect(sheet).toContainText('The user name from the provider.');
  await page.fill('input[aria-label="User name"]', 'line@provider.example');
  await page.fill('input[aria-label="Password"]', 'pppoe-secret-e2e');
  await page.fill('input[aria-label="VLAN tag"]', '7');
  await a11y(page, 'the first-setup wizard');
  await sheet.locator('.sheet-foot .btn-primary').click();
  await expect(sheet).toContainText('The LAN is port2 with 192.168.1.1/24');
  await sheet.locator('.sheet-foot .btn-primary').click();
  await expect(sheet).toContainText('The modem stays in bridge mode');
  await sheet.locator('.sheet-foot .btn-primary').click();
  await noPractices(sheet);
  await page.waitForSelector('.wizard-body .wizard-review');
  await expect(sheet.locator('.wizard-review')).toContainText('wan-pppoe');
  await sheet.locator('.sheet-foot .btn-primary').click();
  await expect(sheet).toContainText('First setup: applied');
  await api.send('POST', '/api/v1/apply/confirm');

  const list = async plural => { const b = (await api.send('GET', '/api/v1/' + plural)).body; return Array.isArray(b) ? b : b.items || []; };
  const pppoe = (await list('pppoe')).find(p => p.name === 'wan-pppoe');
  const vlanIf = (await list('interfaces')).find(i => i.name === 'wan-vlan7');
  const ppp = (await list('interfaces')).find(i => i.name === 'wan-ppp');
  const cred = (await list('credentials')).find(c => c.name === 'wan-pppoe');
  const vlan = (await list('vlans')).find(v => v.name === 'wan-vlan7');
  const up = (await list('interfaces')).find(i => i.id === wan.id);
  expect(vlan).toMatchObject({ device: 'port1.7', parent: wan.id, vid: 7, scope });
  expect(vlanIf).toMatchObject({ device: 'port1.7', scope });
  expect(pppoe).toMatchObject({ device: 'ppp0', parent: vlanIf.id, username: 'line@provider.example', credential: cred.id, default_route: true, scope });
  expect(ppp).toMatchObject({ device: 'ppp0', zone: wanZ.id, scope });
  expect(up.dhcp || false).toBe(false);
  expect(cred.value_set).toBe(true);
  // The password is in the secret store, nowhere in the model.
  const model = JSON.stringify(await Promise.all(['pppoe', 'credentials', 'interfaces', 'vlans'].map(list)));
  expect(model).not.toContain('pppoe-secret-e2e');
});

test('first setup: behind a FRITZ!Box, with IPv6 for the LAN', async ({ page, api, consoleURL }) => {
  const { scope, wan, lan } = await factoryNetwork(api);
  await page.goto(consoleURL + '/?setup=1');
  const sheet = page.locator('.wizard-sheet');
  await purpose(page, sheet);
  await expect(sheet).toContainText('How does port1 reach the internet?');
  // Behind a home router is the first choice and the default.
  await expect(page.locator('select[aria-label="Connection"]')).toHaveValue('router');
  await sheet.locator('.sheet-foot .btn-primary').click();
  // port1 has no address in the test: the wizard says so and goes on.
  await expect(sheet).toContainText('has no address from a router yet');
  await expect(page.locator('select[aria-label="IPv6 for the LAN"]')).toHaveValue('pd');
  await a11y(page, 'the first-setup wizard behind a home router');
  await sheet.locator('.sheet-foot .btn-primary').click();
  await expect(sheet).toContainText('The LAN is port2 with 192.168.1.1/24');
  await sheet.locator('.sheet-foot .btn-primary').click();
  await expect(sheet).toContainText('Präfix (IA_PD)');
  await expect(sheet).toContainText('Not "Exposed Host"');
  await sheet.locator('.sheet-foot .btn-primary').click();
  await noPractices(sheet);
  await page.waitForSelector('.wizard-body .wizard-review');
  await expect(sheet.locator('.wizard-review')).toContainText('wan-dhcpv6');
  await expect(sheet.locator('.wizard-review')).toContainText('lan-ra');
  await sheet.locator('.sheet-foot .btn-primary').click();
  await expect(sheet).toContainText('First setup: applied');
  await api.send('POST', '/api/v1/apply/confirm');

  const list = async plural => { const b = (await api.send('GET', '/api/v1/' + plural)).body; return Array.isArray(b) ? b : b.items || []; };
  const up = (await list('interfaces')).find(i => i.id === wan.id);
  const c6 = (await list('dhcpv6-clients')).find(c => c.interface === wan.id);
  const ra = (await list('router-adverts')).find(a => a.interface === lan.id);
  expect(up.dhcp).toBe(true);
  expect(c6).toMatchObject({ name: 'wan-dhcpv6', scope, address: true, prefix_length: 62, delegate: [{ interface: lan.id, subnet_id: 0 }] });
  expect(ra).toMatchObject({ name: 'lan-ra', scope, mode: 'slaac' });
});

test('first setup: a small office, with its best practices in the same change', async ({ page, api, consoleURL }) => {
  const { scope, lan } = await factoryNetwork(api);
  await page.goto(consoleURL + '/?setup=1');
  const sheet = page.locator('.wizard-sheet');
  await purpose(page, sheet, 'office');
  // A small office behind a home router: the uplink as it is.
  await expect(page.locator('select[aria-label="Connection"]')).toHaveValue('router');
  await next(sheet);
  await page.selectOption('select[aria-label="IPv6 for the LAN"]', 'no');
  await next(sheet);
  await next(sheet);
  await next(sheet);
  // The office's practices are ticked, each with why; the IPS only reports.
  await expect(sheet).toContainText('Best practices for small office');
  await expect(sheet.getByRole('checkbox', { name: 'Time for the LAN' })).toBeChecked();
  await expect(sheet.getByRole('checkbox', { name: 'Intrusion detection (IPS)' })).toBeChecked();
  await expect(sheet).toContainText('inspects a copy of the LAN');
  await expect(sheet).toContainText('A second factor for every administrator');
  await expect(sheet).not.toContainText('Logs to your SIEM');
  await a11y(page, 'the best practices of the first-setup wizard');
  await next(sheet);
  await page.waitForSelector('.wizard-body .wizard-review');
  await expect(sheet.locator('.wizard-review')).toContainText('lan-ips');
  await next(sheet);
  await expect(sheet).toContainText('First setup: applied');
  await api.send('POST', '/api/v1/apply/confirm');

  const list = async plural => { const b = (await api.send('GET', '/api/v1/' + plural)).body; return Array.isArray(b) ? b : b.items || []; };
  const ntp = (await list('ntp-services')).find(n => (n.interfaces || []).includes(lan.id));
  const ips = (await list('ips-policies')).find(x => x.name === 'lan-ips');
  expect(ntp).toBeTruthy();
  expect(ips).toMatchObject({ mode: 'ids', zones: [lan.zone], scope });
});

test('first setup: run again with nothing to change, it ends cleanly', async ({ page, api, consoleURL }) => {
  await factoryNetwork(api);
  await page.goto(consoleURL + '/?setup=1');
  const sheet = page.locator('.wizard-sheet');
  await purpose(page, sheet);
  await next(sheet);
  await page.selectOption('select[aria-label="IPv6 for the LAN"]', 'no');
  await next(sheet);
  await next(sheet);
  await next(sheet);
  await noPractices(sheet);
  // No dead end: a clear end, no review, and Done closes the sheet.
  await expect(sheet).toContainText('First setup: nothing to change');
  await expect(sheet).toContainText('The setup is done.');
  await next(sheet);
  await expect(sheet).toBeHidden();
});

// With a Wi-Fi card (the factory network's zone wifi) first setup asks for
// a Wi-Fi network: the radio, the passphrase as a credential (never in the
// model) and the network, devices kept apart. Nothing opens Wi-Fi to the
// LAN. What it made is removed again: the other tests have no Wi-Fi step.
test('first setup: a Wi-Fi network on the card', async ({ page, api, consoleURL }) => {
  const { scope, wanZ } = await factoryNetwork(api);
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
    expect((await api.send('DELETE', `/api/v1/${plural}/${id}`, undefined, { 'If-Match': String(cur.version) })).status).toBe(204);
    await api.send('POST', '/api/v1/apply/confirm');
  };
  const labels = { default: 'factory-network' };
  const pass = 'harbour-e2e-lantern';
  const made = [];
  try {
    const wifiZ = await make('zones', { name: 'wifi', default_action: 'drop', labels });
    made.unshift(['zones', wifiZ.id]);
    const wifiIf = await make('interfaces', { name: 'wifi', scope, device: 'wifi0', zone: wifiZ.id, addresses: ['192.168.50.1/24'], enabled: true, labels });
    made.unshift(['interfaces', wifiIf.id]);
    const rule = await make('filter-rules', { name: 'wifi-to-wan', enabled: true, sequence: 210, action: 'accept', from_zones: [wifiZ.id], to_zones: [wanZ.id], protocol: 'any', labels });
    made.unshift(['filter-rules', rule.id]);

    await page.goto(consoleURL + '/?setup=1');
    const sheet = page.locator('.wizard-sheet');
    await purpose(page, sheet);
    await next(sheet);
    await page.selectOption('select[aria-label="IPv6 for the LAN"]', 'no');
    await next(sheet);
    await next(sheet);
    await next(sheet);
    // The Wi-Fi step, preselected for a home.
    await expect(sheet).toContainText('A Wi-Fi network on wifi0, in the zone wifi with 192.168.50.1/24.');
    await expect(page.locator('select[aria-label="Wi-Fi"]')).toHaveValue('yes');
    await expect(page.locator('select[aria-label="Devices on this network"]')).toHaveValue('yes');
    await page.fill('input[aria-label="Network name (SSID)"]', 'Home e2e');
    await page.fill('input[aria-label="Passphrase"]', 'short');
    await next(sheet);
    await expect(sheet).toContainText('A passphrase of 12 to 63 characters');
    await page.fill('input[aria-label="Passphrase"]', pass);
    await page.fill('input[aria-label="Country"]', 'DE');
    await a11y(page, 'the first-setup Wi-Fi step');
    await next(sheet);
    await noPractices(sheet);
    await page.waitForSelector('.wizard-body .wizard-review');
    await expect(sheet.locator('.wizard-review')).toContainText('home-e2e');
    await next(sheet);
    await expect(sheet).toContainText('First setup: applied');
    await api.send('POST', '/api/v1/apply/confirm');

    const radio = (await list('wifi-radios')).find(r => r.device === 'wifi0' && r.scope === scope);
    const net = (await list('wifi-networks')).find(n => n.name === 'home-e2e');
    const cred = (await list('credentials')).find(c => c.name === 'wifi-home-e2e');
    if (net) made.unshift(['wifi-networks', net.id]);
    if (cred) made.splice(1, 0, ['credentials', cred.id]);
    if (radio) made.splice(1, 0, ['wifi-radios', radio.id]);
    expect(radio).toMatchObject({ enabled: true, band: '2.4ghz', channel: 6, country: 'DE', scope });
    expect(net).toMatchObject({ ssid: 'Home e2e', security: 'wpa2-wpa3', radio: radio.id, credential: cred.id, isolate: true, scope });
    expect(cred.value_set).toBe(true);
    // No rule lets Wi-Fi into the LAN.
    const lanZ = (await list('zones')).find(z => z.name === 'lan');
    expect((await list('filter-rules')).filter(r => (r.from_zones || []).includes(wifiZ.id) && (r.to_zones || []).includes(lanZ.id))).toHaveLength(0);
    const model = JSON.stringify(await Promise.all(['wifi-networks', 'wifi-radios', 'credentials'].map(list)));
    expect(model).not.toContain(pass);
  } finally {
    for (const [plural, id] of made) await drop(plural, id);
  }
});
