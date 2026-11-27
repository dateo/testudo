// The rule base (ADR P4 in docs/design/policy): one table of the model's
// filter rules, in sections by their From and To zones ("This firewall" is
// a zone like any other), in their order, with what each one matches (zones,
// interfaces, addresses, locations as pills), what it matched lately, and
// what is odd about it (never matched, disabled, behind a broader rule).
// A segmented filter (All traffic, Through, To this firewall, From this
// firewall) narrows the one table; it is kept in the address. Rows are
// dragged to change the order; the new order is one change. The policy
// lookup answers which rule a connection meets.
// It uses config.js's helpers (el, fill, api, S, can, toast, pill, ...).

const ruleSamples = {}; // rule id -> recent packet counts, newest last

// modeLine says how the firewall runs, in the rule table's header: the
// default action, whether the kernel holds the model, and why not. It
// follows the live snapshot while the table is on the page.
// A firewall rule's sides (docs/design/adr-rollout.md, D6): lists of
// entries, an object as { ref } and a typed value as { literal }.
const refsOf = list => (list || []).filter(m => !m?.negate).map(m => typeof m === 'string' ? m : m?.ref).filter(Boolean);
const litsOf = list => (list || []).filter(m => !m?.negate).map(m => typeof m === 'string' ? '' : m?.literal).filter(Boolean);

function modeLine() {
  const line = el('div', { class: 'rule-mode', role: 'status', 'aria-live': 'polite' });
  const badge = (cls, icon, text) => el('span', { class: 'badge ' + cls }, Sheet.icon(icon), text);
  const paint = p => {
    if (!p) return fill(line, badge('', 'clock', 'Waiting for the firewall state'));
    const bits = [
      !p.has_policy ? badge('badge-warning', 'triangle-alert', 'No default rules: traffic no rule decides is allowed')
        : badge(p.enforce ? 'badge-info' : '', p.enforce ? 'ban' : 'circle-check-big', p.enforce ? 'Default: Block' : 'Default: Allow'),
      el('span', { class: 'subtle', text: `${p.rule_count} ${p.rule_count === 1 ? 'rule' : 'rules'}` }),
      p.in_sync ? stateBadge('applied') : badge('badge-warning', 'clock', 'Pending: applying the rules again'),
      p.writes_allowed ? null : el('a', { class: 'badge', href: '#/live/settings' }, Sheet.icon('info'), 'Changes are off on this node'),
    ];
    // A condition that lasts is a banner: what, what it means, the detail.
    const err = p.error ? el('div', { class: 'banner banner-danger' }, Sheet.icon('circle-x'),
      el('div', {}, el('b', { text: 'The rules are not applied on this node. ' }), 'The last applied rules stay active. ',
        el('span', { class: 'subtle', text: 'Engine: ' }), el('span', { class: 'mono', translate: 'no', text: p.error }))) : null;
    fill(line, el('div', { class: 'row' }, bits), err);
  };
  paint(window.Testudo.liveState()?.firewall_policy);
  const off = window.Testudo.onLive(snap => { if (!line.isConnected) return off(); paint(snap.firewall_policy); });
  return line;
}

// endsBadge marks a temporary rule (ADR O7): when it ends, or that it
// ended and stays here until deleted or extended.
function endsBadge(r) {
  if (!r.ends_at) return null;
  const end = new Date(r.ends_at);
  if (end <= new Date()) return el('span', { class: 'badge rule-ends', text: 'Ended' });
  return el('span', { class: 'badge badge-info rule-ends', text: 'Ends ' + end.toLocaleString([], { weekday: 'short', hour: '2-digit', minute: '2-digit', hourCycle: 'h23' }) });
}

async function ruleTable(form) {
  const main = $('#cfg-main');
  const g = gen;
  const qs0 = hashParts().query;
  const view = qs0.get('view') || 'pairs';
  const traffic = ['through', 'to', 'from'].includes(qs0.get('traffic')) ? qs0.get('traffic') : 'all';
  // Opened again, the rule base keeps what it shows until the answer is
  // there; opened fresh, a skeleton after 300 ms.
  const shown = main.querySelector('.rule-table');
  const stop = shown ? Feedback.updating(shown) : Feedback.later(main, 10);
  const [rules, zones, aliases, nats, rt, rbRes, pols, hosts, hostGroups, svcs, svcGroups, ifaces, tunnels, regions] = await Promise.all([api('GET', '/filter-rules'), api('GET', '/zones'),
    api('GET', '/aliases'), api('GET', '/nat-rules'), api('GET', '/runtime'), api('GET', '/rulebase'), api('GET', '/firewall-policies'),
    api('GET', '/hosts'), api('GET', '/host-groups'), api('GET', '/services'), api('GET', '/service-groups'),
    api('GET', '/interfaces'), api('GET', '/wg-tunnels'), api('GET', '/geo-regions')]);
  // Users, groups and devices, for the From column and the user filter.
  const idData = window.IdentityViews ? await window.IdentityViews.load() : null;
  stop();
  if (g !== gen) return;
  const zoneName = Object.fromEntries((zones.data || []).map(z => [z.id, z.name]));
  const zoneOf = Object.fromEntries((zones.data || []).map(z => [z.id, z]));
  zoneName[THIS_FIREWALL] = 'This firewall';
  const alias = Object.fromEntries((aliases.data || []).map(a => [a.id, a]));
  const ifOf = {};
  for (const [kind, res] of [['interface', ifaces], ['wg_tunnel', tunnels]]) for (const o of res.data || []) ifOf[o.id] = { kind, o };
  const regionOf = Object.fromEntries((regions.data || []).map(r => [r.id, r]));
  const countryName = (() => { try { const d = new Intl.DisplayNames(['en'], { type: 'region' }); return c => { try { return d.of(c.toUpperCase()); } catch { return c; } }; } catch { return c => c; } })();
  // What a rule references by ID: aliases, hosts, services and their
  // groups, each with its kind.
  const objs = {};
  for (const [kind, res] of [['alias', aliases], ['host', hosts], ['host_group', hostGroups], ['service', svcs], ['service_group', svcGroups]]) {
    for (const o of res.data || []) objs[o.id] = { kind, o };
  }
  // The ports a service reference stands for, for the hover text.
  const portsOf = (id, seen = new Set()) => {
    const x = objs[id];
    if (!x || seen.has(id)) return [];
    seen.add(id);
    if (x.kind === 'service') return [`${x.o.protocol} ${(x.o.ports || []).join(', ') || x.o.icmp_type || ''}`.trim()];
    if (x.kind === 'service_group') return [...(x.o.members || []).flatMap(m => portsOf(m, seen)), ...(x.o.catalog || [])];
    if (x.kind === 'alias') return [`${x.o.entries?.join(', ') || ''}`];
    return [];
  };
  const counters = rt.data?.counters || {};
  for (const r of rules.data || []) {
    const c = counters[r.id];
    if (!c) continue;
    const s = (ruleSamples[r.id] ||= []);
    if (!s.length || s[s.length - 1] !== c.packets) s.push(c.packets);
    if (s.length > 24) s.shift();
  }
  const writable = can(form, 'write');
  // What the user may do with rules (whoami's may, ADR Z4): add needs
  // create, moving the order field's group, merging delete.
  const rights = rightsOf(form);
  const orderGroup = form.fields.find(f => f.name === 'sequence')?.perm_group || 'general';
  const mayCreate = !!rights.create, mayMove = (rights.update || []).includes(orderGroup), mayMerge = !!rights.delete;
  const list = [...(rules.data || [])].sort((a, b) => a.sequence - b.sequence);
  const kinds = r => trafficKind(r.from_zones, r.to_zones);

  // A cell shows at most five ObjectPills, then "+N more" (DataTable).
  const capped = (pills, all, n = 5) => pills.length <= n ? pills
    : [...pills.slice(0, n), el('span', { class: 'pill pill-more', title: all.join(', '), text: `+${pills.length - n} more` })];
  const literal = (icon, text) => el('span', { class: 'pill', title: text }, Sheet.icon(icon), el('span', { class: 't mono', translate: 'no', text }));
  const fwPill = () => el('span', { class: 'pill pill-fw', title: 'The firewall itself' }, Sheet.icon('shield'), el('span', { class: 't', text: 'This firewall' }));
  // One side of a rule (From or To) as pills: zones, interfaces, addresses
  // (objects and typed values, "not" dashed), locations (ISO code and
  // name; excluded ones dashed with "not").
  const sideOf = (r, which) => {
    const out = [], names = [];
    const add = (p, name) => { out.push(p); names.push(name); };
    for (const z of r[which + '_zones'] || []) {
      if (z === THIS_FIREWALL) add(fwPill(), 'This firewall');
      else add(pill('zone', z, zoneName[z]), zoneName[z] || z);
    }
    for (const i of r[which + '_interfaces'] || []) {
      const x = ifOf[i];
      const label = x ? (x.o.device && x.o.device !== x.o.name ? `${x.o.name} · ${x.o.device}` : x.o.name) : i.slice(0, 8);
      add(x ? pill(x.kind, i, label) : literal('ethernet-port', label), label);
    }
    for (const m of r[which + '_addresses'] || []) {
      const ref = typeof m === 'string' ? m : m?.ref;
      const p = ref ? pill(objs[ref]?.kind || 'alias', ref, objs[ref]?.o.name) : m?.literal ? literal('hash', m.literal) : null;
      if (!p) continue;
      const name = ref ? objs[ref]?.o.name || ref : m.literal;
      if (m?.negate) { p.classList.add('pill-neg'); p.title = 'not ' + name; }
      add(p, (m?.negate ? 'not ' : '') + name);
    }
    const loc = r[which + '_locations'];
    if (loc) {
      const neg = loc.mode === 'exclude';
      // Each location is an external data object: its PreviewCard opens on
      // hover and focus (ADR 0032, E8).
      const lp = (code, name, title, key) => {
        const p = el('span', { class: 'pill pill-loc' + (neg ? ' pill-neg' : ''), title: (neg ? 'not ' : '') + title, 'data-extkey': key, tabindex: '0' }, Sheet.icon('globe'),
          code ? el('span', { class: 'pill-code mono', text: code }) : null, el('span', { class: 't', text: name }));
        add(p, (neg ? 'not ' : '') + title);
      };
      for (const c of loc.countries || []) lp(c.toUpperCase(), countryName(c), countryName(c), 'country:' + c.toUpperCase());
      for (const id of loc.regions || []) lp('', 'Region ' + (regionOf[id]?.name || id.slice(0, 8)).toUpperCase(), 'region ' + (regionOf[id]?.name || id), 'region:' + id);
      for (const a of loc.asns || []) lp('', a, a, 'as:' + String(a).replace(/^AS/i, ''));
    }
    // Network kinds left out (ADR 0032, E10), whatever the mode.
    for (const k of loc?.exclude_network_kinds || []) {
      const p = el('span', { class: 'pill pill-loc pill-neg', title: `not ${k} networks` }, Sheet.icon('server'), el('span', { class: 't', text: `not ${k} networks` }));
      add(p, `not ${k} networks`);
    }
    if (which === 'from') for (const id of r.from_identities || []) {
      const p = idData ? window.IdentityViews.idPill(idData, id) : literal('users', id);
      add(p, idData?.byID.get(id)?.name || (id === 'any-signed-in' ? 'Any signed-in user' : id));
    }
    return out.length ? capped(out, names) : [el('span', { class: 'dim', text: 'Any' })];
  };
  // A rule's services by name (their ports on hover) and its own ports as
  // 443/TCP.
  const service = r => {
    const named = refsOf(r.services).map(id => el('span', { class: 'pill', title: portsOf(id).join('; ') }, Sheet.icon('plug'),
      el('span', { class: 't', text: objs[id]?.o.name || id.slice(0, 8) })));
    const own = litsOf(r.services);
    const proto = r.protocol === 'any' ? 'TCP·UDP' : String(r.protocol || '').toUpperCase();
    const ports = own.map(p => literal('plug', `${p}/${proto}`));
    if (!named.length && !ports.length) return [el('span', { class: r.protocol === 'any' ? 'dim' : 'mono', text: r.protocol === 'any' ? 'Any' : proto })];
    return capped([...named, ...ports], [...named.map(n => n.textContent), ...own], 3);
  };
  // A rule behind an earlier one that matches at least what it does: they
  // meet the same traffic (a chain in common), its zones hold the later
  // rule's, and it narrows nothing else.
  const within = (A, B) => !(A || []).length || ((B || []).length && B.every(z => A.includes(z)));
  const covers = (a, b) => a.enabled && kinds(a).some(k => kinds(b).includes(k))
    && within(a.from_zones, b.from_zones) && within(a.to_zones, b.to_zones)
    && (a.protocol === 'any' || a.protocol === b.protocol)
    && !(a.services || []).length && !(a.from_addresses || []).length && !(a.to_addresses || []).length
    && !(a.from_interfaces || []).length && !(a.to_interfaces || []).length && !a.from_locations && !a.to_locations
    && !(a.from_identities || []).length && !(a.states || []).length && !a.tunnel && !a.rate_limit;
  const shadowOf = r => list.find(a => a.sequence < r.sequence && a.id !== r.id && covers(a, r));
  // The destination NAT that leads to a rule's destination.
  const natTo = r => {
    const dests = new Set([...litsOf(r.to_addresses), ...refsOf(r.to_addresses).flatMap(id => alias[id]?.entries || objs[id]?.o.addresses || [])]);
    return (nats.data || []).find(n => n.enabled && n.type === 'dnat' && dests.has(n.translate_to));
  };
  const spark = id => {
    const s = ruleSamples[id] || [];
    if (s.length < 2) return '';
    const d = s.slice(1).map((v, i) => Math.max(0, v - s[i]));
    const top = Math.max(1, ...d);
    return d.map(v => '▁▂▃▄▅▆▇█'[Math.min(7, Math.floor(v / top * 7))]).join('');
  };

  const lookup = lookupBox(zones.data || []);
  // ---- selection, bulk edit, the filter and similar rules ----
  const picked = new Set();
  const bulkBar = el('div', { class: 'rule-bulk', role: 'toolbar', 'aria-label': 'Selected rules', hidden: true });
  const paintBulk = () => {
    bulkBar.hidden = !picked.size;
    if (!picked.size) return;
    const rs = list.filter(r => picked.has(r.id));
    const choose = (what, options, apply) => ev => popup(ev.currentTarget, options.map(([id, name]) => ({ label: name, run: () => bulkChange(rs, apply(id), `${what} ${name}`) })), { label: what });
    const svcOpts = Object.entries(objs).filter(([, x]) => x.kind === 'service' || x.kind === 'service_group').map(([id, x]) => [id, x.o.name]);
    const hostOpts = Object.entries(objs).filter(([, x]) => x.kind === 'host' || x.kind === 'host_group').map(([id, x]) => [id, x.o.name]);
    fill(bulkBar, el('strong', { text: `${rs.length} selected` }),
      el('button', { type: 'button', text: 'Add a service…', onclick: choose('add service', svcOpts, id => r => ({ ...r, services: refsOf(r.services).includes(id) ? r.services : [...(r.services || []), { ref: id }] })) }),
      el('button', { type: 'button', text: 'Add a destination…', onclick: choose('add destination', hostOpts, id => r => ({ ...r, to_addresses: refsOf(r.to_addresses).includes(id) ? r.to_addresses : [...(r.to_addresses || []), { ref: id }] })) }),
      el('button', { type: 'button', text: 'Replace a host group…', onclick: ev => {
        // Swap: every use of one host or group becomes another.
        const swap = (l, from, to) => (l || []).map(x => x?.ref === from ? { ...x, ref: to } : x);
        popup(ev.currentTarget, hostOpts.map(([from, fname]) => ({ label: `Replace ${fname}`, run: () => popup(ev.target, hostOpts.filter(([to]) => to !== from).map(([to, tname]) => ({
          label: `by ${tname}`, run: () => bulkChange(rs, r => ({ ...r, from_addresses: swap(r.from_addresses, from, to), to_addresses: swap(r.to_addresses, from, to) }), `replace ${fname} by ${tname}`) })), { label: 'By' }) })), { label: 'Replace' });
      } }),
      el('button', { type: 'button', text: 'Logging on', onclick: () => bulkChange(rs, r => ({ ...r, log: true }), 'logging on') }),
      el('button', { type: 'button', text: 'Logging off', onclick: () => bulkChange(rs, r => ({ ...r, log: false }), 'logging off') }),
      el('button', { type: 'button', text: 'Disable', onclick: () => bulkChange(rs, r => ({ ...r, enabled: false }), 'disable') }),
      el('button', { type: 'button', text: 'Enable', onclick: () => bulkChange(rs, r => ({ ...r, enabled: true }), 'enable') }),
      (() => {
        const tag = el('input', { class: 'rule-tag-input', placeholder: 'tag', 'aria-label': 'Purpose tag to add', size: 10 });
        return el('span', {}, tag, el('button', { type: 'button', text: 'Add tag', onclick: () => {
          const t = tag.value.trim();
          if (!/^[A-Za-z0-9][A-Za-z0-9._-]{0,62}$/.test(t)) return toast('A tag is letters, digits, dot, dash, underscore.', 'err');
          bulkChange(rs, r => ({ ...r, tags: [...new Set([...(r.tags || []), t])] }), `tag ${t}`);
        } }));
      })(),
      el('button', { type: 'button', class: 'link', text: 'Clear', onclick: () => { picked.clear(); for (const c of body.querySelectorAll('.rule-pick')) c.checked = false; paintBulk(); } }));
  };
  // dataCentres flags a rule that allows a country or region whose hosting
  // and cloud share is above 5 % (ADR 0032, E10), with the one-click
  // exclusion "Not from hosting networks". The shares come from the
  // preview cards' answers, asked once per key.
  const shares = new Map();
  const shareOf = key => {
    if (!shares.has(key)) shares.set(key, api('GET', `/extdata/${encodeURIComponent(key)}/preview`).then(r => r.ok ? r.data.hosting_share || 0 : 0));
    return shares.get(key);
  };
  async function dataCentres(r, row) {
    if (!r.enabled || r.action !== 'accept') return;
    for (const side of ['from', 'to']) {
      const loc = r[side + '_locations'];
      if (!loc || loc.mode === 'exclude' || (loc.exclude_network_kinds || []).includes('hosting')) continue;
      const keys = [...(loc.countries || []).map(c => 'country:' + c.toUpperCase()), ...(loc.regions || []).map(id => 'region:' + id)];
      if (!keys.length) continue;
      const share = Math.max(0, ...await Promise.all(keys.map(shareOf)));
      if (share <= 5) continue;
      const cell = row.querySelector('td:last-child .rule-pills');
      const fix = el('button', { type: 'button', class: 'flag warn', title: `Includes data centres: ${share.toFixed(0)} % of these addresses are hosting and cloud networks, servers anyone can rent. Leave them out of this rule.`,
        text: 'Includes data centres', onclick: () => bulkChange([r], x => ({ ...x, [side + '_locations']: { ...x[side + '_locations'],
          exclude_network_kinds: [...new Set([...(x[side + '_locations'].exclude_network_kinds || []), 'hosting', 'cloud'])] } }), 'not from hosting networks') });
      cell?.prepend(fix);
      return;
    }
  }
  // bulkChange applies one change to the selected rules: a change set with
  // every rule in it, its combined diff in the sheet, then Apply or Discard.
  async function bulkChange(rs, change, what) {
    const cs = await api('POST', '/changesets', { name: `${what} on ${rs.length} rules` });
    if (!cs.ok) return toast(problem(cs, 'The change could not be started'), 'err');
    for (const r of rs) {
      const res = await api('PUT', `/filter-rules/${r.id}?changeset=${cs.data.id}`, change(r), { 'If-Match': `"${r.version}"` });
      if (!res.ok) { await api('DELETE', '/changesets/' + cs.data.id); return toast(problem(res, `${r.name} could not be changed`), 'err'); }
    }
    reviewChange(cs.data.id, `${what}: ${rs.length} rules`);
  }
  const reviewChange = (id, title) => reviewChangeSet(id, title, () => ruleTable(form));
  // similar lists the rules that meet the same traffic and differ from r
  // in at most one part; when all differ in the same list, they can merge.
  const PARTS = ['from_zones', 'to_zones', 'from_interfaces', 'to_interfaces', 'from_locations', 'to_locations', 'protocol', 'from_addresses', 'to_addresses', 'services', 'states', 'action'];
  const LISTS = ['from_addresses', 'to_addresses', 'services'];
  const key = x => typeof x === 'object' && x ? JSON.stringify(x) : String(x);
  const norm = v => JSON.stringify(Array.isArray(v) ? v.map(key).sort() : v ?? '');
  function similar(r) {
    const near = list.filter(x => x.id !== r.id && norm(kinds(x)) === norm(kinds(r))).map(x => ({ x, diff: PARTS.filter(p => norm(x[p]) !== norm(r[p])) }))
      .filter(d => d.diff.length <= 1);
    // They merge when each is the same as r or differs in the same list.
    const ones = near.filter(d => d.diff.length === 1);
    const field = ones.length && ones.every(d => LISTS.includes(d.diff[0]) && d.diff[0] === ones[0].diff[0]) ? ones[0].diff[0] : null;
    const mergeable = near.length > 0 && (ones.length === 0 || field);
    const sh = Sheet.open({ label: `Rules like ${r.name}` });
    fill(sh.head, el('div', { class: 'sheet-title' }, el('h2', { text: `Rules like ${r.name}` })));
    fill(sh.body, near.length ? el('ul', { class: 'refs-list' }, near.map(d => el('li', {}, pill('filter_rule', d.x.id, d.x.name),
      d.diff.length ? ` differs in ${d.diff[0].replace(/_/g, ' ')}` : ' matches the same'))) : Empty.node('firewall.similar', { compact: true }),
      mergeable ? el('p', { class: 'dim', text: field ? `They differ only in ${field.replace(/_/g, ' ')}: one rule with all of them does the same.` : 'They do the same: one of them is enough.' }) : null);
    fill(sh.foot, mergeable && mayMerge ? el('button', { type: 'button', class: 'primary', text: `Merge into ${r.name}`, onclick: async () => {
      const cs = await api('POST', '/changesets', { name: `merge into ${r.name}` });
      if (!cs.ok) return toast(problem(cs, 'The change could not be started'), 'err');
      const all = [...(r[field] || []), ...near.flatMap(d => d.x[field] || [])];
      const merged = field ? { ...r, [field]: all.filter((x, i) => all.findIndex(y => key(y) === key(x)) === i) } : r;
      // One after the other: they go into one change set.
      const steps = [() => api('PUT', `/filter-rules/${r.id}?changeset=${cs.data.id}`, merged, { 'If-Match': `"${r.version}"` }),
        ...near.map(d => () => api('DELETE', `/filter-rules/${d.x.id}?changeset=${cs.data.id}`, undefined, { 'If-Match': `"${d.x.version}"` }))];
      let bad = null;
      for (const step of steps) { const res = await step(); if (!res.ok) { bad = res; break; } }
      if (bad) { await api('DELETE', '/changesets/' + cs.data.id); return toast(problem(bad, 'The rules were not merged'), 'err'); }
      reviewChange(cs.data.id, `merge ${near.length + 1} rules into ${r.name}`);
    } }) : null);
  }

  // ---- search: words match names, tags, tickets, zones, interfaces,
  // addresses, objects, countries and AS numbers; key:value terms become
  // chips (Country: Germany) ----
  const FILTER_KEYS = { user: 'User', country: 'Country', zone: 'Zone', interface: 'Interface', iface: 'Interface', as: 'AS', tag: 'Tag', ticket: 'Ticket', address: 'Address' };
  const filterBox = el('input', { type: 'search', class: 'rule-filter', placeholder: 'Search rules, objects, addresses, countries…', 'aria-label': 'Search the rules',
    value: qs0.get('q') || '', oninput: () => applyFilter() });
  const chips = el('span', { class: 'rule-chips' });
  const haystack = r => {
    const out = [r.name, r.ticket, ...(r.tags || [])];
    for (const w of ['from', 'to']) {
      for (const z of r[w + '_zones'] || []) out.push('zone:' + (zoneName[z] || z));
      for (const i of r[w + '_interfaces'] || []) { const x = ifOf[i]?.o; if (x) out.push('interface:' + x.name, 'interface:' + (x.device || '')); }
      for (const m of r[w + '_addresses'] || []) out.push('address:' + (m.literal || objs[m.ref]?.o.name || ''));
      const loc = r[w + '_locations'];
      for (const c of loc?.countries || []) out.push('country:' + c, 'country:' + countryName(c));
      for (const id of loc?.regions || []) out.push('country:' + (regionOf[id]?.name || ''), ...(regionOf[id]?.countries || []).flatMap(c => ['country:' + c, 'country:' + countryName(c)]));
      for (const a of loc?.asns || []) out.push('as:' + a);
    }
    for (const m of r.services || []) out.push(m.literal || objs[m.ref]?.o.name || '');
    for (const id of r.from_identities || []) out.push('identity:' + (idData?.byID.get(id)?.name || id));
    return out.filter(Boolean).map(x => String(x).toLowerCase());
  };
  const terms = () => (filterBox.value.match(/\w+:"[^"]+"|\S+/g) || []).map(t => t.replace(/"/g, '').toLowerCase());
  const matches = (r, ts) => ts.every(t => {
    const [k, v] = t.includes(':') ? t.split(/:(.*)/) : ['', t];
    const hay = haystack(r);
    if (k === 'tag') return (r.tags || []).some(x => x.toLowerCase() === v);
    if (k === 'ticket') return (r.ticket || '').toLowerCase().includes(v);
    if (k === 'iface') return hay.some(x => x.startsWith('interface:') && x.slice(10).includes(v));
    // A user falls under a rule directly, through a group, a device or any
    // signed-in user (ADR I5).
    if (k === 'user' && idData) {
      const us = idData.users.filter(u => [u.name, u.username].some(n => (n || '').toLowerCase().includes(v)));
      return us.some(u => window.IdentityViews.through(idData, r, u));
    }
    if (FILTER_KEYS[k]) return hay.some(x => x.startsWith(k + ':') && x.slice(k.length + 1).includes(v));
    return hay.some(x => x.replace(/^[a-z]+:/, '').includes(v) || x.includes(v));
  });
  const visible = r => (traffic === 'all' || kinds(r).includes(traffic)) && matches(r, terms());
  const applyFilter = () => {
    const ts = terms();
    const qs = hashParts().query;
    if (filterBox.value.trim()) qs.set('q', filterBox.value.trim()); else qs.delete('q');
    history.replaceState(null, '', '#/filter-rules' + (qs.toString() ? '?' + qs : ''));
    fill(chips, ts.filter(t => FILTER_KEYS[t.split(':')[0]] && t.split(':')[1]).map(t => {
      const [k, v] = t.split(/:(.*)/);
      const shownV = k === 'country' && v.length === 2 ? countryName(v) : v;
      return el('button', { type: 'button', class: 'chip', title: 'Remove the filter', onclick: () => {
        filterBox.value = (filterBox.value.match(/\w+:"[^"]+"|\S+/g) || []).filter(x => x.replace(/"/g, '').toLowerCase() !== t).join(' ');
        applyFilter();
      } }, el('b', { text: FILTER_KEYS[k] }), ' ' + shownV, Sheet.icon('x'));
    }));
    for (const row of body.querySelectorAll('.rule-row')) {
      const r = list.find(x => x.id === row.dataset.id);
      row.hidden = !visible(r);
    }
    // A section without a rule to show is left out, with its end row.
    for (const head of body.querySelectorAll('.rule-group[data-key]')) {
      const rows = body.querySelectorAll(`[data-section="${CSS.escape(head.dataset.key)}"]`);
      const any = [...rows].some(x => x.classList.contains('rule-row') && !x.hidden);
      head.hidden = !any;
      for (const x of rows) if (!x.classList.contains('rule-row')) x.hidden = !any;
    }
  };
  const rb = rbRes.ok ? rbRes.data : null;
  const policyID = (rb?.rows || []).find(x => x.owner.kind === 'firewall_policy' && x.owner.id)?.owner.id || (pols.data || [])[0]?.id || '';
  const policy = (pols.data || []).find(p => p.id === policyID) || (pols.data || [])[0];

  // ---- sections: one per pair of exact From and To zone sets, in the
  // order of their first rule (ADR P4) ----
  const zkey = l => [...(l || [])].sort().join(',');
  const secKey = r => zkey(r.from_zones) + '>' + zkey(r.to_zones);
  const sections = new Map();
  for (const r of list) {
    const k = secKey(r);
    if (!sections.has(k)) sections.set(k, { key: k, from: r.from_zones || [], to: r.to_zones || [], rules: [] });
    sections.get(k).rules.push(r);
  }
  const zlabel = l => (l || []).length ? l.map(z => zoneName[z] || z.slice(0, 8)).join(', ') : 'Any zone';
  const plain = e => !(e.button || e.ctrlKey || e.metaKey || e.shiftKey || e.altKey);
  const body = el('tbody');
  let dragged = null;
  const kindBadges = (from, to) => trafficKind(from, to).map(k => el('span', { class: 'badge rule-kind rule-kind-' + k, text: TRAFFIC_WORDS[k] }));
  const groupHead = sec => {
    const head = el('tr', { class: 'rule-group', 'data-key': sec.key, 'data-pair': `${zkey(sec.from)}|${zkey(sec.to)}` }, el('th', { colspan: 11 },
      el('span', { class: 'rule-pair', text: `${zlabel(sec.from)} › ${zlabel(sec.to)}` }),
      el('span', { class: 'muted', text: `${sec.rules.length} ${sec.rules.length === 1 ? 'rule' : 'rules'}` }),
      kindBadges(sec.from, sec.to),
      mayCreate ? el('button', { type: 'button', class: 'rule-add', onclick: () => draft({ from_zones: sec.from, to_zones: sec.to }, null, head, sec) }, 'Add rule here') : null));
    return head;
  };
  // Each section ends with what its traffic falls to when no rule took it.
  const fallsTo = sec => {
    const k = trafficKind(sec.from, sec.to);
    if (k.length === 1 && k[0] === 'from') return [rb?.policies?.output || 'accept', 'What the firewall sends is allowed unless a rule says otherwise'];
    if (policy?.default_deny) return ['drop', 'The firewall defaults block what no rule allows'];
    const own = sec.from.filter(z => z !== THIS_FIREWALL);
    if (own.length === 1 && zoneOf[own[0]]) return [zoneOf[own[0]].default_action, `The default action of zone ${zoneOf[own[0]].name}`];
    return ['', 'The default action of the zone the traffic comes from'];
  };
  const endRow = sec => {
    const [verdict, why] = fallsTo(sec);
    return el('tr', { class: 'rule-gen rule-default rule-end', 'data-section': sec.key },
      el('td', { class: 'grip' }), el('td', { class: 'mono dim', text: '·' }),
      el('td', {}, defaultsLink('Everything else')),
      el('td', { colspan: 3, class: 'dim', text: why }),
      el('td', {}, verdict ? verdictBadge(verdict) : el('span', { class: 'dim', text: 'per zone' })),
      el('td'), el('td'), el('td'),
      el('td', {}, el('span', { class: 'owner-default', text: 'Default' })));
  };
  const ruleRow = (r, sec) => {
    const hits = counters[r.id]?.packets;
    const shadow = r.enabled ? shadowOf(r) : null;
    const nat = natTo(r);
    const flags = [];
    if (!r.enabled) flags.push(stateBadge('disabled'));
    else if (hits === 0) flags.push(el('span', { class: 'flag warn', title: 'This rule has not matched since the counters began', text: 'Never matched' }));
    if (shadow) flags.push(el('span', { class: 'flag warn', title: `Rule ${shadow.name} before it matches all of this${secKey(shadow) !== secKey(r) ? ' (in another section)' : ''}`, text: `Behind ${shadow.name}` }));
    if (nat) flags.push(pill('nat_rule', nat.id, 'NAT ' + nat.name));
    // A rule of a policy set: the set is where it is changed.
    if (r.made_with?.kind === 'policy_set_instance') flags.push(pill('policy_set_instance', r.made_with.id, 'set ' + (r.labels?.policy_set || '')));
    else if (r.owner) flags.push(el('span', { class: 'rule-owner', text: 'Owned by ' + r.owner }));
    const row = el('tr', { class: 'rule-row' + (r.enabled ? '' : ' off'), 'data-id': r.id, 'data-section': sec?.key || '', draggable: mayMove ? 'true' : 'false' },
      el('td', { class: 'grip', title: mayMove ? 'Drag to move' : missing(form, 'update', orderGroup) }, mayMove ? [
        el('input', { type: 'checkbox', class: 'rule-pick', 'aria-label': `Select ${r.name}`, checked: picked.has(r.id),
          onchange: e => { e.target.checked ? picked.add(r.id) : picked.delete(r.id); paintBulk(); } }), '≡'] : ''),
      el('td', { class: 'mono', text: String(r.sequence) }),
      el('td', { title: r.ticket ? 'Ticket ' + r.ticket : null }, el('a', { href: `#/filter-rules/${r.id}`, text: r.name, onclick: e => {
        if (!plain(e)) return;
        e.preventDefault();
        openRule(r.id);
      } }), endsBadge(r), (r.tags || []).map(t => el('span', { class: 'rule-tag', text: t }))),
      el('td', { class: 'rule-side' }, el('div', { class: 'rule-pills' }, sideOf(r, 'from'))),
      el('td', { class: 'rule-side' }, el('div', { class: 'rule-pills' }, sideOf(r, 'to'))),
      el('td', {}, el('div', { class: 'rule-pills' }, service(r))),
      el('td', {}, verdictBadge(r.action)),
      el('td', { text: r.log ? 'log' : '' }),
      el('td', { class: 'mono num', text: hits == null ? '–' : hits.toLocaleString() }),
      el('td', { class: 'rule-spark mono', 'aria-hidden': 'true', text: spark(r.id) }),
      el('td', {}, el('div', { class: 'rule-pills' }, flags, mayCreate ? el('button', { type: 'button', class: 'rule-add', title: `Add a rule after ${r.name}`,
        onclick: () => draft({ from_zones: r.from_zones || [], to_zones: r.to_zones || [] }, r, row) }, '+ after') : null,
        el('button', { type: 'button', class: 'rule-add', title: `Rules like ${r.name}`, onclick: () => similar(r) }, 'Similar'))));
    dataCentres(r, row);
    if (mayMove) {
      row.addEventListener('dragstart', e => { dragged = r; e.dataTransfer.effectAllowed = 'move'; row.classList.add('dragging'); });
      row.addEventListener('dragend', () => row.classList.remove('dragging'));
      row.addEventListener('dragover', e => { e.preventDefault(); row.classList.add('drop-target'); });
      row.addEventListener('dragleave', () => row.classList.remove('drop-target'));
      row.addEventListener('drop', e => { e.preventDefault(); row.classList.remove('drop-target'); if (dragged && dragged.id !== r.id) moveRule(list, dragged, r, zlabel); });
    }
    return row;
  };

  // ---- what decides traffic besides the filter rules: the defaults and
  // what other objects add, from the rendered table (GET /rulebase) ----
  const PART = { established: 'Established and related', invalid: 'Invalid packets', loopback: 'Loopback', icmp: 'ICMP',
    management: 'Management ports', 'open-udp': 'Open UDP ports', 'syn-flood': 'SYN flood guard', timeouts: 'Connection timeouts',
    dnat: 'Translated by NAT', 'log-drops': 'Log what is dropped', offload: 'Fast path', 'anti-spoof': 'anti-spoofing',
    'intra-zone': 'inside the zone', default: 'zone default', 'syn proxy': 'SYN proxy', ike: 'IKE', esp: 'ESP', garden: 'walled garden' };
  const VERB = { queue: 'inspect', timeout: 'set timeout', offload: 'fast path', log: 'log' };
  const CHAIN_KIND = { input: 'to', forward: 'through', output: 'from' };
  const genName = x => {
    const o = x.owner;
    if (o.kind === 'firewall_policy') return PART[o.part] || o.part;
    const who = o.name || lc(S.byKind[o.kind]?.title || o.kind.replace(/_/g, ' '));
    return o.part ? `${who}: ${PART[o.part] || o.part}` : who;
  };
  const ownerPill = o => o.id ? pill(o.kind, o.id, o.name || o.id) : el('span', { class: 'pill', text: lc(S.byKind[o.kind]?.title || o.kind.replace(/_/g, ' ')) });
  const defaultsLink = text => policyID || writable ? el('a', { href: policyID ? '#/firewall-policies/' + policyID : '#/firewall-policies/new', text,
    onclick: e => { if (plain(e)) { e.preventDefault(); openDefaults(); } } }) : text;
  // The match of a line, without what the other columns say (the counter
  // and the verdict).
  const matchOf = x => x.text.replace(/\bcounter\b\s*/g, '').replace(/\s*\b(accept|drop|reject)$/, '')
    .replace(/\biifname @z_([\w.-]+?)_[0-9a-f]{6}\b/g, 'from zone $1').replace(/\boifname @z_([\w.-]+?)_[0-9a-f]{6}\b/g, 'to zone $1').trim() || 'everything';
  const genRow = x => {
    const def = x.owner.kind === 'firewall_policy';
    return el('tr', { class: 'rule-gen' + (def ? ' rule-default' : ''), 'data-owner': x.owner.id || x.owner.kind, 'data-kind': CHAIN_KIND[x.chain] || '' },
      el('td', { class: 'grip' }), el('td', { class: 'mono dim', text: '·' }),
      el('td', {}, def ? defaultsLink(genName(x)) : genName(x), ' ', el('span', { class: 'badge rule-kind rule-kind-' + CHAIN_KIND[x.chain], text: TRAFFIC_WORDS[CHAIN_KIND[x.chain]] || x.chain })),
      el('td', { colspan: 3, class: 'mono rule-match', title: x.text, text: matchOf(x) }),
      el('td', {}, verdictBadge(x.action, VERDICT[x.action] ? null : VERB[x.action] || x.action)),
      el('td', { text: x.action === 'log' ? 'log' : '' }),
      el('td', { class: 'mono num', text: x.packets == null ? '–' : x.packets.toLocaleString() }),
      el('td'),
      el('td', {}, def ? el('span', { class: 'owner-default', text: 'Default' }) : ownerPill(x.owner)));
  };
  const genWanted = x => traffic === 'all' || CHAIN_KIND[x.chain] === traffic;
  const genBefore = (rb?.rows || []).filter(x => x.place === 'before' && x.owner.kind !== 'filter_rule' && genWanted(x));
  const genAfter = (rb?.rows || []).filter(x => x.place === 'after' && x.owner.kind !== 'filter_rule' && genWanted(x));
  const note = el('tr', { class: 'rule-note' }, el('td', { colspan: 11 }, Sheet.icon('info'),
    ' One rule base. "This firewall" is a destination or source like any zone; order counts within each section and between sections that share a zone, and each section ends with what its traffic falls to.'));
  body.append(note);
  if (genBefore.length) {
    body.append(el('tr', { class: 'rule-group rule-group-gen' }, el('th', { colspan: 11 }, 'Before the rules',
      el('span', { class: 'muted', text: 'the firewall defaults and what other objects add' }))));
    for (const x of genBefore) body.append(genRow(x));
  }
  if (view === 'flat') {
    for (const r of list) if (traffic === 'all' || kinds(r).includes(traffic)) body.append(ruleRow(r, null));
  } else {
    for (const sec of sections.values()) {
      if (traffic !== 'all' && !trafficKind(sec.from, sec.to).includes(traffic)) continue;
      body.append(groupHead(sec));
      for (const r of sec.rules) body.append(ruleRow(r, sec));
      body.append(endRow(sec));
    }
  }
  if (genAfter.length) {
    body.append(el('tr', { class: 'rule-group rule-group-gen' }, el('th', { colspan: 11 }, 'After the rules',
      el('span', { class: 'muted', text: 'what zones and access grants decide when no rule did' }))));
    for (const x of genAfter) body.append(genRow(x));
  }
  const table = list.length || rb?.rows?.length ? el('table', { class: 'cfg-table rule-table' },
    el('thead', {}, el('tr', {}, ['', '#', 'Name', 'From', 'To', 'Service', 'Action', 'Log', 'Hits', 'Lately', 'Owner'].map(t => el('th', { text: t })))),
    body) : Empty.node('firewall.first');
  const rbNote = !rb ? el('p', { class: 'cfg-planned', text: problem(rbRes, 'The defaults and the rules other objects add could not be read') })
    : !rb.current ? el('p', { class: 'cfg-planned', text: 'The rules are not applied right now; hits of the defaults and generated rows come back once they are.' }) : null;

  // The zone matrix: for each pair of zones, how much new traffic passes.
  async function matrix() {
    const q = new URLSearchParams();
    if (rt.data?.node_id) q.set('node', rt.data.node_id);
    if (rt.data?.site_id) q.set('site', rt.data.site_id);
    const res = await api('GET', '/zone-matrix?' + q);
    if (!res.ok) return el('p', { class: 'err', text: problem(res, 'The zone matrix could not be worked out') });
    const zs = (zones.data || []).slice().sort((a, b) => a.name.localeCompare(b.name));
    const cell = {};
    for (const c of res.data.cells || []) cell[c.from + '|' + c.to] = c;
    const has = (l, z) => !(l || []).length || l.includes(z);
    const hitsOf = (from, to) => list.filter(r => r.enabled && (to ? kinds(r).includes('through') && has(r.to_zones, to) : kinds(r).includes('to'))
      && has((r.from_zones || []).filter(z => z !== THIS_FIREWALL), from)).reduce((n, r) => n + (counters[r.id]?.packets || 0), 0);
    const READ = { all: 'all', some: 'some', none: 'none' };
    const td = (from, to) => {
      const c = cell[from + '|' + to];
      if (!c) return el('td', { class: 'dim', text: '–' });
      const why = c.rule ? `rule ${c.rule.name} (${c.rule.action})` : c.default;
      const maybe = (c.maybe || []).map(m => `${m.rule.name} (${m.rule.action}) if ${m.if}`);
      const n = (c.maybe || []).length + (c.rule ? 1 : 0), hits = hitsOf(from, to);
      return el('td', { class: 'mx mx-' + c.reach, title: [why, ...maybe].join('\n') },
        el('button', { type: 'button', onclick: () => {
          const qs = hashParts().query;
          qs.set('view', 'pairs'); qs.set('pair', `${from}|${to || THIS_FIREWALL}`);
          history.replaceState(null, '', '#/filter-rules?' + qs);
          ruleTable(form);
        } }, el('strong', { text: READ[c.reach] }),
          el('span', { class: 'dim', text: ` ${n ? n + (n === 1 ? ' rule' : ' rules') : 'default'}${hits ? ' · ' + hits.toLocaleString() + ' hits' : ''}` })));
    };
    return el('div', { class: 'mx-wrap' }, el('table', { class: 'cfg-table mx-table' },
      el('thead', {}, el('tr', {}, el('th', { text: 'From › to' }), zs.map(z => el('th', { text: z.name })), el('th', { text: 'This firewall' }))),
      el('tbody', {}, zs.map(a => el('tr', {}, el('th', { text: a.name }), zs.map(b => td(a.id, b.id)), td(a.id, ''))))),
      el('p', { class: 'dim', text: 'New connections only. "some": rules accept or drop part of the traffic on conditions (ports, addresses, interfaces, locations, protocol). Hover a cell for the rules; click it for the zone pair.' }));
  }
  const setQuery = (k, v) => {
    const qs = hashParts().query;
    if (v) qs.set(k, v); else qs.delete(k);
    qs.delete('pair');
    history.replaceState(null, '', '#/filter-rules' + (qs.toString() ? '?' + qs : ''));
    ruleTable(form);
  };
  const segmented = (label, items, cur, onPick) => el('div', { class: 'seg', role: 'group', 'aria-label': label },
    items.map(([v, text]) => el('button', { type: 'button', class: v === cur ? 'active' : '', 'aria-pressed': v === cur ? 'true' : 'false', text, onclick: () => onPick(v) })));
  const trafficSeg = segmented('Traffic', [['all', 'All traffic'], ['through', 'Through'], ['to', 'To this firewall'], ['from', 'From this firewall']], traffic,
    v => setQuery('traffic', v === 'all' ? '' : v));
  const views = segmented('View', [['pairs', 'By zone pair'], ['flat', 'In order'], ['matrix', 'Zone matrix']], view, v => setQuery('view', v === 'pairs' ? '' : v));

  // openDefaults opens the firewall defaults (default action, established,
  // invalid, ICMP, management ports, timeouts, offload, hardening) in the
  // side sheet.
  async function openDefaults() {
    const f = S.byKind.firewall_policy;
    if (!f) return;
    const res = policyID ? await api('GET', '/firewall-policies/' + policyID) : null;
    if (res && !res.ok) return toast(problem(res, 'The firewall defaults could not be opened'), 'err');
    const sh = Sheet.open({ label: 'Firewall defaults', onClose: () => { S.dirty = null; }, dirty: () => S.dirty?.() });
    editView(f, res?.data || null, null, { sheet: sh, title: 'Firewall defaults', close: () => Sheet.close(), closeNow: () => Sheet.closeNow(), reload: () => ruleTable(form) });
  }

  // ---- the rule open in the side sheet, and a new rule at its place ----
  const layout = el('div', { class: 'pd' }, view === 'matrix' ? await matrix() : table);
  let draftRow = null;
  const setOpen = id => {
    const [path, search = ''] = location.hash.split('?');
    const q = new URLSearchParams(search);
    if (id) q.set('open', id); else q.delete('open');
    const next = path + (q.toString() ? '?' + q : '');
    if (next !== location.hash) history[id ? 'pushState' : 'replaceState'](null, '', next);
  };
  // closed tidies up after the sheet has gone: the draft's place, the
  // open row, the address.
  function closed() {
    draftRow?.remove();
    draftRow = null;
    for (const x of body.querySelectorAll('.rule-row.open')) x.classList.remove('open');
    S.editing = null;
    S.dirty = null;
    setOpen('');
  }
  function closePanel() { if (Sheet.isOpen()) Sheet.closeNow(); else closed(); }
  const rowOf = id => body.querySelector(`.rule-row[data-id="${id}"]`);
  // sheet opens the side sheet for a rule or a draft; j and k step through
  // the rules in table order.
  const sheet = (label, id) => Sheet.open({ label, onClose: closed, dirty: () => S.dirty?.(),
    kind: 'Firewall rule', icon: 'shield', pageHref: id ? `#/filter-rules/${id}` : null,
    position: id && list.some(r => r.id === id) ? { index: list.findIndex(r => r.id === id) + 1, total: list.length } : null,
    back: id ? rowOf(id)?.querySelector('a, button') || rowOf(id) : null,
    step: id ? d => { const i = list.findIndex(r => r.id === id); const n = list[i + d]; if (n) openRule(n.id); } : null });
  async function openRule(id) {
    if (!id) return closePanel();
    const res = await api('GET', '/filter-rules/' + id);
    if (!res.ok) { toast(problem(res, 'The rule could not be opened'), 'err'); return closePanel(); }
    draftRow?.remove();
    draftRow = null;
    for (const x of body.querySelectorAll('.rule-row')) x.classList.toggle('open', x.dataset.id === id);
    setOpen(id);
    const sh = sheet(`Rule ${res.data.name}`, id);
    await editView(form, res.data, null, { sheet: sh, close: () => Sheet.close(), closeNow: () => Sheet.closeNow(), reload: () => ruleTable(form) });
    // A rule's own ports can become a service others reuse.
    if (mayCreate && litsOf(res.data.services).length) {
      sh.foot.append(el('button', { type: 'button', text: 'Convert ports to a service', title: 'Make a service of these ports and use it in this rule',
        onclick: () => convertPorts(res.data, () => ruleTable(form)) }));
    }
  }

  // draft opens a new rule's form for a place in the order: at the top of
  // a section, after a rule, or at the end. A row in the table marks the
  // place; the form says where it lands in its section and what it would
  // shadow or be shadowed by, while it is filled in. Applying inserts it
  // there in one change, renumbering only what has no room.
  function draft(pair, after, anchorRow, sec) {
    closePanel();
    const at = after ? list.findIndex(r => r.id === after.id) + 1 : sec ? list.findIndex(r => r.id === sec.rules[0]?.id) : list.length;
    const pos = at < 0 ? list.length : at;
    draftRow = el('tr', { class: 'rule-draft' }, el('td', { colspan: 11 }, 'The new rule lands here'));
    if (anchorRow) anchorRow.after(draftRow); else body.append(draftRow);
    draftRow.scrollIntoView({ block: 'nearest' });
    const preview = el('div', { class: 'rule-preview', role: 'status', 'aria-live': 'polite' });
    const where = rule => {
      const order = [...list.slice(0, pos), rule, ...list.slice(pos)];
      const i = order.indexOf(rule);
      const mine = order.filter(x => secKey(x) === secKey(rule));
      const j = mine.indexOf(rule);
      const before = mine[j - 1], next = mine[j + 1];
      const out = [el('p', {}, `Lands at place ${j + 1} of ${mine.length} in ${zlabel(rule.from_zones)} › ${zlabel(rule.to_zones)}`,
        before ? [', after ', pill('filter_rule', before.id, before.name)] : ', first', next ? [', before ', pill('filter_rule', next.id, next.name)] : '', '.')];
      const hidden = order.slice(0, i).find(a => a.enabled && covers(a, rule));
      if (hidden) out.push(el('div', { class: 'banner banner-warning' }, Sheet.icon('triangle-alert'), el('div', {}, pill('filter_rule', hidden.id, hidden.name), ' before it matches all of this: the new rule would never match.')));
      const takes = rule.enabled ? order.slice(i + 1).filter(b => covers(rule, b)) : [];
      if (takes.length) out.push(el('p', { class: 'warn' }, 'It matches all of what ', takes.map((b, k) => [k ? ', ' : '', pill('filter_rule', b.id, b.name)]),
        ` ${takes.length === 1 ? 'does' : 'do'} after it; ${takes.length === 1 ? 'that rule' : 'those'} would never match again.`));
      return out;
    };
    const save = async b => {
      const rule = { ...b, id: b.id || uuid() };
      const nums = placeAt(list, pos, rule);
      const cs = S.draft ? { ok: true, data: { id: S.draft }, kept: true } : await api('POST', '/changesets', { name: `add rule ${rule.name || ''}`.trim() });
      if (!cs.ok) { toast(problem(cs, 'The change could not be started'), 'err'); return null; }
      const undo = async msg => { if (!cs.kept) await api('DELETE', '/changesets/' + cs.data.id); toast(msg, 'err'); return null; };
      for (const [r, seq] of nums) {
        const res = r === rule ? await api('POST', `/filter-rules?changeset=${cs.data.id}`, { ...rule, sequence: seq })
          : await api('PUT', `/filter-rules/${r.id}?changeset=${cs.data.id}`, { ...r, sequence: seq }, { 'If-Match': `"${r.version}"` });
        if (!res.ok) return undo(problem(res, r === rule ? 'The rule was not added' : `${r.name} could not be moved down`));
      }
      if (cs.kept) { toast('Added to the change set.'); refreshDrafts(); return rule; }
      const ap = await api('POST', '/apply', { changesets: [cs.data.id], note: `add rule ${rule.name || ''}` });
      if (!ap.ok) return undo(problem(ap, 'The rule was not applied'));
      afterWrite(ap);
      toast(`Rule ${rule.name} added${keep()}`);
      return rule;
    };
    const sh = sheet('New rule');
    editView(form, null, null, {
      sheet: sh, title: 'New rule', prefill: { action: 'accept', protocol: 'any', ...pair }, save,
      close: () => Sheet.close(), closeNow: () => Sheet.closeNow(), reload: () => ruleTable(form),
      onForm: (f, node) => {
        node.prepend(preview);
        const paint = () => { let b = {}; try { b = f.collect(); } catch { /* half typed */ } fill(preview, where({ ...pair, enabled: true, ...b })); };
        node.addEventListener('input', paint);
        node.addEventListener('change', paint);
        paint();
      },
    });
  }

  fill(main,
    el('header', {}, el('h2', { text: 'Rules' }), views,
      el('button', { type: 'button', text: 'Settings', title: 'The firewall defaults: default action, established and invalid, ICMP, management ports, timeouts, fast path, hardening', onclick: openDefaults }),
      wizardButtons('filter_rule', mayCreate),
      !mayCreate ? el('button', { type: 'button', class: 'primary', 'aria-disabled': 'true', title: missing(form, 'create'), text: 'New rule' }) : el('button', { type: 'button', class: 'primary', text: 'New rule',
        // A rule made from here lands last; the table's own buttons place
        // one elsewhere.
        onclick: () => draft({ from_zones: [], to_zones: [] }, list[list.length - 1] || null, body.querySelector('.rule-row:last-of-type')) })),
    modeLine(), lookup, el('div', { class: 'rule-tools' }, filterBox, trafficSeg, chips, bulkBar), rbNote, layout);
  applyFilter();
  // Back and forward between views of the table draw it again; within one
  // view they only open or close a rule.
  S.list = { plural: form.plural, open: openRule, el: layout, shows: search => { const q = new URLSearchParams(search); return (q.get('view') || 'pairs') === view && (q.get('traffic') || 'all') === traffic && !q.get('pair'); } };
  // From the matrix: the zone pair it was asked about.
  const pairQ = qs0.get('pair');
  const at = pairQ && body.querySelector(`.rule-group[data-pair="${CSS.escape(pairQ)}"]`);
  if (at) { at.classList.add('hit'); at.scrollIntoView({ block: 'start' }); }
  // A rule asked for from elsewhere (Block from a live row) is drafted at
  // the top of the rule base, to review before it is applied.
  if (S.pendingDraft && mayCreate) {
    const p = S.pendingDraft;
    S.pendingDraft = null;
    return draft(p, null, body.querySelector('.rule-note'), { rules: list.slice(0, 1) });
  }
  const want = qs0.get('open');
  if (want) openRule(want);
}

// placeAt numbers a rule put at index pos of the ordered list: between
// its neighbours when there is room, else the whole list ten apart. It
// answers the rules whose number changes, with their new number.
function placeAt(list, pos, rule) {
  const prev = list[pos - 1]?.sequence ?? 0, next = list[pos]?.sequence;
  if (next === undefined) return [[rule, prev + 10]];
  if (next - prev >= 2) return [[rule, Math.floor((prev + next) / 2)]];
  const order = [...list.slice(0, pos), rule, ...list.slice(pos)];
  return order.map((r, i) => [r, (i + 1) * 10]).filter(([r, seq]) => r === rule || r.sequence !== seq);
}

// draftRuleWith opens the rule table with a new rule drafted at the top,
// filled in with prefill.
function draftRuleWith(prefill) {
  S.pendingDraft = prefill;
  if (location.hash.split('?')[0] === '#/filter-rules') route(); else location.hash = '#/filter-rules'; // nav: the operator drafts a rule from another view
}

// moveRule puts rule before target. Into another section it takes that
// section's zones, which is asked first (ADR P4); the order is one change
// that numbers only what has no room.
async function moveRule(list, rule, target, zlabel) {
  const same = (a, b) => [...(a || [])].sort().join(',') === [...(b || [])].sort().join(',');
  let moved = rule;
  if (!same(rule.from_zones, target.from_zones) || !same(rule.to_zones, target.to_zones)) {
    const ok = await Feedback.confirm({ title: `Move ${rule.name} to ${zlabel(target.from_zones)} › ${zlabel(target.to_zones)}?`,
      body: `Its zones become those of the section: from ${zlabel(target.from_zones)} to ${zlabel(target.to_zones)}. What it matches changes with them.`,
      confirmLabel: 'Move and change its zones' });
    if (!ok) return;
    moved = { ...rule, from_zones: target.from_zones || [], to_zones: target.to_zones || [], from_interfaces: [], to_interfaces: [] };
  }
  const rest = list.filter(r => r.id !== rule.id);
  const at = rest.findIndex(r => r.id === target.id);
  const nums = placeAt(rest, at < 0 ? rest.length : at, moved);
  const cs = await api('POST', '/changesets', { name: `move ${rule.name}` });
  if (!cs.ok) return toast(cs.data?.message || 'Could not start the change', 'err');
  for (const [r, seq] of nums) {
    const res = await api('PUT', `/filter-rules/${r.id}?changeset=${cs.data.id}`, { ...r, sequence: seq }, { 'If-Match': `"${r.version}"` });
    if (!res.ok) { await api('DELETE', '/changesets/' + cs.data.id); return toast(res.data?.message || 'Could not move the rule', 'err'); }
  }
  const r = await api('POST', '/apply', { changesets: [cs.data.id], note: `move rule ${rule.name}` });
  if (!r.ok) return toast(r.data?.message || 'Could not apply the new order', 'err');
  afterWrite(r);
  toast(`Moved ${rule.name}`);
  route(); // nav: the operator moved a rule
}

// lookupBox asks which rule a connection meets and points at it.
function lookupBox(zones) {
  const src = el('input', { placeholder: 'source address', 'aria-label': 'Source address', size: 16 });
  const dst = el('input', { placeholder: 'destination address', 'aria-label': 'Destination address', size: 16 });
  const port = el('input', { placeholder: 'port', 'aria-label': 'Destination port', size: 6, inputmode: 'numeric' });
  const proto = el('select', { 'aria-label': 'Protocol' }, ['tcp', 'udp', 'icmp', 'any'].map(p => el('option', { value: p, text: p })));
  const zsel = label => el('select', { 'aria-label': label }, el('option', { value: '', text: label + ': from the addresses' }),
    zones.map(z => el('option', { value: z.id, text: z.name })));
  const sz = zsel('Source zone'), dz = zsel('Destination zone');
  const out = el('div', { class: 'lookup-out', role: 'status', 'aria-live': 'polite' });
  const run = async ev => {
    ev.preventDefault();
    const q = new URLSearchParams({ src: src.value.trim(), dst: dst.value.trim(), proto: proto.value });
    if (port.value) q.set('port', port.value.trim());
    if (sz.value) q.set('src_zone', sz.value);
    if (dz.value) q.set('dst_zone', dz.value);
    const r = await api('GET', '/policy-lookup?' + q);
    if (!r.ok) return fill(out, el('p', { class: 'err', text: r.data?.message || 'The lookup failed.' }));
    const x = r.data;
    for (const row of document.querySelectorAll('.rule-row.hit')) row.classList.remove('hit');
    const hit = x.rule && document.querySelector(`.rule-row[data-id="${x.rule.id}"]`);
    if (hit) { hit.classList.add('hit'); hit.scrollIntoView({ block: 'center' }); }
    fill(out,
      el('p', {}, verdictBadge(x.verdict), ' ',
        x.rule ? ['by rule ', pill('filter_rule', x.rule.id, x.rule.name)] : (x.default || '')),
      (x.because || []).length ? el('p', { class: 'dim', text: 'It matches because ' + x.because.join('; ') + '.' }) : null,
      x.nat ? el('p', {}, 'Translated first by ', pill('nat_rule', x.nat.id, x.nat.name), ` to ${x.nat.to}.`) : null,
      (x.maybe || []).length ? el('p', { class: 'dim' }, 'Before it, these match if ',
        x.maybe.map((m, i) => [i ? '; ' : '', pill('filter_rule', m.rule.id, m.rule.name), ` (${m.if})`])) : null);
  };
  return el('form', { class: 'lookup', onsubmit: run, 'aria-label': 'Policy lookup' },
    el('strong', { text: 'Which rule? ' }), src, dst, port, proto, sz, dz, el('button', { type: 'submit', text: 'Find' }), out);
}

// convertPorts makes a service of a rule's own ports (its protocol, or tcp
// and udp when it has none) and puts the service in the rule instead, in
// one change.
async function convertPorts(rule, done) {
  const cs = await api('POST', '/changesets', { name: `service from ${rule.name}` });
  if (!cs.ok) return toast(problem(cs, 'The change could not be started'), 'err');
  const id = uuid();
  const proto = ['tcp', 'udp', 'sctp'].includes(rule.protocol) ? rule.protocol : 'tcp+udp';
  const name = `${rule.name}-ports`.slice(0, 63);
  const svc = await api('POST', `/services?changeset=${cs.data.id}`, { id, name, protocol: proto, ports: litsOf(rule.services), made_with: { kind: 'filter_rule', id: rule.id } });
  const upd = svc.ok && await api('PUT', `/filter-rules/${rule.id}?changeset=${cs.data.id}`,
    { ...rule, services: [...(rule.services || []).filter(m => m?.ref), { ref: id }] }, { 'If-Match': `"${rule.version}"` });
  if (!svc.ok || !upd.ok) {
    await api('DELETE', '/changesets/' + cs.data.id);
    return toast(problem(svc.ok ? upd : svc, 'The ports were not converted'), 'err');
  }
  const ap = await api('POST', '/apply', { changesets: [cs.data.id], note: `service ${name} from rule ${rule.name}` });
  if (!ap.ok) return toast(problem(ap, 'The service was not applied'), 'err');
  afterWrite(ap);
  toast(`${rule.name} uses the service ${name} now${keep()}`);
  Sheet.closeNow();
  done?.();
}
