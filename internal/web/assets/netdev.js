// Network device components (docs/design/components: PortTile, FrontPanel,
// LinkBadge, VlanChip and the VLAN cell, PoeMeter, DataSourceChip,
// NeighbourRow, PathHop, ConfigDiffRow, MismatchCallout; the device-kind
// icons of Iconography). Pure builders: they take data and return
// elements; the pages (netdev-pages.js) fetch and place them.
(function () {
  'use strict';
  const mk = (tag, cls, text) => { const n = document.createElement(tag); if (cls) n.className = cls; if (text != null) n.textContent = text; return n; };
  const NS = 'http://www.w3.org/2000/svg';
  const icon = name => {
    const s = document.createElementNS(NS, 'svg');
    s.setAttribute('class', 'i'); s.setAttribute('aria-hidden', 'true');
    const u = document.createElementNS(NS, 'use');
    u.setAttribute('href', '/static/vendor/lucide/sprite.svg#' + name);
    s.append(u);
    return s;
  };

  // ---- device kinds (Iconography)
  const KINDS = {
    switch: ['Switch', 'network'], router: ['Router', 'router'], firewall: ['Firewall', 'shield'], 'access-point': ['Access point', 'wifi'],
    phone: ['IP phone', 'phone'], printer: ['Printer', 'printer'], camera: ['Camera', 'cctv'], server: ['Server', 'server'],
  };
  const kindName = k => (KINDS[k] || ['Unknown', 'circle-help'])[0];
  const kindIcon = k => icon((KINDS[k] || ['', 'circle-help'])[1]);

  // ---- VLAN colour: one per VLAN, chart-((id mod 8)+1)
  const vlanClass = id => 'vl-' + ((Number(id) % 8) + 1);

  function vlanChip(id, name) {
    const c = mk('span', 'vlan-chip ' + vlanClass(id));
    c.append(mk('b', '', String(id)), name ? ' ' + name : '');
    return c;
  }

  // state: untagged, tagged, missing, none
  function vlanCell(state, vlan, port, onOpen) {
    const b = mk('button', 'vlan-cell ' + vlanClass(vlan) + (state !== 'none' ? ' vc-' + state : ''), { untagged: 'U', tagged: 'T', missing: '!', none: '' }[state]);
    b.type = 'button';
    b.setAttribute('aria-label', `VLAN ${vlan} on ${port}: ${{ untagged: 'untagged (access)', tagged: 'tagged (trunk)', missing: 'needed by Testudo, missing on the switch', none: 'not carried' }[state]}`);
    if (onOpen) b.addEventListener('click', onOpen);
    return b;
  }

  // ---- ports
  const speedWords = mbps => !mbps ? '' : mbps >= 1000 ? (mbps % 1000 ? (mbps / 1000).toFixed(1) : mbps / 1000) + ' Gbit/s' : mbps + ' Mbit/s';
  // errorPorts: the names of ports the checks found errors or half duplex
  // on (a counter alone says nothing about now).
  function portState(p, errorPorts) {
    if (p.admin === 'down') return 'disabled';
    if (p.oper === 'up' && errorPorts?.has(p.name)) return 'errors';
    return p.oper === 'up' ? 'up' : 'no-link';
  }
  const STATE_WORDS = { up: 'up', 'no-link': 'no link', disabled: 'disabled', errors: 'errors' };
  const isUplink = p => /^(te|tw|fo|hu|twe|xe|et)/i.test(p.name || '') || (p.speed_mbps || 0) >= 10000;

  // portTile(p, {colourBy, selected, onSelect, level}) - level 1..4 for speed or traffic
  function portTile(p, o = {}) {
    const st = portState(p, o.errorPorts);
    const pos = p.position || {};
    const label = pos.number != null ? String(pos.number) : String(p.if_index);
    const b = mk('button', `port-tile st-${st}` + (isUplink(p) ? ' uplink' : ''));
    b.type = 'button';
    b.dataset.ifIndex = p.if_index;
    const vlan = p.pvid || (p.untagged || [])[0];
    if (vlan && (o.colourBy === 'status' || o.colourBy === 'vlan' || !o.colourBy)) b.classList.add(vlanClass(vlan));
    if ((o.colourBy === 'speed' || o.colourBy === 'traffic') && o.level) b.classList.add('lv-' + o.level);
    // Colour by access role (network access): roleOf(p) is {cls, label}.
    const role = o.colourBy === 'role' && o.roleOf ? o.roleOf(p) : null;
    if (role) b.classList.add(...role.cls.split(' '));
    b.append(mk('span', 'pt-num', isUplink(p) ? (p.name || label).replace(/^([A-Za-z]{2})[A-Za-z]*([0-9/]*?)(\d+)$/, '$1$3') : label));
    if (p.poe && p.poe.status === 'delivering') b.append(mk('span', 'pt-dot'));
    if (p.aggregator) b.append(mk('span', 'pt-tag', 'LAG'));
    if (vlan) b.append(mk('span', 'pt-stripe'));
    b.setAttribute('aria-pressed', String(!!o.selected));
    const words = [p.name, STATE_WORDS[st], speedWords(p.speed_mbps), vlan ? (p.tagged?.length ? 'trunk, native VLAN ' : 'VLAN ') + vlan : '', role ? 'role ' + role.label : '',
      p.poe?.status === 'delivering' ? 'PoE delivering' : '', p.aggregator ? 'LAG member' : ''].filter(Boolean).join(', ');
    b.setAttribute('aria-label', words);
    b.title = words;
    if (o.onSelect) b.addEventListener('click', () => o.onSelect(p));
    return b;
  }

  // frontPanel(ports, {colourBy, selected, onSelect, levelOf}) - the device
  // as printed: per stack member, ports in their order, 48+ in two rows
  // (odd on top), uplinks apart. Returns { el, order }.
  function frontPanel(ports, o = {}) {
    const placed = ports.filter(p => p.position);
    const members = new Map();
    for (const p of placed) {
      const m = p.position.member || 1;
      if (!members.has(m)) members.set(m, { ports: [], uplinks: [] });
      members.get(m)[isUplink(p) ? 'uplinks' : 'ports'].push(p);
    }
    const order = placed.some(p => p.position.from === 'index') ? 'index' : placed.some(p => p.position.from === 'name') ? 'name' : 'entity';
    const el = mk('div', 'front-panel');
    el.setAttribute('role', 'group');
    el.setAttribute('aria-label', 'Front panel');
    const byPos = (a, b) => (a.position.slot || 0) - (b.position.slot || 0) || a.position.number - b.position.number;
    for (const [num, m] of [...members.entries()].sort((a, b) => a[0] - b[0])) {
      m.ports.sort(byPos);
      m.uplinks.sort(byPos);
      const rows = m.ports.length > 12 ? 2 : 1;
      const row = mk('div', 'fp-member');
      if (members.size > 1) row.append(mk('span', 'fp-member-label', num + '/'));
      const grid = mk('div', 'fp-grid');
      grid.style.setProperty('--rows', rows);
      // Two rows: odd numbers on top, even below, as printed.
      const seq = rows === 2 ? [...m.ports.filter(p => p.position.number % 2), ...m.ports.filter(p => !(p.position.number % 2))] : m.ports;
      if (rows === 2) {
        const top = m.ports.filter(p => p.position.number % 2), bottom = m.ports.filter(p => !(p.position.number % 2));
        grid.style.gridTemplateRows = 'auto auto';
        grid.style.gridAutoFlow = 'row';
        grid.style.gridTemplateColumns = `repeat(${Math.max(top.length, bottom.length)}, auto)`;
        for (const p of top) grid.append(portTile(p, { ...o, selected: o.selected === p.if_index, level: o.levelOf?.(p) }));
        for (let i = top.length; i < Math.max(top.length, bottom.length); i++) grid.append(mk('span'));
        for (const p of bottom) grid.append(portTile(p, { ...o, selected: o.selected === p.if_index, level: o.levelOf?.(p) }));
      } else {
        for (const p of seq) grid.append(portTile(p, { ...o, selected: o.selected === p.if_index, level: o.levelOf?.(p) }));
      }
      row.append(grid);
      if (m.uplinks.length) {
        const up = mk('div', 'fp-uplinks');
        up.style.setProperty('--rows', m.uplinks.length > 2 ? 2 : 1);
        for (const p of m.uplinks) up.append(portTile(p, { ...o, selected: o.selected === p.if_index, level: o.levelOf?.(p) }));
        row.append(up);
      }
      el.append(row);
    }
    // Arrow keys move along the panel.
    el.addEventListener('keydown', e => {
      if (!['ArrowLeft', 'ArrowRight', 'ArrowUp', 'ArrowDown'].includes(e.key)) return;
      const tiles = [...el.querySelectorAll('.port-tile')];
      const i = tiles.indexOf(document.activeElement);
      if (i < 0) return;
      const next = tiles[i + (e.key === 'ArrowLeft' || e.key === 'ArrowUp' ? -1 : 1)];
      if (next) { next.focus(); e.preventDefault(); }
    });
    return { el, order };
  }

  function frontLegend(colourBy, vlans, roles) {
    const l = mk('div', 'fp-legend');
    const swatch = cls => { const s = mk('span', 'port-tile ' + cls); s.setAttribute('aria-hidden', 'true'); return s; };
    if (colourBy === 'status' || !colourBy) {
      for (const [cls, t] of [['st-up', 'Up'], ['st-no-link', 'No link'], ['st-disabled', 'Disabled'], ['st-errors', 'Errors']]) {
        const it = mk('span'); it.append(swatch(cls), ' ', t); l.append(it);
      }
      const dot = mk('span'); dot.append(icon('zap'), ' PoE delivering'); l.append(dot);
    }
    if (colourBy === 'speed' || colourBy === 'traffic') {
      const words = colourBy === 'speed' ? ['100 Mbit/s or less', '1 Gbit/s', '10 Gbit/s', '25 Gbit/s and more'] : ['under 10 %', '10–40 %', '40–80 %', 'over 80 % of the link'];
      words.forEach((t, i) => { const it = mk('span'); it.append(swatch('lv-' + (i + 1)), ' ', t); l.append(it); });
    }
    for (const v of vlans || []) l.append(vlanChip(v.id, v.name));
    if (colourBy === 'role') {
      for (const [cls, t] of roles || []) { const it = mk('span'); it.append(swatch(cls), ' ', t); l.append(it); }
      const none = mk('span'); none.append(swatch(''), ' No session'); l.append(none);
    }
    return l;
  }

  function linkBadge(p) {
    if (p.oper !== 'up') return mk('span', 'link-badge lb-off', 'No link');
    const half = p.duplex === 'half';
    const words = speedWords(p.speed_mbps) + (p.duplex && (p.speed_mbps || 0) < 10000 && p.duplex !== 'unknown' ? ' · ' + p.duplex : '');
    return mk('span', 'link-badge' + (half ? ' lb-warn' : ''), words || 'Up');
  }

  function poeMeter(used, budget, threshold) {
    const pct = budget > 0 ? Math.round(used * 100 / budget) : 0;
    const m = mk('span', 'poe-meter' + (pct >= (threshold > 0 ? threshold : 80) ? ' pm-warn' : ''));
    const track = mk('span', 'pm-track');
    const fill = mk('span', 'pm-fill');
    fill.style.width = Math.min(100, pct) + '%';
    track.append(fill);
    track.setAttribute('role', 'img');
    track.setAttribute('aria-label', `${pct} % of the PoE budget`);
    m.append(track, `${used} of ${budget} W`);
    return m;
  }

  // ---- provenance
  const ago = t => {
    if (!t) return '';
    const s = Math.max(0, (Date.now() - new Date(t).getTime()) / 1000);
    return s < 90 ? Math.round(s) + ' s ago' : s < 5400 ? Math.round(s / 60) + ' min ago' : s < 172800 ? Math.round(s / 3600) + ' h ago' : Math.round(s / 86400) + ' days ago';
  };
  // sourceChip(method, readAt, everySec) - stale after three intervals
  function sourceChip(method, readAt, everySec) {
    const stale = readAt && everySec && (Date.now() - new Date(readAt).getTime()) / 1000 > 3 * everySec;
    const M = { snmpv3: ['key-round', 'SNMPv3', 'sc-good'], snmpv2c: ['key-round', 'SNMPv2c · community', 'sc-warn'], lldp: ['network', 'LLDP only', ''],
      arp: ['hash', 'ARP only', ''], controller: ['plug', 'Controller API', 'sc-api'] }[method] || ['circle-help', method || 'Unknown', ''];
    const c = mk('span', 'src-chip ' + (stale ? 'sc-stale' : M[2]));
    c.append(icon(stale ? 'clock' : M[0]), stale ? `Stale · read ${ago(readAt)}` : M[1] + (readAt ? ' · ' + ago(readAt) : ''));
    return c;
  }

  // ---- neighbours and paths
  function neighbourRow(nb) {
    const r = mk(nb.href ? 'a' : 'div', 'nb-row');
    if (nb.href) r.href = nb.href;
    const w = mk('span', 'nb-words');
    w.append(mk('span', 'nb-name', nb.name), mk('span', 'nb-what', [nb.model, nb.what].filter(Boolean).join(' · ')), mk('span', 'nb-ports', `${nb.localPort} · ${nb.remotePort || '–'}`));
    r.append(kindIcon(nb.kind), w);
    if (nb.down) r.append(mk('span', 'badge badge-danger', 'Link down'));
    else if (!nb.known) r.append(mk('span', 'badge', 'Not in Testudo'));
    return r;
  }

  // pathHops(location): the edge device first, Testudo last.
  function pathHops(loc) {
    const box = mk('div', 'path');
    const hop = (kind, name, place, link, last) => {
      const h = mk('div', 'path-hop');
      const ic = mk('span', 'ph-icon');
      ic.append(kindIcon(kind));
      h.append(ic, mk('span', 'ph-name', name));
      if (place) h.append(mk('span'), mk('span', 'ph-place', place));
      if (!last) { h.append(mk('span', 'ph-rule')); h.append(mk('span', 'ph-link', link || '')); }
      return h;
    };
    if (loc.host || loc.mac) {
      box.append(hop('server', loc.host?.name || loc.ip || loc.mac, [loc.ip, loc.mac].filter(Boolean).join(' · '),
        [loc.port, loc.mode, loc.vlan ? 'VLAN ' + loc.vlan : ''].filter(Boolean).join(' · ') + (loc.behind_ap ? ' · behind ' + loc.behind_ap : '')));
    }
    // Each hop's link: the port it leaves by › the port the next one
    // enters on (Testudo's for the last), and what the link carries.
    const path = loc.path || [];
    path.forEach((h, i) => {
      const next = i + 1 < path.length ? path[i + 1].in : loc.testudo_port;
      box.append(hop('switch', h.name, '', [h.out ? h.out + (next ? ' › ' + next : '') : '', h.trunk ? 'trunk ' + (h.vlans || []).join(', ') : '', speedWords(h.speed_mbps)].filter(Boolean).join(' · ')));
    });
    if (loc.testudo_port) box.append(hop('firewall', 'Testudo', [loc.interface || loc.testudo_port, loc.zone ? 'zone ' + loc.zone : ''].filter(Boolean).join(' · '), '', true));
    return box;
  }

  // ---- configuration
  function diffRows(rows, when) {
    const box = mk('div', 'diff-rows');
    for (const r of rows) {
      const d = mk('div', 'diff-row');
      d.append(mk('span', 'dr-setting', r.path), mk('span', 'dr-before', '− ' + (r.before || '–')), mk('span', 'dr-after', '+ ' + (r.after || '–')),
        mk('span', 'dr-when', [r.at || when, r.effect].filter(Boolean).join(' · ')));
      box.append(d);
    }
    return box;
  }

  // mismatch(finding, {onIntended(f), onFix(f, action)}) - a finding of the
  // checks; a fix action carries the change that makes it.
  function mismatch(f, o = {}) {
    const box = mk('section', 'mismatch' + (f.severity === 'error' ? ' mm-danger' : '') + (f.intended ? ' mm-intended' : ''));
    box.setAttribute('aria-label', f.title);
    const head = mk('p');
    head.style.margin = '0';
    head.append(mk('b', '', f.title + (f.intended ? ' (intended)' : '') + '. '), f.consequence);
    box.append(head);
    if (f.testudo || f.other) {
      const dl = mk('dl', 'mm-sides');
      if (f.testudo) dl.append(mk('dt', '', 'Testudo'), mk('dd', '', f.testudo));
      // The device's side, without its name again ("sw-core-01 Gi1/0/19 …").
      const other = f.device_name && f.other.startsWith(f.device_name + ' ') ? f.other.slice(f.device_name.length + 1) : f.other;
      if (f.other) dl.append(mk('dt', '', f.device_name || 'The device'), mk('dd', '', other));
      box.append(dl);
    }
    if (f.intended?.reason) box.append(mk('p', 'fp-note', 'Marked as intended: ' + f.intended.reason));
    const acts = mk('div', 'mm-actions');
    for (const a of f.actions || []) {
      if (a.kind === 'copy') {
        const pre = mk('pre', 'mm-command', a.command);
        const b = mk('button', 'btn btn-sm', a.label);
        b.type = 'button';
        b.addEventListener('click', async () => {
          try { await navigator.clipboard.writeText(a.command); window.Feedback?.ok('Copied. Run it on the device; Testudo does not change devices.'); } catch { pre.focus(); }
        });
        box.append(pre);
        acts.append(b);
      } else if (a.kind === 'testudo' && a.href) {
        const l = mk('a', 'btn btn-sm', a.label);
        l.href = a.href;
        acts.append(l);
      } else if (a.kind === 'fix' && a.write && o.onFix) {
        const b = mk('button', 'btn btn-sm btn-primary', a.label);
        b.type = 'button';
        b.addEventListener('click', () => o.onFix(f, a, b));
        acts.append(b);
      } else if (a.kind === 'intended' && !f.intended && o.onIntended) {
        const b = mk('button', 'btn btn-sm', a.label);
        b.type = 'button';
        b.addEventListener('click', () => o.onIntended(f));
        acts.append(b);
      }
    }
    if (acts.children.length) box.append(acts);
    return box;
  }

  window.NetDev = { icon, kindIcon, kindName, vlanClass, vlanChip, vlanCell, portState, portTile, frontPanel, frontLegend, linkBadge, poeMeter,
    sourceChip, neighbourRow, pathHops, diffRows, mismatch, speedWords, isUplink, ago };
})();
