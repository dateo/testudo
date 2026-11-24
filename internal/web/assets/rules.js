// The rule table: the model's filter rules by direction and by source and
// destination zone, in their order, with what each one matches, what it
// matched lately, and what is odd about it (never matched, disabled, behind
// a broader rule). Rows are dragged to change the order; the new order is
// one change. The policy lookup answers which rule a connection meets.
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
  const view = hashParts().query.get('view') || 'pairs';
  // Opened again, the rule base keeps what it shows until the answer is
  // there; opened fresh, a skeleton after 300 ms.
  const shown = main.querySelector('.rule-table');
  const stop = shown ? Feedback.updating(shown) : Feedback.later(main, 10);
  const [rules, zones, aliases, nats, rt, rbRes, pols, hosts, hostGroups, svcs, svcGroups] = await Promise.all([api('GET', '/filter-rules'), api('GET', '/zones'),
    api('GET', '/aliases'), api('GET', '/nat-rules'), api('GET', '/runtime'), api('GET', '/rulebase'), api('GET', '/firewall-policies'),
    api('GET', '/hosts'), api('GET', '/host-groups'), api('GET', '/services'), api('GET', '/service-groups')]);
  stop();
  if (g !== gen) return;
  const zoneName = Object.fromEntries((zones.data || []).map(z => [z.id, z.name]));
  const alias = Object.fromEntries((aliases.data || []).map(a => [a.id, a]));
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
  const list = [...(rules.data || [])].sort((a, b) => a.sequence - b.sequence);

  // A cell shows at most three ObjectPills, then "+N more" (DataTable).
  const capped = (pills, all) => pills.length <= 3 ? pills
    : [...pills.slice(0, 3), el('span', { class: 'pill pill-more', title: all.join(', '), text: `+${pills.length - 3} more` })];
  const literal = (icon, text) => el('span', { class: 'pill', title: text }, Sheet.icon(icon), el('span', { class: 't mono', translate: 'no', text }));
  // What a side of a rule names: objects and typed addresses as pills.
  // "Not" entries show as the guide's negated pill ("not …").
  const side = list => {
    const out = [], names = [];
    for (const m of list || []) {
      const ref = typeof m === 'string' ? m : m?.ref;
      const p = ref ? pill(objs[ref]?.kind || 'alias', ref, objs[ref]?.o.name) : m?.literal ? literal('hash', m.literal) : null;
      if (!p) continue;
      const name = ref ? objs[ref]?.o.name || ref : m.literal;
      if (m?.negate) { p.classList.add('pill-neg'); p.title = 'not ' + name; }
      out.push(p);
      names.push((m?.negate ? 'not ' : '') + name);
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
    return capped([...named, ...ports], [...named.map(n => n.textContent), ...own]);
  };
  // A rule behind an earlier one that matches at least what it does.
  const covers = (a, b) => a.direction === b.direction && a.enabled
    && (!a.source_zone || a.source_zone === b.source_zone) && (!a.destination_zone || a.destination_zone === b.destination_zone)
    && (a.protocol === 'any' || a.protocol === b.protocol)
    && !(a.services || []).length && !(a.source || []).length && !(a.destination || []).length
    && !(a.states || []).length && !a.tunnel && !a.rate_limit;
  const shadowOf = r => list.find(a => a.sequence < r.sequence && a.id !== r.id && covers(a, r));
  // The destination NAT that leads to a rule's destination.
  const natTo = r => {
    const dests = new Set([...litsOf(r.destination), ...refsOf(r.destination).flatMap(id => alias[id]?.entries || objs[id]?.o.addresses || [])]);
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
      el('button', { type: 'button', text: 'Add a destination…', onclick: choose('add destination', hostOpts, id => r => ({ ...r, destination: refsOf(r.destination).includes(id) ? r.destination : [...(r.destination || []), { ref: id }] })) }),
      el('button', { type: 'button', text: 'Replace a host group…', onclick: ev => {
        // Swap: every use of one host or group becomes another.
        popup(ev.currentTarget, hostOpts.map(([from, fname]) => ({ label: `Replace ${fname}`, run: () => popup(ev.target, hostOpts.filter(([to]) => to !== from).map(([to, tname]) => ({
          label: `by ${tname}`, run: () => bulkChange(rs, r => ({ ...r, source: (r.source || []).map(x => x?.ref === from ? { ...x, ref: to } : x), destination: (r.destination || []).map(x => x?.ref === from ? { ...x, ref: to } : x) }), `replace ${fname} by ${tname}`) })), { label: 'By' }) })), { label: 'Replace' });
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
  // similar lists the rules of a direction that differ from r in at most
  // one part; when all differ in the same list, they can merge into r.
  const PARTS = ['source_zone', 'destination_zone', 'protocol', 'source', 'destination', 'services', 'states', 'action'];
  const LISTS = ['source', 'destination', 'services'];
  const key = x => typeof x === 'object' && x ? JSON.stringify(x) : String(x);
  const norm = v => JSON.stringify(Array.isArray(v) ? v.map(key).sort() : v ?? '');
  function similar(r) {
    const near = list.filter(x => x.id !== r.id && x.direction === r.direction).map(x => ({ x, diff: PARTS.filter(p => norm(x[p]) !== norm(r[p])) }))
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
    fill(sh.foot, mergeable && writable ? el('button', { type: 'button', class: 'primary', text: `Merge into ${r.name}`, onclick: async () => {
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
  const filterBox = el('input', { type: 'search', class: 'rule-filter', placeholder: 'Filter: name, tag:pci, ticket:CHG-1', 'aria-label': 'Filter the rules',
    value: hashParts().query.get('q') || '', oninput: () => applyFilter() });
  const applyFilter = () => {
    const terms = filterBox.value.toLowerCase().split(/\s+/).filter(Boolean);
    const qs = hashParts().query;
    if (terms.length) qs.set('q', filterBox.value); else qs.delete('q');
    history.replaceState(null, '', '#/filter-rules' + (qs.toString() ? '?' + qs : ''));
    for (const row of body.querySelectorAll('.rule-row')) {
      const r = list.find(x => x.id === row.dataset.id);
      const ok = terms.every(t => {
        const [k, v] = t.includes(':') ? t.split(/:(.*)/) : ['', t];
        if (k === 'tag') return (r.tags || []).some(x => x.toLowerCase() === v);
        if (k === 'ticket') return (r.ticket || '').toLowerCase().includes(v);
        return [r.name, r.ticket, ...(r.tags || [])].some(x => (x || '').toLowerCase().includes(v));
      });
      row.hidden = !ok;
    }
  };
  const rb = rbRes.ok ? rbRes.data : null;
  const policyID = (rb?.rows || []).find(x => x.owner.kind === 'firewall_policy' && x.owner.id)?.owner.id || (pols.data || [])[0]?.id || '';
  const groups = new Map();
  for (const r of list) {
    const key = `${r.direction}|${r.source_zone || ''}|${r.destination_zone || ''}`;
    if (!groups.has(key)) groups.set(key, []);
    groups.get(key).push(r);
  }
  const dirName = { in: 'Traffic to this firewall', forward: 'Traffic through', out: 'Traffic from this firewall' };
  const CHAIN = { in: 'input', forward: 'forward', out: 'output' };
  const plain = e => !(e.button || e.ctrlKey || e.metaKey || e.shiftKey || e.altKey);
  const body = el('tbody');
  let dragged = null;
  const groupHead = (dir, sz, dz, rs) => {
    const head = el('tr', { class: 'rule-group', 'data-pair': `${sz}|${dz}` }, el('th', { colspan: 11 },
      `${dir === 'out' ? 'This firewall' : sz ? zoneName[sz] || sz : 'Any'} › ${dir === 'in' ? 'This firewall' : dz ? zoneName[dz] || dz : 'Any'}`,
      el('span', { class: 'muted', text: `${rs.length} ${rs.length === 1 ? 'rule' : 'rules'}` }),
      writable ? el('button', { type: 'button', class: 'rule-add', onclick: () => draft({ direction: dir, source_zone: sz, destination_zone: dz }, null, head) }, 'Add rule here') : null));
    return head;
  };
  const ruleRow = r => {
    const hits = counters[r.id]?.packets;
    const shadow = r.enabled ? shadowOf(r) : null;
    const nat = natTo(r);
    const flags = [];
    if (!r.enabled) flags.push(stateBadge('disabled'));
    else if (hits === 0) flags.push(el('span', { class: 'flag warn', title: 'This rule has not matched since the counters began', text: 'Never matched' }));
    if (shadow) flags.push(el('span', { class: 'flag warn', title: `Rule ${shadow.name} before it matches all of this`, text: `Behind ${shadow.name}` }));
    if (nat) flags.push(pill('nat_rule', nat.id, 'NAT ' + nat.name));
    // A rule of a policy set: the set is where it is changed.
    if (r.made_with?.kind === 'policy_set_instance') flags.push(pill('policy_set_instance', r.made_with.id, 'set ' + (r.labels?.policy_set || '')));
    const row = el('tr', { class: 'rule-row' + (r.enabled ? '' : ' off'), 'data-id': r.id, draggable: writable ? 'true' : 'false' },
      el('td', { class: 'grip', title: writable ? 'Drag to move' : 'You may not change the order' }, writable ? [
        el('input', { type: 'checkbox', class: 'rule-pick', 'aria-label': `Select ${r.name}`, checked: picked.has(r.id),
          onchange: e => { e.target.checked ? picked.add(r.id) : picked.delete(r.id); paintBulk(); } }), '≡'] : ''),
      el('td', { class: 'mono', text: String(r.sequence) }),
      el('td', { title: r.ticket ? 'Ticket ' + r.ticket : null }, el('a', { href: `#/filter-rules/${r.id}`, text: r.name, onclick: e => {
        if (!plain(e)) return;
        e.preventDefault();
        openRule(r.id);
      } }), endsBadge(r), (r.tags || []).map(t => el('span', { class: 'rule-tag', text: t }))),
      el('td', {}, side(r.source)),
      el('td', {}, side(r.destination)),
      el('td', {}, service(r)),
      el('td', {}, verdictBadge(r.action)),
      el('td', { text: r.log ? 'log' : '' }),
      el('td', { class: 'mono num', text: hits == null ? '–' : hits.toLocaleString() }),
      el('td', { class: 'rule-spark mono', 'aria-hidden': 'true', text: spark(r.id) }),
      el('td', {}, flags, writable ? el('button', { type: 'button', class: 'rule-add', title: `Add a rule after ${r.name}`,
        onclick: () => draft({ direction: r.direction, source_zone: r.source_zone, destination_zone: r.destination_zone }, r, row) }, '+ after') : null,
        el('button', { type: 'button', class: 'rule-add', title: `Rules like ${r.name}`, onclick: () => similar(r) }, 'Similar')));
    if (writable) {
      row.addEventListener('dragstart', e => { dragged = r; e.dataTransfer.effectAllowed = 'move'; row.classList.add('dragging'); });
      row.addEventListener('dragend', () => row.classList.remove('dragging'));
      row.addEventListener('dragover', e => { e.preventDefault(); row.classList.add('drop-target'); });
      row.addEventListener('dragleave', () => row.classList.remove('drop-target'));
      row.addEventListener('drop', e => { e.preventDefault(); row.classList.remove('drop-target'); if (dragged && dragged.id !== r.id) moveRule(list, dragged, r); });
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
    return el('tr', { class: 'rule-gen' + (def ? ' rule-default' : ''), 'data-owner': x.owner.id || x.owner.kind },
      el('td', { class: 'grip' }), el('td', { class: 'mono dim', text: '·' }),
      el('td', {}, def ? defaultsLink(genName(x)) : genName(x)),
      el('td', { colspan: 3, class: 'mono rule-match', title: x.text, text: matchOf(x) }),
      el('td', {}, verdictBadge(x.action, VERDICT[x.action] ? null : VERB[x.action] || x.action)),
      el('td', { text: x.action === 'log' ? 'log' : '' }),
      el('td', { class: 'mono num', text: x.packets == null ? '–' : x.packets.toLocaleString() }),
      el('td'),
      el('td', {}, def ? el('span', { class: 'owner-default', text: 'Default' }) : ownerPill(x.owner)));
  };
  // The chain's own policy: what happens to traffic no line above took.
  const defaultRow = chain => el('tr', { class: 'rule-gen rule-default rule-end' },
    el('td', { class: 'grip' }), el('td', { class: 'mono dim', text: '·' }),
    el('td', {}, defaultsLink('Everything else')),
    el('td', { colspan: 3, class: 'dim', text: 'What no rule above decided' }),
    el('td', {}, verdictBadge(rb.policies[chain] || 'accept')),
    el('td'), el('td'), el('td'),
    el('td', {}, el('span', { class: 'owner-default', text: 'Default' })));
  const sectionHead = (dir, chain) => {
    const head = el('tr', { class: 'rule-section' }, el('th', { colspan: 11 }, dirName[dir],
      writable ? el('button', { type: 'button', class: 'rule-add', title: `A rule at the top of ${dirName[dir].toLowerCase()}`,
        onclick: () => draft({ direction: dir, source_zone: '', destination_zone: '' }, null, head, true) }, 'Add rule at the top') : null));
    return head;
  };
  const generated = (chain, place) => (rb?.rows || []).filter(x => x.chain === chain && x.place === place && x.owner.kind !== 'filter_rule');
  for (const dir of ['in', 'forward', 'out']) {
    const chain = CHAIN[dir];
    const pairs = [...groups].filter(([k]) => k.split('|')[0] === dir);
    const before = generated(chain, 'before'), after = generated(chain, 'after');
    if (!pairs.length && !before.length && !after.length && (dir === 'out' || !rb)) continue;
    body.append(sectionHead(dir, chain));
    for (const x of before) body.append(genRow(x));
    if (view === 'flat') list.filter(r => r.direction === dir).forEach(r => body.append(ruleRow(r)));
    else for (const [key, rs] of pairs) {
      const [, sz, dz] = key.split('|');
      body.append(groupHead(dir, sz, dz, rs));
      for (const r of rs) body.append(ruleRow(r));
    }
    if (after.length) body.append(el('tr', { class: 'rule-group' }, el('th', { colspan: 11 }, 'After the rules',
      el('span', { class: 'muted', text: 'what zones and access grants decide when no rule did' }))));
    for (const x of after) body.append(genRow(x));
    if (rb) body.append(defaultRow(chain));
  }
  const table = list.length || rb?.rows?.length ? el('table', { class: 'cfg-table rule-table' },
    el('thead', {}, el('tr', {}, ['', 'Order', 'Name', 'Source', 'Destination', 'Service', 'Action', 'Log', 'Hits', 'Lately', 'Owner'].map(t => el('th', { text: t })))),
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
    const hitsOf = (from, to) => list.filter(r => r.enabled && r.direction === (to ? 'forward' : 'in') && (!r.source_zone || r.source_zone === from)
      && (to ? !r.destination_zone || r.destination_zone === to : true)).reduce((n, r) => n + (counters[r.id]?.packets || 0), 0);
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
          qs.set('view', 'pairs'); qs.set('pair', `${from}|${to}`);
          history.replaceState(null, '', '#/filter-rules?' + qs);
          ruleTable(form);
        } }, el('strong', { text: READ[c.reach] }),
          el('span', { class: 'dim', text: ` ${n ? n + (n === 1 ? ' rule' : ' rules') : 'default'}${hits ? ' · ' + hits.toLocaleString() + ' hits' : ''}` })));
    };
    return el('div', { class: 'mx-wrap' }, el('table', { class: 'cfg-table mx-table' },
      el('thead', {}, el('tr', {}, el('th', { text: 'From › to' }), zs.map(z => el('th', { text: z.name })), el('th', { text: 'This firewall' }))),
      el('tbody', {}, zs.map(a => el('tr', {}, el('th', { text: a.name }), zs.map(b => td(a.id, b.id)), td(a.id, ''))))),
      el('p', { class: 'dim', text: 'New connections only. "some": rules accept or drop part of the traffic on conditions (ports, addresses, protocol). Hover a cell for the rules; click it for the zone pair.' }));
  }
  const views = el('div', { class: 'rule-views', role: 'group', 'aria-label': 'View' },
    [['pairs', 'By zone pair'], ['flat', 'In order'], ['matrix', 'Zone matrix']].map(([v, label]) => el('button', { type: 'button',
      class: v === view ? 'active' : '', 'aria-pressed': v === view ? 'true' : 'false', text: label, onclick: () => {
        const qs = hashParts().query;
        if (v === 'pairs') qs.delete('view'); else qs.set('view', v);
        qs.delete('pair');
        history.replaceState(null, '', '#/filter-rules' + (qs.toString() ? '?' + qs : ''));
        ruleTable(form);
      } })));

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
    if (writable && litsOf(res.data.services).length) {
      sh.foot.append(el('button', { type: 'button', text: 'Convert ports to a service', title: 'Make a service of these ports and use it in this rule',
        onclick: () => convertPorts(res.data, () => ruleTable(form)) }));
    }
  }

  // draft opens a new rule's form for a place in the order: at the top of
  // a zone pair (after = null) or after a rule. A row in the table marks
  // the place; the form says where it lands and what it would shadow or
  // be shadowed by, while it is filled in. Applying inserts it there and
  // numbers the direction's rules ten apart, in one change.
  function draft(pair, after, anchorRow, top) {
    closePanel();
    const dirRules = list.filter(r => r.direction === pair.direction);
    const firstOfPair = dirRules.findIndex(r => (r.source_zone || '') === (pair.source_zone || '') && (r.destination_zone || '') === (pair.destination_zone || ''));
    const at = top ? 0 : after ? dirRules.findIndex(r => r.id === after.id) + 1 : (firstOfPair < 0 ? dirRules.length : firstOfPair);
    draftRow = el('tr', { class: 'rule-draft' }, el('td', { colspan: 11 }, 'The new rule lands here'));
    if (anchorRow) anchorRow.after(draftRow);
    else if (top) body.querySelector(`.rule-row`) ? body.querySelector('.rule-group, .rule-row').before(draftRow) : body.append(draftRow);
    else body.append(draftRow);
    draftRow.scrollIntoView({ block: 'nearest' });
    const preview = el('div', { class: 'rule-preview', role: 'status', 'aria-live': 'polite' });
    const where = rule => {
      const order = [...dirRules.slice(0, at), rule, ...dirRules.slice(at)];
      const i = order.indexOf(rule);
      const before = order[i - 1], next = order[i + 1];
      const out = [el('p', {}, `Lands at place ${i + 1} of ${order.length} rules ${(dirName[rule.direction] || '').toLowerCase()}`,
        before ? [', after ', pill('filter_rule', before.id, before.name)] : ', first', next ? [', before ', pill('filter_rule', next.id, next.name)] : '', '.')];
      const hidden = order.slice(0, i).find(a => a.enabled && covers(a, rule));
      if (hidden) out.push(el('div', { class: 'banner banner-warning' }, Sheet.icon('triangle-alert'), el('div', {}, pill('filter_rule', hidden.id, hidden.name), ' before it matches all of this: the new rule would never match.')));
      const takes = rule.enabled ? order.slice(i + 1).filter(b => covers(rule, b)) : [];
      if (takes.length) out.push(el('p', { class: 'warn' }, 'It matches all of what ', takes.map((b, k) => [k ? ', ' : '', pill('filter_rule', b.id, b.name)]),
        ` ${takes.length === 1 ? 'does' : 'do'} after it; ${takes.length === 1 ? 'that rule' : 'those'} would never match again.`));
      return out;
    };
    const save = async body => {
      const rule = { ...body, id: body.id || uuid() };
      const order = [...dirRules.slice(0, at), rule, ...dirRules.slice(at)];
      const cs = S.draft ? { ok: true, data: { id: S.draft }, kept: true } : await api('POST', '/changesets', { name: `add rule ${rule.name || ''}`.trim() });
      if (!cs.ok) { toast(problem(cs, 'The change could not be started'), 'err'); return null; }
      const undo = async msg => { if (!cs.kept) await api('DELETE', '/changesets/' + cs.data.id); toast(msg, 'err'); return null; };
      for (const [k, r] of order.entries()) {
        const seq = (k + 1) * 10;
        const res = r === rule ? await api('POST', `/filter-rules?changeset=${cs.data.id}`, { ...rule, sequence: seq })
          : r.sequence === seq ? { ok: true } : await api('PUT', `/filter-rules/${r.id}?changeset=${cs.data.id}`, { ...r, sequence: seq }, { 'If-Match': `"${r.version}"` });
        if (!res.ok) return undo(problem(res, r === rule ? 'The rule was not added' : `${r.name} could not be moved down`));
      }
      if (cs.kept) { toast(`Added to the change set; it lands at place ${at + 1}.`); refreshDrafts(); return rule; }
      const ap = await api('POST', '/apply', { changesets: [cs.data.id], note: `add rule ${rule.name || ''} at place ${at + 1}` });
      if (!ap.ok) return undo(problem(ap, 'The rule was not applied'));
      afterWrite(ap);
      toast(`Rule ${rule.name} added at place ${at + 1}${keep()}`);
      return rule;
    };
    const sh = sheet('New rule');
    editView(form, null, null, {
      sheet: sh, title: 'New rule', prefill: { action: 'accept', protocol: 'any', ...pair }, save,
      close: () => Sheet.close(), closeNow: () => Sheet.closeNow(), reload: () => ruleTable(form),
      onForm: (f, node) => {
        node.prepend(preview);
        const paint = () => { let body = {}; try { body = f.collect(); } catch { /* half typed */ } fill(preview, where({ ...pair, enabled: true, ...body })); };
        node.addEventListener('input', paint);
        node.addEventListener('change', paint);
        paint();
      },
    });
  }

  fill(main,
    el('header', {}, el('h2', { text: 'Rules' }), views,
      el('button', { type: 'button', text: 'Settings', title: 'The firewall defaults: default action, established and invalid, ICMP, management ports, timeouts, fast path, hardening', onclick: openDefaults }),
      wizardButtons('filter_rule', writable),
      writable ? el('button', { type: 'button', class: 'primary', text: 'Create rule',
        // A rule made from here lands last of its direction; the table's
        // own buttons place one elsewhere.
        onclick: () => {
          const last = list.filter(r => r.direction === 'forward').pop();
          draft({ direction: 'forward', source_zone: '', destination_zone: '' }, last || null, last ? body.querySelector(`.rule-row[data-id="${last.id}"]`) : null);
        } }) : el('span', { class: 'dim', text: 'You may read the rules, not change them.' })),
    modeLine(), lookup, el('div', { class: 'rule-tools' }, filterBox, bulkBar), rbNote, layout);
  if (filterBox.value) applyFilter();
  // Back and forward between views of the table draw it again; within one
  // view they only open or close a rule.
  S.list = { plural: form.plural, open: openRule, el: layout, shows: search => (new URLSearchParams(search).get('view') || 'pairs') === view && !new URLSearchParams(search).get('pair') };
  // From the matrix: the zone pair it was asked about.
  const pair = hashParts().query.get('pair');
  const at = pair && body.querySelector(`.rule-group[data-pair="${CSS.escape(pair)}"]`);
  if (at) { at.classList.add('hit'); at.scrollIntoView({ block: 'start' }); }
  // A rule asked for from elsewhere (Block from a live row) is drafted at
  // the top of its direction, to review before it is applied.
  if (S.pendingDraft && writable) {
    const p = S.pendingDraft;
    S.pendingDraft = null;
    return draft(p, null, null, true);
  }
  const want = hashParts().query.get('open');
  if (want) openRule(want);
}

// draftRuleWith opens the rule table with a new rule drafted at the top
// of its direction, filled in with prefill.
function draftRuleWith(prefill) {
  S.pendingDraft = prefill;
  if (location.hash.split('?')[0] === '#/filter-rules') route(); else location.hash = '#/filter-rules';
}

// moveRule puts rule before target: one change that gives the rules of its
// direction new numbers, ten apart.
async function moveRule(list, rule, target) {
  const dir = list.filter(r => r.direction === rule.direction && r.id !== rule.id);
  const at = dir.findIndex(r => r.id === target.id);
  dir.splice(at < 0 ? dir.length : at, 0, rule);
  const moves = dir.map((r, i) => ({ r, seq: (i + 1) * 10 })).filter(m => m.r.sequence !== m.seq);
  if (!moves.length) return;
  const cs = await api('POST', '/changesets', { name: `move ${rule.name}` });
  if (!cs.ok) return toast(cs.data?.message || 'Could not start the change', 'err');
  for (const m of moves) {
    const r = await api('PUT', `/filter-rules/${m.r.id}?changeset=${cs.data.id}`, { ...m.r, sequence: m.seq }, { 'If-Match': `"${m.r.version}"` });
    if (!r.ok) { await api('DELETE', '/changesets/' + cs.data.id); return toast(r.data?.message || 'Could not move the rule', 'err'); }
  }
  const r = await api('POST', '/apply', { changesets: [cs.data.id], note: `move rule ${rule.name}` });
  if (!r.ok) return toast(r.data?.message || 'Could not apply the new order', 'err');
  afterWrite(r);
  toast(`Moved ${rule.name}`);
  route();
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
