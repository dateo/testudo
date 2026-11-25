// Network access (docs/design/nac, drafts NAC-Overview, NAC-Policies,
// NAC-Endpoint, NAC-Settings): Policies (rules as sentences, roles beside
// them), Sessions with the endpoint inspector ("Why this role"), and
// Settings (scopes with Off / Monitor / Enforce, methods, the engine). The
// overview is an OverviewPage definition (nac); Roles, Endpoints and RADIUS
// clients are the model's tables. Uses config.js's helpers (el, fill, api,
// pill, problem, toast, Sheet, Empty, Feedback, S).
'use strict';

window.NACViews = (() => {
  const arr = r => (r && r.ok && Array.isArray(r.data) ? r.data : []);
  const byID = list => new Map(list.map(o => [o.id, o]));
  const MODES = [['off', 'Off'], ['monitor', 'Monitor'], ['enforce', 'Enforce']];
  const MODE_TEXT = { off: 'Off', monitor: 'Monitor', enforce: 'Enforce' };
  const METHOD = { 'eap-tls': 'EAP-TLS', mab: 'MAB', peap: 'PEAP', ttls: 'EAP-TTLS' };
  const APPLIES = { site: 'Site', zone: 'Zone', ssid: 'Wi-Fi network', switch: 'Switch', ports: 'Switch ports' };
  const card = (title, sub, ...kids) => el('section', { class: 'card nac-card' },
    el('div', { class: 'card-head' }, el('h2', { text: title }), sub ? el('span', { class: 'muted', text: sub }) : null), ...kids);
  const badge = (text, tone) => el('span', { class: 'badge' + (tone ? ' badge-' + tone : ''), text });
  const modeBadge = m => badge(MODE_TEXT[m] || m, { enforce: 'success', monitor: 'warning' }[m]);
  const roleBadge = (name, builtin) => el('span', { class: 'badge nac-role' + (builtin === 'quarantine' ? ' badge-danger' : builtin === 'registration' ? ' badge-info' : ' badge-success') },
    Sheet.icon('key-round'), el('span', { text: name }));
  const when = t => t ? new Date(t).toLocaleString([], { hour: '2-digit', minute: '2-digit', day: 'numeric', month: 'short' }) : '–';
  const objName = mac => 'ep-' + mac.replace(/[^0-9a-f]/gi, '').toLowerCase();
  // human writes an object's name as words: printers-by-mac → Printers by mac.
  const human = n => { const s = String(n || '').replace(/[-_]+/g, ' ').trim(); return s.charAt(0).toUpperCase() + s.slice(1); };
  // methodWords spells the methods as the console does (EAP-TLS, MAB).
  const methodWords = s => String(s).replace(/\b(eap-tls|mab|peap|ttls)\b/g, m => METHOD[m] || m);
  // impactBanner says what confirming the waiting change does to the
  // sessions in force: the preview of the Policies draft.
  async function impactBanner() {
    const r = await api('GET', '/nac/impact');
    const moves = arr(r);
    if (!moves.length) return null;
    const words = moves.slice(0, 4).map(m => `${m.mac}: ${m.from || 'no role'} → ${m.accept ? (m.to || 'no role') : 'refused'}`).join(' · ');
    return el('div', { class: 'banner banner-info' }, Sheet.icon('refresh-cw'),
      el('div', { text: `Confirming re-authenticates ${moves.length} ${moves.length === 1 ? 'session' : 'sessions'} now in force: ${words}${moves.length > 4 ? ' …' : ''}` }));
  }
  // page fills a view under the section's tab bar (config.js placed it in
  // the pane) with the header the overview has: Policy › Network access.
  function page(pane, tools, ...content) {
    const bar = pane.querySelector(':scope > .cfg-bar');
    const head = el('div', { class: 'ovp-head' }, el('div', { class: 'ovp-title' }, el('span', { class: 'ovp-crumb', text: 'Policy' }), el('h2', { text: 'Network access' })),
      el('span', { class: 'spacer' }), ...(tools || []));
    fill(pane, el('div', { class: 'nac-page' }, head, ...content));
    if (bar) pane.prepend(bar);
  }

  // load reads what the views need, once per view.
  async function load(...what) {
    const paths = { policies: '/nac-policies', roles: '/nac-roles', scopes: '/nac-scopes', settings: '/nac-settings', clients: '/radius-clients',
      endpoints: '/nac-endpoints', cas: '/certificate-authorities', groups: '/groups', users: '/users', hosts: '/hosts', hostGroups: '/host-groups',
      kinds: '/device-classes', sites: '/sites', zones: '/zones', ifaces: '/interfaces', vlans: '/vlans', certs: '/certificates' };
    const rs = await Promise.all(what.map(w => api('GET', paths[w])));
    const d = {};
    what.forEach((w, i) => { d[w] = arr(rs[i]); });
    d.names = byID(what.flatMap(w => d[w]));
    return d;
  }
  const nameOf = (d, id) => d.names.get(id)?.name || id;

  // VLANs of a zone, from the interfaces in it and the VLANs on them.
  function zoneVLANs(d, zoneID) {
    const devs = new Set(d.ifaces.filter(i => i.zone === zoneID).map(i => i.device));
    return [...new Set(d.vlans.filter(v => devs.has(v.device)).map(v => v.vid))].sort((a, b) => a - b);
  }
  function roleSummary(d, r) {
    const vids = r.vlans?.length ? r.vlans.map(c => c.vid) : zoneVLANs(d, r.zone);
    const parts = [];
    if (vids.length === 1) parts.push(`VLAN ${vids[0]}`);
    else if (vids.length > 1) parts.push(`VLANs ${vids.join(', ')} · choose per switch`);
    else parts.push('no VLAN on this site yet');
    if (r.session_timeout) parts.push('session ' + r.session_timeout);
    if (r.filter) parts.push(`filter “${r.filter}”`);
    if (r.builtin === 'registration') parts.push('captive portal only');
    if (r.builtin === 'quarantine') parts.push('remediation page only');
    return parts.join(' · ');
  }

  // conditions are a policy's "when" as pills.
  function conditions(d, w = {}) {
    const out = [];
    const p = text => out.push(el('span', { class: 'pill', text }));
    if (w.endpoint_state) p({ quarantined: 'Endpoint in quarantine', registered: 'Registered endpoint', unknown: 'Unknown endpoint' }[w.endpoint_state]);
    if (w.methods?.length) p(w.methods.map(m => METHOD[m] || m).join(' or '));
    if (w.issuers?.length) p('issued by ' + w.issuers.map(id => nameOf(d, id)).join(' or '));
    if (w.cert_name) p('certificate ' + w.cert_name);
    if (w.cert_template) p('template ' + w.cert_template);
    if (w.users?.length) p(w.users.map(id => nameOf(d, id)).join(', '));
    if (w.groups?.length) p('Group: ' + w.groups.map(id => nameOf(d, id)).join(' or '));
    if (w.hosts?.length) p('Host: ' + w.hosts.map(id => nameOf(d, id)).join(', '));
    if (w.device_kinds?.length) p('Device kind: ' + w.device_kinds.map(id => nameOf(d, id)).join(' or '));
    if (w.ouis?.length) p('Vendor ' + w.ouis.join(', '));
    if (w.clients?.length) p(w.clients.map(id => nameOf(d, id)).join(', '));
    if (w.ports) p('Ports ' + w.ports);
    if (w.ssids?.length) p('Wi-Fi: ' + w.ssids.join(' or '));
    if (w.sites?.length) p('Site: ' + w.sites.map(id => nameOf(d, id)).join(' or '));
    if (w.schedule) p(w.schedule);
    if (!out.length) p('Any endpoint');
    return out;
  }
  // sentence says a policy in words when it has no description.
  function sentence(d, pol) {
    if (pol.description) return pol.description;
    const role = d.names.get(pol.role);
    const then = { role: `get the ${role?.name || 'chosen'} role`, reject: 'are refused', registration: 'go to registration', quarantine: 'go to quarantine' }[pol.result];
    const w = pol.when || {};
    const who = w.endpoint_state === 'quarantined' ? 'Endpoints Testudo has quarantined'
      : w.groups?.length ? `Members of ${w.groups.map(id => nameOf(d, id)).join(' or ')}`
        : w.hosts?.length || w.device_kinds?.length ? 'Known devices' : 'Endpoints';
    return `${who} ${then}.`;
  }
  const thenBadge = (d, pol) => pol.result === 'role' ? roleBadge(nameOf(d, pol.role), d.names.get(pol.role)?.builtin)
    : badge({ reject: 'Reject', registration: 'Registration', quarantine: 'Quarantine' }[pol.result], pol.result === 'reject' || pol.result === 'quarantine' ? 'danger' : 'info');

  // ---- Policies
  async function policiesPage(pane) {
    const [d, sres] = await Promise.all([load('policies', 'roles', 'cas', 'groups', 'users', 'hosts', 'hostGroups', 'kinds', 'clients', 'sites', 'zones', 'ifaces', 'vlans'), api('GET', '/nac/sessions')]);
    const sessions = arr(sres);
    const now = id => sessions.filter(s => s.decision?.policy_id === id).length;
    const pols = d.policies.slice().sort((a, b) => a.sequence - b.sequence);
    const table = pols.length ? el('table', { class: 'cfg-table nac-policies' },
      el('thead', {}, el('tr', {}, ['#', 'Policy', 'When', 'Then', 'Now'].map(t => el('th', { text: t })))),
      el('tbody', {}, pols.map(pol => el('tr', { class: pol.enabled ? '' : 'dim', onclick: () => { location.hash = `#/nac-policies/${pol.id}`; } },
        el('td', { class: 'num', text: String(pol.sequence) }),
        el('td', {}, el('a', { href: `#/nac-policies/${pol.id}`, text: human(pol.name) }), el('div', { class: 'subtle', text: sentence(d, pol) })),
        el('td', {}, el('div', { class: 'rule-pills' }, conditions(d, pol.when))),
        el('td', {}, thenBadge(d, pol)),
        el('td', { class: 'num', text: String(now(pol.id)) })))))
      : Empty.node('nac.policies', { compact: true, run: () => { location.hash = '#/nac-policies/new'; } });
    const roles = el('ul', { class: 'nac-roles' }, d.roles.slice().sort((a, b) => (a.builtin ? 1 : 0) - (b.builtin ? 1 : 0) || a.name.localeCompare(b.name)).map(r =>
      el('li', {}, el('div', {}, el('a', { href: `#/nac-roles/${r.id}` }, roleBadge(r.name, r.builtin)), el('div', { class: 'subtle', text: roleSummary(d, r) })),
        r.zone ? pill('zone', r.zone, nameOf(d, r.zone)) : null)));
    page(pane, [el('a', { class: 'btn btn-primary', href: '#/nac-policies/new', text: 'New policy' })], await impactBanner(),
      el('p', { class: 'subtle', text: 'First match wins · evaluated by Testudo for every request FreeRADIUS receives' }),
      el('div', { class: 'nac-grid' },
        card('Policies', 'in order', table),
        card('Roles', 'what a session gets', roles, el('p', { class: 'subtle', text: 'Roles name a zone; Testudo resolves the VLAN per switch and site.' }),
          el('a', { href: '#/nac-roles', text: 'Roles tab' }))));
  }

  // ---- Sessions and the endpoint inspector
  async function sessionsPage(pane) {
    const [d, sres] = await Promise.all([load('endpoints', 'roles', 'clients', 'hosts', 'users', 'groups', 'cas', 'hostGroups', 'kinds', 'sites', 'zones', 'ifaces', 'vlans'), api('GET', '/nac/sessions')]);
    if (!sres.ok) {
      return page(pane, null, el('div', { class: 'banner banner-warning' }, Sheet.icon('triangle-alert'), el('div', { text: problem(sres, 'Network access is not running on this node') })));
    }
    const rows = arr(sres);
    const epOf = mac => d.endpoints.find(e => e.mac.toLowerCase() === mac);
    const label = s => epOf(s.request.mac)?.name || s.request.mac || s.decision.identity || '–';
    const table = rows.length ? el('table', { class: 'cfg-table nac-sessions' },
      el('thead', {}, el('tr', {}, ['Endpoint', 'User', 'Where', 'Method', 'Role', 'Since'].map(t => el('th', { text: t })))),
      el('tbody', {}, rows.map((s, i) => el('tr', { tabindex: '0', onclick: () => inspect(d, rows, i), onkeydown: e => { if (e.key === 'Enter') inspect(d, rows, i); } },
        el('td', {}, el('b', { text: label(s) })),
        el('td', { text: s.decision.identity || '–' }),
        el('td', { class: 'mono', text: [s.decision.client, s.decision.port || (s.decision.ssid ? 'SSID ' + s.decision.ssid : '')].filter(Boolean).join(' · ') }),
        el('td', { text: METHOD[s.decision.method] || s.decision.method }),
        el('td', {}, s.decision.role ? roleBadge(s.decision.role, d.roles.find(r => r.id === s.decision.role_id)?.builtin) : badge(s.decision.result === 'off' ? 'Off' : 'Allowed')),
        el('td', { class: 'subtle', text: when(s.at) })))))
      : Empty.node('nac.sessions', { compact: true });
    page(pane, null, card('Sessions', 'on this node, newest first', table));
    const mac = new URLSearchParams(location.hash.split('?')[1] || '').get('mac');
    const i = mac ? rows.findIndex(s => s.request.mac === mac) : -1;
    if (i >= 0) inspect(d, rows, i);
  }

  function inspect(d, rows, i) {
    const s = rows[i];
    const dec = s.decision;
    const ep = d.endpoints.find(e => e.mac.toLowerCase() === s.request.mac);
    const name = ep?.name || s.request.mac || dec.identity;
    const sh = Sheet.open({ label: 'Endpoint ' + name, kind: 'Endpoint', icon: 'laptop', position: { index: i + 1, total: rows.length },
      step: k => { const j = i + k; if (j >= 0 && j < rows.length) inspect(d, rows, j); } });
    const act = (text, iconName, run, primary) => el('button', { type: 'button', class: 'btn' + (primary ? ' btn-primary' : ''), onclick: e => Feedback.busy(e.currentTarget, run) },
      Sheet.icon(iconName), el('span', { text }));
    const coa = how => async () => {
      const r = await api('POST', `/nac/sessions/${encodeURIComponent(s.request.mac)}/${how}`);
      if (!r.ok) return toast(problem(r, 'The switch could not be asked'), 'err');
      if (r.data?.ack) toast(how === 'disconnect' ? `${dec.client} ended the session.` : `${dec.client} authenticates ${name} again.`);
      else if (r.data?.error === 'no answer') toast(`${dec.client} did not answer the change of authorization (port ${r.data?.sent === 'CoA-Request' ? '3799, CoA' : '3799, Disconnect'}).`, 'err');
      else toast(`${dec.client} refused: ${r.data?.error || 'no reason given'}`, 'err');
    };
    const quarantine = async () => {
      const body = { ...(ep || { name: objName(s.request.mac), scope: 'global', mac: s.request.mac }), quarantined: true,
        quarantined_by: 'the console', quarantined_at: new Date().toISOString(), quarantine_reason: 'quarantined in the console' };
      const r = ep ? await api('PUT', `/nac-endpoints/${ep.id}`, body, { 'If-Match': `"${ep.version}"` }) : await api('POST', '/nac-endpoints', body);
      if (!r.ok) return toast(problem(r, 'The endpoint could not be quarantined'), 'err');
      toast(`${name} is in quarantine; its switch authenticates it again.`);
    };
    fill(sh.head, el('div', { class: 'nac-head' },
      el('div', { class: 'row' }, el('h2', { text: name }), dec.role ? roleBadge(dec.role, d.roles.find(r => r.id === dec.role_id)?.builtin) : null, modeBadge(dec.mode)),
      el('div', { class: 'nac-facts' }, [s.request.mac, dec.identity, [dec.client, dec.port].filter(Boolean).join(' · '), dec.vlan ? 'VLAN ' + dec.vlan : '',
        `${METHOD[dec.method] || dec.method} since ${when(s.at)}`].filter(Boolean).map(t => el('span', { text: t }))),
      el('div', { class: 'row' }, act('Re-authenticate', 'refresh-cw', coa('reauthenticate'), true), act('Quarantine', 'shield-alert', quarantine),
        act('Disconnect', 'circle-x', coa('disconnect')))));
    const why = el('div', { class: 'nac-why' }, (dec.evaluated || []).map(ev => el('div', { class: 'nac-why-row' + (ev.matched ? ' matched' : '') },
      Sheet.icon(ev.matched ? 'circle-check' : 'circle-help'),
      el('div', {}, el('div', { text: `Policy ${ev.sequence} · ${human(ev.name)}` }),
        el('div', { class: 'subtle', text: ev.matched ? ((ev.conditions || []).length ? 'matched: ' + ev.conditions.map(c => `${methodWords(c.want)} ✓`).join(' · ') : 'matched: any endpoint')
          : (ev.conditions || []).filter(c => !c.met).map(c => methodWords(c.name.endsWith(' is') ? `${c.name} not ${c.want}` : `${c.name} is not ${c.want}`)).join(' · ') || 'skipped' })))));
    const facts = [
      ['Endpoint', ep ? pill('nac_endpoint', ep.id, ep.name) : el('span', { text: 'not registered' })],
      ['Owner', ep?.owner ? pill('user', ep.owner, nameOf(d, ep.owner)) : el('span', { text: dec.identity || '–' })],
      ['Port', el('span', { class: 'mono', text: [dec.client, dec.port].filter(Boolean).join(' · ') || '–' })],
      ['Scope', el('span', { text: dec.scope ? `${dec.scope} (${MODE_TEXT[dec.mode]})` : MODE_TEXT[dec.mode] || '–' })],
      ['Firewall', el('span', { text: dec.role ? `arrives in zone ${nameOf(d, d.roles.find(r => r.id === dec.role_id)?.zone)}${dec.method !== 'mab' && dec.identity ? ' · user rules for ' + dec.identity + ' apply' : ''}` : '–' })],
    ];
    if (dec.would_have) facts.push(['Enforce would', el('span', { text: dec.would_have })]);
    if (ep?.quarantined) facts.push(['Quarantine', el('span', { class: 'err', text: [ep.quarantine_reason || 'quarantined', ep.quarantined_by ? 'by ' + ep.quarantined_by : ''].filter(Boolean).join(' · ') })]);
    fill(sh.body,
      el('h3', { class: 'lab', text: 'Why this role' }), why.childNodes.length ? why : el('p', { class: 'subtle', text: dec.reason || 'No policy was evaluated (network access is off here).' }),
      el('h3', { class: 'lab', text: 'Endpoint' }), el('table', { class: 'cfg-table kv' }, el('tbody', {}, facts.map(([k, v]) => el('tr', {}, el('th', { text: k }), el('td', {}, v))))),
      el('h3', { class: 'lab', text: 'Last decisions' }),
      el('p', {}, el('a', { href: `#/live/logs?category=nac&q=src%3A${encodeURIComponent(s.request.mac)}`, text: 'Every decision for this endpoint in Logs' })));
  }

  // ---- Settings: scopes, methods, engine
  async function settingsPage(pane) {
    const [d, eres] = await Promise.all([load('scopes', 'settings', 'clients', 'zones', 'sites', 'roles', 'certs', 'cas'), api('GET', '/nac/engine')]);
    const eng = eres.ok ? eres.data : null;
    const setMode = async (sc, mode) => {
      const r = await api('PUT', `/nac-scopes/${sc.id}`, { ...sc, mode }, { 'If-Match': `"${sc.version}"` });
      if (!r.ok) return toast(problem(r, 'The mode could not be changed'), 'err');
      toast(mode === 'enforce' ? `${sc.name} is enforced: confirm the change within 60 s or it rolls back.` : `${sc.name} is ${MODE_TEXT[mode]} now.`);
      settingsPage(pane);
    };
    const target = sc => sc.applies === 'zone' ? nameOf(d, sc.zone) : sc.applies === 'ssid' ? sc.ssid : sc.applies === 'site' ? nameOf(d, sc.site)
      : nameOf(d, sc.client) + (sc.ports ? ' · ports ' + sc.ports : '');
    const scopes = d.scopes.length ? el('table', { class: 'cfg-table nac-scopes' },
      el('thead', {}, el('tr', {}, ['Scope', 'Kind', 'Mode', 'Applies to', 'Note'].map(t => el('th', { text: t })))),
      el('tbody', {}, d.scopes.map(sc => el('tr', {},
        el('td', {}, el('a', { href: `#/nac-scopes/${sc.id}`, text: sc.name })),
        el('td', { text: APPLIES[sc.applies] || sc.applies }),
        el('td', {}, el('div', { class: 'seg seg-sm', role: 'group', 'aria-label': 'Mode of ' + sc.name },
          MODES.map(([v, t]) => el('button', { type: 'button', 'aria-pressed': String(v === sc.mode), text: t,
            onclick: () => { if (v !== sc.mode) setMode(sc, v); } })))),
        el('td', { text: target(sc) }),
        el('td', { class: 'subtle', text: [sc.note, sc.monitor_until ? 'rollout until ' + new Date(sc.monitor_until).toLocaleDateString() : ''].filter(Boolean).join(' · ') || '–' })))))
      : Empty.node('nac.scopes', { compact: true, run: () => { location.hash = '#/nac-scopes/new'; } });
    const set = d.settings[0];
    const method = (on, title, text, warn) => el('li', { class: on ? 'on' : '' }, Sheet.icon(on ? 'circle-check' : 'circle-help'),
      el('div', {}, el('b', { text: title }), el('div', { class: 'subtle', text }), warn ? el('div', { class: 'nac-warn', text: warn }) : null),
      badge(on ? 'On' : 'Off', on ? 'success' : ''));
    const methods = set ? el('ul', { class: 'nac-methods' },
      method(set.eap_tls, 'EAP-TLS', 'certificates from a trusted authority · recommended'),
      method(set.mab, 'MAC authentication (MAB)', 'for printers, phones and IoT that cannot do 802.1X'),
      method(set.peap, 'PEAP-MSCHAPv2 (opt-in)', 'password logins against Active Directory',
        'MSCHAPv2 can be cracked offline if a client trusts the wrong server. Enable only for devices without certificates.'),
      method(set.ttls, 'EAP-TTLS', 'inner PAP for legacy directories'),
      el('li', {}, Sheet.icon('circle-x'), el('div', {}, el('b', { text: 'Unprotected methods' }), el('div', { class: 'subtle', text: 'PAP, CHAP, EAP-MD5 outside a tunnel' })), badge('Not offered')))
      : el('p', { class: 'subtle', text: 'Network access is not set up yet.' });
    const failText = { defaults: 'FreeRADIUS answers from its fallback table: quarantine, then each scope’s default role.', reject: 'Reject', no_answer: 'No answer: switches use their own default, such as a critical VLAN.' };
    const certName = id => d.certs.find(c => c.id === id);
    const engine = el('table', { class: 'cfg-table kv' }, el('tbody', {}, [
      ['Version', `${eng?.version || 'FreeRADIUS'} · built and shipped with Testudo`],
      ['Build', eng?.build === 'ok' ? 'the build shipped with Testudo' : eng?.build || '–'],
      ['State', eng?.state || '–'],
      ['High availability', eng?.ha_role === 'single' ? 'one node' : eng?.ha_role === 'active' ? 'Active on this node · answers on the shared address' : 'Standby on this node · follows the firewall HA role'],
      ['If Testudo cannot decide', failText[set?.fail_mode || 'defaults']],
      ['Hardening', 'Message-Authenticator required · Proxy-State limited · RadSec on 2083/TCP for clients that use it'],
      ['Certificates', set?.server_certificate ? `${certName(set.server_certificate)?.name || 'server certificate'}${certName(set.server_certificate)?.not_after ? ' · expires ' + new Date(certName(set.server_certificate).not_after).toLocaleDateString() : ''}` : 'no server certificate yet'],
      ['Trusted for clients', (set?.trusted_cas || []).map(id => nameOf(d, id)).join(', ') || '–'],
    ].map(([k, v]) => el('tr', {}, el('th', { text: k }), el('td', { class: k === 'Build' && eng?.build !== 'ok' ? 'err' : '', text: v })))));
    const findings = (eng?.findings || []).map(f => el('div', { class: 'banner banner-warning' }, Sheet.icon('triangle-alert'), el('div', { text: f.message })));
    page(pane, [el('button', { type: 'button', class: 'btn btn-primary', text: 'Set up network access', onclick: () => networkAccess() })],
      await impactBanner(), ...findings,
      card('Where network access applies', 'Off: no checks, the firewall still applies · Monitor: allow and record what would happen · Enforce: policies, registration and quarantine',
        scopes, el('div', { class: 'nac-bar' }, el('a', { class: 'btn', href: '#/nac-scopes/new', text: 'Add scope' }))),
      el('div', { class: 'nac-grid' },
        card('Methods', 'what switches and access points may use', methods,
          el('div', { class: 'nac-bar' }, set ? el('a', { class: 'btn', href: `#/nac-settings/${set.id}`, text: 'Edit settings' })
            : el('button', { type: 'button', class: 'btn btn-primary', text: 'Set up network access', onclick: () => networkAccess() }))),
        card('Engine', 'FreeRADIUS, managed by Testudo', engine)));
  }

  // ---- Cross-links: network devices, ports, users, hosts

  // portKey reduces a port name to what vendors agree on: Gi1/0/13,
  // GigabitEthernet1/0/13 and 1/0/13 all end in "1/0/13".
  const portKey = n => (String(n || '').match(/(\d+(?:[/:.]\d+)*)$/) || [, String(n || '').toLowerCase()])[1];
  let cache = null;
  async function sessionsAndClients() {
    if (cache && Date.now() - cache.at < 5000) return cache;
    const [s, c, nd] = await Promise.all([api('GET', '/nac/sessions'), api('GET', '/radius-clients'), api('GET', '/network-devices')]);
    cache = { at: Date.now(), ok: s.ok, sessions: arr(s), clients: arr(c), devices: arr(nd) };
    return cache;
  }
  // forDevice is a switch's network access: its RADIUS client (by the
  // network device it names, else by its management address), its
  // sessions, and the session on each port.
  async function forDevice(dev) {
    const d = await sessionsAndClients();
    const nd = d.devices.find(n => n.match === dev.id || n.address === dev.address);
    const client = d.clients.find(c => (nd && c.device === nd.id) || (c.addresses || []).includes(dev.address));
    const sessions = client ? d.sessions.filter(s => s.decision.client === client.name) : [];
    const onPort = p => sessions.find(s => s.decision.port && (s.decision.port === p.name || s.decision.port === p.alias || portKey(s.decision.port) === portKey(p.name)));
    return { client, sessions, onPort };
  }
  // deviceCard is the Network access card of a network device's overview.
  function deviceCard(na) {
    if (!na.client) {
      return card('Network access', 'not a RADIUS client', el('p', { class: 'subtle', text: 'This device does not ask Testudo who may join. Add it as a RADIUS client, or run Set up network access.' }),
        el('div', { class: 'nac-bar' }, el('a', { class: 'btn', href: '#/radius-clients/new', text: 'Add as RADIUS client' })));
    }
    const by = {};
    for (const s of na.sessions) by[s.decision.role || 'no role'] = (by[s.decision.role || 'no role'] || 0) + 1;
    return card('Network access', 'RADIUS client ' + na.client.name,
      el('table', { class: 'cfg-table kv' }, el('tbody', {}, [
        ['RADIUS client', pill('radius_client', na.client.id, na.client.name)],
        ['Changes of authorization', el('span', { text: na.client.coa ? 'on, port ' + (na.client.coa_port || 3799) : 'off' })],
        ['Sessions', el('span', { text: na.sessions.length ? Object.entries(by).map(([r, n]) => `${n} ${r}`).join(' · ') : 'none on this node' })],
      ].map(([k, v]) => el('tr', {}, el('th', { text: k }), el('td', {}, v))))),
      el('div', { class: 'nac-bar' }, el('a', { href: '#/live/nac-sessions', text: 'All sessions' })));
  }
  // portBlock is a port's current session, with what the console can do.
  function portBlock(na, p) {
    if (!na.client) return null;
    const s = na.onPort(p);
    const head = el('h3', { text: 'Network access' });
    if (!s) return el('div', {}, head, el('p', { class: 'subtle', text: 'No session on this port.' }));
    const dec = s.decision;
    const coa = how => e => Feedback.busy(e.currentTarget, async () => {
      const r = await api('POST', `/nac/sessions/${encodeURIComponent(s.request.mac)}/${how}`);
      if (!r.ok) return toast(problem(r, 'The switch could not be asked'), 'err');
      toast(r.data?.ack ? (how === 'disconnect' ? 'The session ended.' : 'The port authenticates again.') : `The switch did not take it: ${r.data?.error || 'no reason given'}`, r.data?.ack ? '' : 'err');
    });
    return el('div', {}, head,
      el('div', { class: 'row nac-port' }, dec.role ? roleBadge(dec.role) : badge(MODE_TEXT[dec.mode] || 'Allowed'), modeBadge(dec.mode),
        el('a', { href: '#/live/nac-sessions?mac=' + encodeURIComponent(s.request.mac), text: (dec.identity || s.request.mac) + ' · ' + (METHOD[dec.method] || dec.method) })),
      el('div', { class: 'row nac-port' },
        el('button', { type: 'button', class: 'btn btn-sm', onclick: coa('reauthenticate') }, Sheet.icon('refresh-cw'), el('span', { text: 'Re-authenticate' })),
        el('button', { type: 'button', class: 'btn btn-sm', onclick: coa('disconnect') }, Sheet.icon('circle-x'), el('span', { text: 'Disconnect' }))));
  }
  // roleColour gives each role a colour of the chart palette, the built-in
  // ones the danger and info tones: for the FrontPanel's Colour by.
  function roleColour(na) {
    const names = [...new Set(na.sessions.map(s => s.decision.role).filter(Boolean))].sort();
    const cls = role => role === 'Quarantine' ? 'ar-quarantine' : role === 'Registration' ? 'ar-registration' : 'vl-' + ((names.indexOf(role) % 8) + 1) + ' ar-role';
    return { of: p => { const s = na.onPort(p); return s?.decision.role ? { cls: cls(s.decision.role), label: s.decision.role } : null; },
      legend: names.map(n => [cls(n), n]) };
  }
  // userSessions are a user's network access sessions (the Access tab).
  async function userSessions(username) {
    const d = await sessionsAndClients();
    const mine = d.sessions.filter(s => (s.decision.identity || '').split('@')[0].toLowerCase() === String(username).toLowerCase());
    if (!mine.length) return null;
    return card('Network access', 'switch ports and Wi-Fi networks this user is on', el('ul', { class: 'nac-roles' }, mine.map(s =>
      el('li', {}, el('div', {}, el('a', { href: '#/live/nac-sessions?mac=' + encodeURIComponent(s.request.mac), text: `${s.decision.client} · ${s.decision.port || s.decision.ssid || ''}` }),
        el('div', { class: 'subtle', text: `${METHOD[s.decision.method] || s.decision.method} · ${s.request.mac}` })), s.decision.role ? roleBadge(s.decision.role) : null))));
  }
  // endpointFor is the endpoint of a MAC (a host's), if any.
  async function endpointFor(mac) {
    if (!mac) return null;
    const r = await api('GET', '/nac-endpoints');
    return arr(r).find(e => e.mac.toLowerCase() === String(mac).toLowerCase()) || null;
  }

  const views = { 'nac-policies': policiesPage, 'nac-sessions': sessionsPage, 'nac-settings': settingsPage };
  document.addEventListener('testudo:pane', e => {
    const draw = views[e.detail];
    if (!draw) return;
    const pane = document.querySelector(`.pane[data-pane="${e.detail}"]`);
    if (pane) {
      const stop = Feedback.later(pane);
      draw(pane).finally(() => {
        stop();
        placeBar(e.detail);
        // The overview's "Set up network access" leads here with ?wizard=1.
        if (new URLSearchParams(location.hash.split('?')[1] || '').get('wizard') === '1') {
          history.replaceState(null, '', location.hash.replace(/[?&]wizard=1/, ''));
          networkAccess();
        }
      });
    }
  });
  // tabsFor are the extra tabs of an object's sheet: a host's and an
  // endpoint's Network access (its endpoint, its session, Quarantine).
  function tabsFor(kind, obj) {
    if (kind !== 'host' && kind !== 'nac_endpoint') return {};
    const mac = (obj.mac || '').toLowerCase();
    if (!mac) return {};
    return { 'Network access': async () => {
      const d = await sessionsAndClients();
      const s = d.sessions.find(x => x.request.mac === mac);
      const ep = kind === 'nac_endpoint' ? obj : await endpointFor(mac);
      const rows = [
        ['Endpoint', ep ? pill('nac_endpoint', ep.id, ep.name) : el('span', { text: 'not registered' })],
        ['State', el('span', { class: ep?.quarantined ? 'err' : '', text: ep?.quarantined ? 'in quarantine' + (ep.quarantine_reason ? ': ' + ep.quarantine_reason : '') : ep?.registered_at ? 'registered' : 'unknown' })],
        ['Session', s ? el('a', { href: '#/live/nac-sessions?mac=' + encodeURIComponent(mac), text: `${s.decision.client} · ${s.decision.port || s.decision.ssid || ''} · ${s.decision.role || MODE_TEXT[s.decision.mode]}` }) : el('span', { text: 'none on this node' })],
      ];
      if (ep?.cert_serial) rows.push(['Certificate', el('span', { class: 'mono', text: ep.cert_serial })]);
      // Enrolment: a one-time code for EST, shown once; revoking the bound
      // certificate refuses it at once.
      const out = el('div', { class: 'nac-enrol' });
      const enrol = ep ? el('button', { type: 'button', class: 'btn btn-sm', onclick: e => Feedback.busy(e.currentTarget, async () => {
        const r = await api('POST', '/nac/enrolment-codes', { endpoint: ep.id });
        if (!r.ok) return toast(problem(r, 'No code could be made'), 'err');
        fill(out, el('div', { class: 'banner banner-info' }, Sheet.icon('key-round'), el('div', {},
          el('div', { text: 'Enrolment code, shown once: ' }), el('code', { class: 'mono', text: r.data.code }),
          el('div', { class: 'subtle', text: `The device enrols over EST at ${location.origin}${r.data.est} with this code as the password, or over SCEP at ${location.origin}${r.data.scep} with it as the challenge password, until ${new Date(r.data.expires).toLocaleString()}. Its key stays on the device.` }))));
      }) }, Sheet.icon('key-round'), el('span', { text: 'Enrol a certificate' })) : null;
      const revoke = ep?.cert_serial ? el('button', { type: 'button', class: 'btn btn-sm', onclick: e => Feedback.busy(e.currentTarget, async () => {
        const r = await api('POST', `/nac/certificates/${encodeURIComponent(ep.cert_serial)}/revoke`, { reason: 'revoked in the console' });
        if (!r.ok) return toast(problem(r, 'The certificate could not be revoked'), 'err');
        toast(`Certificate ${ep.cert_serial} is revoked: it is refused from now on.`);
      }) }, Sheet.icon('circle-x'), el('span', { text: 'Revoke certificate' })) : null;
      return el('div', { class: 'nac-page' }, el('table', { class: 'cfg-table kv' }, el('tbody', {}, rows.map(([k, v]) => el('tr', {}, el('th', { text: k }), el('td', {}, v))))),
        el('div', { class: 'row nac-port' }, enrol, revoke), out,
        el('p', {}, el('a', { href: `#/live/logs?category=nac&q=src%3A${encodeURIComponent(mac)}`, text: 'Every decision for this MAC in Logs' })));
    } };
  }
  return { sentence, conditions, roleSummary, forDevice, deviceCard, portBlock, roleColour, userSessions, endpointFor, tabsFor };
})();
