// Wizards: a task in a few steps, each checked before the next, ending in a
// summary of every object the task makes and the difference it makes to
// the model. Everything goes into one change set and is applied as one
// change, which rolls back unless confirmed like any other. Existing
// objects are offered for reuse. Uses config.js's helpers.

// A rule's zones and typed values (ADR P2): a missing zone is any zone.
const zl = (...ids) => ids.filter(Boolean);
const lits = vs => (vs || []).filter(Boolean).map(v => ({ literal: String(v) }));
// proxyOn is the enabled proxy service on a port and protocol without an
// address: the proxy listens on every address of the node for it, so
// there is one per port, whatever zone it names (the zone says whose
// clients reach it; a wizard's filter rule opens the port for its own).
// A second one on the same port is refused by the model.
const proxyOn = (services, port, proto) =>
  (services || []).find(x => x.enabled && x.mode === 'proxy' && x.port === port && x.protocol === proto && !x.address);

const WIZARDS = [
  { title: 'Port forward', text: 'Publish a port of a server inside: the NAT rule and the filter rule that lets the sources in.', run: () => portForward() },
  { title: 'Publish a web service', text: 'A site on HTTPS through the proxy: its certificate, the servers behind it, the host name and the rule that lets clients in.', run: () => publishService() },
  { title: 'Publish from a home line', text: 'A service on HTTPS by name from a line whose address changes: dynamic DNS for the name, the proxy, the certificate and who may reach it.', run: () => publishHome() },
  { title: 'Load balancing', text: 'Spread connections to a port over several servers, with health checks.', run: () => loadBalance() },
  { title: 'Internet access for a zone', text: 'Let a zone out through the uplink: the address translation and the rule, all traffic or only the web and DNS.', run: () => egress() },
  { title: 'Site-to-site VPN', text: 'An IPsec tunnel to another site: its networks, a zone for the tunnel and the rules both ways.', run: () => siteToSite() },
  { title: 'Remote access VPN', text: 'A WireGuard tunnel for people on the road, with the zones they may reach; add their devices under Peers.', run: () => remoteAccess() },
  { title: 'Threat protection', text: 'Inspection of the zones by the IPS, threat lists from well-known sources, and early drop of listed sources on the uplinks.', run: () => threatProtection() },
  { title: 'Wi-Fi network', text: 'A Wi-Fi network on the node\'s card: its name and passphrase, the radio, and a zone that reaches the internet and nothing else unless you pick it.', run: () => wifiNetwork() },
  { title: 'Guest Wi-Fi', text: 'A guest network on the node\'s card: its own zone that reaches the internet only, devices kept apart, and the captive portal with vouchers.', run: () => guestWiFi() },
  { title: 'Enterprise Wi-Fi', text: 'A network where each user signs in with their account or certificate: network access decides who gets in, and the role\'s VLAN puts them on a bridge of its zone.', run: () => enterpriseWiFi() },
  { title: 'New network segment', text: 'A VLAN or an interface with its zone, addresses, DHCP and the way out.', run: () => networkSegment() },
  { title: 'Set up network access', text: 'Switches and access points ask Testudo who may join: their shared secret, the methods, registration and quarantine, started in Monitor.', run: () => networkAccess() },
  { title: 'First setup', text: 'A new node: how its uplink reaches the internet (behind a home router, DHCP, a fixed address or PPPoE) and where its LAN is.', run: () => firstSetup() },
];

// Each wizard starts where its task starts (docs/webui-concept-3.md §7):
// on the pages of the kinds it makes, and from the search (Ctrl K).
const WIZARD_AT = {
  filter_rule: ['Internet access for a zone'], nat_rule: ['Port forward', 'Internet access for a zone'],
  interface: ['New network segment'], vlan: ['New network segment'], wifi_radio: ['Wi-Fi network', 'Guest Wi-Fi', 'Enterprise Wi-Fi'], wifi_network: ['Wi-Fi network', 'Guest Wi-Fi', 'Enterprise Wi-Fi'],
  captive_portal: ['Guest Wi-Fi'], voucher_batch: ['Guest Wi-Fi'],
  lb_service: ['Publish a web service', 'Publish from a home line', 'Load balancing'], dynamic_dns: ['Publish from a home line'], wg_tunnel: ['Remote access VPN'], wg_peer: ['Remote access VPN'],
  ipsec_tunnel: ['Site-to-site VPN'], intel_source: ['Threat protection'], ips_policy: ['Threat protection'], xdp_filter: ['Threat protection'],
  radius_client: ['Set up network access', 'Enterprise Wi-Fi'], nac_scope: ['Set up network access'], nac_policy: ['Set up network access'], nac_role: ['Set up network access'],
};
// wizardButtons are the guided ways to make a kind, for its page's header;
// none for a role that cannot write it.
function wizardButtons(kind, writable = true) {
  if (!writable) return [];
  return (WIZARD_AT[kind] || []).map(t => WIZARDS.find(w => w.title === t)).filter(Boolean)
    .map(w => el('button', { type: 'button', text: w.title + '…', title: w.text, onclick: () => w.run() }));
}
window.Wizards = { list: WIZARDS };

// wizard runs a guided task in the SideSheet (docs/design/components/
// Wizard): its steps as a stepper in the header (done steps go back),
// one question per step, Back · "Step 2 of 4" · Next in the footer, a
// review of every object it makes (New or Changed) with the impact, then
// one change applied and a clear end that links what was made.
// build(state, create) makes the objects through create(plural, body),
// which returns the new ID.
function wizard(title, steps, build) {
  const state = {};
  let at = 0, cs = null, done = false;
  const all = [...steps, { title: 'Review' }];
  // Leaving drops the change set the review prepared.
  const drop = () => { if (cs && !done) api('DELETE', '/changesets/' + cs); cs = null; };
  const sh = Sheet.open({ label: title, kind: 'Guided', icon: 'plus', onClose: drop,
    dirty: () => !done && (at > 0 || Object.keys(state).length > 0) });
  sh.root.classList.add('wizard', 'wizard-sheet');
  const body = el('div', { class: 'wizard-body' });
  const err = el('div', { class: 'wizard-err', role: 'alert' });
  const prog = el('ol', { class: 'wizard-steps', 'aria-label': 'Steps' });
  const back = el('button', { type: 'button', class: 'btn', text: 'Back' });
  const count = el('span', { class: 'wizard-count subtle' });
  const next = el('button', { type: 'button', class: 'btn btn-primary primary', text: 'Next' });
  fill(sh.head, el('div', { class: 'sheet-title' }, el('h2', { text: title })), prog);
  fill(sh.body, err, body);
  sh.foot.hidden = false;
  fill(sh.foot, back, el('span', { class: 'spacer' }), count, next);
  const fail = text => { fill(err, el('div', { class: 'banner banner-danger' }, Sheet.icon('circle-x'), el('div', { text }))); err.scrollIntoView?.({ block: 'nearest' }); };
  const go = i => { if (i < at) { at = i; show(); } };
  const show = async () => {
    fill(prog, all.map((st, i) => el('li', { class: i === at ? 'on' : i < at ? 'done' : '', 'aria-current': i === at ? 'step' : null },
      i < at ? el('button', { type: 'button', onclick: () => go(i) }, Sheet.icon('check'), st.title) : el('span', {}, el('span', { class: 'n', text: String(i + 1) }), st.title))));
    err.replaceChildren();
    back.disabled = at === 0;
    count.textContent = `Step ${at + 1} of ${all.length}`;
    if (at < steps.length) {
      next.textContent = 'Next';
      next.disabled = false;
      fill(body, await steps[at].render(state));
      body.querySelector('input:not([type=hidden]), select')?.focus();
      return;
    }
    // The review: the objects go into a change set, the plan shows them.
    next.textContent = 'Create and apply';
    next.disabled = true;
    fill(body, el('div', { class: 'fb-skeleton', 'aria-busy': 'true' }, el('p', { class: 'subtle', text: 'Preparing the change…' })));
    if (cs) await api('DELETE', '/changesets/' + cs);
    const c = await api('POST', '/changesets', { name: 'wizard: ' + title });
    if (!c.ok) return fail(c.data?.message ? `The change could not be started. ${c.data.message}` : 'The change could not be started.');
    cs = c.data.id;
    // Every object of a run carries the wizard's name, and all but the
    // first say they were made with the first, so each shows the others
    // among its references.
    const slug = title.toLowerCase().replace(/[^a-z0-9]+/g, '-').replace(/^-|-$/g, '');
    let main = null;
    made.length = 0;
    const create = async (plural, obj) => {
      // The ID is made here: objects of one change set refer to each other
      // before any of them exists.
      obj = { id: uuid(), ...obj, labels: { ...(obj.labels || {}), wizard: slug } };
      if (main) obj.made_with = main;
      else main = { kind: S.forms.find(f => f.plural === plural)?.kind, id: obj.id };
      const r = await api('POST', `/${plural}?changeset=${cs}`, obj);
      if (!r.ok) throw new Error(`${obj.name}: ${r.data?.message || r.status}` + ((r.data?.fields || []).map(f => ` ${f.field} ${f.message}`).join(';')));
      made.push({ plural, kind: S.forms.find(f => f.plural === plural)?.kind, id: r.data?.id || obj.id, name: obj.name });
      return r.data?.id || obj.id;
    };
    // update changes an object that exists, in the same change set.
    const update = async (plural, obj, changes) => {
      const r = await api('PUT', `/${plural}/${obj.id}?changeset=${cs}`, { ...obj, ...changes }, { 'If-Match': `"${obj.version}"` });
      if (!r.ok) throw new Error(`${obj.name}: ${r.data?.message || r.status}` + ((r.data?.fields || []).map(f => ` ${f.field} ${f.message}`).join(';')));
      made.push({ plural, kind: S.forms.find(f => f.plural === plural)?.kind, id: obj.id, name: obj.name });
      return obj.id;
    };
    let note;
    try { note = await build(state, create, update); } catch (e) { return fail(e.message); }
    // Nothing to make or change: no review, a clear end instead of a dead
    // one, and no empty change set left behind.
    if (!made.length) {
      await api('DELETE', '/changesets/' + cs);
      cs = null;
      done = true;
      fill(prog, all.map(st => el('li', { class: 'done' }, el('span', {}, Sheet.icon('check'), st.title))));
      fill(body, el('div', { class: 'empty wizard-done' }, el('div', { class: 'ico' }, Sheet.icon('circle-check-big')),
        el('h4', { text: `${title}: nothing to change` }), el('p', { text: typeof note === 'string' && note ? note : 'Everything is as this asks already.' })));
      back.hidden = true;
      count.textContent = '';
      next.textContent = 'Done';
      next.disabled = false;
      return;
    }
    const plan = await api('POST', '/plan', { changesets: [cs] });
    if (!plan.ok) return fail(plan.data?.message ? `The model refuses the change. ${plan.data.message}` : 'The model refuses the change.');
    const changes = plan.data.changes || [];
    const fresh = changes.filter(ch => ch.type === 'create').length;
    count.textContent = `${fresh} new · ${changes.length - fresh} changed`;
    const kindTitle = k => S.byKind[k]?.title || k;
    fill(body, el('p', { class: 'wizard-q', text: 'Everything this creates or changes, applied as one change:' }), impactLine(plan.data.impact),
      el('ul', { class: 'wizard-review' }, changes.map(ch => el('li', {},
        Sheet.icon(kindIcon(ch.kind)), el('span', { class: 'wr-kind subtle', text: kindTitle(ch.kind) }), el('span', { class: 'wr-name', text: ch.name }),
        el('span', { class: 'badge ' + (ch.type === 'create' ? 'badge-success' : 'badge-info'), text: ch.type === 'create' ? 'New' : ch.type === 'delete' ? 'Removed' : 'Changed' })))),
      el('details', {}, el('summary', { text: 'The objects as they will be' }),
        el('pre', { class: 'mono', text: JSON.stringify(changes.map(ch => ch.after), null, 2) })));
    next.disabled = false;
  };
  const made = [];
  back.addEventListener('click', () => { if (at > 0) { at--; show(); } });
  next.addEventListener('click', async () => {
    if (done) return Sheet.closeNow();
    if (at < steps.length) {
      const problem = steps[at].check?.(state);
      if (problem) return fail(problem);
      at++;
      return show();
    }
    const r = await Feedback.busy(next, () => api('POST', '/apply', { changesets: [cs], note: 'wizard: ' + title }));
    if (!r) return;
    if (!r.ok) return fail(r.data?.message ? `The change was not applied; nothing changed. ${r.data.message}` : 'The change was not applied; nothing changed.');
    done = true;
    cs = null;
    afterWrite(r);
    // The page under the sheet shows the new objects once the sheet closes.
    S.stale = true;
    // The end (Peak-End): what is now true, and links to what was made.
    const direct = r.headers?.get?.('Testudo-Applied-Directly');
    fill(prog, all.map(st => el('li', { class: 'done' }, el('span', {}, Sheet.icon('check'), st.title))));
    fill(body, el('div', { class: 'empty wizard-done' }, el('div', { class: 'ico' }, Sheet.icon('circle-check-big')),
      el('h4', { text: `${title}: applied` }),
      el('p', { text: direct ? `${made.length} objects are applied on this firewall.` : `${made.length} objects are applied. Confirm the change in the bar at the top, or it rolls back by itself.` })),
      el('ul', { class: 'wizard-review' }, made.map(m => el('li', {}, Sheet.icon(kindIcon(m.kind)), el('span', { class: 'wr-kind subtle', text: S.byKind[m.kind]?.title || m.kind }),
        el('a', { class: 'wr-name', href: `#/${m.plural}?open=${m.id}`, text: m.name, onclick: () => Sheet.closeNow() })))),
      el('p', {}, el('a', { href: '#/live/diagnose', onclick: () => Sheet.closeNow() }, 'Check it with Diagnose')));
    back.hidden = true;
    count.textContent = '';
    next.textContent = 'Done';
    next.disabled = false;
  });
  show();
}

// uuid is a random (version 4) UUID; crypto.randomUUID needs a secure
// context, which a console on plain HTTP is not.
function uuid() {
  const b = crypto.getRandomValues(new Uint8Array(16));
  b[6] = (b[6] & 0x0f) | 0x40;
  b[8] = (b[8] & 0x3f) | 0x80;
  const h = [...b].map(x => x.toString(16).padStart(2, '0')).join('');
  return `${h.slice(0, 8)}-${h.slice(8, 12)}-${h.slice(12, 16)}-${h.slice(16, 20)}-${h.slice(20)}`;
}

// field is a labelled input bound to state[key].
function field(state, key, label, attrs = {}, help) {
  // Several choices: the ObjectPicker (docs/design/components/ObjectPicker),
  // never a native multi-select. attrs.literalKey takes typed addresses
  // into state[literalKey] beside the objects.
  if (attrs.multiple && window.Testudo?.ui?.ObjectPicker) {
    const items = attrs.options.map(([id, name]) => ({ id, name }));
    const lits = attrs.literalKey ? [].concat(state[attrs.literalKey] || []).flatMap(v => String(v).split(/[\s,]+/)).filter(Boolean) : [];
    const p = window.Testudo.ui.ObjectPicker({ label, multiple: true, value: state[key] || [], literals: lits, literal: attrs.literalKey ? 'address' : null,
      sources: [{ kind: key, title: attrs.sourceTitle || label, icon: attrs.icon || { zones: 'network', out: 'network', lists: 'shield-alert', cats: 'shield-alert' }[key] || 'hash', load: async () => items }],
      onChange: () => { const v = p.get(); state[key] = v.refs; if (attrs.literalKey) state[attrs.literalKey] = v.literals; } });
    state[key] = state[key] || [];
    const lab = el('label', { for: p.input.id, text: label });
    return el('div', { class: 'wizard-field', role: 'group' }, lab, p.node, help ? el('small', { class: 'dim', text: help }) : null);
  }
  // The default goes into the state before the input is built, so a list
  // shows the choice the wizard will use (it showed the first option while
  // the state held the default).
  if (state[key] === undefined && attrs.value !== undefined) state[key] = attrs.value;
  const input = attrs.options
    ? el('select', { 'aria-label': label }, attrs.options.map(([v, t]) => el('option', { value: v, text: t,
      selected: (attrs.multiple ? (state[key] || []).includes(v) : state[key] === v) || null })))
    : el('input', { 'aria-label': label, value: state[key] ?? attrs.value ?? '', placeholder: attrs.placeholder || '', inputmode: attrs.inputmode || null,
      type: attrs.type || null, autocomplete: attrs.type === 'password' ? 'new-password' : null });
  if (attrs.options && !attrs.multiple && state[key] === undefined) state[key] = input.value;
  input.addEventListener(attrs.options ? 'change' : 'input', () => {
    state[key] = attrs.multiple ? [...input.selectedOptions].map(o => o.value) : input.value.trim();
  });
  return el('label', { class: 'wizard-field' }, el('span', { text: label }), input, help ? el('small', { class: 'dim', text: help }) : null);
}

const isIP = v => /^(\d{1,3}\.){3}\d{1,3}$/.test(v) || /^[0-9a-f:]+$/i.test(v) && v.includes(':');
const isPort = v => /^\d{1,5}$/.test(v) && +v > 0 && +v < 65536;

// dynamicWAN is the interface of a zone that takes its address by DHCP or
// PPPoE (ADR 0035, DD4): a forward on it names the interface and no
// address, so it follows the address the line gets.
function dynamicWAN(ifs, pppoe, zone) {
  const dialled = new Set((pppoe || []).filter(p => p.enabled !== false).map(p => p.device));
  return (ifs || []).find(i => i.zone === zone && i.enabled !== false && (i.dhcp || dialled.has(i.device)));
}

async function portForward() {
  const [zones, aliases, hosts, groups, ifsRes, pppoeRes] = await Promise.all([api('GET', '/zones'), api('GET', '/aliases'), api('GET', '/hosts'), api('GET', '/host-groups'),
    api('GET', '/interfaces'), api('GET', '/pppoe')]);
  const dyn = z => dynamicWAN(ifsRes.data, pppoeRes.data, z);
  const zs = (zones.data || []).map(z => [z.id, z.name]);
  const wan = (zones.data || []).find(z => /wan|internet|outside|uplink/i.test(z.name))?.id;
  const as = [...(hosts.data || []).map(h => [h.id, `${h.name} (host)`]), ...(groups.data || []).map(g => [g.id, `${g.name} (host group)`]),
    ...(aliases.data || []).filter(a => a.type === 'intel' || a.type === 'geoip' || a.type === 'url_table').map(a => [a.id, `${a.name} (${a.type})`])];
  wizard('Port forward', [
    { title: 'What', render: s => el('div', {}, field(s, 'name', 'Name', { placeholder: 'web-server' }),
      field(s, 'proto', 'Protocol', { options: [['tcp', 'TCP'], ['udp', 'UDP']] }),
      field(s, 'port', 'Port outside', { placeholder: '443', inputmode: 'numeric' }),
      field(s, 'to', 'Server inside', { placeholder: '10.0.0.10' }),
      field(s, 'toPort', 'Port on the server', { placeholder: 'the same', inputmode: 'numeric' })),
      check: s => !/^[A-Za-z0-9._-]+$/.test(s.name || '') ? 'A name: letters, digits, dot, dash, underscore.'
        : !isPort(s.port) ? 'The port outside is 1 to 65535.' : !isIP(s.to || '') ? 'The server is an address.'
        : s.toPort && !isPort(s.toPort) ? 'The port on the server is 1 to 65535.' : null },
    { title: 'Where', render: s => el('div', {}, field(s, 'zone', 'From the zone', { options: zs, value: wan || zs[0]?.[0] }),
      field(s, 'ext', 'Address outside', { placeholder: 'any address of the zone' }, 'Leave empty to forward the port on every address of the zone; a line that gets its address by DHCP or PPPoE takes none, so the forward follows it.'),
      field(s, 'reflect', 'From inside too', { options: [['yes', 'Yes, reachable from inside by the public name (NAT reflection)'], ['no', 'No']] })),
      check: s => !s.zone ? 'Pick the zone the connections come from.' : s.ext && !isIP(s.ext) ? 'The address outside is an address.'
        : s.ext && dyn(s.zone) ? `${dyn(s.zone).device} gets its address by ${dyn(s.zone).dhcp ? 'DHCP' : 'PPPoE'}: leave the address outside empty so the forward follows it.` : null },
    { title: 'Who may', render: s => el('div', {},
      field(s, 'sources', 'Who may connect', { options: as, multiple: true, literalKey: 'nets', sourceTitle: 'Hosts, groups and lists', icon: 'server' }, 'Hosts, host groups, lists or typed addresses; empty: anyone.'),
      field(s, 'rule', 'Make the filter rule too', { options: [['yes', 'Yes, let these sources in'], ['no', 'No, only the NAT rule']] })) },
  ], async (s, create) => {
    const toPort = s.toPort || s.port;
    const line = dyn(s.zone);
    await create('nat-rules', { name: s.name, enabled: true, type: 'dnat', zone: s.zone, protocol: s.proto, port: s.port,
      ...(line ? { interface: line.id } : s.ext ? { destination: s.ext } : {}), translate_to: s.to, translate_port: toPort,
      reflection: s.reflect !== 'no' });
    if (s.rule !== 'no') {
      await create('filter-rules', { name: s.name + '-in', enabled: true, sequence: 100, action: 'accept', from_zones: zl(s.zone), protocol: s.proto, to_addresses: lits([s.to]), services: lits([toPort]),
        from_addresses: [...(s.sources || []), ...lits([].concat(s.nets || []).flatMap(v => String(v).split(/[\s,]+/)))] });
    }
  });
}

async function networkSegment() {
  const [zones, nodes] = await Promise.all([api('GET', '/zones'), api('GET', '/cluster-nodes')]);
  const zs = (zones.data || []).map(z => [z.id, z.name]);
  const ns = (nodes.data || []).map(n => [n.id, n.name]);
  wizard('New network segment', [
    { title: 'What', render: s => el('div', {}, field(s, 'name', 'Name of the segment and its zone', { placeholder: 'guests' }),
      field(s, 'node', 'On the node', { options: ns }), field(s, 'parent', 'Device', { placeholder: 'eth1' }, 'The physical device, or the parent of the VLAN.'),
      field(s, 'vid', 'VLAN', { placeholder: 'none', inputmode: 'numeric' }, 'A tag 1 to 4094 makes a VLAN on the device; empty uses the device itself.')),
      check: s => !/^[A-Za-z0-9._-]+$/.test(s.name || '') ? 'A name: letters, digits, dot, dash, underscore.' : !s.node ? 'Add the node to the cluster first (Cluster & HA).'
        : !/^[A-Za-z0-9_.-]{1,15}$/.test(s.parent || '') ? 'A device name.' : s.vid && !(+s.vid >= 1 && +s.vid <= 4094) ? 'The VLAN is 1 to 4094.' : null },
    { title: 'Addresses', render: s => el('div', {}, field(s, 'cidr', 'The firewall\'s address in it', { placeholder: '10.20.0.1/24' }),
      field(s, 'dhcp', 'DHCP for the devices', { options: [['yes', 'Yes, addresses .100 to .199'], ['no', 'No']] })),
      check: s => !/^(\d{1,3}\.){3}\d{1,3}\/(\d|[12]\d|3[0-2])$/.test(s.cidr || '') ? 'An IPv4 address with its prefix, such as 10.20.0.1/24.' : null },
    { title: 'Who may', render: s => el('div', {}, field(s, 'out', 'It may reach these zones', { options: zs, multiple: true }, 'A rule for each; everything else from the segment is dropped.')) },
  ], async (s, create) => {
    const scope = 'node:' + s.node;
    const device = s.vid ? `${s.parent}.${s.vid}` : s.parent;
    const zone = await create('zones', { name: s.name, default_action: 'drop' });
    if (s.vid) await create('vlans', { name: s.name + '-vlan', scope, enabled: true, device, parent: s.parent, vid: +s.vid });
    await create('interfaces', { name: s.name, scope, enabled: true, device, zone, addresses: [s.cidr] });
    if (s.dhcp !== 'no') {
      const [ip, bits] = s.cidr.split('/');
      const o = ip.split('.').map(Number);
      const net = `${o[0]}.${o[1]}.${o[2]}.0/${bits}`;
      await create('dhcp-scopes', { name: s.name + '-dhcp', scope, enabled: true, interface: device, subnet: +bits <= 24 ? net : s.cidr,
        ...(+bits <= 24 ? { pools: [`${o[0]}.${o[1]}.${o[2]}.100-${o[0]}.${o[1]}.${o[2]}.199`] } : {}), router: ip });
    }
    for (const z of s.out || []) {
      await create('filter-rules', { name: `${s.name}-to-${zs.find(x => x[0] === z)?.[1] || 'zone'}`, enabled: true, sequence: 200,
        action: 'accept', from_zones: zl(zone), to_zones: zl(z), protocol: 'any' });
    }
  });
}

// ---- Wi-Fi (docs/decisions/0037-wifi-access-point.md) ----
// Need-to-know: a Wi-Fi network reaches the internet and nothing else
// unless the operator picks a zone; its devices are kept apart from each
// other unless asked; there is no open network here (a guest network
// with a portal is its own task).
const ssidOK = v => !!v && new TextEncoder().encode(v).length <= 32 && !/[\r\n]/.test(v);
// The model takes 8 to 63 characters; a new network asks for 12.
const wifiPassOK = v => /^[\x20-\x7e]{12,63}$/.test(v || '');
const wifiSlug = v => (v || '').toLowerCase().replace(/[^a-z0-9]+/g, '-').replace(/^-|-$/g, '').slice(0, 40) || 'wifi';
const guessCountry = () => ((navigator.language || '').split('-')[1] || '').toUpperCase();
// wifiFields asks for the network: its name, security, passphrase, the
// country of the radio (when there is none yet) and whether devices see
// each other.
function wifiFields(s, withCountry = true) {
  return [
    field(s, 'ssid', 'Network name (SSID)', { placeholder: 'office' }, 'What phones and laptops show.'),
    field(s, 'security', 'Security', { options: [['wpa2-wpa3', 'WPA2 and WPA3: every device, newer ones with WPA3'],
      ['wpa3', 'WPA3 only: newer devices'], ['wpa2', 'WPA2 only: for old devices that fail with the first']], value: 'wpa2-wpa3' }),
    field(s, 'pass', 'Passphrase', { type: 'password' }, '12 to 63 characters. Kept in the node\'s secret store as a credential, never shown again.'),
    withCountry ? field(s, 'country', 'Country', { value: guessCountry() || 'DE', placeholder: 'DE' }, 'Two letters: the channels and the power the law allows there.') : null,
    field(s, 'isolate', 'Devices on this network', { options: [['yes', 'Apart: each reaches what the rules allow, not the others'],
      ['no', 'Together: they may reach each other (printers, casting)']], value: 'yes' }),
  ];
}
const wifiCheck = (s, withCountry = true) => !ssidOK(s.ssid) ? 'A network name of 1 to 32 bytes, on one line.'
  : !wifiPassOK(s.pass) ? 'A passphrase of 12 to 63 characters: letters, digits, spaces, punctuation.'
    : withCountry && !/^[A-Za-z]{2}$/.test(s.country || '') ? 'The country as two letters, such as DE.' : null;
// addWiFi makes the radio (unless the device has one), the credential
// and the network. w: { scope, device, radio } with radio the device's
// radio if it has one.
async function addWiFi(s, w, create) {
  const band = s.band || '2.4ghz';
  const radio = w.radio?.id || await create('wifi-radios', { name: 'radio-' + w.device, scope: w.scope, enabled: true, device: w.device, band,
    channel: +(s.channel || (band === '5ghz' ? 36 : 6)), country: (s.country || '').toUpperCase() });
  const name = wifiSlug(s.ssid);
  const cred = await create('credentials', { name: 'wifi-' + name, type: 'psk', value: s.pass });
  await create('wifi-networks', { name, scope: w.scope, enabled: true, radio, ssid: s.ssid, security: s.security || 'wpa2-wpa3', credential: cred,
    isolate: s.isolate !== 'no' });
}
// wifiTaken says why this wizard makes no further network on a device's
// radio, or null: the radio's own device is taken by its first network,
// and a further one needs a bridge (W10), which the Guest Wi-Fi wizard
// makes.
const wifiTaken = (radio, nets) => {
  const n = radio && (nets || []).find(x => x.radio === radio.id && !x.bridge);
  return n ? `${radio.device} sends "${n.ssid}" on its own device already. A further network needs a bridge of its own: use Guest Wi-Fi, or add a bridge under Interfaces and a network that names it.` : null;
};

async function wifiNetwork() {
  const [{ zs, wan }, ns, ifsRes, zonesRes, radiosRes, netsRes, natRes, rulesRes, resRes] = await Promise.all([zoneOpts(), nodeOpts(),
    api('GET', '/interfaces'), api('GET', '/zones'), api('GET', '/wifi-radios'), api('GET', '/wifi-networks'), api('GET', '/nat-rules'),
    api('GET', '/filter-rules'), api('GET', '/dns-resolvers')]);
  const ifs = ifsRes.data || [], zones = zonesRes.data || [], rules = rulesRes.data || [];
  const zoneName = id => zones.find(z => z.id === id)?.name || zs.find(z => z[0] === id)?.[1] || 'zone';
  const ifaceOf = s => ifs.find(i => i.device === s.device && i.scope === 'node:' + s.node);
  const radioOf = s => (radiosRes.data || []).find(r => r.device === s.device && r.scope === 'node:' + s.node);
  // A rule from the zone to another exists already (the factory network's
  // wifi-to-wan, an earlier run).
  const allowed = (from, to) => rules.some(r => r.enabled !== false && r.action === 'accept' && (r.from_zones || []).includes(from) && (r.to_zones || []).includes(to));
  wizard('Wi-Fi network', [
    { title: 'Radio', render: s => el('div', {}, field(s, 'node', 'On the node', { options: ns }),
      field(s, 'device', 'Wi-Fi device', { value: 'wifi0' }, 'The Wi-Fi card\'s device, such as wifi0.'),
      field(s, 'band', 'Band', { options: [['2.4ghz', '2.4 GHz: further, every device'], ['5ghz', '5 GHz: faster, nearer; only if the card may send there']], value: '2.4ghz' }),
      field(s, 'channel', 'Channel', { placeholder: 'empty: 6 on 2.4 GHz, 36 on 5 GHz', inputmode: 'numeric' }, 'A device that has a radio keeps its band and channel.')),
    check: s => !s.node ? 'Add the node to the cluster first (Cluster & HA).' : !/^[A-Za-z0-9_.-]{1,15}$/.test(s.device || '') ? 'A device name, such as wifi0.'
      : s.channel && !/^\d{1,3}$/.test(s.channel) ? 'A channel number, or empty.' : wifiTaken(radioOf(s), netsRes.data) },
    { title: 'Network', render: s => el('div', {}, ...wifiFields(s, !radioOf(s)).filter(Boolean)), check: s => wifiCheck(s, !radioOf(s)) },
    { title: 'Who may', render: s => { const i = ifaceOf(s); return el('div', {},
      i ? el('p', { class: 'wizard-q', text: `${s.device} is in the zone ${zoneName(i.zone)} with ${(i.addresses || []).join(', ') || 'no address'}; the network joins it.` })
        : field(s, 'cidr', 'The firewall\'s address on Wi-Fi', { value: '192.168.50.1/24' }, 'In a zone wifi of its own; devices get .100 to .199 by DHCP.'),
      field(s, 'internet', 'The internet', { options: [['yes', 'Yes, through the uplink'], ['no', 'No']], value: 'yes' }),
      field(s, 'out', 'And these zones', { options: zs.filter(z => z[0] !== wan && z[0] !== i?.zone), multiple: true },
        'Nothing else: Wi-Fi reaches no other zone, nor SSH or the console, unless picked here or granted (need-to-know).')); },
    check: s => !ifaceOf(s) && !/^(\d{1,3}\.){3}\d{1,3}\/(\d|[12]\d|3[0-2])$/.test(s.cidr || '') ? 'An IPv4 address with its prefix, such as 192.168.50.1/24.' : null },
  ], async (s, create, update) => {
    const scope = 'node:' + s.node;
    let iface = ifaceOf(s), zone = iface?.zone;
    if (!iface) {
      zone = zones.find(z => z.name === 'wifi')?.id || await create('zones', { name: 'wifi', default_action: 'drop' });
      const [ip, bits] = s.cidr.split('/');
      const o = ip.split('.').map(Number);
      const ifID = await create('interfaces', { name: 'wifi-' + s.device, scope, enabled: true, device: s.device, zone, addresses: [s.cidr] });
      const resolver = (resRes.data || []).find(r => r.enabled !== false && (r.scope === scope || r.scope === 'global'));
      await create('dhcp-scopes', { name: `wifi-${s.device}-dhcp`, scope, enabled: true, interface: ifID, subnet: +bits <= 24 ? `${o[0]}.${o[1]}.${o[2]}.0/${bits}` : s.cidr,
        ...(+bits <= 24 ? { pools: [`${o[0]}.${o[1]}.${o[2]}.100-${o[0]}.${o[1]}.${o[2]}.199`] } : {}), router: ip, ...(resolver ? { dns_servers: [ip] } : {}) });
      if (resolver) await update('dns-resolvers', resolver, { interfaces: [...(resolver.interfaces || []), ifID] });
    }
    if (s.internet !== 'no' && wan && !allowed(zone, wan)) {
      await create('filter-rules', { name: `${zoneName(zone) === 'zone' ? 'wifi' : zoneName(zone)}-to-wan`, enabled: true, sequence: 210, action: 'accept',
        from_zones: zl(zone), to_zones: zl(wan), protocol: 'any' });
      if (!(natRes.data || []).some(n => n.enabled !== false && n.type === 'masquerade' && n.zone === wan)) {
        await create('nat-rules', { name: 'wan-masquerade', enabled: true, type: 'masquerade', zone: wan, protocol: 'any' });
      }
    }
    for (const z of s.out || []) {
      if (!allowed(zone, z)) await create('filter-rules', { name: `wifi-to-${zoneName(z)}`, enabled: true, sequence: 220, action: 'accept', from_zones: zl(zone), to_zones: zl(z), protocol: 'any' });
    }
    await addWiFi(s, { scope, device: s.device, radio: radioOf(s) }, create);
  });
}

// ---- Guest Wi-Fi (ADR 0037, W10 and W11) ----
// A guest network is a further network of the radio, on a bridge of its
// own in the zone guest: it reaches the internet and nothing else, its
// devices never see each other, and nobody gets through before the
// captive portal lets them (a voucher, or the terms). The radio's first
// network keeps its device.
async function guestWiFi() {
  const [{ wan }, ns, ifsRes, radiosRes, netsRes, natRes, rulesRes, resRes, bridgesRes, portalsRes, zonesRes] = await Promise.all([
    zoneOpts(), nodeOpts(), api('GET', '/interfaces'), api('GET', '/wifi-radios'), api('GET', '/wifi-networks'), api('GET', '/nat-rules'),
    api('GET', '/filter-rules'), api('GET', '/dns-resolvers'), api('GET', '/bridges'), api('GET', '/captive-portals'), api('GET', '/zones')]);
  const zones = zonesRes.data || [];
  const radioOf = s => (radiosRes.data || []).find(r => r.device === s.device && r.scope === 'node:' + s.node);
  const netsOf = r => (netsRes.data || []).filter(n => r && n.radio === r.id);
  const guestZone = zones.find(z => z.name === 'guest');
  // The guest zone has an interface on this node already (an earlier run,
  // another radio): the network joins its bridge.
  const guestIf = s => guestZone && (ifsRes.data || []).find(i => i.zone === guestZone.id && i.scope === 'node:' + s.node);
  const allowed = (from, to) => (rulesRes.data || []).some(r => r.enabled !== false && r.action === 'accept' && (r.from_zones || []).includes(from) && (r.to_zones || []).includes(to));
  wizard('Guest Wi-Fi', [
    { title: 'Radio', render: s => el('div', {}, field(s, 'node', 'On the node', { options: ns }),
      field(s, 'device', 'Wi-Fi device', { value: 'wifi0' }, 'The Wi-Fi card\'s device, such as wifi0. The guest network is sent next to the card\'s other networks.'),
      radioOf(s) ? null : field(s, 'country', 'Country', { value: guessCountry() || 'DE', placeholder: 'DE' }, 'The card has no radio yet: two letters, for the channels and the power the law allows.')),
    check: s => !s.node ? 'Add the node to the cluster first (Cluster & HA).' : !/^[A-Za-z0-9_.-]{1,13}$/.test(s.device || '') ? 'A device name of up to 13 characters, such as wifi0.'
      : !radioOf(s) && !/^[A-Za-z]{2}$/.test(s.country || '') ? 'The country as two letters, such as DE.'
        : netsOf(radioOf(s)).length >= 8 ? `${s.device} sends 8 networks already, as many as a card sends.` : null },
    { title: 'Network', render: s => el('div', {},
      field(s, 'ssid', 'Network name (SSID)', { value: 'Guests' }, 'What guests\' phones show.'),
      field(s, 'security', 'Joining', { options: [['wpa2-wpa3', 'With a passphrase you post for guests: the air is encrypted'],
        ['open', 'Open: no passphrase; the portal is the only door and the air is not encrypted']], value: 'wpa2-wpa3' }),
      s.security === 'open' ? null : field(s, 'pass', 'Passphrase', { type: 'password' }, '12 to 63 characters, for the sign at the reception. Kept as a credential.'),
      el('p', { class: 'wizard-q', text: 'Guests\' devices are always apart: each reaches the internet, not the others.' })),
    check: s => !ssidOK(s.ssid) ? 'A network name of 1 to 32 bytes, on one line.'
      : (netsRes.data || []).some(n => n.ssid === s.ssid && n.radio === radioOf(s)?.id) ? `${s.device} sends "${s.ssid}" already.`
        : s.security !== 'open' && !wifiPassOK(s.pass) ? 'A passphrase of 12 to 63 characters: letters, digits, spaces, punctuation.' : null },
    { title: 'Sign-in', render: s => { const i = guestIf(s); return el('div', {},
      i ? el('p', { class: 'wizard-q', text: `The zone guest is on ${i.device} with ${(i.addresses || []).join(', ')}; the network joins it.` })
        : field(s, 'cidr', 'The firewall\'s address for guests', { value: '192.168.60.1/24' }, 'In a zone guest of its own, on the bridge br-guest; guests get .100 to .199 by DHCP.'),
      field(s, 'methods', 'Guests get in with', { options: [['vouchers', 'A voucher code staff hand out'], ['terms', 'Accepting the terms of use'],
        ['vouchers terms', 'Either: a voucher, or the terms'], ['directory', 'Their account: the sign-in of the console and the VPN'],
        ['vouchers directory', 'Either: a voucher, or their account']], value: 'vouchers' }, 'The page is on HTTPS; single sign-on needs the portal\'s host name, set on the portal afterwards.'),
      field(s, 'duration', 'A sign-in lasts', { value: '8h' }, 'Such as 8h or 24h; a voucher counts from its first use.'),
      field(s, 'codes', 'Vouchers to print now', { value: '20', inputmode: 'numeric' }, 'A first batch, each good for one device for a day; more under Guests › Vouchers.'),
      el('p', { class: 'wizard-q', text: 'Guests reach the internet only: no other zone, no SSH, no console (need-to-know).' })); },
    check: s => !guestIf(s) && !/^(\d{1,3}\.){3}\d{1,3}\/(1[6-9]|2[0-8])$/.test(s.cidr || '') ? 'An IPv4 address with a prefix of /16 to /28, such as 192.168.60.1/24.'
      : !/^\d+[mh]$/.test(s.duration || '') ? 'A duration such as 8h.'
        : (s.methods || '').includes('vouchers') && !/^([1-9]\d{0,2}|1000)$/.test(s.codes || '') ? '1 to 1000 vouchers.' : null },
  ], async (s, create, update) => {
    const scope = 'node:' + s.node;
    const zone = guestZone?.id || await create('zones', { name: 'guest', default_action: 'drop' });
    let iface = guestIf(s), bridge;
    if (iface) {
      bridge = (bridgesRes.data || []).find(b => b.device === iface.device && b.scope === scope)?.id;
    } else {
      bridge = (bridgesRes.data || []).find(b => b.device === 'br-guest' && b.scope === scope)?.id
        || await create('bridges', { name: 'guest', scope, enabled: true, device: 'br-guest' });
      const [ip, bits] = s.cidr.split('/');
      const o = ip.split('.').map(Number);
      const ifID = await create('interfaces', { name: 'guest', scope, enabled: true, device: 'br-guest', zone, addresses: [s.cidr] });
      const resolver = (resRes.data || []).find(r => r.enabled !== false && (r.scope === scope || r.scope === 'global'));
      await create('dhcp-scopes', { name: 'guest-dhcp', scope, enabled: true, interface: ifID, subnet: +bits <= 24 ? `${o[0]}.${o[1]}.${o[2]}.0/${bits}` : s.cidr,
        ...(+bits <= 24 ? { pools: [`${o[0]}.${o[1]}.${o[2]}.100-${o[0]}.${o[1]}.${o[2]}.199`] } : {}), router: ip, ...(resolver ? { dns_servers: [ip] } : {}) });
      if (resolver) await update('dns-resolvers', resolver, { interfaces: [...(resolver.interfaces || []), ifID] });
    }
    if (!bridge) throw new Error(`The zone guest is on ${iface.device}, which is not a bridge: a guest network needs one (Interfaces › Bridges).`);
    if (wan && !allowed(zone, wan)) {
      await create('filter-rules', { name: 'guest-to-wan', enabled: true, sequence: 230, action: 'accept', from_zones: zl(zone), to_zones: zl(wan), protocol: 'any' });
      if (!(natRes.data || []).some(n => n.enabled !== false && n.type === 'masquerade' && n.zone === wan)) {
        await create('nat-rules', { name: 'wan-masquerade', enabled: true, type: 'masquerade', zone: wan, protocol: 'any' });
      }
    }
    const radio = radioOf(s)?.id || await create('wifi-radios', { name: 'radio-' + s.device, scope, enabled: true, device: s.device, band: '2.4ghz',
      channel: 6, country: (s.country || '').toUpperCase() });
    const name = wifiSlug(s.ssid);
    const cred = s.security === 'open' ? null : await create('credentials', { name: 'wifi-' + name, type: 'psk', value: s.pass });
    await create('wifi-networks', { name, scope, enabled: true, radio, ssid: s.ssid, security: s.security, isolate: true, bridge,
      ...(cred ? { credential: cred } : {}) });
    const portal = (portalsRes.data || []).find(p => (p.zones || []).includes(zone))?.id
      || await create('captive-portals', { name: 'guest', enabled: true, zones: [zone], methods: s.methods.split(' '), duration: s.duration, title: s.ssid });
    if (s.methods.includes('vouchers')) {
      await create('voucher-batches', { name: 'guest-' + new Date().toISOString().slice(0, 10), enabled: true, portal, count: +s.codes, duration: '24h' });
    }
  });
}

// ---- Enterprise Wi-Fi (ADR 0037, W12) ----
// A network where each user signs in with their account or certificate:
// the access point asks the node's own FreeRADIUS as a RADIUS client of
// its own (vendor hostapd, the loopback, a shared secret made here),
// network access decides who gets in and the role, and the role's VLAN
// puts the session onto a bridge of this node in the role's zone: an
// existing one, or a new one the wizard makes with its address and DHCP.
async function enterpriseWiFi() {
  const [ns, ifsRes, radiosRes, netsRes, bridgesRes, rolesRes, settingsRes, zonesRes, resRes] = await Promise.all([nodeOpts(),
    api('GET', '/interfaces'), api('GET', '/wifi-radios'), api('GET', '/wifi-networks'), api('GET', '/bridges'), api('GET', '/nac-roles'),
    api('GET', '/nac-settings'), api('GET', '/zones'), api('GET', '/dns-resolvers')]);
  const ifs = ifsRes.data || [], bridges = bridgesRes.data || [], roles = rolesRes.data || [], zones = zonesRes.data || [];
  const settings = (settingsRes.data || []).find(x => x.enabled !== false);
  const zoneName = id => zones.find(z => z.id === id)?.name || 'zone';
  const radioOf = s => (radiosRes.data || []).find(r => r.device === s.device && r.scope === 'node:' + s.node);
  const netsOf = r => (netsRes.data || []).filter(n => r && n.radio === r.id);
  const bare = s => netsOf(radioOf(s)).some(n => !n.bridge);
  // The bridges of this node in a zone: an interface of the zone on a bridge.
  const bridgesIn = (s, zone) => ifs.filter(i => i.zone === zone && i.scope === 'node:' + s.node)
    .map(i => bridges.find(b => b.device === i.device && b.scope === 'node:' + s.node)).filter(Boolean);
  const siteVID = r => (r.vlans || []).find(c => !c.client)?.vid;
  const rows = s => roles.map(r => ({ r, br: s['br_' + r.id], vid: +s['vid_' + r.id], cidr: s['cidr_' + r.id] })).filter(x => x.br);
  wizard('Enterprise Wi-Fi', [
    { title: 'Radio', render: s => el('div', {}, field(s, 'node', 'On the node', { options: ns }),
      field(s, 'device', 'Wi-Fi device', { value: 'wifi0' }, 'The Wi-Fi card\'s device, such as wifi0. The network is sent next to the card\'s other networks.'),
      radioOf(s) ? null : field(s, 'country', 'Country', { value: guessCountry() || 'DE', placeholder: 'DE' }, 'The card has no radio yet: two letters, for the channels and the power the law allows.')),
    check: s => !settings ? 'Set up network access first (Policy › Network access): it decides who signs in.'
      : !s.node ? 'Add the node to the cluster first (Cluster & HA).' : !/^[A-Za-z0-9_.-]{1,10}$/.test(s.device || '') ? 'A device name of up to 10 characters, such as wifi0.'
        : !radioOf(s) && !/^[A-Za-z]{2}$/.test(s.country || '') ? 'The country as two letters, such as DE.'
          : netsOf(radioOf(s)).length >= 8 ? `${s.device} sends 8 networks already, as many as a card sends.` : null },
    { title: 'Network', render: s => el('div', {},
      field(s, 'ssid', 'Network name (SSID)', { value: 'Corp' }, 'What phones and laptops show.'),
      field(s, 'security', 'Security', { options: [['wpa2-enterprise', 'WPA2/WPA3-Enterprise: every device'], ['wpa3-enterprise', 'WPA3-Enterprise only: newer devices']], value: 'wpa2-enterprise' }),
      field(s, 'isolate', 'Devices on this network', { options: [['yes', 'Apart: each reaches what its role allows, not the others'],
        ['no', 'Together: they may reach each other']], value: 'yes' })),
    check: s => !ssidOK(s.ssid) ? 'A network name of 1 to 32 bytes, on one line.'
      : (netsRes.data || []).some(n => n.ssid === s.ssid && n.radio === radioOf(s)?.id) ? `${s.device} sends "${s.ssid}" already.` : null },
    { title: 'Sign-in', render: s => el('div', {},
      el('p', { class: 'wizard-q', text: `Users sign in with ${settings?.eap_tls ? 'a certificate (EAP-TLS)' : ''}${settings?.eap_tls && settings?.ttls ? ' or ' : ''}${settings?.ttls ? 'their account (EAP-TTLS)' : ''}${!settings?.eap_tls && !settings?.ttls ? 'no method yet' : ''}, as network access is set up.` }),
      settings?.ttls ? null : field(s, 'ttls', 'Their account and password', { options: [['yes', 'Yes: the sign-in of the console and the VPN (EAP-TTLS)'], ['no', 'No: certificates only']], value: 'yes' },
        'Turns on EAP-TTLS for network access. An account that needs a one-time code cannot sign in this way; it uses a certificate.'),
      field(s, 'mode', 'At first', { options: [['monitor', 'Monitor: whoever signs in gets the default role; Testudo records what Enforce would do'],
        ['enforce', 'Enforce: the policies decide each role']], value: 'monitor' }),
      field(s, 'def', 'Default role', { options: [['', '–'], ...roles.filter(r => !r.builtin).map(r => [r.id, `${r.name} (zone ${zoneName(r.zone)})`])] },
        'What Monitor hands out.')),
    check: s => !settings?.server_certificate ? 'Network access has no server certificate yet: devices check it before they send a password (Policy › Network access › Settings).'
      : !settings.eap_tls && !settings.ttls && s.ttls !== 'yes' ? 'Turn on account sign-in, or EAP-TLS in network access.'
        : s.mode === 'monitor' && !s.def ? 'Monitor hands out the default role: pick one.' : null },
    { title: 'VLANs', render: s => el('div', {},
      el('p', { class: 'wizard-q', text: 'Each role\'s VLAN puts a session onto a bridge of this node in the role\'s zone. Roles not on this network are refused here.' }),
      ...roles.map(r => {
        const have = bridgesIn(s, r.zone);
        return el('div', { class: 'wizard-group' },
          field(s, 'br_' + r.id, `${r.name} (zone ${zoneName(r.zone)})`, { options: [['', 'Not on this network'],
            ...have.map(b => [b.id, `On the bridge ${b.device}`]), ['new', `On a new bridge in the zone ${zoneName(r.zone)}`]],
          value: have[0]?.id || (r.id === s.def || r.builtin === 'registration' ? 'new' : '') }),
          s['br_' + r.id] ? field(s, 'vid_' + r.id, 'VLAN ID', { inputmode: 'numeric', placeholder: '20', value: String(siteVID(r) || '') },
            'The VLAN the role hands out on this access point.') : null,
          s['br_' + r.id] === 'new' ? field(s, 'cidr_' + r.id, 'The firewall\'s address there', { placeholder: '10.20.0.1/24' }, 'Devices get .100 to .199 by DHCP.') : null);
      })),
    check: s => {
      const rs = rows(s), seen = {};
      for (const x of rs) {
        if (!(x.vid >= 1 && x.vid <= 4094)) return `${x.r.name}: a VLAN ID from 1 to 4094.`;
        if (x.br === 'new' && !/^(\d{1,3}\.){3}\d{1,3}\/(1[6-9]|2[0-8])$/.test(x.cidr || '')) return `${x.r.name}: an IPv4 address with a prefix of /16 to /28, such as 10.20.0.1/24.`;
        const where = x.br === 'new' ? 'new:' + x.vid : x.br;
        if (seen[x.vid] && seen[x.vid] !== where) return `VLAN ${x.vid} would be on two bridges.`;
        seen[x.vid] = where;
      }
      if (s.def && !rs.some(x => x.r.id === s.def)) return 'Put the default role on this network.';
      return bare(s) && !rs.length ? `${s.device} sends a network on its own device already: put at least one role on this network, whose bridge it then uses.` : null;
    } },
  ], async (s, create, update) => {
    const scope = 'node:' + s.node, name = wifiSlug(s.ssid);
    const sec = await create('credentials', { name: 'radius-' + name, type: 'psk', value: secret() });
    const client = await create('radius-clients', { name: 'wifi-' + name, enabled: true, addresses: ['127.0.0.1'], secret: sec, vendor: 'hostapd', coa: true });
    const resolver = (resRes.data || []).find(r => r.enabled !== false && (r.scope === scope || r.scope === 'global'));
    const vlans = [], newIfs = [], made = {};
    let ownBridge = null;
    for (const x of rows(s)) {
      let br = x.br;
      if (br === 'new') {
        if (!made[x.vid]) {
          const dev = 'br-v' + x.vid;
          const bid = bridges.find(b => b.device === dev && b.scope === scope)?.id || await create('bridges', { name: 'v' + x.vid, scope, enabled: true, device: dev });
          const [ip, bits] = x.cidr.split('/');
          const o = ip.split('.').map(Number);
          const ifID = await create('interfaces', { name: 'v' + x.vid, scope, enabled: true, device: dev, zone: x.r.zone, addresses: [x.cidr] });
          await create('dhcp-scopes', { name: `v${x.vid}-dhcp`, scope, enabled: true, interface: ifID, subnet: +bits <= 24 ? `${o[0]}.${o[1]}.${o[2]}.0/${bits}` : x.cidr,
            ...(+bits <= 24 ? { pools: [`${o[0]}.${o[1]}.${o[2]}.100-${o[0]}.${o[1]}.${o[2]}.199`] } : {}), router: ip, ...(resolver ? { dns_servers: [ip] } : {}) });
          newIfs.push(ifID);
          made[x.vid] = bid;
        }
        br = made[x.vid];
      }
      if (!vlans.some(v => v.vid === x.vid)) vlans.push({ vid: x.vid, bridge: br });
      // Network access hands this access point exactly this VLAN.
      await update('nac-roles', x.r, { vlans: [...(x.r.vlans || []).filter(c => c.client !== client), { client, vid: x.vid }] });
      // Sessions without a VLAN arrive where unknown devices go.
      if (x.r.builtin === 'registration' || (!ownBridge && x.r.id === s.def)) ownBridge = br;
    }
    if (bare(s) && !ownBridge) ownBridge = vlans[0]?.bridge;
    if (resolver && newIfs.length) await update('dns-resolvers', resolver, { interfaces: [...(resolver.interfaces || []), ...newIfs] });
    const radio = radioOf(s)?.id || await create('wifi-radios', { name: 'radio-' + s.device, scope, enabled: true, device: s.device, band: '2.4ghz',
      channel: 6, country: (s.country || '').toUpperCase() });
    await create('wifi-networks', { name, scope, enabled: true, radio, ssid: s.ssid, security: s.security, isolate: s.isolate !== 'no',
      radius_client: client, vlans, ...(ownBridge ? { bridge: ownBridge } : {}) });
    if (!settings.ttls && s.ttls === 'yes') await update('nac-settings', settings, { ttls: true });
    await create('nac-scopes', { name: 'wifi-' + name, applies: 'switch', mode: s.mode, client, ...(s.def ? { default_role: s.def } : {}),
      note: `The Wi-Fi network ${s.ssid}, made by the Enterprise Wi-Fi wizard` });
  });
}

// ---- shared checks and pieces ----
const isName = v => /^[A-Za-z0-9._-]+$/.test(v || '');
const NAME_HINT = 'A name: letters, digits, dot, dash, underscore.';
const isCIDR = v => /^(\d{1,3}\.){3}\d{1,3}\/(\d|[12]\d|3[0-2])$/.test(v) || /^[0-9a-f:]+\/\d{1,3}$/i.test(v);
const isHost = v => /^(?=.{1,253}$)([a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?\.)+[a-z]{2,}$/i.test(v || '');
const list = v => (v || '').split(/[\s,]+/).filter(Boolean);
const zoneOpts = async () => {
  const z = await api('GET', '/zones');
  const zs = (z.data || []).map(x => [x.id, x.name]);
  return { zs, wan: (z.data || []).find(x => /wan|internet|outside|uplink/i.test(x.name))?.id || zs[0]?.[0] };
};
const nodeOpts = async () => ((await api('GET', '/cluster-nodes')).data || []).map(n => [n.id, n.name]);
// backends reads "10.0.0.10:8080, 10.0.0.11:8080" into the pool's backends.
const backends = v => list(v).map(a => ({ address: a, weight: 1 }));
const backendsOK = v => list(v).length && list(v).every(a => /^(\[[0-9a-f:]+\]|(\d{1,3}\.){3}\d{1,3}|[a-z0-9.-]+):\d{1,5}$/i.test(a));
// A strong key made in this browser, for a pre-shared key.
const secret = () => [...crypto.getRandomValues(new Uint8Array(24))].map(b => b.toString(16).padStart(2, '0')).join('');

async function publishService() {
  const [{ zs, wan }, svcRes] = await Promise.all([zoneOpts(), api('GET', '/lb-services')]);
  wizard('Publish a web service', [
    { title: 'What', render: s => el('div', {}, field(s, 'name', 'Name', { placeholder: 'shop' }),
      field(s, 'host', 'Host name', { placeholder: 'shop.example.com' }, 'The name clients use; it must point at this firewall.'),
      field(s, 'servers', 'Servers behind it', { placeholder: '10.0.0.10:8080, 10.0.0.11:8080' }, 'Address and port of each; several are balanced.')),
      check: s => !isName(s.name) ? NAME_HINT : !isHost(s.host) ? 'A host name such as shop.example.com.' : !backendsOK(s.servers) ? 'Each server as address:port.' : null },
    { title: 'Where', render: s => el('div', {}, field(s, 'zone', 'Clients come from the zone', { options: zs, value: wan })),
      check: s => !s.zone ? 'Pick the zone the clients come from.' : null },
    { title: 'Certificate', render: s => el('div', {},
      field(s, 'cert', 'Certificate', { options: [['acme', "Let's Encrypt (the name must reach this firewall on port 443)"], ['internal_ca', 'From the local authority (clients must trust it)']] }),
      field(s, 'email', 'E-mail for Let\'s Encrypt', { placeholder: 'admin@example.com' }, 'Where expiry warnings go; only for Let\'s Encrypt.')),
      check: s => s.cert === 'acme' && !/^[^@\s]+@[^@\s]+\.[^@\s]+$/.test(s.email || '') ? 'An e-mail address for Let\'s Encrypt.' : null },
  ], async (s, create) => {
    const cert = await create('certificates', { name: s.name + '-cert', source: s.cert, domains: [s.host],
      // TLS-ALPN-01 answers on the HTTPS service made here; no port 80 needed.
      ...(s.cert === 'acme' ? { challenge: 'tls-alpn-01', email: s.email } : {}) });
    const pool = await create('lb-backend-pools', { name: s.name + '-servers', algorithm: 'weighted_round_robin', backends: backends(s.servers),
      health_check: { type: 'http', path: '/' } });
    const svc = proxyOn(svcRes.data, 443, 'https')?.id
      || await create('lb-services', { name: s.name + '-https', enabled: true, zone: s.zone, port: 443, protocol: 'https', mode: 'proxy' });
    await create('lb-routers', { name: s.name, enabled: true, service: svc, hosts: [s.host], tls: 'terminate', certificate: cert, pool });
    await create('filter-rules', { name: s.name + '-clients', enabled: true, sequence: 100, action: 'accept',
      from_zones: zl(s.zone), to_zones: [THIS_FIREWALL], protocol: 'tcp', services: lits(['443']) });
  });
}

// ---- Publish from a home line (ADR 0035, DD7) ----

// The DNS providers the wizard offers, and which of them answer DNS-01.
const HOME_PROVIDERS = [['dyndns2', 'A dyndns2 provider (No-IP, Dynu, Strato, OVH, FreeDNS …)'], ['duckdns', 'DuckDNS'],
  ['cloudflare', 'Cloudflare'], ['desec', 'deSEC'], ['rfc2136', 'Own DNS server (RFC 2136, TSIG)']];
const DNS01 = new Set(['cloudflare', 'desec', 'rfc2136', 'duckdns']);
const isCGNAT = a => { const m = /^100\.(\d+)\./.exec(a || ''); return !!m && +m[1] >= 64 && +m[1] <= 127; };

// homeChecks are what the wizard checks before it offers to apply: the
// line's address is dynamic, the certificate can be had, and the line is
// not behind carrier-grade NAT. Each is ok, a warning or blocking.
function homeChecks(s, ctx) {
  const out = [];
  const line = ctx.dyn(s.zone);
  if (!line) out.push({ level: 'block', text: 'No interface of this zone gets its address by DHCP or PPPoE: for a fixed address use Publish a web service.' });
  else out.push({ level: 'ok', text: `${line.device} gets its address by ${line.dhcp ? 'DHCP' : 'PPPoE'}: the name follows it.` });
  const addrs = (ctx.ifs.find(i => line && i.name === line.device)?.addrs || []).map(a => a.split('/')[0]);
  const v4 = addrs.find(a => /^\d+\.\d+\.\d+\.\d+$/.test(a));
  if (v4 && isCGNAT(v4)) out.push({ level: 'warn', text: `${line.device} has ${v4}, an address of carrier-grade NAT (100.64.0.0/10): the line cannot be reached from outside, whatever the name says. Ask the provider for a public IPv4 address, or publish over IPv6.` });
  else if (line && !v4) out.push({ level: 'warn', text: `${line.device} has no IPv4 address now; the name is published once it has one.` });
  else if (v4) out.push({ level: 'ok', text: `${line.device} has ${v4} now.` });
  if (s.challenge === 'dns-01') {
    out.push(DNS01.has(ctx.provider(s)) ? { level: 'ok', text: 'The certificate is proven by DNS-01 through the DNS provider: port 80 stays closed.' }
      : { level: 'block', text: 'This provider cannot set the TXT record of DNS-01; take HTTP-01.' });
  } else {
    const taken = ctx.nat.find(n => n.enabled && n.type === 'dnat' && n.zone === s.zone && ['80', '443'].includes(String(n.port)));
    if (taken) out.push({ level: 'block', text: `The port forward ${taken.name} takes port ${taken.port} on this zone: the proxy cannot answer the HTTP-01 challenge there.` });
    else out.push({ level: 'warn', text: 'HTTP-01: Let\'s Encrypt must reach port 80 of the line. Some providers block it on home lines; then take DNS-01.' });
  }
  return out;
}

async function publishHome() {
  const [{ zs, wan }, ifsRes, pppoeRes, ddnsRes, credsRes, aliasRes, svcRes, natRes, presetRes, snap] = await Promise.all([zoneOpts(),
    api('GET', '/interfaces'), api('GET', '/pppoe'), api('GET', '/dynamic-dns'), api('GET', '/credentials'), api('GET', '/aliases'),
    api('GET', '/lb-services'), api('GET', '/nat-rules'), api('GET', '/dynamic-dns/presets'),
    fetch('/api/snapshot', { credentials: 'same-origin' }).then(r => (r.ok ? r.json() : {})).catch(() => ({}))]);
  const entries = ddnsRes.data || [];
  const ctx = {
    dyn: z => dynamicWAN(ifsRes.data, pppoeRes.data, z), ifs: snap.ifaces || [], nat: natRes.data || [],
    provider: st => st.ddns && st.ddns !== 'new' ? entries.find(e => e.id === st.ddns)?.provider : st.provider,
  };
  const presets = (presetRes.data || []).map(p => [p.server, p.label]);
  const creds = (credsRes.data || []).map(c => [c.id, `${c.name} (${c.type})`]);
  const lists = (aliasRes.data || []).filter(a => ['fqdn', 'host', 'network', 'geoip', 'url_table', 'intel', 'identity'].includes(a.type)).map(a => [a.id, `${a.name} (${a.type})`]);
  const hostOf = st => st.ddns && st.ddns !== 'new' ? st.host || entries.find(e => e.id === st.ddns)?.hostnames?.[0] : st.host;
  // The line's zone: the first one with an interface that gets its address
  // by DHCP or PPPoE, else the zone that looks like the uplink.
  const lineZone = zs.find(([id]) => ctx.dyn(id))?.[0] || wan;
  wizard('Publish from a home line', [
    { title: 'Service', render: st => el('div', {}, field(st, 'name', 'Name', { placeholder: 'netbox' }),
      field(st, 'servers', 'Server inside', { placeholder: '192.168.1.10:8000' }, 'Address and port of the service; several are balanced.')),
      check: st => !isName(st.name) ? NAME_HINT : !backendsOK(st.servers) ? 'The server as address:port, such as 192.168.1.10:8000.' : null },
    { title: 'Public name', render: st => el('div', {},
      field(st, 'zone', 'The line (its zone)', { options: zs, value: lineZone }),
      field(st, 'ddns', 'Name from', { options: [...entries.map(e => [e.id, `${e.name}: ${(e.hostnames || []).join(', ')} (${e.provider})`]), ['new', 'A new dynamic DNS entry']], value: entries[0]?.id || 'new' }),
      field(st, 'host', 'Public name', { placeholder: 'netbox.example.org' }, 'The name clients use; empty takes the entry\'s first.'),
      el('fieldset', { class: 'wizard-group' }, el('legend', { text: 'A new entry' }),
        field(st, 'provider', 'DNS provider', { options: HOME_PROVIDERS }),
        field(st, 'server', 'dyndns2: the provider', { options: [['', '—'], ...presets] }, 'Or type the update URL below.'),
        field(st, 'serverURL', 'Update URL or DNS server', { placeholder: 'https://… or ns1.example.org' }, 'dyndns2: another update URL; RFC 2136: the DNS server.'),
        field(st, 'dnsZone', 'Zone', { placeholder: 'example.org' }, 'Cloudflare, deSEC and RFC 2136: the zone the name is in.'),
        field(st, 'cred', 'Credential', { options: [['new', 'A new one, entered here'], ...creds] }),
        field(st, 'user', 'User name', { placeholder: 'account or TSIG key name' }, 'dyndns2: the account; RFC 2136: the key\'s name; others: empty.'),
        field(st, 'secret', 'Password or token', { type: 'password' }, 'Kept in the node\'s secret store; never shown again.'))),
      check: st => {
        if (!st.zone) return 'Pick the zone of the line.';
        if (st.ddns === 'new' || !st.ddns) {
          if (!isHost(st.host)) return 'The public name, such as netbox.example.org.';
          if (st.provider === 'dyndns2' && !st.server && !/^https:\/\//.test(st.serverURL || '')) return 'Pick the dyndns2 provider or type its https:// update URL.';
          if (st.provider === 'rfc2136' && !st.serverURL) return 'The DNS server for RFC 2136.';
          if (['cloudflare', 'desec', 'rfc2136'].includes(st.provider) && !isHost(st.dnsZone)) return 'The zone the name is in.';
          if (['cloudflare', 'desec', 'rfc2136'].includes(st.provider) && !(st.host === st.dnsZone || st.host.endsWith('.' + st.dnsZone))) return 'The name must be in the zone.';
          if (st.provider === 'duckdns' && !st.host.endsWith('.duckdns.org')) return 'A DuckDNS name ends in .duckdns.org.';
          if ((st.cred || 'new') === 'new' && !st.secret) return 'The password or token of the provider.';
          if ((st.cred || 'new') === 'new' && ['dyndns2', 'rfc2136'].includes(st.provider) && !st.user) return 'The user name (the account, or the TSIG key\'s name).';
        } else if (st.host && !isHost(st.host)) return 'The public name, such as netbox.example.org.';
        return null;
      } },
    { title: 'Certificate', render: st => el('div', {},
      field(st, 'challenge', 'How Let\'s Encrypt checks the name', { options: [['http-01', 'HTTP-01 (port 80 of the line)'],
        ...(DNS01.has(ctx.provider(st)) ? [['dns-01', 'DNS-01 through the DNS provider (port 80 stays closed)']] : [])] }),
      field(st, 'email', 'E-mail for Let\'s Encrypt', { placeholder: 'admin@example.org' }, 'Where expiry warnings go.')),
      check: st => !/^[^@\s]+@[^@\s]+\.[^@\s]+$/.test(st.email || '') ? 'An e-mail address for Let\'s Encrypt.' : null },
    { title: 'Who may', render: st => el('div', {},
      field(st, 'who', 'Who may reach it', { options: [['all', 'Everyone'], ['countries', 'Only from some countries'], ['list', 'Only from a list (an fqdn alias or another)']] }),
      field(st, 'countries', 'Countries', { placeholder: 'DE, AT, CH' }, 'Two-letter codes.'),
      field(st, 'list', 'List', { options: [['', '—'], ...lists] })),
      check: st => st.who === 'countries' && !list(st.countries).every(c => /^[A-Za-z]{2}$/.test(c)) ? 'Countries as two-letter codes such as DE.'
        : st.who === 'countries' && !list(st.countries).length ? 'At least one country.' : st.who === 'list' && !st.list ? 'Pick the list.' : null },
    { title: 'Checks', render: st => el('ul', { class: 'wizard-checks' }, homeChecks(st, ctx).map(c => el('li', { class: 'check-' + c.level },
      Sheet.icon(c.level === 'ok' ? 'check' : c.level === 'warn' ? 'triangle-alert' : 'circle-x'), el('span', { text: c.text })))),
      check: st => homeChecks(st, ctx).find(c => c.level === 'block')?.text || null },
  ], async (st, create) => {
    const line = ctx.dyn(st.zone);
    const host = hostOf(st);
    let ddns = st.ddns && st.ddns !== 'new' ? st.ddns : null;
    if (!ddns) {
      let cred = st.cred && st.cred !== 'new' ? st.cred : null;
      if (!cred) {
        const type = ['dyndns2', 'rfc2136'].includes(st.provider) ? 'basic' : 'password';
        cred = await create('credentials', { name: st.name + '-dns', type, ...(type === 'basic' ? { username: st.user } : {}), value: st.secret });
      }
      ddns = await create('dynamic-dns', { name: st.name + '-name', enabled: true, provider: st.provider, hostnames: [host], credential: cred,
        address_from: 'interface', interface: line.id, family: 'ipv4',
        ...(st.provider === 'dyndns2' ? { server: st.server || st.serverURL } : st.provider === 'rfc2136' ? { server: st.serverURL } : {}),
        ...(['cloudflare', 'desec', 'rfc2136'].includes(st.provider) ? { zone: st.dnsZone } : {}) });
    }
    const reuse = (port, proto) => proxyOn(svcRes.data, port, proto);
    const https = reuse(443, 'https')?.id || await create('lb-services', { name: st.name + '-https', enabled: true, zone: st.zone, port: 443, protocol: 'https', mode: 'proxy' });
    if (st.challenge === 'http-01' && !reuse(80, 'http')) {
      await create('lb-services', { name: st.name + '-http', enabled: true, zone: st.zone, port: 80, protocol: 'http', mode: 'proxy' });
    }
    const cert = await create('certificates', { name: st.name + '-cert', source: 'acme', domains: [host], challenge: st.challenge, email: st.email,
      ...(st.challenge === 'dns-01' ? { dns_from: ddns } : {}) });
    const pool = await create('lb-backend-pools', { name: st.name + '-servers', algorithm: 'weighted_round_robin', backends: backends(st.servers),
      health_check: { type: 'http', path: '/' } });
    await create('lb-routers', { name: st.name, enabled: true, service: https, hosts: [host], tls: 'terminate', certificate: cert, pool });
    let from = [];
    if (st.who === 'countries') {
      from = [await create('aliases', { name: st.name + '-countries', type: 'geoip', entries: list(st.countries).map(c => c.toUpperCase()) })];
    } else if (st.who === 'list') from = [st.list];
    await create('filter-rules', { name: st.name + '-clients', enabled: true, sequence: 100, action: 'accept',
      from_zones: zl(st.zone), to_zones: [THIS_FIREWALL], protocol: 'tcp', services: lits(['443']), ...(from.length ? { from_addresses: from } : {}) });
    // Let's Encrypt checks HTTP-01 from places of its own choosing: port
    // 80 is open to everyone, whoever may reach the service.
    if (st.challenge === 'http-01') {
      await create('filter-rules', { name: st.name + '-acme', enabled: true, sequence: 101, action: 'accept',
        from_zones: zl(st.zone), to_zones: [THIS_FIREWALL], protocol: 'tcp', services: lits(['80']) });
    }
  });
}

async function loadBalance() {
  const { zs, wan } = await zoneOpts();
  wizard('Load balancing', [
    { title: 'What', render: s => el('div', {}, field(s, 'name', 'Name', { placeholder: 'dns-cluster' }),
      field(s, 'proto', 'Protocol', { options: [['tcp', 'TCP'], ['udp', 'UDP'], ['http', 'HTTP (by the proxy)']] }),
      field(s, 'port', 'Port', { placeholder: '53', inputmode: 'numeric' }),
      field(s, 'servers', 'Servers', { placeholder: '10.0.0.21:53, 10.0.0.22:53' })),
      check: s => !isName(s.name) ? NAME_HINT : !isPort(s.port) ? 'The port is 1 to 65535.' : !backendsOK(s.servers) ? 'Each server as address:port.' : null },
    { title: 'Where', render: s => el('div', {}, field(s, 'zone', 'Clients come from the zone', { options: zs, value: wan })) },
  ], async (s, create) => {
    const pool = await create('lb-backend-pools', { name: s.name + '-servers', algorithm: 'weighted_round_robin', backends: backends(s.servers),
      health_check: { type: s.proto === 'http' ? 'http' : s.proto === 'udp' ? 'none' : 'tcp', ...(s.proto === 'http' ? { path: '/' } : {}) } });
    await create('lb-services', { name: s.name, enabled: true, zone: s.zone, port: +s.port, protocol: s.proto,
      mode: s.proto === 'http' ? 'proxy' : 'kernel', default_pool: pool });
    await create('filter-rules', { name: s.name + '-clients', enabled: true, sequence: 100, action: 'accept',
      from_zones: zl(s.zone), to_zones: [THIS_FIREWALL], protocol: s.proto === 'udp' ? 'udp' : 'tcp', services: lits([String(s.port)]) });
  });
}

async function egress() {
  const { zs, wan } = await zoneOpts();
  wizard('Internet access for a zone', [
    { title: 'Who', render: s => el('div', {}, field(s, 'from', 'The zone that goes out', { options: zs }),
      field(s, 'to', 'Through the zone of the uplink', { options: zs, value: wan })),
      check: s => !s.from || !s.to ? 'Pick both zones.' : s.from === s.to ? 'The zones differ.' : null },
    { title: 'What', render: s => el('div', {}, field(s, 'what', 'May reach', { options: [['all', 'Everything'], ['web', 'The web and DNS only (80, 443, 53)']] }),
      field(s, 'nat', 'Translate the addresses', { options: [['yes', 'Yes, behind the uplink\'s address (source NAT)'], ['no', 'No, the addresses are public']] })) },
  ], async (s, create) => {
    const name = `${zs.find(z => z[0] === s.from)?.[1] || 'zone'}-out`;
    if (s.nat !== 'no') await create('nat-rules', { name: name + '-nat', enabled: true, type: 'masquerade', zone: s.to, protocol: 'any' });
    if (s.what === 'web') {
      await create('filter-rules', { name: name + '-web', enabled: true, sequence: 200, action: 'accept', 
        from_zones: zl(s.from), to_zones: zl(s.to), protocol: 'tcp', services: lits(['80', '443']) });
      await create('filter-rules', { name: name + '-dns', enabled: true, sequence: 201, action: 'accept', 
        from_zones: zl(s.from), to_zones: zl(s.to), protocol: 'udp', services: lits(['53']) });
    } else {
      await create('filter-rules', { name, enabled: true, sequence: 200, action: 'accept', 
        from_zones: zl(s.from), to_zones: zl(s.to), protocol: 'any' });
    }
  });
}

async function siteToSite() {
  const [{ zs }, ns] = await Promise.all([zoneOpts(), nodeOpts()]);
  wizard('Site-to-site VPN', [
    { title: 'The other site', render: s => el('div', {}, field(s, 'name', 'Name', { placeholder: 'branch-berlin' }),
      field(s, 'peer', 'Its address', { placeholder: '198.51.100.7 or vpn.branch.example' }),
      field(s, 'remote', 'Its networks', { placeholder: '10.50.0.0/16' }, 'Routed through the tunnel.')),
      check: s => !isName(s.name) ? NAME_HINT : !(isIP(s.peer || '') || isHost(s.peer)) ? 'An address or a host name.'
        : !list(s.remote).length || !list(s.remote).every(isCIDR) ? 'Networks such as 10.50.0.0/16.' : null },
    { title: 'This site', render: s => el('div', {}, field(s, 'node', 'On the node', { options: ns }),
      field(s, 'local', 'Networks here', { placeholder: '10.10.0.0/16' }, 'Empty offers everything.'),
      field(s, 'zones', 'It may reach these zones here', { options: zs, multiple: true })),
      check: s => !s.node ? 'Add the node to the cluster first (Cluster & HA).' : list(s.local).some(x => !isCIDR(x)) ? 'Networks such as 10.10.0.0/16.' : null },
    { title: 'Key', render: s => { s.psk ||= secret(); return el('div', {},
      el('p', { text: 'The pre-shared key, made in this browser. Give it to the other site now: it is not shown again.' }),
      el('pre', { class: 'cfg-secret', text: s.psk })); } },
  ], async (s, create) => {
    const n = Math.floor(Math.random() * 900) + 100;
    const zone = await create('zones', { name: s.name, default_action: 'drop' });
    await create('ipsec-tunnels', { name: s.name, scope: 'node:' + s.node, enabled: true, device: 'ipsec' + n, interface_id: n, remote_address: s.peer, psk: s.psk,
      remote_networks: list(s.remote), ...(list(s.local).length ? { local_networks: list(s.local) } : {}), start_action: 'start' });
    await create('interfaces', { name: s.name, scope: 'node:' + s.node, enabled: true, device: 'ipsec' + n, zone });
    for (const z of s.zones || []) {
      const zn = zs.find(x => x[0] === z)?.[1] || 'zone';
      await create('filter-rules', { name: `${s.name}-to-${zn}`, enabled: true, sequence: 300, action: 'accept', from_zones: zl(zone), to_zones: zl(z), protocol: 'any' });
      await create('filter-rules', { name: `${zn}-to-${s.name}`, enabled: true, sequence: 301, action: 'accept', from_zones: zl(z), to_zones: zl(zone), protocol: 'any' });
    }
  });
}

async function remoteAccess() {
  const [{ zs, wan }, ns] = await Promise.all([zoneOpts(), nodeOpts()]);
  wizard('Remote access VPN', [
    { title: 'Tunnel', render: s => el('div', {}, field(s, 'name', 'Name', { placeholder: 'road' }), field(s, 'node', 'On the node', { options: ns }),
      field(s, 'endpoint', 'Where devices connect', { placeholder: 'vpn.example.com:51820' }, 'Written into every device\'s configuration.'),
      field(s, 'net', 'Addresses for the devices', { value: '10.99.0.1/24' }, 'The tunnel\'s own address and its network.')),
      check: s => !isName(s.name) ? NAME_HINT : !s.node ? 'Add the node to the cluster first (Cluster & HA).'
        : !/^[^\s:]+:\d{1,5}$/.test(s.endpoint || '') ? 'Host and port, such as vpn.example.com:51820.' : !isCIDR(s.net) ? 'An address with its prefix.' : null },
    { title: 'Who may', render: s => el('div', {}, field(s, 'zones', 'Devices may reach these zones', { options: zs, multiple: true }),
      field(s, 'out', 'And the internet through the tunnel', { options: [['no', 'No, only these zones (split tunnel)'], ['yes', 'Yes (full tunnel)']] })) },
  ], async (s, create) => {
    // The tunnel's key is made on the node, once; the private key stays there.
    if (!s.key) {
      const k = await api('POST', '/wg/tunnel-key');
      if (!k.ok) throw new Error(problem(k, 'The tunnel key could not be made'));
      s.key = k.data;
    }
    const zone = await create('zones', { name: s.name, default_action: 'drop' });
    const port = s.endpoint.split(':').pop();
    await create('wg-tunnels', { name: s.name, scope: 'node:' + s.node, enabled: true, device: 'wg-' + s.name.slice(0, 12), mode: 'road_warrior', listen_port: +port,
      addresses: [s.net], public_key: s.key.public_key, key_ref: s.key.key_ref, zone, endpoint: s.endpoint });
    for (const z of s.zones || []) {
      await create('filter-rules', { name: `${s.name}-to-${zs.find(x => x[0] === z)?.[1] || 'zone'}`, enabled: true, sequence: 300,
        action: 'accept', from_zones: zl(zone), to_zones: zl(z), protocol: 'any' });
    }
    if (s.out === 'yes' && wan) {
      await create('filter-rules', { name: s.name + '-internet', enabled: true, sequence: 310, action: 'accept', from_zones: zl(zone), to_zones: zl(wan), protocol: 'any' });
      await create('nat-rules', { name: s.name + '-nat', enabled: true, type: 'masquerade', zone: wan, protocol: 'any', source_nets: [s.net] });
    }
  });
}

async function threatProtection() {
  const [{ zs }, cat, have] = await Promise.all([zoneOpts(), api('GET', '/intel/catalog'), api('GET', '/intel-sources')]);
  const known = new Set((have.data || []).map(x => x.url));
  const offer = (cat.data?.sources || []).filter(e => e.category && !e.token && !known.has(e.url));
  wizard('Threat protection', [
    { title: 'Inspect', render: s => el('div', {}, field(s, 'zones', 'Inspect traffic from or to these zones', { options: zs, multiple: true }),
      field(s, 'mode', 'What the IPS does', { options: [['ips', 'Drops what its rules drop (inline)'], ['ids', 'Only reports (a copy)']] })),
      check: s => !(s.zones || []).length ? 'Pick at least one zone.' : null },
    { title: 'Threat lists', render: s => el('div', {},
      field(s, 'lists', 'Sources to add', { options: offer.map(e => [e.url, `${e.name} (${e.category})`]), multiple: true }, 'Free lists; refreshed at their own pace.'),
      field(s, 'cats', 'Drop names of these categories', { options: [['c2', 'command and control'], ['malware', 'malware'], ['phishing', 'phishing'], ['botnet', 'botnets']], multiple: true })) },
    { title: 'Early drop', render: s => el('div', {}, field(s, 'uplinks', 'Uplink devices', { placeholder: 'eth0' }, 'Listed sources are dropped there before the firewall; empty skips it.'),
      field(s, 'syn', 'New connections a source may open per second', { placeholder: '200', inputmode: 'numeric' }, 'More is dropped; empty sets no limit.')),
      check: s => s.syn && !(+s.syn > 0) ? 'A number of connections per second.' : null },
  ], async (s, create) => {
    for (const url of s.lists || []) {
      const e = offer.find(x => x.url === url);
      await create('intel-sources', { name: e.name, enabled: true, importer: e.importer, url: e.url, license: e.license,
        ...(e.refresh ? { refresh: e.refresh } : {}), category: e.category, ...(e.confidence ? { confidence: e.confidence } : {}) });
    }
    await create('ips-policies', { name: 'threat-protection', enabled: true, mode: s.mode, zones: s.zones,
      ...((s.cats || []).length ? { threat_categories: s.cats } : {}) });
    if (list(s.uplinks).length) {
      const alias = await create('aliases', { name: 'threat-sources', type: 'intel', entries: ['category:c2', 'category:botnet', 'category:attacker'] });
      await create('xdp-filters', { name: 'early-drop', enabled: true, interfaces: list(s.uplinks), aliases: [alias], ...(s.syn ? { syn_rate: +s.syn } : {}) });
    }
  });
}


// networkAccess sets up network access (docs/design/nac, the wizard of the
// drafts): the switches and access points as RADIUS clients with one shared
// secret (a credential), the methods, the registration and quarantine
// zones as roles, the first policies, and a scope per switch in Monitor, so
// nothing is refused until someone moves it to Enforce.
async function networkAccess() {
  const [{ zs }, devs, certs, cas, roles, settings] = await Promise.all([zoneOpts(), api('GET', '/network-devices'), api('GET', '/certificates'),
    api('GET', '/certificate-authorities'), api('GET', '/nac-roles'), api('GET', '/nac-settings')]);
  const devices = devs.data || [];
  const vendorOf = d => ({ cisco: 'cisco', 'aruba-cx': 'aruba-cx' }[d.adapter] || 'generic');
  const have = r => (roles.data || []).find(x => x.builtin === r);
  const vendors = [['generic', 'Other (RFC attributes)'], ['exos', 'Extreme EXOS'], ['voss', 'Extreme VOSS'], ['routeros', 'MikroTik RouterOS'],
    ['cisco', 'Cisco IOS-XE'], ['aruba-cx', 'Aruba AOS-CX'], ['unifi', 'UniFi access points'], ['hostapd', 'hostapd']];
  wizard('Set up network access', [
    { title: 'Switches', render: s => el('div', {},
      devices.length ? field(s, 'devs', 'Switches and access points', { options: devices.map(d => [d.id, `${d.name} (${d.address})`]), multiple: true, icon: 'network' },
        'Network devices Testudo knows; their management address is where requests come from.') : null,
      field(s, 'more', 'Other addresses', { placeholder: '10.0.0.2, 10.0.1.0/24' }, 'Switches or controllers not in Network devices, by address or network.'),
      field(s, 'vendor', 'Their kind', { options: vendors }, 'For the others; a network device brings its own.'),
      field(s, 'secret', 'Shared secret', { type: 'password' }, 'At least 16 characters; kept as a credential, never shown again. Set the same on the switches.')),
      check: s => !(s.devs || []).length && !list(s.more).length ? 'Pick a switch or give an address.'
        : list(s.more).some(a => !isIP(a) && !isCIDR(a)) ? 'Addresses or networks such as 10.0.0.2 or 10.0.1.0/24.'
          : (s.secret || '').length < 16 ? 'A shared secret of at least 16 characters.' : null },
    { title: 'Methods', render: s => el('div', {},
      field(s, 'eaptls', 'EAP-TLS (certificates)', { options: [['yes', 'On · recommended'], ['no', 'Off']] }),
      field(s, 'cert', 'Server certificate', { options: [['', '–'], ...(certs.data || []).map(c => [c.id, c.name])] }, 'What devices check FreeRADIUS against; needed for EAP-TLS.'),
      field(s, 'ca', 'Trust client certificates of', { options: [['', '–'], ...(cas.data || []).map(c => [c.id, c.name])] }, 'Testudo\'s authority or your enterprise CA (Certificates & credentials › Authorities).'),
      field(s, 'mab', 'MAC authentication (MAB)', { options: [['yes', 'On · printers, phones, IoT'], ['no', 'Off']] }),
      el('p', { class: 'subtle', text: 'PEAP stays off: MSCHAPv2 can be cracked offline if a client trusts the wrong server. Turn it on in Settings only for devices without certificates.' })),
      check: s => s.eaptls === 'yes' && (!s.cert || !s.ca) ? 'EAP-TLS needs a server certificate and an authority to trust; or turn it off for now.'
        : s.eaptls !== 'yes' && s.mab !== 'yes' ? 'Turn on at least one method.' : null },
    { title: 'Zones', render: s => el('div', {},
      have('registration') ? el('p', { class: 'subtle', text: 'Registration and Quarantine roles exist already and are kept.' }) : null,
      have('registration') ? null : field(s, 'reg', 'Unknown devices go to', { options: zs }, 'The registration zone: the captive portal only.'),
      have('quarantine') ? null : field(s, 'quar', 'Quarantined devices go to', { options: zs }, 'The quarantine zone: a remediation page only.'),
      field(s, 'staff', 'Devices with a valid certificate go to', { options: [['', '– (no role yet)'], ...zs] }, 'Becomes the Corporate role and its policy.')),
      check: s => !have('registration') && s.reg === s.quar ? 'Registration and quarantine need zones of their own.' : null },
    { title: 'Start', render: s => el('div', {},
      el('p', { text: 'Every switch starts in Monitor: devices are allowed and Testudo records what Enforce would have done. Move a scope to Enforce in Settings when the would-have list looks right.' }),
      field(s, 'fail', 'If Testudo cannot decide', { options: [['defaults', 'FreeRADIUS answers from its fallback table'], ['reject', 'Reject'], ['no_answer', 'No answer: switches use their critical VLAN']] }),
      el('p', { class: 'subtle', text: 'To test: point a switch port\'s 802.1X or MAB at this firewall with the shared secret and connect a device; it appears under Sessions.' })) },
  ], async (s, create) => {
    const cred = await create('credentials', { name: 'radius-shared-secret', type: 'psk', value: s.secret });
    const clients = [];
    for (const id of s.devs || []) {
      const d = devices.find(x => x.id === id);
      clients.push(await create('radius-clients', { name: d.name, enabled: true, device: d.id, addresses: [d.address], secret: cred, vendor: vendorOf(d), coa: true }));
    }
    if (list(s.more).length) {
      clients.push(await create('radius-clients', { name: 'switches', enabled: true, addresses: list(s.more), secret: cred, vendor: s.vendor || 'generic', coa: true }));
    }
    if (!have('registration')) await create('nac-roles', { name: 'Registration', zone: s.reg, builtin: 'registration' });
    if (!have('quarantine')) await create('nac-roles', { name: 'Quarantine', zone: s.quar, builtin: 'quarantine' });
    let corp = null;
    if (s.staff) corp = await create('nac-roles', { name: 'Corporate', zone: s.staff, session_timeout: '8h', identity: true });
    if (!(settings.data || []).length) {
      await create('nac-settings', { name: 'network-access', enabled: true, eap_tls: s.eaptls === 'yes', mab: s.mab === 'yes', fail_mode: s.fail,
        ...(s.eaptls === 'yes' ? { server_certificate: s.cert, trusted_cas: [s.ca] } : {}) });
    }
    await create('nac-policies', { name: 'quarantined-endpoints', description: 'Endpoints Testudo has quarantined get the Quarantine role, whatever else matches.',
      enabled: true, sequence: 1, when: { endpoint_state: 'quarantined' }, result: 'quarantine' });
    if (corp && s.eaptls === 'yes') {
      await create('nac-policies', { name: 'company-certificates', description: 'Devices with a certificate from your authority get the Corporate role.',
        enabled: true, sequence: 100, when: { methods: ['eap-tls'], issuers: [s.ca] }, result: 'role', role: corp });
    }
    if (corp) {
      // A device registered at the captive portal gets its role on the next authentication.
      await create('nac-policies', { name: 'registered-endpoints', description: 'Devices registered at the captive portal get the Corporate role.',
        enabled: true, sequence: 800, when: { endpoint_state: 'registered' }, result: 'role', role: corp });
    }
    await create('nac-policies', { name: 'everything-else', description: 'Unknown endpoints go to registration in Enforce, are only logged in Monitor.',
      enabled: true, sequence: 900, when: {}, result: 'registration' });
    for (const c of clients) {
      await create('nac-scopes', { name: 'monitor-' + c.slice(0, 8), applies: 'switch', mode: 'monitor', client: c, note: 'started by the wizard' });
    }
  });
}

// v4net is an IPv4 address with its prefix as [network, bits]; null for
// anything else.
function v4net(cidr) {
  const m = /^(\d{1,3})\.(\d{1,3})\.(\d{1,3})\.(\d{1,3})\/(\d{1,2})$/.exec(cidr || '');
  if (!m) return null;
  const bits = +m[5], ip = ((+m[1] << 24) | (+m[2] << 16) | (+m[3] << 8) | +m[4]) >>> 0;
  const mask = bits === 0 ? 0 : (~0 << (32 - bits)) >>> 0;
  return [(ip & mask) >>> 0, bits];
}
// v4overlap reports whether two IPv4 networks share addresses.
function v4overlap(a, b) {
  const x = v4net(a), y = v4net(b);
  if (!x || !y) return false;
  const bits = Math.min(x[1], y[1]), mask = bits === 0 ? 0 : (~0 << (32 - bits)) >>> 0;
  return ((x[0] & mask) >>> 0) === ((y[0] & mask) >>> 0);
}
// freeLAN is the first LAN network none of taken overlaps, as the engine
// suggests it (internal/uplink).
function freeLAN(taken) {
  return ['192.168.10.1/24', '192.168.20.1/24', '192.168.30.1/24', '10.10.10.1/24', '172.20.10.1/24']
    .find(c => !taken.some(t => v4overlap(c, t))) || '';
}

// firstSetup is the first-setup wizard of an appliance (packaging/appliance):
// the factory network made port1 the uplink by DHCP and port2 the LAN; this
// says how the uplink really reaches the internet. The LAN's address is
// changed on the box's screen (testudo console, key a): from the browser
// the change would cut the browser off before it could be confirmed.
// Behind a home router (a FRITZ!Box) the uplink stays on DHCP; the wizard
// checks that the router's network is not the LAN's, asks the router for
// an IPv6 prefix for the LAN, and says what to set on the router
// It starts with what the node is for (home, small office, enterprise),
// which sets the defaults of the later steps and preselects the best
// practices: checkboxes of objects it makes or changes in the same change,
// and recommendations it only names (docs/features/wizards/first-setup.md).
async function firstSetup() {
  const [ifsRes, zonesRes, fwRes, resRes, ntpRes, ipsRes, catRes, intelRes, aliasRes, xdpRes] = await Promise.all([api('GET', '/interfaces'), api('GET', '/zones'),
    api('GET', '/firewall-policies'), api('GET', '/dns-resolvers'), api('GET', '/ntp-services'), api('GET', '/ips-policies'),
    api('GET', '/intel/catalog'), api('GET', '/intel-sources'), api('GET', '/aliases'), api('GET', '/xdp-filters')]);
  const [radiosRes, wnetsRes] = await Promise.all([api('GET', '/wifi-radios'), api('GET', '/wifi-networks')]);
  const ifs = ifsRes.data || [], zones = zonesRes.data || [];
  const zoneName = id => zones.find(z => z.id === id)?.name || '';
  const factory = name => ifs.find(i => i.labels?.default === 'factory-network' && i.name === name);
  const wan = factory('wan') || ifs.find(i => zoneName(i.zone) === 'wan' && i.enabled !== false);
  const lan = factory('lan') || ifs.find(i => zoneName(i.zone) === 'lan' && i.enabled !== false);
  // The Wi-Fi card's interface: the factory network's zone wifi.
  const wifiIf = factory('wifi') || ifs.find(i => zoneName(i.zone) === 'wifi' && i.enabled !== false);
  const wifiRadio = wifiIf && (radiosRes.data || []).find(r => r.device === wifiIf.device && r.scope === wifiIf.scope);
  const wifiBusy = wifiTaken(wifiRadio, wnetsRes.data);
  if (!wan) return toast('First setup needs the uplink: an interface in the zone wan. Make one under Network › Interfaces.', 'err');
  const isCIDR4 = v => /^(\d{1,3}\.){3}\d{1,3}\/([89]|[12]\d|30)$/.test(v || '');
  const isIP4 = v => /^(\d{1,3}\.){3}\d{1,3}$/.test(v || '');

  // What the node is for, and per purpose the best practices this setup
  // makes (on: preselected for) and those it only recommends.
  const PROFILES = [
    { id: 'home', title: 'Home: a household, its devices, perhaps a home office' },
    { id: 'office', title: 'Small office: a business of a few to some dozen people' },
    { id: 'enterprise', title: 'Enterprise: a site of a larger organisation, with its own IT' },
  ];
  const all = ['home', 'office', 'enterprise'];
  const policy = (fwRes.data || [])[0];
  const resolvers = (resRes.data || []).filter(r => r.enabled !== false);
  const known = new Set((intelRes.data || []).map(x => x.url));
  const offer = (catRes.data?.sources || []).filter(e => e.category && !e.token && !known.has(e.url));
  const THREATS = ['malware', 'phishing', 'c2'];
  const PRACTICES = [
    { id: 'firewall', title: 'A stricter packet filter', on: all, available: () => !!policy,
      missing: 'There is no firewall policy to change.',
      text: prof => 'Drops packets no connection knows and limits how fast one source opens TCP connections (SYN floods)'
        + (prof === 'enterprise' ? ', and logs what the policy drops, for the record.' : '.'),
      apply: async (s, create, update) => {
        const want = { drop_invalid: true, syn_flood_guard: true, ...(s.profile === 'enterprise' ? { log_drops: true } : {}) };
        if (Object.entries(want).every(([k, v]) => policy[k] === v)) return false;
        await update('firewall-policies', policy, want);
        return true;
      } },
    { id: 'threats', title: 'Threat lists, dropped on the uplink', on: all, available: () => offer.length > 0 || (intelRes.data || []).length > 0,
      missing: 'No threat lists are available to this node.',
      text: () => `Free lists of known attackers, botnets and command-and-control servers, refreshed at their own pace; their addresses are dropped on ${wan.device} before the packet filter sees them.`,
      apply: async (s, create) => {
        let changed = false;
        for (const e of offer) {
          await create('intel-sources', { name: e.name, enabled: true, importer: e.importer, url: e.url, license: e.license,
            ...(e.refresh ? { refresh: e.refresh } : {}), category: e.category, ...(e.confidence ? { confidence: e.confidence } : {}) });
          changed = true;
        }
        if (!(xdpRes.data || []).some(x => (x.interfaces || []).includes(wan.id))) {
          const alias = (aliasRes.data || []).find(a => a.name === 'threat-sources')?.id
            || await create('aliases', { name: 'threat-sources', type: 'intel', entries: ['category:c2', 'category:botnet', 'category:attacker'] });
          await create('xdp-filters', { name: 'early-drop', scope: wan.scope, enabled: true, interfaces: [wan.id], aliases: [alias] });
          changed = true;
        }
        return changed;
      } },
    { id: 'dnsfilter', title: 'DNS filtering', on: all, available: () => resolvers.length > 0,
      missing: 'There is no resolver to filter.',
      text: () => 'The resolver does not answer names the threat lists give as malware, phishing or command and control. DNSSEC stays on.',
      apply: async (s, create, update) => {
        let changed = false;
        for (const r of resolvers) {
          const cats = [...new Set([...(r.block_categories || []), ...THREATS])];
          if (cats.length === (r.block_categories || []).length && r.dnssec) continue;
          await update('dns-resolvers', r, { block_categories: cats, dnssec: true });
          changed = true;
        }
        return changed;
      } },
    { id: 'time', title: 'Time for the LAN', on: all, available: () => !!lan,
      missing: 'There is no LAN interface to serve time on.',
      text: () => `This node keeps its clock from the Debian pool and serves time on ${lan?.device}: logs, certificates and one-time codes need clocks that agree.`,
      apply: async (s, create, update) => {
        const have = ntpRes.data || [];
        if (have.some(n => (n.interfaces || []).includes(lan.id))) return false;
        if (have[0]) {
          await update('ntp-services', have[0], { interfaces: [...(have[0].interfaces || []), lan.id] });
        } else {
          await create('ntp-services', { name: 'lan-time', scope: lan.scope, enabled: true, interfaces: [lan.id], pools: ['2.debian.pool.ntp.org'] });
        }
        return true;
      } },
    { id: 'ips', title: 'Intrusion detection (IPS)', on: ['office', 'enterprise'], available: () => !!lan?.zone,
      missing: 'There is no LAN zone to inspect.',
      text: prof => prof === 'enterprise'
        ? 'Suricata inspects the LAN\'s traffic inline and drops what its rules drop; listed names in DNS, TLS and HTTP are reported.'
        : 'Suricata inspects a copy of the LAN\'s traffic and reports what its rules find; nothing is dropped, nothing slows down.',
      apply: async (s, create) => {
        if ((ipsRes.data || []).some(x => (x.zones || []).includes(lan.zone))) return false;
        await create('ips-policies', { name: 'lan-ips', scope: lan.scope, enabled: true, mode: s.profile === 'enterprise' ? 'ips' : 'ids', zones: [lan.zone], threat_categories: THREATS });
        return true;
      } },
  ];
  const RECOMMEND = [
    { on: all, title: 'A second factor for every administrator', text: 'One-time codes (TOTP) from an authenticator app: each administrator turns them on in their own account; Users and groups shows who has.' },
    { on: all, title: 'Remote access through the VPN only', text: 'The Remote access VPN wizard, never a port forward to the Web UI or SSH.' },
    { on: all, title: 'A break-glass account', text: 'On the box\'s screen, key h: it signs in when the console\'s own users fail.' },
    { on: ['home', 'office'], title: 'Untrusted devices apart', text: 'Guests, TVs and smart plugs in a network of their own that reaches only the internet: the New network segment wizard.' },
    { on: ['enterprise'], title: 'Logs to your SIEM', text: 'Log export sends the firewall\'s, the IPS\'s and the sign-ins\' records to a syslog server or SIEM.' },
    { on: ['enterprise'], title: 'Management from a zone of its own', text: 'A management network (VLAN) as the firewall policy\'s management zone, instead of the LAN.' },
    { on: ['enterprise'], title: 'Sign-in through your directory', text: 'Identity sources: OIDC, SAML or LDAP instead of local users.' },
    { on: ['enterprise'], title: 'A second node', text: 'Cluster & HA: a pair that takes over when one fails.' },
  ];
  wizard('First setup', [
    { title: 'Purpose', render: s => el('div', {},
      el('p', { class: 'wizard-q', text: 'What is this node for?' }),
      field(s, 'profile', 'Purpose', { options: PROFILES.map(p => [p.id, p.title]), value: 'home' }),
      el('p', { class: 'subtle', text: 'It sets the defaults of the next steps and picks the best practices for it; you can change each of them.' })) },
    { title: 'Uplink', render: s => el('div', {},
      el('p', { class: 'wizard-q', text: `How does ${wan.device} reach the internet?` }),
      field(s, 'mode', 'Connection', { options: [['router', 'Behind a home router: a FRITZ!Box, Speedport, Vodafone Station or the like'],
        ['dhcp', 'By DHCP straight from the provider: a cable modem in bridge mode'], ['static', 'A fixed address from the provider'],
        ['pppoe', 'PPPoE: a DSL or fibre modem in bridge mode']], value: (wan.addresses || []).length && !wan.dhcp ? 'static' : s.profile === 'enterprise' ? 'static' : 'router' })) },
    { title: 'Details', render: s => s.mode === 'router' ? behindRouter(s) : s.mode === 'static' ? el('div', {},
      field(s, 'address', 'Address of the uplink', { placeholder: '203.0.113.10/29', value: (wan.addresses || [])[0] }, 'With its prefix, as the provider gave it.'),
      field(s, 'gateway', 'Gateway', { placeholder: '203.0.113.9' }, 'The provider\'s router; the default route goes there.'))
      : s.mode === 'pppoe' ? el('div', {},
        field(s, 'user', 'User name', { placeholder: 'from the provider\'s letter' }),
        field(s, 'secret', 'Password', { type: 'password' }, 'Kept in the node\'s secret store as a credential, never in the configuration.'),
        field(s, 'vid', 'VLAN tag', { placeholder: 'none', inputmode: 'numeric' }, 'Only when the modem does not tag: Deutsche Telekom lines use 7.'))
      : el('p', { class: 'wizard-q', text: `${wan.device} asks for its address by DHCP${wan.dhcp ? ', as it does now' : ''}. Nothing more to fill in.` }),
      check: s => s.mode === 'static' ? (!isCIDR4(s.address) ? 'The address with its prefix, such as 203.0.113.10/29.' : !isIP4(s.gateway) ? 'The gateway is an IPv4 address.'
          : s.address.split('/')[0] === s.gateway ? 'The gateway is the provider\'s router, not this address.' : null)
        : s.mode === 'pppoe' ? (!s.user ? 'The user name from the provider.' : !s.secret ? 'The password from the provider.'
          : s.vid && !(+s.vid >= 1 && +s.vid <= 4094) ? 'The VLAN tag is 1 to 4094, or empty.' : null)
        : s.mode === 'router' && s.clash ? s.clash
        : null },
    { title: 'LAN', render: () => el('div', {},
      el('p', { class: 'wizard-q', text: lan ? `The LAN is ${lan.device} with ${(lan.addresses || []).join(', ') || 'no address'}; devices there get addresses by DHCP.` : 'There is no LAN interface yet.' }),
      el('p', { class: 'subtle', text: 'To give the LAN another address, use the box\'s screen (key a): changed from here, it would cut this browser off before you could confirm.' }),
      el('p', { class: 'subtle', text: 'Make a break-glass account on the box\'s screen too (key h): a host account that signs in here and over SSH from the LAN when the console\'s own users fail.' })) },
    { title: 'In front', render: s => s.mode === 'router' ? routerChecklist(s) : el('div', {},
      el('p', { class: 'wizard-q', text: s.mode === 'pppoe' ? 'The modem stays in bridge mode: this node dials the connection itself. Nothing to set on it.'
        : `Nothing to set in front of ${wan.device}: it talks to the provider directly.` })) },
    // Wi-Fi only on a node with the card (the factory network's zone wifi).
    ...(wifiIf ? [{ title: 'Wi-Fi', render: s => wifiBusy ? el('p', { class: 'wizard-q', text: wifiBusy }) : el('div', {},
      el('p', { class: 'wizard-q', text: `A Wi-Fi network on ${wifiIf.device}, in the zone wifi with ${(wifiIf.addresses || []).join(', ') || 'no address'}.` }),
      field(s, 'wifi', 'Wi-Fi', { options: [['yes', 'Set up a Wi-Fi network now'], ['no', 'Not now']], value: s.profile === 'enterprise' ? 'no' : 'yes' }),
      ...wifiFields(s, !wifiRadio).filter(Boolean),
      el('p', { class: 'subtle', text: 'Devices on Wi-Fi reach the internet only: not the LAN, nor SSH or the console. Open more with a rule or an access grant when someone needs it.' })),
    check: s => !wifiBusy && s.wifi === 'yes' ? wifiCheck(s, !wifiRadio) : null }] : []),
    { title: 'Best practices', render: s => practicesStep(s) },
  ], async (s, create, update) => {
    const uplink = await setUplink(s, create, update);
    const practices = await applyPractices(s, create, update);
    const wifi = !!wifiIf && !wifiBusy && s.wifi === 'yes';
    if (wifi) await addWiFi(s, { scope: wifiIf.scope, device: wifiIf.device, radio: wifiRadio }, create);
    if (!uplink && !practices && !wifi) {
      return `${wan.device} is set up as asked already${s.mode === 'router' && s.ipv6 === 'pd' ? ', with an IPv6 prefix for the LAN' : ''}, and the best practices you chose are in place. The setup is done.`;
    }
  });

  // setUplink makes the uplink as the steps say; it reports whether it
  // changed anything.
  async function setUplink(s, create, update) {
    const scope = wan.scope;
    if (s.mode === 'router') {
      let changed = false;
      if (!wan.dhcp) { await update('interfaces', wan, { dhcp: true, addresses: [] }); changed = true; }
      if (s.ipv6 === 'pd' && lan) {
        const [c6, ra] = await Promise.all([api('GET', '/dhcpv6-clients'), api('GET', '/router-adverts')]);
        if (!(c6.data || []).some(c => c.interface === wan.id)) {
          // A FRITZ!Box hands a router behind it a /62 when it may (the
          // setting the checklist names), else what it has; the LAN gets
          // the first /64 and announces it.
          await create('dhcpv6-clients', { name: 'wan-dhcpv6', scope, enabled: true, interface: wan.id, address: true, prefix_length: 62,
            delegate: [{ interface: lan.id, subnet_id: 0 }] });
          changed = true;
        }
        if (!(ra.data || []).some(a => a.interface === lan.id)) {
          await create('router-adverts', { name: 'lan-ra', scope: lan.scope, enabled: true, interface: lan.id, mode: 'slaac' });
          changed = true;
        }
      }
      return changed;
    }
    if (s.mode === 'dhcp') {
      if (wan.dhcp) return false;
      await update('interfaces', wan, { dhcp: true, addresses: [] });
      return true;
    }
    if (s.mode === 'static') {
      await update('interfaces', wan, { dhcp: false, addresses: [s.address] });
      const gw = await create('gateways', { name: 'wan-gateway', scope, enabled: true, interface: wan.id, address: s.gateway });
      await create('routes', { name: 'default-route', scope, enabled: true, destination: '0.0.0.0/0', gateway: gw });
      return true;
    }
    // PPPoE: the session runs over the port (or its VLAN), its device ppp0
    // joins the zone of the uplink, so the masquerade and the rules of
    // the zone apply to it.
    await update('interfaces', wan, { dhcp: false, addresses: [] });
    let parent = wan.id;
    if (s.vid) {
      const dev = `${wan.device}.${s.vid}`;
      await create('vlans', { name: `wan-vlan${s.vid}`, scope, enabled: true, device: dev, parent: wan.id, vid: +s.vid });
      parent = await create('interfaces', { name: `wan-vlan${s.vid}`, scope, enabled: true, device: dev });
    }
    const cred = await create('credentials', { name: 'wan-pppoe', type: 'password', username: s.user, value: s.secret });
    await create('pppoe', { name: 'wan-pppoe', scope, enabled: true, device: 'ppp0', parent, username: s.user, credential: cred,
      mtu: 1492, default_route: true, peer_dns: false });
    await create('interfaces', { name: 'wan-ppp', scope, enabled: true, device: 'ppp0', zone: wan.zone });
    return true;
  }

  // practicesStep offers the best practices of the purpose as checkboxes
  // (preselected for it, each with why), and names what it only
  // recommends.
  function practicesStep(s) {
    const prof = s.profile || 'home';
    if (s.practicesFor !== prof) {
      s.practices = PRACTICES.filter(p => p.on.includes(prof) && p.available()).map(p => p.id);
      s.practicesFor = prof;
    }
    const box = p => {
      const input = el('input', { type: 'checkbox', checked: s.practices.includes(p.id) || null, disabled: !p.available() || null,
        'aria-label': p.title });
      input.addEventListener('change', () => {
        s.practices = input.checked ? [...new Set([...s.practices, p.id])] : s.practices.filter(x => x !== p.id);
      });
      return el('li', {}, el('label', { class: 'wizard-check' }, input, el('span', {}, el('strong', { text: p.title }),
        el('div', { class: 'subtle', text: p.available() ? p.text(prof) : p.missing }))));
    };
    return el('div', {},
      el('p', { class: 'wizard-q', text: `Best practices for ${PROFILES.find(p => p.id === prof).title.split(':')[0].toLowerCase()}: what this setup makes or changes as well.` }),
      el('ul', { class: 'wizard-list wizard-practices' }, PRACTICES.map(box)),
      el('p', { class: 'wizard-q', text: 'Recommended, set up separately:' }),
      el('ul', { class: 'wizard-list' }, RECOMMEND.filter(r => r.on.includes(prof)).map(r => el('li', {}, el('strong', { text: r.title }), el('div', { class: 'subtle', text: r.text })))),
      el('p', { class: 'subtle', text: 'Default-deny stays on, and the Web UI and SSH stay reachable from the LAN only.' }));
  }

  // applyPractices makes or changes the objects of the chosen best
  // practices; each leaves alone what is in place already. It reports
  // whether it changed anything.
  async function applyPractices(s, create, update) {
    let changed = false;
    for (const id of s.practices || []) {
      const p = PRACTICES.find(x => x.id === id);
      if (p?.available() && await p.apply(s, create, update)) changed = true;
    }
    return changed;
  }

  // behindRouter is the details step behind a home router: what the uplink
  // got from it, whether that is the LAN's network (then nothing gets
  // through and the LAN moves first), and IPv6 for the LAN.
  async function behindRouter(s) {
    const snap = await fetch('/api/snapshot', { credentials: 'same-origin' }).then(r => r.ok ? r.json() : null).catch(() => null);
    const got = ((snap?.ifaces || []).find(i => i.name === wan.device)?.addrs || []).filter(v4net);
    const own = ifs.filter(i => i.id !== wan.id && i.enabled !== false).flatMap(i => (i.addresses || []).filter(v4net).map(a => [i, a]));
    const hit = got.flatMap(g => own.filter(([, a]) => v4overlap(g, a)).map(([i, a]) => [g, i, a]))[0];
    s.clash = null;
    let status;
    if (hit) {
      const [g, i, a] = hit, free = freeLAN([...got, ...own.map(([, x]) => x)]);
      s.clash = `The router in front uses the network of ${i.device} (${a}): first give ${i.device} another network${free ? ', such as ' + free : ''}, on the box's screen (key a), then run this wizard again.`;
      status = el('div', { class: 'banner banner-danger' }, Sheet.icon('circle-x'), el('div', {
        text: `${wan.device} got ${g} from the router in front, in the same network as ${i.device} (${a}). Nothing gets through like this. ${s.clash}` }));
    } else if (got.length) {
      status = el('p', { class: 'wizard-q', text: `${wan.device} has ${got.join(', ')} from the router in front. It does not clash with the LAN.` });
    } else {
      status = el('div', { class: 'banner banner-warning' }, Sheet.icon('triangle-alert'), el('div', {
        text: `${wan.device} has no address from a router yet. Is its cable in one of the router's LAN sockets? You can go on; the box's screen shows the address once it has one.` }));
    }
    return el('div', {}, status,
      field(s, 'ipv6', 'IPv6 for the LAN', { options: [['pd', 'Yes: ask the router for a prefix and announce it on the LAN'], ['no', 'No: IPv4 only']], value: lan ? 'pd' : 'no' },
        lan ? `The router delegates a prefix (a /62 is asked for); ${lan.device} announces its first /64. The router has to allow it: see the next step.` : 'There is no LAN interface to announce a prefix on.'));
  }

  // routerChecklist says what to set on the router in front, with the
  // FRITZ!Box's menu paths.
  function routerChecklist(s) {
    const li = (t, d) => el('li', {}, el('strong', { text: t }), el('div', { class: 'subtle', text: d }));
    return el('div', {},
      el('p', { class: 'wizard-q', text: 'On the router in front (menu paths of a FRITZ!Box; other routers name them alike):' }),
      el('ol', { class: 'wizard-list' },
        li('Always the same address for this node', `Heimnetz › Netzwerk › this node (${wan.device}) › edit › "Diesem Netzwerkgerät immer die gleiche IPv4-Adresse zuweisen". Port sharing needs a fixed address.`),
        s.ipv6 === 'pd' ? li('Prefixes for routers behind it', 'Heimnetz › Netzwerk › Netzwerkeinstellungen › IPv6-Einstellungen › DHCPv6-Server: "DNS-Server, Präfix (IA_PD) und IPv6-Adresse (IA_NA) zuweisen". Without it the LAN gets no IPv6.') : null,
        li('Only what you serve from inside', 'Internet › Freigaben › Portfreigaben: share single ports with this node, such as UDP 51820 for WireGuard. Not "Exposed Host": that hands this node every port.'),
        li('Two NATs are fine', 'The router translates its network, this node the LAN. Everything goes out; nothing comes in unless shared on both.')));
  }
}
