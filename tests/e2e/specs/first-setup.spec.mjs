// pages: wizard/First setup
// The first-setup wizard of an appliance: it opens by itself where the
// setup-code sign-in leads (/?setup=1), finds the factory network's
// uplink, and makes a PPPoE uplink over VLAN 7: the VLAN, an interface on
// it, the credential with the password (never in the model), the PPPoE
// link and its ppp0 in the uplink's zone, as one change.
import { test, expect, a11y } from '../fixtures.mjs';

test('first setup: a PPPoE uplink over VLAN 7', async ({ page, api, consoleURL }) => {
  const send = async (method, path, body) => {
    const r = await api.send(method, path, body);
    expect(r.status, `${method} ${path}: ${JSON.stringify(r.body)}`).toBeLessThan(300);
    await api.send('POST', '/api/v1/apply/confirm');
    return r.body;
  };
  // The factory network, as an appliance's first start makes it: a site,
  // this node, zones wan and lan, and their interfaces on the node.
  const labels = { default: 'factory-network' };
  const site = await send('POST', '/api/v1/sites', { name: 'default', labels });
  const node = await send('POST', '/api/v1/cluster-nodes', { name: 'fw6d-e2e', hostname: 'fw6d-e2e', address: '192.168.1.1', site: site.id, labels });
  const wanZ = await send('POST', '/api/v1/zones', { name: 'wan', default_action: 'drop', labels });
  const lanZ = await send('POST', '/api/v1/zones', { name: 'lan', default_action: 'drop', labels });
  const scope = 'node:' + node.id;
  const wan = await send('POST', '/api/v1/interfaces', { name: 'wan', scope, device: 'port1', zone: wanZ.id, enabled: true, labels });
  await send('POST', '/api/v1/interfaces', { name: 'lan', scope, device: 'port2', zone: lanZ.id, addresses: ['192.168.1.1/24'], enabled: true, labels });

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
