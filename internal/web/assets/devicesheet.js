// A device and what every source said about it (docs/integration/
// adr-journeys.md, step 3.4): the resolved fields with where each comes
// from ("from nmap, 2 h ago, 96 %"), and every evidence entry, history
// included. Who uses the device is shown only with view.personal.
(function () {
  'use strict';
  const mk = (tag, cls, text) => { const n = document.createElement(tag); if (cls) n.className = cls; if (text != null) n.textContent = text; return n; };
  const SOURCE = {
    manual: 'entered by hand', host: 'its host', arp: 'ARP', 'arp-sweep': 'ARP sweep', icmp: 'ping', passive: 'traffic',
    dhcp: 'DHCP', dhcp_fp: 'DHCP vendor class', mdns: 'mDNS', netbios: 'NetBIOS', rdns: 'reverse DNS', lldp: 'LLDP',
    snmp: 'SNMP', nmap: 'nmap', 'tcp-probe': 'TCP probe', 'udp-probe': 'UDP probe', nac: 'NAC', identity: 'identity map',
    mac_table: 'switch MAC table', classifier: 'a guess from its ports and vendor',
  };
  const ATTR = [
    ['name', 'Name', d => d.hostname], ['os', 'Operating system', d => d.os], ['os_family', 'OS family', d => d.os_family],
    ['kind', 'Kind', d => d.device_type], ['vendor', 'Vendor', d => d.vendor], ['mac', 'Hardware address', d => d.mac],
    ['user', 'User', d => d.user], ['nac_identity', '802.1X identity', d => d.nac_identity], ['nac_role', 'NAC role', d => d.nac_role],
    ['switch', 'Switch', d => d.switch], ['switch_port', 'Port', d => d.switch_port], ['vlan', 'VLAN', d => d.vlan || ''],
    ['client_id', 'DHCP client ID', d => d.client_id], ['dhcp_vendor', 'DHCP vendor class', d => d.dhcp_vendor],
    ['dhcp_fingerprint', 'DHCP options asked for', d => d.dhcp_fingerprint],
    ['certificate', 'Client certificate', d => d.certificate], ['attached_mac', 'Private MACs attached', d => (d.attached_macs || []).join('; ')],
  ];
  const sourceWord = s => SOURCE[s] || s;
  // provenanceText is "from nmap, 2 h ago, 96 %".
  window.provenanceText = p => p ? `from ${sourceWord(p.source)}, ${TQ.ago(p.at)}${p.confidence && p.confidence < 100 ? `, ${p.confidence} %` : ''}` : '';

  function section(title) {
    const s = mk('section', 'an-sec');
    s.append(mk('h3', 'an-sec-title', title));
    return s;
  }

  // openDevice opens a device by ID or address; nav is the list's
  // { position, step, onClose } for previous and next.
  // quarantineDevice puts a device's MAC into NAC quarantine (J9): its
  // endpoint is marked so (made when there is none), and the switch
  // authenticates it again into the quarantine role.
  window.quarantineDevice = async function (d, reason) {
    if (!d.mac) return Feedback.error('Quarantine needs the device\'s hardware address.');
    if (!await Feedback.confirm({ title: `Quarantine ${d.hostname || d.ip || d.mac}?`, confirmLabel: 'Quarantine', danger: true,
      body: 'Its switch authenticates it again, and NAC gives it the quarantine role until someone releases it.' })) return;
    const eps = (await api('GET', '/nac-endpoints')).data;
    const ep = (eps?.items || eps || []).find(e => (e.mac || '').toLowerCase() === d.mac.toLowerCase());
    const name = (d.hostname || d.mac).toLowerCase().replace(/[^a-z0-9._-]+/g, '-').replace(/^-+|-+$/g, '').slice(0, 60) || 'endpoint';
    const body = { ...(ep || { name, scope: 'global', mac: d.mac.toLowerCase() }), quarantined: true, quarantined_by: 'the console',
      quarantined_at: new Date().toISOString(), quarantine_reason: (reason || 'quarantined from the device').slice(0, 250) };
    const r = ep ? await api('PUT', `/nac-endpoints/${ep.id}`, body, { 'If-Match': `"${ep.version}"` }) : await api('POST', '/nac-endpoints', body);
    if (!r.ok) return Feedback.error('Not quarantined: ' + (r.data?.message || r.status));
    afterWrite(r);
  };

  // whoIs is what the inventory and the model know of an address, as a
  // section for another sheet (an anomaly, a threat hit; J9): the device,
  // its host, user, switch port and NAC role, Open and Quarantine; an
  // unknown address offers Identify.
  window.whoIs = async function (addr) {
    const sec = mk('section', 'an-sec who-is');
    sec.append(mk('h3', 'an-sec-title', 'Who is ' + addr));
    const r = await fetch('/api/devices/' + encodeURIComponent(addr), { credentials: 'same-origin' });
    const row = mk('div', 'sheet-actions');
    if (!r.ok) {
      sec.append(mk('p', 'dim', 'Unknown device: no source has seen this address.'));
      const id = mk('button', 'btn', 'Identify');
      id.type = 'button';
      id.onclick = () => window.newHostFrom?.({ name: '', addresses: [addr] });
      row.append(id);
      sec.append(row);
      return sec;
    }
    const d = await r.json();
    const host = window.hostFor?.(d.ip, d.mac, d.id);
    const facts = [d.hostname || d.ip, d.mac, host ? 'host ' + host.name : 'not a host', d.user ? 'used by ' + d.user : '',
      d.switch_port ? `${d.switch || ''} ${d.switch_port}`.trim() + (d.vlan ? ' · VLAN ' + d.vlan : '') : '', d.nac_role ? 'NAC role ' + d.nac_role : ''].filter(Boolean);
    sec.append(mk('p', '', facts.join(' · ')));
    const open = mk('button', 'btn', 'Open the device');
    open.type = 'button';
    open.onclick = () => window.openDevice(d.id);
    row.append(open);
    if (d.mac) {
      const q = mk('button', 'btn', 'Quarantine');
      q.type = 'button';
      q.onclick = () => window.quarantineDevice(d);
      row.append(q);
    }
    sec.append(row);
    return sec;
  };

  window.openDevice = async function (id, nav) {
    let d;
    try {
      const r = await fetch('/api/devices/' + encodeURIComponent(id), { credentials: 'same-origin' });
      if (r.status === 401) return window.toLogin?.();
      if (!r.ok) throw new Error((await r.text()) || `The server answered ${r.status}`);
      d = await r.json();
    } catch (e) { Feedback.error('This device could not be read: ' + e.message); return; }
    const sh = Sheet.open({ label: d.hostname || d.ip, kind: 'Device', icon: 'monitor-smartphone',
      position: nav?.position || undefined, step: nav?.step, onClose: nav?.onClose });
    const t = mk('div', 'sheet-title');
    t.append(mk('h2', '', d.hostname || d.ip || d.id));
    const facts = mk('div', 'sheet-facts');
    for (const f of [(d.addresses || []).join(', ') || d.ip, d.mac, d.os, d.switch_port ? `${d.switch || ''} ${d.switch_port}`.trim() : '']) {
      if (f) facts.append(mk('span', 'sheet-fact mono', f));
    }
    facts.append(mk('span', 'sheet-fact', `seen ${TQ.ago(d.last_seen)}`));
    if (d.merge_id) facts.append(mk('span', 'sheet-fact', `${d.members.length} devices merged`));
    sh.head.append(t, facts);
    const actions = mk('div', 'sheet-actions');
    if (d.mac) {
      const q = mk('button', 'btn', 'Quarantine');
      q.type = 'button';
      q.onclick = () => window.quarantineDevice(d);
      actions.append(q);
    }
    if (d.merge_id) {
      const sep = mk('button', 'btn', 'Separate');
      sep.type = 'button';
      sep.onclick = () => window.separateDevices(d.merge_id);
      actions.append(sep);
    }
    if (actions.children.length) sh.head.append(actions);

    // What it is: each resolved field and where it comes from.
    const s1 = section('What it is');
    const tbl = mk('table', 'cfg-table kv');
    for (const [attr, label, get] of ATTR) {
      const v = get(d);
      if (v === '' || v == null) continue;
      const tr = mk('tr');
      const td = mk('td');
      td.append(mk('span', attr === 'mac' || attr.startsWith('dhcp') || attr === 'client_id' ? 'mono' : '', String(v)));
      const p = d.provenance?.[attr];
      if (p) td.append(mk('div', 'dim', window.provenanceText(p)));
      tr.append(mk('th', '', label), td);
      tbl.append(tr);
    }
    if ((d.open_ports || []).length) {
      const tr = mk('tr');
      tr.append(mk('th', '', 'Open ports'), mk('td', 'mono', d.open_ports.join(', ')));
      tbl.append(tr);
    }
    for (const svc of d.services || []) {
      const tr = mk('tr');
      tr.append(mk('th', '', 'Answers'), mk('td', 'mono', svc));
      tbl.append(tr);
    }
    s1.append(tbl);
    if (d.personal_hidden) s1.append(mk('p', 'dim', 'Who uses it is left out: that needs permission to see personal data (view.personal on discovery).'));
    sh.body.append(s1);

    // Everything said about it, newest first; closed entries are history.
    const s2 = section('Evidence');
    const ev = mk('table', 'cfg-table');
    const head = mk('tr');
    const merged = !!d.merge_id;
    for (const h of ['Field', 'Value', 'From', 'Confidence', 'Last said', 'Until', ...(merged ? ['Of device'] : [])]) head.append(mk('th', '', h));
    ev.append(head);
    for (const e of d.evidence || []) {
      const tr = mk('tr', e.until ? 'dim' : '');
      const label = (ATTR.find(a => a[0] === e.attr) || [, e.attr])[1];
      tr.append(mk('td', '', label), mk('td', 'mono', e.value), mk('td', '', sourceWord(e.source) + (e.reporter ? ` (${e.reporter})` : '')),
        mk('td', '', e.confidence + ' %'), mk('td', '', TQ.ago(e.last)), mk('td', '', e.until ? TQ.ago(e.until) : 'holds'));
      if (merged) tr.append(mk('td', 'mono', (e.device || '').slice(0, 8)));
      ev.append(tr);
    }
    s2.append(ev);
    sh.body.append(s2);
  };
})();

// Merging devices that are one machine (docs/integration/adr-journeys.md,
// I2): suggestions with the evidence behind them, a merge sheet with a
// choice per field where the devices disagree, and Separate on a merged
// device. A merge is a model object (device_merge): it applies like any
// change, and deleting it separates the devices with nothing lost.
(function () {
  'use strict';
  const mk = (tag, cls, text) => { const n = document.createElement(tag); if (cls) n.className = cls; if (text != null) n.textContent = text; return n; };
  const FIELDS = [['name', 'Name', d => d.hostname], ['os', 'Operating system', d => d.os], ['kind', 'Kind', d => d.device_type],
    ['vendor', 'Vendor', d => d.vendor], ['mac', 'Hardware address', d => d.mac]];
  const send = async (method, url, body, headers = {}) => {
    const r = await fetch(url, { method, credentials: 'same-origin', headers: { 'Content-Type': 'application/json', ...headers }, body: body ? JSON.stringify(body) : undefined });
    if (!r.ok) throw new Error((await r.text()) || `The server answered ${r.status}`);
    return r;
  };
  // done says what happened: a change that alters nothing running applies
  // at once (ADR 0017); one that does waits for the confirmation.
  const done = (r, what) => Feedback.ok(r.headers.get('Testudo-Pending')
    ? `${what}. Confirm it in the bar at the top, or it rolls back.` : `${what}.`);
  const label = d => d.hostname || d.ip || d.mac || d.id;

  // openMerge opens the merge of devices (two or more device views).
  window.openMerge = function (devices, reasons) {
    if (!devices || devices.length < 2) return Feedback.error('Merging needs two devices or more.');
    const sh = Sheet.open({ label: 'Merge ' + devices.map(label).join(' and '), kind: 'Device merge', icon: 'link' });
    const t = mk('div', 'sheet-title');
    t.append(mk('h2', '', 'These are one machine'));
    sh.head.append(t);
    if (reasons?.length) {
      const why = mk('ul', 'merge-why');
      for (const r of reasons) why.append(mk('li', '', r));
      sh.body.append(mk('p', 'dim', 'Suggested because of:'), why);
    }
    sh.body.append(mk('p', 'dim', 'Each device keeps what was said about it: separating them later loses nothing. Where they disagree, choose which one the merged device shows.'));
    const choices = {};
    const tbl = mk('table', 'cfg-table kv');
    for (const [attr, name, get] of FIELDS) {
      const vals = devices.map(get);
      if (new Set(vals.filter(Boolean)).size < 2) continue;
      const tr = mk('tr');
      const td = mk('td');
      const group = 'merge-' + attr;
      const fs = mk('fieldset', 'merge-choice');
      fs.append(mk('legend', 'visually-hidden', name));
      const auto = mk('label');
      const r0 = Object.assign(mk('input'), { type: 'radio', name: group, checked: true });
      r0.onchange = () => { delete choices[attr]; };
      auto.append(r0, ' by precedence');
      fs.append(auto);
      devices.forEach((d, i) => {
        if (!vals[i]) return;
        const l = mk('label');
        const r = Object.assign(mk('input'), { type: 'radio', name: group });
        r.onchange = () => { choices[attr] = d.id; };
        l.append(r, ' ', vals[i]);
        fs.append(l);
      });
      td.append(fs);
      tr.append(mk('th', '', name), td);
      tbl.append(tr);
    }
    if (tbl.children.length) sh.body.append(tbl);
    const go = mk('button', 'btn btn-primary', 'Merge');
    go.type = 'button';
    go.onclick = () => Feedback.busy(go, async () => {
      try {
        done(await send('POST', '/api/v1/device-merges', { name: ('merge-' + label(devices[0])).replace(/[^A-Za-z0-9._-]/g, '-').slice(0, 63),
          devices: devices.map(d => d.id), choices }), 'Merged');
        Sheet.close();
        window.refreshDeviceSuggestions?.();
      } catch (e) { Feedback.error('Not merged: ' + e.message); }
    });
    sh.foot.append(go);
  };

  // separate deletes a merge.
  window.separateDevices = async function (mergeID) {
    if (!await Feedback.confirm({ title: 'Separate these devices?', confirmLabel: 'Separate',
      body: 'Each shows on its own again, with everything said about it.' })) return;
    try {
      // A delete names the version it removes.
      const url = '/api/v1/device-merges/' + encodeURIComponent(mergeID);
      const m = await (await send('GET', url)).json();
      done(await send('DELETE', url, null, { 'If-Match': `"${m.version}"` }), 'Separated');
      Sheet.close();
    } catch (e) { Feedback.error('Not separated: ' + e.message); }
  };

  // The suggestions above the device list.
  window.refreshDeviceSuggestions = async function () {
    const box = document.getElementById('device-suggestions');
    if (!box) return;
    let list = [];
    try { list = await (await send('GET', '/api/devices/suggestions')).json(); } catch { list = []; }
    box.replaceChildren();
    box.hidden = !list.length;
    if (!list.length) return;
    box.className = 'fb-banner merge-suggestions';
    box.append(mk('strong', '', list.length === 1 ? 'One pair of devices may be one machine' : `${list.length} pairs of devices may be one machine`));
    const ul = mk('ul');
    for (const s of list.slice(0, 5)) {
      const li = mk('li');
      const names = s.devices.map(label).join(' and ');
      li.append(names, mk('span', 'dim', ': ' + s.reasons.join('; ') + ' '));
      const b = mk('button', 'btn btn-sm', 'Merge…');
      b.type = 'button';
      b.onclick = () => window.openMerge(s.devices, s.reasons);
      li.append(b);
      ul.append(li);
    }
    box.append(ul);
  };
})();
