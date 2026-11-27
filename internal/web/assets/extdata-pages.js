// External data pages (ADR 0032, E9; docs/development/design-system/
// components/DataObjectHeader): the catalogue (#/data), one page per data
// object (#/data/<key>) and the lookup (#/data/lookup?q=). They live in
// the Dynamic lists section and use config.js's helpers (el, api, fill).
(function () {
  'use strict';
  const KIND = { threat_list: 'Threat list', service_ranges: 'Service ranges', reference: 'Reference data', operator_list: 'Operator list',
    ips_source: 'IPS rule source', region: 'Region', category: 'Category', country: 'Country', network: 'Network' };
  const ORIGIN = { source: 'from the source', curated: 'written for Testudo', operator: 'written by an operator' };
  const FIELD = { from_locations: 'from locations', to_locations: 'to locations', from_addresses: 'from', to_addresses: 'to', entries: 'entries',
    countries: 'countries', block_categories: 'DNS filtering', threat_categories: 'threat prevention' };
  const TYPE = { net: 'networks', domain: 'names', url: 'URLs', sha256: 'file hashes', rule: 'rules', country: 'countries' };
  const n = v => (v || 0).toLocaleString('en');
  const when = t => t && !String(t).startsWith('0001') ? new Date(t).toLocaleString() : '';
  const enc = k => encodeURIComponent(k);
  const icon = name => Sheet.icon(name);
  const types = t => Object.entries(t || {}).map(([k, v]) => `${n(v)} ${TYPE[k] || k}`).join(' · ');
  const pill = (key, label) => window.PreviewCard ? PreviewCard.pill(key, label) : el('span', { text: label });

  // health is the entry's state as a StatusBadge.
  function health(e, held) {
    const b = held ? ['badge-warning', 'triangle-alert', 'Held back'] : e.result === 'failed' ? ['badge-danger', 'circle-x', 'Failed']
      : e.result === 'waiting' ? ['badge-info', 'clock', 'Waiting'] : e.result === 'ok' ? ['badge-success', 'circle-check', 'Healthy'] : null;
    return b ? el('span', { class: 'badge ' + b[0], title: e.error || '' }, icon(b[1]), b[2]) : null;
  }

  function fact(label, value) {
    return value ? el('div', { class: 'ed-fact' }, el('span', { class: 'ed-fact-label', text: label }), el('span', { class: 'ed-fact-value' }, value)) : null;
  }

  // header is the DataObjectHeader.
  function header(e, held, actions) {
    const pub = e.publisher ? (e.link ? el('a', { href: e.link, rel: 'noopener', target: '_blank', text: e.publisher }) : e.publisher) : null;
    const cadence = e.interval || e.last_good ? [e.interval && 'every ' + e.interval.replace(/0s$/, '').replace(/0m$/, ''), e.last_good && 'updated ' + when(e.last_good)].filter(Boolean).join(' · ') : null;
    return el('header', { class: 'ed-header' },
      el('div', { class: 'ed-kind', text: KIND[e.kind] || e.kind }),
      el('div', { class: 'ed-title-row' }, el('h2', { text: e.name }), health(e, held), el('div', { class: 'ed-actions' }, actions)),
      el('div', { class: 'ed-facts' }, fact('Publisher', pub), fact('Licence', e.licence), fact('Size', types(e.types) || (e.entries ? n(e.entries) + ' entries' : '')),
        fact('Cadence', cadence), fact('Confidence', e.confidence ? e.confidence + ' %' : '')),
      e.description ? el('p', { class: 'ed-desc' }, e.description, el('span', { class: 'ed-origin', text: ' (' + (ORIGIN[e.description_origin] || '') + ')' })) : null,
      e.false_positive ? el('p', { class: 'ed-fp' }, el('strong', { text: 'Before blocking with it: ' }), e.false_positive) : null,
      e.attribution ? el('p', { class: 'ed-attr', text: e.attribution }) : null);
  }

  function section(title, ...kids) {
    return el('section', { class: 'ed-section' }, el('h3', { text: title }), kids);
  }

  // entries is the searchable, paged list of a data object's entries.
  function entries(key) {
    const box = el('div', { class: 'ed-entries' });
    const list = el('tbody');
    const more = el('button', { type: 'button', class: 'btn', text: 'Show more', hidden: '' });
    const count = el('p', { class: 'muted' });
    let cursor = 0, q = '', g = 0;
    async function load(reset) {
      const my = ++g;
      if (reset) cursor = 0;
      const r = await api('GET', `/extdata/${enc(key)}/entries?limit=100&cursor=${cursor}&q=${encodeURIComponent(q)}`);
      if (my !== g) return;
      if (!r.ok) return fill(box, Empty.failed(r.data?.message || 'The entries could not be read', () => load(true)));
      // The old rows stay until the new answer is here.
      if (reset) list.replaceChildren();
      for (const x of r.data.entries) {
        const extra = [x.fam && 'family ' + x.fam, x.st, x.first && 'listed ' + when(x.first), ...Object.entries(x.x || {}).map(([k, v]) => k + ' ' + v)].filter(Boolean).join(' · ');
        list.append(el('tr', {},
          el('td', { class: 'mono', translate: 'no' }, x.type === 'source' || x.type === 'country' ? pill(x.type === 'country' ? 'country:' + x.value : x.value, x.value) : x.value),
          el('td', { text: TYPE[x.type] ? TYPE[x.type].replace(/s$/, '') : x.type }), el('td', { class: 'muted', text: extra })));
      }
      count.textContent = r.data.total ? `${n(r.data.total)} ${q ? 'matching ' : ''}entries` : (q ? 'Nothing matches.' : 'No entries yet.');
      cursor = r.data.next;
      more.hidden = cursor < 0;
    }
    const search = el('input', { type: 'search', placeholder: 'Search the entries', 'aria-label': 'Search the entries',
      oninput: () => { q = search.value.trim(); clearTimeout(search._t); search._t = setTimeout(() => load(true), 250); } });
    more.addEventListener('click', () => load(false));
    load(true);
    return el('div', {}, search, count, el('table', { class: 'ed-table' }, el('thead', {}, el('tr', {}, el('th', { text: 'Entry' }), el('th', { text: 'Type' }), el('th', { text: 'What the source says' }))), list), more);
  }

  async function objectView(key, main, g0) {
    const [e, usage, matches, hist] = await Promise.all([api('GET', `/extdata/${enc(key)}`), api('GET', `/extdata/${enc(key)}/usage`),
      api('GET', `/extdata/${enc(key)}/matches?range=30d`), api('GET', `/extdata/${enc(key)}/history?limit=20`)]);
    if (g0 !== gen) return;
    if (!e.ok) return fill(main, e.status === 404 ? Empty.node('extdata.missing') : Empty.failed(e.data?.message || 'This data object could not be read', () => objectView(key, main, gen)));
    const d = e.data, held = hist.data?.held;
    const exp = el('a', { class: 'btn', href: `/api/v1/extdata/${enc(key)}/export?format=${key.startsWith('source:') ? 'csv' : 'plain'}`, download: '' }, icon('download'), 'Export');
    const look = el('a', { class: 'btn', href: '#/data/lookup' }, icon('search'), 'Look up');
    const edit = d.object ? el('a', { class: 'btn', href: `#/${d.object.kind === 'intel_source' ? 'intel-sources' : d.object.kind === 'alias' ? 'aliases' : d.object.kind === 'geo_region' ? 'geo-regions' : 'ips-rule-sources'}/${d.object.id}` }, icon('pencil'), 'Edit') : null;
    const accept = held ? el('button', { type: 'button', class: 'btn', onclick: async ev => {
      if (!await Feedback.confirm({ title: 'Accept the held-back version?', body: `${held.reason} It becomes the data in use.`, confirmLabel: 'Accept' })) return;
      await Feedback.busy(ev.currentTarget, async () => {
        const r = await api('POST', `/extdata/${enc(key)}/accept`);
        if (!r.ok) return Feedback.error('Not accepted: ' + (r.data?.message || r.status));
        Feedback.ok('The held-back version is in use.');
        objectView(key, main, gen);
      });
    } }, icon('check'), 'Accept held-back version') : null;
    const parts = [header(d, held, [look, exp, edit, accept])];
    // Breakdown: a country's or an AS's totals.
    const ag = d.aggregate;
    if (ag) {
      const kinds = Object.entries(ag.kinds || {}).filter(([, v]) => v).sort((a, b) => b[1] - a[1]);
      const all = ag.v4 || 1;
      const dc = ((ag.kinds?.hosting || 0) + (ag.kinds?.cloud || 0)) / all * 100;
      parts.push(section('Breakdown',
        el('p', { text: `≈ ${n(ag.v4)} IPv4 addresses · ${n(ag.v6_48)} IPv6 /48 · ${n(ag.ranges)} ranges` }),
        kinds.length ? el('ul', { class: 'ed-kinds' }, kinds.map(([k, v]) => el('li', { text: `${k}: ${(v / all * 100).toFixed(1)} %` }))) : null,
        d.kind === 'country' && dc > 5 ? el('p', { class: 'ed-warn' }, icon('triangle-alert'), ' Includes data centres: allowing it also allows servers rented there (' + dc.toFixed(0) + ' % hosting and cloud).') : null,
        ag.top_as?.length ? el('table', { class: 'ed-table' }, el('thead', {}, el('tr', {}, el('th', { text: 'Biggest networks' }), el('th', { text: 'Kind' }), el('th', { text: 'IPv4' }))),
          el('tbody', {}, ag.top_as.map(a => el('tr', {}, el('td', {}, pill('as:' + a.asn, `AS${a.asn} ${a.org || ''}`)), el('td', { text: a.kind }), el('td', { text: n(a.v4) }))))) : null,
        ag.as ? el('p', { text: `Kind: ${ag.as.kind}${ag.as.kind_by ? ' (' + ag.as.kind_by + ')' : ''}${ag.as.country ? ' · registered in ' + ag.as.country : ''}` }) : null));
    }
    // Content over time: the updates.
    const ups = hist.data?.updates || [];
    if (ups.length || held) {
      parts.push(section('Updates',
        held ? el('p', { class: 'ed-warn' }, icon('triangle-alert'), ` A version from ${when(held.at)} is held back: ${held.reason}`) : null,
        el('table', { class: 'ed-table' }, el('thead', {}, el('tr', {}, el('th', { text: 'When' }), el('th', { text: 'Result' }), el('th', { text: 'Entries' }), el('th', { text: 'Added' }), el('th', { text: 'Removed' }))),
          el('tbody', {}, ups.map(u => el('tr', {}, el('td', { text: when(u.at) }), el('td', { text: u.result.replace('_', ' ') + (u.reason ? ': ' + u.reason : '') }),
            el('td', { text: n(u.records) }), el('td', { text: '+' + n(u.added) }), el('td', { text: '−' + n(u.removed) })))))));
      const last = ups.find(u => u.result === 'applied' && (u.added || u.removed));
      if (last) parts.push(section('Changes in the last update', await changes(key, last)));
    }
    // Used by, and matches.
    const uses = usage.data?.used_by || [];
    parts.push(section('Used by', uses.length ? el('ul', { class: 'ed-uses' }, uses.map(u => el('li', {},
      el('a', { href: `#/${(S.byKind[u.kind]?.plural) || ''}/${u.id}`, text: u.name }), el('span', { class: 'muted', text: ` · ${FIELD[u.field] || u.field}${u.via ? ' · through ' + u.via : ''}` })))) : Empty.node('extdata.unused', { compact: true })));
    const days = matches.data?.days || [];
    const sum = f => days.reduce((a, m) => a + (m[f] || 0), 0);
    parts.push(section('Matches in 30 days',
      days.length ? el('p', { text: [sum('blocked') && n(sum('blocked')) + ' blocked', sum('allowed') && n(sum('allowed')) + ' allowed', sum('dns_blocked') && n(sum('dns_blocked')) + ' refused by DNS', sum('early_dropped') && n(sum('early_dropped')) + ' dropped early'].filter(Boolean).join(' · ') || 'none' })
        : Empty.node('extdata.nomatches', { compact: true }),
      (matches.data?.rules || []).map(r => el('p', { class: 'muted', text: `Rule ${r.name}: ${n(r.packets)} packets since it was applied.` }))));
    parts.push(section('Entries', entries(key)));
    fill(main, ...parts);
  }

  async function changes(key, u) {
    const r = await api('GET', `/extdata/${enc(key)}/history/${u.id}`);
    const d = r.data || {};
    if (d.moves?.length || d.areas?.length) {
      return el('div', {},
        d.moves?.length ? el('table', { class: 'ed-table' }, el('thead', {}, el('tr', {}, el('th', { text: 'Moved from' }), el('th', { text: 'To' }), el('th', { text: 'IPv4' }), el('th', { text: 'Examples' }))),
          el('tbody', {}, d.moves.slice(0, 20).map(m => el('tr', {}, el('td', {}, pill(m.from, m.from)), el('td', {}, pill(m.to, m.to)), el('td', { text: n(m.v4) }), el('td', { class: 'mono', text: (m.examples || []).slice(0, 3).join(', ') }))))) : null);
    }
    const cs = d.changes || [];
    return el('div', {}, d.truncated ? el('p', { class: 'muted', text: `More changed than is kept (${n(d.added)} added, ${n(d.removed)} removed).` }) : null,
      el('ul', { class: 'ed-changes mono' }, cs.slice(0, 200).map(c => el('li', { class: c.op === 'add' ? 'ed-add' : 'ed-remove', text: (c.op === 'add' ? '+ ' : '− ') + c.value }))));
  }

  async function catalogueView(main, g0) {
    const r = await api('GET', '/extdata');
    if (g0 !== gen) return;
    if (!r.ok) return fill(main, r.status === 403 ? Empty.denied('firewall.extdata:view') : Empty.failed(r.data?.message || 'The catalogue could not be read', () => catalogueView(main, gen)));
    const by = {};
    for (const e of r.data.entries) (by[e.kind] ||= []).push(e);
    const head = el('header', {}, el('h2', { text: 'External data' }), el('p', { class: 'muted', text: 'Every list, range and reference source this node uses, with where it comes from and how fresh it is.' }),
      el('a', { class: 'btn', href: '#/data/lookup' }, icon('search'), 'Look up an address, name or network'), ' ',
      el('a', { class: 'btn', href: '#/data/about' }, icon('info'), 'About the sources'));
    const groups = (r.data.kinds || []).filter(k => by[k]).map(k => section(KIND[k] || k, el('table', { class: 'ed-table' },
      el('thead', {}, el('tr', {}, el('th', { text: 'Name' }), el('th', { text: 'Publisher' }), el('th', { text: 'Entries' }), el('th', { text: 'Updated' }), el('th', { text: 'State' }))),
      el('tbody', {}, by[k].map(e => el('tr', {}, el('td', {}, el('a', { href: '#/data/' + enc(e.key), 'data-extkey': e.key, text: e.name })),
        el('td', { text: e.publisher || '' }), el('td', { text: types(e.types) || n(e.entries) }), el('td', { text: when(e.last_good) }), el('td', {}, health(e))))))));
    fill(main, head, groups.length ? groups : Empty.node('extdata.none'));
  }

  async function lookupView(main, g0, q) {
    const input = el('input', { type: 'search', value: q || '', placeholder: 'An address, a network, a domain or AS3320', 'aria-label': 'Look up', class: 'ed-lookup-input' });
    const out = el('div', { class: 'ed-lookup' });
    const form = el('form', { class: 'ed-lookup-form', onsubmit: ev => { ev.preventDefault(); location.hash = '#/data/lookup?q=' + encodeURIComponent(input.value.trim()); } },
      input, el('button', { type: 'submit', class: 'btn btn-primary', text: 'Look up' }));
    fill(main, el('header', {}, el('h2', { text: 'Look up' }), el('p', { class: 'muted', text: 'What the external data on this node says, from its own stores; nothing is asked outside.' })), form, out);
    if (!q) return input.focus();
    const r = await api('GET', '/extdata/lookup?q=' + encodeURIComponent(q));
    if (g0 !== gen) return;
    if (!r.ok) return fill(out, el('p', { class: 'err', text: r.data?.message || 'Not looked up.' }));
    const a = r.data;
    const rows = [];
    if (a.prefix) rows.push(fact('Range', a.prefix + (a.size ? ` (${n(a.size)} ${a.kind === 'address' && a.prefix.includes(':') ? '/64s' : 'addresses'})` : '')));
    if (a.country) rows.push(fact('Country', [pill('country:' + a.country, a.country), a.country_by ? el('span', { class: 'muted', text: ` · ${a.country_by.name}${a.country_by.updated ? ', ' + when(a.country_by.updated) : ''}` }) : null]));
    if (a.as) rows.push(fact('Network', [pill('as:' + a.as.asn, `AS${a.as.asn} ${a.as.org || ''}`), a.as_by ? el('span', { class: 'muted', text: ' · ' + a.as_by.name }) : null]));
    if (a.network_kind) rows.push(fact('Kind', a.network_kind + (a.network_kind_by ? ` (${a.network_kind_by})` : '')));
    if (a.services?.length) rows.push(fact('Services', a.services.join(', ')));
    if (a.names) rows.push(fact('Names', [a.names.ptr && 'reverse: ' + a.names.ptr, a.names.resolved?.length && 'resolved from: ' + a.names.resolved.join(', ')].filter(Boolean).join(' · ')));
    if (a.aggregate) rows.push(fact('Totals', `≈ ${n(a.aggregate.v4)} IPv4 · ${n(a.aggregate.ranges)} ranges`));
    if (a.kind === 'address') rows.push(fact('Here', [el('a', { href: '#/live/flows?q=' + encodeURIComponent('addr:' + a.query), text: 'Flows with this address' }), ', ',
      el('a', { href: '#/live/logs?q=' + encodeURIComponent('addr:' + a.query), text: 'logged packets' })]));
    const lists = (a.lists || []).map(l => el('tr', {}, el('td', {}, el('a', { href: '#/data/' + enc(l.key), 'data-extkey': l.key, text: l.name })),
      el('td', {}, l.listed ? el('span', { class: 'badge badge-danger' }, icon('shield-alert'), 'Listed' + (l.category ? ' · ' + l.category : '')) : el('span', { class: 'muted', text: 'not listed' }))));
    fill(out, el('div', { class: 'ed-facts ed-facts-col' }, rows.length ? rows : el('p', { class: 'muted', text: 'The reference data says nothing about it.' })),
      lists.length ? section('Threat lists checked', el('table', { class: 'ed-table' }, el('tbody', {}, lists))) : null,
      a.attribution?.length ? el('p', { class: 'ed-attr', text: a.attribution.join(' · ') }) : null);
  }

  // aboutView lists every source of the node's external data with its
  // publisher, licence and attribution, and the registries built in (E11).
  async function aboutView(main, g0) {
    const r = await api('GET', '/extdata/attribution');
    if (g0 !== gen) return;
    if (!r.ok) return fill(main, Empty.failed(r.data?.message || 'The sources could not be read', () => aboutView(main, gen)));
    const row = s => el('tr', {}, el('td', {}, s.key ? el('a', { href: '#/data/' + enc(s.key), text: s.name }) : s.name),
      el('td', {}, s.link ? el('a', { href: s.link, rel: 'noopener', target: '_blank', text: s.publisher || s.link }) : s.publisher || ''),
      el('td', { text: s.licence || '' }), el('td', { text: s.attribution || '' }));
    const table = rows => el('table', { class: 'ed-table' }, el('thead', {}, el('tr', {}, ['Source', 'Publisher', 'Licence and terms', 'Attribution'].map(t => el('th', { text: t })))),
      el('tbody', {}, rows.map(row)));
    fill(main, el('header', {}, el('h2', { text: 'About the sources' }),
      el('p', { class: 'muted', text: 'The external data this node uses, who publishes it and on which terms. Its attribution is shown wherever its data is.' })),
      section('Sources', (r.data.sources || []).length ? table(r.data.sources) : Empty.node('extdata.none', { compact: true })),
      section('Built in', table(r.data.builtin || [])));
  }

  // view routes #/data, #/data/lookup and #/data/<key>.
  window.ExtDataPages = {
    view(id, query) {
      const main = $('#cfg-main');
      const g0 = gen;
      const stop = Feedback.later(main, 8);
      const done = p => p.finally(stop);
      if (!id) return done(catalogueView(main, g0));
      if (id === 'lookup') return done(lookupView(main, g0, query.get('q') || ''));
      if (id === 'about') return done(aboutView(main, g0));
      return done(objectView(decodeURIComponent(id), main, g0));
    },
  };
})();
