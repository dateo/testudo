// pages: wizard/First setup
// The first-setup wizard of an appliance: it opens by itself where the
// setup-code sign-in leads (/?setup=1), finds the factory network's
// uplink, and makes a PPPoE uplink over VLAN 7: the VLAN, an interface on
// it, the credential with the password (never in the model), the PPPoE
// link and its ppp0 in the uplink's zone, as one change. Behind a home
// router (a FRITZ!Box) it keeps the uplink on DHCP, asks the router for an
// IPv6 prefix for the LAN and says what to set on the router.
import { test, expect, a11y } from '../fixtures.mjs';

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
  await expect(sheet).toContainText('How does port1 reach the internet?');
  await expect(page).toHaveURL(url => !url.search.includes('setup'));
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
