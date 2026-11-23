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
    'traffic.unlisted': ['off', 'The sessions are counted, not listed', 'Listing the connection table needs CAP_NET_ADMIN; the count is read without it.'],
    'traffic.cluster': ['off', 'No connection seen at more than one member', 'Flow capture has to run on the members; start it under Flows on each.'],
    // Quality
    'quality.probes': ['running', 'Waiting for the first probe', 'Results come in every few seconds.'],
    'quality.dns': ['running', 'Waiting for the first query', 'DNS timings come in every few seconds.'],
    // Inventory
    'inventory.devices': ['first', 'No devices yet', 'Scan a network with the form above to find the devices on it.'],
    'inventory.nmap': ['off', 'nmap is not installed on this node', 'Install it (apt install nmap), then scan; devices seen in traffic are listed without it.'],
    'inventory.scans': ['first', 'No scans yet', 'Scan a network with the form above; each scan is kept 30 days and compared with the one before.'],
    'inventory.scanempty': ['running', 'No host answered', 'Nothing was up at the target, or a firewall on the way kept the probes out.'],
    'inventory.unscanned': ['running', 'No scan found it', 'Scans of the last 30 days that find this address are listed here.'],
    'inventory.neighbours': ['running', 'No neighbours learned', 'Reading the neighbour table needs CAP_NET_ADMIN.'],
    'inventory.leases': ['running', 'No leases yet', 'Leases are listed as clients ask for an address.'],
    // Users
    'users.sessions': ['first', 'Nobody reported', 'Set up RADIUS accounting, or give WireGuard peers a user.'],
    // Firewall
    'logs.stored': ['running', 'No stored records in this range', 'Records are kept as they come: traffic from rules that log, alerts, system lines and changes.'],
    'firewall.log': ['off', 'Nothing logged yet', "Switch logging on for a rule, or for the policy's drops."],
    'firewall.rules': ['first', 'No rules on this node', 'Filter rules are made under Policy.', { label: 'Open filter rules', href: '#/filter-rules' }],
    'firewall.tables': ['running', 'No nftables tables loaded', 'Tables appear once rules are loaded into the kernel.'],
    'firewall.kernel': ['running', 'No kernel rules visible', 'The kernel shows no rules, or this process may not read them.'],
    'firewall.nat': ['first', 'No NAT rules on this node', 'Publish a server to the internet with a port forward.', { label: 'Open NAT rules', href: '#/nat-rules' }],
    'firewall.first': ['first', 'No rules yet', 'Create rule makes the first one; it lands at the top.'],
    'firewall.similar': ['running', 'No similar rule', 'No rule of this direction differs from it in only one part.'],
    'firewall.dropped': ['running', 'Nothing dropped', 'Sources the policy drops are counted here once logging is on.'],
    'firewall.hits': ['running', 'No rule has matched yet', 'Rules are counted as traffic passes them.'],
    'firewall.routes': ['running', 'No routes in the kernel', 'Routes appear once an interface has an address.'],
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
    'vpn.none': ['first', 'No WireGuard tunnel on this node', 'A tunnel lets remote users and sites in; the Remote access wizard makes one.'],
    'vpn.unreadable': ['off', 'The tunnels are not readable here', 'Reading WireGuard needs CAP_NET_ADMIN; the traffic of the tunnels is counted without it.'],
    'routing.nogateway': ['first', 'No gateway yet', 'A gateway is a next hop that routes point to; it can be watched so a route fails over.'],
    'routing.nofrr': ['off', 'The routing daemon does not run here', 'BGP and OSPF run in FRR; it starts when a neighbour or an area is set up.'],
    'routing.nobgp': ['first', 'No BGP session', 'A BGP neighbour exchanges routes with this node.'],
    'infra.none': ['first', 'No infrastructure discovery yet', 'Name the switches and firewalls to ask, and an SNMP profile to ask them with: Devices, Infrastructure discovery.'],
    'infra.notyet': ['running', 'Not polled yet', 'The first poll runs within a minute of the discovery being enabled, or now with Poll now.'],
    'infra.devices': ['first', 'No devices yet', 'Devices appear here once a poll has found them.'],
    'infra.changes': ['running', 'Nothing changed', 'No port, VLAN, neighbour or MAC changed between polls in the last 7 days.'],
    'infra.ports': ['running', 'No ports reported', 'The device reported no interface table.'],
    'infra.unpolled': ['off', 'Not polled', 'Only its neighbours name this device: it is outside the networks a poll may go to, or it did not answer any profile.'],
    'interfaces.clean': ['running', 'No errors or drops', 'No interface counted a receive or send error or a dropped packet since it came up.'],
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
    nat_rule: 'Publish a server to the internet with a port forward, or masquerade a network.',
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
    dhcp_scope: 'A DHCP scope hands out addresses on one network.',
    dns_record: 'A record answers a name for the clients of the resolver.',
    bgp_neighbor: 'A BGP neighbour exchanges routes with this node.',
    ipsec_tunnel: 'An IPsec tunnel joins a remote site.',
    lb_service: 'A load-balanced service spreads clients over backends.',
    log_export: 'An export sends logs to a syslog server or a collector.',
    api_token: 'A token lets a script use the API in a user\'s name.',
    scan_schedule: 'A schedule scans a network from one node at an interval, such as every night; each run is compared with the one before.',
  };
  const purpose = kind => PURPOSE[kind] || 'Create the first one.';
  const ICON = {
    first: 'M12 5v14M5 12h14',
    running: 'M3 12h4l3-7 4 14 3-7h4',
    off: 'M12 3v9M6.3 6.3a8 8 0 1 0 11.4 0',
    filtered: 'M3 5h18l-7 8v6l-4 2v-8z',
    denied: 'M6 11h12v10H6zM8 11V7a4 4 0 0 1 8 0v4',
    error: 'M12 3 2 21h20zM12 10v5M12 18v.5',
  };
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
    svg.setAttribute('viewBox', '0 0 24 24');
    svg.setAttribute('aria-hidden', 'true');
    svg.setAttribute('class', 'fb-empty-icon');
    const p = document.createElementNS(ns, 'path');
    p.setAttribute('d', ICON[variant] || ICON.running);
    svg.append(p);
    return svg;
  }
  function build(variant, title, text, action, compact) {
    const box = mk('div', `fb-empty fb-empty-${variant}${compact ? ' fb-empty-compact' : ''}`);
    box.dataset.variant = variant;
    if (!compact) box.append(icon(variant));
    const words = mk('div', 'fb-empty-words');
    words.append(mk('strong', 'fb-empty-title', title));
    // A compact one is one line; the space is text, so it is read out too.
    if (text) words.append(compact ? ' ' : '', mk('span', 'fb-empty-text', text));
    box.append(words);
    if (action?.label && (action.href || action.run)) {
      const a = action.href ? mk('a', 'fb-empty-act', action.label) : mk('button', 'fb-empty-act', action.label);
      if (action.href) a.href = action.href;
      else { a.type = 'button'; a.onclick = action.run; }
      box.append(a);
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
