// Objects › Consistency (docs/integration/adr-journeys.md, ADR I5): where
// the model disagrees with itself or with what the network shows. Each
// finding names both sides and what follows; a fix applies its change as
// one change set, "Mark as intended" keeps it visible, marked so.
(function () {
  'use strict';
  const pane = document.querySelector('.pane[data-pane="consistency"]');
  if (!pane) return;
  const mk = (tag, cls, text) => { const n = document.createElement(tag); if (cls) n.className = cls; if (text != null) n.textContent = text; return n; };
  const N = () => window.NetDev;
  const call = async (method, url, body, headers = {}) => {
    const r = await fetch(url, { method, credentials: 'same-origin', headers: { 'Content-Type': 'application/json', ...headers }, body: body ? JSON.stringify(body) : undefined });
    const data = r.status === 204 ? null : await r.json().catch(() => null);
    return { ok: r.ok, status: r.status, data, headers: r.headers };
  };

  async function load() {
    const r = await call('GET', '/api/v1/consistency');
    const head = mk('header');
    head.append(mk('h2', '', 'Consistency'), mk('p', 'muted', 'Where the model disagrees with itself or with what the network shows. Checked every five minutes; this page asks now.'));
    const box = mk('div', 'nd-findings');
    if (!r.ok) box.append(mk('p', 'err', r.data?.message || `The checks could not run (HTTP ${r.status}).`));
    const list = r.data?.findings || [];
    if (r.ok && !list.length) box.append(Empty.node('objects.consistent', { compact: true }));
    for (const f of list) box.append(N().mismatch(f, { onIntended: intended, onFix: fix }));
    pane.replaceChildren(head, box);
  }

  // fix applies the change a finding carries, as one change set.
  async function fix(f, a, btn) {
    await Feedback.busy(btn, async () => {
      const cs = await call('POST', '/api/v1/changesets', { name: ('fix ' + f.check).slice(0, 60) });
      if (!cs.ok) return Feedback.error('The fix could not start: ' + (cs.data?.message || cs.status));
      const w = a.write;
      const url = `/api/v1/${w.plural}/${w.id}?changeset=${cs.data.id}`;
      const r = w.method === 'DELETE' ? await call('DELETE', url, null, { 'If-Match': `"${w.version}"` })
        : w.method === 'PUT' ? await call('PUT', url, w.object, { 'If-Match': `"${w.version}"` })
        : await call('POST', `/api/v1/${w.plural}?changeset=${cs.data.id}`, w.object);
      if (!r.ok) { call('DELETE', '/api/v1/changesets/' + cs.data.id); return Feedback.error('Not fixed: ' + (r.data?.message || r.status)); }
      const ap = await call('POST', '/api/v1/apply', { changesets: [cs.data.id], note: 'fix: ' + f.title });
      if (!ap.ok) return Feedback.error('Not applied; nothing changed. ' + (ap.data?.message || ''));
      Feedback.ok(ap.headers.get('Testudo-Pending') ? 'Fixed. Confirm it in the bar at the top, or it rolls back.' : 'Fixed.');
      await load();
    });
  }

  async function intended(f) {
    const a = await Feedback.ask({ title: 'Mark as intended', confirmLabel: 'Mark as intended',
      body: 'The finding stays visible, marked as intended. Nothing changes.',
      fields: [{ name: 'reason', label: 'Why is this intended?', type: 'textarea' }] });
    if (!a) return;
    const r = await call('POST', '/api/v1/check-exceptions', { name: (f.check + '-' + f.subject).toLowerCase().replace(/[^a-z0-9._-]+/g, '-').slice(0, 60),
      check: f.check, subject: f.subject, reason: a.reason });
    if (!r.ok) return Feedback.error('Not marked: ' + (r.data?.message || r.status));
    Feedback.ok('Marked as intended; the finding stays visible, marked so.');
    await load();
  }

  document.addEventListener('testudo:pane', e => { if (e.detail === 'consistency') load(); });
})();
