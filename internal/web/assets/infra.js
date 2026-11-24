// The sheets of the network devices SNMP reports (ADR 0018): a device
// with its ports, neighbours, VLANs and ARP table, a host on its switch
// port, and the classification of either (model kind device_class). The
// topology's inspector opens them (InfraSheet.device, InfraSheet.host);
// the map itself is the topology's Physical view (docs/design/topology).
(function () {
  'use strict';
  const get = async u => { const r = await fetch(u, { credentials: 'same-origin' }); const b = await r.json().catch(() => ({})); return { ok: r.ok, status: r.status, data: b }; };
  const vlans = l => (l || []).join(', ');
  // ---- what a device is, and its icon (Lucide, from the console's sprite)
  const CLASSES = {
    router: ['Router', 'router'],
    switch: ['Switch', 'network'],
    firewall: ['Firewall', 'brick-wall'],
    'access-point': ['Access point', 'wifi'],
    'wireless-controller': ['Wireless controller', 'radio-tower'],
    'load-balancer': ['Load balancer', 'split'],
    server: ['Server', 'server'],
    workstation: ['Workstation', 'monitor'],
    printer: ['Printer', 'printer'],
    phone: ['Phone', 'smartphone'],
    camera: ['Camera', 'cctv'],
    iot: ['IoT device', 'cpu'],
    'console-server': ['Console server', 'terminal'],
    storage: ['Storage', 'hard-drive'],
    hypervisor: ['Hypervisor', 'layers'],
    host: ['Host', 'monitor-smartphone'],
    other: ['Other', 'circle-help'],
  };
  const className = c => (CLASSES[c] || CLASSES.other)[0];

  // ---- classification: one device_class object per device or host,
  // matched by the key the map knows it by (a device's id, a host's MAC).
  async function classifier(match, current, isSet, name) {
    const wrap = el('section', { class: 'cfg-card' }, el('h3', { text: 'Classification' }));
    const sel = el('select', { 'aria-label': 'Class' }, Object.entries(CLASSES).map(([k, [label]]) => el('option', { value: k, text: label })));
    sel.value = current || 'other';
    const nameIn = el('input', { type: 'text', value: name || '', placeholder: 'as the device calls itself', 'aria-label': 'Name on the map' });
    const list = await api('GET', '/device-classes');
    const have = (list.ok ? list.data || [] : []).find(c => (c.match || '').toLowerCase() === match.toLowerCase());
    const save = el('button', { type: 'button', class: 'primary', text: 'Save' });
    const reset = el('button', { type: 'button', text: 'Derive it again', hidden: !have });
    const note = el('p', { class: 'dim', text: isSet ? 'Classified by hand.' : 'Derived from what the device reports; save to set it.' });
    save.onclick = () => Feedback.busy(save, async () => {
      const body = { name: ('class-' + match).toLowerCase().replace(/[^a-z0-9._-]+/g, '-').slice(0, 63), match, class: sel.value,
        display_name: nameIn.value.trim() };
      const res = have ? await api('PUT', '/device-classes/' + have.id, { ...have, ...body }, { 'If-Match': `"${have.version}"` })
        : await api('POST', '/device-classes', { id: uuid(), ...body });
      if (!res.ok) return toast(problem(res, 'The classification was not saved'), 'err');
      afterWrite(res);
      toast('Classified as ' + className(sel.value) + keep());
      document.dispatchEvent(new CustomEvent('testudo:infra-changed'));
    });
    reset.onclick = () => Feedback.busy(reset, async () => {
      const res = await api('DELETE', '/device-classes/' + have.id, undefined, { 'If-Match': `"${have.version}"` });
      if (!res.ok) return toast(problem(res, 'The classification was not removed'), 'err');
      afterWrite(res);
      document.dispatchEvent(new CustomEvent('testudo:infra-changed'));
    });
    wrap.append(el('div', { class: 'conv-fields' }, el('label', { class: 'cfg-field' }, el('span', { class: 'lbl', text: 'Class' }), sel),
      el('label', { class: 'cfg-field' }, el('span', { class: 'lbl', text: 'Name on the map' }), nameIn)), note, el('p', {}, save, ' ', reset));
    return wrap;
  }

  async function openHost(macAddr) {
    const h = map?.hosts.find(x => x.mac === macAddr);
    if (!h) return;
    const dev = map.devices.find(d => d.id === h.device);
    const title = h.name || h.ip || h.mac;
    const sh = Sheet.open({ label: title });
    sh.head.append(el('h2', { text: title }));
    const kv = (k, v) => v ? el('tr', {}, el('th', { text: k }), el('td', { text: v })) : null;
    sh.body.append(el('table', { class: 'cfg-table kv' }, el('tbody', {},
      kv('Class', className(h.class) + (h.class_set ? ' (set by hand)' : '')), kv('Hardware', h.mac), kv('Address', h.ip),
      kv('Switch', dev?.name || h.device), kv('Port', h.port), kv('VLAN', h.vlan ? String(h.vlan) : ''))),
    await classifier(h.mac, h.class, h.class_set, h.name));
  }

  // The device sheet: identity, classification, then the port table with
  // VLANs, the neighbour and the hosts of each port, then neighbours, VLANs
  // and ARP.
  async function openDevice(id) {
    const r = await get('/api/v1/infra-devices/' + encodeURIComponent(id));
    const node = map?.devices.find(d => d.id === id);
    const title = node?.name || id;
    const sh = Sheet.open({ label: title, pageHref: r.ok ? '#/live/netdev-device?id=' + encodeURIComponent(id) : undefined });
    sh.head.append(el('h2', { text: title }));
    if (r.ok) sh.head.append(el('a', { class: 'btn btn-sm', href: '#/live/netdev-device?id=' + encodeURIComponent(id), text: 'Open the device' }));
    if (!r.ok) {
      if (r.status === 404) {
        sh.body.append(Empty.node('infra.unpolled'));
        if (node) sh.body.append(await classifier(node.id, node.class, node.class_set, node.class_set ? node.name : ''));
      } else {
        sh.body.append(Empty.failed('The device could not be read: ' + (r.data.message || 'HTTP ' + r.status)));
      }
      return;
    }
    const d = r.data;
    const kv = (k, v) => v ? el('tr', {}, el('th', { text: k }), el('td', { text: v })) : null;
    sh.body.append(el('table', { class: 'cfg-table kv' }, el('tbody', {},
      kv('Class', node ? className(node.class) + (node.class_set ? ' (set by hand)' : ' (derived)') : ''),
      kv('Address', d.address), kv('System', d.system?.descr), kv('Object id', d.system?.object_id), kv('Location', d.system?.location),
      kv('Contact', d.system?.contact), kv('Up for', d.system?.uptime), kv('Chassis id', d.chassis_id),
      kv('Model', [d.chassis?.vendor, d.chassis?.model].filter(Boolean).join(' ')), kv('Serial', d.chassis?.serial),
      kv('Firmware', d.chassis?.firmware || d.chassis?.software), kv('Polled', `${TQ.absolute(d.polled_at)} with ${d.profile} in ${d.took || '?'}`),
      kv('Not reported', (d.missing || []).join(', ')))));
    if (node) sh.body.append(await classifier(node.id, node.class, node.class_set, node.class_set ? node.name : ''));
    const nbOf = {}, hostsOf = {};
    for (const n of d.neighbors || []) (nbOf[n.if_index] ||= []).push(`${n.sys_name || n.chassis_id} ${n.port_id || ''}`.trim());
    for (const h of (map?.hosts || []).filter(h => h.device === id)) (hostsOf[h.port] ||= []).push(h.name || h.ip || h.mac);
    const macs = {};
    for (const e of d.fdb || []) if (e.status !== 'self') macs[e.if_index] = (macs[e.if_index] || 0) + 1;
    const ports = (d.ports || []).filter(p => p.type !== 24).map(p => ({ ...p, state: `${p.admin || '?'}/${p.oper || '?'}`,
      neighbour: (nbOf[p.if_index] || []).join('; '), hosts: (hostsOf[p.name] || []).join(', '), macs: macs[p.if_index] || 0 }));
    const pt = dataTable({ id: 'infra-ports', rowKey: p => p.if_index, sort: [{ id: 'if_index', desc: false }], facets: ['oper'],
      empty: { key: 'infra.ports' },
      columns: [
        { key: 'name', label: 'Port' },
        { key: 'alias', label: 'Description' },
        { key: 'state', label: 'Admin/oper' },
        { key: 'speed_mbps', label: 'Mb/s', type: 'number' },
        { key: 'pvid', label: 'Native VLAN', type: 'number' },
        { key: 'untagged', label: 'Untagged', text: p => vlans(p.untagged) },
        { key: 'tagged', label: 'Tagged', text: p => vlans(p.tagged) },
        { key: 'neighbour', label: 'Neighbour' },
        { key: 'macs', label: 'MACs', type: 'number' },
        { key: 'hosts', label: 'Hosts' },
        { key: 'mac', label: 'Hardware', mono: true },
        { key: 'if_index', label: 'ifIndex', type: 'number' },
      ] });
    pt.set(ports);
    sh.body.append(el('h3', { text: 'Ports' }), pt.el);
    if ((d.neighbors || []).length) {
      sh.body.append(el('h3', { text: 'Neighbours' }), el('table', { class: 'cfg-table' }, el('tbody', {},
        ...d.neighbors.map(n => el('tr', {}, el('td', { text: n.local_port || '' }), el('td', { text: n.protocol }),
          el('td', { text: n.sys_name || n.chassis_id }), el('td', { text: n.port_id || n.port_descr || '' }),
          el('td', { class: 'mono', text: (n.management || []).join(', ') }))))));
    }
    if ((d.vlans || []).length) {
      sh.body.append(el('h3', { text: 'VLANs' }), el('p', { text: d.vlans.map(v => v.name ? `${v.id} ${v.name}` : String(v.id)).join(' · ') }));
    }
    if ((d.arp || []).length) {
      sh.body.append(el('h3', { text: `ARP and neighbour table (${d.arp.length})` }), el('p', { class: 'mono dim',
        text: d.arp.slice(0, 300).map(a => `${a.ip} ${a.mac}`).join(' · ') }));
    }
  }

  // The newest map, for names and the hosts of each port.
  let map = null;
  async function mapNow() {
    const r = await get('/api/v1/infra');
    const m = r.ok ? r.data.map || {} : {};
    map = { devices: m.devices || [], links: m.links || [], hosts: m.hosts || [] };
    return map;
  }
  window.InfraSheet = {
    device: async id => { await mapNow(); return openDevice(id); },
    host: async mac => { await mapNow(); return openHost(mac); },
    classes: CLASSES,
    className,
  };
})();
