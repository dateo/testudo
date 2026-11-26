// The sidebar's memory (docs/webui-concept-4.md §1.2), kept in the user's
// preferences on the server so it follows them across browsers:
//
//   nav.collapsed     the groups folded away (the one holding the open
//                     page always shows that entry)
//   nav.pins          up to five pinned entries, under the Dashboard
//   nav.recent        the last five entries visited
//   nav.tab.<entry>   the tab an entry was left on; it reopens there
//   nav.rail          the sidebar is collapsed to its icon rail
//
// Badges carry meaning only: Logs counts open CRITICAL alerts, Health
// shows a dot while a subsystem has failed.
(function () {
  'use strict';
  const MAX = 5;
  const nav = () => document.querySelector('.sidebar-nav');
  const entryBtn = id => document.querySelector(`.sidebar-nav .nav-item[data-tab="${id}"]`);
  const label = id => entryBtn(id)?.textContent.trim() || id;
  const list = k => (Array.isArray(Prefs.get(k)) ? Prefs.get(k) : []);

  // ---- groups ----
  function setupGroups() {
    const folded = new Set(list('nav.collapsed'));
    for (const g of document.querySelectorAll('.sidebar-nav .nav-group')) {
      const lab = g.querySelector('.nav-group-label');
      if (!lab) continue;
      const name = lab.textContent.trim();
      const btn = document.createElement('button');
      btn.type = 'button';
      btn.className = 'nav-group-label nav-h';
      btn.textContent = name;
      btn.setAttribute('aria-expanded', String(!folded.has(name)));
      lab.replaceWith(btn);
      g.classList.toggle('collapsed', folded.has(name));
      btn.onclick = () => {
        const now = !g.classList.toggle('collapsed');
        btn.setAttribute('aria-expanded', String(now));
        const set = new Set(list('nav.collapsed'));
        if (now) set.delete(name); else set.add(name);
        Prefs.set('nav.collapsed', [...set]);
      };
    }
  }

  // ---- pins and recent ----
  let shortcuts = null;
  function paintShortcuts() {
    const top = document.querySelector('.sidebar-nav .nav-top');
    if (!top) return;
    if (!shortcuts) {
      shortcuts = document.createElement('div');
      shortcuts.className = 'nav-shortcuts';
      top.append(shortcuts);
    }
    const pins = list('nav.pins').filter(entryBtn);
    const recent = list('nav.recent').filter(id => entryBtn(id) && !pins.includes(id) && id !== 'dashboard').slice(0, MAX);
    const row = (id, kind) => {
      const b = document.createElement('a');
      b.className = 'nav-short nav-' + kind;
      b.href = entryBtn(id)?.getAttribute('href') || '#/live/' + id;
      b.textContent = label(id);
      b.title = kind === 'pin' ? `${label(id)} (pinned)` : `${label(id)} (recent)`;
      b.onclick = e => {
        if (e.ctrlKey || e.metaKey || e.shiftKey || e.altKey || e.button !== 0) return;
        e.preventDefault();
        entryBtn(id)?.click();
      };
      return b;
    };
    const parts = [];
    if (pins.length) parts.push(Object.assign(document.createElement('div'), { className: 'nav-short-label', textContent: 'Pinned' }), ...pins.map(id => row(id, 'pin')));
    if (recent.length) parts.push(Object.assign(document.createElement('div'), { className: 'nav-short-label', textContent: 'Recent' }), ...recent.map(id => row(id, 'recent')));
    shortcuts.replaceChildren(...parts);
    paintPin();
  }
  // The topbar's pin button pins the page that is open.
  let current = 'dashboard';
  function paintPin() {
    const b = document.getElementById('view-pin');
    if (!b) return;
    const on = list('nav.pins').includes(current);
    b.hidden = current === 'dashboard';
    b.setAttribute('aria-pressed', String(on));
    b.title = on ? 'Unpin this page' : 'Pin this page to the top of the sidebar';
    b.setAttribute('aria-label', b.title);
  }
  function togglePin() {
    let pins = list('nav.pins');
    if (pins.includes(current)) pins = pins.filter(x => x !== current);
    else {
      if (pins.length >= MAX) { Feedback.error(`At most ${MAX} pages can be pinned; unpin one first.`); return; }
      pins = [...pins, current];
    }
    Prefs.set('nav.pins', pins);
    paintShortcuts();
  }

  // ---- visits: recent pages and the tab each entry was left on ----
  document.addEventListener('testudo:visit', e => {
    const { entry, hash } = e.detail;
    current = entry;
    if (hash) Prefs.set('nav.tab.' + entry, hash);
    if (entry !== 'dashboard') Prefs.set('nav.recent', [entry, ...list('nav.recent').filter(x => x !== entry)].slice(0, MAX + 3));
    // The group of the open page shows it even when folded.
    for (const g of document.querySelectorAll('.sidebar-nav .nav-group')) g.classList.toggle('has-current', !!g.querySelector('.nav-item.active'));
    paintShortcuts();
  });

  // ---- badges ----
  function badge(id, text) {
    const b = entryBtn(id);
    if (!b) return;
    let s = b.querySelector('.count');
    if (!text && text !== '') { s?.remove(); return; }
    if (!s) { s = document.createElement('span'); s.className = 'count'; b.append(s); }
    s.textContent = text;
    s.classList.toggle('nav-dot', text === '');
  }
  window.Testudo.onLive(s => {
    const crit = (s.anomalies || []).filter(a => /^crit/i.test(a.severity || '')).length;
    badge('logs', crit ? String(crit) : null);
    entryBtn('logs')?.setAttribute('aria-description', crit ? `${crit} critical alerts` : '');
    const failed = (s.subsystems || []).some(x => x.state === 'failed');
    badge('health', failed ? '' : null);
    entryBtn('health')?.setAttribute('aria-description', failed ? 'a subsystem has failed' : '');
  }, { always: true }); // alerts are never paused

  // ---- the rail: chosen (nav.rail) or by itself from 900 to 1099 px ----
  const middle = matchMedia('(min-width: 900px) and (max-width: 1099px)');
  const wide = matchMedia('(min-width: 900px)');
  function paintRail() {
    const rail = wide.matches && (middle.matches || Prefs.get('nav.rail') === true);
    if (rail) document.documentElement.dataset.nav = 'rail'; else delete document.documentElement.dataset.nav;
    // In the rail the labels are hidden: the entry names itself on hover.
    for (const a of document.querySelectorAll('.sidebar-nav .nav-item')) {
      if (rail) a.title = a.textContent.trim(); else a.removeAttribute('title');
    }
    const b = document.getElementById('nav-collapse');
    if (b) {
      b.setAttribute('aria-pressed', String(rail));
      b.title = rail ? 'Expand the sidebar' : 'Collapse the sidebar';
      b.setAttribute('aria-label', b.title);
      b.hidden = middle.matches;
    }
  }
  middle.addEventListener('change', paintRail);
  wide.addEventListener('change', paintRail);

  window.Nav = {
    // last is the address an entry was left on, or ''.
    last: entry => (typeof Prefs.get('nav.tab.' + entry) === 'string' ? Prefs.get('nav.tab.' + entry) : ''),
  };

  Prefs.load().then(() => {
    if (!nav()) return;
    setupGroups();
    paintShortcuts();
    document.getElementById('view-pin')?.addEventListener('click', togglePin);
    document.getElementById('nav-collapse')?.addEventListener('click', () => {
      Prefs.set('nav.rail', !(Prefs.get('nav.rail') === true));
      paintRail();
    });
    paintRail();
  });
})();
