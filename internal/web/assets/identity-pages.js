// Users, groups and who is at which address (prompt 11, ADRs I1-I5 in
// docs/design/identity): a user's Access tab (what they can reach and
// through what, Check a connection, their devices, activity), a group's
// Members tab, and the Signed-in addresses page. Uses config.js's helpers
// (el, fill, api, pill, verdictBadge, Sheet, Empty, THIS_FIREWALL).
'use strict';

window.IdentityViews = (() => {
  const ANY = 'any-signed-in';
  // load reads what every view here needs, once per view.
  async function load() {
    const [users, groups, peers, rules, zones, bind, tunnels] = await Promise.all(['/users', '/groups', '/wg-peers', '/filter-rules', '/zones', '/identity-bindings', '/wg-tunnels'].map(p => api('GET', p)));
    const arr = r => Array.isArray(r.data) ? r.data : [];
    const d = {
      users: arr(users), groups: arr(groups), peers: arr(peers), tunnels: arr(tunnels), rules: arr(rules).sort((a, b) => a.sequence - b.sequence), zones: arr(zones),
      view: bind.ok ? bind.data : { bindings: [], conflicts: [], unbound_peers: [] }, bindOK: bind.ok,
    };
    d.byID = new Map([...d.users, ...d.groups, ...d.peers, ...d.zones].map(o => [o.id, o]));
    d.byID.set(THIS_FIREWALL, { name: 'This firewall' });
    d.byID.set(ANY, { name: 'Any signed-in user' });
    return d;
  }
  // expand adds every group the given ones are in (member_of), once each.
  function expand(d, ids) {
    const seen = new Set();
    const walk = id => { if (seen.has(id)) return; seen.add(id); for (const p of d.byID.get(id)?.member_of || []) walk(p); };
    for (const id of ids) walk(id);
    return seen;
  }
  const userGroups = (d, u) => expand(d, [...(u.groups || []), ...(u.mapped_groups || [])]);
  const userPeers = (d, u) => d.peers.filter(p => p.user === u.id);
  // through says how a rule's identities reach a user: directly, a group,
  // a device or any signed-in user; null when they do not.
  function through(d, rule, u) {
    const ids = rule.from_identities || [];
    if (!ids.length) return null;
    if (ids.includes(u.id)) return { kind: 'user', label: 'directly' };
    const gs = userGroups(d, u);
    for (const id of ids) if (gs.has(id)) return { kind: 'group', id, label: d.byID.get(id)?.name || id };
    for (const p of userPeers(d, u)) if (ids.includes(p.id)) return { kind: 'device', id: p.id, label: p.name };
    if (ids.includes(ANY)) return { kind: 'any', label: 'Any signed-in user' };
    return null;
  }
  const kindOf = id => id === ANY ? 'any' : null;
  const idPill = (d, id) => {
    const o = d.byID.get(id);
    if (id === ANY) return el('span', { class: 'pill' }, Sheet.icon('users'), el('span', { class: 't', text: 'Any signed-in user' }));
    const kind = d.users.some(x => x.id === id) ? 'user' : d.groups.some(x => x.id === id) ? 'group' : 'wg_peer';
    return pill(kind, id, o?.name || id.slice(0, 8));
  };
  const zoneWords = (d, l) => (l || []).length ? l.map(z => d.byID.get(z)?.name || z.slice(0, 8)).join(', ') : 'any zone';
  const sideWords = (d, r, w) => {
    const parts = (r[w + '_addresses'] || []).map(m => m.literal || d.byID.get(m.ref)?.name || 'object');
    return parts.length ? parts.join(', ') + ' in ' + zoneWords(d, r[w + '_zones']) : zoneWords(d, r[w + '_zones']);
  };
  const service = r => (r.services || []).map(m => m.literal ? `${m.literal}/${(r.protocol || 'tcp').toUpperCase()}` : 'service').join(', ') || (r.protocol === 'any' ? 'any' : (r.protocol || '').toUpperCase());
  const card = (title, sub, ...kids) => el('section', { class: 'card id-card' }, el('div', { class: 'card-head' }, el('h3', { text: title }), sub ? el('span', { class: 'meta', text: sub }) : null), el('div', { class: 'id-card-body' }, kids));
  const when = t => t ? new Date(t).toLocaleString([], { weekday: 'short', hour: '2-digit', minute: '2-digit', hourCycle: 'h23' }) : '–';

  // ---- a user's Access tab (ADR I5, draft User-Access) ----
  async function userAccess(u) {
    const d = await load();
    const bound = d.view.bindings.filter(b => b.user_id === u.id);
    const gs = [...userGroups(d, u)];
    const peers = userPeers(d, u);
    const facts = el('div', { class: 'row id-facts' },
      el('span', { class: 'badge', text: { oidc: 'Single sign-on (OIDC)', saml: 'Single sign-on (SAML)', local: 'Local', host: 'Host', ldap: 'LDAP', radius: 'RADIUS', tacacs: 'TACACS+' }[u.source] || u.source }),
      u.remote ? el('span', { class: 'badge badge-info', text: 'Remote user' }) : null,
      u.disabled ? stateBadge('disabled') : el('span', { class: 'badge ' + (bound.length ? 'badge-success' : ''), text: bound.length ? 'Online' : 'Not signed in' }),
      gs.map(id => pill('group', id, d.byID.get(id)?.name || id.slice(0, 8))),
      el('span', { class: 'subtle', text: `${peers.length} ${peers.length === 1 ? 'device' : 'devices'}` }),
      u.mapped_at ? el('span', { class: 'subtle', text: 'groups mapped at the sign-in of ' + when(u.mapped_at) }) : null);
    // What they can reach: the enabled rules that name them, their groups,
    // their devices or any signed-in user.
    const reach = d.rules.filter(r => r.enabled).map(r => ({ r, t: through(d, r, u) })).filter(x => x.t);
    const reachTable = reach.length ? el('table', { class: 'cfg-table id-table' },
      el('thead', {}, el('tr', {}, ['Destination', 'Service', 'Rule', 'Through'].map(t => el('th', { text: t })))),
      el('tbody', {}, reach.map(({ r, t }) => el('tr', {},
        el('td', { text: sideWords(d, r, 'to') }), el('td', { class: 'mono', text: service(r) }),
        el('td', {}, verdictBadge(r.action), ' ', pill('filter_rule', r.id, `${r.sequence} ${r.name}`)),
        el('td', {}, t.kind === 'group' ? pill('group', t.id, t.label) : t.kind === 'device' ? pill('wg_peer', t.id, t.label) : el('span', { class: 'pill' }, Sheet.icon(t.kind === 'any' ? 'users' : 'user'), el('span', { class: 't', text: t.label })))))))
      : Empty.node('identity.reach', { compact: true });
    // Check a connection as this user, from one of their devices.
    const from = el('select', { class: 'input', 'aria-label': 'From device' },
      el('option', { value: u.id, text: 'As ' + u.name + ' (any device)' }), peers.map(p => el('option', { value: p.id, text: `${p.name} · ${(p.allowed_ips || [])[0] || ''}` })));
    const to = el('input', { class: 'input mono', placeholder: 'Destination address', 'aria-label': 'Destination address' });
    const port = el('input', { class: 'input mono', placeholder: 'Port', inputmode: 'numeric', size: 6, 'aria-label': 'Port' });
    const proto = el('select', { class: 'input', 'aria-label': 'Protocol' }, ['tcp', 'udp', 'icmp'].map(p => el('option', { value: p, text: p.toUpperCase() })));
    const out = el('div', { class: 'id-check-out', role: 'status', 'aria-live': 'polite' });
    const check = async ev => {
      ev.preventDefault();
      const peer = d.peers.find(p => p.id === from.value);
      const src = ((peer?.allowed_ips || [])[0] || bound[0]?.address || '10.0.0.1').split('/')[0];
      const q = new URLSearchParams({ src, dst: to.value.trim(), proto: proto.value, as: from.value });
      // A device's traffic comes from its tunnel's zone.
      const dev = peer || peers[0];
      const zone = d.tunnels.find(t => t.id === dev?.tunnel)?.zone;
      if (zone) q.set('src_zone', zone);
      if (port.value.trim()) q.set('port', port.value.trim());
      const r = await api('GET', '/policy-lookup?' + q);
      if (!r.ok) return fill(out, el('p', { class: 'err', text: problem(r, 'The connection could not be checked') }));
      const x = r.data;
      const ok = x.verdict === 'accept';
      fill(out, el('div', { class: 'banner ' + (ok ? 'banner-success' : 'banner-danger') }, Sheet.icon(ok ? 'circle-check-big' : 'ban'),
        el('div', {}, el('b', { text: ok ? 'Allowed' : 'Blocked' }), ' ', x.rule ? ['by rule ', pill('filter_rule', x.rule.id, `${x.rule.sequence} ${x.rule.name}`), '.'] : (x.default || '') + '.',
          (x.because || []).length ? el('p', { class: 'subtle', text: 'Because ' + x.because.join('; ') + '.' }) : null,
          (x.maybe || []).length ? el('p', { class: 'subtle', text: 'It depends: ' + x.maybe.map(m => `${m.rule.name} if ${m.if}`).join('; ') }) : null,
          el('div', { class: 'row' }, el('a', { class: 'btn btn-sm', href: `#/live/diagnose?src=${encodeURIComponent(src)}&dst=${encodeURIComponent(to.value.trim())}&port=${encodeURIComponent(port.value.trim())}&proto=${proto.value}` }, Sheet.icon('stethoscope'), 'Show the path')))));
    };
    const checkForm = el('form', { class: 'id-check', onsubmit: check }, el('label', {}, 'From device', from), el('label', {}, 'To', to),
      el('div', { class: 'row' }, el('label', {}, 'Port', port), el('label', {}, 'Protocol', proto)), el('button', { type: 'submit', class: 'btn btn-primary' }, 'Check'), out);
    // Devices: the WireGuard peers bound to them.
    const online = new Set(bound.map(b => b.device_id).filter(Boolean));
    const devices = peers.length ? el('ul', { class: 'id-devices' }, peers.map(p => el('li', {},
      Sheet.icon('laptop'), el('div', {}, el('b', { text: p.name }), el('div', { class: 'mono subtle', text: (p.allowed_ips || []).join(', ') })),
      el('span', { class: 'badge ' + (p.enabled ? (online.has(p.id) ? 'badge-success' : '') : 'badge-warning'), text: !p.enabled ? 'Revoked' : online.has(p.id) ? 'Online' : 'Idle' }),
      p.enabled && can(S.byKind.wg_peer, 'write') ? el('button', { type: 'button', class: 'btn btn-sm', onclick: async ev => {
        if (!await Feedback.confirm({ title: `Revoke ${p.name}?`, body: 'The device can no longer connect; what its user may reach through it ends at once.', confirmLabel: 'Revoke', danger: true })) return;
        const r = await api('PUT', `/wg-peers/${p.id}`, { ...p, enabled: false }, { 'If-Match': `"${p.version}"` });
        if (!r.ok) return toast(problem(r, 'The device was not revoked'), 'err');
        afterWrite(r);
        ev.target.closest('li').querySelector('.badge').textContent = 'Revoked';
        ev.target.remove();
      } }, 'Revoke') : null)))
      : Empty.node('identity.devices', { compact: true });
    const activity = el('div', {}, el('p', { class: 'subtle', text: bound.length ? `Signed in now at ${bound.map(b => b.address).join(', ')} (${bound.map(b => b.source).join(', ')}).` : 'Not signed in now.' }),
      el('div', { class: 'row' }, el('a', { class: 'btn btn-sm', href: `#/live/logs?cat=identity&q=${encodeURIComponent(u.username || u.name)}` }, Sheet.icon('scroll-text'), 'Show sign-ins'),
        bound[0] ? el('a', { class: 'btn btn-sm', href: `#/live/logs?q=${encodeURIComponent(bound[0].address)}` }, Sheet.icon('scroll-text'), 'Show logs') : null));
    // What they can change in Testudo (ADR Z4), from their roles and groups.
    const rights = await api('GET', `/users/${u.id}/rights`);
    const may = rights.ok ? rights.data.may || {} : {};
    const changes = Object.entries(may).filter(([, m]) => m.create || m.delete || (m.update || []).length)
      .sort((a, b) => a[1].resource.localeCompare(b[1].resource));
    const changeTable = !rights.ok ? el('p', { class: 'err', text: problem(rights, 'What they may change could not be read') })
      : changes.length ? el('table', { class: 'cfg-table id-table' },
        el('thead', {}, el('tr', {}, ['What', 'Create', 'Delete', 'Change'].map(t => el('th', { text: t })))),
        el('tbody', {}, changes.map(([kind, m]) => el('tr', {},
          el('td', {}, el('span', { text: S.byKind[kind]?.title || kind }), el('span', { class: 'subtle mono', text: ' ' + m.resource })),
          el('td', { text: m.create ? 'yes' : '' }), el('td', { text: m.delete ? 'yes' : '' }),
          el('td', { text: (m.update || []).length === (S.byKind[kind] ? new Set(S.byKind[kind].fields.map(f => f.perm_group).filter(Boolean)).size : -1) ? 'everything' : (m.update || []).join(', ') })))))
      : el('p', { class: 'subtle', text: `${u.name} may change nothing.` });
    // Check access: may they do one thing, and which permission decides.
    const res = el('input', { class: 'input mono', placeholder: 'firewall.filter_rule', 'aria-label': 'Access resource' });
    const act = el('select', { class: 'input', 'aria-label': 'Access action' }, ['view', 'create', 'update', 'delete', 'apply', 'view.personal', 'capture.start', 'tcpdump.start', 'scan.start', 'diagnose']
      .map(a => el('option', { value: a, text: a })));
    const accessOut = el('div', { class: 'id-check-out', role: 'status', 'aria-live': 'polite' });
    const checkAccess = async ev => {
      ev.preventDefault();
      const q = new URLSearchParams({ resource: res.value.trim(), action: act.value });
      if (act.value === 'update') q.set('groups', 'general');
      const r = await api('GET', `/users/${u.id}/rights?${q}`);
      if (!r.ok) return fill(accessOut, el('p', { class: 'err', text: problem(r, 'The access could not be checked') }));
      const c = r.data.check || {};
      fill(accessOut, el('div', { class: 'banner ' + (c.allow ? 'banner-success' : 'banner-danger') }, Sheet.icon(c.allow ? 'circle-check-big' : 'ban'),
        el('div', {}, el('b', { text: c.allow ? 'Allowed' : 'Not allowed' }), ' ', c.allow ? ['by ', el('code', { text: c.permission })] : (c.reason || ''))));
    };
    const accessForm = el('form', { class: 'id-check', onsubmit: checkAccess }, el('label', {}, 'Resource', res), el('label', {}, 'Action', act),
      el('button', { type: 'submit', class: 'btn btn-primary' }, 'Check'), accessOut);
    // Network access: the switch ports and Wi-Fi networks this user is on.
    const nac = await window.NACViews?.userSessions(u.username || u.name);
    return el('div', { class: 'id-access' }, facts,
      el('div', { class: 'id-grid' }, card(`What ${u.name} can reach`, 'from the rules that name them, their groups or their devices', reachTable),
        card('Check a connection', `as ${u.name}, right now`, checkForm)),
      el('div', { class: 'id-grid' }, card(`What ${u.name} can change`, 'from their roles and groups', changeTable),
        card('Check access', `may ${u.name} do this, and which permission decides`, accessForm)),
      el('div', { class: 'id-grid' }, card('Devices', 'WireGuard peers bound to ' + u.name, devices), card('Activity', 'sign-ins and traffic', activity)),
      nac || null);
  }

  // ---- a group's Members tab ----
  async function groupMembers(g) {
    const d = await load();
    const inGroup = u => userGroups(d, u).has(g.id);
    const members = d.users.filter(inGroup);
    const online = new Set(d.view.bindings.filter(b => (b.groups || []).includes(g.id)).map(b => b.user_id || b.user));
    const noDevice = members.filter(u => !userPeers(d, u).some(p => p.enabled));
    const rules = d.rules.filter(r => (r.from_identities || []).includes(g.id));
    const memberList = members.length ? el('table', { class: 'cfg-table id-table' }, el('thead', {}, el('tr', {}, ['User', 'How', 'State', 'Devices'].map(t => el('th', { text: t })))),
      el('tbody', {}, members.map(u => el('tr', {}, el('td', {}, pill('user', u.id, u.name)),
        el('td', { text: (u.groups || []).includes(g.id) ? 'in the model' : (u.mapped_groups || []).includes(g.id) ? 'mapped at sign-in ' + when(u.mapped_at) : 'through a group it is in' }),
        el('td', {}, el('span', { class: 'badge ' + (online.has(u.id) ? 'badge-success' : ''), text: online.has(u.id) ? 'Online' : 'Not signed in' })),
        el('td', { text: String(userPeers(d, u).filter(p => p.enabled).length) })))))
      : Empty.node('identity.members', { compact: true });
    return el('div', { class: 'id-access' },
      el('div', { class: 'row id-facts' }, el('span', { class: 'badge', text: `${members.length} members` }), el('span', { class: 'badge badge-success', text: `${online.size} online` }),
        (g.mappings || []).map(m => el('span', { class: 'pill' }, Sheet.icon('link'), el('span', { class: 't', text: `${m.source || 'any'}: ${m.label || m.value}` })))),
      noDevice.length ? el('div', { class: 'banner banner-warning' }, Sheet.icon('triangle-alert'), el('div', {}, `${noDevice.length} ${noDevice.length === 1 ? 'member has' : 'members have'} no device bound and cannot match rules for this group: `,
        noDevice.map((u, i) => [i ? ', ' : '', pill('user', u.id, u.name)]))) : null,
      card('Members', 'in the model, mapped at sign-in, or through a nested group', memberList),
      card('Rules that use the group', '', rules.length ? el('ul', { class: 'refs-list' }, rules.map(r => el('li', {}, verdictBadge(r.action), ' ', pill('filter_rule', r.id, `${r.sequence} ${r.name}`)))) : Empty.node('identity.rules', { compact: true })));
  }

  // ---- Signed-in addresses (ADR I5, draft Identity-Map) ----
  async function signedInPage(pane) {
    const d = await load();
    const v = d.view;
    const bySource = s => v.bindings.filter(b => b.source === s).length;
    const users = new Set(v.bindings.map(b => b.user_id || b.user));
    const kpi = (icon, title, value, sub) => el('div', { class: 'card id-kpi' }, el('div', { class: 'id-kpi-title' }, Sheet.icon(icon), title), el('div', { class: 'id-kpi-value', text: String(value) }), el('div', { class: 'id-kpi-sub', text: sub }));
    const findings = [
      ...v.unbound_peers.map(p => el('li', {}, Sheet.icon('triangle-alert'), ' Peer ', pill('wg_peer', p.id, p.name), ' is bound to no user and matches no user rule. ',
        el('a', { href: `#/wg-peers?open=${p.id}`, text: 'Bind to a user' }))),
      ...v.conflicts.map(c => el('li', {}, Sheet.icon('triangle-alert'), ` Two users claim ${c.address}: ${c.kept.user} (${c.kept.source}, kept) and ${c.lost.user} (${c.lost.source}).`)),
    ];
    // Rules that use identities and how many people they match now.
    const idRules = d.rules.filter(r => r.enabled && (r.from_identities || []).length);
    const matchNow = r => {
      const ids = new Set(r.from_identities);
      const any = ids.has(ANY);
      const hit = v.bindings.filter(b => !b.disabled && (any || ids.has(b.user_id) || ids.has(b.device_id) || (b.groups || []).some(g => ids.has(g))));
      const people = new Set(hit.map(b => b.user_id || b.user));
      const members = d.users.filter(u => [...ids].some(id => id === u.id || userGroups(d, u).has(id)));
      const cannot = members.filter(u => !userPeers(d, u).some(p => p.enabled) && !hit.some(b => b.user_id === u.id));
      return { people: people.size, devices: hit.length, cannot };
    };
    const table = v.bindings.length ? el('table', { class: 'cfg-table id-table' },
      el('thead', {}, el('tr', {}, ['Address', 'User', 'Groups', 'Device', 'Known from', 'Since', 'Ends'].map(t => el('th', { text: t })))),
      el('tbody', {}, v.bindings.map(b => el('tr', {},
        el('td', { class: 'mono', text: b.address }),
        el('td', {}, b.user_id ? pill('user', b.user_id, b.user) : el('span', { text: b.user })),
        el('td', { text: (b.group_names || []).join(', ') || '–' }),
        el('td', {}, b.device_id ? pill('wg_peer', b.device_id, b.device) : el('span', { text: b.device || '–' })),
        el('td', {}, el('span', { text: { wireguard: 'WireGuard peer', radius: 'RADIUS session', portal: 'Captive portal', directory: 'Directory sign-in' }[b.source] || b.source }),
          el('span', { class: 'badge id-conf id-conf-' + b.confidence, text: b.confidence })),
        el('td', { text: when(b.since) }),
        el('td', { text: b.until ? when(b.until) : b.source === 'wireguard' ? 'while the peer is configured' : '–' })))))
      : Empty.node('identity.bindings', { compact: true });
    const sources = el('ul', { class: 'id-sources' },
      [['wireguard', 'WireGuard peers', 'lock-keyhole', 'exact: the tunnel address belongs to one peer', 'bindings'],
        ['radius', 'RADIUS accounting', 'key-round', 'bound for the session (802.1X, VPN concentrators)', 'sessions'],
        ['portal', 'Captive portal', 'wifi', 'bound until the voucher or session ends', 'guests'],
        ['directory', 'Directory sign-ins (Windows)', 'building-2', 'office clients, from domain controller events', '']].map(([s, title, icon, how, unit]) => {
        const n = bySource(s);
        return el('li', {}, Sheet.icon(icon), el('div', {}, el('b', { text: title }), el('div', { class: 'subtle', text: s === 'directory' ? 'not connected yet' : `${n} ${n === 1 ? unit.replace(/s$/, '') : unit} · ${how}` })),
          el('span', { class: 'badge ' + (s === 'directory' ? '' : n ? 'badge-success' : ''), text: s === 'directory' ? 'Later' : n ? 'Active' : 'Idle' }));
      }));
    const rulesTable = idRules.length ? el('table', { class: 'cfg-table id-table' }, el('thead', {}, el('tr', {}, ['Rule', 'Users and groups', 'Matching now', 'Not matchable'].map(t => el('th', { text: t })))),
      el('tbody', {}, idRules.map(r => { const m = matchNow(r); return el('tr', {}, el('td', {}, pill('filter_rule', r.id, `${r.sequence} ${r.name}`)),
        el('td', {}, el('div', { class: 'rule-pills' }, r.from_identities.map(id => idPill(d, id)))),
        el('td', { text: `${m.people} ${m.people === 1 ? 'user' : 'users'} · ${m.devices} ${m.devices === 1 ? 'device' : 'devices'}` }),
        el('td', { class: m.cannot.length ? 'warn' : 'dim' }, m.cannot.length ? m.cannot.map((u, i) => [i ? ', ' : '', pill('user', u.id, u.name), ': no device']) : '–')); })))
      : Empty.node('identity.rules', { compact: true });
    fill(pane, el('div', { class: 'id-page' },
      !d.bindOK ? el('div', { class: 'banner banner-warning' }, Sheet.icon('triangle-alert'), el('div', { text: 'This node does not follow who is signed in.' })) : null,
      findings.length ? el('ul', { class: 'id-findings card' }, findings) : null,
      el('div', { class: 'id-kpis' }, kpi('users', 'Users online', users.size, `${v.bindings.length} ${v.bindings.length === 1 ? 'address' : 'addresses'}`), kpi('lock-keyhole', 'From WireGuard', bySource('wireguard'), 'addresses bound to peers'),
        kpi('key-round', 'From sign-ins', bySource('radius') + bySource('portal'), 'RADIUS and the captive portal'),
        kpi('user', 'Remote users', d.users.filter(u => u.remote).length, 'registered through single sign-on')),
      el('div', { class: 'id-grid id-grid-wide' }, card('Who is at which address', 'rules for users and groups match these bindings', table), card('Identity sources', 'how Testudo learns who is behind an address', sources)),
      card('Rules that use users and groups', 'and how many people they match right now', rulesTable)));
  }

  document.addEventListener('testudo:pane', e => {
    if (e.detail === 'signed-in') {
      const pane = document.querySelector('.pane[data-pane="signed-in"]');
      if (pane) { const stop = Feedback.later(pane); signedInPage(pane).finally(stop); }
    }
  });

  return {
    // tabsFor are the extra tabs of an object's sheet: a user's Access, a
    // group's Members.
    tabsFor(kind, obj) {
      if (kind === 'user') return { Access: () => userAccess(obj) };
      if (kind === 'group') return { Members: () => groupMembers(obj) };
      return {};
    },
    load, through, userGroups, idPill, kindOf,
  };
})();
