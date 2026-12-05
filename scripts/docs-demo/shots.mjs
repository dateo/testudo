// The screenshots of the user guides (docs/user/images/), taken from a
// console that seed.mjs filled with made-up data. 1440 × 900, light theme.
//
//   TESTUDO_URL=http://127.0.0.1:18778 TESTUDO_PASSWORD=<password> \
//     node scripts/docs-demo/shots.mjs [name ...]
//
// With names, only those pictures are taken again.
import { mkdirSync } from 'node:fs';
import { resolve } from 'node:path';
import { open, base } from './console.mjs';

const out = process.env.TESTUDO_SHOTS || resolve(import.meta.dirname, '../../docs/user/images');
mkdirSync(out, { recursive: true });
const { browser, page, api } = await open();
const only = new Set(process.argv.slice(2));

// go opens a page from the menu (by its link, as the label may carry a
// counter), then one of its tabs.
const L = p => '#/live/' + p;
const go = async (href, tab) => {
  // Every picture starts from a freshly loaded console: a page opened a
  // second time keeps the view of its last tab.
  await page.goto(base + '/');
  await page.waitForSelector('.nav-group-label', { state: 'attached' });
  // Click the menu entry until the menu marks that page as the current one:
  // a page still rendering from the last route can take the click away.
  let here = false;
  for (let i = 0; i < 8 && !here; i++) {
    await page.evaluate(h => {
      // The menu entry by its page: the console rewrites the link to the
      // entry's first view (#/live/firewall-overview).
      const a = [...document.querySelectorAll('a.nav-item')].find(x => x.dataset.tab === h.split('/').pop() || x.getAttribute('href') === h);
      if (a) a.click(); else location.hash = h;
    }, href);
    await page.waitForTimeout(1300);
    here = await page.evaluate(h => { const a = document.querySelector('a.nav-item[aria-current=page]'); return !!a && (a.dataset.tab === h.split('/').pop() || a.getAttribute('href') === h); }, href);
  }
  if (!here) throw new Error(`page ${href} did not open`);
  if (tab) {
    let ok = false;
    for (let i = 0; i < 20 && !ok; i++) {
      if (i) await page.waitForTimeout(400);
      ok = await page.evaluate(t => {
      const b = [...document.querySelectorAll('[role=tab]')].filter(x => x.offsetParent)
        .find(x => x.textContent.trim().replace(/\s*\d+$/, '') === t);
      if (b) b.click();
      return !!b;
      }, tab);
    }
    if (!ok) throw new Error(`no tab ${tab}`);
    await page.waitForTimeout(1300);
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

// The engine's next tick replaces pushed flows, so push them again just
// before the picture.
const pushFlows = async () => {
  for (let i = 0; i < 3; i++) { await api('POST', '/api/test/live-push', { flows }); await page.waitForTimeout(300); }
};
const settle = ms => async () => page.waitForTimeout(ms);
const shots = [
  // Getting started
  ['overview', L('dashboard')],
  ['compare-sites', L('sites')],
  ['changes', L('changes'), 'Change history'],
  ['change-sets', L('changes'), 'Change sets'],
  ['audit-log', L('changes'), 'Audit log'],
  // Policy
  ['firewall-overview', L('firewall'), 'Overview'],
  ['firewall-rules', L('firewall'), 'Rules'],
  ['firewall-zones', L('firewall'), 'Zones'],
  ['nat', L('nat'), 'Overview'],
  ['threat-prevention', L('ips'), 'Overview'],
  ['ips-policy', L('ips'), 'IPS policy'],
  ['early-drop', L('ips'), 'Early drop'],
  ['network-access', L('nac-overview'), 'Overview'],
  ['network-access-policies', L('nac-overview'), 'Policies'],
  ['network-access-roles', L('nac-overview'), 'Roles'],
  ['network-access-endpoints', L('nac-overview'), 'Endpoints'],
  ['network-access-clients', L('nac-overview'), 'RADIUS clients'],
  ['network-access-settings', L('nac-overview'), 'Settings'],
  ['wifi-enterprise-wizard', L('ifaces'), 'Wi-Fi networks', enterpriseWizard],
  ['zero-trust-overview', L('access'), 'Overview'],
  ['zero-trust-grants', L('access'), 'Grants'],
  ['zero-trust-resources', L('access'), 'Resources'],
  ['zero-trust-policies', L('access'), 'Access policies'],
  ['guest-access', L('guests'), 'Overview'],
  ['captive-portals', L('guests'), 'Captive portals'],
  ['vouchers', L('guests'), 'Vouchers'],
  // Objects
  ['hosts', L('objects'), 'Hosts'],
  ['host-groups', L('objects'), 'Host groups'],
  ['services', L('svccat'), 'Services'],
  ['dynamic-lists', L('intel'), 'Lists'],
  ['intel-sources', L('intel'), 'Intelligence sources'],
  // Logs & monitoring
  ['logs-overview', L('logs'), 'Overview'],
  ['alerts', L('logs'), 'Alerts'],
  ['anomalies', L('logs'), 'Anomalies'],
  ['traffic', L('flows'), 'Flows', pushFlows],
  ['sessions', L('sessions'), 'Sessions'],
  ['replay', L('history')],
  // Network
  ['interfaces', L('ifaces'), 'Interfaces'],
  ['routing-static', L('routes'), 'Static routes'],
  ['routing-gateways', L('routes'), 'Gateways'],
  ['routing-bgp', L('routes'), 'BGP'],
  ['routing-table', L('routes'), 'Routing table'],
  ['dhcp', L('dhcp'), 'Scopes'],
  ['dns-records', L('dns'), 'Records'],
  ['dns-resolver', L('dns'), 'Resolver'],
  ['ntp', L('ntp'), 'Service'],
  ['vpn-tunnels', L('wireguard'), 'Tunnels'],
  ['vpn-peers', L('wireguard'), 'Peers'],
  ['load-balancing', L('lb'), 'Load balancer services'],
  ['load-balancing-pools', L('lb'), 'Pools'],
  // Inventory
  ['devices', L('devices'), 'Devices'],
  ['network-devices', L('netdev-overview'), 'Adopted'],
  ['snmp-profiles', L('netdev-overview'), 'SNMP profiles'],
  // System
  ['users', L('identity'), 'Overview'],
  ['user-list', L('identity'), 'Users'],
  ['user-groups', L('identity'), 'User groups'],
  ['roles', L('identity'), 'Roles'],
  ['sign-in-settings', L('identity'), 'Sign-in settings'],
  ['health', L('health'), 'Overview'],
  ['health-subsystems', L('health'), 'Subsystems'],
  ['diagnostics', L('diagnostics'), 'Diagnose connectivity'],
  ['diagnostics-probes', L('diagnostics'), 'Probes'],
  ['diagnostics-captures', L('diagnostics'), 'Captures'],
  ['cluster', L('cluster'), 'Cluster status'],
  ['certificates', L('certs'), 'Certificates'],
  ['credentials', L('certs'), 'Credentials'],
  ['settings', L('settings'), 'Node settings'],
  ['log-export', L('settings'), 'Log export'],
  ['integrations', L('settings'), 'Integrations'],
];

// enterpriseWizard opens the Enterprise Wi-Fi wizard and goes to its
// VLAN step: each role onto a bridge of its zone.
async function enterpriseWizard() {
  await page.click('#cfg-main header button:has-text("Enterprise Wi-Fi")');
  const next = () => page.locator('.wizard-sheet .sheet-foot .btn-primary').click();
  await page.selectOption('select[aria-label="On the node"]', { label: 'fw-wh-01' }).catch(() => {});
  await page.fill('input[aria-label="Wi-Fi device"]', 'wlp7s0');
  await page.fill('input[aria-label="Country"]', 'DE');
  await next();
  await page.fill('input[aria-label="Network name (SSID)"]', 'Brightwater');
  await next();
  const role = page.locator('select[aria-label="Default role"]');
  const staff = await role.locator('option', { hasText: 'staff' }).first().getAttribute('value');
  if (staff) await role.selectOption(staff);
  await next();
  await page.waitForSelector('.wizard-group');
  await page.mouse.move(1430, 890);
}

for (const [name, href, tab, prep] of shots) {
  if (only.size && !only.has(name)) continue;
  try { await go(href, tab); } catch (e) { console.error(name, 'not taken:', e.message.split('\n')[0]); continue; }
  await tidy();
  if (prep) await prep();
  await page.screenshot({ path: `${out}/${name}.png` });
  console.log(name);
}
// The captive portal's pages as a phone shows them, from the console's
// preview with made-up data (--test-hooks): the portal answers only on a
// guest network.
for (const [name, preview] of [['portal-sign-in', 'sign-in'], ['portal-set-up', 'set-up'], ['portal-android', 'android']]) {
  if (only.size && !only.has(name)) continue;
  await page.setViewportSize({ width: 390, height: 844 });
  await page.goto(`${base}/api/test/portal-preview?page=${preview}`);
  await page.waitForLoadState('networkidle');
  await page.screenshot({ path: `${out}/${name}.png`, fullPage: true });
  await page.setViewportSize({ width: 1440, height: 900 });
  console.log(name);
}
await browser.close();
