// System › Health › Assistant: every link of the assistant's chain on this
// node, from the node settings that apply here to a model that answers,
// each with what was found and where to change it; the use of the last
// day, the last failure, and a test question on request
// (GET /api/v1/assistant/health, POST …/probe). It changes nothing.
(function () {
  'use strict';
  const pane = document.querySelector('.pane[data-pane="assistant-health"]');
  if (!pane) return;
  const mk = (tag, cls, text) => { const n = document.createElement(tag); if (cls) n.className = cls; if (text != null) n.textContent = text; return n; };
  const STATE = { ok: 'OK', warn: 'Look', fail: 'Fails', off: 'Off' };
  const n = v => Number(v || 0).toLocaleString();

  function render(h, note) {
    const bar = pane.querySelector(':scope > .cfg-bar');
    const head = mk('header');
    head.append(mk('h2', '', 'Assistant'), mk('p', 'muted',
      'Every link from the node settings that apply on this node to a model that answers. Checked when this page opens; Test the model asks it one short question.'));
    const actions = mk('div', 'ah-actions');
    const again = mk('button', 'btn', 'Check again');
    again.type = 'button';
    again.addEventListener('click', () => window.Feedback.busy(again, () => load(false)));
    const test = mk('button', 'btn btn-primary', 'Test the model');
    test.type = 'button';
    test.disabled = !h || !h.enabled;
    if (test.disabled) test.title = 'The chain has to pass first';
    test.addEventListener('click', () => window.Feedback.busy(test, () => load(true)));
    actions.append(again, test);
    head.append(actions);
    const body = mk('div', 'ah-body');
    if (note) body.append(mk('p', 'err', note));
    if (h) {
      const list = mk('ol', 'ah-checks');
      list.setAttribute('aria-label', 'The assistant\'s chain');
      for (const c of h.checks || []) {
        const li = mk('li', 'ah-check ah-' + (STATE[c.state] ? c.state : 'off'));
        const badge = mk('span', 'ah-state', STATE[c.state] || c.state);
        const main = mk('div', 'ah-main');
        main.append(mk('span', 'ah-title', c.title), mk('span', 'ah-text', c.text));
        li.append(badge, main);
        if (c.link && /^#\/[a-z0-9/?=%&.:-]*$/i.test(c.link)) {
          const a = mk('a', 'ah-link', 'Change');
          a.href = c.link;
          li.append(a);
        }
        list.append(li);
      }
      body.append(list);
      if (h.probe) {
        const p = mk('section', 'card ah-card');
        p.append(mk('h3', '', 'Test question'), mk('p', h.probe.ok ? (h.probe.tools ? 'ah-good' : 'ah-warn') : 'err', h.probe.text));
        body.append(p);
      }
      const u = h.usage;
      if (u) {
        const card = mk('section', 'card ah-card');
        const dl = mk('dl', 'ah-usage');
        const row = (k, v) => { const d = mk('div'); d.append(mk('dt', '', k), mk('dd', '', v)); dl.append(d); };
        row('Questions, last hour', `${n(u.TurnsHour)} (at most ${n(u.TurnsPerHour)} a person)`);
        row('Questions, last day', `${n(u.TurnsDay)}, of which ${n(u.FailedDay)} did not finish`);
        row('Tokens, last day', `${n(u.TokensDay)} (at most ${n(u.TokensPerDay)} a person a day)`);
        if (u.CloudBudget > 0 || u.CloudSpend > 0) row('Cloud this month', `${u.CloudSpend.toFixed(2)} of ${u.CloudBudget.toFixed(2)}`);
        card.append(mk('h3', '', 'Use on this site'), dl);
        body.append(card);
      }
      const card = mk('section', 'card ah-card');
      card.append(mk('h3', '', 'Last failure'));
      if (h.last_error) {
        const p = mk('p', 'err');
        p.append(mk('time', 'ah-when', new Date(h.last_error.at).toLocaleString()), document.createTextNode(' ' + h.last_error.message));
        p.querySelector('time').setAttribute('datetime', h.last_error.at);
        card.append(p);
      } else card.append(mk('p', 'muted', 'None since this node started.'));
      body.append(card);
    }
    pane.replaceChildren(...[bar, head, body].filter(Boolean));
  }

  async function load(probe) {
    let h = null, note = '';
    try {
      const r = await fetch('/api/v1/assistant/health' + (probe ? '/probe' : ''), { method: probe ? 'POST' : 'GET', credentials: 'same-origin' });
      const body = await r.json().catch(() => ({}));
      if (r.ok) h = body;
      else note = r.status === 403 ? 'Reading the assistant\'s health needs read on the model endpoints (Settings: read).' : (body.message || `The checks could not run (HTTP ${r.status}).`);
    } catch { note = 'The checks could not run: the server did not answer.'; }
    render(h, note);
  }

  document.addEventListener('testudo:pane', e => { if (e.detail === 'assistant-health') load(false); });
})();
