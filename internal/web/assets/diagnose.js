// Diagnose connectivity (Diagnostics → Diagnose connectivity): one
// connection followed through this node by POST /api/v1/diagnose, step by
// step, each with its evidence. The address carries the question
// (#/live/diagnose?src=&dst=&proto=&port=&iif=), so a row's "Diagnose"
// action, a link and a reload ask it again.
(function () {
  'use strict';
  const form = document.getElementById('diag-form');
  const out = document.getElementById('diag-out');
  if (!form || !out) return;
  const mk = (tag, cls, text) => {
    const n = document.createElement(tag);
    if (cls) n.className = cls;
    if (text != null) n.textContent = text;
    return n;
  };
  const FIELDS = ['src', 'dst', 'proto', 'port', 'iif'];
  const STATE = { pass: 'passes', block: 'stops it', warn: 'look here', info: '', unknown: 'not known' };

  function render(rep) {
    const head = mk('div', 'diag-verdict diag-' + rep.verdict);
    const stop = rep.steps.find(s => s.id === rep.where);
    head.append(mk('strong', '', rep.verdict === 'block' ? `Stopped at ${stop?.title || rep.where}` : 'Nothing on this node stops it'),
      mk('span', 'muted', ` ${rep.query.proto} ${rep.query.src} → ${rep.query.dst}${rep.query.port ? ':' + rep.query.port : ''}, ${rep.direction === 'in' ? 'to this node' : rep.direction === 'out' ? 'from this node' : 'through this node'}`));
    const ol = mk('ol', 'diag-steps');
    for (const s of rep.steps) {
      const li = mk('li', 'diag-step diag-' + s.state);
      li.setAttribute('aria-label', `${s.title}: ${STATE[s.state] || s.state}`);
      const top = mk('div', 'diag-top');
      top.append(mk('span', 'diag-title', s.title));
      if (STATE[s.state]) top.append(mk('span', 'diag-state', STATE[s.state]));
      li.append(top, mk('p', 'diag-text', s.text));
      if (s.items?.length) {
        const ul = mk('ul', 'diag-items');
        for (const it of s.items) ul.append(mk('li', 'mono', it));
        li.append(ul);
      }
      if (s.link) { const a = mk('a', 'diag-link', 'Show'); a.href = s.link; li.append(a); }
      ol.append(li);
    }
    // Ask about this (components/Assistant), where the assistant is on.
    const q = rep.query;
    const conn = `${q.proto || 'tcp'} ${q.src} → ${q.dst}${q.port ? ':' + q.port : ''}`;
    const said = head.textContent;
    const askBtn = window.Assistant?.isOn?.() ? mk('button', 'btn btn-sm', 'Ask about this') : null;
    if (askBtn) {
      askBtn.type = 'button';
      askBtn.addEventListener('click', () => window.Assistant.about({ kind: 'diagnosis', label: 'Diagnosis', name: conn },
        `Why is ${q.src} → ${q.dst}${q.port ? ' on port ' + q.port : ''} ${rep.verdict === 'block' ? 'blocked' : 'let through'}, and how do I fix it?`));
      head.append(askBtn);
    }
    out.replaceChildren(head, ol);
    Feedback.announce(said);
  }

  async function ask(q) {
    const stop = out.childElementCount ? Feedback.updating(out) : Feedback.later(out, 6);
    let r;
    try {
      r = await fetch('/api/v1/diagnose', { method: 'POST', credentials: 'same-origin', headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(q) });
    } catch {
      stop();
      Feedback.error('The diagnosis could not be asked: the node does not answer. Check the connection, then try again.');
      return;
    }
    stop();
    const body = await r.json().catch(() => ({}));
    if (!r.ok) { out.replaceChildren(Empty.failed(`The connection could not be diagnosed: ${body.message || 'HTTP ' + r.status}`, () => ask(q))); return; }
    render(body);
  }

  const query = () => {
    const q = {};
    for (const f of FIELDS) {
      const v = form.elements[f].value.trim();
      if (v) q[f] = f === 'port' ? Number(v) : v;
    }
    return q;
  };
  form.addEventListener('submit', e => {
    e.preventDefault();
    const q = query();
    const params = new URLSearchParams(Object.entries(q).map(([k, v]) => [k, String(v)]));
    const want = '#/live/diagnose?' + params;
    if (location.hash !== want) history.replaceState(null, '', want);
    Feedback.busy(form.querySelector('button[type=submit]'), () => ask(q));
  });

  // The address asks: fill the form and run when src and dst are there.
  function fromHash() {
    const [path, qs = ''] = location.hash.split('?');
    if (path !== '#/live/diagnose') return;
    const p = new URLSearchParams(qs);
    if (!p.get('src') || !p.get('dst')) return;
    for (const f of FIELDS) form.elements[f].value = p.get(f) || (f === 'proto' ? 'tcp' : '');
    form.requestSubmit();
  }
  window.addEventListener('hashchange', fromHash);
  document.addEventListener('testudo:pane', e => { if (e.detail === 'diagnose') fromHash(); });

  // diagnoseConn opens the diagnosis of a connection: {proto, src, dst,
  // dport, iface}.
  window.diagnoseConn = c => {
    const p = new URLSearchParams({ src: c.src, dst: c.dst, proto: (c.proto || 'tcp').toLowerCase() });
    if (c.dport) p.set('port', String(c.dport));
    if (c.iface) p.set('iif', c.iface);
    location.hash = '#/live/diagnose?' + p;
  };
})();
