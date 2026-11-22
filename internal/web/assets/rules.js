// The rule table: the model's filter rules by direction and by source and
// destination zone, in their order, with what each one matches, what it
// matched lately, and what is odd about it (never matched, disabled, behind
// a broader rule). Rows are dragged to change the order; the new order is
// one change. The policy lookup answers which rule a connection meets.
// It uses config.js's helpers (el, fill, api, S, can, toast, pill, ...).

const ruleSamples = {}; // rule id -> recent packet counts, newest last

async function ruleTable(form) {
  const main = $('#cfg-main');
  const g = gen;
  const [rules, zones, aliases, nats, rt] = await Promise.all([api('GET', '/filter-rules'), api('GET', '/zones'),
    api('GET', '/aliases'), api('GET', '/nat-rules'), api('GET', '/runtime')]);
  if (g !== gen) return;
  const zoneName = Object.fromEntries((zones.data || []).map(z => [z.id, z.name]));
  const alias = Object.fromEntries((aliases.data || []).map(a => [a.id, a]));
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

  // What a side of a rule names, as pills.
  const side = (refs, nets) => {
    const out = [];
    for (const id of refs || []) out.push(pill('alias', id, alias[id]?.name));
    for (const n of nets || []) out.push(el('span', { class: 'pill mono', text: n }));
    return out.length ? out : [el('span', { class: 'dim', text: 'any' })];
  };
  const service = r => {
    const ports = [...(r.ports || []), ...(r.port_aliases || []).map(id => alias[id]?.name || id)];
    const proto = r.protocol === 'any' ? (ports.length ? 'tcp/udp' : 'any') : r.protocol;
    return ports.length ? `${proto} ${ports.join(', ')}` : proto;
  };
  // A rule behind an earlier one that matches at least what it does.
  const covers = (a, b) => a.direction === b.direction && a.enabled
    && (!a.source_zone || a.source_zone === b.source_zone) && (!a.destination_zone || a.destination_zone === b.destination_zone)
    && (a.protocol === 'any' || a.protocol === b.protocol)
    && (!(a.ports || []).length && !(a.port_aliases || []).length)
    && !(a.source || []).length && !(a.source_nets || []).length && !(a.destination || []).length && !(a.destination_nets || []).length
    && !(a.states || []).length && !a.tunnel && !a.rate_limit;
  const shadowOf = r => list.find(a => a.sequence < r.sequence && a.id !== r.id && covers(a, r));
  // The destination NAT that leads to a rule's destination.
  const natTo = r => {
    const dests = new Set([...(r.destination_nets || []), ...(r.destination || []).flatMap(id => alias[id]?.entries || [])]);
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
  const groups = new Map();
  for (const r of list) {
    const key = `${r.direction}|${r.source_zone || ''}|${r.destination_zone || ''}`;
    if (!groups.has(key)) groups.set(key, []);
    groups.get(key).push(r);
  }
  const dirName = { in: 'To the firewall', forward: 'Through the firewall', out: 'From the firewall' };
  const body = el('tbody');
  let dragged = null;
  for (const [key, rs] of groups) {
    const [dir, sz, dz] = key.split('|');
    body.append(el('tr', { class: 'rule-group' }, el('th', { colspan: 11 },
      `${sz ? zoneName[sz] || sz : 'any'} → ${dz ? zoneName[dz] || dz : 'any'}`,
      el('span', { class: 'muted', text: `${(dirName[dir] || dir).toLowerCase()}, ${rs.length} ${rs.length === 1 ? 'rule' : 'rules'}` }))));
    for (const r of rs) {
      const hits = counters[r.id]?.packets;
      const shadow = r.enabled ? shadowOf(r) : null;
      const nat = natTo(r);
      const flags = [];
      if (!r.enabled) flags.push(el('span', { class: 'flag', text: 'disabled' }));
      else if (hits === 0) flags.push(el('span', { class: 'flag warn', title: 'This rule has not matched since the counters began', text: '⚠ never matched' }));
      if (shadow) flags.push(el('span', { class: 'flag warn', title: `Rule ${shadow.name} before it matches all of this`, text: `⚠ behind ${shadow.name}` }));
      if (nat) flags.push(pill('nat_rule', nat.id, 'NAT ' + nat.name));
      const row = el('tr', { class: 'rule-row' + (r.enabled ? '' : ' off'), 'data-id': r.id, draggable: writable ? 'true' : 'false' },
        el('td', { class: 'grip', title: writable ? 'Drag to move' : 'You may not change the order', text: writable ? '≡' : '' }),
        el('td', { class: 'mono', text: String(r.sequence) }),
        el('td', {}, el('a', { href: `#/filter-rules/${r.id}`, text: r.name })),
        el('td', {}, side(r.source, r.source_nets)),
        el('td', {}, side(r.destination, r.destination_nets)),
        el('td', { class: 'mono', text: service(r) }),
        el('td', {}, el('span', { class: 'act act-' + r.action, text: r.action })),
        el('td', { text: r.log ? 'log' : '' }),
        el('td', { class: 'mono num', text: hits == null ? '–' : hits.toLocaleString() }),
        el('td', { class: 'rule-spark mono', 'aria-hidden': 'true', text: spark(r.id) }),
        el('td', {}, flags));
      if (writable) {
        row.addEventListener('dragstart', e => { dragged = r; e.dataTransfer.effectAllowed = 'move'; row.classList.add('dragging'); });
        row.addEventListener('dragend', () => row.classList.remove('dragging'));
        row.addEventListener('dragover', e => { e.preventDefault(); row.classList.add('drop-target'); });
        row.addEventListener('dragleave', () => row.classList.remove('drop-target'));
        row.addEventListener('drop', e => { e.preventDefault(); row.classList.remove('drop-target'); if (dragged && dragged.id !== r.id) moveRule(list, dragged, r); });
      }
      body.append(row);
    }
  }
  fill(main,
    el('header', {}, el('h2', { text: 'Rules' }),
      writable ? el('button', { type: 'button', class: 'primary', text: 'New rule', onclick: () => { location.hash = '#/filter-rules/new'; } }) : el('span', { class: 'dim', text: 'You may read the rules, not change them.' })),
    lookup,
    list.length ? el('table', { class: 'cfg-table rule-table' },
      el('thead', {}, el('tr', {}, ['', 'Order', 'Name', 'Source', 'Destination', 'Service', 'Action', 'Log', 'Hits', 'Lately', ''].map(t => el('th', { text: t })))),
      body) : el('p', { class: 'dim', text: 'No rules yet.' }));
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
      el('p', {}, el('span', { class: 'act act-' + x.verdict, text: x.verdict }), ' ',
        x.rule ? ['by rule ', pill('filter_rule', x.rule.id, x.rule.name)] : (x.default || '')),
      x.nat ? el('p', {}, 'Translated first by ', pill('nat_rule', x.nat.id, x.nat.name), ` to ${x.nat.to}.`) : null,
      (x.maybe || []).length ? el('p', { class: 'dim' }, 'Before it, these match if ',
        x.maybe.map((m, i) => [i ? '; ' : '', pill('filter_rule', m.rule.id, m.rule.name), ` (${m.if})`])) : null);
  };
  return el('form', { class: 'lookup', onsubmit: run, 'aria-label': 'Policy lookup' },
    el('strong', { text: 'Which rule? ' }), src, dst, port, proto, sz, dz, el('button', { type: 'submit', text: 'Find' }), out);
}
