// The screenshots of the user guides (docs/user/images/), taken from a
// console that seed.mjs filled with made-up data. 1440 × 900, light theme.
//
//   TESTUDO_URL=http://127.0.0.1:18778 TESTUDO_PASSWORD=<password> \
//     node scripts/docs-demo/shots.mjs [name ...]
//
// With names, only those pictures are taken again.
import { mkdirSync } from 'node:fs';
import { resolve } from 'node:path';
import { open } from './console.mjs';

const out = process.env.TESTUDO_SHOTS || resolve(import.meta.dirname, '../../docs/user/images');
mkdirSync(out, { recursive: true });
const { browser, page, api } = await open();
const only = new Set(process.argv.slice(2));

// go opens a page from the menu, then one of its tabs.
const go = async (label, tab) => {
  await page.locator('nav').getByRole('link', { name: label, exact: true }).first().click();
  await page.waitForTimeout(1200);
  if (tab) {
    await page.locator('.pane.active, main').first().getByRole('tab', { name: tab, exact: true }).first().click();
    await page.waitForTimeout(1200);
  }
};
// The pointer out of the way; the menu's Recent list changes with every
// page opened, so it is hidden, like the note about the default data
// sources a first start shows.
const tidy = async () => {
  await page.mouse.move(1430, 890);
  await page.addStyleTag({ content: '.nav-short, .nav-short-label { display: none !important; }' });
};

// Flows as the engine would report them: the demo has no traffic of its own.
const flows = [
  ['tcp', '10.20.20.101:51544', '10.20.10.30:443', 'lan', 'erp.corp.example', 18_400_000, 'alice-laptop', 'erp01'],
  ['tcp', '10.20.20.105:51602', '10.20.10.30:443', 'lan', 'erp.corp.example', 9_700_000, 'erik-laptop', 'erp01'],
  ['tcp', '10.20.20.107:50211', '10.20.10.20:445', 'lan', 'files.corp.example', 220_000_000, 'gina-laptop', 'files01'],
  ['tcp', '10.20.20.109:50980', '10.20.10.40:993', 'lan', 'mail.corp.example', 3_100_000, 'ines-laptop', 'mail01'],
  ['udp', '10.20.20.102:53012', '10.20.10.11:53', 'lan', 'dc01.corp.example', 4_100, 'bob-laptop', 'dc01'],
  ['tcp', '10.20.99.11:40122', '10.20.10.70:3389', 'vpn', 'jump01.corp.example', 6_200_000, 'alice-laptop', 'jump01'],
  ['tcp', '10.20.99.13:40311', '10.20.10.50:22', 'vpn', 'backup01.corp.example', 1_250_000, 'dev-laptop', 'backup01'],
  ['tcp', '10.20.10.30:44100', '10.20.10.31:5432', 'servers', null, 410_000_000, 'erp01', 'erpdb01'],
  ['tcp', '10.20.10.20:45120', '10.20.10.50:873', 'servers', 'backup01.corp.example', 912_000_000, 'files01', 'backup01'],
  ['tcp', '198.51.100.25:52811', '192.0.2.10:443', 'wan', 'portal.corp.example', 54_000_000, null, 'web01'],
  ['tcp', '198.51.100.77:61002', '192.0.2.20:443', 'wan', 'tracking.corp.example', 12_800_000, null, 'tracking01'],
  ['tcp', '192.0.2.10:40500', '10.20.10.30:8443', 'dmz', 'erp.corp.example', 7_600_000, 'web01', 'erp01'],
  ['udp', '10.20.40.103:5060', '10.20.40.10:5060', 'voice', null, 880_000, 'phone-203', 'pbx01'],
  ['tcp', '10.20.35.21:554', '10.20.35.10:554', 'cameras', null, 1_400_000_000, 'cam-entrance', 'nvr01'],
  ['tcp', '10.20.30.40:50211', '203.0.113.80:443', 'iot', 'firmware.printer.example', 220_000, 'printer-2f', null],
  ['tcp', '10.20.50.37:41800', '203.0.113.90:443', 'guest', 'cdn.video.example', 48_000_000, 'visitor-phone', null],
].map(([proto, a, b, zone, qname, bytes, an, bn]) => ({
  proto, iface: { vpn: 'wg0', wan: 'enp1s0', dmz: 'enp2s0' }[zone] || 'enp3s0', a, b,
  a_label: { scope: /^(10\.|192\.0\.2\.)/.test(a) ? 'private' : 'public' }, b_label: { scope: /^(10\.|192\.0\.2\.)/.test(b) ? 'private' : 'public' },
  packets: Math.max(1, Math.round(bytes / 900)), bytes, attrs: { zone, ...(qname ? { qname } : {}),
    ends: { a: an ? { name: an, quality: 'exact' } : { quality: 'unknown' }, b: bn ? { name: bn, quality: 'exact' } : { quality: 'unknown' } } },
}));

const pushFlows = async () => { await api('POST', '/api/test/live-push', { flows }); await page.waitForTimeout(800); };
const shots = [
  ['overview', 'Overview'],
  ['firewall-rules', 'Firewall rules', 'Rules'],
  ['nat', 'NAT & port forwarding'],
  ['host-groups', 'Hosts & groups', 'Host groups'],
  ['zero-trust-grants', 'Zero-trust access', 'Grants'],
  ['zero-trust-resources', 'Zero-trust access', 'Resources'],
  ['zero-trust-policies', 'Zero-trust access', 'Access policies'],
  ['zero-trust-overview', 'Zero-trust access', 'Overview'],
  ['network-access', 'Network access', 'Overview'],
  ['network-access-policies', 'Network access', 'Policies'],
  ['network-access-roles', 'Network access', 'Roles'],
  ['users', 'Users & authentication'],
  ['hosts', 'Hosts & groups', 'Hosts'],
  ['traffic', 'Traffic', 'Flows', pushFlows],
  ['interfaces', 'Interfaces', 'Interfaces'],
  ['dhcp', 'DHCP', 'Scopes'],
  ['devices', 'Devices', 'Devices'],
  ['user-groups', 'Users & authentication', 'User groups'],
  ['roles', 'Users & authentication', 'Roles'],
  ['vpn-peers', 'VPN', 'Peers'],
  ['changes', 'Changes', 'Change history'],
];

for (const [name, label, tab, prep] of shots) {
  if (only.size && !only.has(name)) continue;
  await go(label, tab);
  if (prep) await prep();
  await tidy();
  await page.screenshot({ path: `${out}/${name}.png` });
  console.log(name);
}
await browser.close();
