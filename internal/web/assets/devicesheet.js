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
    sh.head.append(t, facts);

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
    for (const h of ['Field', 'Value', 'From', 'Confidence', 'Last said', 'Until']) head.append(mk('th', '', h));
    ev.append(head);
    for (const e of d.evidence || []) {
      const tr = mk('tr', e.until ? 'dim' : '');
      const label = (ATTR.find(a => a[0] === e.attr) || [, e.attr])[1];
      tr.append(mk('td', '', label), mk('td', 'mono', e.value), mk('td', '', sourceWord(e.source) + (e.reporter ? ` (${e.reporter})` : '')),
        mk('td', '', e.confidence + ' %'), mk('td', '', TQ.ago(e.last)), mk('td', '', e.until ? TQ.ago(e.until) : 'holds'));
      ev.append(tr);
    }
    s2.append(ev);
    sh.body.append(s2);
  };
})();
