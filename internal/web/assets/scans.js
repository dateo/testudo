// Devices → Scans (ADR 0012): start a scan by profile, see the scans of
// the last 30 days, and a scan's result: every host with how it stands
// against the scan before of the same target (new, changed, same), the
// hosts gone, and whether the model already names the address as a host.
// Any two scans compare: Compare with on a result, or Compare on two
// selected scans. The address says which scan is open and against which
// (#/live/scans?open=<id>&against=<id>).
(function () {
  'use strict';
  const pane = document.querySelector('.pane[data-pane="scans"]');
  if (!pane) return;
  const mk = (tag, cls, text) => { const n = document.createElement(tag); if (cls) n.className = cls; if (text != null) n.textContent = text; return n; };
  const get = async u => { const r = await fetch(u, { credentials: 'same-origin' }); const b = await r.json().catch(() => ({})); return { ok: r.ok, status: r.status, data: b }; };
  let built = false, list = null, result = null, profiles = [], scans = [];

  async function build() {
    built = true;
    const p = await get('/api/v1/scan-profiles');
    profiles = p.data?.profiles || [];
    const card = mk('section', 'card');
    const head = mk('div', 'card-head');
    head.append(mk('h2', '', 'Scan a network'));
    card.append(head);
    if (p.ok && !p.data.nmap) card.append(Empty.node('inventory.nmap'));
    else {
      const form = mk('form', 'scan-form');
      const target = mk('input');
      target.name = 'target';
      target.required = true;
      target.placeholder = '192.168.1.0/24, eth0 or zone:lan';
      target.setAttribute('aria-label', 'Address, network, interface or zone');
      target.autocomplete = 'off';
      target.spellcheck = false;
      const prof = mk('select');
      prof.setAttribute('aria-label', 'Profile');
      // Each profile says how much the targets notice; one that needs raw
      // sockets the daemon lacks is offered disabled.
      for (const x of profiles) {
        const o = mk('option', '', x.title + (x.intrusiveness ? ` · ${x.intrusiveness}` : ''));
        o.value = x.name; o.title = x.doc;
        if (x.available === false) { o.disabled = true; o.textContent += ' · needs raw sockets'; }
        prof.append(o);
      }
      prof.value = 'quick';
      const ports = mk('input');
      ports.placeholder = '22,80,443,8000-8100';
      ports.setAttribute('aria-label', 'Ports');
      ports.hidden = true;
      const doc = mk('p', 'dim');
      const paintDoc = () => { const x = profiles.find(y => y.name === prof.value); doc.textContent = x ? x.doc : ''; ports.hidden = prof.value !== 'ports'; };
      prof.onchange = paintDoc;
      paintDoc();
      const go = mk('button', 'primary', 'Scan');
      go.type = 'submit';
      const label = (text, ctl) => { const l = mk('label', 'scan-field'); l.append(mk('span', '', text), ctl); return l; };
      form.append(label('Address, network, interface or zone', target), label('Profile', prof), ports, go);
      form.onsubmit = ev => {
        ev.preventDefault();
        Feedback.busy(go, async () => {
          const r = await fetch('/api/v1/scans', { method: 'POST', credentials: 'same-origin', headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ target: target.value.trim(), profile: prof.value, ports: ports.value.trim() }) });
          const b = await r.json().catch(() => ({}));
          if (!r.ok) {
            const when = r.headers.get('Retry-After');
            return Feedback.error(`The scan did not start: ${b.message || 'HTTP ' + r.status}${when ? '' : ''}`);
          }
          Feedback.ok(`Scanning ${b.target}; it shows under Activity while it runs.`);
          loadList();
        });
      };
      card.append(form, doc);
    }
    list = mk('div');
    result = mk('div', 'scan-result');
    const lc = mk('section', 'card');
    const lh = mk('div', 'card-head');
    lh.append(mk('h2', '', 'Scans'), mk('span', 'muted', 'the last 30 days on this node'));
    lc.append(lh, list);
    pane.append(card, lc, result);
    await loadList();
  }

  let table = null;
  async function loadList() {
    const r = await get('/api/v1/scans');
    if (!r.ok) return list.replaceChildren(Empty.failed('The scans could not be read: ' + (r.data.message || 'HTTP ' + r.status), loadList));
    if (!table) {
      const title = n => profiles.find(p => p.name === n)?.title || n;
      table = dataTable({ id: 'scans', url: '#/live/scans', rowKey: s => s.id, sort: [{ id: 'started', desc: true }], facets: ['state', 'profile'],
        empty: { key: 'inventory.scans' },
        href: s => '#/live/scans?open=' + encodeURIComponent(s.id),
        onOpen: s => open(s.id),
        bulk: [{ label: 'Compare', run: rows => {
          if (rows.length !== 2) return Feedback.error('Select two scans to compare.');
          const [older, newer] = [...rows].sort((a, b) => Date.parse(a.started) - Date.parse(b.started));
          open(newer.id, older.id);
        } }],
        columns: [
          { key: 'started', label: 'Started', type: 'time' },
          { key: 'target', label: 'Target', type: 'address' },
          { key: 'profile', label: 'Profile', text: s => title(s.profile) },
          { key: 'state', label: 'State' },
          { key: 'hosts', label: 'Hosts up', type: 'number' },
          { key: 'actor', label: 'By' },
        ] });
      list.replaceChildren(table.el);
    }
    scans = r.data || [];
    table.set(scans);
  }

  async function open(id, against = '') {
    if (!id) { result.replaceChildren(); return; }
    const want = '#/live/scans?open=' + encodeURIComponent(id) + (against ? '&against=' + encodeURIComponent(against) : '');
    if (location.hash !== want) history.replaceState(null, '', want);
    const stop = result.childElementCount ? Feedback.updating(result) : Feedback.later(result, 6);
    const r = await get('/api/v1/scans/' + encodeURIComponent(id) + (against ? '?against=' + encodeURIComponent(against) : ''));
    stop();
    if (!r.ok) return result.replaceChildren(Empty.failed('The scan could not be read: ' + (r.data.message || 'HTTP ' + r.status), () => open(id, against)));
    const res = r.data, sc = res.scan;
    const card = mk('section', 'card');
    const head = mk('div', 'card-head');
    head.append(mk('h2', '', `${sc.target} · ${TQ.absolute(sc.started)}`));
    if (sc.state === 'running') {
      const stopBtn = mk('button', '', 'Stop');
      stopBtn.type = 'button';
      stopBtn.onclick = () => Feedback.busy(stopBtn, async () => {
        const x = await fetch('/api/v1/scans/' + encodeURIComponent(id), { method: 'DELETE', credentials: 'same-origin' });
        if (!x.ok) Feedback.error('The scan could not be stopped: HTTP ' + x.status);
        setTimeout(() => { loadList(); open(id); }, 800);
      });
      head.append(stopBtn);
    }
    // Compare with: the scan before by default, or any finished scan;
    // those of the same target first.
    const others = scans.filter(x => x.id !== sc.id && x.state === 'done')
      .sort((a, b) => (b.target === sc.target) - (a.target === sc.target) || Date.parse(b.started) - Date.parse(a.started));
    if (sc.state === 'done' && others.length) {
      const pick = mk('select');
      pick.setAttribute('aria-label', 'Compare with');
      const first = mk('option', '', 'the scan before');
      first.value = '';
      pick.append(first, ...others.map(x => { const o = mk('option', '', `${x.target} · ${TQ.absolute(x.started)}`); o.value = x.id; return o; }));
      pick.value = against;
      pick.onchange = () => open(id, pick.value);
      const l = mk('label', 'scan-field');
      l.append(mk('span', '', 'Compare with'), pick);
      head.append(l);
    }
    card.append(head);
    const sum = [`${sc.hosts} ${sc.hosts === 1 ? 'host' : 'hosts'} up`];
    const than = against ? 'since the scan compared' : 'since the scan before';
    if (res.previous) sum.push(`${res.new} new`, `${(res.gone || []).length} gone ${than}`);
    if (res.unknown) sum.push(`${res.unknown} not a host of the model yet`);
    card.append(mk('p', sc.state === 'failed' ? 'err' : 'dim', sc.state === 'failed' ? `It failed: ${sc.error}` : sc.state === 'running' ? 'It runs; the result comes when it ends.' : sum.join(' · ') + '.'));
    const STATUS = { new: 'new', changed: 'changed', same: '' };
    const asDevice = h => ({ ip: h.ip, mac: h.mac, hostname: h.hostname, vendor: h.vendor, ports: h.ports, services: h.services, os: h.os, os_family: h.os_family, os_accuracy: h.os_accuracy });
    const t = dataTable({ id: 'scan-hosts', rowKey: h => h.ip, sort: [{ id: 'ip', desc: false }], facets: ['status', 'vendor'],
      empty: { key: 'inventory.scanempty' },
      bulk: [{ label: 'Make hosts…', run: rows => window.convertToHosts(rows.map(asDevice)) }],
      actions: h => [{ label: h.host ? `Add to ${h.host_name}…` : 'Make a host…', run: () => window.convertToHosts([asDevice(h)]) }],
      columns: [
        { key: 'ip', label: 'Address', type: 'address', copy: true },
        { key: 'status', label: against ? 'Since the scan compared' : 'Since before', text: h => [STATUS[h.status] ?? '', ...(h.changes || [])].filter(Boolean).join(': ') },
        { key: 'host', label: 'Host', text: h => h.host_name || '', cell: h => h.host ? Object.assign(mk('a', '', h.host_name), { href: '#/hosts/' + h.host.id }) : mk('span', 'dim', 'not a host yet') },
        { key: 'hostname', label: 'Name' },
        { key: 'mac', label: 'Hardware', mono: true },
        { key: 'vendor', label: 'Vendor' },
        { key: 'ports', label: 'Open ports', text: h => (h.ports || []).join(', ') },
        { key: 'services', label: 'Answers', text: h => (h.services || []).join('; ') },
        { key: 'os', label: 'System', text: h => h.os ? (h.os_accuracy ? `${h.os} (${h.os_accuracy} %)` : h.os) : '' },
      ] });
    t.set(res.hosts || []);
    card.append(t.el);
    if ((res.gone || []).length) {
      card.append(mk('h3', '', against ? 'Gone since the scan compared' : 'Gone since the scan before'),
        mk('p', 'dim', res.gone.map(h => h.ip + (h.hostname ? ` (${h.hostname})` : '')).join(', ')));
    }
    result.replaceChildren(card);
  }

  const fromHash = () => {
    if (!location.hash.startsWith('#/live/scans')) return;
    const q = new URLSearchParams(location.hash.split('?')[1] || '');
    if (q.get('open') && built) open(q.get('open'), q.get('against') || '');
  };
  document.addEventListener('testudo:pane', async e => {
    if (e.detail !== 'scans') return;
    if (!built) await build(); else loadList();
    fromHash();
  });
  window.addEventListener('hashchange', fromHash);
  // A scan that ends refreshes the list while it shows.
  window.Testudo.onLive(snap => {
    const rev = snap.jobs?.rev;
    if (built && pane.classList.contains('active') && String(rev) !== pane.dataset.rev) { pane.dataset.rev = rev; loadList(); }
  });
})();
