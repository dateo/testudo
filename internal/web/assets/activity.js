// The activity centre (docs/webui-concept-4.md §3.2): the node's long
// tasks in a tray under the header button. The live stream says when the
// jobs changed (snapshot "jobs": {rev, running}); the tray then asks
// GET /api/v1/jobs for the ones this user may see. Running jobs stay
// until they end; finished ones count as new until the tray was opened.
(function () {
  'use strict';
  const SEEN = 'testudo.jobs.seen';
  const mk = (tag, cls, text) => {
    const n = document.createElement(tag);
    if (cls) n.className = cls;
    if (text != null) n.textContent = text;
    return n;
  };
  const seenAt = () => { try { return Number(localStorage.getItem(SEEN)) || 0; } catch { return 0; } };
  const markSeen = () => { try { localStorage.setItem(SEEN, String(Date.now())); } catch { /* private window */ } };
  const ms = t => new Date(t).getTime();
  const STATE = { queued: 'Waiting', running: 'Running', done: 'Done', failed: 'Failed', cancelled: 'Stopped' };

  let jobs = [], rev = -1, me = '', btn = null, panel = null, first = true;
  const since = Date.now();
  const known = new Map(); // id -> state, to notice an end

  function elapsed(j) {
    const s = Math.max(0, Math.round(((j.ended ? ms(j.ended) : Date.now()) - ms(j.started)) / 1000));
    return s < 60 ? `${s} s` : s < 3600 ? `${Math.floor(s / 60)} min ${s % 60} s` : `${Math.floor(s / 3600)} h ${Math.round((s % 3600) / 60)} min`;
  }

  async function load() {
    let r;
    try { r = await fetch('/api/v1/jobs?since=24h', { credentials: 'same-origin' }); } catch { return; }
    if (!r.ok) return;
    jobs = (await r.json()).slice(0, 50);
    for (const j of jobs) {
      const was = known.get(j.id);
      known.set(j.id, j.state);
      // Tell the one who started it when it ends, wherever they are.
      // A job seen running, or one that started and ended between two looks.
      const ended = ['done', 'failed', 'cancelled'].includes(j.state);
      const news = was ? !['done', 'failed', 'cancelled'].includes(was) : ms(j.started) > since;
      if (!first && ended && news && j.actor === me) {
        if (j.state === 'done') Feedback.ok(`${j.title}: ${j.result?.summary || 'done'}`,
          j.result?.link ? { action: { label: 'Review', run: () => { location.hash = j.result.link; } } } : {});
        else if (j.state === 'failed') Feedback.error(`${j.title} failed: ${j.error}`);
        Feedback.announce(`${j.title} ${STATE[j.state].toLowerCase()}`);
      }
    }
    first = false;
    paint();
  }

  function paintButton() {
    if (!btn) return;
    const running = jobs.filter(j => j.state === 'running' || j.state === 'queued').length;
    const fresh = jobs.filter(j => j.ended && ms(j.ended) > seenAt()).length;
    btn.classList.toggle('act-running', running > 0);
    btn.classList.toggle('act-fresh', !running && fresh > 0);
    const what = running ? `${running} running` : fresh ? `${fresh} new` : 'nothing running';
    btn.setAttribute('aria-label', `Activity: ${what}`);
    btn.title = `Activity: ${what}`;
  }

  function item(j) {
    const li = mk('li', `act-item act-${j.state}`);
    const head = mk('div', 'act-head');
    head.append(mk('strong', 'act-title', j.title), mk('span', 'act-state', STATE[j.state] || j.state));
    li.append(head);
    const meta = [j.actor ? `by ${j.actor}` : '', j.ended ? `${TQ.ago(j.ended)}, took ${elapsed(j)}` : `for ${elapsed(j)}`].filter(Boolean).join(', ');
    li.append(mk('div', 'act-meta', meta));
    if (!j.ended) {
      const p = j.progress || {};
      const bar = mk('div', 'act-bar' + (p.total ? '' : ' act-bar-any'));
      bar.setAttribute('role', 'progressbar');
      bar.setAttribute('aria-label', j.title);
      if (p.total) { bar.setAttribute('aria-valuenow', String(Math.round(p.percent || 0))); bar.setAttribute('aria-valuemin', '0'); bar.setAttribute('aria-valuemax', '100'); }
      const fill = mk('span');
      if (p.total) fill.style.width = `${Math.min(100, p.percent || 0)}%`;
      bar.append(fill);
      li.append(bar);
      const steps = [p.step, p.total ? `${p.done} of ${p.total}${p.unit ? ' ' + p.unit : ''}` : '', p.eta ? `about ${p.eta < 60 ? p.eta + ' s' : Math.round(p.eta / 60) + ' min'} left` : ''].filter(Boolean);
      const row = mk('div', 'act-row');
      row.append(mk('span', 'act-step', steps.join(', ')));
      if (j.cancellable) {
        const stop = mk('button', 'fb-act act-stop', 'Stop');
        stop.type = 'button';
        stop.onclick = () => Feedback.busy(stop, async () => {
          const r = await fetch('/api/v1/jobs/' + encodeURIComponent(j.id), { method: 'DELETE', credentials: 'same-origin' });
          if (!r.ok) Feedback.error(`${j.title} could not be stopped: ${(await r.json().catch(() => ({}))).message || 'HTTP ' + r.status}`);
          await load();
        });
        row.append(stop);
      }
      li.append(row);
    } else if (j.state === 'done') {
      const row = mk('div', 'act-row');
      row.append(mk('span', 'act-result', j.result?.summary || 'Done.'));
      if (j.result?.link) {
        const a = mk('a', 'act-link', 'Review');
        a.href = j.result.link;
        a.onclick = () => close();
        row.append(a);
      }
      li.append(row);
    } else if (j.error) li.append(mk('div', 'act-error', j.error));
    return li;
  }

  function paint() {
    paintButton();
    if (!panel || panel.hidden) return;
    const list = panel.querySelector('.act-list');
    if (!jobs.length) { list.replaceChildren(Empty.node('activity.none', { compact: true })); return; }
    const open = jobs.filter(j => !j.ended), done = jobs.filter(j => j.ended);
    list.replaceChildren(...[...open, ...done].map(item));
  }

  function openPanel() {
    panel.hidden = false;
    btn.setAttribute('aria-expanded', 'true');
    paint();
    markSeen();
    paintButton();
    panel.querySelector('.act-close').focus();
  }
  function close() {
    if (!panel || panel.hidden) return;
    panel.hidden = true;
    btn.setAttribute('aria-expanded', 'false');
    markSeen();
    paintButton();
  }

  function setup() {
    btn = document.getElementById('ctx-activity');
    if (!btn) return;
    panel = mk('div', 'act-panel');
    panel.hidden = true;
    panel.id = 'act-panel';
    panel.setAttribute('role', 'dialog');
    panel.setAttribute('aria-label', 'Activity');
    const head = mk('div', 'act-panel-head');
    const x = mk('button', 'fb-close act-close', '×');
    x.type = 'button';
    x.setAttribute('aria-label', 'Close');
    x.onclick = close;
    head.append(mk('h2', '', 'Activity'), x);
    panel.append(head, mk('ul', 'act-list'));
    btn.after(panel);
    btn.setAttribute('aria-controls', 'act-panel');
    btn.setAttribute('aria-expanded', 'false');
    btn.onclick = () => (panel.hidden ? openPanel() : close());
    document.addEventListener('keydown', e => { if (e.key === 'Escape' && !panel.hidden) { close(); btn.focus(); } });
    document.addEventListener('pointerdown', e => { if (!panel.hidden && !panel.contains(e.target) && !btn.contains(e.target)) close(); });
    // A running job's elapsed time moves on between pushes.
    setInterval(() => { if (!panel.hidden && jobs.some(j => !j.ended)) paint(); }, 1000);
    fetch('/api/v1/whoami', { credentials: 'same-origin' }).then(r => r.ok ? r.json() : {}).then(w => { me = w.name || ''; }).catch(() => {});
  }

  window.Testudo.onLive(snap => {
    const s = snap.jobs;
    if (!s || s.rev === rev) return;
    rev = s.rev;
    load();
  }, { always: true }); // the activity of jobs is never paused
  if (document.readyState === 'loading') document.addEventListener('DOMContentLoaded', setup);
  else setup();
})();
