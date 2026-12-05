// Made-up demo data for the screenshots of the user guides (docs/user/):
// Brightwater Logistics, an invented company with a head office, a branch,
// a warehouse and a small server room. See docs/development/docs-demo.md.
//
//   TESTUDO_URL=http://127.0.0.1:18778 TESTUDO_PASSWORD=<printed at first start> \
//     node scripts/docs-demo/seed.mjs
//
// Every name, address and person here is invented. Addresses are private
// ranges and the documentation ranges (192.0.2.0/24, 198.51.100.0/24,
// 203.0.113.0/24); domains end in .example. Keys are placeholders. Running
// it again finds what it made.
import { open, base } from './console.mjs';

const { browser, page, api } = await open();
const ids = {};
// Every change applies at once and waits for its confirmation (commit-confirm).
const confirm = () => api('POST', '/api/v1/apply/confirm');

// mk makes an object of a kind (its API plural) or takes the one of that name.
async function mk(plural, body) {
  const key = plural + '/' + body.name;
  if (ids[key]) return ids[key];
  const list = await api('GET', `/api/v1/${plural}`);
  const found = Array.isArray(list.body) && list.body.find(o => o.name === body.name);
  if (found) return (ids[key] = found.id);
  const r = await api('POST', `/api/v1/${plural}`, body);
  if (r.status !== 201) { console.error(`${plural} ${body.name}: ${r.status} ${JSON.stringify(r.body)}`); return null; }
  await confirm();
  return (ids[key] = r.body.id);
}
const id = (plural, name) => ids[plural + '/' + name];

// ---- Sites and zones ----
const site = {};
for (const [name, location, net] of [
  ['hq', 'Head office, Harbour Street 12', '10.20.0.0/16'],
  ['branch-north', 'Sales office north', '10.30.0.0/16'],
  ['warehouse-south', 'Warehouse and dispatch', '10.40.0.0/16'],
]) site[name] = await mk('sites', { name, location, networks: [net] });

const zone = {};
for (const [name, description] of [
  ['wan', 'The internet lines'],
  ['dmz', 'Servers the internet reaches'],
  ['lan', 'Office workstations'],
  ['servers', 'The server room'],
  ['mgmt', 'Switches, access points and out-of-band management'],
  ['voice', 'Desk phones'],
  ['iot', 'Printers, screens and building systems'],
  ['cameras', 'Security cameras'],
  ['guest', 'Visitors, internet only'],
  ['vpn', 'Remote staff over WireGuard'],
]) zone[name] = await mk('zones', { name, default_action: 'drop', description });

// ---- Interfaces of the head office's firewall ----
const iface = {};
for (const [name, device, z, addr] of [
  ['uplink', 'enp1s0', 'wan', '203.0.113.2/29'],
  ['dmz', 'enp2s0', 'dmz', '192.0.2.1/26'],
  ['office', 'enp3s0.20', 'lan', '10.20.20.1/23'],
  ['rack', 'enp3s0.10', 'servers', '10.20.10.1/24'],
  ['management', 'enp3s0.5', 'mgmt', '10.20.5.1/24'],
  ['phones', 'enp3s0.40', 'voice', '10.20.40.1/24'],
  ['things', 'enp3s0.30', 'iot', '10.20.30.1/24'],
  ['cams', 'enp3s0.35', 'cameras', '10.20.35.1/24'],
  ['visitors', 'enp3s0.50', 'guest', '10.20.50.1/24'],
]) iface[name] = await mk('interfaces', { name, device, zone: zone[z], enabled: true, addresses: [addr] });

// ---- Hosts and host groups ----
const hosts = [
  ['dc01', '10.20.10.11', 'Directory and DNS, first'],
  ['dc02', '10.20.10.12', 'Directory and DNS, second'],
  ['files01', '10.20.10.20', 'File shares'],
  ['erp01', '10.20.10.30', 'ERP application server'],
  ['erpdb01', '10.20.10.31', 'ERP database (PostgreSQL)'],
  ['mail01', '10.20.10.40', 'Mail relay'],
  ['backup01', '10.20.10.50', 'Backup server'],
  ['monitor01', '10.20.10.60', 'Monitoring'],
  ['jump01', '10.20.10.70', 'Windows jump host for administrators'],
  ['hv01', '10.20.10.81', 'Hypervisor, first'],
  ['hv02', '10.20.10.82', 'Hypervisor, second'],
  ['web01', '192.0.2.10', 'Customer portal, first'],
  ['web02', '192.0.2.11', 'Customer portal, second'],
  ['tracking01', '192.0.2.20', 'Shipment tracking API'],
  ['printer-2f', '10.20.30.40', 'Second floor printer'],
  ['printer-dispatch', '10.20.30.41', 'Label printer in dispatch'],
  ['pbx01', '10.20.40.10', 'Phone system'],
  ['nvr01', '10.20.35.10', 'Camera recorder'],
];
for (const [name, ip, description] of hosts) await mk('hosts', { name, addresses: [ip], description });
const H = n => id('hosts', n);
await mk('host-groups', { name: 'domain-controllers', members: [H('dc01'), H('dc02')], description: 'Directory, DNS and time for the Windows clients' });
await mk('host-groups', { name: 'web-farm', members: [H('web01'), H('web02')], description: 'The customer portal' });
await mk('host-groups', { name: 'hypervisors', members: [H('hv01'), H('hv02')], description: 'Virtualisation hosts' });
await mk('aliases', { name: 'update-servers', type: 'fqdn', entries: ['updates.vendor.example', 'packages.vendor.example'] });
await mk('aliases', { name: 'blocked-countries', type: 'geoip', entries: ['KP'] });

// ---- Firewall rules ----
let seq = 100;
const rule = (name, action, protocol, from, to, opts = {}) =>
  mk('filter-rules', { name, enabled: true, sequence: seq += 10, action, protocol, from_zones: [zone[from]], to_zones: [zone[to]], ...opts });
const svc = (...ports) => ({ services: ports.map(literal => ({ literal })) });
const to = (...names) => ({ to_addresses: names.map(n => ({ ref: H(n) ?? id('host-groups', n) })) });
await rule('lan-to-internet', 'accept', 'any', 'lan', 'wan', { description: 'Workstations reach the internet' });
await rule('lan-to-directory', 'accept', 'any', 'lan', 'servers', { ...to('domain-controllers'), description: 'Sign-in, DNS and policies' });
await rule('lan-to-erp', 'accept', 'tcp', 'lan', 'servers', { ...to('erp01'), ...svc('443'), description: 'The ERP for everyone in the office' });
await rule('lan-to-files', 'accept', 'tcp', 'lan', 'servers', { ...to('files01'), ...svc('445'), description: 'File shares' });
await rule('lan-to-mail', 'accept', 'tcp', 'lan', 'servers', { ...to('mail01'), ...svc('587', '993'), description: 'Mail for the office' });
await rule('erp-to-database', 'accept', 'tcp', 'servers', 'servers', { ...to('erpdb01'), ...svc('5432'), description: 'Only the ERP reaches its database' });
await rule('servers-to-backup', 'accept', 'tcp', 'servers', 'servers', { ...to('backup01'), ...svc('873', '9102'), description: 'Nightly backups' });
await rule('servers-to-updates', 'accept', 'tcp', 'servers', 'wan', { ...svc('443'), description: 'Updates from the vendors' });
await rule('internet-to-portal', 'accept', 'tcp', 'wan', 'dmz', { ...to('web-farm'), ...svc('443'), log: true, description: 'The customer portal' });
await rule('internet-to-tracking', 'accept', 'tcp', 'wan', 'dmz', { ...to('tracking01'), ...svc('443'), description: 'Shipment tracking for partners' });
await rule('dmz-to-erp', 'accept', 'tcp', 'dmz', 'servers', { ...to('erp01'), ...svc('8443'), description: 'The portal reads orders from the ERP' });
await rule('phones-to-pbx', 'accept', 'udp', 'voice', 'servers', { ...to('pbx01'), ...svc('5060', '10000-20000'), description: 'Calls' });
await rule('cameras-to-recorder', 'accept', 'tcp', 'cameras', 'servers', { ...to('nvr01'), ...svc('554'), description: 'Video streams' });
await rule('iot-isolated', 'drop', 'any', 'iot', 'lan', { log: true, description: 'Things never reach workstations' });
await rule('guest-to-internet', 'accept', 'any', 'guest', 'wan', { description: 'Visitors: internet only' });
await rule('vpn-to-intranet', 'accept', 'tcp', 'vpn', 'servers', { ...to('erp01', 'files01', 'mail01'), ...svc('443', '445', '993'), description: 'Remote staff' });
await rule('drop-blocked-countries', 'drop', 'any', 'wan', 'dmz', { from_locations: { mode: 'include', countries: ['KP'] }, log: true, description: 'No traffic from these countries' });

// ---- NAT ----
await mk('nat-rules', { name: 'office-masquerade', enabled: true, type: 'masquerade', protocol: 'any', zone: zone.wan, source_nets: ['10.20.0.0/16'], sequence: 10 });
await mk('nat-rules', { name: 'portal-https', enabled: true, type: 'dnat', protocol: 'tcp', zone: zone.wan, destination: '203.0.113.3', port: '443', translate_host: H('web01'), sequence: 20 });
await mk('nat-rules', { name: 'tracking-https', enabled: true, type: 'dnat', protocol: 'tcp', zone: zone.wan, destination: '203.0.113.4', port: '443', translate_host: H('tracking01'), sequence: 30 });

// ---- DHCP and DNS ----
for (const [name, ifn, subnet, pool, router] of [
  ['office', 'office', '10.20.20.0/23', '10.20.20.100-10.20.21.200', '10.20.20.1'],
  ['phones', 'phones', '10.20.40.0/24', '10.20.40.100-10.20.40.250', '10.20.40.1'],
  ['things', 'things', '10.20.30.0/24', '10.20.30.100-10.20.30.200', '10.20.30.1'],
  ['visitors', 'visitors', '10.20.50.0/24', '10.20.50.20-10.20.50.250', '10.20.50.1'],
]) await mk('dhcp-scopes', { name, scope: 'site:' + site.hq, interface: iface[ifn], subnet, pools: [pool], router, dns_servers: ['10.20.10.11', '10.20.10.12'], domain: 'corp.example', enabled: true });
for (const [name, host] of [['erp', 'erp01'], ['files', 'files01'], ['mail', 'mail01'], ['portal', 'web01'], ['tracking', 'tracking01'], ['monitor', 'monitor01']])
  await mk('dns-records', { name: 'rec-' + name, host: `${name}.corp.example`, type: 'A', target_host: H(host) });

// ---- Identity: roles, groups, users ----
const role = {};
role.operator = await mk('roles', { name: 'it-operator', permissions: ['access:read', 'access:write', 'logs:read', 'inventory:read'], description: 'Day-to-day operations' });
// The built-in auditor role: reads everything, changes nothing.
role.auditor = (await api('GET', '/api/v1/roles')).body.find(r => r.name === 'auditor')?.id;
for (const [name, description, roles] of [
  ['it-ops', 'Runs the servers and the network', [role.operator]],
  ['approvers', 'Approve requests for privileged access', [role.operator]],
  ['security', 'Reviews access and logs', [role.auditor]],
  ['finance', 'Accounting and payroll', []],
  ['sales', 'Sales and customer service', []],
  ['warehouse', 'Dispatch and stock', []],
  ['staff', 'Everyone employed', []],
]) await mk('groups', { name, description, roles });
const people = [
  ['alice.berg', 'Alice Berg', ['it-ops', 'staff']],
  ['bob.hansen', 'Bob Hansen', ['approvers', 'it-ops', 'staff']],
  ['carla.mendes', 'Carla Mendes', ['security', 'staff']],
  ['dev.patel', 'Dev Patel', ['it-ops', 'staff']],
  ['erik.lund', 'Erik Lund', ['finance', 'staff']],
  ['fatima.okafor', 'Fatima Okafor', ['finance', 'approvers', 'staff']],
  ['gina.rossi', 'Gina Rossi', ['sales', 'staff']],
  ['hugo.weiss', 'Hugo Weiss', ['sales', 'staff']],
  ['ines.costa', 'Ines Costa', ['warehouse', 'staff']],
  ['jonas.vogel', 'Jonas Vogel', ['warehouse', 'staff']],
  ['kim.nguyen', 'Kim Nguyen', ['sales', 'staff']],
  ['lena.fischer', 'Lena Fischer', ['staff']],
];
for (const [username, full, groups] of people)
  await mk('users', { name: username, username, source: 'local', description: full, email: `${username}@corp.example`, groups: groups.map(g => id('groups', g)) });
const U = n => id('users', n);

// ---- Remote access: a WireGuard tunnel and the staff's devices as peers ----
const key = (c, i) => c.repeat(42) + String.fromCharCode(65 + i) + '=';
const tun = await mk('wg-tunnels', { name: 'remote-staff', scope: 'site:' + site.hq, enabled: true, device: 'wg0', mode: 'road_warrior', listen_port: 51820,
  addresses: ['10.20.99.1/24'], public_key: key('A', 0), zone: zone.vpn });
const peers = [['alice-laptop', 'alice.berg'], ['bob-laptop', 'bob.hansen'], ['dev-laptop', 'dev.patel'], ['carla-laptop', 'carla.mendes'],
  ['gina-phone', 'gina.rossi'], ['hugo-laptop', 'hugo.weiss'], ['kim-laptop', 'kim.nguyen'], ['erik-laptop', 'erik.lund']];
for (const [i, [name, owner]] of peers.entries())
  await mk('wg-peers', { name, enabled: true, tunnel: tun, public_key: key('B', i), allowed_ips: [`10.20.99.${11 + i}/32`], user: U(owner) });

// ---- Privileged access: resources and policies ----
for (const [name, type, target, ports, names] of [
  ['erpdb01-ssh', 'ssh', '10.20.10.31', '22', ['erpdb01.corp.example']],
  ['files01-ssh', 'ssh', '10.20.10.20', '22', ['files01.corp.example']],
  ['backup01-ssh', 'ssh', '10.20.10.50', '22', ['backup01.corp.example']],
  ['jump01-rdp', 'rdp', '10.20.10.70', '3389', ['jump01.corp.example']],
  ['hypervisors-net', 'network', '10.20.10.80/29', '', []],
  ['switch-mgmt', 'network', '10.20.5.0/24', '', []],
]) await mk('access-resources', { name, type, target, protocol: type === 'network' ? 'any' : 'tcp', ports, names });
const R = n => id('access-resources', n), G = n => id('groups', n);
for (const [name, res, groups, max] of [
  ['ops-erpdb01', 'erpdb01-ssh', ['it-ops'], '4h'],
  ['ops-files01', 'files01-ssh', ['it-ops'], '2h'],
  ['ops-backup01', 'backup01-ssh', ['it-ops'], '2h'],
  ['ops-jump01', 'jump01-rdp', ['it-ops', 'security'], '8h'],
  ['ops-hypervisors', 'hypervisors-net', ['it-ops'], '4h'],
  ['ops-switches', 'switch-mgmt', ['it-ops'], '1h'],
]) await mk('access-policies', { name, resource: R(res), groups: groups.map(G), max_duration: max, requires_approval: true });

// Requests: staff ask, an approver says yes or no. Nobody approves their own.
const demoPass = 'Demo-Password-2026!';
const users = (await api('GET', '/api/v1/users')).body;
const adminRole = (await api('GET', '/api/v1/roles')).body.find(r => r.name === 'admin');
for (const u of users.filter(u => ['alice.berg', 'bob.hansen', 'dev.patel', 'carla.mendes'].includes(u.username))) {
  if (u.username === 'bob.hansen' && adminRole && !(u.roles || []).some(r => (r.id ?? r) === adminRole.id)) {
    await page.request.fetch(base + `/api/v1/users/${u.id}`, { method: 'PUT', data: { ...u, roles: [...(u.roles || []), adminRole.id] }, headers: { 'If-Match': String(u.version) } });
    await confirm();
  }
  await api('POST', `/api/v1/users/${u.id}/password`, { password: demoPass });
}
async function as(username) {
  const ctx = await browser.newContext();
  const p = await ctx.newPage();
  await p.goto(base + '/');
  await p.fill('input[name="username"]', username);
  await p.fill('input[type="password"]', demoPass);
  await p.keyboard.press('Enter');
  await p.waitForSelector('.nav-group-label', { state: 'attached' });
  return { ctx, call: async (path, data) => { const r = await p.request.fetch(base + path, { method: data ? 'POST' : 'GET', data }); return { status: r.status(), body: await r.json().catch(() => null) }; } };
}
const grantsNow = (await api('GET', '/api/pam')).body?.overview?.grants || [];
if (grantsNow.length === 0) {
  const asked = [];
  for (const [who, res, ttl, why, ticket] of [
    ['alice.berg', 'jump01-rdp', 3600, 'Patch the jump host after the monthly updates', 'OPS-1042'],
    ['dev.patel', 'backup01-ssh', 5400, 'Restore last night\'s backup of the file shares', 'OPS-1047'],
    ['carla.mendes', 'jump01-rdp', 7200, 'Quarterly review of the admin accounts', 'SEC-311'],
    ['alice.berg', 'erpdb01-ssh', 7200, 'Vacuum after the nightly import failed', 'OPS-1043'],
    ['dev.patel', 'switch-mgmt', 1800, 'Move the dispatch printer to its new port', 'OPS-1049'],
    ['dev.patel', 'hypervisors-net', 3600, 'Firmware update of the hypervisors', 'OPS-1050'],
  ]) {
    const s = await as(who);
    const q = await s.call('/api/pam/request', { resource_id: R(res), ttl_sec: ttl, justification: why, ticket });
    if (q.status !== 200) console.error('request', who, res, q.status, JSON.stringify(q.body));
    asked.push(q.body?.id);
    await s.ctx.close();
  }
  const bob = await as('bob.hansen');
  for (const g of asked.slice(0, 3)) {
    const a = await bob.call('/api/pam/approve', { grant_id: g });
    if (a.status !== 200) console.error('approve', a.status);
  }
  await bob.call('/api/pam/deny', { grant_id: asked[5], reason: 'Needs a maintenance window: plan it for Saturday' });
  await bob.ctx.close();
}

// ---- Network access (NAC) ----
const nacRole = {};
for (const [name, z, vid] of [['staff', 'lan', 20], ['phones', 'voice', 40], ['things', 'iot', 30], ['cameras', 'cameras', 35], ['visitor', 'guest', 50]])
  nacRole[name] = await mk('nac-roles', { name, zone: zone[z], vlans: [{ vid }] });
let nseq = 0;
for (const [name, role_, when] of [
  ['staff-certificates', 'staff', { methods: ['eap-tls'], groups: [G('staff')] }],
  ['desk-phones', 'phones', { methods: ['mab'], ouis: ['00:00:5E'] }],
  ['printers-by-vendor', 'things', { methods: ['mab'], ouis: ['00:00:5E'] }],
  ['security-cameras', 'cameras', { methods: ['mab'], ouis: ['00:00:5E'] }],
  ['unknown-to-guest', 'visitor', {}],
]) await mk('nac-policies', { name, enabled: true, sequence: nseq += 10, result: 'role', role: nacRole[role_], when });
await mk('nac-scopes', { name: 'office-switches', applies: 'zone', zone: zone.lan, mode: 'enforce', default_role: nacRole.visitor, note: 'Enforced since the rollout in October' });
await mk('nac-scopes', { name: 'warehouse-switches', applies: 'zone', zone: zone.iot, mode: 'monitor', default_role: nacRole.visitor, note: 'Two weeks of monitor mode before enforcing' });

// ---- Routing, site-to-site VPN and services ----
const S = 'site:' + site.hq;
const gwIsp = await mk('gateways', { name: 'isp-a', address: '203.0.113.1', interface: iface.uplink, enabled: true, monitor: '203.0.113.1', scope: S });
const gwWh = await mk('gateways', { name: 'warehouse-router', address: '10.20.10.254', interface: iface.rack, enabled: true, scope: S });
await mk('routes', { name: 'default', destination: '0.0.0.0/0', gateway: gwIsp, enabled: true, scope: S });
await mk('routes', { name: 'warehouse-south', destination: '10.40.0.0/16', gateway: gwWh, enabled: true, scope: S });
await mk('bgp-neighbors', { name: 'isp-a', address: '203.0.113.1', local_as: 64512, remote_as: 64496, announce: ['203.0.113.0/29'], enabled: true, scope: S });
await mk('ospf-areas', { name: 'backbone', area: '0.0.0.0', interfaces: [iface.rack, iface.office], enabled: true, scope: S });
await mk('dns-resolvers', { name: 'office-resolver', mode: 'recursive', enabled: true, scope: S, interfaces: [iface.office, iface.rack, iface.visitors], dnssec: true,
  block_categories: ['malware', 'phishing', 'c2'], domain_forwards: [{ domain: 'corp.example', servers: ['10.20.10.11', '10.20.10.12'] }] });
await mk('ntp-services', { name: 'office-time', enabled: true, scope: S, interfaces: [iface.office, iface.rack, iface.phones], pools: ['pool.ntp.example'] });
const pool = await mk('lb-backend-pools', { name: 'portal-servers', algorithm: 'weighted_round_robin',
  backends: [{ address: '192.0.2.10:443', weight: 100 }, { address: '192.0.2.11:443', weight: 100 }], health_check: { type: 'tcp', interval: '5s', timeout: '2s' } });
await mk('lb-services', { name: 'portal', mode: 'kernel', protocol: 'tcp', port: 443, address: '203.0.113.3', zone: zone.wan, default_pool: pool, enabled: true, scope: S });

// ---- Guest access and threat prevention ----
const portal = await mk('captive-portals', { name: 'visitors', enabled: true, zones: [zone.guest], methods: ['vouchers', 'terms'], duration: '8h',
  title: 'Welcome to Brightwater Logistics', terms: 'Be kind to the network. Traffic is logged.' });
await mk('voucher-batches', { name: 'reception-december', portal, count: 50, duration: '8h', devices: 2, enabled: true });
await mk('ips-policies', { name: 'branch-uplink', enabled: true, mode: 'ips', zones: [zone.wan], home_nets: ['10.30.0.0/16'],
  threat_categories: ['c2', 'malware', 'botnet', 'scanner'], scope: 'site:' + site['branch-north'] });

// ---- Network devices, certificates and log export ----
const snmpAuth = await mk('credentials', { name: 'snmp-auth', type: 'password', value: 'demo-placeholder-auth-0001' });
const snmpPriv = await mk('credentials', { name: 'snmp-priv', type: 'password', value: 'demo-placeholder-priv-0001' });
const snmp = await mk('snmp-profiles', { name: 'switches-v3', auth_credential: snmpAuth, priv_credential: snmpPriv, snmp_version: 'v3', username: 'testudo-ro', security_level: 'authPriv', auth_protocol: 'SHA-256', priv_protocol: 'AES' });
for (const [name, ip, role_, floor] of [['core-sw01', '10.20.5.2', 'core', 'Server room'], ['access-sw-2f', '10.20.5.3', 'access', '2nd floor'],
  ['access-sw-3f', '10.20.5.4', 'access', '3rd floor'], ['ap-2f-east', '10.20.5.10', 'access-point', '2nd floor']])
  await mk('network-devices', { name, address: ip, match: name, profile: snmp, role: role_, site: site.hq, building: 'Harbour Street 12', floor, adapter: 'generic' });
await mk('certificate-authorities', { name: 'brightwater-nac', source: 'testudo', authority: 'nac' });
await mk('certificates', { name: 'portal-corp-example', source: 'internal_ca', domains: ['portal.corp.example', 'tracking.corp.example'] });

// ---- Network access for Wi-Fi and wired 802.1X (docs/user/wifi.md) ----
// A warehouse firewall, for the Wi-Fi wizards' node picker (a node of the
// head office would need FRR for its BGP and OSPF); the RADIUS server
// certificate; EAP-TLS with the company's own authority and EAP-TTLS for
// accounts. No Enterprise network is applied: the demo has no FreeRADIUS.
await mk('cluster-nodes', { name: 'fw-wh-01', hostname: 'fw-wh-01', address: '10.40.0.1', site: site['warehouse-south'] });
const radiusCert = await mk('certificates', { name: 'radius-corp-example', source: 'internal_ca', domains: ['radius.corp.example'] });
await mk('nac-settings', { name: 'network-access', enabled: true, eap_tls: true, ttls: true, mab: true, server_certificate: radiusCert,
  trusted_cas: [id('certificate-authorities', 'brightwater-nac')] });
await mk('log-exports', { name: 'siem', address: '10.20.10.60:6514', transport: 'tls', format: 'rfc5424', categories: ['firewall', 'alerts', 'audit', 'access'], enabled: true });

// ---- The inventory: what DHCP and the scanner saw ----
const obs = [];
let m = 0;
const see = (ip, hostname, os, ports = []) => {
  const mac = '00:00:5E:00:53:' + (m++).toString(16).padStart(2, '0').toUpperCase();
  obs.push({ IP: ip, MAC: mac, Hostname: hostname, Source: 'dhcp' });
  obs.push({ IP: ip, OSFamily: os, OSConfidence: 90, OpenPorts: ports, Source: 'nmap' });
};
const open_ = { dc01: [53, 88, 389, 445], dc02: [53, 88, 389, 445], files01: [22, 445], erp01: [22, 443, 8443], erpdb01: [22, 5432], mail01: [25, 587, 993],
  backup01: [22, 873, 9102], monitor01: [22, 443], jump01: [3389], hv01: [22, 443], hv02: [22, 443], web01: [443], web02: [443], tracking01: [443],
  'printer-2f': [80, 631, 9100], 'printer-dispatch': [80, 9100], pbx01: [5060], nvr01: [443, 554] };
for (const [name, ip] of hosts)
  see(ip, name, /^(dc|jump)/.test(name) ? 'Windows Server 2022' : /^(printer|pbx|nvr)/.test(name) ? 'embedded' : 'Linux 6.X', open_[name] || []);
for (const [i, [user]] of people.entries()) see(`10.20.20.${101 + i}`, user.split('.')[0] + '-laptop', i % 3 ? 'Windows 11' : 'macOS 15');
for (let i = 0; i < 8; i++) see(`10.20.40.${101 + i}`, `phone-${201 + i}`, 'embedded', [5060]);
['entrance', 'yard', 'dock-1', 'dock-2', 'lobby', 'stairs'].forEach((n, i) => see(`10.20.35.${21 + i}`, 'cam-' + n, 'embedded', [554]));
for (const [ip, n] of [['10.20.5.2', 'core-sw01'], ['10.20.5.3', 'access-sw-2f'], ['10.20.5.4', 'access-sw-3f'], ['10.20.5.10', 'ap-2f-east'], ['10.20.5.11', 'ap-2f-west'], ['10.20.5.12', 'ap-3f']])
  see(ip, n, 'embedded', [22, 443]);
see('10.20.30.131', 'meeting-room-screen', 'Android', [8008]);
see('10.20.50.37', 'visitor-phone', 'iOS');
console.log('observations', (await api('POST', '/api/test/observe', obs)).status);

await browser.close();
