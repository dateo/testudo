// Empty states (docs/webui-concept-4.md §3.4): one component, one
// catalogue. Code names a key; the words live here and in docs/webui.md.
//
//   Empty.node(key, {vars, run, compact})  the element: icon, title,
//                                          one sentence, one action
//   Empty.filtered(filter, clear)          a filter left nothing
//   Empty.denied(perm)                     the role may not read it
//   Empty.failed(text, retry)              it could not be read
//
// Variants say why it is empty, so the operator knows what to do:
//   first     nothing made yet; the action makes the first one
//   running   nothing yet, and it fills by itself
//   off       a feature or dependency is missing; the action turns it on
//   filtered  a filter leaves nothing; the action clears it
//   denied    the role cannot read it; says who grants it
//   error     it could not be read; the action tries again
(function () {
  'use strict';
  const C = {
    // Status
    'status.subsystems': ['running', 'No subsystems yet', 'Subsystems are listed here as they start.'],
    'status.privileged': ['running', 'No privileged changes', 'Every change the helper makes to the host is listed here.'],
    'status.alerts': ['running', 'No open alerts', 'An alert opens here when a threshold is crossed.'],
    // Traffic
    'traffic.hosts': ['off', 'No traffic counted', 'Hosts are counted while the flow capture runs.', { label: 'Open Flows', href: '#/live/flows' }],
    'traffic.processes': ['running', 'No process seen yet', 'Traffic whose process is known is counted here.'],
    'traffic.services': ['running', 'No service matched yet', 'Traffic to a known port or name is counted here.'],
    'traffic.flows': ['off', 'No flows yet', 'Start the capture to see who talks to whom.', { label: 'Start capture' }],
    'traffic.connections': ['running', 'No connections in the table', 'Connections appear as traffic passes.'],
    'traffic.captures': ['first', 'No captures yet', 'Start one with the form above.'],
    'traffic.sankey': ['running', 'No traffic counted yet', 'Connections show here as they carry data; the capture adds zones, interfaces and services.'],
    'traffic.sankeyConns': ['running', 'No connections yet', 'They show here as traffic passes.'],
    'traffic.history': ['running', 'Nothing recorded in the last {range}', 'Lines appear as samples come in; pick a longer range to look further back.'],
    'objects.usedBy': ['running', 'Nothing uses this {kind}', 'Rules, groups and settings that refer to it are listed here.'],
    'objects.uses': ['running', 'This {kind} uses nothing else', 'Objects it refers to are listed here.'],
    'traffic.cluster': ['off', 'No connection seen at more than one member', 'Flow capture has to run on the members; start it under Flows on each.'],
    // Cluster
    'updates.nopolicy': ['off', 'No update policy for this node', 'Without one it looks for no release. Add one under Update policies: where releases are and when to take them.', { label: 'Update policies', href: '#/update-policies' }],
    'cluster.alone': ['off', 'This node runs alone', 'To make it part of a cluster, start it with --cluster-raft and --cluster-api, on addresses of the site mesh, never on a WAN interface.'],
    // Anomalies
    'netdev.none': ['first', 'No network device yet', 'A discovery finds switches, access points and routers over SNMP and LLDP: add one under Network devices, Discovery.'],
    'anomalies.none': ['running', 'No open anomalies', 'Every watched figure is compared with its usual range for the weekday and hour; what leaves it for long enough shows here.'],
    'anomalies.state': ['running', 'No {state} anomalies', 'Anomalies move here when someone marks them so.'],
    // Changes
    'changes.sets': ['first', 'No change sets', 'Name one above, then add changes to it from any form; they are applied together when you apply the set.'],
    // Quality
    // Inventory
    'inventory.devices': ['first', 'No devices yet', 'Scan a network with the form above to find the devices on it.'],
    'inventory.nmap': ['off', 'nmap is not installed on this node', 'Install it (apt install nmap), then scan; devices seen in traffic are listed without it.'],
    'inventory.scans': ['first', 'No scans yet', 'Scan a network with the form above; each scan is kept 30 days and compared with the one before.'],
    'inventory.scanempty': ['running', 'No host answered', 'Nothing was up at the target, or a firewall on the way kept the probes out.'],
    'inventory.unscanned': ['running', 'No scan found it', 'Scans of the last 30 days that find this address are listed here.'],
    'inventory.neighbours': ['running', 'No neighbours learned', 'Reading the neighbour table needs CAP_NET_ADMIN.'],
    'inventory.leases': ['running', 'No leases yet', 'Leases are listed as clients ask for an address.'],
    'extdata.none': ['first', 'No external data yet', 'Add a threat list or a reference source under Intelligence sources; it shows here with its publisher and freshness.'],
    'extdata.unused': ['running', 'Not used', 'No rule, list, region, DNS filtering or IPS policy names it.'],
    'extdata.nomatches': ['running', 'No matches in 30 days', 'Traffic to or from it is counted here as it is blocked, allowed, refused by DNS or dropped early.'],
    'extdata.missing': ['running', 'No such data object', 'It may have been removed, or the reference data does not know it yet.'],
    'assistant.none': ['first', 'No conversations yet', 'Your questions to the assistant are kept here for 30 days, or as long as your administrator set.'],
    'objects.consistent': ['running', 'The model agrees with itself and the network', 'No record answers a missing address, no host is copied, no lease or endpoint disagrees with its host.'],
    'objects.hostRelated': ['first', 'Nothing comes with this host', 'No local zone, DHCP scope, service or group fits its name and addresses yet.'],
    // Users
    'users.sessions': ['first', 'Nobody reported', 'Add a RADIUS client that reports accounting, or give WireGuard peers a user.'],
    // Network access
    'nac.policies': ['first', 'No policy yet', 'Policies decide which role an endpoint gets; the first that matches wins. Start with quarantine, your certificates and an Everything else.'],
    'nac.sessions': ['first', 'No session on this node', 'Sessions appear when a switch or access point asks for an endpoint, in Monitor or Enforce.'],
    'nac.scopes': ['first', 'Network access is off everywhere', 'Add a scope for a zone, a Wi-Fi network, a switch or some of its ports, and start it in Monitor.'],
    'identity.reach': ['running', 'No rule names them', 'No rule names this user, their groups, their devices or any signed-in user.'],
    'identity.devices': ['first', 'No device bound', 'Add a WireGuard peer for this user; until then rules for them cannot match.'],
    'identity.members': ['first', 'No members', 'Add users to the group, map an identity provider\'s group to it, or put it in another group.'],
    'identity.rules': ['running', 'No rule names users or groups', 'Rules match addresses until one names users, groups or devices on its From side.'],
    'identity.bindings': ['first', 'Nobody is signed in', 'Addresses get a user from WireGuard peers bound to users, network access sessions, RADIUS accounting and the captive portal.'],
    // Firewall
    'logs.stored': ['running', 'No stored records in this range', 'Records are kept as they come: traffic from rules that log, alerts, system lines and changes.'],
    'firewall.log': ['off', 'Nothing logged yet', "Switch logging on for a rule, or for the policy's drops."],
    'firewall.rules': ['first', 'No rules on this node', 'Filter rules are made under Policy.', { label: 'Open filter rules', href: '#/filter-rules' }],
    'firewall.tables': ['running', 'No engine rule set', 'The engine rule set appears once the firewall is applied.'],
    'firewall.kernel': ['running', 'No engine rules visible', 'The engine shows no rules, or this process may not read them.'],
    'firewall.nat': ['first', 'No NAT rules on this node', 'Publish a server to the internet with a port forward.', { label: 'Open NAT rules', href: '#/nat-rules' }],
    'firewall.first': ['first', 'No rules yet', 'Create rule makes the first one; it lands at the top.'],
    'firewall.similar': ['running', 'No similar rule', 'No rule for the same traffic differs from it in only one part.'],
    'firewall.impact': ['running', 'Nothing to measure yet', 'No connections were seen to measure the rule against; the line fills in as traffic passes.'],
    'firewall.routes': ['running', 'No routes in the routing table', 'Routes appear once an interface has an address.'],
    // Access
    'access.grants': ['first', 'No grants yet', 'Request access above; an access policy says who may ask and who approves.'],
    'access.events': ['running', 'No access events yet', 'Requests, approvals and sessions are logged here.'],
    // Replay
    'replay.sessions': ['running', 'No sessions recorded yet', 'A session is recorded while Testudo runs.'],
    'replay.anomalies': ['running', 'No anomalies in this session', 'Nothing crossed a threshold while it was recorded.'],
    'replay.snapshots': ['running', 'No snapshots in this session', 'Snapshots are taken when an incident starts.'],
    // Network services
    'services.dhcp': ['first', 'No DHCP yet', 'A scope hands out addresses on one interface; the firewall opens DHCP there only.', { label: 'Create scope' }],
    'services.dns': ['first', 'No DNS resolver yet', 'A resolver answers names for the clients of the interfaces it listens on, and can filter them.', { label: 'Create resolver' }],
    'services.ntp': ['first', 'No time service yet', 'A time service keeps this node\'s clock and can serve time on interfaces.', { label: 'Create time service' }],
    // Charts
    'topology.none': ['first', 'No interfaces yet', 'The map shows zones, interfaces and tunnels once an interface is set up.', { label: 'Add an interface', href: '#/interfaces/new' }],
    'infra.none': ['first', 'No infrastructure discovery yet', 'Name the switches and firewalls to ask, and an SNMP profile to ask them with: Devices, Infrastructure discovery.'],
    'infra.notyet': ['running', 'Not polled yet', 'The first poll runs within a minute of the discovery being enabled, or now with Poll now.'],
    'infra.ports': ['running', 'No ports reported', 'The device reported no interface table.'],
    'infra.unpolled': ['off', 'Not polled', 'Only its neighbours name this device: it is outside the networks a poll may go to, or it did not answer any profile.'],
    'charts.none': ['running', 'Nothing to show yet', 'Values appear as they are counted.'],
    // Activity
    'activity.none': ['running', 'Nothing running', 'Scans, imports and other long tasks show here while they run, and for a day after.'],
    // Objects
    'objects.list': ['first', 'No {kind} yet', '{help}', { label: 'Create {one}' }],
    'objects.history': ['running', 'No recorded changes', 'Every change to this object is listed here.'],
    'objects.unused': ['first', 'Nothing uses it yet', 'Pick it in a source or server first; then it can be tried.'],
    'objects.denied': ['denied', 'Nothing you may read here', 'Your role has no read permission for this page; an administrator grants it under Users & authentication.'],
    'network.tunnels': ['first', 'No tunnels', 'No other site shares an uplink color with this member.'],
  };
  // What a kind is for: the sentence of an empty object list. Kinds not
  // here say "Create the first one."
  const PURPOSE = {
    filter_rule: 'Filter rules say which traffic passes between zones.',
    nat_rule: 'Publish a server to the internet with a port forward, or give a network source NAT to the interface address.',
    host: 'A host names an address, so rules and logs show the name.',
    host_group: 'A group lets one rule cover several hosts.',
    service: 'A service names ports and protocols, such as HTTPS on 443/tcp.',
    service_group: 'A group lets one rule cover several services.',
    zone: 'Zones group interfaces by trust; rules go from one zone to another.',
    interface: 'Adopt a network card to give it addresses, a zone and a role.',
    route: 'A static route sends a network through a gateway.',
    gateway: 'A gateway is a next hop that routes and policy routes point to.',
    wg_tunnel: 'A WireGuard tunnel lets remote users and sites in.',
    wg_peer: 'A peer is one device of one user on a tunnel.',
    credential: 'Credentials keep keys and passwords for sources and servers, apart from the settings.',
    intel_source: 'Sources bring lists of bad addresses and names into the rules.',
    certificate: 'Certificates for the console and published services.',
    user: 'Users sign in to the console and request access.',
    access_policy: 'An access policy says who may ask for which resource, and who approves.',
    access_resource: 'A resource is a server or network people ask access to.',
    access_settings: 'Made with the defaults when the first resource is reached by a virtual address.',
    dhcp_scope: 'A DHCP scope hands out addresses on one network.',
    dns_record: 'A record answers a name for the clients of the resolver.',
    dynamic_dns: 'Dynamic DNS keeps names at a DNS provider pointed at this site\'s address when the line gets a new one.',
    bgp_neighbor: 'A BGP neighbour exchanges routes with this node.',
    ipsec_tunnel: 'An IPsec tunnel joins a remote site.',
    lb_service: 'A load-balanced service spreads clients over backends.',
    log_export: 'An export sends logs to a syslog server or a collector.',
    api_token: 'A token lets a script use the API in a user\'s name.',
    scan_schedule: 'A schedule scans a network from one node at an interval, such as every night; each run is compared with the one before.',
  };
  const purpose = kind => PURPOSE[kind] || 'Create the first one.';
  // One Lucide icon per variant (docs/design/components/EmptyState).
  const ICON = { first: 'plus', running: 'clock', off: 'circle-alert', filtered: 'list-filter', denied: 'lock-keyhole', error: 'circle-x' };
  const fill = (s, vars) => String(s).replace(/\{(\w+)\}/g, (_, k) => vars?.[k] ?? '');
  const mk = (tag, cls, text) => {
    const n = document.createElement(tag);
    if (cls) n.className = cls;
    if (text != null) n.textContent = text;
    return n;
  };
  function icon(variant) {
    const ns = 'http://www.w3.org/2000/svg';
    const svg = document.createElementNS(ns, 'svg');
    svg.setAttribute('aria-hidden', 'true');
    svg.setAttribute('class', 'i');
    const u = document.createElementNS(ns, 'use');
    u.setAttribute('href', '/static/vendor/lucide/sprite.svg#' + (ICON[variant] || ICON.running));
    svg.append(u);
    const box = mk('div', 'ico');
    box.append(svg);
    return box;
  }
  function build(variant, title, text, action, compact) {
    const box = mk('div', `empty fb-empty fb-empty-${variant}${compact ? ' fb-empty-compact' : ''}`);
    box.dataset.variant = variant;
    if (!compact) box.append(icon(variant));
    const words = mk('div', 'fb-empty-words');
    words.append(mk(compact ? 'strong' : 'h4', 'fb-empty-title', title));
    // A compact one is one line; the space is text, so it is read out too.
    if (text) words.append(compact ? ' ' : '', mk(compact ? 'span' : 'p', 'fb-empty-text', text));
    box.append(words);
    if (action?.label && (action.href || action.run)) {
      const a = action.href ? mk('a', 'btn fb-empty-act', action.label) : mk('button', 'btn fb-empty-act', action.label);
      if (action.href) a.href = action.href;
      else { a.type = 'button'; a.onclick = action.run; }
      if (variant === 'first') a.classList.add('btn-primary');
      const row = mk('div', 'row');
      row.append(a);
      box.append(row);
    }
    return box;
  }
  // node draws the catalogue entry key. vars fill {name} parts; run is
  // the action's handler when the entry has no address.
  function node(key, { vars, run, compact } = {}) {
    const e = C[key];
    if (!e) throw new Error('empty state not in the catalogue: ' + key);
    const [variant, title, text, action] = e;
    return build(variant, fill(title, vars), fill(text, vars),
      action && { label: fill(action.label, vars), href: action.href, run }, compact);
  }
  const filtered = (filter, clear) => build('filtered', filter ? `Nothing matches ${filter}` : 'Nothing matches the filter',
    'Change the filter, or clear it to see every row.', { label: 'Clear filters', run: clear });
  const denied = perm => build('denied', 'Your role cannot read this',
    `It needs ${perm || 'read permission'}; an administrator grants it under Users & authentication.`);
  const failed = (text, retry) => build('error', text, '', retry && { label: 'Retry', run: retry });
  const has = key => key in C;
  const catalogue = () => Object.entries(C).map(([key, [variant, title, text, action]]) =>
    ({ key, variant, title, text, action: action?.label || '' }));

  window.Empty = { node, filtered, denied, failed, has, catalogue, purpose };
})();
