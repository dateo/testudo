// Convert to host (docs/webui-concept-4.md §2.3): devices found by a scan
// or seen on the network become hosts of the model in one change. Per
// device: a name and DNS name from what is known, the address and the
// hardware address, a group (existing or new), the open ports as services
// bound to the host, and, when a host already names the address or the
// hardware address, the choice to add to that one instead.
//
//   convertToHosts([{ ip, mac, hostname, vendor, ports, services, os }])
'use strict';

(() => {
  const slug = s => String(s || '').toLowerCase().replace(/[^a-z0-9._-]+/g, '-').replace(/^[-.]+|[-.]+$/g, '').slice(0, 63);
  // The overlay's names for common ports (the built-in catalogue).
  let catalog = null;
  const portName = async () => {
    if (!catalog) {
      // The built-in names first, then the IANA registry's.
      const r = await api('GET', '/services/catalog?registry=1');
      catalog = new Map();
      for (const e of r.ok ? r.data : []) if (e.proto === 'tcp' && (!e.to || e.to === e.port) && !catalog.has(e.port)) catalog.set(e.port, { name: e.name, iana: e.source === 'iana' });
    }
    return catalog;
  };

  // hostFor names the model's host of a device (its hardware address,
  // else its address), from a list read at most every 30 seconds.
  const index = { at: 0, hosts: [] };
  // hostFor is the host a device is: by the link the host keeps to the
  // device (J6), else by its MAC or address.
  window.hostFor = (ip, mac, id) => {
    if (Date.now() - index.at > 30e3) {
      index.at = Date.now();
      api('GET', '/hosts').then(r => { if (r.ok) index.hosts = r.data || []; });
    }
    const m = (mac || '').toUpperCase();
    return (id && index.hosts.find(h => (h.devices || []).includes(id)))
      || index.hosts.find(h => (m && (h.mac || '').toUpperCase() === m) || (h.addresses || []).includes(ip)) || null;
  };

  window.convertToHosts = async devices => {
    devices = devices.filter(d => d?.ip);
    if (!devices.length) return;
    const [hostsR, groupsR, svcR, names] = await Promise.all([api('GET', '/hosts'), api('GET', '/host-groups'), api('GET', '/services'), portName()]);
    const hosts = hostsR.data || [], groups = groupsR.data || [], services = svcR.data || [];
    const svcNames = new Set(services.map(s => s.name));
    const uniqueSvc = base => { let n = base, i = 2; while (svcNames.has(n)) n = `${base}-${i++}`; svcNames.add(n); return n; };
    // A port a service already binds to that host is not offered again.
    const boundHere = (hostId, port) => services.some(s => (s.hosts || []).includes(hostId) && (s.ports || []).includes(String(port)));
    const taken = new Set(hosts.map(h => h.name));
    const unique = base => { let n = base || 'host', i = 2; while (taken.has(n)) n = `${base}-${i++}`; taken.add(n); return n; };
    const sh = Sheet.open({ label: devices.length === 1 ? `Make ${devices[0].ip} a host` : `Make ${devices.length} devices hosts` });
    sh.head.append(el('h2', { text: devices.length === 1 ? `Make ${devices[0].ip} a host` : `Make ${devices.length} devices hosts` }));
    const rows = devices.map(d => {
      const short = (d.hostname || '').split('.')[0];
      const fqdn = (d.hostname || '').includes('.') ? d.hostname.toLowerCase() : '';
      const existing = hosts.find(h => (d.mac && h.mac && h.mac.toUpperCase() === d.mac.toUpperCase()) || (h.addresses || []).includes(d.ip));
      const name = el('input', { type: 'text', value: unique(slug(short) || slug(d.vendor && `${d.vendor}-${d.ip.split(/[.:]/).pop()}`) || `host-${slug(d.ip)}`), 'aria-label': `Name of ${d.ip}` });
      const dns = el('input', { type: 'text', value: fqdn, placeholder: 'name.example.org', 'aria-label': `DNS name of ${d.ip}` });
      const mode = existing ? el('select', { 'aria-label': `What to do with ${d.ip}` },
        el('option', { value: 'merge', text: `Add the address to ${existing.name}` }), el('option', { value: 'new', text: 'Make a new host anyway' }),
        el('option', { value: 'skip', text: 'Leave it' })) : null;
      const svcs = (d.ports || []).filter(p => !(existing && boundHere(existing.id, p))).map(p => {
        const known = names.get(p);
        // Checked: what the built-in names, and the well-known ports.
        const box = el('input', { type: 'checkbox', checked: (known && !known.iana) || p <= 1024 });
        return { port: p, name: known?.name || `port-${p}`, box,
          label: el('label', { class: 'conv-svc' }, box, ` ${known?.name || 'port'} ${p}/tcp${known ? (known.iana ? ' (IANA)' : '') : ' (no service names it)'}`) };
      });
      const card = el('section', { class: 'cfg-card conv-row' },
        el('h3', {}, el('span', { class: 'mono', text: d.ip }), d.mac ? el('span', { class: 'dim', text: ` ${d.mac}` }) : null, d.vendor ? el('span', { class: 'dim', text: ` · ${d.vendor}` }) : null,
          d.os ? el('span', { class: 'dim', text: ` · ${d.os}` }) : null),
        existing ? el('p', { class: 'cfg-planned', text: `Host ${existing.name} already names this ${d.mac && existing.mac && existing.mac.toUpperCase() === d.mac.toUpperCase() ? 'hardware address' : 'address'}.` }) : null,
        mode ? el('label', { class: 'cfg-field' }, el('span', { class: 'lbl', text: 'Do' }), mode) : null,
        el('div', { class: 'conv-fields' },
          el('label', { class: 'cfg-field' }, el('span', { class: 'lbl', text: 'Name' }), name),
          el('label', { class: 'cfg-field' }, el('span', { class: 'lbl', text: 'DNS name' }), dns)),
        svcs.length ? el('div', { class: 'conv-svcs' }, el('span', { class: 'lbl', text: 'Services bound to it' }), svcs.map(s => s.label)) : null);
      if (mode) {
        const paint = () => { const merge = mode.value !== 'new'; name.disabled = merge; dns.disabled = merge; card.classList.toggle('dim', mode.value === 'skip'); };
        mode.onchange = paint;
        paint();
      }
      return { d, existing, name, dns, mode, svcs, card };
    });
    const groupSel = el('select', { 'aria-label': 'Host group' },
      el('option', { value: '', text: 'No group' }), groups.map(g => el('option', { value: g.id, text: g.name })), el('option', { value: 'new', text: 'A new group…' }));
    const newGroup = el('input', { type: 'text', placeholder: 'printers', 'aria-label': 'Name of the new group', hidden: true });
    groupSel.onchange = () => { newGroup.hidden = groupSel.value !== 'new'; if (!newGroup.hidden) newGroup.focus(); };
    const summary = el('p', { class: 'dim' });
    const paintSummary = () => {
      const made = rows.filter(r => !r.mode || r.mode.value === 'new').length, merged = rows.filter(r => r.mode?.value === 'merge').length;
      const bound = rows.filter(r => !r.mode || r.mode.value !== 'skip').reduce((n, r) => n + r.svcs.filter(s => s.box.checked).length, 0);
      summary.textContent = [made ? `${made} new ${made === 1 ? 'host' : 'hosts'}` : '', merged ? `${merged} added to ${merged === 1 ? 'its host' : 'their hosts'}` : '',
        bound ? `${bound} bound ${bound === 1 ? 'service' : 'services'}` : ''].filter(Boolean).join(' · ') || 'Nothing to do';
    };
    sh.body.addEventListener('change', paintSummary);
    paintSummary();
    sh.body.append(...rows.map(r => r.card),
      el('section', { class: 'cfg-card' }, el('h3', { text: 'Group' }), el('label', { class: 'cfg-field' }, el('span', { class: 'lbl', text: 'Put the hosts in' }), groupSel), newGroup));
    const status = el('div');
    const go = el('button', { type: 'button', class: 'primary', text: 'Apply' });
    const cancel = el('button', { type: 'button', text: 'Cancel', onclick: () => sh.close() });
    sh.foot.append(summary, status, go, cancel);
    go.onclick = () => Feedback.busy(go, async () => {
      const cs = await api('POST', '/changesets', { name: devices.length === 1 ? `host from ${devices[0].ip}` : `${devices.length} hosts from devices` });
      if (!cs.ok) return toast(problem(cs, 'The change could not be started'), 'err');
      const q = `?changeset=${cs.data.id}`;
      const undo = async (r, what) => { await api('DELETE', '/changesets/' + cs.data.id); fill(status, el('p', { class: 'err', text: problem(r, what) })); };
      const made = [];
      for (const r of rows) {
        const m = r.mode?.value || 'new';
        if (m === 'skip') continue;
        let id;
        if (m === 'merge') {
          const h = r.existing;
          id = h.id;
          const body = { ...h, addresses: [...new Set([...(h.addresses || []), r.d.ip])], ...(r.d.mac && !h.mac ? { mac: r.d.mac } : {}) };
          const res = await api('PUT', `/hosts/${h.id}${q}`, body, { 'If-Match': `"${h.version}"` });
          if (!res.ok) return undo(res, `${h.name} could not be changed`);
        } else {
          id = uuid();
          const tags = [slug(r.d.vendor).replace(/\./g, '-'), 'discovered'].filter(Boolean).slice(0, 4);
          const body = { id, name: r.name.value.trim(), addresses: [r.d.ip], ...(r.d.mac ? { mac: r.d.mac } : {}),
            ...(r.dns.value.trim() ? { fqdns: [r.dns.value.trim()] } : {}), tags, description: r.d.os ? `Seen as ${r.d.os}` : '' };
          const res = await api('POST', `/hosts${q}`, body);
          if (!res.ok) return undo(res, `${body.name} could not be made`);
          made.push({ id, name: body.name });
        }
        for (const s of r.svcs.filter(s => s.box.checked)) {
          const hostName = m === 'merge' ? r.existing.name : r.name.value.trim();
          const body = { id: uuid(), name: uniqueSvc(slug(`${hostName}-${s.name}`)), protocol: 'tcp', ports: [String(s.port)], hosts: [id],
            description: `${s.name} on ${hostName}` };
          const res = await api('POST', `/services${q}`, body);
          if (!res.ok) return undo(res, `The service ${body.name} could not be made`);
        }
      }
      const members = rows.filter(r => r.mode?.value !== 'skip').map(r => (r.mode?.value === 'merge' ? r.existing.id : made.find(x => x.name === r.name.value.trim())?.id)).filter(Boolean);
      if (groupSel.value === 'new' && newGroup.value.trim()) {
        const res = await api('POST', `/host-groups${q}`, { id: uuid(), name: slug(newGroup.value), members });
        if (!res.ok) return undo(res, 'The group could not be made');
      } else if (groupSel.value && groupSel.value !== 'new') {
        const g = groups.find(x => x.id === groupSel.value);
        const res = await api('PUT', `/host-groups/${g.id}${q}`, { ...g, members: [...new Set([...(g.members || []), ...members])] }, { 'If-Match': `"${g.version}"` });
        if (!res.ok) return undo(res, `${g.name} could not be changed`);
      }
      const ap = await api('POST', '/apply', { changesets: [cs.data.id], note: summary.textContent });
      if (!ap.ok) return undo(ap, 'The change was not applied');
      afterWrite(ap);
      // The end says what came of it, and where to go next.
      fill(sh.body, el('section', { class: 'cfg-card' }, el('h3', { text: summary.textContent }),
        el('p', { class: 'dim', text: keep().startsWith(';') ? 'Confirm the change within the countdown to keep it.' : 'Applied directly: nothing running changes.' }),
        el('ul', {}, made.map(h => el('li', {}, el('a', { href: `#/hosts/${h.id}`, text: h.name })))),
        el('p', {}, el('a', { href: '#/filter-rules', text: 'Make a rule for them' }), ' · ',
          el('a', { href: '#/live/logs?q=' + encodeURIComponent('addr:' + devices.map(d => d.ip).join(',')), text: 'Their logged packets' }))));
      fill(sh.foot, el('button', { type: 'button', text: 'Close', onclick: () => Sheet.closeNow() }));
      toast(summary.textContent + keep());
    });
  };
})();
