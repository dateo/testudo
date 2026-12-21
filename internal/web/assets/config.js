// Configuration pane of the main console. Every form, table and picker here is built from
// /api/v1/schema/ui.json; nothing is written per entity.
'use strict';

const $ = (sel, root = document) => root.querySelector(sel);
function el(tag, attrs = {}, ...kids) {
  const n = document.createElement(tag);
  for (const [k, v] of Object.entries(attrs)) {
    if (v === false || v == null) continue;
    if (k === 'class') n.className = v;
    else if (k === 'text') n.textContent = v;
    else if (k.startsWith('on')) n.addEventListener(k.slice(2), v);
    else if (k === 'value') n.value = v;
    else if (k === 'checked' || k === 'disabled' || k === 'selected' || k === 'multiple') n[k] = !!v;
    else n.setAttribute(k, v);
  }
  // Any depth: a list of [text, node] pairs is a common child.
  for (const kid of kids.flat(Infinity)) if (kid != null && kid !== false) n.append(kid);
  return n;
}

// fill replaces a node's children, skipping absent ones (replaceChildren
// would render null as the text "null").
function fill(node, ...kids) {
  node?.replaceChildren(...kids.flat().filter(k => k != null));
  // A view's explanation goes behind the "?" at its title (shell.js).
  if (node?.id === 'cfg-main') window.helpify?.(node);
}

const S = { forms: [], byKind: {}, who: null, form: null, draft: '', editing: null, mask: '********' };

let writing = 0;
const held = [];
function flushHeld() {
  if (writing) return;
  for (const e of held.splice(0)) onChange(e);
}

async function api(method, path, body, headers = {}) {
  const init = { method, headers: { ...headers }, credentials: 'same-origin' };
  if (body !== undefined) { init.body = JSON.stringify(body); init.headers['Content-Type'] = 'application/json'; }
  // An event for a write can arrive before the write's own response. Events
  // are held while a write is in flight so the echo can be recognised.
  const write = method !== 'GET';
  if (write) writing++;
  let res, text;
  try {
    res = await fetch('/api/v1' + path, init);
    text = await res.text();
  } finally {
    if (write) { writing--; setTimeout(flushHeld, 0); }
  }
  let data = null;
  if (text) { try { data = JSON.parse(text); } catch { data = { message: text }; } }
  // A write this page made is known before its change event comes: the
  // stores of that kind (and every list) load again on their next read.
  if (write && res.ok) window.Testudo?.stores?.changed?.(path.split(/[/?]/)[1]);
  return { status: res.status, ok: res.ok, headers: res.headers, data };
}
// can reports whether the user may read or write some objects of a kind; a
// permission limited to a site or node ("firewall:write@site:…") counts,
// and the server decides object by object.
// The server says what the user may do per kind (whoami's may, decided
// by internal/authz for permissions of either form).
const can = (form, verb) => {
  const m = S.who?.may?.[form.kind];
  if (!m) return false;
  return verb === 'read' ? m.view : !!(m.create || m.delete || (m.update && m.update.length));
};

// rightsOf is what the user may do with a kind (whoami's may); missing
// names the permission an action needs, for disabled controls (ADR Z4).
// mayChangeSomething: the user may change some part of the model, which
// a change set needs (the server's canWriteAnything).
const mayChangeSomething = () => Object.values(S.who?.may || {}).some(r => r.create || r.delete || r.update?.length);
const rightsOf = form => S.who?.may?.[form.kind] || {};
// It says so in words first (#160); the permission's name stays at the end
// for the administrator who grants it.
const missing = (form, action, group) => {
  const what = lc(LABEL[form.kind] || form.title);
  const verb = { create: 'create', update: 'change', delete: 'delete' }[action] || action;
  const perm = `${rightsOf(form).resource || form.kind}:${action}${group ? `[${group}]` : ''}`;
  const role = group ? `Your role may not change these fields of ${what}.`
    : rightsOf(form).view ? `Your role can view ${what} but not ${verb} them.` : `Your role cannot ${verb} ${what}.`;
  return `${role} An administrator can change that under Users & authentication (${perm}).`;
};

// lc puts a kind's name into a sentence: "Filter rule" becomes "filter
// rule", while NAT, DNS or WireGuard keep their capitals.
const lc = t => /^[A-Z][a-z]+(\s|$)/.test(t || '') ? t[0].toLowerCase() + t.slice(1) : (t || '');

// problem says what went wrong: the server's own words when it gave
// some, else what was being done, how the server answered and, where one
// is known, what to do.
function problem(res, what) {
  if (res?.data?.message) return `${what}: ${res.data.message}`;
  const st = res?.status;
  const hint = { 401: 'sign in again', 403: 'your role may not do this', 404: 'it no longer exists; reload the list',
    409: 'someone changed it first; reload and try again', 423: 'a change waits for confirmation; confirm or roll it back first',
    502: 'a stage of the apply failed; see Changes', 503: 'the service is not available on this node' }[st];
  return `${what} (${st ? 'HTTP ' + st : 'no answer from the server'})${hint ? ': ' + hint : ''}.`;
}

// toast is a short note that leaves by itself; an error (kind 'err')
// stays until dismissed (feedback.js).
function toast(msg, kind = '', opts) {
  if (kind === 'err') return Feedback.error(msg, opts);
  return Feedback.ok(msg, opts);
}

// ---- navigation ----------------------------------------------------------

// Every kind lives in the console section it belongs to. PANE says which;
// LABEL is the name of its tab there. A section that also has a live view
// keeps it as its "Running state" tab.
const PANE = {
  filter_rule: 'firewall', zone: 'firewall', firewall_policy: 'firewall', policy_set: 'firewall', policy_set_instance: 'firewall', host: 'objects', host_group: 'objects', alias: 'intel', geo_region: 'intel',
  service: 'svccat', service_group: 'svccat',
  ips_policy: 'ips', ips_rule_source: 'ips', app_rule: 'ips', xdp_filter: 'ips', intel_source: 'intel',
  nat_rule: 'nat', interface: 'ifaces', bond: 'ifaces', bridge: 'ifaces', vlan: 'ifaces', pppoe: 'ifaces', dhcpv6_client: 'ifaces', wifi_radio: 'ifaces', wifi_network: 'ifaces', wifi_roaming_group: 'ifaces',
  route: 'routes', gateway: 'routes', policy_route: 'routes', bgp_neighbor: 'routes', ospf_area: 'routes', vrf: 'routes', path_policy: 'routes',
  wg_tunnel: 'wireguard', wg_peer: 'wireguard', ipsec_tunnel: 'wireguard', fabric: 'wireguard',
  access_resource: 'access', access_policy: 'access', remote_gateway: 'access', holiday_calendar: 'access', mdm_connection: 'access', access_grant: 'access', access_settings: 'access', captive_portal: 'guests', voucher_batch: 'guests',
  user: 'identity', group: 'identity', role: 'identity', sign_in_settings: 'identity', spiffe_settings: 'identity', api_token: 'identity', wall_display: 'identity', mobile_device: 'identity', oidc_provider: 'identity', ldap_directory: 'identity',
  radius_server: 'identity', tacacs_server: 'identity', saml_provider: 'identity', radius_accounting: 'identity',
  node_settings: 'settings', update_policy: 'settings', log_export: 'settings', snmp_agent: 'settings', snmp_user: 'settings', ai_endpoint: 'settings', certificate: 'certs', credential: 'certs',
  lb_service: 'lb', lb_router: 'lb', lb_backend_pool: 'lb', middleware: 'lb',
  site: 'cluster', cluster_node: 'cluster', ha_pair: 'cluster', rollout_policy: 'cluster', fence_device: 'cluster',
  dhcp_scope: 'dhcp', router_advert: 'dhcp', dhcp_relay: 'dhcp', dns_resolver: 'dns', dns_record: 'dns', dynamic_dns: 'dns', ntp_service: 'ntp',
  scan_schedule: 'devices', device_merge: 'devices', snmp_profile: 'netdev', infra_discovery: 'netdev', device_class: 'netdev',
  network_device: 'netdev', check_exception: 'netdev', firmware_baseline: 'netdev', wireless_controller: 'netdev',
  // Network access (docs/design/nac): policies, scopes and settings have views of their own.
  nac_policy: 'nac', nac_role: 'nac', nac_endpoint: 'nac', radius_client: 'nac', nac_scope: 'nac', nac_settings: 'nac', certificate_authority: 'certs', device_certificate: 'nac',
};
const LABEL = {
  nac_role: 'Roles', nac_endpoint: 'Endpoints', radius_client: 'RADIUS clients', certificate_authority: 'Authorities', device_certificate: 'Device certificates',
  filter_rule: 'Rules', zone: 'Zones', policy_set: 'Policy sets', policy_set_instance: 'Set placements', alias: 'Lists', geo_region: 'Regions', host: 'Hosts', host_group: 'Host groups', service: 'Services', service_group: 'Service groups', firewall_policy: 'Default rules', nat_rule: 'NAT rules', intel_source: 'Intelligence sources', ips_policy: 'IPS policy', ips_rule_source: 'Signature sources', app_rule: 'Applications', xdp_filter: 'Early drop', credential: 'Credentials',
  interface: 'Interfaces', bond: 'Bonds', bridge: 'Bridges', vlan: 'VLANs', pppoe: 'PPPoE', dhcpv6_client: 'DHCPv6', wifi_radio: 'Wi-Fi radios', wifi_network: 'Wi-Fi networks', wifi_roaming_group: 'Wi-Fi roaming', route: 'Static routes', gateway: 'Gateways', bgp_neighbor: 'BGP', ospf_area: 'OSPF', vrf: 'VRFs', policy_route: 'Policy routes',
  wg_tunnel: 'Tunnels', wg_peer: 'Peers', ipsec_tunnel: 'IPsec', access_resource: 'Resources', access_policy: 'Access policies', remote_gateway: 'Remote gateways', holiday_calendar: 'Holiday calendars', mdm_connection: 'MDM connections', access_grant: 'Grants', access_settings: 'Access settings', captive_portal: 'Captive portals', voucher_batch: 'Vouchers',
  user: 'Users', group: 'User groups', role: 'Roles', sign_in_settings: 'Sign-in settings', spiffe_settings: 'Workload identity (SPIFFE)', node_settings: 'Node settings', ai_endpoint: 'Assistant models', log_export: 'Log export', certificate: 'Certificates', oidc_provider: 'Identity provider', ldap_directory: 'LDAP / AD', radius_server: 'RADIUS', tacacs_server: 'TACACS+', saml_provider: 'SAML', radius_accounting: 'RADIUS accounting', api_token: 'API tokens', update_policy: 'Update policies', wall_display: 'Wall displays', mobile_device: 'Phones',
  lb_service: 'Load balancer services', lb_router: 'Routers', lb_backend_pool: 'Pools', middleware: 'Middlewares',
  site: 'Sites', cluster_node: 'Nodes', fabric: 'Fabric', path_policy: 'Path policies', ha_pair: 'HA pairs', rollout_policy: 'Rollout', fence_device: 'Fence devices',
  dhcp_scope: 'Scopes', router_advert: 'Router advertisements', dns_resolver: 'Resolver', dns_record: 'Records', dynamic_dns: 'Dynamic DNS', ntp_service: 'Service', dhcp_relay: 'Relays', scan_schedule: 'Schedules', device_merge: 'Merges', snmp_profile: 'SNMP profiles', infra_discovery: 'Discovery', device_class: 'Device classes', network_device: 'Adopted', check_exception: 'Intended findings', firmware_baseline: 'Firmware', wireless_controller: 'Controllers', snmp_agent: 'SNMP', snmp_user: 'SNMP users',
};
// Friendlier names for some select values.
const OPTION = { acme: "Let's Encrypt", internal_ca: 'Local authority', import: 'Imported',
  // Wi-Fi (docs/decisions/0037).
  '2.4ghz': '2.4 GHz', '5ghz': '5 GHz', wpa2: 'WPA2', 'wpa2-wpa3': 'WPA2 and WPA3', wpa3: 'WPA3',
  // Vocabulary (docs/design/Vocabulary.md): what a rule does, which traffic, which NAT.
  accept: 'Allow', drop: 'Block', reject: 'Reject',
  in: 'Traffic to this firewall', out: 'Traffic from this firewall', forward: 'Traffic through',
  dnat: 'Port forward (destination NAT)', snat: 'Source NAT', masquerade: 'Source NAT (interface address)', one_to_one: 'One-to-one NAT',
  'http-01': 'HTTP-01 (port 80)', 'tls-alpn-01': 'TLS-ALPN-01 (port 443)', 'dns-01': 'DNS-01 (wildcards)',
  proxy: 'Proxy (HTTP, TLS, SNI)', kernel: 'Packet filter (TCP/UDP, fastest)',
  fqdn: 'DNS names (follow their address)' };
// What the engine says of a kind or an object (ADR 0013): applied,
// pending, failed, n/a here or stored only.
const ENF_TEXT = { applied: 'applied', pending: 'waiting for confirmation', failed: 'failed', 'n/a here': 'not on this node', 'stored only': 'stored only' };
// enforcedNote is the line over a list or in a sheet when the engine does
// not apply what it shows; nothing when it does.
function enforcedNote(e, what = 'these objects') {
  if (!e || e.state === 'applied') return null;
  const text = {
    'stored only': `Stored, versioned and audited; nothing on this node applies ${what} yet.`,
    pending: 'In the change waiting for confirmation: confirm it to keep it.',
    failed: `Not applied: ${e.detail || 'its stage failed'}.`,
    'n/a here': `Not applied on this node: ${e.detail || 'it is for another site or node'}.`,
  }[e.state];
  return text ? el('p', { class: 'cfg-planned' + (e.state === 'failed' ? ' err' : ''), text }) : null;
}
// Sections that open on the model instead of their live view.
const OPENS_ON = { firewall: 'filter-rules', nat: 'nat-rules', routes: 'routes', ifaces: 'interfaces', wireguard: 'wg-tunnels', lb: 'lb-services', cluster: 'cluster-overview', changes: 'changesets', dhcp: 'dhcp-overview', dns: 'dns-overview', ntp: 'ntp-overview',
  objects: 'hosts', ips: 'ips-policies', intel: 'intel-sources', svccat: 'services', certs: 'certificates', identity: 'users',
  guests: 'captive-portals' };
// Views that are not a kind, and the entry each belongs to.
const VIEW_PANE = { 'integrations-overview': 'settings', 'service-catalog': 'svccat', 'dhcp-overview': 'dhcp', 'dhcp-leases': 'dhcp',
  'dns-overview': 'dns', 'ntp-overview': 'ntp', naming: 'settings', 'default-data': 'settings', updates: 'settings', 'cluster-overview': 'cluster', 'site-flows': 'cluster', changesets: 'changes', history: 'changes', audit: 'changes',
  data: 'intel' };
const paneOf = seg => VIEW_PANE[seg] || PANE[S.forms.find(f => f.plural === seg)?.kind];
const paneEl = name => document.querySelector(`.pane[data-pane="${name}"]`);

// NO_TAB are kinds shown elsewhere in their section: grants on the Grants
// view (they are made by requests and acted on there), the firewall
// defaults as rows of the rule table and its Settings.
// SYSTEM_MADE come only from their flows (an approved request, a device
// set up at a captive portal): no Create; deleting revokes.
const SYSTEM_MADE = new Set(['access_grant', 'device_certificate', 'mobile_device']);
const NO_TAB = new Set(['access_grant', 'firewall_policy', 'nac_policy', 'nac_scope', 'nac_settings']);

// Sections are the sidebar's entries (docs/webui-concept-4.md §1.1). Some
// live views are tabs of another entry (SECTION_OF); LIVE_VIEWS are the
// live tabs of an entry, before or after its object tabs.
const SECTION_OF = { consistency: 'objects', anomalies: 'logs', 'ov-threat': 'ips', 'ov-nat': 'nat', 'ov-hosts': 'objects', 'ov-services': 'svccat', 'ov-lists': 'intel', 'ov-logs': 'logs', 'ov-dhcp': 'dhcp', 'ov-dns': 'dns', 'ov-lb': 'lb', 'ov-users': 'identity', 'signed-in': 'identity', 'ov-certs': 'certs', 'ov-integrations': 'settings', 'ov-access': 'access', 'ov-guest': 'guests',  traffic: 'flows', 'sessions-overview': 'sessions', 'firewall-overview': 'firewall', scans: 'devices', 'netdev-overview': 'netdev', 'netdev-devices': 'netdev', 'netdev-device': 'netdev', 'netdev-port': 'netdev', 'nac-overview': 'nac', 'nac-policies': 'nac', 'nac-sessions': 'nac', 'nac-settings': 'nac', 'vpn-overview': 'wireguard', 'ifaces-overview': 'ifaces', 'routing-overview': 'routes', 'devices-overview': 'devices', 'health-overview': 'health', 'assistant-health': 'health', talkers: 'flows', alerts: 'logs', kroutes: 'routes', neighbours: 'routes', wifi: 'ifaces', diagnose: 'diagnostics', probes: 'diagnostics', tcpdump: 'diagnostics' };
// FIRST_VIEW is the live view an entry opens on when it is not its own.
const FIRST_VIEW = { diagnostics: 'diagnose', flows: 'traffic', sessions: 'sessions-overview', firewall: 'firewall-overview', wireguard: 'vpn-overview', ifaces: 'ifaces-overview', routes: 'routing-overview', devices: 'devices-overview', health: 'health-overview', ips: 'ov-threat', nat: 'ov-nat', objects: 'ov-hosts', svccat: 'ov-services', intel: 'ov-lists', logs: 'ov-logs', dhcp: 'ov-dhcp', dns: 'ov-dns', lb: 'ov-lb', identity: 'ov-users', certs: 'ov-certs', access: 'ov-access', guests: 'ov-guest', netdev: 'netdev-overview', nac: 'nac-overview' };
const sectionOf = pane => SECTION_OF[pane] || pane;
window.sectionOf = sectionOf;

// What the role may see beyond its kinds (#155, #156, #162). OV_AREA names
// the overview behind a live view; /api/me says which ones the session may
// open. LIVE_AREAS are the areas a section's other live views show.
const OV_AREA = { traffic: 'traffic', 'sessions-overview': 'sessions', 'firewall-overview': 'firewall', 'vpn-overview': 'vpn',
  'ifaces-overview': 'interfaces', 'routing-overview': 'routing', 'devices-overview': 'devices', 'netdev-overview': 'netdev', 'nac-overview': 'nac' };
const ovArea = pane => OV_AREA[pane] || (pane.startsWith('ov-') ? pane.slice(3) : null);
const LIVE_AREAS = { flows: ['firewall', 'interfaces'], sessions: ['firewall'], logs: ['logging', 'firewall'], history: ['firewall', 'interfaces'],
  topology: ['discovery', 'interfaces'], health: ['system', 'cluster'], diagnostics: ['firewall', 'interfaces'], devices: ['discovery'],
  netdev: ['discovery'], routes: ['routing'], ifaces: ['interfaces'], access: ['access.access_grant'], identity: ['iam'], nac: ['nac'], settings: ['settings'],
  wireguard: ['vpn'] };
// mayArea: the user may view something of one of areas.
const mayArea = areas => {
  const perms = S.who?.permissions || [];
  if (perms.some(p => /^\*(\.\*)?:/.test(p))) return true;
  return areas.some(a => perms.some(p => p.startsWith(a + ':') || p.startsWith(a + '.')) ||
    Object.values(S.who?.may || {}).some(r => r.view && (r.resource === a || r.resource?.startsWith(a + '.'))));
};
// viewOpen: the live view is one the user may read.
const viewOpen = pane => {
  const a = ovArea(pane);
  if (a) return S.me?.overviews?.[a] !== false;
  const areas = LIVE_AREAS[sectionOf(pane)];
  return !areas || mayArea(areas);
};
const LIVE_VIEWS = {
  flows: { before: [['traffic', 'Overview'], ['flows', 'Flows'], ['talkers', 'Top talkers']] },
  sessions: { before: [['sessions-overview', 'Overview'], ['sessions', 'Sessions']] },
  firewall: { before: [['firewall-overview', 'Overview']] },
  devices: { before: [['devices-overview', 'Overview'], ['devices', 'Devices'], ['scans', 'Scans']] },
  netdev: { before: [['netdev-overview', 'Overview'], ['netdev-devices', 'All devices'], ['topology?view=physical', 'Physical topology']] },
  logs: { before: [['ov-logs', 'Overview'], ['logs', 'Logs'], ['alerts', 'Alerts'], ['anomalies', 'Anomalies']] },
  routes: { before: [['routing-overview', 'Overview']], after: [['kroutes', 'Routing table'], ['neighbours', 'Neighbours']] },
  health: { before: [['health-overview', 'Overview'], ['health', 'Subsystems']], after: [['assistant-health', 'Assistant']] },
  ifaces: { before: [['ifaces-overview', 'Overview']], after: [['wifi', 'Wireless']] },
  wireguard: { before: [['vpn-overview', 'Overview']] },
  diagnostics: { before: [['diagnose', 'Diagnose connectivity'], ['diagnostics', 'Engine rule set'], ['probes', 'Probes'], ['tcpdump', 'Captures']] },
  access: { before: [['ov-access', 'Overview'], ['access', 'Grants']] },
  settings: { after: [['ov-integrations', 'Integrations status'], ['settings', 'This node']] },
  ips: { before: [['ov-threat', 'Overview']] },
  nat: { before: [['ov-nat', 'Overview']] },
  objects: { before: [['ov-hosts', 'Overview']], after: [['consistency', 'Consistency']] },
  svccat: { before: [['ov-services', 'Overview']] },
  intel: { before: [['ov-lists', 'Overview']] },
  dhcp: { before: [['ov-dhcp', 'Overview']] },
  dns: { before: [['ov-dns', 'Overview']] },
  lb: { before: [['ov-lb', 'Overview']] },
  identity: { before: [['ov-users', 'Overview']], after: [['signed-in', 'Signed-in addresses']] },
  certs: { before: [['ov-certs', 'Overview']] },
  guests: { before: [['ov-guest', 'Overview']] },
  // Network access: seven tabs as in the drafts (Sessions after the kinds).
  nac: { before: [['nac-overview', 'Overview'], ['nac-policies', 'Policies']], after: [['nac-sessions', 'Sessions'], ['nac-settings', 'Settings']] },
};
// Old addresses and where they lead now; the query goes along.
const MOVED = {
  'live/nat': 'live/sessions', 'live/connections': 'live/sessions', 'live/firewall': 'live/logs', 'live/routes': 'live/kroutes',
  'live/wireguard': 'wg-tunnels', vpn: 'wg-tunnels', 'live/vpn': 'wg-tunnels', 'live/creds': 'credentials', 'live/identity': 'users',
  'live/objects': 'hosts', 'live/intel': 'intel-sources', 'services-overview': 'dhcp-overview', 'live/services': 'dhcp-overview',
  // The physical map is the topology's Physical view (docs/design/topology, T1); ?q= is kept.
  'live/infrastructure': 'live/topology?view=physical',
};

// buildBars gives every section its row of tabs: its live views and the
// kinds it holds. A bar moves to whichever of its section's views shows.
const bars = {};
function buildBars() {
  const byPane = {};
  for (const [kind, pane] of Object.entries(PANE)) {
    const f = S.byKind[kind];
    if (f && can(f, 'read')) (byPane[pane] ||= []).push(f);
  }
  // Views that are not a kind, each for whoever may see its area.
  const add = (pane, areas, how, ...views) => { if (mayArea(areas)) (byPane[pane] ||= [])[how](...views); };
  // Change sets and the history are for whoever reads some of the model.
  if (Object.values(S.who?.may || {}).some(r => r.view)) byPane.changes = [{ plural: 'changesets', label: 'Change sets' }, { plural: 'history', label: 'Change history' }];
  // The audit log names people: only for whoever may read it (whoami's can).
  if (S.who?.can?.audit) (byPane.changes ||= []).push({ plural: 'audit', label: 'Audit log' });
  add('svccat', ['objects'], 'push', { plural: 'service-catalog', label: 'Built-in services' });
  add('settings', ['settings'], 'push', { plural: 'integrations-overview', label: 'Integrations' });
  add('dhcp', ['services'], 'unshift', { plural: 'dhcp-overview', label: 'DHCP service' });
  add('dhcp', ['services'], 'push', { plural: 'dhcp-leases', label: 'Leases' });
  add('dns', ['services'], 'unshift', { plural: 'dns-overview', label: 'DNS service' });
  add('ntp', ['services'], 'unshift', { plural: 'ntp-overview', label: 'Overview' });
  add('settings', ['settings'], 'push', { plural: 'naming', label: 'Name resolution & time' }, { plural: 'default-data', label: 'Data & first run' });
  // This node's updates (ADR 0047): system:read shows them.
  add('settings', ['system'], 'unshift', { plural: 'updates', label: 'Updates' });
  // External data (ADR 0032, E9): the catalogue beside the sources.
  add('intel', ['firewall'], 'push', { plural: 'data', label: 'External data' });
  add('cluster', ['cluster'], 'unshift', { plural: 'cluster-overview', label: 'Cluster status' }, { plural: 'site-flows', label: 'Flows across sites' });
  const sections = new Set([...Object.keys(byPane), ...Object.keys(LIVE_VIEWS)]);
  for (const sec of sections) {
    const host = paneEl(sec);
    if (!host || bars[sec]) continue;
    const forms = (byPane[sec] || []).filter(f => !NO_TAB.has(f.kind));
    // A view with a query is another page's view (Physical topology): the tab goes there.
    const live = ([pane, label]) => !viewOpen(pane.split('?')[0]) ? null : pane.includes('?')
      ? (paneEl(pane.split('?')[0]) ? el('button', { type: 'button', 'data-seg': 'link:' + pane, text: label, onclick: () => { location.hash = '#/live/' + pane; } }) : null)
      : paneEl(pane) ? el('button', { type: 'button', 'data-seg': 'live:' + pane, text: label,
        onclick: () => showLive(pane) }) : null;
    const tabs = [...(LIVE_VIEWS[sec]?.before || []).map(live), ...forms.map(f => el('button', { type: 'button', 'data-seg': f.plural,
      text: f.label || LABEL[f.kind] || f.title, onclick: () => { location.hash = '#/' + f.plural; } })), ...(LIVE_VIEWS[sec]?.after || []).map(live)].filter(Boolean);
    if (tabs.length < 2 && !forms.length) continue;
    const bar = el('div', { class: 'cfg-bar', role: 'tablist', 'aria-label': 'Views', 'data-section': sec }, tabs);
    // A tablist holds tabs: aria-selected (markBar) is allowed on a tab only.
    for (const b of bar.children) b.setAttribute('role', 'tab');
    bars[sec] = bar;
    host.prepend(bar);
  }
}
// hideUnreadable hides an entry the role can read nothing on: no kind it
// may read and no live view it may open; a group left empty goes too.
function hideUnreadable() {
  for (const b of document.querySelectorAll('.sidebar-nav .nav-item[data-tab]')) {
    const sec = b.dataset.tab;
    if (sec === 'sites') continue; // shown by the overviews when there are sites
    if (sec === 'dashboard') { b.hidden = !landsOnDashboard(); continue; }
    const host = paneEl(sec);
    const own = host && [...host.children].some(c => !c.matches('.cfg-bar, #cfg-shell'));
    const lives = LIVE_VIEWS[sec] ? [...(LIVE_VIEWS[sec].before || []), ...(LIVE_VIEWS[sec].after || [])].map(([v]) => v.split('?')[0]).filter(paneEl) : [sec];
    b.hidden = !(bars[sec]?.children.length || (own && lives.some(viewOpen)));
  }
  for (const g of document.querySelectorAll('.sidebar-nav .nav-group')) g.hidden = ![...g.querySelectorAll('.nav-item')].some(t => !t.hidden);
}

// landsOnDashboard: the home overview is for whoever may open one of the
// area overviews it sums up; the others start on their first entry.
const landsOnDashboard = () => !S.me?.overviews || Object.values(S.me.overviews).some(Boolean);

// entryTarget is the address a sidebar entry opens: its first view the
// role may see.
function entryTarget(p) {
  const first = FIRST_VIEW[p];
  if (first && viewOpen(first)) return '#/live/' + first;
  // A role that may only view the kind the entry opens on, but make
  // another of the entry's kinds, opens there: the front desk on its
  // vouchers, not on the portals it picks from (#154).
  const makes = seg => S.who?.may?.[S.forms.find(f => f.plural === seg)?.kind]?.create;
  if (OPENS_ON[p] && !makes(OPENS_ON[p])) {
    const other = [...bars[p]?.querySelectorAll('[data-seg]') || []].map(b => b.dataset.seg).find(makes);
    if (other) return '#/' + other;
  }
  if (OPENS_ON[p] && bars[p]?.querySelector(`[data-seg="${OPENS_ON[p]}"]`)) return '#/' + OPENS_ON[p];
  if (!first && !OPENS_ON[p] && viewOpen(p)) return '#/live/' + p;
  const tab = bars[p]?.querySelector('[data-seg]')?.dataset.seg;
  if (tab) return tab.startsWith('live:') ? '#/live/' + tab.slice(5) : tab.startsWith('link:') ? '#/live/' + tab.slice(5) : '#/' + tab;
  return OPENS_ON[p] ? '#/' + OPENS_ON[p] : '#/live/' + (first && viewOpen(first) ? first : p);
}

// placeBar puts the section's bar on top of the view that shows.
function placeBar(pane) {
  const bar = bars[sectionOf(pane)], host = paneEl(pane);
  if (bar && host && bar.parentElement !== host) host.prepend(bar);
}
document.addEventListener('testudo:pane', e => placeBar(e.detail));

function markBar(pane, seg) {
  for (const b of bars[sectionOf(pane)]?.querySelectorAll('button') || []) {
    const on = b.dataset.seg === seg;
    b.classList.toggle('active', on);
    if (on) b.setAttribute('aria-selected', 'true'); else b.removeAttribute('aria-selected');
  }
}

// showLive puts a section back on its live view; the view has an address
// of its own (#/live/<section>), so back, reload and a link return to it.
function showLive(pane) {
  paneEl(pane)?.classList.remove('cfg-on');
  markBar(pane, 'live:' + pane);
  const want = '#/live/' + pane;
  if (location.hash.split('?')[0] !== want) location.hash = want;
}

// hashParts splits "#/<seg>/<id>?<query>" into its pieces.
function hashParts(hash = location.hash) {
  const [path, query = ''] = hash.replace(/^#/, '').split('?');
  const [, seg = '', id = ''] = path.split('/');
  return { seg, id, query: new URLSearchParams(query) };
}

// liveRoute shows a section's live view for #/live/<section>.
function liveRoute(pane) {
  const host = paneEl(pane);
  if (!host) return;
  // A section without a live view of its own (an old link) opens on its
  // objects.
  if (OPENS_ON[pane] && ![...host.children].some(c => !c.matches('.cfg-bar, #cfg-shell'))) {
    history.replaceState(null, '', '#/' + OPENS_ON[pane]);
    return route(); // nav: an old address leads to its new view
  }
  if (!host.classList.contains('active')) window.showPane(pane);
  host.classList.remove('cfg-on');
  markBar(pane, 'live:' + pane);
  visited(pane);
}

// visited tells the sidebar which entry is open and on which tab (nav.js
// keeps it as the entry's last tab and among the recent pages). An open
// object is not part of it: the entry reopens on the tab, not the object.
function visited(pane) {
  const { seg, query } = hashParts();
  query.delete('open');
  const q = query.toString();
  const hash = (seg === 'live' ? `#/live/${pane}` : `#/${seg}`) + (q ? '?' + q : '');
  document.dispatchEvent(new CustomEvent('testudo:visit', { detail: { entry: sectionOf(pane), hash } }));
}

// mount moves the shared editor into a section and hides its live view.
function mount(pane, seg) {
  const host = paneEl(pane);
  if (!host) return false;
  if (!host.classList.contains('active')) window.showPane(pane);
  placeBar(pane);
  const shell = $('#cfg-shell');
  const bar = host.querySelector(':scope > .cfg-bar');
  if (shell.parentElement !== host || (bar && bar.nextElementSibling !== shell)) (bar ? bar.after(shell) : host.prepend(shell));
  shell.hidden = false;
  host.classList.add('cfg-on');
  markBar(pane, seg);
  return true;
}

// Views load data before they render. gen identifies the newest navigation
// so a slower, older view cannot paint over the one the user moved on to.
let gen = 0;
async function route(ev) {
  // The pane shares the page with the rest of the console; only hashes of
  // the form #/<kind>/<id> belong to it.
  if (!location.hash.startsWith('#/')) return;
  // An old address leads to where its view is now.
  const [path, q] = location.hash.slice(2).split('?');
  if (MOVED[path]) { const to = MOVED[path]; history.replaceState(null, '', '#/' + to + (q ? (to.includes('?') ? '&' : '?') + q : '')); return route(ev); } // nav: a moved address leads to its new view
  const { seg, id, query } = hashParts();
  // Back and forward between a list with and without its detail open move
  // the panel only; the list keeps its scroll and selection.
  if (ev instanceof HashChangeEvent && !id && S.list?.plural === seg && S.list.el.isConnected && S.list.shows(location.hash.split('?')[1] || '')) {
    return S.list.open(query.get('open') || '');
  }
  const g = ++gen;
  // A sheet belongs to the view it was opened from.
  if (Sheet.isOpen()) Sheet.closeNow();
  if (seg === 'live') return liveRoute(id);
  S.editing = null;
  const pane = paneOf(seg);
  if (!pane || !mount(pane, seg)) return;
  visited(pane);
  if (seg === 'changesets') { S.form = null; return changeSetsView(); }
  if (seg === 'history') { S.form = null; return historyView(); }
  if (seg === 'audit') { S.form = null; return auditView(); }
  if (seg === 'cluster-overview') { S.form = null; return clusterView(); }
  if (seg === 'site-flows') { S.form = null; return siteFlowsView(); }
  if (/^(dhcp|dns|ntp)-overview$/.test(seg)) { S.form = null; return serviceOverview(seg.split('-')[0]); }
  if (seg === 'naming') { S.form = null; return namingView(); }
  if (seg === 'default-data') { S.form = null; return dataView(); }
  if (seg === 'updates') { S.form = null; return updatesView(); }
  if (seg === 'data') { S.form = null; return ExtDataPages.view(id, query); }
  if (seg === 'dhcp-leases') { S.form = null; return leasesView(); }
  if (seg === 'service-catalog') { S.form = null; return serviceCatalogView(); }
  if (seg === 'integrations-overview') { S.form = null; return integrationsView(); }
  S.form = S.forms.find(f => f.plural === seg);
  if (!S.form || !can(S.form, 'read')) return fill($('#cfg-main'), Empty.node('objects.denied'));
  // A page that sends here to make something hands its first values over
  // in S.prefill (Enable DHCP here).
  if (id === 'new') {
    const prefill = S.prefill?.kind === S.form.kind ? S.prefill.values : undefined;
    S.prefill = null;
    if (S.form.kind === 'wall_display') return wallPairView();
    return S.form.kind === 'api_token' ? tokenView() : editView(S.form, null, null, { prefill });
  }
  if (id) {
    const r = await api('GET', `/${S.form.plural}/${id}`);
    if (g !== gen) return;
    if (r.ok) return editView(S.form, r.data);
    toast('Object not found', 'err');
  }
  return listView(S.form);
}

// integrationsView shows every integration as a card: whether it runs, when
// it last sent, its last error, where its data goes, and where to change it.
async function integrationsView() {
  const [snapRes, applied, snmp, gateways] = await Promise.all([fetch('/api/snapshot', { credentials: 'same-origin' }).then(r => r.ok ? r.json() : {}),
    api('GET', '/settings/effective'), api('GET', '/snmp-agents'), api('GET', '/remote-gateways')]);
  // The node settings that apply to this node: the narrowest scope, with
  // its overrides for the node's site and the node itself.
  const at = applied.ok ? applied.data : {};
  const eff = at.settings_id ? await api('GET', `/node-settings/${at.settings_id}/effective?site=${encodeURIComponent(at.site || '')}&node=${encodeURIComponent(at.node || '')}`) : null;
  const ns = eff?.ok ? eff.data.object || {} : {};
  const refSet = r => !!(typeof r === 'string' ? r : r?.id);
  const when = t => t && !String(t).startsWith('0001') ? new Date(t).toLocaleString() : 'never';
  const state = (ok, text) => el('span', { class: 'int-state ' + (ok === true ? 'ok' : ok === false ? 'bad' : 'off'),
    text }); // the LED before the word comes from the stylesheet
  const card = (title, st, rows, edit, flow) => el('section', { class: 'int-card' },
    el('header', {}, el('h3', { text: title }), st),
    el('dl', {}, rows.filter(Boolean).flatMap(([k, v]) => [el('dt', { text: k }), el('dd', {}, v)])),
    flow ? el('p', { class: 'int-flow' }, flow) : null,
    edit ? el('p', {}, el('a', { href: edit, text: 'Configure' })) : null);
  const cards = [];
  const exports = snapRes.log_exports || [];
  cards.push(card('Log export (syslog, CEF, JSON)', exports.length ? state(exports.every(e => e.connected && !e.last_error), `${exports.length} destinations`) : state(null, 'not configured'),
    exports.map(e => [e.name, `${e.connected ? 'connected' : 'not connected'} · ${e.sent} sent · last ${when(e.last_sent)}${e.last_error ? ' · ' + e.last_error : ''}`]),
    '#/log-exports', 'Firewall decisions, alerts and the audit log → the destinations'));
  const ipfix = snapRes.ipfix || {};
  cards.push(card('IPFIX / NetFlow', ipfix.enabled ? state(!ipfix.last_err, ipfix.dialed ? 'sending' : 'not connected') : state(null, 'off'),
    [['Collector', ipfix.endpoint || '–'], ['Last sent', when(ipfix.last_send)], ipfix.last_err ? ['Last error', ipfix.last_err] : null],
    '#/node-settings', 'Flow records of this node → the collector'));
  const agents = snmp.data || [];
  cards.push(card('SNMP', agents.length ? state(agents.some(a => a.enabled), `${agents.length} agents`) : state(null, 'not configured'),
    agents.map(a => [a.name, a.enabled ? 'enabled' : 'disabled']), '#/snmp-agents', 'Interface counters and state → the monitoring station (SNMPv3)'));
  cards.push(card('MaxMind GeoIP', state(null, 'moved'),
    [['Now', 'mmdb intelligence sources']], '#/data', 'Country and AS databases are external data sources: see External data'));
  const sentry = refSet(ns.sentry_credential) || !!ns.sentry_dsn;
  cards.push(card('Sentry', sentry ? state(true, 'configured') : state(null, 'off'), [['DSN', sentry ? 'in a credential (secret)' : '–']],
    '#/node-settings', 'Crashes and panics of this program → Sentry'));
  // Remote gateways (ADR 0046): guacd on the node, or an external Guacamole.
  const gws = (gateways.data || []).filter(g => g.enabled);
  cards.push(card('Remote gateways (Guacamole)', gws.length ? state(true, gws.map(g => g.mode).join(', ')) : state(null, 'not configured'),
    gws.length ? gws.map(g => [g.name, g.mode === 'managed' ? `guacd on ${g.listen || '127.0.0.1:4822'}${g.recording ? ', recorded' : ''}` : g.url]) : [['Sessions', 'network path only']],
    '#/remote-gateways', 'SSH and RDP sessions of access grants in the browser'));
  // The morning summary: what the Overview says, once a day; Send now
  // tries the settings.
  const sumWays = [(ns.summary_mail_to || []).length ? `mail to ${ns.summary_mail_to.length}` : '', ns.summary_webhook ? 'webhook' : ''].filter(Boolean);
  const sumCard = card('Morning summary', ns.summary_at && sumWays.length ? state(true, 'daily at ' + ns.summary_at) : state(null, 'off'),
    [['Sent by', sumWays.join(' and ') || '–'], ['Send at', ns.summary_at || '–']], '#/node-settings', 'What the Overview says, once a day → mail and webhook');
  if (sumWays.length && can(S.byKind.node_settings || { menu: 'settings/' }, 'write')) {
    const out = el('p', { class: 'subtle', role: 'status' });
    const send = el('button', { class: 'btn btn-sm', type: 'button', text: 'Send now', onclick: async () => {
      const r = await Feedback.busy(send, () => api('POST', '/summary/send'));
      if (!r) return;
      if (!r.ok) return fill(out, el('span', { class: 'err', text: problem(r, 'The summary could not be sent') }));
      const failed = (r.data.deliveries || []).filter(d => d.error);
      fill(out, failed.length ? el('span', { class: 'err', text: failed.map(d => `${d.via}: ${d.error}`).join('; ') }) : `Sent: ${r.data.subject}`);
    } });
    sumCard.append(el('p', {}, send), out);
  }
  cards.push(sumCard);
  cards.push(card('Intelligence sources', null, [['Sources', 'see Intelligence']], '#/intel-sources', 'Lists, countries, ASNs and services ← their publishers, kept on the node'));
  fill($('#cfg-main'), el('header', {}, el('h2', { text: 'Integrations' })),
    el('p', { class: 'muted', text: 'Where data goes out of the firewall and comes in. Changes go through the configuration like any other and are audited.' }),
    el('div', { class: 'int-grid' }, cards));
}

// serviceCatalogView lists the built-in service names, read-only.
async function serviceCatalogView() {
  const g = gen, main = $('#cfg-main');
  const stop = Feedback.later(main, 8);
  const r = await api('GET', '/services/catalog?registry=1');
  stop();
  if (g !== gen) return;
  if (!r.ok) return fill(main, Empty.failed(problem(r, 'The service names could not be read'), serviceCatalogView));
  const t = dataTable({
    id: 'service-catalog', url: '#/service-catalog', rowKey: s => `${s.source} ${s.proto} ${s.port} ${s.name}`,
    sort: [{ id: 'port', desc: false }], facets: ['source', 'proto'],
    // A built-in name is cloned into a service of the model, which then
    // names the port first and may be used and changed like any other.
    actions: S.byKind.service && can(S.byKind.service, 'write') ? s => [{ label: 'Make a service of it…', run: () => {
      const port = s.to && s.to !== s.port ? `${s.port}-${s.to}` : String(s.port);
      S.prefill = { kind: 'service', values: { name: s.name.toLowerCase().replace(/[^a-z0-9._-]+/g, '-').replace(/^-+|-+$/g, '') || `port-${port}`,
        protocol: s.proto, ports: [port], description: s.description || '' } };
      location.hash = '#/services/new';
    } }] : null,
    columns: [
      { key: 'name', label: 'Service' },
      { key: 'proto', label: 'Protocol', mono: true },
      { key: 'port', label: 'Port', type: 'port', text: s => s.to && s.to !== s.port ? `${s.port}-${s.to}` : String(s.port) },
      { key: 'source', label: 'From', text: s => s.source === 'iana' ? 'IANA' : 'Built in' },
      { key: 'description', label: 'Description', text: s => s.description || (s.encrypted ? 'encrypted' : '') },
    ],
  });
  fill(main, el('header', {}, el('h2', { text: 'Built-in services' })),
    el('p', { class: 'dim', text: 'The names the console gives ports in flows, talkers and logs. Built in: the protocols that carry most traffic, which service groups may name. IANA: the registry of service names and ports, which names the rest. A service you define comes first.' }),
    t.el, el('p', { class: 'dim', text: 'Source: ' + (r.headers?.get('Testudo-Source') || 'IANA') }));
  t.set(r.data || []);
}

// ---- list ----------------------------------------------------------------

const names = {};  // kind -> { id: name }
// loadNames reads the names of a kind, or of several ("host|host_group":
// a reference that takes either).
// loadObjects is a kind's objects for the ObjectPicker, kept for a few
// seconds so several pickers on one form ask once.
// They come from the kind's store (components/stores.js), which the model's
// change events invalidate.
async function kindObjects(kind) {
  const f = S.byKind[kind];
  if (!f) return [];
  const st = window.Testudo?.stores?.objects?.(f.plural);
  if (st) { try { return (await st.get(5000)) || []; } catch { return []; } }
  const r = await api('GET', '/' + f.plural);
  return r.data || [];
}
async function loadObjects(kind) {
  return (await kindObjects(kind)).map(o => ({ ...o, name: o.name || o.id }));
}
// pickerSource describes one kind as a source of an ObjectPicker: its
// title, icon, and the identifying value shown beside each name.
function pickerSource(kind) {
  const f = S.byKind[kind];
  const first = (o, ...keys) => { for (const k of keys) { const v = o[k]; if (Array.isArray(v) ? v.length : v) return Array.isArray(v) ? v.slice(0, 2).join(', ') + (v.length > 2 ? ` +${v.length - 2}` : '') : String(v); } return ''; };
  return { kind, title: LABEL[kind] || f?.title || kind, noun: lc(f?.title || kind), icon: kindIcon(kind),
    creatable: !!f && can(f, 'write'), load: () => loadObjects(kind),
    value: o => o.members ? `${o.members.length} ${o.members.length === 1 ? 'member' : 'members'}` : first(o, 'addresses', 'address', 'ports', 'entries', 'device', 'interfaces') };
}
// pickerSearch asks the server's search (GET /api/v1/search) for what was
// typed into an ObjectPicker.
async function pickerSearch(q, kinds) {
  const r = await api('GET', `/search?limit=20&sources=${encodeURIComponent(kinds.join(','))}&q=${encodeURIComponent(q)}`);
  return r.ok ? r.data : null;
}
// MERGED are rule fields that hold the same thing as objects and as typed
// values: one picker takes both (docs/design/components/ObjectPicker).
const MERGED = { source: ['source_nets', 'address'], destination: ['destination_nets', 'address'], port_aliases: ['ports', 'port'] };

async function loadNames(kind) {
  if (kind?.includes('|')) {
    const all = await Promise.all(kind.split('|').map(loadNames));
    return Object.assign({}, ...all);
  }
  // A kind the role may not read is not asked for: there is nothing to pick.
  if (!S.byKind[kind] || S.who?.may?.[kind]?.view === false) return {};
  names[kind] = Object.fromEntries((await kindObjects(kind)).map(o => [o.id, o.name]));
  return names[kind];
}

function show(field, v) {
  if (v == null || v === '') return '';
  if (field.widget === 'match-picker' && Array.isArray(v)) {
    const one = id => (field.ref || '').split('|').map(k => names[k]?.[id]).find(Boolean) || id.slice(0, 8);
    return v.map(m => m?.ref ? one(m.ref) : m?.literal || '').filter(Boolean).join(', ');
  }
  if (field.type === 'ref') {
    const one = id => field.ref.split('|').map(k => names[k]?.[id]).find(Boolean) || id.slice(0, 8);
    return Array.isArray(v) ? v.map(one).join(', ') : one(v);
  }
  if (field.enum && OPTION[v]) return OPTION[v];
  if (Array.isArray(v)) return field.type === 'object' ? `${v.length} entries` : v.join(', ');
  if (typeof v === 'object') return JSON.stringify(v);
  return String(v);
}

// SNAP_LIVE is what the kernel shows about an object, read from the newest
// live snapshot: the state column, the columns after it, and when a row is
// in trouble. The list repaints these columns as the snapshot moves.
const snapNow = () => window.Testudo.liveState() || {};
const kernelIface = o => (snapNow().ifaces || []).find(i => i.name === o.device);
const wgDevice = o => (snapNow().wireguard || []).find(d => d.name === o.device);
const wgPeerOf = o => { for (const d of snapNow().wireguard || []) for (const p of d.peers || []) if (p.public_key === o.public_key) return p; return null; };
const ipsecOf = o => (snapNow().ipsec || []).find(x => x.name === o.name);
const kernelRoute = o => (snapNow().routes || []).find(r => r.dst === o.destination || (r.dst === 'default' && /^(0\.0\.0\.0|::)\/0$/.test(o.destination || '')));
const SNAP_LIVE = {
  interface: {
    title: 'Link', live: o => { const i = kernelIface(o); return !i ? 'no such device here' : i.up ? 'up' : 'down'; },
    bad: o => o.enabled && !o.down && !kernelIface(o)?.up,
    extra: [
      { key: 'kernel_addrs', label: 'Addresses now', type: 'address', value: o => kernelIface(o)?.addrs || [], text: o => (kernelIface(o)?.addrs || []).join(', '), mono: true, truncate: 48 },
      { key: 'rx', label: 'Received', type: 'bytes', value: o => kernelIface(o)?.rx_bytes },
      { key: 'tx', label: 'Sent', type: 'bytes', value: o => kernelIface(o)?.tx_bytes },
      { key: 'errors', label: 'Errors', type: 'number', value: o => { const i = kernelIface(o); return i ? (i.rx_errors || 0) + (i.tx_errors || 0) : null; } },
    ],
  },
  wg_tunnel: {
    title: 'Running', live: o => { const d = wgDevice(o); if (!o.enabled) return 'disabled'; if (!d) return 'not running';
      const n = (d.peers || []).length, ok = (d.peers || []).filter(p => (p.severity || 'OK') === 'OK').length;
      return `${d.up ? 'up' : 'down'} · port ${d.listen_port} · ${ok} of ${n} peer${n === 1 ? '' : 's'} with a fresh handshake`; },
    bad: o => o.enabled && !wgDevice(o)?.up,
    extra: [
      { key: 'rx', label: 'Received', type: 'bytes', value: o => wgDevice(o)?.rx_bytes },
      { key: 'tx', label: 'Sent', type: 'bytes', value: o => wgDevice(o)?.tx_bytes },
      { key: 'errors', label: 'Errors', type: 'number', value: o => { const d = wgDevice(o); return d ? (d.rx_errors || 0) + (d.tx_errors || 0) : null; } },
    ],
  },
  wg_peer: {
    title: 'Handshake', live: o => { const p = wgPeerOf(o); return !p ? 'not on a running tunnel' : `${p.handshake || 'never'}${p.endpoint ? ' · from ' + p.endpoint : ''}${p.drift ? ' · ' + p.drift : ''}`; },
    bad: o => ['ERROR', 'CRITICAL'].includes(wgPeerOf(o)?.severity),
    extra: [
      { key: 'rx', label: 'Received', type: 'bytes', value: o => wgPeerOf(o)?.rx_bytes },
      { key: 'tx', label: 'Sent', type: 'bytes', value: o => wgPeerOf(o)?.tx_bytes },
      { key: 'trend', label: 'Sending', value: o => spark(wgPeerOf(o)?.tx_history), filter: false, mono: true },
    ],
  },
  ipsec_tunnel: {
    title: 'Tunnel', live: o => { const x = ipsecOf(o); if (!o.enabled) return 'disabled'; if (!x) return 'down';
      return `${x.state === 'ESTABLISHED' ? 'IKE established' : (x.state || 'down').toLowerCase()} · ${x.child_up ? 'tunnel up' : 'tunnel down'}${x.established ? ' · up ' + x.established + ' s' : ''}`; },
    bad: o => o.enabled && !ipsecOf(o)?.child_up,
    extra: [
      { key: 'rx', label: 'In', type: 'bytes', value: o => ipsecOf(o)?.bytes_in },
      { key: 'tx', label: 'Out', type: 'bytes', value: o => ipsecOf(o)?.bytes_out },
    ],
  },
  log_export: {
    title: 'Sending', live: o => { const x = (snapNow().log_exports || []).find(e => e.name === o.name); if (!o.enabled) return 'disabled'; if (!x) return 'not started';
      return `${x.connected ? 'connected' : 'not connected'} · ${Number(x.sent || 0).toLocaleString()} sent${x.dropped ? ' · ' + Number(x.dropped).toLocaleString() + ' dropped' : ''}${x.last_error ? ' · ' + x.last_error : ''}`; },
    bad: o => { const x = (snapNow().log_exports || []).find(e => e.name === o.name); return o.enabled && (!x?.connected || !!x?.dropped); },
  },
  route: {
    title: 'Applied', live: o => { if (!o.enabled) return 'disabled'; const r = kernelRoute(o); return r ? `installed${r.gateway ? ' via ' + r.gateway : ''}${r.iface ? ' on ' + r.iface : ''}` : 'not in the main table'; },
    bad: o => o.enabled && !kernelRoute(o) && !o.vrf,
  },
};

// spark draws a series as a line of block characters.
function spark(values) {
  const v = (values || []).filter(x => typeof x === 'number');
  if (!v.length) return '';
  const bars = '▁▂▃▄▅▆▇█', max = Math.max(...v) || 1;
  return v.map(x => bars[Math.min(7, Math.floor((x / max) * 7))]).join('');
}

// reviewChangeSet shows a change set's diff in the side sheet with Apply
// and Discard; done runs after it was applied.
async function reviewChangeSet(id, title, done) {
  const plan = await api('POST', '/plan', { changesets: [id] });
  const sh = Sheet.open({ label: title, onClose: () => {} });
  fill(sh.head, el('div', { class: 'sheet-title' }, el('h2', { text: title })));
  fill(sh.body, !plan.ok ? el('p', { class: 'err', text: problem(plan, 'The model refuses the change') })
    : [impactLine(plan.data.impact), ...(plan.data.changes || []).map(ch => el('section', { class: 'diff-one' }, el('h3', {}, `${ch.type} ${lc(S.byKind[ch.kind]?.title || ch.kind)} `, el('strong', { text: ch.name })),
      el('table', { class: 'cfg-table' }, el('tbody', {}, diffRows(ch.before, ch.after)))))]);
  fill(sh.foot,
    plan.ok ? el('button', { type: 'button', class: 'primary', text: 'Apply', onclick: async () => {
      const ap = await api('POST', '/apply', { changesets: [id], note: title });
      if (!ap.ok) return toast(problem(ap, 'The change was not applied'), 'err');
      afterWrite(ap); toast(`${title}: applied${keep()}`); Sheet.closeNow(); done?.();
    } }) : null,
    el('button', { type: 'button', text: 'Discard', onclick: async () => { await api('DELETE', '/changesets/' + id); Sheet.closeNow(); refreshDrafts(); } }));
}

// diffRows lists the fields an object changes, before and after.
function diffRows(before, after) {
  const fmt = v => v === undefined || v === null ? '' : typeof v === 'object' ? JSON.stringify(v) : String(v);
  const skip = new Set(['version', 'updated_at', 'updated_by', 'created_at', 'created_by']);
  const keys = [...new Set([...Object.keys(before || {}), ...Object.keys(after || {})])].filter(k => !skip.has(k));
  return keys.filter(k => fmt(before?.[k]) !== fmt(after?.[k])).map(k => el('tr', {}, el('th', { text: k }),
    el('td', { class: 'mono diff-old', text: fmt(before?.[k]) }), el('td', { class: 'mono diff-new', text: fmt(after?.[k]) })));
}

// ---- policy sets: their instances' rules follow them ---------------------

// syncPolicy asks for the changes that bring the rules of a policy set's
// instances (or one instance's) in line and shows them to review.
async function syncPolicy(plural, obj, done) {
  // A change that waits for confirmation holds every other write: the
  // rules follow once it is settled.
  const pending = await api('GET', '/apply');
  if (pending.data?.pending) {
    toast(`Confirm the change in the bar above; the rules of ${obj.name} follow then.`);
    document.addEventListener('testudo:settled', () => syncPolicy(plural, obj, done), { once: true });
    return;
  }
  const res = await api('POST', `/${plural}/${obj.id}/sync`);
  if (!res.ok) return toast(problem(res, `The rules of ${obj.name} could not be worked out`), 'err');
  if (!res.data.changeset) return toast(`The rules of ${obj.name} are as the set says.`);
  const per = (res.data.instances || []).map(i => `${i.name}: +${i.created} ~${i.updated} -${i.deleted}`).join('; ');
  reviewChangeSet(res.data.changeset, `Rules of ${obj.name} (${per})`, done);
}

// AFTER_SAVE runs after an object of a kind was saved: a policy set or an
// instance brings its rules along.
const AFTER_SAVE = {
  policy_set: (saved, done) => syncPolicy('policy-sets', saved, done),
  policy_set_instance: (saved, done) => syncPolicy('policy-set-instances', saved, done),
};

// ---- what changing a host, service or group does ----------------------

const OBJECT_KINDS = new Set(['host', 'host_group', 'service', 'service_group']);

// objectContent flattens a host, service or group into what rules match:
// addresses and names, or protocols and ports.
function objectContent(kind, o, all, seen = new Set()) {
  if (!o || seen.has(o.id)) return [];
  seen.add(o.id);
  const sub = id => { for (const k of ['host', 'host_group', 'service', 'service_group']) if (all[k][id]) return objectContent(k, all[k][id], all, seen); return []; };
  switch (kind) {
    case 'host': return [...(o.addresses || []), ...(o.fqdns || [])];
    case 'host_group': return (o.members || []).flatMap(sub);
    case 'service': {
      const protos = o.protocol === 'tcp+udp' ? ['tcp', 'udp'] : [o.protocol];
      return protos.flatMap(p => (o.ports || []).length ? o.ports.map(x => `${p} ${x}`) : [o.icmp_type ? `${p} ${o.icmp_type}` : p]);
    }
    case 'service_group': return [...(o.members || []).flatMap(sub), ...(o.catalog || [])];
  }
  return [];
}

// objectImpact shows, before a change to an object rules use, which rules
// use it and what they newly match or no longer match. It returns true
// when it stopped the save to show that.
async function objectImpact(form, obj, body, status, goOn) {
  const [refs, ...lists] = await Promise.all([api('GET', `/${form.plural}/${obj.id}/references?direction=used_by&depth=3`),
    ...['hosts', 'host-groups', 'services', 'service-groups'].map(p => api('GET', '/' + p))]);
  const users = (refs.data?.items || []).filter(x => !OBJECT_KINDS.has(x.kind) && x.how === 'direct');
  if (!users.length) return false;
  const all = {};
  ['host', 'host_group', 'service', 'service_group'].forEach((k, i) => { all[k] = Object.fromEntries((lists[i].data || []).map(o => [o.id, o])); });
  const before = new Set(objectContent(form.kind, obj, all));
  all[form.kind] = { ...all[form.kind], [obj.id]: { ...obj, ...body, id: obj.id } };
  const after = new Set(objectContent(form.kind, all[form.kind][obj.id], all));
  const added = [...after].filter(x => !before.has(x)), removed = [...before].filter(x => !after.has(x));
  if (!added.length && !removed.length) return false;
  const seen = new Set();
  const uniqUsers = users.filter(u => !seen.has(u.id) && seen.add(u.id));
  fill(status, el('div', { class: 'cfg-planned impact-box' },
    el('p', {}, `Changing ${obj.name} changes what ${uniqUsers.length} ${uniqUsers.length === 1 ? 'object matches' : 'objects match'}: `,
      uniqUsers.map((u, i) => [i ? ', ' : '', pill(u.kind, u.id, u.name)])),
    added.length ? el('p', {}, el('strong', { text: 'Newly matched: ' }), el('span', { class: 'mono diff-new', text: added.join(', ') })) : null,
    removed.length ? el('p', {}, el('strong', { text: 'No longer matched: ' }), el('span', { class: 'mono diff-old', text: removed.join(', ') })) : null,
    el('button', { type: 'button', class: 'primary', text: 'Apply anyway', onclick: goOn })));
  status.scrollIntoView?.({ block: 'nearest' });
  return true;
}

// serviceTemplates offers the console's service group templates
// (templates.json); one is copied into the model as ordinary services and a
// group, in one change, reusing services of the same name. Nothing updates
// them afterwards.
async function serviceTemplates(anchor, done) {
  let tpl;
  try { tpl = await (await fetch('/static/templates.json')).json(); } catch { return toast('The templates could not be read.', 'err'); }
  popup(anchor, (tpl.service_groups || []).map(t => ({ label: t.title, hint: t.description, run: () => applyTemplate(t, done) })), { label: 'Service group templates' });
}

async function applyTemplate(t, done) {
  const [svcs, groups] = await Promise.all([api('GET', '/services'), api('GET', '/service-groups')]);
  const free = base => { let n = base; for (let i = 2; (groups.data || []).some(g => g.name === n); i++) n = `${base}-${i}`; return n; };
  const cs = await api('POST', '/changesets', { name: 'template: ' + t.title });
  if (!cs.ok) return toast(problem(cs, 'The change could not be started'), 'err');
  const q = `?changeset=${cs.data.id}`;
  const members = [];
  for (const sv of t.services) {
    const have = (svcs.data || []).find(x => x.name === sv.name);
    if (have) { members.push(have.id); continue; }
    // The IDs are made here: the group refers to services of the same
    // change set before they exist.
    const id = uuid();
    const res = await api('POST', '/services' + q, { id, ...sv, labels: { template: t.name } });
    if (!res.ok) { await api('DELETE', '/changesets/' + cs.data.id); return toast(problem(res, `${sv.name} could not be made`), 'err'); }
    members.push(id);
  }
  const g = await api('POST', '/service-groups' + q, { id: uuid(), name: free(t.name), description: t.description, members, labels: { template: t.name } });
  if (!g.ok) { await api('DELETE', '/changesets/' + cs.data.id); return toast(problem(g, `${t.title} could not be made`), 'err'); }
  const ap = await api('POST', '/apply', { changesets: [cs.data.id], note: 'template: ' + t.title });
  if (!ap.ok) return toast(problem(ap, `${t.title} was not applied`), 'err');
  afterWrite(ap);
  toast(`${t.title}: ${members.length} services in one group${keep()}`);
  done?.();
}

// discovered lists this node's network devices that no interface object
// names, each with Adopt: an object that only names the device, so
// nothing on the device changes until it is given addresses or a zone.
function unmanagedTunnels(rows) {
  const known = new Set(rows.map(o => o.device));
  const devs = (snapNow().wireguard || []).filter(d => !known.has(d.name));
  return devs.length ? el('p', { class: 'discovered' }, el('span', { class: 'dim', text: 'Running on this node, not in the model: ' }),
    devs.map(d => el('span', { class: 'disc-dev' }, el('span', { class: 'mono', text: d.name }), el('span', { class: 'dim', text: ` port ${d.listen_port}, ${(d.peers || []).length} peers` })))) : null;
}

function discovered(form, rows, nodeID, reload) {
  const known = new Set(rows.map(o => o.device));
  const devs = (snapNow().ifaces || []).filter(i => i.name !== 'lo' && !known.has(i.name));
  if (!devs.length) return null;
  const adopt = async i => {
    if (!nodeID) return toast('This node is not in the model yet; add it under Cluster & HA, then adopt its devices.', 'err');
    const res = await api('POST', '/interfaces', { name: i.name, scope: 'node:' + nodeID, enabled: true, down: !i.up, device: i.name });
    if (!res.ok) return toast(problem(res, `${i.name} could not be adopted`), 'err');
    afterWrite(res);
    toast(`${i.name} adopted; give it a zone and addresses when it should carry traffic.`);
    reload(res.data?.id);
  };
  return el('p', { class: 'discovered' }, el('span', { class: 'dim', text: 'On this node, not in the model: ' }),
    devs.map(i => el('span', { class: 'disc-dev' }, el('span', { class: 'mono', text: i.name }), el('span', { class: 'dim', text: i.up ? ' up' : ' down' }),
      can(form, 'write') ? el('button', { type: 'button', text: 'Adopt', title: `Make ${i.name} an interface object; nothing on it changes`, onclick: () => adopt(i) }) : null)));
}

async function listView(form) {
  if (form.kind === 'filter_rule' && typeof ruleTable === 'function') return ruleTable(form);
  const main = $('#cfg-main');
  const g = gen;
  // The same list again keeps its rows, marked, until the answer is
  // there; another kind's list shows a skeleton after 300 ms.
  const stop = S.list?.plural === form.plural && S.list.el?.isConnected ? Feedback.updating(S.list.el) : Feedback.later(main, 8);
  // A credential's list says what it is and whether it works; the fields
  // of other types would be empty columns.
  const cols = form.kind === 'credential' ? form.fields.filter(f => f.name === 'type' || f.name === 'expires')
    : form.fields.filter(f => !f.group?.match(/^(Meta|Scope)$/) && f.name !== 'description').slice(0, 5);
  await Promise.all([...new Set(cols.filter(c => c.type === 'ref').map(c => c.ref))].map(loadNames));
  // At most LIST_LIMIT objects come at once; a kind with more is filtered
  // and sorted by the server (the table's remote mode).
  const LIST_LIMIT = 2000;
  // The page of objects comes from the kind's list store (D4), which
  // change events invalidate; a list shown again within 30 s without a
  // change is drawn from it at once.
  const fromStore = async () => {
    const st = window.Testudo?.stores?.list?.(form.plural, LIST_LIMIT);
    if (!st) return api('GET', `/${form.plural}?with=used_by&limit=${LIST_LIMIT}`);
    const v = await st.get(30000);
    if (st.meta.error) return { ok: false, status: st.meta.status, data: { message: st.meta.error }, headers: new Headers() };
    return { ok: true, status: 200, data: v.rows, headers: new Headers({ 'Testudo-Total': String(v.total) }) };
  };
  const [r, rt, hintsRes, credRes, enfRes] = await Promise.all([fromStore(), api('GET', '/runtime'),
    form.kind === 'lb_service' ? api('GET', '/lb/firewall-hints') : null, form.kind === 'credential' ? api('GET', '/credentials/status') : null,
    api('GET', `/enforcement?kind=${form.kind}`)]);
  stop();
  const enf = enfRes?.ok ? enfRes.data : null;
  const credTests = credRes?.data || {};
  if (g !== gen) return;
  const lb = rt.data?.load_balancer || {}, certs = rt.data?.certificates || {};
  const hints = Object.fromEntries((hintsRes?.data || []).map(h => [h.service, h]));
  // Health of a pool's backends: the proxy reports its own, the kernel
  // path is checked by this program.
  const poolDown = o => (o.backends || []).filter(b => lb.pools?.[o.id]?.backends?.[b.address] === 'DOWN' || lb.backends?.[b.address]?.down);
  // What the running system says about these objects: traffic matched per
  // rule, and how fresh a run-time alias is.
  const counters = rt.data?.counters, feeds = rt.data?.aliases || {};
  const gwHealth = rt.data?.routing?.gateways || {}, sessions = rt.data?.routing?.bgp;
  const live = o => {
    if (form.kind === 'alias') {
      const st = feeds[o.id];
      return !st ? '' : st.error ? `${st.entries} entries · ${st.error}` : `${st.entries} entries · ${new Date(st.refreshed).toLocaleTimeString()}`;
    }
    if (form.kind === 'host_group' || form.kind === 'service_group') {
      const n = (o.members || []).length + (o.catalog || []).length;
      return n ? `${n} member${n === 1 ? '' : 's'}${o.used_by ? '' : ' · used by nothing'}` : 'empty: it matches nothing';
    }
    if (form.kind === 'host') {
      // A host with DNS names: what they resolve to now.
      if (!(o.fqdns || []).length) return '';
      const st = rt.data?.host_names?.[o.id];
      if (!st) return 'not resolved yet';
      const when = st.resolved ? ' · ' + new Date(st.resolved).toLocaleTimeString([], { hourCycle: 'h23' }) : '';
      return `${(st.addresses || []).join(', ') || 'no address'}${when}${st.error ? ' · ' + st.error : ''}`;
    }
    if (form.kind === 'xdp_filter') {
      const st = rt.data?.xdp;
      if (!o.enabled) return 'disabled';
      if (!st) return 'not running';
      const on = (o.interfaces || []).map(i => st.interfaces?.[i] ? `${i} (${st.interfaces[i]})` : `${i} (not attached)`);
      const why = Object.entries(st.drops || {}).filter(([, n]) => n).map(([k, n]) => `${n.toLocaleString()} ${{ lists: 'listed', ports: 'by port', syn: 'over the rate' }[k] || k}`);
      const what = [`${st.networks.toLocaleString()} networks`];
      if (st.ports) what.push(`${st.ports.toLocaleString()} ports`);
      if (st.syn_rate) what.push(`${st.syn_rate.toLocaleString()} SYN/s a source`);
      return `${on.join(', ')} · ${what.join(' · ')} · ${st.dropped.toLocaleString()} dropped${why.length ? ' (' + why.join(', ') + ')' : ''}`;
    }
    if (form.kind === 'ips_rule_source') {
      const st = (rt.data?.ips_rules || []).find(x => x.id === o.id);
      return !st ? (o.enabled ? 'not fetched yet' : 'disabled') : `${st.rules.toLocaleString()} rules${st.updated ? ' · ' + new Date(st.updated).toLocaleString() : ''}${st.error ? ' · ' + st.error : ''}`;
    }
    if (form.kind === 'intel_source') {
      const st = rt.data?.intel?.[o.id];
      return !st ? (o.enabled ? 'not fetched yet' : 'disabled') : `${st.records.toLocaleString()} records${st.updated ? ' · ' + new Date(st.updated).toLocaleString() : ''}${st.error ? ' · ' + st.error : ''}`;
    }
    if (form.kind === 'gateway') {
      const st = gwHealth[o.id];
      return !st ? (o.monitor ? 'not probed yet' : 'not monitored') : st.error ? `unknown · ${st.error}` : `${st.down ? 'down' : 'up'} since ${new Date(st.since).toLocaleTimeString()}`;
    }
    if (form.kind === 'bgp_neighbor') {
      const b = sessions?.[o.address];
      return !sessions ? 'the routing service is not running' : !b ? 'not applied by the routing service' : `${b.state || 'unknown'} · ${b.received ?? 0} prefixes`;
    }
    if (form.kind === 'lb_backend_pool') {
      const st = lb.pools?.[o.id], down = poolDown(o), n = (o.backends || []).length;
      const health = down.length ? `${down.length} of ${n} down (${down.map(b => b.address).join(', ')})` : `${n} backend${n === 1 ? '' : 's'}`;
      return st ? `${health} · ${st.requests.toLocaleString()} requests · ${st.errors.toLocaleString()} errors · ${st.avg_ms.toFixed(1)} ms` : health;
    }
    if (form.kind === 'lb_service') {
      if (!o.enabled) return 'disabled';
      if (o.mode === 'kernel') { const c = counters?.[o.id]; return c ? `packet filter · ${c.packets.toLocaleString()} connections` : 'packet filter'; }
      const h = hints[o.id];
      return `proxy ${lb.process || 'unknown'}${h && !h.covered ? ' · no filter rule lets clients in' : ''}`;
    }
    if (form.kind === 'credential') return credState(o, credTests[o.id], rt.data?.credentials?.[o.id]?.last_used).text;
    if (form.kind === 'dynamic_dns') return ddnsState(o, rt.data?.dynamic_dns?.[o.id]).text;
    if (form.kind === 'certificate') {
      const st = certs[o.id];
      if (o.source === 'acme') return o.staging ? "Let's Encrypt staging · renewed automatically" : "Let's Encrypt · renewed automatically";
      return !st ? '' : st.error ? st.error : st.days_left < 0 ? `expired ${new Date(st.not_after).toLocaleDateString()}`
        : `${st.days_left} days left (${new Date(st.not_after).toLocaleDateString()})`;
    }
    const c = counters?.[o.id];
    return c ? `${c.packets.toLocaleString()} pkts` : '';
  };
  const liveTitle = { host: 'Resolves to', host_group: 'Members', service_group: 'Members', xdp_filter: 'State', intel_source: 'Records', ips_rule_source: 'Rules', alias: 'Content', gateway: 'Health', bgp_neighbor: 'Session', lb_backend_pool: 'State', lb_service: 'State', certificate: 'Expiry', credential: 'State', dynamic_dns: 'Published' }[form.kind] || 'Matched';
  const bad = o => feeds[o.id]?.error || rt.data?.host_names?.[o.id]?.error
    || ((form.kind === 'host_group' || form.kind === 'service_group') && !(o.members || []).length && !(o.catalog || []).length) || rt.data?.intel?.[o.id]?.error || gwHealth[o.id]?.down || (form.kind === 'bgp_neighbor' && sessions && sessions[o.address]?.state !== 'Established')
    || (form.kind === 'lb_backend_pool' && poolDown(o).length) || (form.kind === 'lb_service' && o.enabled && o.mode === 'proxy' && (lb.process !== 'running' || hints[o.id]?.covered === false))
    || (form.kind === 'certificate' && (certs[o.id]?.error || certs[o.id]?.days_left < 14))
    || (form.kind === 'credential' && credState(o, credTests[o.id], rt.data?.credentials?.[o.id]?.last_used).bad)
    || (form.kind === 'dynamic_dns' && ddnsState(o, rt.data?.dynamic_dns?.[o.id]).bad);
  const showLiveCol = form.kind === 'host' || form.kind === 'host_group' || form.kind === 'service_group' || form.kind === 'xdp_filter' || form.kind === 'intel_source' || form.kind === 'ips_rule_source' || (form.kind === 'alias' && Object.keys(feeds).length) || (counters && (form.kind === 'filter_rule' || form.kind === 'nat_rule'))
    || (rt.data?.routing && (form.kind === 'gateway' || form.kind === 'bgp_neighbor'))
    || (rt.data?.load_balancer && (form.kind === 'lb_backend_pool' || form.kind === 'lb_service')) || form.kind === 'certificate' || form.kind === 'credential' || form.kind === 'dynamic_dns';
  // Services no filter rule lets clients reach. The rule is proposed; it
  // is created only when someone asks for it, and then like any other.
  const closed = Object.values(hints).filter(h => !h.covered && h.rule);
  const fr = S.byKind.filter_rule;
  const openUp = closed.length && fr && can(fr, 'write') ? el('div', { class: 'cfg-planned' },
    el('p', { text: `No filter rule lets clients reach: ${closed.map(h => h.name).join(', ')}. With a default-deny policy these services are not reachable.` }),
    closed.map(h => el('button', { type: 'button', text: `Create rule "${h.rule.name}" (${(h.rule.services || []).map(m => m.literal || '').filter(Boolean).map(p => `${p}/${String(h.rule.protocol).toUpperCase()}`).join(', ')})`, onclick: async () => {
      const res = await api('POST', '/filter-rules', h.rule);
      if (!res.ok) return toast(problem(res, 'The rule could not be created'), 'err');
      afterWrite(res); toast('Rule created'); listView(form);
    } }))) : closed.length ? el('p', { class: 'cfg-planned', text: `No filter rule lets clients reach: ${closed.map(h => h.name).join(', ')}.` }) : null;
  const caLink = form.kind === 'certificate' ? el('p', { class: 'dim' }, el('a', { href: '/api/v1/pki/ca', download: 'testudo-ca.pem', text: 'Download the local authority\'s certificate' }),
    el('span', { text: ' for clients that should trust certificates issued here.' })) : null;
  const intelBox = form.kind === 'intel_source' ? await intelPanel(form, r.data || []) : null;
  const title = LABEL[form.kind] || form.title;
  const writable = can(form, 'write');
  // Kinds whose state the live snapshot carries (SNAP_LIVE).
  const sl = SNAP_LIVE[form.kind];
  const rights = rightsOf(form);
  const create = SYSTEM_MADE.has(form.kind) ? null
    : rights.create ? { label: `Create ${lc(form.title)}`, run: () => { location.hash = `#/${form.plural}/new`; } }
    : rights.view ? { label: `Create ${lc(form.title)}`, disabled: missing(form, 'create') } : null;
  const t = dataTable({
    id: form.kind, url: '#/' + form.plural, columns: listColumns(cols, sl || (showLiveCol ? { title: liveTitle, live, bad } : null), r.data || [], enf?.objects),
    href: o => `#/${form.plural}/${o.id}`, sort: [{ id: 'name', desc: false }],
    facets: cols.filter(c => c.enum || c.type === 'ref' || c.type === 'boolean').map(c => c.name).concat('scope').slice(0, 3),
    rowClass: o => (sl ? sl.bad(o) : bad(o)) ? 'bad' : '',
    create,
    empty: { key: 'objects.list', run: create?.run, vars: { kind: lc(title), one: lc(form.title),
      help: writable ? Empty.purpose(form.kind) : 'Your role may read them but not create them.' } },
    actions: o => [
      { label: 'Open', run: () => openPanel(o.id) },
      { label: 'Open full page', run: () => { location.hash = `#/${form.plural}/${o.id}`; } },
      { label: 'Copy ID', run: () => copyText(o.id) },
      rights.delete ? { label: 'Delete…', danger: true, run: () => openPanel(o.id, 'delete') }
        : { label: 'Delete…', danger: true, disabled: true, title: missing(form, 'delete') },
    ].filter(Boolean),
    bulk: rights.delete ? [{ label: 'Delete…', danger: true, run: rows => bulkDelete(form, rows) }] : null,
    onOpen: o => openPanel(o.id),
    remote: Number(r.headers?.get('Testudo-Total') || 0) > LIST_LIMIT ? async (q, sort) => {
      const qs = new URLSearchParams({ with: 'used_by', limit: String(LIST_LIMIT), q, sort: sort.map(x => (x.desc ? '-' : '') + x.id).join(',') });
      const res = await api('GET', `/${form.plural}?${qs}`);
      if (!res.ok) { toast(problem(res, `The ${lc(title)} could not be filtered`), 'err'); return null; }
      return { rows: res.data || [], total: Number(res.headers.get('Testudo-Total') || 0) };
    } : null,
  });
  // Primary–detail: the object opens in the side sheet over the list, which
  // keeps its width, scroll, filter and selection. The address says which
  // (?open=<id>); j and k move to the next and previous row.
  const layout = el('div', { class: 'pd' }, t.el);
  const sheetClosed = () => { t.open(''); S.editing = null; S.dirty = null; S.sheetObj = null; };
  async function openPanel(id, then) {
    if (!id) { if (Sheet.isOpen()) Sheet.closeNow(); else sheetClosed(); return; }
    const res = await api('GET', `/${form.plural}/${id}`);
    if (!res.ok) { toast(res.data?.message || `${form.title} ${id} no longer exists.`, 'err'); return openPanel(''); }
    if (hashParts().query.get('open') !== id) {
      const [path, search = ''] = location.hash.split('?');
      const q = new URLSearchParams(search);
      q.set('open', id);
      history.pushState(null, '', path + '?' + q.toString().replace(/\+/g, '%20'));
    }
    t.open(id);
    S.sheetObj = { kind: form.kind, id, open: openPanel };
    const sh = Sheet.open({ label: `${form.title} ${res.data.name || ''}`, onClose: sheetClosed, back: t.link(id),
      kind: form.title, icon: kindIcon(form.kind), position: t.position?.(id), pageHref: `#/${form.plural}/${id}`,
      step: d => { const n = t.next(id, d); if (n) openPanel(n.id); } });
    const view = await editView(form, res.data, null, { sheet: sh, close: () => Sheet.close(), closeNow: () => Sheet.closeNow(), reload: () => listView(form) });
    if (then === 'delete') view?.remove?.();
    // A policy set and its placements bring their rules along on demand,
    // and a placement can let go of its set.
    if (writable && form.kind === 'policy_set') {
      sh.overflow([{ label: 'Sync every placement', icon: 'refresh-cw', run: () => syncPolicy('policy-sets', res.data, () => listView(form)) }]);
    }
    if (writable && form.kind === 'policy_set_instance') {
      sh.overflow([{ label: 'Sync its rules', icon: 'refresh-cw', run: () => syncPolicy('policy-set-instances', res.data, () => listView(form)) },
        { label: 'Detach', icon: 'x', run: async () => {
          const d = await api('POST', `/policy-set-instances/${res.data.id}/detach`);
          if (!d.ok) return toast(problem(d, `${res.data.name} could not be detached`), 'err');
          reviewChangeSet(d.data.changeset, `Detach ${res.data.name}`, () => listView(form));
        } }]);
    }
  }
  // refresh sets the rows again after a change made elsewhere: the
  // filter, sort, scroll, focus and open row stay, and changed rows are
  // marked for two seconds (ADR UI state U2.5, QU2).
  const refresh = async () => {
    const again = await fromStore();
    if (!layout.isConnected || !again.ok) return;
    t.set(again.data || [], Number(again.headers?.get('Testudo-Total') || (again.data || []).length), { flash: true });
  };
  S.list = { plural: form.plural, open: openPanel, el: layout, shows: t.shows, refresh };
  // Live columns follow the snapshot, at most every two seconds.
  if (sl) {
    let timer = null;
    const off = window.Testudo.onLive(() => {
      if (!layout.isConnected) return off();
      timer ||= setTimeout(() => { timer = null; t.repaint(); }, 2000);
    });
  }
  // Service groups can start from a template of the console's.
  const fromTemplate = form.kind === 'service_group' && writable ? el('button', { type: 'button', text: 'From a template…',
    onclick: ev => serviceTemplates(ev.currentTarget, () => listView(form)) }) : null;
  const disc = form.kind === 'interface' ? discovered(form, r.data || [], rt.data?.node_id, id => { if (id) S.reopen = id; listView(form); })
    : form.kind === 'wg_tunnel' ? unmanagedTunnels(r.data || []) : null;
  fill(main,
    el('header', {}, el('h2', { text: title }), fromTemplate, wizardButtons(form.kind, writable)),
    enforcedNote(enf?.kinds?.[form.kind]),
    openUp, caLink, intelBox, disc, layout);
  if (!r.ok) t.error(r.data?.message || `The ${lc(title)} could not be loaded (HTTP ${r.status}).`, () => listView(form), r.status);
  else t.set(r.data || [], Number(r.headers?.get('Testudo-Total') || (r.data || []).length));
  const want = S.reopen || hashParts().query.get('open');
  S.reopen = null;
  if (want) openPanel(want);
}

// listColumns says which columns a kind's list shows: the name, the first
// fields that say what the object is, its state in the running system,
// what uses it, and when it changed. Scope and version are there for whoever
// wants them, hidden at first.
function listColumns(fields, live, rows, enforced) {
  const typeOf = f => {
    const rules = (f.rules || []).map(String);
    if (rules.some(x => /cidr|iprange|hostorip|hostport/.test(x))) return 'address';
    if (rules.includes('portrange')) return 'port';
    if (f.type === 'integer' || f.type === 'number') return 'number';
    if (f.type === 'datetime') return 'time';
    if (f.enum || f.type === 'ref' || f.type === 'boolean') return 'exact';
    return 'text';
  };
  const usedKnown = rows.some(o => o.used_by !== undefined);
  return [
    { key: 'name', label: 'Name' },
    ...fields.filter(f => f.name !== 'name').slice(0, 4).map(f => ({
      key: f.name, label: f.label, type: typeOf(f), value: o => o[f.name],
      text: o => f.type === 'boolean' ? (o[f.name] ? 'yes' : 'no') : show(f, o[f.name]),
      mono: typeOf(f) === 'address' || typeOf(f) === 'port', truncate: 48,
    })),
    live ? { key: 'state', label: live.title, value: o => live.live(o), filter: false } : null,
    // Whether the engine applies it (ADR 0013); shown when some row is not.
    enforced ? { key: 'enforced', label: 'Applied', type: 'exact', value: o => enforced[o.id]?.state || '',
      text: o => ENF_TEXT[enforced[o.id]?.state] ?? '', hidden: rows.every(o => !enforced[o.id] || enforced[o.id].state === 'applied'), aliases: ['applied'] } : null,
    ...(live?.extra || []),
    usedKnown ? { key: 'used_by', label: 'Used by', type: 'number', value: o => o.used_by,
      text: o => o.used_by ? `${o.used_by} ${o.used_by === 1 ? 'object' : 'objects'}` : 'unused', aliases: ['used'] } : null,
    { key: 'updated_at', label: 'Changed', type: 'time', aliases: ['changed'] },
    { key: 'updated_by', label: 'Changed by', type: 'exact', hidden: true, aliases: ['by'] },
    { key: 'scope', label: 'Scope', type: 'exact', hidden: true },
    { key: 'version', label: 'Version', type: 'number', hidden: true },
    { key: 'id', label: 'ID', type: 'exact', hidden: true, mono: true, copy: true, truncate: 13 },
  ].filter(Boolean);
}

// bulkDelete removes several objects as one change: a change set holds the
// deletions, then it is applied, so one confirmation keeps or undoes all.
async function bulkDelete(form, rows) {
  const n = rows.length, what = `${n} ${n === 1 ? lc(form.title) : lc(LABEL[form.kind] || form.title)}`;
  const anchor = document.querySelector('.dt-bulk .danger') || document.body;
  popup(anchor, [
    { label: `Delete ${what}`, danger: true, run: async () => {
      const cs = await api('POST', '/changesets', { name: `delete ${what}` });
      if (!cs.ok) return toast(cs.data?.message || `No change set could be made (HTTP ${cs.status}).`, 'err');
      const failed = [];
      for (const o of rows) {
        const d = await api('DELETE', `/${form.plural}/${o.id}?changeset=${cs.data.id}`, undefined, { 'If-Match': `"${o.version}"` });
        if (!d.ok) failed.push(`${o.name}: ${d.data?.message || 'HTTP ' + d.status}`);
      }
      if (failed.length) {
        await api('DELETE', '/changesets/' + cs.data.id);
        return toast(`Nothing was deleted. ${failed.join('; ')}`, 'err');
      }
      const ap = await api('POST', '/apply', { changesets: [cs.data.id], note: `delete ${what}` });
      if (!ap.ok) { await api('DELETE', '/changesets/' + cs.data.id); return toast(`Nothing was deleted: ${ap.data?.message || 'HTTP ' + ap.status}`, 'err'); }
      afterWrite(ap);
      toast(`Deleted ${what}${keep()}`);
      listView(form);
    } },
    { label: 'Cancel', run() {} },
  ], { label: 'Delete' });
}

// intelPanel: what the records say about an address or a name, and the
// well-known sources to add. Everything is answered from the node's own
// store; adding a source is an ordinary model change.
async function intelPanel(form, have) {
  const cat = await api('GET', '/intel/catalog');
  const out = el('div', { class: 'intel-out', 'aria-live': 'polite' });
  const q = el('input', { type: 'text', placeholder: 'Address or DNS name, e.g. 1.1.1.1 or example.com', 'aria-label': 'Address or DNS name' });
  // The answer as a result: where it is, what it is, what the lists say,
  // and where it shows in this firewall's traffic.
  // The lookup is its own page now (ADR 0032, E9): it says which source
  // answered each fact and which lists were checked.
  const look = () => {
    const term = q.value.trim();
    if (!term) return q.focus();
    location.hash = '#/data/lookup?q=' + encodeURIComponent(term);
  };
  q.addEventListener('keydown', ev => { if (ev.key === 'Enter') look(); });
  const known = new Set(have.map(o => o.url));
  const offer = (cat.data?.sources || []).filter(e => !known.has(e.url));
  const creds = can(form, 'write') && offer.some(e => e.key) ? ((await api('GET', '/credentials')).data || []) : [];
  // A source that needs a key is made with its credential in one change:
  // it never exists without the key, and is enabled from the start.
  const add = async (e, key) => {
    // A source with terms of use is added only once they are confirmed
    // (PeeringDB: operational use only, never passed on).
    if (e.terms && !await Feedback.confirm({ title: `The terms of ${e.name}`, body: e.terms, confirmLabel: 'Confirm and add' })) return;
    const body = { id: uuid(), name: e.name, enabled: true, importer: e.importer, url: e.url, license: e.license };
    if (e.refresh) body.refresh = e.refresh;
    if (e.category) body.category = e.category;
    if (e.service) body.service = e.service;
    if (e.confidence) body.confidence = e.confidence;
    const cs = await api('POST', '/changesets', { name: 'source: ' + e.name });
    if (!cs.ok) return toast(problem(cs, 'The change could not be started'), 'err');
    const q = `?changeset=${cs.data.id}`;
    const drop = async (r, what) => { await api('DELETE', '/changesets/' + cs.data.id); toast(problem(r, what), 'err'); };
    if (key?.existing) body.credential = key.existing;
    else if (key) {
      let name = e.name + '-key';
      for (let i = 2; creds.some(c => c.name === name); i++) name = `${e.name}-key-${i}`;
      const credId = uuid();
      const c = await api('POST', '/credentials' + q, { id: credId, name, type: e.key.type, username: key.user || undefined, value: key.value,
        description: `The ${lc(e.key.value)} of ${e.name}.` });
      if (!c.ok) return drop(c, 'The credential could not be made');
      body.credential = credId;
    }
    const res = await api('POST', '/' + form.plural + q, body);
    if (!res.ok) return drop(res, 'The source could not be added');
    const ap = await api('POST', '/apply', { changesets: [cs.data.id], note: 'source: ' + e.name });
    if (!ap.ok) return drop(ap, 'The source was not added');
    afterWrite(ap);
    toast(key ? `${e.name} added with its ${lc(e.key.value)}${keep()}` : `${e.name} added`);
    listView(form);
  };
  // The key a source asks for: an existing credential of its type, or a
  // new one entered here.
  const keyForm = (e, row) => {
    const fit = creds.filter(c => c.type === e.key.type && c.value_set);
    const pick = fit.length ? el('select', {}, el('option', { value: '', text: 'a new credential' }), fit.map(c => el('option', { value: c.id, text: c.name }))) : null;
    const user = e.key.user ? el('input', { type: 'text', autocomplete: 'off', 'aria-label': e.key.user }) : null;
    const value = el('input', { type: 'password', autocomplete: 'new-password', 'aria-label': e.key.value });
    const fresh = el('div', { class: 'key-new' },
      user ? el('label', { class: 'cfg-field' }, el('span', { class: 'lbl', text: e.key.user }), user) : null,
      el('label', { class: 'cfg-field' }, el('span', { class: 'lbl', text: e.key.value }), value));
    pick?.addEventListener('change', () => { fresh.hidden = !!pick.value; });
    const go = el('button', { type: 'button', class: 'primary', text: 'Add', onclick: () => {
      if (pick?.value) return add(e, { existing: pick.value });
      if (!value.value || (user && !user.value)) return toast(`${e.name} needs ${e.token}`, 'err');
      add(e, { user: user?.value.trim(), value: value.value.trim() });
    } });
    row.after(el('tr', { class: 'key-row' }, el('td', { colspan: 4 },
      el('p', { class: 'dim' }, `${e.name} needs ${e.token}. `, e.key.where ? el('a', { href: e.key.where, target: '_blank', rel: 'noopener', text: 'Where to get it' }) : null),
      pick ? el('label', { class: 'cfg-field' }, el('span', { class: 'lbl', text: 'Use' }), pick) : null, fresh,
      el('div', { class: 'actions' }, go, el('button', { type: 'button', text: 'Cancel', onclick: ev => ev.currentTarget.closest('tr').remove() })))));
    (user || value).focus();
  };
  return el('div', { class: 'cfg-intel' },
    el('p', { class: 'dim', text: 'Countries, autonomous systems, service ranges and threat lists in one record format, kept on this node and refreshed at each source\'s pace. Aliases of type intel select from them (country:DE, asn:3320, service:aws&region:eu-central-1, category:c2).' }),
    el('div', { class: 'form-row' }, q, el('button', { type: 'button', text: 'Look up', onclick: look })), out,
    can(form, 'write') && offer.length ? el('details', {},
      el('summary', { text: `Add a well-known source (${offer.length})` }),
      el('table', { class: 'cfg-table' }, el('tbody', {}, offer.map(e => el('tr', {},
        el('td', { text: e.name }), el('td', { text: e.category || e.service || e.importer }),
        el('td', { class: 'dim', text: e.license + (e.token ? ' · needs ' + e.token : '') }),
        el('td', {}, el('button', { type: 'button', text: e.key ? 'Add…' : 'Add', onclick: ev => {
          const tr = ev.currentTarget.closest('tr');
          if (!e.key) return add(e);
          if (!tr.nextElementSibling?.classList.contains('key-row')) keyForm(e, tr);
        } }))))))) : null);
}

// ---- form ----------------------------------------------------------------

// Each widget returns { node, get(), mark(msg) }.
// listSpec is how a typed list field's values are shown and checked
// (ADR P1): the value type and the server's per-value rule; an alias's
// entries follow the alias's type.
const ALIAS_LIST = { host: ['address', 'cidr_or_ip'], network: ['address', 'cidr_or_ip'], port: ['port-range', 'portrange'],
  geoip: ['country', 'country'], identity: ['text', ''], intel: ['text', ''], url_table: ['text', ''] };
function listSpec(field, ctx) {
  if (field.list_type === 'alias') {
    const [type, rule] = ALIAS_LIST[ctx.aliasType] || ['text', ''];
    return { type, rule };
  }
  // A list of countries (a rule's locations, a region) names them.
  if (field.item === 'country') return { type: 'country', rule: 'country' };
  return { type: field.list_type, rule: field.item || '' };
}
// portNames are the service catalogue's names by port, loaded once.
let portNames = null;
function loadPortNames() {
  if (portNames) return;
  portNames = new Map();
  api('GET', '/services/catalog').then(r => {
    for (const x of Array.isArray(r.data) ? r.data : []) if (x.port && !portNames.has(String(x.port))) portNames.set(String(x.port), x.name);
  }).catch(() => {});
}

function widget(field, value, ctx) {
  const outside = Array.isArray(ctx.groups) && field.perm_group && !ctx.groups.includes(field.perm_group);
  const ro = field.widget === 'readonly' || !ctx.writable || outside;
  ctx.why = outside && ctx.form ? missing(ctx.form, 'update', field.perm_group) : '';
  let input, get, invalid, markValue;

  if (field.widget === 'workflow' && window.Testudo?.ui?.WorkflowEditor) {
    // An access policy's workflow (ADR 0043): a flow of steps, each set
    // with the form's own widgets for its fields.
    const sub = Object.fromEntries((field.fields || []).map(sf => [sf.name, sf]));
    const sources = sub.sources?.enum || ['local', 'host', 'oidc', 'ldap', 'radius', 'tacacs', 'saml'];
    const editor = window.Testudo.ui.WorkflowEditor({
      value: Array.isArray(value) ? value : [], readOnly: ro, sources,
      field: (name, v) => widget(sub[name], v, ctx),
      names: async (kind, ids) => { const n = await loadNames(kind); return ids.map(id => n[id]); },
      people: async () => (await kindObjects('user')).map(u => ({ id: u.id, name: u.name })).sort((a, b) => a.name.localeCompare(b.name)),
      tryIt: async (steps, user) => {
        const r = await api('POST', '/access-policies/try', { steps, user });
        if (!r.ok) throw new Error(r.data?.message || r.status);
        return r.data;
      },
      onChange: () => input.dispatchEvent(new Event('input', { bubbles: true })),
    });
    input = editor.node;
    input.onMark = editor.mark;
    get = editor.get;
  } else if (field.type === 'object' && field.list) {
    const body = el('tbody');
    const rows = [];
    const add = v => {
      const ws = field.fields.map(sf => widget(sf, v?.[sf.name], ctx));
      const row = { ws, tr: el('tr', {}, ws.map(w => el('td', {}, w.input)),
        el('td', {}, ro ? null : el('button', { type: 'button', text: '×', onclick: () => { rows.splice(rows.indexOf(row), 1); row.tr.remove(); } }))) };
      rows.push(row); body.append(row.tr);
    };
    (value || []).forEach(add);
    input = el('div', {}, el('table', { class: 'cfg-table inner' },
      el('thead', {}, el('tr', {}, field.fields.map(sf => el('th', { text: sf.label })), el('th'))), body),
      ro ? null : el('button', { type: 'button', text: 'Add row', onclick: () => add({}) }));
    get = () => rows.map(r => Object.fromEntries(r.ws.map((w, i) => [field.fields[i].name, w.get()]).filter(([, v]) => v !== undefined)));
  } else if (field.type === 'object') {
    const ws = field.fields.map(sf => [sf, widget(sf, value?.[sf.name], ctx)]);
    input = el('fieldset', { class: 'nested' }, ws.map(([, w]) => w.node));
    get = () => Object.fromEntries(ws.map(([sf, w]) => [sf.name, w.get()]).filter(([, v]) => v !== undefined));
  } else if (field.widget === 'match-picker' && window.Testudo?.ui?.ObjectPicker) {
    // A firewall rule's side (D6): objects and typed values in one list,
    // { ref } and { literal }.
    const list = Array.isArray(value) ? value : [];
    const picker = window.Testudo.ui.ObjectPicker({
      label: field.label, sources: (field.ref || '').split('|').filter(k => S.byKind[k]).map(pickerSource), self: ctx.id,
      value: list.filter(m => typeof m === 'string' || m?.ref).map(m => typeof m === 'string' ? m : m), literals: list.filter(m => m?.literal),
      literal: field.literals || null, multiple: true, readOnly: ro, negatable: field.literals === 'address',
      onChange: () => input.dispatchEvent(new Event('input', { bubbles: true })),
      onCreate: (kind, typed, done) => inlineCreate(S.byKind[kind], input.closest('.cfg-field'), created => { window.Testudo?.stores?.changed?.(S.byKind[kind].plural); done(created); }),
      remote: pickerSearch,
    });
    input = picker.node;
    input.picker = picker;
    // References first, typed values after, each with its "not" (negate).
    get = () => { const v = picker.get().entries; return [...v.filter(e => e.ref), ...v.filter(e => e.literal !== undefined)]; };
  } else if (field.type === 'ref' && window.Testudo?.ui?.ObjectPicker) {
    const merge = ctx.merged?.[field.name];
    const sources = field.ref.split('|').filter(k => S.byKind[k]).map(pickerSource);
    // A rule's From and To zones may be the firewall itself (ADR P2).
    if ((ctx.kind === 'filter_rule' || ctx.kind === 'policy_set_instance') && (field.name === 'from_zones' || field.name === 'to_zones')) {
      sources.unshift({ kind: 'this-firewall', title: 'This firewall', noun: 'firewall', icon: 'shield', load: async () => [{ id: THIS_FIREWALL, name: 'This firewall' }] });
    }
    // A rule's users and groups may be anyone signed in (ADR I3).
    if (ctx.kind === 'filter_rule' && field.name === 'from_identities') {
      sources.unshift({ kind: 'any-signed-in', title: 'Any signed-in user', noun: 'anyone', icon: 'users', load: async () => [{ id: 'any-signed-in', name: 'Any signed-in user' }] });
    }
    const picker = window.Testudo.ui.ObjectPicker({
      label: field.label, sources, self: ctx.id,
      value: field.list ? value || [] : value ? [value] : [], literals: merge?.values || [], literal: merge?.kind || null, multiple: !!field.list, readOnly: ro,
      onChange: () => input.dispatchEvent(new Event('input', { bubbles: true })),
      onCreate: (kind, typed, done) => inlineCreate(S.byKind[kind], input.closest('.cfg-field'), created => { window.Testudo?.stores?.changed?.(S.byKind[kind].plural); done(created); }),
      remote: pickerSearch,
    });
    input = picker.node;
    input.picker = picker;
    get = () => field.list ? picker.get().refs : picker.get().refs[0] || undefined;
    if (merge) (ctx.mergedGet ||= {})[merge.field] = () => picker.get().literals;
  } else if (field.type === 'ref') {
    input = el('span', { class: 'ref' });
    const sel = el('select', { disabled: ro });
    // A reference may take several kinds; each is a group of choices.
    const kinds = field.ref.split('|');
    const load = async chosen => {
      const want = new Set([].concat(chosen || []));
      // The object itself is no choice for its own references.
      const own = id => id === ctx.id;
      const groups = await Promise.all(kinds.map(async k => {
        const opts = Object.entries(await loadNames(k)).filter(([id]) => !own(id)).sort((a, b) => a[1].localeCompare(b[1]))
          .map(([id, name]) => el('option', { value: id, text: name, selected: want.has(id) }));
        return kinds.length > 1 ? (opts.length ? el('optgroup', { label: S.byKind[k]?.title || k }, opts) : null) : opts;
      }));
      fill(sel, field.list ? null : el('option', { value: '', text: '-' }), ...groups.flat());
    };
    load(value);
    // Inline creation goes through the same endpoint, validation and audit
    // trail as the target's own menu; one button per kind it takes.
    const news = kinds.map(k => S.byKind[k]).filter(t => !ro && t && can(t, 'write')).map(target => el('button', {
      type: 'button', title: `Create a new ${target.title}`, text: kinds.length > 1 ? `+ ${lc(target.title)}` : '+ new',
      onclick: ev => inlineCreate(target, ev.currentTarget.closest('.cfg-field'), created => load(field.list ? [...get() || [], created.id] : created.id)),
    }));
    input.append(sel, ...news);
    get = () => field.list ? [...sel.selectedOptions].map(o => o.value) : (sel.value || undefined);
  } else if (field.widget === 'scope-picker') {
    input = el('select', { disabled: ro });
    // A user who may create the kind only at some sites or nodes is
    // offered those (whoami's create_at, named by its places), even when
    // they may not read the sites themselves (#154).
    const at = S.who?.may?.[ctx.kind]?.create_at;
    (async () => {
      const readable = k => S.who?.may?.[k]?.view ? loadNames(k) : {};
      const [sites, nodes] = await Promise.all([readable('site'), readable('cluster_node')]);
      const nameOf = sc => {
        const [k, id] = sc.split(':');
        return S.who?.places?.[sc] || (k === 'site' ? sites : nodes)[id] || id;
      };
      const offered = at?.length ? [...at] : ['global',
        ...Object.keys(sites).map(id => 'site:' + id), ...Object.keys(nodes).map(id => 'node:' + id)];
      if (value && !offered.includes(value)) offered.unshift(value);
      const chosen = value || (at?.length ? at[0] : 'global');
      fill(input, ...offered.map(sc => el('option', { value: sc, selected: sc === chosen,
        text: sc === 'global' ? 'global' : `${sc.split(':')[0]}: ${nameOf(sc)}` })));
    })();
    get = () => input.value || 'global';
  } else if (field.type === 'boolean') {
    input = el('input', { type: 'checkbox', checked: !!value, disabled: ro });
    get = () => input.checked;
  } else if (field.enum && field.list) {
    const boxes = field.enum.map(v => [v, el('input', { type: 'checkbox', checked: (value || []).includes(v), disabled: ro })]);
    input = el('span', { class: 'checks' }, boxes.map(([v, b]) => el('label', { class: 'inline' }, b, ' ' + v)));
    get = () => boxes.filter(([, b]) => b.checked).map(([v]) => v);
  } else if (field.enum) {
    input = el('select', { disabled: ro }, field.required ? null : el('option', { value: '', text: '–' }),
      field.enum.map(v => el('option', { value: v, text: OPTION[v] || v, selected: v === value })));
    get = () => input.value || undefined;
  } else if (field.widget === 'catalog-picker' && window.Testudo?.ui?.ObjectPicker) {
    // Names from the service catalogue are references, not text (P1).
    let cat = null;
    const load = async () => {
      if (cat) return cat;
      const r = await api('GET', '/services/catalog');
      const seen = new Set();
      cat = (Array.isArray(r.data) ? r.data : []).filter(x => !seen.has(x.name) && seen.add(x.name))
        .map(x => ({ id: x.name, name: x.name, description: `${x.proto}/${x.port}${x.to && x.to !== x.port ? '-' + x.to : ''}` }));
      return cat;
    };
    const picker = window.Testudo.ui.ObjectPicker({ label: field.label, readOnly: ro, value: value || [], multiple: true,
      sources: [{ kind: 'catalog', title: 'Built-in services', icon: 'plug', load, value: o => o.description }] });
    input = picker.node;
    get = () => picker.get().refs;
  } else if (field.list && field.list_type && window.Testudo?.ui?.ListInput) {
    // A typed list (ADR P1): chips, an ordered list, or keys and values.
    const UI = window.Testudo.ui;
    const spec = listSpec(field, ctx);
    if (spec.type === 'port-range' || spec.type === 'port') loadPortNames();
    let li;
    if (field.list_type === 'kv') {
      const kv = Object.fromEntries((value || []).map(s => { const i = s.indexOf('='); return i < 0 ? [s, ''] : [s.slice(0, i), s.slice(i + 1)]; }));
      li = UI.KeyValue({ label: field.label, value: kv, readOnly: ro, keyLabel: 'Option', valueLabel: 'Value', addLabel: 'Add option', keyRule: /^[A-Za-z0-9_.-]+$/ });
      get = () => { const m = li.get(); return m ? Object.entries(m).map(([k, v]) => v === '' ? k : `${k}=${v}`) : []; };
    } else {
      li = (field.ordered ? UI.OrderedList : UI.ListInput)({ id: 'f-' + field.name, label: field.label, type: spec.type, rule: spec.rule,
        max: field.max || undefined, maxLen: field.item_max || undefined, readOnly: ro, value: value || [],
        describe: v => portNames?.get(v) });
      get = () => li.get();
    }
    input = li.node;
    invalid = li.invalid;
    markValue = li.markValue;
  } else if (field.type === 'map' && field.widget === 'key-value' && window.Testudo?.ui?.KeyValue) {
    const li = window.Testudo.ui.KeyValue({ label: field.label, value: value || {}, readOnly: ro, keyLabel: 'Key', valueLabel: 'Value', addLabel: 'Add' });
    input = li.node;
    get = li.get;
    invalid = li.invalid;
  } else if (field.type === 'map' || field.widget === 'override-list') {
    input = el('textarea', { rows: 3, disabled: ro, placeholder: 'JSON', value: value ? JSON.stringify(value, null, 1) : '' });
    get = () => input.value.trim() ? JSON.parse(input.value) : undefined;
  } else if (field.type === 'integer' || field.type === 'number') {
    input = el('input', { type: 'number', step: field.type === 'number' ? 'any' : null, disabled: ro, value: value ?? '' });
    get = () => input.value === '' ? undefined : Number(input.value);
  } else if (field.type === 'datetime') {
    // The model holds UTC; datetime-local shows and reads local time. An
    // untouched field gives the stored value back unchanged.
    const local = v => {
      const d = new Date(v);
      if (isNaN(d)) return '';
      const p = n => String(n).padStart(2, '0');
      return `${d.getFullYear()}-${p(d.getMonth() + 1)}-${p(d.getDate())}T${p(d.getHours())}:${p(d.getMinutes())}`;
    };
    const shown = value ? local(value) : '';
    input = el('input', { type: ro ? 'text' : 'datetime-local', disabled: ro, value: shown });
    get = () => ro || (value && input.value === shown) ? value : (input.value ? new Date(input.value).toISOString() : undefined);
  } else if (field.name === 'permissions' && (ctx.kind === 'role' || ctx.kind === 'api_token')) {
    ({ input, get } = permissionEditor(value || [], ro));
  } else if (field.widget === 'textarea') {
    input = el('textarea', { rows: 3, disabled: ro, value: value ?? '' });
    get = () => input.value || undefined;
  } else {
    input = el('input', { type: field.secret ? 'password' : 'text', disabled: ro, value: value ?? '', autocomplete: 'off' });
    get = () => input.value || undefined;
  }
  const origin = ctx.origins?.[field.name];
  const msg = el('span', { class: 'err' });
  // A field with several controls (the ObjectPicker's chips) is a group
  // whose label names its input; a label around it would forward every
  // click to the first chip's remove button.
  // A list of check boxes is a group too: each box has its own label.
  const checks = input?.classList?.contains('checks');
  const flow = input?.classList?.contains('wf');
  const group = checks || flow || input?.classList?.contains('picker-wrap') || input?.classList?.contains('li');
  const pickInput = group && !checks && !flow ? input.querySelector('input') : null;
  const node = el(group ? 'div' : 'label', { class: 'cfg-field', role: group ? 'group' : null, 'aria-label': checks ? field.label : null },
    el(group ? 'label' : 'span', { class: 'lbl', for: pickInput?.id || null }, field.label, field.required || field.type === 'boolean' || field.widget === 'readonly' ? '' : el('span', { class: 'subtle', text: ' (optional)' }),
      origin ? el('span', { class: 'badge', title: 'The effective value comes from this scope', text: origin }) : null),
    input, field.help ? el('small', { text: field.help }) : null, msg);
  return { node, input, get, field, invalid, markValue, mark: m => { msg.textContent = m || ''; node.classList.toggle('bad', !!m); input?.onMark?.(m); } };
}

// permissionEditor edits a role's or token's permissions (ADR Z4): the
// ones it holds as chips, and a builder over the permission catalogue
// (resource, action, the field groups an update is limited to, the
// scope), which writes "<resource>:<action>[<groups>]@<scope>".
let permCatalogue = null;
function permissionEditor(value, ro) {
  let perms = [...value];
  const chips = el('div', { class: 'perm-chips', role: 'list' });
  const describe = p => {
    const m = /^([^:]+):([^[@]+)(?:\[([^\]]+)\])?(?:@(.+))?$/.exec(p);
    if (!m) return p;
    const [, res, action, groups, scope] = m;
    const what = res === '*' ? 'everything' : res.endsWith('.*') ? `all of ${res.slice(0, -2)}` : res;
    const verb = { read: 'read', write: 'change', '*': 'do anything with' }[action] || action;
    return `${verb} ${what}${groups ? ` (only ${groups.replaceAll(',', ', ')})` : ''}${scope ? ` at ${scope}` : ''}`;
  };
  const paint = () => fill(chips, perms.map((p, i) => el('span', { class: 'chip', role: 'listitem', title: describe(p) },
    el('code', { text: p }), el('span', { class: 'subtle', text: ' ' + describe(p) }),
    ro ? null : el('button', { type: 'button', class: 'btn btn-sm btn-ghost', 'aria-label': `Remove ${p}`, text: '×', onclick: () => { perms.splice(i, 1); paint(); } }))));
  paint();
  const box = el('div', { class: 'perm-editor' }, chips);
  if (!ro) {
    const res = el('select', { 'aria-label': 'Permission resource' }), act = el('select', { 'aria-label': 'Permission action' });
    const groups = el('div', { class: 'perm-groups', role: 'group', 'aria-label': 'Only these field groups' });
    const scope = el('input', { type: 'text', placeholder: 'everywhere, or site:<id> / node:<id>', 'aria-label': 'Permission scope' });
    const byRes = new Map();
    const fillActions = () => {
      const r = byRes.get(res.value);
      fill(act, ['*', ...(r ? r.actions : ['view', 'create', 'update', 'delete', 'apply', 'confirm', 'rollback'])].map(a => el('option', { value: a, text: a })));
      fillGroups();
    };
    const fillGroups = () => fill(groups, act.value !== 'update' ? [] : (byRes.get(res.value)?.field_groups || []).map(g =>
      el('label', { class: 'chk' }, el('input', { type: 'checkbox', value: g }), ' ' + g)));
    res.addEventListener('change', fillActions);
    act.addEventListener('change', fillGroups);
    const add = el('button', { type: 'button', class: 'btn btn-sm', text: 'Add permission', onclick: () => {
      const gs = [...groups.querySelectorAll('input:checked')].map(x => x.value);
      const sc = scope.value.trim();
      const p = `${res.value}:${act.value}${gs.length ? `[${gs.join(',')}]` : ''}${sc ? '@' + sc : ''}`;
      if (!perms.includes(p)) perms.push(p);
      paint();
    } });
    box.append(el('div', { class: 'perm-builder' }, res, act, groups, scope, add));
    (permCatalogue ||= api('GET', '/schema/perm.json')).then(r => {
      const resources = r.data?.resources || [];
      const areas = [...new Set(resources.map(x => x.area))].sort();
      for (const x of resources) byRes.set(x.resource, x);
      fill(res, el('option', { value: '*', text: '* (everything)' }),
        ...areas.map(a => el('optgroup', { label: a }, el('option', { value: a + '.*', text: `${a}.* (the whole area)` }),
          ...resources.filter(x => x.area === a).map(x => el('option', { value: x.resource, text: `${x.resource} (${x.label})` })))));
      fillActions();
    });
  }
  return { input: box, get: () => perms.length ? [...perms] : undefined };
}

function buildForm(form, obj, ctx) {
  const groups = {};
  const ws = [];
  ctx = { ...ctx, kind: form.kind, id: obj?.id, merged: {}, aliasType: obj?.type ?? ctx.prefill?.type };
  for (const f of form.fields) {
    const m = MERGED[f.name];
    if (m && f.type === 'ref' && f.list && form.fields.some(x => x.name === m[0] && x.list)) {
      ctx.merged[f.name] = { field: m[0], kind: m[1], values: obj ? obj[m[0]] : ctx.prefill?.[m[0]] };
    }
  }
  for (const f of form.fields) {
    // A new object starts enabled: made to be used.
    const w = widget(f, obj ? obj[f.name] : (ctx.prefill?.[f.name] ?? (f.name === 'enabled' && f.type === 'boolean' ? true : undefined)), ctx);
    // A field the user may not change says which permission it needs.
    if (ctx.why && w.node) { w.node.title = ctx.why; w.node.dataset.locked = ctx.why; }
    ws.push(w);
    // A secret that moved into a credential shows only while an old
    // object still has it.
    if (f.widget === 'readonly' && / \(moved\)$/.test(f.label) && !obj?.[f.name]) w.node.hidden = true;
    (groups[f.group || ''] ||= []).push(w.node);
  }
  const node = el('div', {}, Object.entries(groups).map(([g, nodes]) =>
    g ? el('details', { class: 'cfg-group', open: g !== 'Meta' ? '' : null }, el('summary', { text: g }), nodes) : el('div', { class: 'cfg-group' }, nodes)));
  // The typed half of a merged field lives in its picker.
  for (const w of ws) {
    const g = ctx.mergedGet?.[w.field.name];
    if (g) { w.get = g; w.node.hidden = true; }
  }
  if (form.kind === 'filter_rule') { zonesFirst(ws); ruleEditor(ws, node, obj); }
  if (form.kind === 'alias') {
    const tw = ws.find(w => w.field.name === 'type'), ei = ws.findIndex(w => w.field.name === 'entries');
    const redraw = () => {
      const old = ws[ei];
      const nw = widget(old.field, old.get(), { ...ctx, aliasType: tw.get() });
      old.node.replaceWith(nw.node);
      ws[ei] = nw;
    };
    tw?.input?.addEventListener('change', redraw);
    // A new alias starts with the type the select shows.
    if (tw && ei >= 0 && tw.get() !== ctx.aliasType) redraw();
  }
  const collect = () => {
    // A list with a bad value is not sent: its reasons are on the form.
    const bad = ws.filter(w => !w.node.hidden && w.invalid?.()).map(w => `${w.field.label}: ${w.invalid()}`);
    if (bad.length) throw new Error(bad.join('; '));
    const out = {};
    for (const w of ws) {
      if (w.field.widget === 'readonly') { if (obj?.[w.field.name] !== undefined) out[w.field.name] = obj[w.field.name]; continue; }
      const v = w.get();
      if (v !== undefined && !(Array.isArray(v) && !v.length && !w.field.required)) out[w.field.name] = v;
    }
    return out;
  };
  const mark = fields => {
    ws.forEach(w => w.mark(''));
    const rest = [];
    for (const fe of fields || []) {
      const w = ws.find(w => fe.field === w.field.name || fe.field.startsWith(w.field.name + '[') || fe.field.startsWith(w.field.name + '.'));
      // One value of a list: marked on its chip (field[3] → the fourth).
      const at = fe.field.match(/^[a-z_]+\[(\d+)\]$/);
      if (w && at && w.markValue) { w.markValue(Number(at[1]), fe.message); continue; }
      if (w) w.mark(`${fe.field}: ${fe.message}`); else rest.push(`${fe.field}: ${fe.message}`);
    }
    return rest;
  };
  return { node, collect, mark, ws };
}

// THIS_FIREWALL is the reserved zone of the firewall itself (ADR P2):
// usable on either side of a rule.
const THIS_FIREWALL = 'this-firewall';

// trafficKind says which traffic a rule's zones cover: to this firewall,
// through it, from it (several when the zones say so).
function trafficKind(from, to) {
  const fw = l => (l || []).includes(THIS_FIREWALL);
  const other = l => !(l || []).length || (l || []).some(z => z !== THIS_FIREWALL);
  const out = [];
  if (fw(to) && other(from)) out.push('to');
  if (other(from) && other(to)) out.push('through');
  if (fw(from) && other(to)) out.push('from');
  return out;
}
const TRAFFIC_WORDS = { to: 'To this firewall', through: 'Through', from: 'From this firewall' };

// zonesFirst puts a rule's From and To blocks first and says under To
// which traffic the zones make it (ADR P4); the chain is never asked.
function zonesFirst(ws) {
  const w = n => ws.find(x => x.field.name === n);
  const from = w('from_zones'), to = w('to_zones');
  if (!from || !to) return;
  const hint = el('small', { class: 'derived' });
  to.node.append(hint);
  const say = () => {
    const k = trafficKind(from.get() || [], to.get() || []);
    hint.textContent = k.length ? k.map(x => TRAFFIC_WORDS[x]).join(' and ') : 'This firewall can be on one side only';
  };
  for (const x of [from, to]) x.input.addEventListener('input', say);
  say();
}

// ruleEditor lays a firewall rule's form out as the rule editor (ADR P6,
// docs/design/policy/Rule-Editor): the rule in words at the top, the action
// as a segmented control, From and To as two equal blocks, the service,
// the impact on the last 24 hours' connections, and everything else under
// one named disclosure.
function ruleEditor(ws, node, obj) {
  const w = n => ws.find(x => x.field.name === n);
  const groupOf = name => [...node.querySelectorAll(':scope > details.cfg-group')].find(d => d.querySelector(':scope > summary')?.textContent === name);
  // ---- the action ----
  const act = w('action');
  const sel = act?.input?.tagName === 'SELECT' ? act.input : null;
  if (sel && !sel.disabled) {
    const LABEL = { accept: ['Allow', 'circle-check-big'], inspect: ['Allow + inspect', 'shield-check'], drop: ['Block', 'ban'], reject: ['Reject', 'circle-x'] };
    const seg = el('div', { class: 'seg rule-action', role: 'radiogroup', 'aria-label': 'Action' });
    const paint = () => fill(seg, ...['accept', 'inspect', 'drop', 'reject'].map(v => el('button', { type: 'button', role: 'radio',
      class: 'act-' + v, 'aria-checked': String(sel.value === v),
      onclick: () => { sel.value = v; sel.dispatchEvent(new Event('change', { bubbles: true })); paint(); } }, Sheet.icon(LABEL[v][1]), LABEL[v][0])));
    paint();
    sel.hidden = true;
    sel.after(seg);
  }
  // ---- From and To, side by side ----
  const from = groupOf('From'), to = groupOf('To');
  if (from && to) {
    const block = (d, title, icon) => {
      const b = el('section', { class: 'rule-block', 'aria-label': title }, el('h3', {}, Sheet.icon(icon), title), ...[...d.childNodes].filter(n => n.tagName !== 'SUMMARY'));
      return b;
    };
    const blocks = el('div', { class: 'rule-blocks' }, block(from, 'From', 'log-in'), block(to, 'To', 'log-out'));
    from.replaceWith(blocks);
    to.remove();
    // "Only from / Not from" for a side's locations, and what an unknown
    // country does.
    for (const [side, word] of [['from_locations', 'from'], ['to_locations', 'to']]) {
      const lw = w(side);
      const mode = lw?.node.querySelector('select');
      if (!mode) continue;
      if (!mode.value) mode.value = 'include';
      const note = el('small', { class: 'derived' });
      const seg = el('div', { class: 'seg seg-sm', role: 'radiogroup', 'aria-label': 'Location match' });
      const paint = () => {
        fill(seg, ...[['include', `Only ${word}`, 'map-pin'], ['exclude', `Not ${word}`, 'map-pin-off']].map(([v, t, i]) => el('button', { type: 'button', role: 'radio',
          'aria-checked': String(mode.value === v),
          onclick: () => { mode.value = v; mode.dispatchEvent(new Event('change', { bubbles: true })); paint(); } }, Sheet.icon(i), t)));
        note.textContent = `Uses the ${word === 'from' ? 'source' : 'destination'} address's country. Addresses without a known country ${mode.value === 'exclude' ? 'do match' : 'do not match'}.`;
      };
      paint();
      mode.closest('.cfg-field').hidden = true;
      mode.closest('fieldset, .nested')?.prepend(seg);
      lw.node.append(note);
    }
  }
  // ---- everything else under one disclosure ----
  const opts = groupOf('Options');
  if (opts) {
    opts.open = false;
    opts.querySelector(':scope > summary').textContent = 'Schedule, logging, rate limit, connection states, tunnel, expiry';
  }
  const match = groupOf('Match');
  if (match) match.querySelector(':scope > summary').textContent = 'Service';
  // ---- the rule in words, and its impact ----
  const words = el('p', { class: 'rule-words-text' });
  node.prepend(el('div', { class: 'rule-words', role: 'status', 'aria-live': 'polite' }, el('div', { class: 'rule-words-label', text: 'In words' }), words));
  const impact = el('div', { class: 'rule-impact', role: 'status', 'aria-live': 'polite' });
  (match || node).after(impact);
  // The draft's order: the words, the action, From and To, the service,
  // the impact, then the rule's name and notes, then the disclosure.
  const plainGroup = node.querySelector(':scope > div.cfg-group:not(.rule-blocks)');
  if (act && plainGroup) {
    node.querySelector('.rule-words').after(act.node);
    impact.after(plainGroup);
  }
  const value = n => { try { return w(n)?.get(); } catch { return undefined; } };
  // ---- users and groups: how Testudo knows them, and who matches now ----
  const idw = w('from_identities');
  const idLine = el('div', { class: 'rule-id-line', role: 'status', 'aria-live': 'polite' });
  let idData = null;
  if (idw && window.IdentityViews) {
    const panel = el('div', { class: 'rule-id-how' }, el('div', { class: 'rule-words-label', text: 'How Testudo knows the user' }));
    idw.node.append(panel);
    window.IdentityViews.load().then(d => {
      idData = d;
      const n = s => d.view.bindings.filter(b => b.source === s).length;
      fill(panel, el('div', { class: 'rule-words-label', text: 'How Testudo knows the user' }), el('ul', { class: 'id-sources' },
        [['lock-keyhole', 'WireGuard peer bound to the user', `always, by tunnel address · ${n('wireguard')} now`],
          ['key-round', 'RADIUS session (802.1X, VPN)', `for the session · ${n('radius')} now`],
          ['wifi', 'Captive portal sign-in', `until the voucher ends · ${n('portal')} now`],
          ['building-2', 'Directory sign-in events', 'not connected yet']].map(([i, t, s]) => el('li', {}, Sheet.icon(i), el('span', { text: t }), el('span', { class: 'subtle', text: s })))));
      say();
    });
    impact.before(idLine);
  }
  const matchLine = ids => {
    if (!idData || !(ids || []).length) return [];
    const d = idData, set = new Set(ids), any = set.has('any-signed-in');
    const hit = d.view.bindings.filter(b => !b.disabled && (any || set.has(b.user_id) || set.has(b.device_id) || (b.groups || []).some(g => set.has(g))));
    const people = new Set(hit.map(b => b.user_id || b.user));
    const members = d.users.filter(u => [...set].some(id => id === u.id || window.IdentityViews.userGroups(d, u).has(id)));
    const cannot = members.filter(u => !d.peers.some(p => p.user === u.id && p.enabled) && !hit.some(b => b.user_id === u.id));
    return [Sheet.icon('users'), el('span', {}, 'Right now this matches ', el('b', { text: `${people.size} ${people.size === 1 ? 'user' : 'users'} on ${hit.length} ${hit.length === 1 ? 'device' : 'devices'}` }),
      cannot.length ? ['; ', el('b', { text: String(cannot.length) }), ` ${cannot.length === 1 ? 'member has' : 'members have'} no device bound and cannot match (`, cannot.slice(0, 3).map(u => u.name).join(', '), ')'] : '', '.')];
  };
  // The sentence waits for the names it says: before they are read it
  // would show pieces of IDs.
  let named = false;
  const say = () => {
    if (idw) {
      const ids = value('from_identities') || [];
      fill(idLine, ...matchLine(ids));
      idLine.hidden = !ids.length;
    }
    if (!named) return;
    fill(words, ...ruleSentence({
    from_identities: value('from_identities'), action: value('action'), from_zones: value('from_zones'), to_zones: value('to_zones'), from_interfaces: value('from_interfaces'), to_interfaces: value('to_interfaces'),
    from_addresses: value('from_addresses'), to_addresses: value('to_addresses'), from_locations: value('from_locations'), to_locations: value('to_locations'),
    services: value('services'), protocol: value('protocol'), log: value('log'), states: value('states'), ends_at: value('ends_at'),
  }));
  };
  let timer = 0, asked = 0;
  const measure = () => {
    clearTimeout(timer);
    timer = setTimeout(async () => {
      const n = ++asked;
      const body = {};
      for (const x of ws) { try { const v = x.get(); if (v !== undefined && x.field.widget !== 'readonly') body[x.field.name] = v; } catch { /* half typed */ } }
      if (obj?.id) body.id = obj.id;
      body.name ||= obj?.name || 'draft';
      const r = await api('POST', '/rule-impact', body);
      if (n !== asked) return;
      fill(impact, ...impactWords(r, obj));
    }, 600);
  };
  // ---- data centres in an allowed country or region (ADR 0032, E10) ----
  // The same flag as the rule table's, while the rule is edited: above
  // 5 % hosting and cloud, with the fix that ticks both kinds.
  const dcChecks = ['from_locations', 'to_locations'].map(side => {
    const lw = w(side);
    if (!lw) return () => {};
    const kinds = [...lw.node.querySelectorAll('.cfg-field')].find(f => f.querySelector('.lbl')?.textContent.startsWith('Not from these network kinds'));
    const box = v => [...(kinds?.querySelectorAll('label.inline') || [])].find(l => l.textContent.trim() === v)?.querySelector('input');
    const warn = el('div', { class: 'banner banner-warning rule-dc', role: 'status' });
    warn.hidden = true;
    lw.node.append(warn);
    let asked = 0;
    return async () => {
      const n = ++asked;
      const loc = value(side);
      const keys = [...(loc?.countries || []).map(c => 'country:' + String(c).toUpperCase()), ...(loc?.regions || []).map(r => 'region:' + (r?.id || r))];
      if (value('action') !== 'accept' || !keys.length || loc.mode === 'exclude' || (loc.exclude_network_kinds || []).includes('hosting') || !box('hosting')) { warn.hidden = true; return; }
      const share = Math.max(0, ...await Promise.all(keys.map(hostingShare)));
      if (n !== asked) return;
      warn.hidden = share <= 5;
      if (warn.hidden) return;
      fill(warn, Sheet.icon('triangle-alert'), el('div', {}, el('b', { text: 'Includes data centres. ' }),
        `${share.toFixed(0)} % of these addresses are hosting and cloud networks, servers anyone can rent.`,
        el('div', { class: 'row' }, el('button', { type: 'button', class: 'btn btn-sm', text: 'Leave them out', onclick: () => {
          for (const v of ['hosting', 'cloud']) { const b = box(v); if (b && !b.checked) { b.checked = true; b.dispatchEvent(new Event('change', { bubbles: true })); } }
        } }))));
    };
  });
  let dcTimer = 0;
  const dataCentres = () => { clearTimeout(dcTimer); dcTimer = setTimeout(() => dcChecks.forEach(f => f()), 400); };
  node.addEventListener('input', () => { say(); measure(); dataCentres(); });
  node.addEventListener('change', () => { say(); measure(); dataCentres(); });
  say();
  measure();
  dataCentres();
  loadRuleNames().finally(() => { named = true; say(); });
  if (obj?.id) identityAliasOffer(obj, node);
}

// hostingShare is the hosting and cloud share of a country's or region's
// addresses, from its preview card, asked once per key.
const hostingShares = new Map();
function hostingShare(key) {
  if (!hostingShares.has(key)) hostingShares.set(key, api('GET', `/extdata/${encodeURIComponent(key)}/preview`).then(r => r.ok ? r.data.hosting_share || 0 : 0));
  return hostingShares.get(key);
}

// identityAliasOffer offers, on a rule that matches an identity alias, to
// name its users and groups in the rule instead (ADR I4): alice is the
// user alice, group:ops the group ops; a name the model does not know
// stays in the alias and is said.
async function identityAliasOffer(rule, node) {
  const refs = (rule.from_addresses || []).filter(m => m.ref && !m.negate).map(m => m.ref);
  if (!refs.length) return;
  const [aliases, users, groups] = await Promise.all(['/aliases', '/users', '/groups'].map(p => api('GET', p)));
  const ids = (aliases.data || []).filter(a => a.type === 'identity' && refs.includes(a.id));
  if (!ids.length) return;
  const found = [], unknown = [];
  for (const a of ids) for (const e of a.entries || []) {
    const g = e.startsWith('group:') ? (groups.data || []).find(x => x.name.toLowerCase() === e.slice(6).toLowerCase()) : null;
    const u = !e.startsWith('group:') ? (users.data || []).find(x => (x.username || '').toLowerCase() === e.toLowerCase() || x.name.toLowerCase() === e.toLowerCase()) : null;
    if (g || u) found.push((g || u).id); else unknown.push(e);
  }
  const box = el('div', { class: 'banner banner-info' }, Sheet.icon('users'), el('div', {},
    el('b', { text: 'This rule matches users through an identity alias. ' }),
    `Name ${found.length} of them in the rule instead`, unknown.length ? ` (${unknown.join(', ')} ${unknown.length === 1 ? 'is' : 'are'} not users or groups of the model and stay in the alias)` : '', '.',
    el('div', { class: 'row' }, el('button', { type: 'button', class: 'btn btn-sm', onclick: async () => {
      const body = { ...rule, from_identities: [...new Set([...(rule.from_identities || []), ...found])],
        from_addresses: unknown.length ? rule.from_addresses : (rule.from_addresses || []).filter(m => !ids.some(a => a.id === m.ref)) };
      const r = await api('PUT', `/filter-rules/${rule.id}`, body, { 'If-Match': `"${rule.version}"` });
      if (!r.ok) return toast(problem(r, 'The rule was not converted'), 'err');
      afterWrite(r);
      toast(`${rule.name} names its users and groups now${keep()}`);
      box.remove();
    } }, 'Convert to users and groups'))));
  node.prepend(box);
}

// ruleSentence says a rule in words (ADR P6): "Allow and inspect traffic
// from Internet on WAN 1 that comes from Germany or Austria, to web-01 in
// DMZ on eth4, for HTTPS. New connections are logged."
function ruleSentence(r) {
  const b = t => el('b', { text: t });
  const zn = id => id === THIS_FIREWALL ? 'this firewall' : nameOf(id);
  const or = l => l.length <= 1 ? l.join('') : l.slice(0, -1).join(', ') + ' or ' + l[l.length - 1];
  const and = l => l.length <= 1 ? l.join('') : l.slice(0, -1).join(', ') + ' and ' + l[l.length - 1];
  const addrs = l => (l || []).map(m => (m.negate ? 'not ' : '') + (m.literal || nameOf(m.ref)));
  const locs = l => l && ((l.countries || []).length || (l.regions || []).length || (l.asns || []).length)
    ? [...(l.countries || []).map(c => window.Testudo?.ui?.countryName?.(c) || c), ...(l.regions || []).map(id => 'region ' + nameOf(id)), ...(l.asns || [])] : [];
  const VERB = { accept: 'Allow', inspect: 'Allow and inspect', drop: 'Block', reject: 'Reject' };
  const out = [el('span', { class: 'rw-verb rw-' + (r.action || 'accept'), text: VERB[r.action] || 'Allow' }), ' traffic'];
  // Users and groups (ADR I3): only theirs; it names them.
  const ids = (r.from_identities || []).map(id => id === 'any-signed-in' ? 'any signed-in user' : nameOf(id));
  if (ids.length) out.push(' of ', b(or(ids)));
  const side = (zones, ifs, addresses, loc, dirWord, isFrom) => {
    const z = (zones || []).map(zn), i = (ifs || []).map(nameOf), a = addrs(addresses), l = locs(loc);
    const parts = [];
    if (a.length) parts.push(b(or(a)), z.length ? [' in ', b(or(z))] : '');
    else parts.push(b(z.length ? or(z) : 'any zone'));
    if (i.length) parts.push(' on ', b(or(i)));
    const neg = loc?.mode === 'exclude';
    if (l.length) parts.push(isFrom ? (neg ? ' that does not come from ' : ' that comes from ') : (neg ? ' that does not go to ' : ' that goes to '), b(or(l)));
    return [` ${dirWord} `, ...parts];
  };
  out.push(...side(r.from_zones, r.from_interfaces, r.from_addresses, r.from_locations, 'from', true));
  out.push(',', ...side(r.to_zones, r.to_interfaces, r.to_addresses, r.to_locations, 'to', false));
  const svc = (r.services || []).map(m => m.literal ? `${m.literal}/${(r.protocol || 'tcp').toUpperCase()}` : nameOf(m.ref));
  out.push(svc.length ? [', for ', b(and(svc))] : r.protocol && r.protocol !== 'any' ? [', over ', b(r.protocol.toUpperCase())] : ', for any service');
  out.push('.');
  if (r.log) out.push(' New connections are logged.');
  if (r.ends_at) out.push(` It ends ${new Date(r.ends_at).toLocaleString()}.`);
  return out;
}

// RULE_NAMES are the names of what a rule can name, by ID, for its
// sentence; loadRuleNames fills them once per editor.
const RULE_NAMES = new Map();
async function loadRuleNames() {
  const plurals = ['zones', 'interfaces', 'wg-tunnels', 'hosts', 'host-groups', 'aliases', 'services', 'service-groups', 'geo-regions', 'users', 'groups', 'wg-peers'];
  const res = await Promise.all(plurals.map(p => api('GET', '/' + p).catch(() => ({}))));
  for (const r of res) for (const o of Array.isArray(r.data) ? r.data : []) RULE_NAMES.set(o.id, o.name);
}
function nameOf(id) {
  if (!id) return '';
  return RULE_NAMES.get(id) || id.slice(0, 8);
}

// impactWords says what a rule as edited does to the connections of the
// last 24 hours (POST /rule-impact).
function impactWords(r, obj) {
  if (!r.ok) return [Sheet.icon('activity'), el('span', { class: 'dim', text: 'The impact is worked out once the rule is complete.' })];
  const x = r.data, n = v => v.toLocaleString();
  const when = x.source === 'flows_24h' ? 'in the last 24 h' : 'tracked now';
  const list = (cs, title) => cs?.length ? el('details', { class: 'rule-impact-list' }, el('summary', { text: title }),
    el('ul', {}, cs.slice(0, 50).map(c => el('li', { class: 'mono', text: `${c.proto} ${c.src} → ${c.dst}${c.dst_port ? ':' + c.dst_port : ''}` })))) : null;
  const to = (x.falls_to || []).map(t => t.rule ? `rule ${t.rule.name}` : `the default ${VERDICT[t.verdict]?.[2] || t.verdict}`);
  const parts = [Sheet.icon('activity')];
  if (!x.checked) return [Empty.node('firewall.impact', { compact: true })];
  else if (obj?.id && !x.matched) {
    parts.push(el('span', {}, `None of the ${n(x.checked)} connections ${when} met this rule as saved`,
      x.newly ? ['; with these settings ', el('b', { text: n(x.newly) }), ' would'] : '; with these settings none would either', '.'));
  } else if (obj?.id) {
    parts.push(el('span', {}, 'With these settings, ', el('b', { text: `${n(x.still)} of ${n(x.matched)}` }), ` connections ${when} would still match`,
      x.falls ? ['; ', el('b', { text: n(x.falls) }), ` would fall to ${to.slice(0, 2).join(' or ')}`] : '',
      x.newly ? ['; ', el('b', { text: n(x.newly) }), ' would match it newly'] : '', '.'));
  } else {
    parts.push(el('span', {}, el('b', { text: n(x.newly) }), ` of ${n(x.checked)} connections ${when} would match this rule.`));
  }
  return [el('div', { class: 'row' }, parts), list(x.fall_examples, 'Show them'), list(x.new_examples, x.falls ? 'Show the new ones' : 'Show them')];
}

// save sends the form and explains every way the server can refuse it.
async function save(form, obj, body, ui, version) {
  const q = S.draft ? '?changeset=' + S.draft : '';
  const r = obj
    ? await api('PUT', `/${form.plural}/${obj.id}${q}`, body, { 'If-Match': `"${version ?? obj.version}"` })
    : await api('POST', `/${form.plural}${q}`, body);
  fill(ui.status, );
  // 202: put into a change set, not applied (staged).
  if (r.ok) { afterWrite(r); return r.status === 202 ? { ...body, id: body.id, staged: true } : r.data; }
  const p = r.data || {};
  if (p.error === 'invalid') ui.status.append(...ui.form.mark(p.fields).map(m => el('p', { class: 'err', text: m })));
  else if (p.error === 'inconsistent') ui.status.append(...ui.form.mark(p.problems.map(x => ({ field: x.field, message: x.message }))).map(m => el('p', { class: 'err', text: m })));
  else if (p.error === 'conflict') ui.status.append(conflictBox(form, obj, body, p, ui));
  else ui.status.append(el('p', { class: 'err', text: problem(r, obj ? `${obj.name} was not saved` : 'It was not created') }));
  ui.status.scrollIntoView?.({ block: 'nearest' });
  return null;
}

function conflictBox(form, obj, body, p, ui) {
  const fmt = v => v === undefined || v === null ? '(empty)' : typeof v === 'object' ? JSON.stringify(v) : String(v);
  return el('div', { class: 'cfg-conflict' },
    el('strong', { text: `Changed by ${p.current?.updated_by || 'someone else'} while you were editing (now version ${p.current_version}).` }),
    el('table', { class: 'cfg-table' }, el('thead', {}, el('tr', {}, el('th', { text: 'Field' }), el('th', { text: 'Yours' }), el('th', { text: 'Current' }))),
      el('tbody', {}, (p.diff || []).map(d => el('tr', {}, el('td', { text: d.field }), el('td', { text: fmt(d.yours) }), el('td', { text: fmt(d.current) }))))),
    el('button', { type: 'button', text: 'Discard mine, load current', onclick: () => ui.reload(p.current) }),
    el('button', { type: 'button', class: 'danger', text: 'Save mine over it', onclick: async () => { const saved = await save(form, obj, body, ui, p.current_version); if (saved) ui.done(saved); } }));
}

// ---- the inspector's view mode (docs/design/components/SideSheet) ---------

// kindIcon is the Iconography catalogue's icon for a kind, else the icon of
// the sidebar entry the kind belongs to.
const KIND_ICON = { filter_rule: 'shield', geo_region: 'globe', host: 'server', host_group: 'layers', service: 'plug', service_group: 'layers', zone: 'network',
  interface: 'ethernet-port', nat_rule: 'arrow-right-left', wg_tunnel: 'lock-keyhole', wg_peer: 'lock-keyhole', ipsec_tunnel: 'lock-keyhole',
  dhcp_scope: 'router', dns_resolver: 'globe', dns_record: 'globe', dynamic_dns: 'globe', lb_service: 'scale', user: 'users', group: 'users', alias: 'list-filter',
  intel_source: 'shield-alert', ips_policy: 'shield-alert', route: 'route', gateway: 'route', certificate: 'file-key', credential: 'file-key' };
function kindIcon(kind) {
  if (KIND_ICON[kind]) return KIND_ICON[kind];
  const use = document.querySelector(`.nav-item[data-tab="${PANE[kind]}"] use`)?.getAttribute('href') || '';
  return use.split('#')[1] || 'hash';
}

// SKIP_FACT are fields the header never shows as a fact: the name is the
// title, the rest are bookkeeping.
const SKIP_FACT = new Set(['name', 'description', 'enabled', 'tags', 'ticket', 'sequence', 'owner', 'scope', 'id', 'version', 'direction']);

// sheetFacts is the fact line: the three or four values that identify the
// object, in the form's order; references by name.
function sheetFacts(form, obj, names) {
  const out = [];
  const show = v => {
    if (v == null || v === '' || v === false || typeof v === 'object' && !Array.isArray(v)) return '';
    if (Array.isArray(v)) {
      const list = v.map(x => typeof x === 'object' && x ? (x.ref ? names[x.ref] || x.ref.slice(0, 8) : x.literal || '') : names[x] || String(x)).filter(Boolean);
      return list.length > 3 ? `${list.slice(0, 3).join(', ')} +${list.length - 3}` : list.join(', ');
    }
    if (typeof v === 'boolean') return '';
    return names[v] || (OPTION[v] && typeof v === 'string' ? OPTION[v] : String(v));
  };
  // The model names a kind's facts (ui tag fact=1..4, ui.json "fact");
  // a kind without them shows its first identifying fields.
  const tagged = form.fields.filter(f => f.fact).sort((a, b) => a.fact - b.fact);
  for (const f of tagged.length ? tagged : [...form.fields].sort((a, b) => a.order - b.order)) {
    if (out.length >= 4) break;
    if (!tagged.length && (SKIP_FACT.has(f.name) || f.widget === 'readonly' || f.type === 'map' || f.fields)) continue;
    if (f.secret) continue;
    const text = show(obj[f.name]);
    if (!text) continue;
    const mono = /address|addresses|cidr|network|ports?|mac|endpoint|listen|subnet|prefix|gateway|destination$|source$/.test(f.name) && !f.ref;
    out.push(el('span', { class: 'sheet-fact' }, el('span', { class: 'subtle', text: f.label + ' ' }),
      el('span', { class: mono ? 'mono' : '', translate: mono ? 'no' : null, text })));
  }
  return out.length ? el('div', { class: 'sheet-facts' }, out) : null;
}

// stateBadge is the object's state in the guide's words.
function stateBadge(state) {
  const b = { applied: ['badge-success', 'circle-check-big', 'Applied'], pending: ['badge-warning', 'clock', 'Pending'],
    failed: ['badge-danger', 'circle-x', 'Failed'], disabled: ['', 'ban', 'Disabled'], editing: ['badge-info', 'pencil', 'Editing'],
    'n/a here': ['', 'info', 'Not applied on this node'], 'stored only': ['', 'info', 'Stored only'] }[state];
  return b ? el('span', { class: 'badge ' + b[0] }, Sheet.icon(b[1]), b[2]) : null;
}


// viewSheet shows an object in the inspector's view mode: no form, no
// footer; Edit switches the same panel to editing.
async function viewSheet(form, obj, opts) {
  const sh = opts.sheet;
  S.editing = { kind: form.kind, id: obj.id };
  S.dirty = null;
  sh.dirty = null;
  sh.onEscape = null;
  sh.resetOverflow();
  const writable = can(form, 'write');
  const status = el('div', { class: 'sheet-status-top', role: 'status', 'aria-live': 'polite' });
  const badges = el('span', { class: 'sheet-badges' }, 'enabled' in obj && !obj.enabled ? stateBadge('disabled') : null);
  const factsHost = el('div');
  const edit = () => editView(form, obj, null, { ...opts, edit: true });
  // The kind's next steps come from the model (ui.json "actions").
  const fillHref = h => h.replace(/\{(id|name|address)\}/g, (_, k) => encodeURIComponent(k === 'address' ? (obj.addresses || [])[0] || obj.address || obj.name : obj[k] || ''));
  const next = (form.actions || []).slice(0, 2).map(a => el('a', { class: 'btn', href: fillHref(a.href) }, Sheet.icon(a.icon), a.label));
  // "Ask about this" (components/Assistant): the panel with this object as
  // context and a question to start from; shown where the assistant is on.
  const ask = el('button', { type: 'button', class: 'btn', hidden: true, onclick: () => window.Assistant?.about({ kind: form.kind, id: obj.id, name: obj.name || obj.id, label: form.title },
    `What is this ${form.title.toLowerCase()} for, and where do I change it?`) }, Sheet.icon('message-square'), 'Ask about this');
  (S.assistantOn ||= window.Assistant?.available() || Promise.resolve(false)).then(on => { ask.hidden = !on; });
  const panels = el('div', { class: 'sheet-panel', role: 'tabpanel' });
  const tabs = el('div', { class: 'tabs sheet-tabs', role: 'tablist', 'aria-label': form.title });
  const views = { Overview: () => overviewPanel(form, obj), ...(window.IdentityViews?.tabsFor(form.kind, obj) || {}), ...(window.NACViews?.tabsFor(form.kind, obj) || {}), References: () => referencesPanel(form, obj), History: () => historyPanel(form, obj) };
  const show = name => {
    for (const b of tabs.children) b.setAttribute('aria-selected', String(b.dataset.tab === name));
    panels.replaceChildren();
    const stop = Feedback.later(panels);
    views[name]().then(n => { stop(); fill(panels, n); });
  };
  for (const name of Object.keys(views)) {
    tabs.append(el('button', { type: 'button', role: 'tab', class: 'tab', 'data-tab': name, text: name, onclick: () => show(name),
      onkeydown: e => {
        const d = { ArrowRight: 1, ArrowLeft: -1 }[e.key];
        if (!d) return;
        const all = [...tabs.children], i = all.indexOf(e.currentTarget);
        const to = all[(i + d + all.length) % all.length];
        to.focus(); to.click();
      } }));
  }
  fill(sh.head,
    el('div', { class: 'sheet-title' }, el('h2', { text: obj.name || obj.id }), badges),
    factsHost,
    el('div', { class: 'sheet-actions' },
      writable ? el('button', { type: 'button', class: 'btn btn-primary', onclick: edit }, Sheet.icon('pencil'), 'Edit')
        : el('button', { type: 'button', class: 'btn', 'aria-disabled': 'true', title: missing(form, 'update') }, Sheet.icon('pencil'), 'Edit'),
      next, ask),
    tabs);
  fill(sh.body, status, panels);
  sh.foot.replaceChildren();
  sh.foot.hidden = true;
  show('Overview');
  if (writable) {
    const items = [];
    if ('enabled' in obj) items.push({ label: obj.enabled ? 'Disable' : 'Enable', icon: obj.enabled ? 'ban' : 'circle-check-big', run: async () => {
      const r = await api('PUT', `/${form.plural}/${obj.id}`, { ...obj, enabled: !obj.enabled }, { 'If-Match': `"${obj.version}"` });
      if (!r.ok) return fill(status, el('div', { class: 'banner banner-danger' }, Sheet.icon('circle-x'), el('div', { text: problem(r, `${obj.name} was not changed`) })));
      afterWrite(r);
      opts.reload?.();
      const again = await api('GET', `/${form.plural}/${obj.id}`);
      if (again.ok) viewSheet(form, again.data, opts);
    } });
    items.push({ label: 'Delete', icon: 'trash-2', danger: true, run: () => removeObject(form, obj, status, () => { (opts.closeNow || opts.close)?.(); opts.reload?.(); }) });
    sh.overflow(items);
  }
  // Facts name what is referenced; the engine says whether it applies.
  const [uses, enf] = await Promise.all([api('GET', `/${form.plural}/${obj.id}/uses`), api('GET', `/enforcement?ids=${obj.id}`)]);
  const names = {};
  for (const u of uses.data || []) if (u.id) names[u.id] = u.name || u.id;
  if (sh.head.isConnected) {
    fill(factsHost, sheetFacts(form, obj, names));
    const e = enf.data?.objects?.[obj.id];
    if (e && !('enabled' in obj && !obj.enabled)) badges.append(stateBadge(e.state === 'applied' ? 'applied' : e.state));
  }
  return { remove: () => removeObject(form, obj, status, () => { (opts.closeNow || opts.close)?.(); opts.reload?.(); }) };
}

// openInspector shows one object in the SideSheet from anywhere a list is
// not (the topology): view mode, Edit in the same panel.
window.openInspector = async (kind, id) => {
  const form = S.byKind[kind];
  if (!form || !id) return;
  const res = await api('GET', `/${form.plural}/${id}`);
  if (!res.ok) return toast(problem(res, `${form.title} could not be opened`), 'err');
  const sh = Sheet.open({ label: `${form.title} ${res.data.name || ''}`, kind: form.title, icon: kindIcon(kind), pageHref: `#/${form.plural}/${id}` });
  return viewSheet(form, res.data, { sheet: sh, close: () => Sheet.close(), closeNow: () => Sheet.closeNow(), reload: () => {} });
};

// editView shows an object's detail and form, as a page of its own or,
// with opts.sheet (the parts Sheet.open returns), in the side sheet over
// its list: title and tabs in its header, the form in its body, the
// actions in its footer. opts.close closes the sheet (asking first when
// the form has changes), opts.closeNow without asking, opts.reload
// repaints the list after a change. For a new object, opts.prefill gives
// first values, opts.save(body) saves it another way (the rule table
// inserts a rule at its place), opts.onForm(form, node) sees the form once
// built and opts.title names it.
// voucherCodesCard shows a batch's codes, for printing (one card per
// code). The codes let devices onto the network: the server shows them
// only to those who may change access, and records who looked.
function voucherCodesCard(batch) {
  const out = el('div', { class: 'voucher-sheet', 'aria-live': 'polite' });
  const show = el('button', { type: 'button', class: 'btn', text: 'Show the codes', onclick: async () => {
    const r = await Feedback.busy(show, () => api('GET', `/voucher-batches/${batch.id}/codes`));
    if (!r) return;
    if (!r.ok) return fill(out, el('p', { class: 'err', text: problem(r, 'The codes could not be read') }));
    const codes = r.data || [];
    const used = codes.filter(c => c.first_use).length;
    const print = el('button', { type: 'button', class: 'btn btn-primary', text: 'Print', onclick: () => {
      document.body.classList.add('print-vouchers');
      window.addEventListener('afterprint', () => document.body.classList.remove('print-vouchers'), { once: true });
      window.print();
    } });
    fill(out,
      el('p', { class: 'dim no-print', text: `${codes.length} codes, ${used} used. Each lasts ${batch.duration} from its first use${batch.valid_until ? ` and can be used until ${batch.valid_until}` : ''}.` }),
      el('p', { class: 'no-print' }, print),
      el('ul', { class: 'voucher-grid' }, codes.map(c => el('li', { class: c.first_use ? 'used' : '' },
        el('span', { class: 'voucher-name', text: batch.name }),
        el('code', { text: c.code }),
        el('span', { class: 'voucher-note', text: c.first_use ? 'used since ' + new Date(c.first_use).toLocaleString() : `${batch.duration} from first use` })))));
  } });
  return el('section', { class: 'cfg-card' },
    el('h3', { text: 'Codes' }),
    el('p', { class: 'dim', text: 'The codes guests type at the portal. Anyone who has one gets on the network: hand them out, do not post them. Looking at them is recorded in the audit log.' }),
    el('p', {}, show), out);
}

// roamingCard shows a roaming group now, as this node hears from its
// members (ADR 0039, R8): each member's access point, and the clients that
// moved between them in the last hour.
function roamingCard(group) {
  const out = el('div', { role: 'status' });
  const stop = Feedback.later(out, 3);
  (async () => {
    let list = null;
    try {
      const res = await fetch('/api/wifi/roaming', { credentials: 'same-origin' });
      if (res.ok) list = await res.json();
    } catch { /* shown below */ }
    stop();
    const g = (list || []).find(x => x.id === group.id);
    if (!g) {
      fill(out, el('p', { class: 'dim', text: list ? 'This node sends none of the group\'s networks, or the group is off: open it on a node of the group.' : 'The state could not be read.' }));
      return;
    }
    fill(out,
      el('table', { class: 'cfg-table' },
        el('thead', {}, el('tr', {}, ['Node', 'Network', 'Address', 'Channel', 'Sends', 'Clients'].map(h => el('th', { text: h })))),
        el('tbody', {}, g.members.map(m => el('tr', {},
          el('td', { text: m.node }), el('td', { text: m.network }), el('td', {}, el('code', { text: m.bssid || '—' })),
          el('td', { text: m.channel ? String(m.channel) : '—' }),
          el('td', { class: m.sends ? '' : 'err', text: m.reported ? (m.sends ? 'yes' : 'no') : 'no report' }),
          el('td', { text: String(m.clients) }))))),
      el('p', { text: `${g.roams_last_hour} ${g.roams_last_hour === 1 ? 'client' : 'clients'} moved between the members in the last hour.` }),
      (g.recent || []).length ? el('ul', { class: 'dim' }, g.recent.map(r =>
        el('li', { text: `${new Date(r.at).toLocaleTimeString()}: ${r.mac} from ${r.from} to ${r.to}` }))) : null);
  })();
  return el('section', { class: 'cfg-card' },
    el('h3', { text: 'Now' }),
    el('p', { class: 'dim', text: 'What the members report, every few seconds. A client that leaves one member and joins another within 10 seconds has roamed.' }),
    out);
}

// fenceStatusCard asks the fence device for its node's power state: the
// check that its address and credentials work. It switches nothing.
function fenceStatusCard(dev) {
  const out = el('span', { class: 'subtle', role: 'status' });
  const check = el('button', { type: 'button', class: 'btn', text: 'Check the power state', onclick: async () => {
    const r = await Feedback.busy(check, () => api('GET', `/fence-devices/${dev.id}/status`));
    if (!r) return;
    fill(out, r.ok ? el('span', { text: `Power: ${r.data.power}` }) : el('span', { class: 'err', text: problem(r, 'The fence device did not answer') }));
  } });
  return el('section', { class: 'cfg-card' },
    el('h3', { text: 'Power state' }),
    el('p', { class: 'dim', text: 'Asks the device whether its node is on. Nothing is switched.' }),
    el('p', {}, check, ' ', out));
}

// fencePartnerCard powers off this node's partner in the pair, through its
// fence device, if the partner does not answer (the server checks; a
// partner that answers is not fenced). Confirmed, and in the audit log.
function fencePartnerCard(pair) {
  const out = el('p', { class: 'subtle', role: 'status' });
  const allowed = can(S.byKind.ha_pair || { menu: 'system/cluster' }, 'write');
  const go = el('button', { type: 'button', class: 'btn btn-danger-outline', text: 'Fence the partner', disabled: !allowed,
    title: allowed ? '' : 'Needs write permission on the cluster',
    onclick: async () => {
      if (!await Feedback.confirm({ title: 'Power off the partner?', danger: true, confirmLabel: 'Fence the partner', typeToConfirm: pair.name,
        body: `The node serving this page powers its partner in ${pair.name} off through the partner's fence device, if the partner does not answer.`,
        impact: ['A partner that answers is left running', 'Whatever runs on the partner stops at once, without shutting down', 'The same partner is not fenced twice within a short hold time'] })) return;
      const r = await Feedback.busy(go, () => api('POST', '/ha/stonith'));
      if (!r) return;
      fill(out, r.ok ? el('span', { text: r.data.result }) : el('span', { class: 'err', text: problem(r, 'The partner could not be fenced') }));
    } });
  return el('section', { class: 'cfg-card' },
    el('h3', { text: 'Fencing' }),
    el('p', { class: 'dim', text: 'When the partner hangs without answering, fencing powers it off so it cannot keep the shared addresses. The pair does this itself on takeover; this is the manual way.' }),
    el('p', {}, go), out);
}

async function editView(form, obj, origins, opts = {}) {
  if (opts.sheet && obj && !opts.edit && !origins) return viewSheet(form, obj, opts);
  S.editing = obj ? { kind: form.kind, id: obj.id } : null;
  const writable = can(form, 'write');
  // A field outside the groups the user may update is shown read-only
  // with the permission it needs; a new object needs create (ADR Z4).
  const rights = rightsOf(form);
  const f = buildForm(form, obj, { writable, origins, prefill: opts.prefill, form,
    groups: obj ? (rights.update || []) : (rights.create ? null : []) });
  const status = el('div', { id: 'cfg-status' });
  const sh = opts.sheet;
  const host = sh ? sh.body : $('#cfg-main');
  // Unsaved edits: the sheet asks before it closes over them.
  let dirty = false;
  if (sh) {
    S.dirty = () => dirty;
    sh.dirty = () => dirty;
    sh.resetOverflow();
    // Esc or Cancel leaves edit mode for the view, asking first over changes.
    const leave = () => obj ? viewSheet(form, obj, opts) : (opts.close || (() => Sheet.close()))();
    sh.leave = () => (dirty ? sh.ask('Discard the unsaved changes?', 'Discard', 'Keep editing', () => { dirty = false; leave(); }) : leave());
    sh.onEscape = () => { if (!obj) return false; sh.leave(); return true; };
  }
  const ui = { form: f, status, reload: cur => editView(form, cur, null, opts),
    done: saved => {
      dirty = false;
      if (opts.reload) opts.reload(); else location.hash = '#/' + form.plural;
      // What comes along with the object (a policy set's rules).
      if (saved?.id && !saved.staged && AFTER_SAVE[form.kind]) AFTER_SAVE[form.kind](saved, opts.reload);
    },
    removed: () => { dirty = false; if (opts.close) { (opts.closeNow || opts.close)(); opts.reload(); } else location.hash = '#/' + form.plural; } };
  const extra = el('div', { class: 'cfg-extra' });
  // Values a helper sets that the form has no editable field for.
  const extras = {};
  const helper = !writable || origins ? null : form.kind === 'credential' ? credHelpers(obj, f, extras, ui) : form.kind === 'certificate' ? certHelpers(obj, f, extras)
    : form.kind === 'oidc_provider' ? oidcHelpers(obj, extras) : form.kind === 'intel_source' ? intelHelpers(obj, f) : form.kind === 'dynamic_dns' ? ddnsHelpers(obj, f, ui)
    : wgHelpers(form, obj, f, extras, ui);
  const config = el('div', { role: 'tabpanel' });
  // A host offers what comes with it: DNS, DHCP, services, groups, NAC
  // (hostrelated.js), saved with it as one change.
  const relatedPanel = el('div');
  // The form's actions belong to its tab; the other tabs have none.
  // In the sheet editing is a mode, not a tab: the form alone.
  const tabs = obj && !sh ? objectTabs(form, obj, config, null) : null;
  const formId = 'cfg-form-' + (obj?.id || 'new');
  const formEl = el('form', { id: formId, class: 'cfg-form', oninput: () => { dirty = true; }, onchange: () => { dirty = true; }, onsubmit: async ev => {
    ev.preventDefault();
    let body;
    try { body = { ...f.collect(), ...extras }; } catch (e) { fill(status, el('p', { class: 'err', text: e instanceof SyntaxError ? 'Invalid JSON in a field: ' + e.message : 'Not saved. ' + e.message })); return; }
    // A host, service or group that rules use shows what they will match
    // differently before the change is made (once; Apply again goes on).
    if (obj && OBJECT_KINDS.has(form.kind) && !ui.impactSeen) {
      const stop = await objectImpact(form, obj, body, status, () => { ui.impactSeen = true; formEl.requestSubmit(); });
      if (stop) return;
    }
    // A change set chosen for this one save; the next is applied again.
    const saved = await (related?.active() && !S.draft ? related.save(body, ui) : opts.save ? opts.save(body, ui) : save(form, obj, body, ui)).finally(() => { S.draft = ''; });
    if (saved) ui.done(saved);
  } }, f.node, helper, relatedPanel, sh ? null : status);
  const related = form.kind === 'host' && writable && !origins && typeof hostRelated === 'function' ? hostRelated(obj, f, relatedPanel) : null;
  // In the sheet the buttons sit in its footer and reach the form by its id.
  const actions = writable ? [
    el('button', { class: 'primary', form: formId, text: 'Apply', title: 'Live at once; rolls back unless confirmed in the countdown', onclick: () => { S.draft = ''; } }),
    el('button', { type: 'button', text: 'Add to change set…', title: 'Keep it with other changes to review and apply together',
      onclick: ev => pickChangeSet(ev.currentTarget, id => { S.draft = id; formEl.requestSubmit(); }) }),
    obj && !sh ? el('button', { type: 'button', class: 'danger', text: 'Delete', onclick: () => removeObject(form, obj, status, ui.removed) }) : null] : [];
  const title = opts.title || (obj ? obj.name : `New ${lc(form.title)}`);
  if (sh) {
    fill(sh.head,
      el('div', { class: 'sheet-title' }, el('h2', { text: title }), el('span', { class: 'sheet-badges' }, stateBadge('editing'))));
    fill(host, config);
    // What a save says (an error, a conflict) stays in sight above the
    // buttons, however long the form. The footer holds three things:
    // that status, Cancel, and Apply with "Add to change set" beside it.
    status.classList.add('sheet-status');
    status.setAttribute('role', 'status');
    status.setAttribute('aria-live', 'polite');
    const cancel = el('button', { type: 'button', class: 'btn', text: 'Cancel', onclick: () => sh.leave() });
    if (actions.length) {
      actions[0].className = 'btn btn-primary';
      actions[0].dataset.busy = 'Applying…';
      actions[1].className = 'btn btn-primary';
      actions[1].setAttribute('aria-label', 'Add to change set…');
      actions[1].replaceChildren(Sheet.icon('chevron-down'));
      sh.foot.hidden = false;
      fill(sh.foot, status, el('span', { class: 'spacer' }), cancel, el('span', { class: 'btn-split' }, actions[0], actions[1]));
    } else fill(sh.foot, status, el('span', { class: 'spacer' }), cancel);
  } else {
    fill(host,
      el('header', {}, el('h2', { text: obj && !opts.title ? `${form.title} ${obj.name}` : title }),
        el('a', { href: '#/' + form.plural, text: 'Back to the list' })),
      tabs?.bar, tabs?.panels, config);
    if (actions.length) formEl.append(el('div', { class: 'actions' }, actions));
  }
  fill(config, formEl, extra);
  opts.onForm?.(f, config);
  if (!obj) return;
  if (form.kind === 'wg_peer' && !origins) {
    const host = el('div');
    extra.append(host);
    showClientConfig(host, obj.id, null);
  }
  // An Enterprise network's profile for Apple devices (ADR 0037 W13): EAP-TTLS
  // with PAP inside, which they offer only from a profile. No secret in it.
  if (form.kind === 'wifi_network' && /-enterprise$/.test(obj.security || '') && !origins) {
    extra.append(el('section', { class: 'cfg-card' },
      el('h3', { text: 'Apple devices' }),
      el('p', { class: 'dim', text: 'iPhones, iPads and Macs join with your account only through a profile: it names this network, account sign-in and the server they may trust. It holds no password; the device asks for it when the profile is installed. Hand it out by mail or your device management.' }),
      el('a', { class: 'btn', href: `/api/v1/wifi-networks/${obj.id}/apple-profile`, download: '', text: 'Download the profile' })));
  }
  if (form.kind === 'user' && obj.source === 'local' && !origins) {
    const host = el('section', { class: 'cfg-card' });
    extra.append(host);
    credentialsCard(host, obj, writable);
  }
  if (form.kind === 'voucher_batch' && !origins) extra.append(voucherCodesCard(obj));
  if (form.kind === 'fence_device' && !origins) extra.append(fenceStatusCard(obj));
  if (form.kind === 'wifi_roaming_group' && !origins) extra.append(roamingCard(obj));
  if (form.kind === 'ha_pair' && obj.stonith && !origins) extra.append(fencePartnerCard(obj));
  if ((obj.overrides || []).length) {
    const pick = el('select', { onchange: async () => {
      const [level, id] = pick.value.split(':');
      const r = await api('GET', `/${form.plural}/${obj.id}/effective?${level}=${id}`);
      if (r.ok) editView(form, { ...r.data.object, version: obj.version }, r.data.origins, opts);
    } }, el('option', { value: '', text: 'base value' }),
      obj.overrides.map(o => el('option', { value: o.scope, text: 'as seen by ' + o.scope })));
    extra.append(el('h3', { text: 'Effective value' }), pick,
      origins ? el('p', { class: 'dim', text: 'Showing the effective value; badges mark overridden fields. Reload before editing.' }) : null);
  }
}

// pill names an object anywhere (ObjectPill): its kind's icon and its
// name, a link that opens it; the kind on hover.
function pill(kind, id, name, field) {
  const f = S.byKind[kind];
  return el('a', { class: 'pill', href: f ? `#/${f.plural}?open=${id}` : '#', title: `${f?.title || kind}${field ? ' · ' + field : ''}: ${name || id}` },
    Sheet.icon(kindIcon(kind)), el('span', { class: 't', text: name || id.slice(0, 8) }));
}

// verdictBadge shows what a rule does in the guide's words, colour and icon
// (StatusBadge): Allow, Block, Reject, Allow + inspect.
const VERDICT = { accept: ['allow', 'circle-check-big', 'Allow'], allow: ['allow', 'circle-check-big', 'Allow'], drop: ['block', 'ban', 'Block'],
  block: ['block', 'ban', 'Block'], reject: ['reject', 'circle-x', 'Reject'], queue: ['inspect', 'shield-check', 'Allow + inspect'], inspect: ['inspect', 'shield-check', 'Allow + inspect'] };
function verdictBadge(action, label) {
  const v = VERDICT[action];
  if (!v) return el('span', { class: 'verdict', text: label || action || '–' });
  return el('span', { class: 'verdict verdict-' + v[0] }, Sheet.icon(v[1]), label || v[2]);
}

// objectTabs gives an object's detail its tabs: what it is, its form, what
// it uses and what uses it, and its history. The form is the panel config.
function objectTabs(form, obj, config, onShow) {
  const panels = el('div');
  const extra = { ...(window.IdentityViews?.tabsFor(form.kind, obj) || {}), ...(window.NACViews?.tabsFor(form.kind, obj) || {}) };
  const names = ['Overview', ...Object.keys(extra), 'Configuration', 'References', 'History'];
  const views = { Overview: () => overviewPanel(form, obj), ...extra, References: () => referencesPanel(form, obj), History: () => historyPanel(form, obj) };
  const bar = el('div', { class: 'obj-tabs', role: 'tablist', 'aria-label': 'Object' });
  const show = name => {
    for (const b of bar.children) b.setAttribute('aria-selected', b.dataset.tab === name ? 'true' : 'false');
    config.hidden = name !== 'Configuration';
    panels.hidden = name === 'Configuration';
    onShow?.(name);
    if (views[name]) {
      // Another tab's content goes at once; a skeleton only if this one is slow.
      panels.replaceChildren();
      const stop = Feedback.later(panels);
      views[name]().then(n => { stop(); fill(panels, n); });
    }
  };
  for (const name of names) bar.append(el('button', { type: 'button', role: 'tab', 'data-tab': name, text: name, onclick: () => show(name) }));
  queueMicrotask(() => show('Configuration'));
  return { bar, panels };
}

async function overviewPanel(form, obj) {
  const [uses, used, enf, services] = await Promise.all([api('GET', `/${form.plural}/${obj.id}/uses`), api('GET', `/${form.plural}/${obj.id}/used-by`),
    api('GET', `/enforcement?ids=${obj.id}`), form.kind === 'interface' ? interfaceServices(obj) : form.kind === 'host' ? hostDiscovery(obj) : null]);
  const applied = enf.ok ? enf.data?.objects?.[obj.id] : null;
  const row = (k, v) => el('tr', {}, el('th', { text: k }), el('td', {}, v));
  return el('div', {}, services, el('table', { class: 'cfg-table kv' }, el('tbody', {},
    row('Kind', form.title), row('Name', obj.name), obj.description ? row('Description', obj.description) : null,
    row('Scope', obj.scope || 'global'), row('Version', String(obj.version)),
    'enabled' in obj ? row('State', obj.enabled ? 'enabled' : 'disabled') : null,
    applied ? row('Applied', ENF_TEXT[applied.state] + (applied.detail ? ` · ${applied.detail}` : '')) : null,
    row('Uses', `${(uses.data || []).length} objects`), row('Used by', `${(used.data || []).length} objects`),
    row('ID', el('code', { text: obj.id })))));
}

// dataView is Settings → Data & first run (ADR 0016): the default data
// sources, what each is, about how big, how often and under which
// licence, and whether it is on, off, offered or deleted, with a switch
// each. The mode says which defaults a new installation makes; changing
// it here makes or deletes nothing.
// firstRunNote is the Dashboard's note about the default data, until the
// list has been looked at once (the user's preference data.firstrun).
async function firstRunNote() {
  if (!landsOnDashboard() || !mayArea(['settings'])) return;
  await Prefs.load();
  if (Prefs.get('data.firstrun')) return;
  const led = await api('GET', '/data-defaults');
  const l = led.ok ? (led.data || [])[0] : null;
  const host = paneEl('dashboard');
  if (!l || !host || !l.offered?.length) return;
  const made = l.offered.filter(o => o.made).length, more = l.offered.length - made;
  const n = (k, one, many) => `${k} ${k === 1 ? one : many}`;
  const text = made
    ? `${n(made, 'default data source is', 'default data sources are')} fetched: countries, networks, services and threat lists${more ? `, and ${n(more, 'more is', 'more are')} offered` : ''}. Data only; no rule uses them until you make one.`
    : `${n(more, 'default data source is', 'default data sources are')} offered: countries, networks, services and threat lists. Nothing is fetched until you add them.`;
  Feedback.banner(host, 'first-run', { level: 'info', text, action: { label: 'Review the data sources', run: () => { location.hash = '#/default-data'; } } });
}

// System › Updates (docs/decisions/0047-appliance-updates.md): this node's
// version and slots, the release its update policy offers with its
// signature, the backups taken before updates, and the actions.
async function updatesView() {
  const g = gen, main = $('#cfg-main');
  const stop = Feedback.later(main, 10);
  const r = await api('GET', '/system/updates');
  stop();
  if (g !== gen) return;
  const head = el('header', {}, el('h2', { text: 'Updates' }));
  if (!r.ok) return fill(main, head, Empty.failed(problem(r, 'The updates of this node could not be read'), updatesView));
  const u = r.data, st = u.state || {}, sl = u.slots || {};
  const pol = S.byKind.update_policy, writable = pol && can(pol, 'write');
  const ago = t => t && !String(t).startsWith('0001') ? TQ.ago(t) : '';
  const act = async (what, path, body, done) => {
    const res = await api('POST', '/system/updates/' + path, body);
    if (!res.ok) return toast(problem(res, `${what}: not done`), 'err');
    toast(done);
    updatesView();
  };
  const row = (k, v) => el('div', { class: 'kv' }, el('span', { class: 'dim', text: k }), el('span', { text: v }));
  const other = u.rollback_to;
  const running = el('section', { class: 'card', 'aria-label': 'Running' }, el('h3', { text: 'This node' }),
    row('Running', u.running || 'a development build'),
    row('Slots', sl.ab ? (sl.slots || []).map(v => v || 'empty').join(' · ') : 'one: updates come as a package'),
    ...(u.slots_error ? [row('Slots', u.slots_error)] : []),
    row('Trusted signing keys', (u.trusted_keys || []).join(', ') || 'none: no release can be installed'));
  const a = st.available;
  const busy = ['installing', 'rebooting'].includes(st.phase);
  const avail = el('section', { class: 'card', 'aria-label': 'Available' }, el('h3', { text: 'Available' }),
    !u.policy ? Empty.node('updates.nopolicy', { compact: true })
      : a ? el('div', {}, row('Version', a.version), row('Signature', `good, key ${st.key_id || '?'}`),
          a.date ? row('Released', ago(a.date)) : null, a.notes ? el('pre', { class: 'upd-notes', text: a.notes }) : null)
        : el('p', { class: 'dim', text: st.check_error ? `The last check failed: ${st.check_error}` : 'This node runs the newest release of its channel.' }),
    u.policy ? row('Checked', ago(st.checked_at) || 'not yet') : null,
    u.policy ? row('Window', u.in_window ? 'open now' : 'closed now') : null,
    u.waiting_for ? row('Waits', u.waiting_for) : null);
  const last = el('section', { class: 'card', 'aria-label': 'Last update' }, el('h3', { text: 'Last update' }),
    st.target ? row('Update', `${st.from} → ${st.target}`) : el('p', { class: 'dim', text: 'None yet.' }),
    st.target ? row('State', st.outcome ? st.outcome.replace('_', ' ') : st.phase) : null,
    st.error ? row('Error', st.error) : null,
    row('Last backup', (u.backups || [])[0] ? `${u.backups[0].split('/').pop()}${st.backup_at ? ', ' + ago(st.backup_at) : ''}` : 'none'));
  const buttons = !writable ? [] : [
    u.policy && el('button', { type: 'button', text: 'Check now', disabled: busy, onclick: () => act('Check', 'check', {}, 'Checked') }),
    a && st.phase !== 'installed' && el('button', { type: 'button', class: 'primary', text: 'Install now', disabled: busy, onclick: async () => {
      if (!await Feedback.confirm({ title: `Install ${a.version} now?`, confirmLabel: 'Install now', danger: true,
        body: sl.ab ? `A backup is taken first, ${a.version} is written into the other slot, and the node reboots into it. If it does not come up, the node boots back into ${u.running} by itself.`
          : `A backup is taken first, then the package is installed and Testudo restarts.` })) return;
      act('Install', 'install', { version: a.version, when: 'now' }, `Installing ${a.version}`);
    } }),
    a && sl.ab && st.phase !== 'installed' && el('button', { type: 'button', text: 'Install in the window', disabled: busy,
      onclick: () => act('Install', 'install', { version: a.version, when: 'window' }, `${a.version} is installed and boots in the window`) }),
    st.phase === 'installed' && el('button', { type: 'button', class: 'primary', text: `Reboot into ${st.target} now`,
      onclick: () => act('Reboot', 'reboot', {}, 'Rebooting') }),
    sl.ab && other && el('button', { type: 'button', text: `Roll back to ${other}`, disabled: busy, onclick: async () => {
      if (!await Feedback.confirm({ title: `Roll back to ${other}?`, confirmLabel: 'Roll back', danger: true,
        body: `The node reboots into ${other}. A configuration ${u.running} has changed in a way ${other} cannot read is restored from the backup taken before the update; changes made since are lost.` })) return;
      act('Roll back', 'rollback', {}, `Rolling back to ${other}`);
    } }),
  ].filter(Boolean);
  fill(main, head, el('div', { class: 'upd' }, running, avail, last, buttons.length ? el('div', { class: 'cfg-actions' }, buttons) : null));
  // An install runs in the background: follow it while this view is open.
  if (busy) setTimeout(() => { if (g === gen) updatesView(); }, 3000);
}

async function dataView() {
  Prefs.set('data.firstrun', true);
  Feedback.unbanner('first-run');
  const g = gen, main = $('#cfg-main');
  const stop = Feedback.later(main, 10);
  const [cat, led, srcs, rt] = await Promise.all([api('GET', '/intel/catalog'), api('GET', '/data-defaults'), api('GET', '/intel-sources'), api('GET', '/runtime')]);
  stop();
  if (g !== gen) return;
  const head = el('header', {}, el('h2', { text: 'Data & first run' }));
  if (!cat.ok || !srcs.ok) return fill(main, head, Empty.failed(problem(cat.ok ? srcs : cat, 'The default data could not be read'), dataView));
  const ledger = (led.data || [])[0];
  const form = S.byKind.intel_source, writable = form && can(form, 'write');
  const defaults = (cat.data?.sources || []).filter(e => e.default);
  const byName = Object.fromEntries((srcs.data || []).map(s => [s.name, s]));
  const offered = Object.fromEntries((ledger?.offered || []).map(o => [o.name, o]));
  const status = rt.data?.intel || {};
  // One change set for the sources and the ledger, applied as one.
  const change = async (note, steps) => {
    const cs = await api('POST', '/changesets', { name: note });
    if (!cs.ok) return toast(problem(cs, 'The change could not be started'), 'err');
    const q = `?changeset=${cs.data.id}`;
    for (const [method, path, body, version] of steps) {
      const r = await api(method, path + q, body, version != null ? { 'If-Match': `"${version}"` } : {});
      if (!r.ok) { await api('DELETE', '/changesets/' + cs.data.id); return toast(problem(r, `${note}: not done`), 'err'); }
    }
    const ap = await api('POST', '/apply', { changesets: [cs.data.id], note });
    if (!ap.ok) { await api('DELETE', '/changesets/' + cs.data.id); return toast(problem(ap, `${note}: not applied`), 'err'); }
    afterWrite(ap);
    toast(`${note}${keep()}`);
    dataView();
  };
  const sourceBody = e => ({ id: uuid(), name: e.name, enabled: true, importer: e.importer, url: e.url, license: e.license,
    ...(e.refresh ? { refresh: e.refresh } : {}), ...(e.category ? { category: e.category } : {}), ...(e.service ? { service: e.service } : {}),
    ...(e.confidence ? { confidence: e.confidence } : {}), labels: { default: e.name } });
  const ledgerWith = names => ledger && ['PUT', `/data-defaults/${ledger.id}`,
    { ...ledger, offered: [...ledger.offered.filter(o => !names.includes(o.name)), ...names.map(n => ({ name: n, release: offered[n]?.release || '', made: true }))] }, ledger.version];
  const addAll = list => change(list.length === 1 ? `Add ${list[0].name}` : `Add ${list.length} default sources`,
    [...list.map(e => ['POST', '/intel-sources', sourceBody(e)]), ledgerWith(list.map(e => e.name))].filter(Boolean));
  const toggle = s => change(`${s.enabled ? 'Switch off' : 'Switch on'} ${s.name}`, [['PUT', `/intel-sources/${s.id}`, { ...s, enabled: !s.enabled }, s.version]]);
  const ago = t => t && !String(t).startsWith('0001') ? TQ.ago(t) : '';
  const state = e => {
    const s = byName[e.name];
    if (s) {
      const st = status[s.id] || {};
      if (!s.enabled) return ['off', 'Off'];
      if (st.error) return ['err', `On · ${st.error}`];
      return ['', st.records ? `On · ${st.records.toLocaleString()} records${ago(st.updated) ? ', updated ' + ago(st.updated) : ''}` : 'On · not fetched yet'];
    }
    if (offered[e.name]?.made) return ['dim', 'Deleted'];
    if (offered[e.name]) return ['dim', 'Offered'];
    return ['dim', ledger && ledger.mode === 'all' || e.default === 'reference' && ledger?.mode === 'reference' ? 'Not offered yet' : 'Not in this mode'];
  };
  const action = e => {
    if (!writable) return null;
    const s = byName[e.name];
    if (s) return el('button', { type: 'button', text: s.enabled ? 'Switch off' : 'Switch on', onclick: () => toggle(s) });
    return el('button', { type: 'button', text: offered[e.name]?.made ? 'Add again' : 'Add', onclick: () => addAll([e]) });
  };
  const missing = defaults.filter(e => !byName[e.name] && (ledger?.mode === 'all' || ledger?.mode === 'reference' && e.default === 'reference'));
  const on = defaults.filter(e => byName[e.name]?.enabled);
  const modeSel = ledger && writable ? el('select', { 'aria-label': 'Default data mode', onchange: ev => change(`Default data: ${ev.target.value}`,
    [['PUT', `/data-defaults/${ledger.id}`, { ...ledger, mode: ev.target.value }, ledger.version]]) },
    [['all', 'All: reference data and threat lists'], ['reference', 'Reference: countries, networks, services'], ['none', 'None: air-gapped, metered or private']]
      .map(([v, t]) => el('option', { value: v, text: t, selected: v === ledger.mode }))) : el('span', { text: ledger?.mode || 'not chosen yet' });
  const table = rows => el('table', { class: 'cfg-table' },
    el('thead', {}, el('tr', {}, ['Source', 'About', 'Refresh', 'Licence', 'State', ''].map(h => el('th', { text: h })))),
    el('tbody', {}, rows.map(e => { const [cls, text] = state(e); return el('tr', {},
      el('td', {}, byName[e.name] ? el('a', { href: `#/intel-sources/${byName[e.name].id}`, text: e.name }) : el('span', { text: e.name }),
        e.homepage ? [' ', el('a', { href: e.homepage, target: '_blank', rel: 'noopener', class: 'dim', text: '↗', 'aria-label': `${e.name} home page` })] : null),
      el('td', { text: e.size || '' }), el('td', { text: e.refresh || 'default' }), el('td', { class: 'dim', text: e.license }),
      el('td', { class: cls, text }), el('td', {}, action(e))); })));
  fill(main, head,
    el('p', { class: 'cfg-planned', text: 'Data, not enforcement: these sources name countries, networks, services and known threats in flows, logs, devices and charts. No rule, block list or IPS policy uses them until you make one. Each is fetched once per refresh, by the cluster\'s leader, and kept here.' }),
    el('table', { class: 'cfg-table kv' }, el('tbody', {},
      el('tr', {}, el('th', { text: 'Mode' }), el('td', {}, modeSel)),
      el('tr', {}, el('th', { text: 'On now' }), el('td', { text: `${on.length} of ${defaults.length} default sources` })))),
    writable && missing.length ? el('p', {}, el('button', { type: 'button', class: 'primary', text: `Add the ${missing.length} not here`, onclick: () => addAll(missing) }),
      ' ', el('span', { class: 'dim', text: 'Sources of the mode that are offered or were deleted.' })) : null,
    el('h3', { text: 'Reference data' }), table(defaults.filter(e => e.default === 'reference')),
    el('h3', { text: 'Threat and category lists' }), table(defaults.filter(e => e.default === 'threat')),
    el('p', { class: 'dim', text: 'Sources that need a key (GeoLite2, IPinfo, URLhaus) are added under Dynamic lists with their key. Unattended installations choose with --default-data all, reference or none.' }));
}

// intelHelpers are an intelligence source's tools (ADR 0010): try the
// source as the form stands, from a pasted sample or from where it says,
// before it is saved; send the file of an upload source; take its records
// as a list, CSV, JSON or STIX for other systems.
function intelHelpers(obj, f) {
  const sample = el('textarea', { rows: 4, 'aria-label': 'Sample to try', placeholder: 'Paste a few lines of the feed to try the format on them; empty: the source is asked as the form says', spellcheck: 'false' });
  const out = el('div', { class: 'intel-preview', 'aria-live': 'polite' });
  const preview = el('button', { type: 'button', text: 'Try it', onclick: () => Feedback.busy(preview, async () => {
    let src;
    try { src = { ...(obj || {}), ...f.collect() }; } catch (e) { return fill(out, el('p', { class: 'err', text: 'A field is not valid: ' + e.message })); }
    const r = await api('POST', '/intel/preview', { source: src, ...(sample.value.trim() ? { content: sample.value } : {}) });
    if (!r.ok) return fill(out, el('p', { class: 'err', text: problem(r, 'The source could not be tried') }));
    const p = r.data;
    const n = (k, one, many) => `${k.toLocaleString()} ${k === 1 ? one : many}`;
    const NAMES = { net: ['network', 'networks'], domain: ['domain', 'domains'], url: ['URL', 'URLs'] };
    const kinds = Object.entries(p.by_type || {}).map(([t, k]) => n(k, ...(NAMES[t] || [t, t]))).join(', ');
    fill(out,
      p.error ? el('p', { class: 'err', text: p.error }) : null,
      el('p', { text: p.records ? `${n(p.records, 'record', 'records')}: ${kinds}; about ${TQ.bytes(p.bytes)} in memory.` : 'No records.' }),
      p.samples?.length ? el('table', { class: 'cfg-table' }, el('thead', {}, el('tr', {}, ['Type', 'Value', 'Category', 'Tags'].map(h => el('th', { text: h })))),
        el('tbody', {}, p.samples.map(s => el('tr', {}, el('td', { text: s.t }), el('td', { class: 'mono', text: s.v }), el('td', { text: s.cat || '' }), el('td', { text: (s.tags || []).join(', ') }))))) : null,
      p.rejected ? [el('p', { class: 'err', text: `${n(p.rejected, 'value', 'values')} could not be read${p.rejected > (p.rejects || []).length ? '; the first ones:' : ':'}` }),
        el('ul', { class: 'intel-rejects' }, (p.rejects || []).map(x => el('li', {}, el('code', { text: x.raw }), el('span', { class: 'dim', text: ' · ' + x.why }))))] : null,
      p.overlap?.length ? el('p', { class: 'dim', text: 'Already named here: ' + p.overlap.map(o => `${o.count.toLocaleString()} by ${o.source}`).join(', ') + '.' }) : null);
  }) });
  const parts = [el('h3', { text: 'Try it' }), sample, el('div', { class: 'actions' }, preview), out];
  if (obj?.transport === 'upload') {
    const file = el('input', { type: 'file', 'aria-label': 'File to send' });
    const send = el('button', { type: 'button', text: 'Send the file', onclick: () => Feedback.busy(send, async () => {
      const fl = file.files?.[0];
      if (!fl) return toast('Choose the file first.', 'err');
      const r = await fetch(`/api/v1/intel-sources/${obj.id}/upload`, { method: 'POST', credentials: 'same-origin', headers: { 'Content-Type': 'application/octet-stream' }, body: fl });
      const b = await r.json().catch(() => ({}));
      if (!r.ok) return toast(`${fl.name} was not taken: ${b.message || 'HTTP ' + r.status}`, 'err');
      toast(`${fl.name}: ${Number(b.records || 0).toLocaleString()} records`);
    }) });
    parts.push(el('h3', { text: 'Upload' }), el('p', { class: 'dim', text: 'The file replaces the records as the format says; the last five files are kept.' }), file, el('div', { class: 'actions' }, send));
  }
  if (obj) {
    parts.push(el('h3', { text: 'Export' }), el('p', {}, ['list', 'csv', 'json', 'stix21'].flatMap((fmt, i) => [i ? ' · ' : null,
      el('a', { href: `/api/v1/intel-sources/${obj.id}/export?format=${fmt}`, download: '', text: { list: 'List', csv: 'CSV', json: 'JSON', stix21: 'STIX 2.1' }[fmt] })]).filter(Boolean)));
  }
  return el('section', { class: 'cfg-card intel-tools' }, parts);
}

// namingView is Settings → Name resolution & time: the DNS servers, search
// domains, time sources and zone in effect on this node, each with where
// it comes from, the DHCP defaults, and tests (ADR 0015). The values are
// set in the node settings.
async function namingView() {
  const g = gen, main = $('#cfg-main');
  const stop = Feedback.later(main, 8);
  const r = await api('GET', '/settings/effective');
  stop();
  if (g !== gen) return;
  const ns = S.byKind.node_settings;
  const head = el('header', {}, el('h2', { text: 'Name resolution & time' }),
    ns && can(ns, 'write') ? el('a', { class: 'btn', href: `#/${ns.plural}`, text: 'Change in the node settings' }) : null);
  if (!r.ok) return fill(main, head, Empty.failed(problem(r, 'The values that apply could not be read'), namingView));
  const n = r.data;
  const sources = list => list?.length ? el('ul', { class: 'naming-list' }, list.map(s => el('li', {}, el('code', { text: s.address }), el('span', { class: 'dim', text: ' · ' + s.origin }))))
    : el('span', { class: 'err', text: 'none known' });
  const row = (k, v) => el('tr', {}, el('th', { text: k }), el('td', {}, v));
  const name = el('input', { type: 'text', value: 'example.org', 'aria-label': 'Name to resolve', spellcheck: 'false', autocomplete: 'off' });
  const out = el('div', { class: 'naming-test', 'aria-live': 'polite' });
  const test = el('button', { type: 'button', class: 'primary', text: 'Resolve and read the clock', onclick: () => Feedback.busy(test, async () => {
    const t = await api('POST', '/settings/effective/test', { name: name.value.trim() });
    if (!t.ok) return fill(out, el('p', { class: 'err', text: problem(t, 'The test did not run') }));
    const d = t.data, ms = ns => (ns / 1e6).toFixed(ns < 1e7 ? 1 : 0) + ' ms';
    fill(out,
      d.name ? el('p', { class: d.dns_error ? 'err' : '' , text: d.dns_error ? `${d.name}: ${d.dns_error}` : `${d.name} → ${d.addresses.join(', ')} in ${ms(d.dns_took_ns)}` }) : null,
      d.clock ? el('p', { text: `Clock: ${d.clock.offset_ns >= 0 ? '+' : ''}${ms(d.clock.offset_ns)} against ${d.clock.server} (stratum ${d.clock.stratum}, round trip ${ms(d.clock.rtt_ns)})` })
        : el('p', { class: 'err', text: 'Clock: ' + (d.time_error || 'not read') }));
  }) });
  const DHCP_DNS = { this_firewall: 'the interface\'s address (this firewall)', global: 'the servers this firewall uses', custom: 'the custom list' };
  fill(main, head,
    el('p', { class: 'cfg-planned', text: n.settings ? `From the node settings object ${n.settings}.` : 'No node settings object applies here: the built-in values apply.' }),
    el('table', { class: 'cfg-table kv' }, el('tbody', {},
      row('DNS servers', [el('strong', { text: n.dns.mode + ': ' }), sources(n.dns.servers)]),
      n.dns.upstreams?.length ? row('It asks in turn', n.dns.upstreams.join(', ')) : null,
      row('Search domains', (n.dns.search || []).join(', ') || '–'),
      row('Time sources', [el('strong', { text: n.time.mode + ': ' }), sources(n.time.servers), n.time.note ? el('p', { class: 'cfg-planned', text: n.time.note }) : null]),
      row('Time zone', `${n.time.zone} · ${n.time.zone_origin}`),
      row('DHCP hands out as DNS', DHCP_DNS[n.dhcp_defaults.dns] + (n.dhcp_defaults.dns_servers?.length ? ': ' + n.dhcp_defaults.dns_servers.join(', ') : '')),
      row('DHCP hands out as NTP', n.dhcp_defaults.ntp === 'global' ? 'the time sources this firewall uses' : 'the interface\'s address (this firewall)'),
      row('DHCP domain and lease', `${n.dhcp_defaults.domain || 'none'} · ${n.dhcp_defaults.lease}`))),
    // The test makes the node resolve and reach out: the diagnose action.
    S.who?.can?.diagnose ? [el('h3', { text: 'Test' }), el('div', { class: 'naming-form' }, name, test), out] : null);
}

// hostDiscovery is a host's "Seen on the network" (docs/webui-concept-4.md
// §2.4): for each of its addresses, whether the device is seen now, and
// the scans that found it with the ports each saw, newest first; a change
// of the open ports between the last two scans is pointed out.
async function hostDiscovery(obj) {
  const addrs = (obj.addresses || []).filter(a => /^[\d.]+$|^[0-9a-f:]+$/i.test(a));
  if (!addrs.length) return null;
  const devices = (window.Testudo.liveState()?.devices || []);
  const parts = [];
  for (const ip of addrs.slice(0, 8)) {
    const dev = devices.find(d => d.ip === ip);
    const r = await api('GET', '/scans?address=' + encodeURIComponent(ip));
    const seen = r.ok ? r.data || [] : [];
    const ports = s => (s.seen.ports || []).join(', ') || 'none open';
    const drift = seen.length > 1 && ports(seen[0]) !== ports(seen[1]) ? el('p', { class: 'cfg-planned', text: `Its open ports changed: ${ports(seen[1])} → ${ports(seen[0])}.` }) : null;
    parts.push(el('h4', { class: 'mono', text: ip }),
      el('p', { class: dev ? '' : 'dim', text: dev ? `Seen now${dev.iface ? ' on ' + dev.iface : ''}${dev.mac ? ' as ' + dev.mac : ''}${dev.vendor ? ' (' + dev.vendor + ')' : ''}.` : 'Not seen on the network now.' }),
      drift,
      seen.length ? el('ul', { class: 'host-seen' }, seen.slice(0, 5).map(s => el('li', {},
        el('a', { href: '#/live/scans?open=' + encodeURIComponent(s.scan.id), text: TQ.absolute(s.scan.started) }),
        el('span', { class: 'dim', text: ` · ${s.scan.target} · ports ${ports(s)}${s.seen.os ? ' · ' + s.seen.os : ''}` }))))
        : Empty.node('inventory.unscanned', { compact: true }));
  }
  return el('section', { class: 'cfg-card' }, el('h3', { text: 'Seen on the network' }), parts);
}

// dhcpPrefill is a scope for the interface's first IPv4 network: the pool
// is its upper half less the last ten addresses, the router is the
// interface, DNS and NTP follow the DHCP defaults of the node settings
// (docs/webui-concept-4.md §5.2, ADR 0015).
function dhcpPrefill(obj, naming) {
  const cidr = (obj.addresses || []).find(a => /^\d+\.\d+\.\d+\.\d+\/\d+$/.test(a));
  if (!cidr) return null;
  const [ip, bits] = cidr.split('/'), n = Number(bits);
  if (n < 8 || n > 29) return null;
  const num = ip.split('.').reduce((a, o) => a * 256 + Number(o), 0);
  const size = 2 ** (32 - n), net = num - (num % size), last = net + size - 1;
  const str = x => [24, 16, 8, 0].map(s => Math.floor(x / 2 ** s) % 256).join('.');
  const from = net + size / 2, to = last - 10;
  const d = naming?.dhcp_defaults || {};
  const plain = l => (l || []).map(s => s.address.split(/[@#]/)[0]).filter(a => /^[\d.]+$/.test(a));
  const dns = d.dns === 'custom' ? d.dns_servers || [] : d.dns === 'global' ? plain(naming?.dns?.servers) : [ip];
  const ntp = d.ntp === 'global' ? (naming?.time?.servers || []).map(s => s.address).filter(a => /^[\d.]+$/.test(a)) : [ip];
  const lease = /^(\d+)(h|m|s)$/.exec(d.lease || '');
  return {
    name: `${obj.name}-dhcp`, enabled: true, interface: obj.id, scope: obj.scope, subnet: `${str(net)}/${n}`,
    pools: to > from ? [`${str(from)}-${str(to)}`] : [], router: ip, dns_servers: dns.length ? dns : [ip], ntp_servers: ntp.length ? ntp : [ip],
    ...(d.domain ? { domain: d.domain } : {}),
    ...(lease ? { lease_seconds: Number(lease[1]) * { h: 3600, m: 60, s: 1 }[lease[2]] } : {}),
  };
}

// interfaceServices is the Services section of an interface: DHCP, router
// advertisements, DNS and NTP on it, each on or off with a way to it.
async function interfaceServices(obj) {
  const kinds = ['dhcp_scope', 'router_advert', 'dhcp_relay', 'dns_resolver', 'ntp_service'].filter(k => S.byKind[k] && can(S.byKind[k], 'read'));
  const [lists, naming] = await Promise.all([Promise.all(kinds.map(async k => [k, (await api('GET', '/' + S.byKind[k].plural)).data || []])).then(Object.fromEntries),
    api('GET', '/settings/effective').then(r => (r.ok ? r.data : null))]);
  const rid = r => (typeof r === 'string' ? r : r?.id);
  const here = k => (lists[k] || []).filter(o => rid(o.interface) === obj.id || (o.interfaces || []).some(r => rid(r) === obj.id));
  const link = (k, o) => el('a', { href: `#/${S.byKind[k].plural}/${o.id}`, text: o.name });
  const writable = k => S.byKind[k] && can(S.byKind[k], 'write');
  const row = (what, k, detail, off) => {
    const on = here(k);
    return el('tr', {}, el('th', { text: what }),
      el('td', {}, on.length ? on.flatMap((o, i) => [i ? ', ' : null, link(k, o), detail ? ` ${detail(o)}` : null]).filter(Boolean) : off()));
  };
  const dhcpOff = () => {
    const pre = dhcpPrefill(obj, naming);
    if (!writable('dhcp_scope')) return 'off';
    if (!pre) return 'off: the interface has no IPv4 network to hand out';
    return el('button', { type: 'button', text: 'Enable DHCP here', title: `A scope for ${pre.subnet}, pool ${pre.pools[0] || 'none'}; you check it before it is saved`,
      onclick: () => { S.prefill = { kind: 'dhcp_scope', values: pre }; location.hash = '#/dhcp-scopes/new'; } });
  };
  // DNS and NTP: one service usually answers on several interfaces; this
  // one is added to it.
  const join = k => () => {
    const all = lists[k] || [];
    if (!writable(k)) return 'off';
    if (all.length !== 1) return el('a', { href: `#/${S.byKind[k].plural}${all.length ? '' : '/new'}`, text: all.length ? 'off: add it to one of them' : 'off: create one' });
    const svc = all[0];
    return el('button', { type: 'button', text: `Serve here (${svc.name})`, onclick: ev => Feedback.busy(ev.currentTarget, async () => {
      const r = await api('PUT', `/${S.byKind[k].plural}/${svc.id}`, { ...svc, interfaces: [...(svc.interfaces || []).map(rid), obj.id] }, { 'If-Match': `"${svc.version}"` });
      if (!r.ok) return toast(problem(r, `${obj.name} could not be added to ${svc.name}`), 'err');
      afterWrite(r);
      toast(`${svc.name} now serves ${obj.name}${keep()}`);
    }) });
  };
  if (!kinds.length) return null;
  return el('section', { class: 'cfg-card' }, el('h3', { text: 'Services' }),
    el('table', { class: 'cfg-table kv' }, el('tbody', {},
      kinds.includes('dhcp_scope') ? row('DHCP', 'dhcp_scope', o => `${o.subnet}${o.pools?.length ? ' · ' + o.pools.join(', ') : ''}`, dhcpOff) : null,
      kinds.includes('dhcp_relay') && here('dhcp_relay').length ? row('DHCP relay', 'dhcp_relay', o => '→ ' + (o.servers || []).join(', '), () => 'off') : null,
      kinds.includes('router_advert') ? row('Router advertisements', 'router_advert', null, () => 'off') : null,
      kinds.includes('dns_resolver') ? row('DNS', 'dns_resolver', null, join('dns_resolver')) : null,
      kinds.includes('ntp_service') ? row('NTP', 'ntp_service', null, join('ntp_service')) : null)));
}

// referencesPanel is an object's References tab: what uses it and what it
// uses, up to three steps away, grouped by kind, each one a sentence with
// the role of the reference ("rule ssh matches traffic from this"), and
// whether it is a reference (direct: it blocks deleting), made with it
// (generated) or derived from addresses (derived: it warns, never
// blocks). A graph shows the same as columns by distance.
async function referencesPanel(form, obj) {
  const st = { dir: 'used_by', depth: 1, q: '', graph: false };
  const out = el('div', { class: 'refs' });
  const body = el('div');
  const HOW = { direct: 'reference', generated: 'made with it', derived: 'by address' };
  const kindTitle = k => lc(S.byKind[k]?.title || String(k).replace(/_/g, ' '));
  async function paint() {
    // A refresh keeps what is shown until the answer is there.
    const stop = body.childElementCount ? Feedback.updating(body) : Feedback.later(body);
    const r = await api('GET', `/${form.plural}/${obj.id}/references?direction=${st.dir}&depth=${st.depth}`);
    stop();
    if (!r.ok) return fill(body, el('p', { class: 'err', text: problem(r, 'The references could not be read') }));
    const q = st.q.toLowerCase();
    const items = (r.data.items || []).filter(x => !q || [x.name, x.kind, x.phrase, x.how, x.via, x.field].some(v => (v || '').toLowerCase().includes(q)));
    if (!items.length) return fill(body, q ? Empty.filtered(st.q, () => { filter.value = ''; st.q = ''; paint(); }) : Empty.node(st.dir === 'used_by' ? 'objects.usedBy' : 'objects.uses', { vars: { kind: lc(form.title) }, compact: true }));
    if (st.graph) return fill(body, refGraph(obj, items));
    const names = Object.fromEntries(items.map(x => [x.id, x.name]));
    const sentence = x => {
      const what = x.phrase || (x.how === 'generated' ? 'was made with' : x.how === 'derived' ? 'lies in' : 'refers to');
      const via = x.depth > 1 ? el('span', { class: 'dim', text: ` (through ${names[x.from] || x.from.slice(0, 8)})` }) : null;
      return st.dir === 'used_by'
        ? [pill(x.kind, x.id, x.name), ` ${x.how === 'generated' ? 'was made with' : x.how === 'derived' ? 'has an address in' : what} `, x.depth > 1 ? 'it' : 'this', via]
        : ['This ', x.how === 'generated' ? 'was made with' : x.how === 'derived' ? 'has an address in' : what, ' ', pill(x.kind, x.id, x.name), via];
    };
    const groups = {};
    for (const x of items) (groups[x.kind] ||= []).push(x);
    fill(body, Object.entries(groups).sort((a, b) => kindTitle(a[0]).localeCompare(kindTitle(b[0]))).map(([k, list]) =>
      el('section', { class: 'refs-group' }, el('h3', {}, kindTitle(k), el('span', { class: 'dim', text: ` ${list.length}` })),
        el('ul', { class: 'refs-list' }, list.map(x => el('li', { class: 'ref-' + x.how },
          sentence(x), el('span', { class: 'ref-how', title: x.how === 'direct' ? 'A reference: it has to go before this can be deleted' : x.how === 'derived' ? 'Worked out from addresses; changing this warns, it does not block' : 'Made together with it', text: HOW[x.how] }),
          x.via ? el('span', { class: 'dim mono', text: ' ' + x.via }) : null,
          x.how === 'direct' && x.field ? el('span', { class: 'dim mono', text: ' ' + x.field }) : null))))));
  }
  const seg = (name, opts, cur, set) => el('div', { class: 'rule-views', role: 'group', 'aria-label': name },
    opts.map(([v, label]) => el('button', { type: 'button', class: v === cur() ? 'active' : '', 'aria-pressed': String(v === cur()), text: label,
      onclick: ev => { set(v); for (const b of ev.target.parentElement.children) { b.classList.toggle('active', b === ev.target); b.setAttribute('aria-pressed', String(b === ev.target)); } paint(); } })));
  const filter = el('input', { type: 'search', class: 'refs-filter', placeholder: 'Filter', 'aria-label': 'Filter the references',
    oninput: () => { st.q = filter.value; paint(); } });
  fill(out, el('div', { class: 'refs-tools' },
    seg('Direction', [['used_by', 'Used by'], ['uses', 'Uses']], () => st.dir, v => { st.dir = v; }),
    seg('Steps away', [[1, '1 step'], [2, '2 steps'], [3, '3 steps']], () => st.depth, v => { st.depth = v; }),
    seg('Show', [[false, 'List'], [true, 'Graph']], () => st.graph, v => { st.graph = v; }), filter), body);
  await paint();
  return out;
}

// refGraph draws the references as columns by distance, with lines from
// each object to the one it was reached through.
function refGraph(obj, items) {
  const NS = 'http://www.w3.org/2000/svg';
  const svg = (tag, attrs, text) => { const n = document.createElementNS(NS, tag); for (const [k, v] of Object.entries(attrs)) n.setAttribute(k, v); if (text != null) n.textContent = text; return n; };
  const cols = [[{ id: obj.id, name: obj.name, how: 'self' }]];
  for (const x of items) (cols[x.depth] ||= []).push(x);
  const W = 210, H = 26, pad = 8, height = Math.max(...cols.map(c => c.length)) * (H + pad) + pad;
  const pos = {};
  cols.forEach((c, i) => c.forEach((x, j) => { if (!pos[x.id]) pos[x.id] = { x: pad + i * (W + 60), y: pad + j * (H + pad) }; }));
  const root = svg('svg', { class: 'ref-graph', width: cols.length * (W + 60), height, role: 'img', 'aria-label': `${items.length} references, as a graph` });
  for (const x of items) {
    const a = pos[x.from], b = pos[x.id];
    if (a && b) root.append(svg('path', { class: 'edge edge-' + x.how, d: `M${a.x + W},${a.y + H / 2} C${a.x + W + 30},${a.y + H / 2} ${b.x - 30},${b.y + H / 2} ${b.x},${b.y + H / 2}` }));
  }
  const drawn = new Set();
  cols.flat().forEach(x => {
    if (drawn.has(x.id)) return;
    drawn.add(x.id);
    const p = pos[x.id];
    const g = svg('a', { href: x.how === 'self' ? '#' : `#/${S.byKind[x.kind]?.plural || ''}/${x.id}` });
    g.append(svg('rect', { class: 'node node-' + x.how, x: p.x, y: p.y, width: W, height: H, rx: 2 }),
      svg('text', { x: p.x + 8, y: p.y + 17 }, `${x.kind ? lc(S.byKind[x.kind]?.title || x.kind) + ' · ' : ''}${x.name || ''}`.slice(0, 30)));
    root.append(g);
  });
  return el('div', { class: 'ref-graph-wrap' }, root);
}

async function historyPanel(form, obj) {
  const r = await api('GET', `/history?kind=${form.kind}&id=${obj.id}&limit=50`);
  if (!r.ok) return el('p', { class: 'dim', text: r.data?.message || 'The history is not available to you.' });
  if (!(r.data || []).length) return Empty.node('objects.history', { compact: true });
  return el('table', { class: 'cfg-table' },
    el('thead', {}, el('tr', {}, ['Record', 'When', 'Who', 'What', ''].map(t => el('th', { text: t })))),
    el('tbody', {}, r.data.map(rec => {
      const c = (rec.changes || []).find(x => x.kind === form.kind && x.id === obj.id) || {};
      return el('tr', {}, el('td', { class: 'mono', text: String(rec.index) }), el('td', { text: new Date(rec.time).toLocaleString() }),
        el('td', { text: rec.actor || '' }), el('td', { text: c.type || '' }),
        el('td', {}, can(form, 'write') ? el('button', { type: 'button', text: 'Revert', title: 'Undo this record through a new change',
          onclick: async () => {
            const res = await api('POST', `/history/${rec.index}/revert`, {});
            if (res.ok) { afterWrite(res); toast('Reverted'); route(); } else toast(res.data?.message || 'Could not revert', 'err'); // nav: the operator reverted a change
          } }) : null));
    })));
}

// removeObject deletes after the user typed the name, and only when nothing
// refers to the object any more; what does is shown first.
async function removeObject(form, obj, status, done) {
  // A host others derive from offers to detach or delete them with it.
  if (form.kind === 'host' && typeof hostRelease === 'function' && !status.querySelector('.host-release') && await hostRelease(obj, status, done)) return;
  const used = await api('GET', `/${form.plural}/${obj.id}/used-by`);
  if ((used.data || []).length) {
    fill(status, el('p', { class: 'err', text: `${obj.name} is still used by these; change them first:` }),
      el('ul', { class: 'refs-list' }, used.data.map(u => el('li', {}, pill(u.kind, u.id, u.name, u.field)))));
    return;
  }
  if (!status.querySelector('.confirm-delete')) {
    // What does not block the delete but changes with it: objects made
    // with it, and objects whose addresses lie in its networks.
    const soft = ((await api('GET', `/${form.plural}/${obj.id}/references?direction=used_by`)).data?.items || []).filter(x => x.how !== 'direct');
    if (soft.length) status.append(el('div', { class: 'cfg-planned' }, el('p', { text: `Deleting ${obj.name} also concerns:` }),
      el('ul', { class: 'refs-list' }, soft.map(x => el('li', {}, pill(x.kind, x.id, x.name), ` ${x.how === 'generated' ? 'was made with it' : 'has an address in it'}`,
        x.via ? el('span', { class: 'dim mono', text: ' ' + x.via }) : null)))));
    const typed = el('input', { 'aria-label': `Type ${obj.name} to delete`, placeholder: obj.name, autocomplete: 'off' });
    const go = el('button', { type: 'button', class: 'danger', text: 'Delete for good', disabled: true, onclick: () => removeObject(form, obj, status, done) });
    typed.addEventListener('input', () => { go.disabled = typed.value !== obj.name; });
    const box = el('div', { class: 'confirm-delete' }, el('p', { text: `Type ${obj.name} to delete this ${lc(form.title)}.` }), typed, ' ', go);
    fill(status, box);
    typed.focus();
    // What it would stop, for what decides what passes.
    if (['filter_rule', 'zone', 'alias', 'firewall_policy', 'nat_rule'].includes(form.kind)) {
      const x = await impactOfDelete(form, obj);
      if (x && box.isConnected) box.append(impactView(x));
    }
    return;
  }
  const q = S.draft ? '?changeset=' + S.draft : '';
  const r = await api('DELETE', `/${form.plural}/${obj.id}${q}`, undefined, { 'If-Match': `"${obj.version}"` });
  if (r.ok) { afterWrite(r); if (done) done(); else location.hash = '#/' + form.plural; return; }
  const p = r.data || {};
  fill(status, el('p', { class: 'err', text: p.error === 'in_use' ? `${obj.name} is still used by:` : (p.message || `${obj.name} could not be deleted (HTTP ${r.status}).`) }));
  if (p.used_by) status.append(el('ul', {}, p.used_by.map(u => el('li', {}, el('a', { href: `#/${S.byKind[u.kind]?.plural}/${u.id}`, text: `${u.kind} "${u.name}"` }), ` (${u.field})`))));
}

// ---- WireGuard helpers ----------------------------------------------------

const b64 = bytes => btoa(String.fromCharCode(...new Uint8Array(bytes)));

// newClientKeypair makes a key pair for a client device in this browser, so
// the private key never leaves it. Browsers without X25519 fall back to the
// server, which returns the pair once and keeps nothing.
async function newClientKeypair() {
  try {
    const pair = await crypto.subtle.generateKey({ name: 'X25519' }, true, ['deriveBits']);
    const pub = await crypto.subtle.exportKey('raw', pair.publicKey);
    const pkcs8 = await crypto.subtle.exportKey('pkcs8', pair.privateKey);
    return { private_key: b64(pkcs8.slice(-32)), public_key: b64(pub), where: 'in this browser' };
  } catch {
    const r = await api('POST', '/wg/client-keypair');
    if (!r.ok) throw new Error(r.data?.message || 'key generation failed');
    return { ...r.data, where: 'on the node (this browser cannot)' };
  }
}

function loadScript(src) {
  return new Promise((resolve, reject) => {
    if (document.querySelector(`script[src="${src}"]`)) return resolve();
    document.head.append(el('script', { src, onload: resolve, onerror: reject }));
  });
}

// showClientConfig presents a peer's configuration. With secrets it is the
// complete file, shown this once; without, it has placeholders.
async function showClientConfig(host, peerID, secrets) {
  const r = await api('GET', `/wg-peers/${peerID}/client-config`);
  if (!r.ok) return fill(host, el('p', { class: 'err', text: r.data?.message || 'No client configuration.' }));
  let text = r.data.config;
  const complete = !!secrets?.private_key;
  if (secrets?.private_key) text = text.replace(r.data.private_key_placeholder, secrets.private_key);
  if (secrets?.preshared_key) text = text.replace(r.data.preshared_key_placeholder, secrets.preshared_key);
  const qr = el('div', { class: 'cfg-qr' });
  fill(host, el('h3', { text: 'Client configuration' }),
    el('p', { class: complete ? 'err' : 'dim', text: complete
      ? 'This is the only time the complete configuration is shown. The private key exists nowhere else.'
      : 'The private key stays on the device that generated it, and a preshared key is shown only when it is created.' }),
    el('pre', { text }),
    complete ? el('div', { class: 'actions' },
      el('a', { class: 'btn', download: 'wireguard.conf', href: 'data:text/plain;charset=utf-8,' + encodeURIComponent(text), text: 'Download' })) : null,
    complete ? qr : null);
  if (complete) {
    try {
      await loadScript('/static/vendor/qrcode.js');
      window.qrcode.stringToBytes = window.qrcode.stringToBytesFuncs['UTF-8'];
      const q = window.qrcode(0, 'M');
      q.addData(text, 'Byte'); q.make();
      qr.innerHTML = q.createSvgTag({ cellSize: 4, margin: 4, scalable: true });
      qr.querySelector('svg')?.setAttribute('width', '260');
    } catch { fill(qr, el('span', { class: 'dim', text: 'QR code unavailable; use the text or the download.' })); }
  }
}

// A credential's fields by type: the ones a type does not use are hidden,
// and the value is asked under the name the type gives it.
const CRED_FIELDS = { header: ['header'], query: ['param'], basic: ['username'], oauth2_client: ['token_url', 'client_id', 'scopes'], mtls: ['certificate'] };
const CRED_ASK = { bearer: 'Token', header: 'Key', query: 'Key', basic: 'Password', oauth2_client: 'Client secret', password: 'Password', psk: 'Pre-shared key' };

// credState says in a few words whether a credential can be used: its
// value, its expiry, when this node last used it and its last test.
function credState(o, tests, used) {
  const parts = [];
  let bad = false;
  if (o.type === 'mtls') parts.push(o.certificate ? 'certificate' : 'no certificate');
  else if (o.value_set) parts.push(`set ${new Date(o.set_at).toLocaleDateString()}${o.set_by ? ' by ' + o.set_by : ''}`);
  else { parts.push('no value'); bad = true; }
  if (o.expires) {
    const days = Math.ceil((new Date(o.expires + 'T23:59:59') - Date.now()) / 864e5);
    if (days < 0) { parts.push(`expired ${o.expires}`); bad = true; }
    else if (days <= 14) { parts.push(`expires in ${days} day${days === 1 ? '' : 's'}`); bad = true; }
    else parts.push(`until ${o.expires}`);
  }
  if (used) parts.push(`used ${TQ.ago(used)}`);
  const failed = (tests || []).filter(t => !t.ok);
  if (failed.length) { parts.push(`test failed for ${failed.map(t => t.name).join(', ')}`); bad = true; }
  else if ((tests || []).length) parts.push(`tested ${new Date(tests[0].at).toLocaleTimeString([], { hourCycle: 'h23' })}`);
  return { text: parts.join(' · '), bad };
}

// credHelpers: a credential's value is written and never shown. A new one
// takes it with the create, so nothing that needs it exists without it; an
// existing one has its value replaced and is tested here, for every object
// that uses it.
function credHelpers(obj, f, extras, ui) {
  const w = n => f.ws.find(x => x.field.name === n);
  const typeIn = w('type')?.input;
  const type = () => typeIn?.value || obj?.type || 'bearer';
  for (const n of ['value_set', 'set_at', 'set_by']) if (w(n)) w(n).node.hidden = true;
  const value = el('input', { type: 'password', autocomplete: 'new-password', spellcheck: 'false' });
  const ask = el('span', { class: 'lbl' });
  const valueRow = el('label', { class: 'cfg-field' }, ask, value,
    el('small', { text: obj ? 'Replaces the value now; the old one stops working here at once.' : 'Stored on the node, never shown again.' }));
  const shown = () => {
    const t = type(), own = CRED_FIELDS[t] || [];
    for (const n of Object.values(CRED_FIELDS).flat()) if (w(n)) w(n).node.hidden = !own.includes(n);
    ask.textContent = CRED_ASK[t] || 'Value';
    valueRow.hidden = t === 'mtls';
  };
  typeIn?.addEventListener('change', shown);
  shown();
  if (!obj) {
    value.addEventListener('input', () => { if (value.value) extras.value = value.value; else delete extras.value; });
    // Asked with the fields of its type, before scope and meta.
    const at = w('expires')?.node;
    if (at) { at.before(valueRow); return null; }
    return el('div', { class: 'cfg-extra' }, valueRow);
  }
  const results = el('div');
  const replace = el('button', { type: 'button', text: 'Replace the value', onclick: async () => {
    if (!value.value) return toast(`Enter the ${lc(ask.textContent)} first`, 'err');
    const r = await api('PUT', `/credentials/${obj.id}/value`, { value: value.value });
    if (!r.ok) return toast(problem(r, 'The value could not be stored'), 'err');
    value.value = '';
    afterWrite(r);
    toast('Value replaced');
    ui.reload(r.data);
  } });
  const test = el('button', { type: 'button', text: 'Test', title: 'Each object that uses it tries it the way it uses it', onclick: () => Feedback.busy(test, async () => {
    const stop = Feedback.later(results);
    const r = await api('POST', `/credentials/${obj.id}/test`);
    stop();
    if (!r.ok) return fill(results, el('p', { class: 'err', text: problem(r, 'The test did not run') }));
    const rows = r.data.results || [];
    fill(results, rows.length ? el('ul', { class: 'cred-tests' }, rows.map(t => el('li', { class: t.ok ? 'ok' : 'err' },
      pill(t.kind, t.id, t.name), el('span', { text: t.ok ? ' works' : ' ' + t.error }))))
      : Empty.node('objects.unused', { compact: true }));
  }) });
  const st = credState(obj, null);
  const state = el('p', { class: st.bad ? 'err' : 'dim', text: st.text });
  // When this node last used it comes from the node, not the object.
  api('GET', '/runtime').then(rt => {
    const used = rt.ok && rt.data?.credentials?.[obj.id]?.last_used;
    if (used) state.textContent = credState(obj, null, used).text;
  });
  return el('section', { class: 'cfg-card' },
    el('h3', { text: 'Value' }),
    state,
    valueRow, el('div', { class: 'actions' }, obj.type === 'mtls' ? null : replace, test), results);
}

// Dynamic DNS (ADR 0035): what an entry's state says, in one line, and
// whether it is in trouble. st is the node's runtime state of the entry.
const DDNS_STALE_MS = 15 * 60 * 1000;
function ddnsState(o, st) {
  if (!o.enabled) return { text: 'disabled', bad: false };
  if (!st) return { text: 'not looked at yet', bad: false };
  const t = d => new Date(d).toLocaleString([], { hourCycle: 'h23' });
  if (st.role === 'partner') return { text: 'the HA partner holds the address and updates', bad: false };
  if (st.role === 'no address') return { text: 'no address: ' + (st.error || 'the source has none'), bad: true };
  const parts = [];
  parts.push(st.published ? `${st.published}` : 'nothing published yet');
  if (st.current && st.current !== st.published) parts.push(`now ${st.current}`);
  if (st.updated_at) parts.push(`updated ${t(st.updated_at)}`);
  if (st.stopped) parts.push('stopped: ' + (st.answer || 'the provider refused'));
  else if (st.failures) parts.push(`${st.failures} failed · ${st.answer || ''} · next try ${t(st.next_try)}`);
  if (st.error) parts.push(st.error);
  if (st.warning) parts.push(st.warning);
  const stale = st.differ_since && Date.now() - new Date(st.differ_since).getTime() > DDNS_STALE_MS;
  return { text: parts.join(' · '), bad: !!(st.stopped || st.failures >= 2 || stale || st.error) };
}

// The fields each dynamic DNS provider uses; the others are hidden.
const DDNS_FIELDS = {
  dyndns2: ['server'], duckdns: ['server'], cloudflare: ['server', 'zone', 'ttl'], desec: ['server', 'zone', 'ttl'],
  rfc2136: ['server', 'zone', 'ttl', 'tsig_algorithm'],
  custom: ['ttl', 'custom_method', 'custom_url', 'custom_headers', 'custom_body', 'custom_success', 'custom_success_match', 'custom_stop'],
};
const DDNS_ALL = [...new Set(Object.values(DDNS_FIELDS).flat())];

// ddnsHelpers: the presets of dyndns2, the fields of the chosen provider
// and of the address source, and for a saved entry its state on this
// node with "Update now" (an operational action of its own, audited).
function ddnsHelpers(obj, f, ui) {
  const w = n => f.ws.find(x => x.field.name === n);
  const val = n => w(n)?.input?.value ?? obj?.[n] ?? '';
  const preset = el('select', { 'aria-label': 'Provider preset' }, el('option', { value: '', text: 'Choose a provider…' }));
  const presetRow = el('label', { class: 'cfg-field' }, el('span', { class: 'lbl', text: 'Preset' }), preset,
    el('small', { text: 'Fills the update URL of a provider that speaks dyndns2' }));
  api('GET', '/dynamic-dns/presets').then(r => {
    for (const p of (r.ok ? r.data : [])) preset.append(el('option', { value: p.server, text: p.label, title: p.note || '' }));
    const cur = val('server');
    if (cur) preset.value = cur;
  });
  preset.addEventListener('change', () => {
    const s = w('server')?.input;
    if (s && preset.value) { s.value = preset.value; s.dispatchEvent(new Event('input', { bubbles: true })); }
  });
  const shown = () => {
    const p = val('provider'), own = DDNS_FIELDS[p] || [];
    for (const n of DDNS_ALL) if (w(n)) w(n).node.hidden = !own.includes(n);
    presetRow.hidden = p !== 'dyndns2';
    const lookup = val('address_from') === 'lookup';
    if (w('interface')) w('interface').node.hidden = lookup;
    if (w('lookup_url')) w('lookup_url').node.hidden = !lookup;
  };
  w('provider')?.input?.addEventListener('change', shown);
  w('address_from')?.input?.addEventListener('change', shown);
  shown();
  w('server')?.node?.before(presetRow);
  if (!obj) return null;
  const state = el('p', { class: 'dim', text: 'Asking the node…' });
  const facts = el('dl', { class: 'cfg-facts' });
  const show = st => {
    const s = ddnsState(obj, st);
    state.className = s.bad ? 'err' : 'dim';
    state.textContent = s.text;
    const t = d => d ? new Date(d).toLocaleString([], { hourCycle: 'h23' }) : '—';
    fill(facts, [['Published address', st?.published || '—'], ['Current address', st?.current || '—'], ['Last update', t(st?.updated_at)],
      ["The provider's answer", st?.answer || '—'], ['Next refresh', t(st?.next_refresh)]].flatMap(([k, v]) => [el('dt', { text: k }), el('dd', { class: 'mono', text: v })]));
  };
  api('GET', '/runtime').then(rt => show(rt.ok ? rt.data?.dynamic_dns?.[obj.id] : null));
  const now = el('button', { type: 'button', text: 'Update now', title: 'Send the update at once, whatever is due; audited', onclick: () => Feedback.busy(now, async () => {
    const r = await api('POST', `/dynamic-dns/${obj.id}/update`);
    if (!r.ok) return toast(problem(r, 'The update was not sent'), 'err');
    show(r.data);
    toast(r.data.class === 'good' || r.data.class === 'nochg' ? `Updated: ${r.data.published}` : `The provider answered: ${r.data.answer}`, r.data.class === 'good' || r.data.class === 'nochg' ? '' : 'err');
  }) });
  return el('section', { class: 'cfg-card ddns-state' }, el('h3', { text: 'On this node' }), state, facts, el('div', { class: 'actions' }, now));
}

// certHelpers adds the two ways to get a certificate whose key lives on the
// node: issue one from the internal authority, or import one with its key.
// Either way the private key goes to the node's secret store and the form
// only receives the name of its entry.
function certHelpers(obj, f, extras) {
  const input = name => f.ws.find(w => w.field.name === name)?.input;
  const note = el('span', { class: 'dim' });
  const key = el('textarea', { rows: 6, placeholder: '-----BEGIN PRIVATE KEY-----', spellcheck: 'false', autocomplete: 'off' });
  const took = (data, text) => {
    extras.key_ref = data.key_ref;
    extras.not_after = data.not_after;
    if (input('source')) input('source').value = data.source;
    if (input('chain_pem')) input('chain_pem').value = data.chain_pem;
    note.textContent = text;
  };
  return el('div', { class: 'cfg-extra' },
    el('div', { class: 'actions' },
      el('button', { type: 'button', text: obj ? 'Issue again from the local authority' : 'Issue from the local authority', onclick: async () => {
        let domains;
        try { domains = f.collect().domains; } catch { domains = null; }
        if (!domains?.length) return toast('Enter the domains first', 'err');
        const r = await api('POST', '/pki/issue', { domains });
        if (!r.ok) return toast(problem(r, 'The certificate could not be issued'), 'err');
        took(r.data, `Issued, valid until ${new Date(r.data.not_after).toLocaleDateString()}. Save to use it.`);
      } }), note),
    el('details', {}, el('summary', { text: 'Import a certificate with its private key' }),
      el('p', { class: 'dim', text: 'Paste the certificate chain into the field above and the private key here. The key is checked against the certificate, stored on the node, and not shown again.' }),
      key,
      el('div', { class: 'actions' }, el('button', { type: 'button', text: 'Check and store the key', onclick: async () => {
        const chain = input('chain_pem')?.value;
        if (!chain || !key.value) return toast('Both the chain and the key are needed', 'err');
        const r = await api('POST', '/pki/import', { chain_pem: chain, key_pem: key.value });
        if (!r.ok) return toast(problem(r, 'The certificate could not be imported'), 'err');
        key.value = '';
        took(r.data, `Key stored; the certificate is valid until ${new Date(r.data.not_after).toLocaleDateString()}. Save to use it.`);
      } }))));
}

// wgHelpers adds the buttons that create key material for tunnels and peers.
function wgHelpers(form, obj, f, extras, ui) {
  const input = name => f.ws.find(w => w.field.name === name)?.input;
  const note = el('span', { class: 'dim' });
  if (form.kind === 'wg_tunnel') {
    return el('div', { class: 'actions' }, el('button', { type: 'button', text: obj ? 'Rotate the tunnel key' : 'Create the tunnel key on this node', onclick: async () => {
      const r = await api('POST', '/wg/tunnel-key');
      if (!r.ok) return toast(problem(r, 'The tunnel key could not be made'), 'err');
      input('public_key').value = r.data.public_key;
      extras.key_ref = r.data.key_ref;
      note.textContent = obj ? 'New key created. Saving puts it into effect; every client then needs the new public key.'
        : 'Key created on the node. The private key never leaves it; save to use it.';
    } }), note);
  }
  if (form.kind !== 'wg_peer') return null;
  const secrets = {};
  const done = ui.done;
  // After saving with fresh secrets, stay and show the complete file once.
  ui.done = saved => {
    if (!secrets.private_key || !saved?.id || S.draft) return done(saved);
    const host = el('div', { class: 'cfg-extra' });
    fill($('#cfg-main'), el('header', {}, el('h2', { text: `Peer ${saved.name} is ready` }), el('a', { href: '#/' + form.plural, text: 'Done' })), host);
    showClientConfig(host, saved.id, secrets);
  };
  return el('div', { class: 'actions' },
    el('button', { type: 'button', text: obj ? 'Rotate the key pair' : 'Generate a key pair', onclick: async () => {
      try {
        const pair = await newClientKeypair();
        secrets.private_key = pair.private_key;
        input('public_key').value = pair.public_key;
        note.textContent = `Key pair generated ${pair.where}. Save to see the client configuration.`;
      } catch (e) { toast(e.message, 'err'); }
    } }),
    el('button', { type: 'button', text: 'Add a preshared key', onclick: async () => {
      const r = await api('POST', '/wg/preshared-key');
      if (!r.ok) return toast(problem(r, 'The preshared key could not be made'), 'err');
      extras.preshared_ref = r.data.preshared_ref;
      secrets.preshared_key = r.data.preshared_key;
      note.textContent = 'Preshared key created. It is part of the client configuration shown after saving.';
    } }), note);
}

// dialog edits or creates an object on top of the current view.
// inlineCreate makes a referenced object in place, under the field that
// needs it: the form stays in view and no dialog stacks on another. It is
// a section of its own (a form cannot hold a form); Enter creates.
function inlineCreate(form, after, onSaved) {
  if (after.nextElementSibling?.classList.contains('inline-create')) return after.nextElementSibling.querySelector('input, select')?.focus();
  const f = buildForm(form, null, { writable: true });
  const status = el('div');
  const box = el('section', { class: 'inline-create', 'aria-label': `New ${lc(form.title)}` });
  const close = () => { box.remove(); after.querySelector('button')?.focus(); };
  const ui = { form: f, status, reload: () => {}, done: saved => { close(); onSaved(saved); } };
  const create = async () => {
    let body;
    try { body = f.collect(); } catch (e) { fill(status, el('p', { class: 'err', text: e.message })); return; }
    // A stable id lets the form reference the object even while it only
    // exists in a change set.
    body.id ||= uuid();
    const saved = await save(form, null, body, ui);
    if (saved) ui.done(saved);
  };
  box.addEventListener('keydown', e => {
    if (e.key === 'Enter' && e.target.matches('input')) { e.preventDefault(); e.stopPropagation(); create(); }
    else if (e.key === 'Escape') { e.stopPropagation(); close(); }
  });
  box.append(el('h4', { text: `New ${lc(form.title)}` }), f.node, status, el('div', { class: 'actions' },
    el('button', { type: 'button', class: 'primary', text: `Create ${lc(form.title)}`, onclick: create }),
    el('button', { type: 'button', text: 'Cancel', onclick: close })));
  after.after(box);
  box.querySelector('input, select, textarea')?.focus();
}

// ---- pending confirmation ------------------------------------------------

let confirmTimer = null;
const own = new Set();  // record indexes written from this page
function afterWrite(r) {
  if (r.status === 202) { toast('Added to the change set'); refreshDrafts(); return; }
  // An applied change set is gone from the drafts.
  refreshDrafts();
  lastDirect = false;
  if (r.headers.get('Testudo-Applied-Directly')) {
    // Nothing running changed (ADR 0017): no countdown; Undo reverts the
    // record.
    lastDirect = true;
    const index = r.headers.get('Testudo-Applied-Directly');
    Feedback.ok(`Change ${index} applied directly: nothing running changes.`, { undo: async () => {
      const u = await api('POST', `/history/${index}/revert`, {});
      if (!u.ok) toast(problem(u, `Change ${index} could not be undone`), 'err');
      else { afterWrite(u); toast(`Change ${index} undone${keep()}`); }
    } });
    return;
  }
  if (r.headers.get('Testudo-Pending')) {
    own.add(Number(r.headers.get('Testudo-Pending')));
    showPending(r.headers.get('Testudo-Confirm-By'));
  }
}
// keep ends a sentence about a write: whether it waits for confirmation
// or applied directly (the last write decides).
let lastDirect = false;
function keep() { return lastDirect ? ' (applied directly: nothing running changes).' : '; confirm within the countdown to keep it.'; }
window.keep = keep;
// impactLine says, before a commit, whether it will wait for
// confirmation and why (the server's answer to a plan, ADR 0017).
const STAGE_WORDS = { 'packet-filter': 'the firewall rules', routing: 'routing', interfaces: 'interfaces', services: 'DHCP, DNS or NTP', ips: 'the IPS',
  ha: 'high availability', ipsec: 'IPsec', 'load-balancer': 'load balancing', wireguard: 'WireGuard', xdp: 'early drop' };
function impactLine(im) {
  if (!im) return null;
  if (!im.confirm) return el('p', { class: 'cfg-planned', text: 'Applies directly: nothing running changes.' });
  const why = [...(im.stages || []).map(s => STAGE_WORDS[s] || s), ...(im.access || []).length ? ['who may sign in or what they may do'] : [], ...(im.cluster ? ['every change in a cluster'] : [])];
  const what = Array.from(new Set(why)).join(', ');
  return el('p', { class: 'cfg-planned', text: `Applies with a 60 s confirmation: it changes ${what}.` });
}
// The change is live. That this page still reaches the server is the proof
// that management access survived, so it confirms after a short pause in
// which the operator can still take the change back.
function showPending(deadline) {
  const bar = $('#cfg-pending');
  clearTimeout(confirmTimer);
  let left = 5;
  // The button is made once and only the text beside it changes, so a
  // focused "Roll back now" keeps its focus while the countdown runs.
  const text = document.createTextNode('');
  const back = el('button', { type: 'button', text: 'Roll back now', onclick: async () => {
    clearTimeout(confirmTimer);
    const r = await api('POST', '/apply/rollback', { reason: 'rolled back from the configuration page' });
    if (!r.ok) {
      toast('The change was not rolled back. ' + (r.data?.message || 'The server answered ' + r.status) + '. It rolls back by itself at ' + new Date(deadline).toLocaleTimeString() + ' unless confirmed.', 'err');
      return;
    }
    bar.hidden = true; toast('Rolled back'); route(); // nav: the operator rolled the change back
  } });
  fill(bar, text, back);
  const tick = async () => {
    if (left-- > 0) {
      text.data = `Applied. Confirming in ${left + 1} s (rolls back by itself at ${new Date(deadline).toLocaleTimeString()} otherwise) `;
      bar.hidden = false;
      confirmTimer = setTimeout(tick, 1000);
      return;
    }
    const r = await api('POST', '/apply/confirm');
    bar.hidden = true;
    toast(r.ok ? 'Change confirmed' : 'Could not confirm: ' + (r.data?.message || r.status), r.ok ? '' : 'err');
  };
  tick();
}

// ---- change sets and history ---------------------------------------------

async function refreshDrafts() {
  const r = await api('GET', '/changesets');
  const sets = r.data || [];
  paintDrafts(sets);
  return sets;
}

// paintDrafts is the header's draft chip (docs/webui-concept-4.md §3.5):
// while the user's change sets hold edits, "Drafts · 4 changes"; its menu
// reviews and commits each, or opens Changes.
function paintDrafts(sets) {
  const chip = document.getElementById('ctx-drafts');
  if (!chip) return;
  // The list says how many changes a set holds (ops is a count there).
  const count = c => (Array.isArray(c.ops) ? c.ops.length : Number(c.ops) || 0);
  const mine = sets.filter(c => c.owner === S.who?.name && count(c));
  const n = mine.reduce((k, c) => k + count(c), 0);
  chip.hidden = !n;
  chip.textContent = `Drafts · ${n} ${n === 1 ? 'change' : 'changes'}`;
  chip.onclick = () => popup(chip, [
    ...mine.map(c => ({ label: `Review ${c.name}`, hint: `${count(c)} ${count(c) === 1 ? 'change' : 'changes'}`,
      run: () => reviewChangeSet(c.id, c.name, () => refreshDrafts()) })),
    { label: 'All change sets', run: () => { location.hash = '#/changesets'; } },
  ], { label: 'Drafts' });
}

// pickChangeSet offers the change sets to add a change to, and a new one.
async function pickChangeSet(anchor, chosen) {
  const sets = await refreshDrafts();
  const name = el('input', { type: 'text', placeholder: 'Name of a new change set', 'aria-label': 'Name of a new change set' });
  const create = async () => {
    if (!name.value.trim()) return name.focus();
    const r = await api('POST', '/changesets', { name: name.value.trim() });
    if (!r.ok) return toast(r.data?.message || `The change set could not be created (HTTP ${r.status}).`, 'err');
    menu.close();
    chosen(r.data.id);
  };
  name.addEventListener('keydown', e => { if (e.key === 'Enter') { e.preventDefault(); create(); } });
  const menu = popup(anchor, [
    ...sets.map(c => ({ label: c.name, hint: `${c.ops} ${c.ops === 1 ? 'change' : 'changes'}`, run: () => chosen(c.id) })),
    { node: el('div', { class: 'cs-new' }, name, el('button', { type: 'button', text: 'Create and add', onclick: create })) },
  ], { label: 'Add to change set' });
}

function changeRows(changes) {
  const changed = c => {
    if (c.type !== 'update') return '';
    const keys = new Set([...Object.keys(c.before || {}), ...Object.keys(c.after || {})]);
    return [...keys].filter(k => !/^(version|updated_at|updated_by)$/.test(k) && JSON.stringify(c.before?.[k]) !== JSON.stringify(c.after?.[k])).join(', ');
  };
  return el('table', { class: 'cfg-table' }, el('tbody', {}, (changes || []).map(c =>
    el('tr', {}, el('td', { class: 'op-' + c.type, text: c.type }), el('td', { text: c.kind }), el('td', { text: c.name }), el('td', { class: 'dim', text: changed(c) })))));
}

async function changeSetsView() {
  const main = $('#cfg-main');
  const g = gen;
  const sets = await refreshDrafts();
  const out = el('div');
  const boxes = [];
  const chosen = () => boxes.filter(([, b]) => b.checked).map(([id]) => id);
  const run = async (path, note) => {
    if (!chosen().length) return toast('Select at least one change set', 'err');
    const r = await api('POST', path, { changesets: chosen(), note });
    if (!r.ok) return fill(out, el('p', { class: 'err', text: problem(r, 'The change sets could not be checked') }));
    if (path === '/impact') {
      fill(out, impactView(r.data));
    } else if (path === '/plan') {
      fill(out, el('h3', { text: 'Combined diff' }), impactLine(r.data.impact), changeRows(r.data.changes),
        ...Object.entries(r.data.rendered || {}).map(([stage, text]) => el('details', {}, el('summary', { text: 'Rendered: ' + stage }), el('pre', { text }))));
    } else { afterWrite(r); changeSetsView(); }
  };
  const cards = await Promise.all(sets.map(async c => {
    const v = (await api('GET', '/changesets/' + c.id)).data;
    const box = el('input', { type: 'checkbox' });
    boxes.push([c.id, box]);
    return el('section', { class: 'cfg-card' },
      el('header', {}, el('label', { class: 'inline' }, box, ' ', el('strong', { text: c.name })), el('span', { class: 'dim', text: ` by ${c.owner}` }),
        el('button', { text: 'Discard', onclick: async () => {
          const n = (v.changes || []).length;
          if (!await Feedback.confirm({ title: `Discard ${c.name}?`, danger: true, confirmLabel: 'Discard', typeToConfirm: n > 1 ? c.name : '',
            body: `Its ${n} ${n === 1 ? 'change is' : 'changes are'} dropped without being applied. This cannot be undone.` })) return;
          const d = await api('DELETE', '/changesets/' + c.id);
          if (!d.ok) return toast(problem(d, `${c.name} was not discarded`), 'err');
          toast(`${c.name} discarded`);
          changeSetsView();
        } })),
      v.problem ? el('p', { class: 'err', text: 'No longer applies: ' + v.problem }) : changeRows(v.changes));
  }));
  if (g !== gen) return;
  const name = el('input', { placeholder: 'Name of a new change set…', 'aria-label': 'Name of a new change set', autocomplete: 'off' });
  const note = el('input', { placeholder: 'Note for the history (optional)…', 'aria-label': 'Note for the history', autocomplete: 'off' });
  fill(main, el('header', {}, el('h2', { text: 'Change sets' })),
    el('p', { class: 'dim', text: 'Prepare changes without applying them, review the combined diff, then apply several change sets as one transaction.' }),
    // A change set gathers changes: a role that may change nothing is told
    // so, instead of a Create that is refused (#159).
    mayChangeSomething() ? el('div', { class: 'actions' }, name, el('button', { text: 'Create', onclick: async () => {
      const r = await api('POST', '/changesets', { name: name.value });
      if (!r.ok) return toast(r.data?.message || `The change set could not be created (HTTP ${r.status}).`, 'err');
      changeSetsView();
    } })) : el('p', { class: 'dim', text: 'Your role can view change sets but not make them: it may change nothing in the configuration.' }),
    ...(cards.length ? cards : [Empty.node('changes.sets')]),
    sets.length ? el('div', { class: 'actions' }, note,
      el('button', { text: 'Review combined diff', onclick: () => run('/plan') }),
      el('button', { text: 'Which connections would stop', title: 'Put every connection open now to the policy as it would be', onclick: () => run('/impact') }),
      el('button', { class: 'primary', text: 'Apply selected', onclick: () => run('/apply', note.value) })) : null,
    out);
}

// impactView says which of the connections open now a change would stop
// and which it would let through, with the rule before and after.
function impactView(x) {
  const rule = r => r ? pill('filter_rule', r.id, r.name) : el('span', { class: 'dim', text: 'the default' });
  const conn = c => `${c.proto} ${c.src}${c.src_port ? ':' + c.src_port : ''} → ${c.dst}${c.dst_port ? ':' + c.dst_port : ''}`;
  const table = list => el('table', { class: 'cfg-table' },
    el('thead', {}, el('tr', {}, ['Connection', 'Direction', 'Now', 'After'].map(t => el('th', { text: t })))),
    el('tbody', {}, list.map(c => el('tr', {}, el('td', { class: 'mono', text: conn(c) }), el('td', { text: c.direction }),
      el('td', {}, el('span', { class: 'act act-' + c.before, text: c.before }), ' by ', rule(c.was)),
      el('td', {}, el('span', { class: 'act act-' + c.after, text: c.after }), ' by ', rule(c.now))))));
  const more = (n, shown) => n > shown ? el('p', { class: 'dim', text: `and ${n - shown} more` }) : null;
  return el('div', { class: 'impact' },
    el('h3', { text: 'Connections open now' }),
    el('p', { class: x.stopped_total ? 'err' : 'dim', text: x.stopped_total
      ? `${x.stopped_total} of the ${x.checked} connections open now would stop.`
      : `None of the ${x.checked} connections open now would stop.` }),
    x.stopped.length ? [table(x.stopped), more(x.stopped_total, x.stopped.length)] : null,
    x.opened_total ? [el('p', { text: `${x.opened_total} that are refused now would pass.` }), table(x.opened), more(x.opened_total, x.opened.length)] : null);
}

// impactOfDelete asks which connections deleting an object would stop:
// the deletion goes into a change set of its own for the question and the
// set is discarded at once.
async function impactOfDelete(form, obj) {
  const cs = await api('POST', '/changesets', { name: `what deleting ${obj.name} would stop` });
  if (!cs.ok) return null;
  try {
    const d = await api('DELETE', `/${form.plural}/${obj.id}?changeset=${cs.data.id}`, undefined, { 'If-Match': `"${obj.version}"` });
    if (!d.ok) return null;
    const r = await api('POST', '/impact', { changesets: [cs.data.id] });
    return r.ok ? r.data : null;
  } finally {
    await api('DELETE', '/changesets/' + cs.data.id);
  }
}

async function historyView() {
  const g = gen;
  const r = await api('GET', '/history?limit=50');
  if (g !== gen) return;
  fill($('#cfg-main'), el('header', {}, el('h2', { text: 'History' })),
    ...(r.data || []).map(rec => el('section', { class: 'cfg-card' },
      el('header', {}, el('strong', { text: `#${rec.index} ${rec.type}` }),
        el('span', { class: 'dim', text: ` ${new Date(rec.time).toLocaleString()} · ${rec.actor}${rec.note ? ' · ' + rec.note : ''}` }),
        (rec.changes || []).length ? el('button', { text: 'Revert', onclick: async () => {
          if (!await Feedback.confirm({ title: `Revert change #${rec.index}?`, confirmLabel: 'Revert',
            body: `A new change undoes the ${(rec.changes || []).length} object changes of #${rec.index}; it applies like any change and waits for your confirmation.` })) return;
          const x = await api('POST', `/history/${rec.index}/revert`);
          if (x.ok) { afterWrite(x); historyView(); } else toast(problem(x, 'The record could not be reverted'), 'err');
        } }) : null),
      changeRows(rec.changes))));
}

// clusterView is the cluster as this member sees it: who is in it, who
// leads, what each member runs, and whether changes can be made at all.
async function clusterView() {
  const g = gen;
  const [r, rt] = await Promise.all([api('GET', '/cluster'), api('GET', '/runtime')]);
  if (g !== gen) return;
  const main = $('#cfg-main'), c = r.data || {}, fab = rt.data?.fabric;
  const head = el('header', {}, el('h2', { text: 'Cluster' }));
  if (!r.ok) return fill(main, head, el('p', { class: 'err', text: problem(r, 'The state of the cluster could not be read') }));
  const act = async (method, path, body, done) => {
    const x = await api(method, path, body);
    if (!x.ok) return toast(problem(x, 'The cluster did not take the change'), 'err');
    done ? done(x.data) : clusterView();
  };
  const admin = (S.who?.permissions || []).some(p => p === '*:write' || p === 'cluster:write');
  if (!c.enabled) {
    return fill(main, head, Empty.node('cluster.alone'),
      fabricSection(fab, rt.data?.routing?.bgp), haSection(rt.data?.ha));
  }
  if (!c.member) {
    const token = el('textarea', { rows: 3, placeholder: 'tdj1.…', spellcheck: 'false' });
    return fill(main, head,
      el('p', { text: 'This node is ready for a cluster and belongs to none.' }),
      admin ? el('section', { class: 'cfg-card' }, el('h3', { text: 'Start a new cluster here' }),
        el('p', { class: 'dim', text: 'This node becomes the first member. Its configuration becomes the cluster\'s.' }),
        el('button', { type: 'button', class: 'primary', text: 'Start a cluster', onclick: async () => { if (await Feedback.confirm({ title: 'Start a cluster?', confirmLabel: 'Start a cluster',
          body: 'This node becomes the first member of a new cluster. Others join it with a join token; the model is replicated to them.' })) act('POST', '/cluster/init'); } })) : null,
      admin ? el('section', { class: 'cfg-card' }, el('h3', { text: 'Join an existing cluster' }),
        el('p', { class: 'dim', text: 'Paste a join token from a member of that cluster. This node has to be empty; it receives the cluster\'s configuration.' }),
        token, el('div', { class: 'actions' }, el('button', { type: 'button', text: 'Join', onclick: () => act('POST', '/cluster/join', { token: token.value }) }))) : null);
  }
  const st = c.stats || {};
  const voters = (c.members || []).filter(m => m.role !== 'non-voter').length;
  const warn = [];
  if (!c.quorum) warn.push('This member cannot reach a majority. It keeps running its last configuration and accepts no changes.');
  if (st.halted) warn.push('This member stopped following the cluster: ' + st.halted);
  if (c.quorum && voters === 2) warn.push('Two voters cannot survive the loss of either: one alone is not a majority. Add a third voter at another location; a small witness is enough.');
  if (c.quorum && voters % 2 === 0 && voters > 2) warn.push(`${voters} voters tolerate no more failures than ${voters - 1} would. Use three or five.`);
  const ov = c.override;
  const tokenOut = el('div');
  const mkToken = voter => act('POST', '/cluster/token', { voter, ttl_minutes: 30 }, d => fill(tokenOut,
    el('p', { text: `Join token for a ${voter ? 'voter' : 'member without a vote'}, good once and for 30 minutes:` }), el('pre', { class: 'cfg-secret', text: d.token })));
  const stateText = m => ({ applied: 'applied', pending: 'not there yet', failed: 'failed', drift: 'differs', unknown: 'no report' }[m.state] || m.state)
    + (m.result ? ` · record ${m.result.index}` : '') + (m.result?.error ? ` · ${m.result.error}` : '') + (m.result?.drift ? ` · ${m.result.drift}` : '');
  fill(main, head,
    warn.map(w => el('p', { class: 'err', text: w })),
    ov ? el('section', { class: 'cfg-card' }, el('h3', { text: 'Local override in force on this member' }),
      el('p', { text: `${ov.actor} changed what runs here on ${new Date(ov.at).toLocaleString()}: "${ov.reason}". The configuration was not changed, and this member does not follow the cluster until the override is resolved.` }),
      el('pre', { text: JSON.stringify(ov.ops, null, 1) }),
      admin ? el('button', { type: 'button', text: 'Resolve: go back to the cluster\'s configuration', onclick: async () => {
        if (await Feedback.confirm({ title: 'End the override?', danger: true, confirmLabel: 'Go back to the cluster', typeToConfirm: 'end override',
          body: 'This member drops the local changes shown above and runs the cluster\'s configuration again.',
          impact: ['Make the changes again as a normal change if they should stay'] })) act('DELETE', '/cluster/override');
      } }) : null) : null,
    el('p', { class: 'dim', text: `This member: ${c.id} · leader: ${c.leader || 'none'} · term ${st.term ?? '-'} · committed ${st.commit_index ?? '-'} · applied ${st.applied_index ?? '-'} · configuration record ${c.model_index}` +
      (c.pending ? ` · change ${c.pending.index} by ${c.pending.actor} waits for confirmation` : '') +
      (c.rollout && c.rollout.phase === 'canary' ? ` · rollout: only ${c.rollout.canary} so far` : '') +
      (c.cert_expiry ? ` · certificate until ${new Date(c.cert_expiry).toLocaleDateString()}` : '') }),
    c.member && !c.sign_ins_moved && (c.sign_ins_held_by || []).length ? el('div', { class: 'banner banner-warning', role: 'status' },
      el('p', { text: `The leader checks every sign-in once every member runs this build; ${c.sign_ins_held_by.join(', ')} does not yet: upgrade it.` }),
      admin && c.quorum ? el('button', { type: 'button', text: 'Move sign-ins without it', onclick: async () => {
        if (await Feedback.confirm({ title: 'Move sign-ins to the leader?', danger: true, confirmLabel: 'Move sign-ins', typeToConfirm: 'move sign-ins',
          body: 'From now on the leader checks every sign-in, for good. Members of an older build can no longer announce themselves, and no node of such a build joins.',
          impact: [`${c.sign_ins_held_by.join(', ')} stops taking part until it is upgraded`, 'Everyone signs in once more'] })) act('POST', '/cluster/sign-ins/move');
      } }) : null) : null,
    el('table', { class: 'cfg-table' },
      el('thead', {}, el('tr', {}, ['Member', 'Role', 'Configuration', 'Build', 'Address', ''].map(h => el('th', { text: h })))),
      el('tbody', {}, (c.members || []).map(m => el('tr', {},
        el('td', { text: m.name || m.id }), el('td', { text: m.in_group ? m.role : 'left' }),
        el('td', { class: m.state === 'failed' || m.state === 'drift' ? 'err' : '', text: stateText(m) }),
        el('td', { class: 'dim', text: m.build || '' }), el('td', { class: 'dim', text: m.raft || '' }),
        el('td', {}, admin && c.quorum && m.id !== c.leader ? [
          m.role === 'non-voter' ? el('button', { type: 'button', text: 'Make voter', onclick: () => act('POST', `/cluster/members/${encodeURIComponent(m.id)}/promote`) })
            : el('button', { type: 'button', text: 'Take vote', onclick: () => act('POST', `/cluster/members/${encodeURIComponent(m.id)}/demote`) }),
          el('button', { type: 'button', text: 'Remove', onclick: async () => { if (await Feedback.confirm({ title: `Remove ${m.id}?`, danger: true, confirmLabel: 'Remove member', typeToConfirm: m.id,
            body: `${m.id} leaves the cluster and its certificate is revoked; it must join again with a new token.`,
            impact: ['It stops receiving the model and changes', 'The quorum is counted without it'] })) act('DELETE', `/cluster/members/${encodeURIComponent(m.id)}`); } }),
        ] : null))))),
    admin && c.quorum ? el('div', { class: 'actions' },
      el('button', { type: 'button', text: 'Token for a voter', onclick: () => mkToken(true) }),
      el('button', { type: 'button', text: 'Token for a member without a vote', onclick: () => mkToken(false) }),
      el('button', { type: 'button', text: 'Hand over leadership', onclick: () => act('POST', '/cluster/transfer') })) : null,
    tokenOut,
    el('p', { class: 'dim', text: 'Voters decide: keep three or five, at three locations or more. Members without a vote receive the configuration and do not affect the majority.' }),
    fabricSection(fab, rt.data?.routing?.bgp), haSection(rt.data?.ha));
}

// siteFlowsView lists connections seen at more than one member: where each
// saw it, on which interface and tunnel, over which fabric path. Every
// member's flows are fetched when the view is opened; nothing of it is
// replicated.
async function siteFlowsView() {
  const g = gen;
  const r = await api('GET', '/flows/sites');
  if (g !== gen) return;
  const main = $('#cfg-main'), head = el('header', {}, el('h2', { text: 'Flows across sites' }),
    el('button', { type: 'button', text: 'Refresh', onclick: () => siteFlowsView() }));
  if (!r.ok) return fill(main, head, el('p', { class: 'err', text: problem(r, 'The flows across sites could not be read') }));
  const nodes = r.data.nodes || [], conns = r.data.connections || [];
  const fmt = n => n >= 1e9 ? (n / 1e9).toFixed(1) + ' GB' : n >= 1e6 ? (n / 1e6).toFixed(1) + ' MB' : n >= 1e3 ? (n / 1e3).toFixed(1) + ' kB' : n + ' B';
  const where = s => [s.attrs?.zone, s.attrs?.tunnel === 'fabric' ? `fabric → ${s.attrs.peer || '?'} via ${s.attrs.path || '?'}${s.attrs.carrier ? ' (encrypted)' : ''}` : s.attrs?.tunnel,
    s.attrs?.pre_nat && s.attrs?.post_nat ? 'NAT ⇒ ' + s.attrs.post_nat.replace(/^\S+ /, '') : ''].filter(Boolean).join(' · ');
  fill(main, head,
    el('p', { class: 'dim', text: 'Members asked: ' + nodes.map(n => `${n.node}${n.site ? ' (' + n.site + ')' : ''}: ${n.error ? 'no answer, ' + n.error : n.flows + ' flows'}`).join(' · ') }),
    conns.length ? el('table', { class: 'cfg-table' },
      el('thead', {}, el('tr', {}, ['Connection', 'Sites', 'Path', 'Bytes', 'Seen at'].map(h => el('th', { text: h })))),
      el('tbody', {}, conns.slice(0, 200).map(c => el('tr', {},
        el('td', { text: `${c.proto} ${c.a} → ${c.b}` }), el('td', { text: (c.sites || []).join(', ') }),
        el('td', { text: (c.paths || []).join(', ') }), el('td', { text: fmt(c.bytes || 0) }),
        el('td', {}, (c.sightings || []).map(s => el('div', { class: 'dim', text: `${s.node} ${s.iface || '(socket)'}${where(s) ? ' · ' + where(s) : ''}` }))))))) :
      Empty.node('traffic.cluster'));
}

// credentialsCard shows whether a local user has a password and a second
// factor, and lets an administrator set them. Nothing secret comes back
// except a new second factor's otpauth URI, shown once.
async function credentialsCard(host, obj, writable) {
  const r = await api('GET', `/users/${obj.id}/credentials`);
  const c = r.ok ? r.data : {};
  const out = el('div');
  const act = async (method, path, body, after) => {
    const x = await api(method, path, body);
    if (!x.ok) return toast(problem(x, 'The rollout did not take the change'), 'err');
    toast('Done');
    if (after) after(x.data); else credentialsCard(host, obj, writable);
  };
  fill(host, el('h3', { text: 'Credentials' }),
    el('p', { class: c.password ? '' : 'err', text: c.password ? 'Has a password.' : 'No password yet: this user cannot log in.' }),
    el('p', { text: c.mfa ? 'Second factor (TOTP) enrolled.' : 'No second factor.' }),
    writable ? el('div', { class: 'actions' },
      el('button', { type: 'button', text: 'Set password', onclick: async () => {
        const a = await Feedback.ask({ title: `New password for ${obj.username}`, confirmLabel: 'Set password',
          fields: [{ name: 'pw', label: 'Password', type: 'password', min: 10, help: 'At least 10 characters' },
            { name: 'again', label: 'Again', type: 'password', same: 'pw' }] });
        if (!a) return;
        act('POST', `/users/${obj.id}/password`, { password: a.pw });
      } }),
      el('button', { type: 'button', text: c.mfa ? 'Replace second factor' : 'Enroll second factor', onclick: () =>
        act('POST', `/users/${obj.id}/totp`, null, d => fill(out, el('p', { text: 'Add this to the authenticator app; it is shown once:' }),
          el('pre', { class: 'cfg-secret', text: d.otpauth }))) }),
      c.mfa ? el('button', { type: 'button', class: 'danger', text: 'Remove second factor', onclick: async () => {
        if (await Feedback.confirm({ title: `Remove ${obj.username}'s second factor?`, danger: true, confirmLabel: 'Remove',
          body: `${obj.username} signs in with the password alone until a new second factor is enrolled.` })) act('DELETE', `/users/${obj.id}/totp`);
      } }) : null) : null,
    out);
}

// serviceOverview is the first tab of DHCP, DNS and NTP: whether the
// daemon runs, and one row per interface with what serves it there
// (docs/webui-concept-4.md §5.1).
const SVC = {
  dhcp: { title: 'DHCP', daemons: { 'kea-dhcp4': 'DHCPv4 (Kea)', 'kea-dhcp6': 'DHCPv6 (Kea)', radvd: 'Router advertisements (radvd)' },
    kinds: ['dhcp_scope', 'router_advert', 'dhcp_relay'], open: ['dhcp4', 'dhcp6', 'ra'], empty: 'services.dhcp' },
  dns: { title: 'DNS', daemons: { unbound: 'Resolver (Unbound)' }, kinds: ['dns_resolver'], open: ['dns'], empty: 'services.dns' },
  ntp: { title: 'NTP', daemons: { chronyd: 'Time service (chrony)' }, kinds: ['ntp_service'], open: ['ntp'], empty: 'services.ntp' },
};
async function serviceOverview(svc) {
  const g = gen, def = SVC[svc], main = $('#cfg-main');
  const stop = Feedback.later(main, 8);
  const [rt, ifs, ...objs] = await Promise.all([api('GET', '/runtime'), api('GET', '/interfaces'),
    ...def.kinds.map(k => S.byKind[k] && can(S.byKind[k], 'read') ? api('GET', '/' + S.byKind[k].plural) : null)]);
  stop();
  if (g !== gen) return;
  const sv = rt.data?.services || {};
  const head = el('header', {}, el('h2', { text: def.title }), el('button', { type: 'button', text: 'Refresh', onclick: () => serviceOverview(svc) }));
  const byKind = Object.fromEntries(def.kinds.map((k, i) => [k, objs[i]?.data || []]));
  const count = Object.values(byKind).reduce((n, l) => n + l.length, 0);
  if (!count) {
    const first = S.byKind[def.kinds[0]];
    return fill(main, head, Empty.node(def.empty, { run: first && can(first, 'write') ? () => { location.hash = `#/${first.plural}/new`; } : undefined }));
  }
  const ref = (o, kind) => el('a', { href: `#/${S.byKind[kind].plural}/${o.id}`, text: o.name });
  // What serves an interface, per kind.
  // A reference is the bare ID in JSON.
  const rid = r => (typeof r === 'string' ? r : r?.id);
  const serves = (i, kind) => byKind[kind].filter(o => rid(o.interface) === i.id || (o.interfaces || []).some(r => rid(r) === i.id));
  const scopeLeases = Object.fromEntries((sv.scopes || []).map(s => [s.name, s.leases]));
  const cell = (i, kind, what) => { const l = serves(i, kind); return l.length ? l.flatMap((o, n) => [n ? ', ' : null, ref(o, kind), what ? ` ${what(o)}` : null]).filter(Boolean) : ['–']; };
  const cols = {
    dhcp: [['Scope', i => cell(i, 'dhcp_scope', o => `${o.subnet}${o.pools?.length ? ' · ' + o.pools.join(', ') : ''}${scopeLeases[o.name] != null ? ' · ' + scopeLeases[o.name] + ' leases' : ''}`)],
      ['Router advertisements', i => cell(i, 'router_advert')], ['Relay', i => cell(i, 'dhcp_relay', o => '→ ' + (o.servers || []).join(', '))]],
    dns: [['Resolver', i => cell(i, 'dns_resolver', o => o.mode ? `(${o.mode})` : '')]],
    ntp: [['Time service', i => cell(i, 'ntp_service')]],
  }[svc];
  const rows = (ifs.data || []).filter(i => cols.some(([, f]) => f(i)[0] !== '–'));
  const daemons = Object.entries(def.daemons).filter(([d]) => sv.daemons?.[d]);
  fill(main, head,
    daemons.length ? el('table', { class: 'cfg-table' },
      el('thead', {}, el('tr', {}, ['Service', 'State', 'Open on'].map(h => el('th', { text: h })))),
      el('tbody', {}, daemons.map(([d, name], n) => el('tr', {}, el('td', { text: name }),
        el('td', { class: sv.daemons[d] === 'running' ? '' : 'err', text: sv.daemons[d] }),
        el('td', { text: (sv.open?.[def.open[n]] || []).join(', ') || (d === 'chronyd' ? 'this node only' : '–') })))))
      : el('p', { class: 'cfg-planned', text: `This node does not run ${def.title}: the objects are for another node, or not applied yet.` }),
    svc === 'dhcp' && sv.open?.ha ? el('p', { class: 'dim', text: `DHCP runs hot-standby with the HA partner ${sv.open.ha.peer} over ${sv.open.ha.interface}.` }) : null,
    sv.leases_error && svc === 'dhcp' ? el('p', { class: 'err', text: 'Leases: ' + sv.leases_error }) : null,
    el('h3', { text: 'By interface' }),
    rows.length ? el('table', { class: 'cfg-table' },
      el('thead', {}, el('tr', {}, ['Interface', ...cols.map(c => c[0])].map(h => el('th', { text: h })))),
      el('tbody', {}, rows.map(i => el('tr', {}, el('td', {}, el('a', { href: `#/interfaces/${i.id}`, text: i.name })),
        cols.map(([, f]) => el('td', {}, f(i)))))))
      : el('p', { class: 'dim', text: `${def.title} serves no interface yet.` }));
}

// leasesView lists the addresses this node's DHCP servers handed out.
// newHostFrom opens a new host's form filled from what is known (a lease,
// a device): the form offers the records, the reservation and the rest
// that come with the host (hostrelated.js).
function newHostFrom(values) {
  const name = (values.name || '').split('.')[0].toLowerCase().replace(/[^a-z0-9-]/g, '-').replace(/^-+|-+$/g, '');
  S.prefill = { kind: 'host', values: { ...values, name } };
  location.hash = '#/hosts/new';
}
window.newHostFrom = newHostFrom;

async function leasesView() {
  const g = gen;
  const r = await api('GET', '/dhcp/leases');
  if (g !== gen) return;
  const main = $('#cfg-main');
  const head = el('header', {}, el('h2', { text: 'DHCP leases' }), el('button', { type: 'button', text: 'Refresh', onclick: () => leasesView() }));
  if (!r.ok) return fill(main, head, el('p', { class: 'err', text: problem(r, 'The leases could not be read') }));
  const leases = r.data || [];
  const filter = el('input', { type: 'search', placeholder: 'Filter by address, name or hardware address' });
  const body = el('tbody');
  const draw = () => {
    const q = filter.value.trim().toLowerCase();
    fill(body, leases.filter(l => !q || [l.address, l.hostname, l.hw_address, l.duid].some(v => (v || '').toLowerCase().includes(q))).slice(0, 1000)
      .map(l => el('tr', { class: l.active ? '' : 'dim' },
        el('td', { text: l.address }), el('td', { text: l.hostname || '' }), el('td', { text: l.hw_address || l.duid || '' }),
        el('td', { text: `${l.scope || '?'} (${l.interface || '?'})` }),
        el('td', { text: l.active ? 'until ' + new Date(l.expires).toLocaleString() : (l.state === 1 ? 'declined' : 'expired') }),
        // Make static (J4): the host form, filled from the lease, offers
        // the reservation and the DNS records with it.
        el('td', {}, l.active && l.hw_address ? el('button', { type: 'button', class: 'btn btn-sm', text: 'Make static…',
          'aria-label': `Make ${l.address} static`, onclick: () => newHostFrom({ name: l.hostname || '', addresses: [l.address], mac: l.hw_address }) }) : null))));
  };
  filter.oninput = draw;
  fill(main, head, filter,
    leases.length ? el('table', { class: 'cfg-table' },
      el('thead', {}, el('tr', {}, ['Address', 'Name', 'Client', 'Scope', 'Lease', ''].map(h => el('th', { text: h })))), body) :
      Empty.node('inventory.leases', { compact: true }));
  draw();
}

// haSection shows this node's HA pair: whether it holds the virtual
// addresses and whether keepalived and conntrackd run.
function haSection(ha) {
  if (!ha) return null;
  const head = el('h3', { text: 'HA pair on this node' });
  if (ha.error) return el('section', { class: 'cfg-card' }, head, el('p', { class: 'err', text: ha.error }));
  const d = ha.daemons || {};
  const ok = d.keepalived === 'running' && d.conntrackd === 'running';
  return el('section', { class: 'cfg-card' }, head,
    el('p', { class: ok ? '' : 'err', text: `${ha.pair}: ${ha.role === 'active' ? 'active, holds the virtual addresses' : 'standby'} · keepalived ${d.keepalived} · conntrackd ${d.conntrackd} · state sync with ${ha.peer}` }),
    el('p', { class: 'dim', text: `Virtual addresses: ${(ha.virtual_ips || []).join(', ')}` }));
}

// fabricSection shows this member's tunnels to the other sites with what
// was measured on them and whether BGP runs over them.
function fabricSection(fab, bgp) {
  if (!fab) return null;
  const head = el('h3', { text: 'Fabric on this member' });
  if (!fab.enabled) return el('section', { class: 'cfg-card' }, head,
    el('p', { class: fab.error ? 'err' : 'dim', text: fab.error || 'This member is not part of the fabric yet: it needs a node object with a fabric index and uplinks; its key is filled in by itself.' }));
  const paths = Object.fromEntries((fab.paths || []).map(p => [p.device, p]));
  const ms = v => v == null ? '' : `${v.toFixed(1)} ms`;
  // What the probes from the tunnel's port found (ADR 0048): how the NAT
  // in front of this member maps that port.
  const natText = {
    preserves_port: 'keeps the port', keeps_mapping: 'one mapping', symmetric: 'symmetric',
    unknown: 'mapping known', no_answer: 'no answer', no_anchor: 'no anchor',
  };
  const nat = n => !n ? '' : n.reflexive ? `${natText[n.kind] || n.kind} · ${n.reflexive}` : (natText[n.kind] || n.kind);
  const natTitle = n => !n ? '' : [
    n.anchors?.length ? `Seen by ${n.anchors.join(' and ')}` : '',
    n.kind === 'no_anchor' ? 'No member reaches this one on the color at its configured address: the NAT cannot be probed.' : '',
    n.kind === 'symmetric' ? 'Another port for every destination: no direct tunnel through two such NATs; transit carries the traffic.' : '',
    n.error || ''].filter(Boolean).join('. ');
  // The last hole punching of a pair without a handshake (ADR 0048).
  const punch = p => !p ? '' : p.ok ? `punched · ${p.endpoint}` : 'punch failed';
  const punchTitle = p => !p ? '' : p.ok
    ? `The pair punched through NAT ${p.via === 'lan' ? 'across the LAN' : p.via === 'reflexive' ? 'with the ports discovery found' : 'at the configured address'}.`
    : `Punching through NAT failed: ${p.error || 'no handshake'}. Transit carries the pair meanwhile.`;
  return el('section', { class: 'cfg-card' }, head,
    el('p', { class: 'dim', text: `Loopback ${fab.loopback} · AS ${fab.asn} · key ${String(fab.public_key || '').slice(0, 12)}…` }),
    (fab.tunnels || []).length ? el('table', { class: 'cfg-table' },
      el('thead', {}, el('tr', {}, ['Tunnel', 'To', 'Color', 'VRF', 'Session', 'NAT', 'Latency', 'Jitter', 'Loss', ''].map(h => el('th', { text: h })))),
      el('tbody', {}, fab.tunnels.map(t => {
        const p = paths[t.device], s = bgp?.[t.peer];
        const state = !s ? 'not running' : s.state === 'Established' ? `${t.session} up · ${s.received} prefixes` : `${t.session} ${s.state}`;
        return el('tr', {},
          el('td', { text: t.device }), el('td', { text: t.endpoint ? `${t.peer_node} (${t.endpoint})` : `${t.peer_node} (no address: through NAT)` }), el('td', { text: t.color }), el('td', { text: t.vrf || '' }),
          el('td', { class: s && s.state === 'Established' ? '' : 'err', text: state }),
          el('td', { class: t.nat?.kind === 'symmetric' || (t.punch && !t.punch.ok) ? 'warn' : 'dim',
            title: [natTitle(t.nat), punchTitle(t.punch)].filter(Boolean).join(' '),
            text: [nat(t.nat), punch(t.punch)].filter(Boolean).join(' · ') }),
          el('td', { text: p ? ms(p.latency_ms) : '' }), el('td', { text: p ? ms(p.jitter_ms) : '' }),
          el('td', { class: p && p.loss > 0.05 ? 'err' : '', text: p ? `${Math.round(p.loss * 100)} %` : '' }),
          el('td', { class: p?.down ? 'err' : 'dim', text: p?.down ? 'down' : p?.preferred ? 'preferred' : '' }));
      }))) : Empty.node('network.tunnels', { compact: true }));
}

// auditView lists who did what: logins with their source, configuration
// changes with what they changed, applies, rollbacks, privileged operations.
async function auditView() {
  const g = gen;
  const r = await api('GET', '/audit?limit=300');
  if (g !== gen) return;
  const main = $('#cfg-main');
  if (!r.ok) return fill(main, el('header', {}, el('h2', { text: 'Audit log' })), el('p', { class: 'err', text: problem(r, 'The audit log could not be read') }));
  const detail = row => {
    let d;
    try { d = JSON.parse(row.detail); } catch { return row.detail; }
    if (d === null || typeof d !== 'object') return row.detail;
    return Object.entries(d).filter(([, v]) => v !== '' && v != null)
      .map(([k, v]) => `${k}: ${Array.isArray(v) ? v.join(', ') : v}`).join(' · ');
  };
  fill(main, el('header', {}, el('h2', { text: 'Audit log' })),
    el('p', { class: 'dim', text: 'Newest first. The values before and after a configuration change are in History, under the record number.' }),
    el('table', { class: 'cfg-table' },
      el('thead', {}, el('tr', {}, ['Time', 'Who', 'What', 'Detail', 'Result'].map(h => el('th', { text: h })))),
      el('tbody', {}, (r.data || []).map(row => el('tr', {},
        el('td', { text: new Date(row.time).toLocaleString() }), el('td', { text: row.actor || '-' }), el('td', { text: row.op }),
        el('td', { text: detail(row) }), el('td', { class: row.result === 'ok' ? '' : 'err', text: row.result }))))));
}

// wallPairView pairs a wall display (ADR O6): the code the screen shows,
// a name, the site and the overviews it rotates through. The screen gets
// its secret by itself; nothing to copy here.
async function wallPairView() {
  const main = $('#cfg-main');
  const AREAS = [['home', 'Overview'], ['sites', 'Compare sites']];
  const list = await fetch('/api/v1/overviews', { credentials: 'same-origin' }).then(r => (r.ok ? r.json() : [])).catch(() => []);
  for (const d of list) if (!AREAS.some(a => a[0] === d.area)) AREAS.push([d.area, d.title]);
  const sites = await fetch('/api/v1/sites', { credentials: 'same-origin' }).then(r => (r.ok ? r.json() : [])).catch(() => []);
  const field = (label, input, help) => el('label', { class: 'field' }, el('span', { class: 'lbl', text: label }), input, help ? el('span', { class: 'help', text: help }) : null);
  const code = el('input', { class: 'input mono', placeholder: 'KD4M-7XQA', required: true, autocomplete: 'off', spellcheck: 'false', 'aria-describedby': 'wall-code-help' });
  const name = el('input', { class: 'input', placeholder: 'noc-wall', required: true });
  const site = el('select', { class: 'input' }, el('option', { value: '', text: 'All sites' }), (Array.isArray(sites) ? sites : []).map(x => el('option', { value: x.id, text: x.name })));
  const rotate = el('input', { class: 'input', type: 'number', min: 15, max: 3600, value: 60 });
  const boxes = AREAS.map(([v, t]) => el('label', { class: 'inline' }, el('input', { type: 'checkbox', value: v, checked: v === 'home' }), el('span', { text: ' ' + t })));
  const status = el('div', { role: 'status' });
  const back = el('a', { href: '#/wall-displays', text: 'Back' });
  fill(main, el('header', {}, el('h2', { text: 'Pair a display' }), back),
    el('p', { class: 'subtle', text: 'Open /console/wall on the screen. It shows a code for ten minutes; enter it here. The screen then shows the overviews you choose, read-only, until you delete or disable it.' }),
    el('form', { class: 'cfg-form', onsubmit: async ev => {
      ev.preventDefault();
      const overviews = boxes.map(b => b.querySelector('input')).filter(i => i.checked).map(i => i.value);
      if (!overviews.length) return fill(status, el('p', { class: 'err', text: 'Choose at least one overview.' }));
      const r = await api('POST', '/wall-displays/pair', { code: code.value, name: name.value, site: site.value, overviews, rotate_seconds: Number(rotate.value) || 0 });
      if (!r.ok) return fill(status, el('p', { class: 'err', text: problem(r, 'The display could not be paired') }));
      Feedback.ok(`${name.value} is paired. The screen shows its first overview within a few seconds.`);
      location.hash = '#/wall-displays';
    } },
      field('Code on the screen *', code),
      el('span', { id: 'wall-code-help', class: 'help', text: 'Eight letters and digits; the dash and the case do not matter.' }),
      field('Name *', name),
      field('Site', site),
      el('fieldset', { class: 'check-grid' }, el('legend', { text: 'Overviews it shows in turn' }), boxes),
      field('Seconds per overview', rotate),
      status, el('div', { class: 'actions' }, el('button', { class: 'btn btn-primary', text: 'Pair display' }))));
  code.focus();
}

// tokenView creates an API token. A token carries some of its creator's
// own permissions and is shown once.
function tokenView() {
  const main = $('#cfg-main');
  const name = el('input', { placeholder: 'ci-deploy', required: true });
  const ttl = el('input', { type: 'number', min: 0, max: 8784, value: 720 });
  const perms = (S.who?.permissions || []).flatMap(p => p.endsWith(':write') ? [p.replace(':write', ':read'), p] : [p]);
  const boxes = [...new Set(perms)].sort().map(p => el('label', { class: 'inline' }, el('input', { type: 'checkbox', value: p }), el('span', { text: ' ' + p })));
  const status = el('div');
  fill(main, el('header', {}, el('h2', { text: 'New API token' }), el('a', { href: '#/api-tokens', text: 'Back' })),
    el('form', { class: 'cfg-form', onsubmit: async ev => {
      ev.preventDefault();
      const chosen = boxes.map(b => b.querySelector('input')).filter(i => i.checked).map(i => i.value);
      if (!chosen.length) return fill(status, el('p', { class: 'err', text: 'Choose at least one permission.' }));
      const r = await api('POST', '/tokens', { name: name.value, permissions: chosen, ttl_hours: Number(ttl.value) || 0 });
      if (!r.ok) return fill(status, el('p', { class: 'err', text: problem(r, 'The token could not be made') }));
      fill(main, el('header', {}, el('h2', { text: `Token ${r.data.name}` }), el('a', { href: '#/api-tokens', text: 'Done' })),
        el('p', { text: 'Copy the token now. It is not stored and cannot be shown again.' }),
        el('pre', { class: 'cfg-secret', text: r.data.token }),
        el('p', { class: 'dim', text: 'Send it as "Authorization: Bearer <token>". ' + (r.data.expires_at ? `It expires ${new Date(r.data.expires_at).toLocaleString()}.` : 'It does not expire; disable it when it is no longer needed.') }));
    } },
      el('label', {}, el('span', { text: 'Name *' }), name),
      el('label', {}, el('span', { text: 'Valid for (hours, 0 = no expiry)' }), ttl),
      el('fieldset', {}, el('legend', { text: 'Permissions (yours, or fewer)' }), boxes),
      status, el('div', { class: 'actions' }, el('button', { class: 'primary', text: 'Create token' }))));
}

// oidcHelpers stores the provider's client secret on the node. The form
// only receives the name of the entry.
function oidcHelpers(obj, extras) {
  const secret = el('input', { type: 'password', autocomplete: 'off', placeholder: obj ? 'leave empty to keep the stored secret' : 'client secret' });
  const note = el('span', { class: 'dim' });
  return el('div', { class: 'cfg-extra' },
    el('label', {}, el('span', { text: 'Client secret' }), secret),
    el('div', { class: 'actions' }, el('button', { type: 'button', text: 'Store the secret on this node', onclick: async () => {
      if (!secret.value) return toast('Enter the secret first', 'err');
      const r = await api('POST', '/oidc/client-secret', { secret: secret.value });
      if (!r.ok) return toast(problem(r, 'The secret could not be stored'), 'err');
      secret.value = '';
      extras.client_secret_ref = r.data.client_secret_ref;
      note.textContent = 'Stored. Save to use it.';
    } }), note),
    el('p', { class: 'dim', text: 'Register this console at the provider with the redirect URL above and, for logout by the provider, the back-channel logout URL <console address>/auth/oidc/backchannel-logout. Local and host accounts keep working when the provider is unreachable.' }));
}

// ---- live updates ---------------------------------------------------------

const hhmm = d => d.toLocaleTimeString([], { hour: '2-digit', minute: '2-digit', hourCycle: 'h23' });

function onChange(e) {
  // Every change, this page's own too, invalidates the kinds it touched
  // (a resync, every kind).
  const kinds = e.resync ? Object.keys(S.byKind) : [...new Set((e.changes || []).map(c => c.kind))];
  for (const k of kinds) if (S.byKind[k]) window.Testudo?.stores?.changed?.(S.byKind[k].plural);
  // Skip the echo of this page's own writes, but not changes the same
  // user makes in another tab or session.
  if (own.delete(e.index) && !e.resync) return;
  const at = hhmm(new Date());
  for (const c of e.changes || []) {
    toast(`${c.kind} "${c.name}" ${c.type}d by ${e.actor}`);
    // The object open in the sheet keeps what it shows and says what
    // happened to it; a form in edit keeps what is typed, and saving
    // shows the differences (ADR UI state U2.5).
    if (S.sheetObj && S.sheetObj.kind === c.kind && S.sheetObj.id === c.id) {
      const o = S.sheetObj;
      if (c.type === 'delete') Sheet.notice({ tone: 'danger', text: `Deleted by ${e.actor} at ${at}.` });
      // The form is in edit when it can be dirty (view mode has no form).
      else if (S.dirty && S.editing && S.editing.kind === c.kind && S.editing.id === c.id) Sheet.notice({ text: `Changed by ${e.actor} at ${at}. Saving will show the differences.` });
      else Sheet.notice({ text: `Changed by ${e.actor} at ${at}.`, action: { label: 'Show changes', run: () => o.open(o.id) } });
    } else if (S.editing && S.editing.kind === c.kind && S.editing.id === c.id) {
      fill($('#cfg-status'), el('p', { class: 'err', text: `This object was just changed by ${e.actor}. Saving will show the differences.` }));
    }
  }
  refreshShown(e.actor, at);
}

// refreshShown brings the open view up to date without drawing it again:
// a list sets its rows in place; a view that cannot says so and draws
// again only when asked. Only navigation draws a view anew (ADR UI state
// U2.3).
let heldRefresh = null;
function refreshShown(actor, at) {
  // Paused: the change waits for Resume (ADR UI state U2.6).
  if (window.Testudo?.paused) {
    if (!heldRefresh) {
      const off = window.Testudo.onResume(() => { off(); const h = heldRefresh; heldRefresh = null; if (h) refreshShown(h.actor, h.at); });
    }
    heldRefresh = { actor, at };
    return;
  }
  const { seg, id } = hashParts();
  if (!id && S.list?.plural === seg && S.list.el?.isConnected && S.list.refresh) { S.list.refresh(); return; }
  const main = $('#cfg-main');
  if (!main || !main.isConnected || seg === 'live') return;
  let note = main.querySelector(':scope > .cfg-changed');
  if (!note) {
    note = el('div', { class: 'cfg-changed banner', role: 'status' });
    main.prepend(note);
  }
  // Drawing again is the operator's choice here.
  fill(note, el('span', { text: actor ? `Changed by ${actor} at ${at}. ` : 'Changed elsewhere. ' }),
    el('button', { type: 'button', class: 'btn btn-sm', text: 'Show the latest', onclick: () => route() })); // nav: the operator asked for the latest
}

function listen() {
  const es = new EventSource('/api/v1/events');
  es.addEventListener('change', ev => {
    const e = JSON.parse(ev.data);
    if (writing) held.push(e); else onChange(e);
  });
  es.addEventListener('apply', ev => {
    const e = JSON.parse(ev.data);
    if (e.event === 'rolled_back') { toast(`Change #${e.index} was rolled back: ${e.reason}`, 'err'); $('#cfg-pending').hidden = true; if (!S.editing) refreshShown('', hhmm(new Date())); }
    if (e.event === 'rollback_failed') toast(`Rollback of #${e.index} is incomplete: ${e.error}`, 'err');
  });
}


// What a wizard in the sheet made shows in the list under it once the
// sheet closes, set in place like any other change.
document.addEventListener('testudo:sheet-closed', () => {
  if (!S.stale || S.editing) return;
  S.stale = false;
  const { seg, id } = hashParts();
  if (!id && S.list?.plural === seg && S.list.refresh) S.list.refresh();
});

// A sidebar entry picked while the console still starts: app.js shows
// its view at once, but the address is set only by the handlers main()
// adds, and main() would then open the dashboard over it. main() opens the
// entry picked instead (a slow start, or a quick hand, lost the click).
let pickedEarly = null;
const pickEarly = e => {
  const a = e.target.closest?.('.nav-item[data-tab]');
  if (a && e.button === 0 && !(e.ctrlKey || e.metaKey || e.shiftKey || e.altKey)) pickedEarly = a;
};
document.addEventListener('click', pickEarly, true);

async function main() {
  const [ui, who, me] = await Promise.all([api('GET', '/schema/ui.json'), api('GET', '/whoami'),
    fetch('/api/me', { credentials: 'same-origin' }).then(r => (r.ok ? r.json() : null)).catch(() => null)]);
  S.me = me;
  if (!ui.ok) { fill($('#cfg-main'), el('p', { class: 'err', text: ui.data?.message || 'The configuration model is unavailable.' })); return; }
  S.forms = ui.data.forms; S.mask = ui.data.secret_mask; S.who = who.data;
  for (const f of S.forms) S.byKind[f.kind] = f;
  await refreshDrafts();
  const st = await api('GET', '/apply');
  if (st.data?.pending) showPending(st.data.pending.deadline);
  // The first administrator was just made with the setup code (the login
  // page sends them to /?setup=1): the first-setup wizard opens once.
  if (new URLSearchParams(location.search).has('setup')) {
    history.replaceState(null, '', location.pathname + location.hash);
    window.Wizards?.list.find(w => w.title === 'First setup')?.run();
  }
  window.addEventListener('hashchange', route);
  listen();
  buildBars();
  hideUnreadable();
  // A section that opens on the model does so when it is selected; the
  // others open on their live view. A deep link (#/aliases/<id>) switches
  // the console to the right section.
  for (const tab of document.querySelectorAll('.nav-item[data-tab]')) {
    // The entry's address, for Ctrl+click, middle-click and copying the link.
    tab.href = entryTarget(tab.dataset.tab);
    tab.addEventListener('click', () => {
      const pane = tab.dataset.tab, target = entryTarget(pane);
      // An entry reopens on the tab it was left on.
      const at = hashParts(), here = at.seg === 'live' ? at.id : paneOf(at.seg);
      const last = window.Nav?.last(pane);
      if (last && sectionOf(here || '') !== pane) { if (location.hash === last) route(); else location.hash = last; return; } // nav: a sidebar entry was chosen
      if (target.startsWith('#/live/')) return showLive(target.slice(7));
      const cur = hashParts().seg;
      if (cur && cur !== 'live' && paneOf(cur) === pane) return route(); // nav: a sidebar entry was chosen
      if (location.hash === target) route(); else location.hash = target; // nav: a sidebar entry was chosen
    });
  }
  firstRunNote();
  document.removeEventListener('click', pickEarly, true);
  // An entry picked during the start goes before anything else.
  if (!location.hash.startsWith('#/') && pickedEarly) history.replaceState(null, '', pickedEarly.getAttribute('href'));
  // Every view has an address; the console opens on the dashboard's.
  // After a sign-in that ended a session, the address the admin was on.
  let back = '';
  try { back = sessionStorage.getItem('testudo.return') || ''; sessionStorage.removeItem('testudo.return'); } catch { /* storage off */ }
  if (!location.hash.startsWith('#/') && back.startsWith('#/')) history.replaceState(null, '', back);
  if (!location.hash.startsWith('#/')) {
    // A role that may open no overview starts on its first entry (#155).
    const first = landsOnDashboard() ? null : document.querySelector('.sidebar-nav .nav-item[data-tab]:not([hidden])')?.dataset.tab;
    history.replaceState(null, '', first ? entryTarget(first) : '#/live/dashboard');
  }
  route(); // nav: the first view of the page
}
main();
