// Wizards: a task in a few steps, each checked before the next, ending in a
// summary of every object the task makes and the difference it makes to
// the model. Everything goes into one change set and is applied as one
// change, which rolls back unless confirmed like any other. Existing
// objects are offered for reuse. Uses config.js's helpers.

const WIZARDS = [
  { title: 'Port forward', text: 'Publish a port of a server inside: the NAT rule and the filter rule that lets the sources in.', run: () => portForward() },
  { title: 'New network segment', text: 'A VLAN or an interface with its zone, addresses, DHCP and the way out.', run: () => networkSegment() },
];

// onEscape closes a dialog on Escape wherever the focus is; the returned
// function stops listening.
function onEscape(fn) {
  const h = e => { if (e.key === 'Escape') fn(); };
  document.addEventListener('keydown', h);
  return () => document.removeEventListener('keydown', h);
}

function wizardMenu() {
  const close = () => { stop(); box.remove(); };
  const stop = onEscape(() => close());
  const box = el('div', { class: 'palette-backdrop', onclick: e => { if (e.target === box) close(); } },
    el('div', { class: 'palette wizard', role: 'dialog', 'aria-modal': 'true', 'aria-label': 'Wizards' },
      el('h2', { text: 'Wizards' }),
      el('ul', { class: 'wizard-list' }, WIZARDS.map(w => el('li', {},
        el('button', { type: 'button', onclick: () => { close(); w.run(); } }, el('strong', { text: w.title }), el('span', { class: 'dim', text: w.text })))))));
  document.body.append(box);
  box.querySelector('button')?.focus();
}

// wizard runs steps over one state object; build(state, create) makes the
// objects through create(plural, body), which returns the new ID.
function wizard(title, steps, build) {
  const state = {};
  let at = 0;
  const body = el('div', { class: 'wizard-body' });
  const err = el('p', { class: 'err', role: 'alert' });
  const prog = el('ol', { class: 'wizard-steps' });
  const back = el('button', { type: 'button', text: 'Back' });
  const next = el('button', { type: 'button', class: 'primary', text: 'Next' });
  const close = () => { stop(); box.remove(); };
  // Leaving drops the change set the summary prepared.
  const leave = () => { if (cs) api('DELETE', '/changesets/' + cs); close(); };
  const stop = onEscape(leave);
  const box = el('div', { class: 'palette-backdrop' },
    el('div', { class: 'palette wizard', role: 'dialog', 'aria-modal': 'true', 'aria-label': title },
      el('header', {}, el('h2', { text: title }), el('button', { type: 'button', class: 'link', text: 'Close', onclick: leave })),
      prog, body, err, el('div', { class: 'actions' }, back, next)));
  const all = [...steps, { title: 'Summary' }];
  let cs = null;
  const show = async () => {
    fill(prog, all.map((s, i) => el('li', { class: i === at ? 'on' : i < at ? 'done' : '', 'aria-current': i === at ? 'step' : null, text: s.title })));
    err.textContent = '';
    back.disabled = at === 0;
    if (at < steps.length) {
      next.textContent = 'Next';
      fill(body, await steps[at].render(state));
      body.querySelector('input, select')?.focus();
      return;
    }
    // The summary: the objects go into a change set, the plan shows them.
    next.textContent = 'Apply as one change';
    next.disabled = true;
    fill(body, el('p', { class: 'dim', text: 'Preparing the change…' }));
    if (cs) await api('DELETE', '/changesets/' + cs);
    const c = await api('POST', '/changesets', { name: 'wizard: ' + title });
    if (!c.ok) { err.textContent = c.data?.message || 'Could not start the change'; return; }
    cs = c.data.id;
    const made = [];
    const create = async (plural, obj) => {
      // The ID is made here: objects of one change set refer to each other
      // before any of them exists.
      obj = { id: uuid(), ...obj };
      const r = await api('POST', `/${plural}?changeset=${cs}`, obj);
      if (!r.ok) throw new Error(`${obj.name}: ${r.data?.message || r.status}` + ((r.data?.fields || []).map(f => ` ${f.field} ${f.message}`).join(';')));
      made.push({ plural, name: obj.name });
      return r.data?.id || obj.id;
    };
    try { await build(state, create); } catch (e) { err.textContent = e.message; return; }
    const plan = await api('POST', '/plan', { changesets: [cs] });
    if (!plan.ok) { err.textContent = plan.data?.message || 'The model refuses the change'; return; }
    fill(body, el('p', { text: `${made.length} objects, applied together. The change rolls back unless confirmed.` }),
      el('table', { class: 'cfg-table' }, el('thead', {}, el('tr', {}, ['', 'Kind', 'Name'].map(t => el('th', { text: t })))),
        el('tbody', {}, (plan.data.changes || []).map(ch => el('tr', {}, el('td', { text: ch.type }), el('td', { text: ch.kind }), el('td', { text: ch.name }))))),
      el('details', {}, el('summary', { text: 'The objects as they will be' }),
        el('pre', { text: JSON.stringify((plan.data.changes || []).map(ch => ch.after), null, 2) })));
    next.disabled = false;
  };
  back.addEventListener('click', () => { if (at > 0) { at--; show(); } });
  next.addEventListener('click', async () => {
    if (at < steps.length) {
      const problem = steps[at].check?.(state);
      if (problem) { err.textContent = problem; return; }
      at++;
      return show();
    }
    next.disabled = true;
    const r = await api('POST', '/apply', { changesets: [cs], note: 'wizard: ' + title });
    if (!r.ok) { err.textContent = r.data?.message || 'Could not apply'; next.disabled = false; return; }
    cs = null;
    close();
    afterWrite(r);
    toast(`${title}: applied; confirm the change`);
  });
  document.body.append(box);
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
  const input = attrs.options
    ? el('select', { 'aria-label': label, multiple: attrs.multiple || null }, attrs.options.map(([v, t]) => el('option', { value: v, text: t,
      selected: (attrs.multiple ? (state[key] || []).includes(v) : state[key] === v) || null })))
    : el('input', { 'aria-label': label, value: state[key] ?? attrs.value ?? '', placeholder: attrs.placeholder || '', inputmode: attrs.inputmode || null });
  if (state[key] === undefined && attrs.value !== undefined) state[key] = attrs.value;
  if (attrs.options && !attrs.multiple && state[key] === undefined) state[key] = input.value;
  input.addEventListener(attrs.options ? 'change' : 'input', () => {
    state[key] = attrs.multiple ? [...input.selectedOptions].map(o => o.value) : input.value.trim();
  });
  return el('label', { class: 'wizard-field' }, el('span', { text: label }), input, help ? el('small', { class: 'dim', text: help }) : null);
}

const isIP = v => /^(\d{1,3}\.){3}\d{1,3}$/.test(v) || /^[0-9a-f:]+$/i.test(v) && v.includes(':');
const isPort = v => /^\d{1,5}$/.test(v) && +v > 0 && +v < 65536;

async function portForward() {
  const [zones, aliases] = await Promise.all([api('GET', '/zones'), api('GET', '/aliases')]);
  const zs = (zones.data || []).map(z => [z.id, z.name]);
  const wan = (zones.data || []).find(z => /wan|internet|outside/i.test(z.name))?.id;
  const as = (aliases.data || []).filter(a => a.type === 'host' || a.type === 'network' || a.type === 'intel' || a.type === 'geoip').map(a => [a.id, `${a.name} (${a.type})`]);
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
      field(s, 'ext', 'Address outside', { placeholder: 'any address of the zone' }, 'Leave empty to forward the port on every address of the zone.')),
      check: s => !s.zone ? 'Pick the zone the connections come from.' : s.ext && !isIP(s.ext) ? 'The address outside is an address.' : null },
    { title: 'Who may', render: s => el('div', {},
      field(s, 'sources', 'Existing aliases', { options: as, multiple: true }, 'Reuse what is there: hold Ctrl to pick several.'),
      field(s, 'nets', 'Or networks', { placeholder: '203.0.113.0/24, 198.51.100.7' }, 'Empty and no alias: anyone.'),
      field(s, 'rule', 'Make the filter rule too', { options: [['yes', 'Yes, let these sources in'], ['no', 'No, only the NAT rule']] })) },
  ], async (s, create) => {
    const toPort = s.toPort || s.port;
    await create('nat-rules', { name: s.name, enabled: true, type: 'dnat', zone: s.zone, protocol: s.proto, port: s.port,
      ...(s.ext ? { destination: s.ext } : {}), translate_to: s.to, translate_port: toPort });
    if (s.rule !== 'no') {
      await create('filter-rules', { name: s.name + '-in', enabled: true, sequence: 100, action: 'accept', direction: 'forward',
        source_zone: s.zone, protocol: s.proto, destination_nets: [s.to], ports: [toPort], source: s.sources || [],
        source_nets: (s.nets || '').split(/[\s,]+/).filter(Boolean) });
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
        action: 'accept', direction: 'forward', protocol: 'any', source_zone: zone, destination_zone: z });
    }
  });
}

document.getElementById('ctx-wizards')?.addEventListener('click', wizardMenu);
