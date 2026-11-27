// The console's shell: theme and density (kept per browser), the search
// palette (Ctrl/Cmd+K) over pages and every object the user may read, and
// the pending change, always in sight with its countdown. It is loaded in
// the head: the theme is set before the page paints.
(function () {
  'use strict';
  // ?wall=1 on the Overview is wall mode (ADR O6), which has its own page.
  if (new URLSearchParams(location.search).get('wall') === '1') { location.replace('/console/wall'); return; }
  const root = document.documentElement;
  const store = {
    get(k) { try { return localStorage.getItem('testudo.' + k); } catch { return null; } },
    set(k, v) { try { if (v == null) localStorage.removeItem('testudo.' + k); else localStorage.setItem('testudo.' + k, v); } catch { /* private mode */ } },
  };
  // Light is the default (design guide); "system" follows the browser.
  const theme = store.get('theme');
  if (theme !== 'system') root.dataset.theme = theme === 'dark' ? 'dark' : 'light';
  // theme-color follows the page ground of the theme in use.
  const paintThemeColor = () => {
    const m = document.querySelector('meta[name="theme-color"]');
    if (m) m.content = getComputedStyle(root).getPropertyValue('--bg-page').trim() || m.content;
  };
  if (store.get('density') === 'compact') root.dataset.density = 'compact';

  // The stores (components/stores.js, D4) are a module and run after the
  // classic scripts start; Testudo.storesReady resolves with them. The
  // live snapshot is read through them only: Testudo.onLive(fn) calls fn
  // with every snapshot and answers a function that stops it;
  // Testudo.liveState() is the newest one, or null before the first.
  const T = window.Testudo = window.Testudo || {};
  T.storesReady = new Promise(resolve => { T.resolveStores = resolve; });
  T.liveState = () => T.stores?.live?.state || null;
  //
  // Pause (ADR UI state U2.6): the stores keep receiving, but views stop
  // getting updates until Resume, which hands each the newest state once.
  // A subscriber that shows alerts or the state of a pending change passes
  // { always: true } and is never paused.
  T.paused = false;
  T.waiting = 0;
  const held = new Set();
  const resumers = new Set();
  T.onLive = (fn, opts = {}) => {
    let off = null, gone = false;
    const sub = { fn, waiting: false };
    T.storesReady.then(s => {
      if (gone) return;
      off = s.live.subscribe(st => {
        if (!st.state) return;
        if (T.paused && !opts.always) { sub.waiting = true; held.add(sub); return; }
        fn(st.state);
      });
    });
    return () => { gone = true; held.delete(sub); if (off) off(); };
  };
  // onResume runs fn when live updates resume (a view that holds work of
  // its own while paused, such as a change made elsewhere).
  T.onResume = fn => { resumers.add(fn); return () => resumers.delete(fn); };
  T.setPaused = p => {
    if (T.paused === p) return;
    T.paused = p;
    if (p) { T.waiting = 0; T.pausedAt = new Date(); } else {
      const st = T.liveState();
      const subs = [...held];
      held.clear();
      if (st) for (const sub of subs) if (sub.waiting) { sub.waiting = false; sub.fn(st); }
      for (const fn of [...resumers]) fn();
      T.waiting = 0;
    }
    document.dispatchEvent(new CustomEvent('testudo:paused', { detail: p }));
  };

  document.addEventListener('DOMContentLoaded', () => {
    const $ = s => document.querySelector(s);
    const h = (tag, attrs = {}, ...kids) => {
      const n = document.createElement(tag);
      for (const [k, v] of Object.entries(attrs)) {
        if (k === 'text') n.textContent = v;
        else if (k.startsWith('on')) n.addEventListener(k.slice(2), v);
        else if (v !== false && v != null) n.setAttribute(k, v === true ? '' : v);
      }
      for (const k of kids.flat()) if (k != null) n.append(k);
      return n;
    };

    // ---- Pause: live updates held for the whole page ----
    const pauseBtn = $('#ctx-pause'), pauseState = $('#pause-state');
    const hhmm = d => d.toLocaleTimeString([], { hour: '2-digit', minute: '2-digit', hourCycle: 'h23' });
    const paintPause = () => {
      const p = T.paused;
      pauseBtn?.setAttribute('aria-pressed', String(p));
      pauseBtn?.setAttribute('aria-label', p ? 'Resume live updates' : 'Pause live updates');
      pauseBtn?.setAttribute('title', p ? 'Resume live updates' : 'Pause live updates');
      pauseBtn?.querySelector('use')?.setAttribute('href', '/static/vendor/lucide/sprite.svg#' + (p ? 'play' : 'pause'));
      if (!pauseState) return;
      pauseState.hidden = !p;
      if (p) pauseState.textContent = `Paused at ${hhmm(T.pausedAt)}, ${T.waiting.toLocaleString()} ${T.waiting === 1 ? 'update' : 'updates'} waiting`;
    };
    pauseBtn?.addEventListener('click', () => T.setPaused(!T.paused));
    document.addEventListener('testudo:paused', paintPause);
    document.addEventListener('testudo:live-held', paintPause);

    // ---- theme and density ----
    const themeBtn = $('#ctx-theme'), densityBtn = $('#ctx-density');
    const themeLabel = () => {
      const t = { light: 'Light', dark: 'Dark' }[root.dataset.theme] || 'System';
      themeBtn?.setAttribute('aria-label', `Theme: ${t}. Switch theme`);
      themeBtn?.setAttribute('title', `Theme: ${t}`);
      paintThemeColor();
    };
    themeBtn?.addEventListener('click', () => {
      const next = { system: 'light', light: 'dark', dark: 'system' }[root.dataset.theme || 'system'];
      if (next === 'system') delete root.dataset.theme; else root.dataset.theme = next;
      store.set('theme', next === 'light' ? null : next);
      themeLabel();
    });
    const densityLabel = () => {
      const d = root.dataset.density || 'comfortable';
      densityBtn?.setAttribute('aria-label', `Density: ${d}. Switch density`);
      densityBtn?.setAttribute('title', `Density: ${d}`);
      densityBtn?.setAttribute('aria-pressed', d === 'compact' ? 'true' : 'false');
    };
    densityBtn?.addEventListener('click', () => {
      if (root.dataset.density === 'compact') delete root.dataset.density; else root.dataset.density = 'compact';
      store.set('density', root.dataset.density || null);
      densityLabel();
    });
    themeLabel();
    densityLabel();

    // ---- the command palette (AppShell: Ctrl K finds pages, objects,
    // addresses and actions) ----
    let forms = null;
    async function loadForms() {
      if (forms) return forms;
      const res = await fetch('/api/v1/schema/ui.json', { credentials: 'same-origin' });
      forms = res.ok ? (await res.json()).forms || [] : [];
      return forms;
    }
    // Objects come from the server's search (GET /api/v1/search) over every
    // kind: names, descriptions and addresses, best matches first.
    async function searchObjects(q) {
      const fs = await loadForms();
      if (!q || !fs.length) return [];
      const r = await fetch(`/api/v1/search?limit=4&sources=${encodeURIComponent(fs.map(f => f.kind).join(','))}&q=${encodeURIComponent(q)}`, { credentials: 'same-origin' });
      if (!r.ok) return [];
      const byKind = Object.fromEntries(fs.map(f => [f.kind, f]));
      const out = (await r.json()).groups.flatMap(g => g.items.map(it => ({ kind: byKind[g.source]?.title || g.source, plural: byKind[g.source]?.plural,
        icon: window.kindIcon?.(g.source) || 'hash', id: it.id, name: it.name, hint: it.value || '', text: it.name.toLowerCase() })));
      return out;
    }
    // Typed addresses become actions: diagnose them, find them in the logs.
    const ADDR = /^(\d{1,3}\.){3}\d{1,3}(\/\d{1,2})?$|^[0-9a-f:]+:[0-9a-f:]*$/i;
    const actionsFor = q => !ADDR.test(q) ? [] : [
      { kind: 'Action', icon: 'stethoscope', name: `Diagnose a connection to ${q}`, href: `#/live/diagnose?dst=${encodeURIComponent(q)}` },
      { kind: 'Action', icon: 'scroll-text', name: `Show logs for ${q}`, href: `#/live/logs?q=${encodeURIComponent(q)}` }];
    // A question is handed to the assistant (components/Assistant): text of
    // two words or more, or ending in "?", where the assistant is on.
    let askOK = false;
    const askFor = q => !askOK || !(q.trim().split(/\s+/).length > 1 || q.trim().endsWith('?')) ? [] :
      [{ kind: 'Assistant', icon: 'message-square', name: `Ask the assistant: ${q.trim()}`, run: () => window.Assistant.ask(q.trim()) }];
    // Every sidebar entry, and every tab of one ("Top talkers · Traffic").
    const pages = () => {
      const entry = sec => document.querySelector(`.nav-item[data-tab="${sec}"]`)?.textContent.trim() || '';
      const iconOf = sec => (document.querySelector(`.nav-item[data-tab="${sec}"] use`)?.getAttribute('href') || '#hash').split('#')[1];
      const tabs = [...document.querySelectorAll('.cfg-bar[data-section] button')].map(b => {
        const sec = b.closest('.cfg-bar').dataset.section;
        const name = `${b.textContent.trim()} · ${entry(sec)}`;
        return { kind: 'Page', icon: iconOf(sec), name, button: b, text: name.toLowerCase() };
      });
      // The wizards are actions: "Port forward", "New network segment".
      const guided = (window.Wizards?.list || []).map(w => ({ kind: 'Guided', icon: 'plus', name: w.title, run: w.run, text: (w.title + ' ' + w.text).toLowerCase() }));
      return [...document.querySelectorAll('.nav-item[data-tab]')].map(b => ({
        kind: 'Page', icon: iconOf(b.dataset.tab), name: b.textContent.trim(), tab: b.dataset.tab, text: b.textContent.trim().toLowerCase() })).concat(tabs, guided);
    };
    const svg = name => {
      const s = document.createElementNS('http://www.w3.org/2000/svg', 'svg');
      s.setAttribute('class', 'i'); s.setAttribute('aria-hidden', 'true');
      const u = document.createElementNS('http://www.w3.org/2000/svg', 'use');
      u.setAttribute('href', '/static/vendor/lucide/sprite.svg#' + name);
      s.append(u);
      return s;
    };

    let palette = null, opener = null;
    function closePalette() {
      palette?.remove();
      palette = null;
      if (opener?.isConnected) opener.focus();
    }
    async function openPalette() {
      if (palette) return;
      opener = document.activeElement;
      window.Assistant?.available().then(v => { askOK = v; });
      const input = h('input', { type: 'text', role: 'combobox', 'aria-expanded': 'true', 'aria-controls': 'palette-results', 'aria-autocomplete': 'list',
        placeholder: 'Search pages, objects, addresses…', 'aria-label': 'Search pages, objects, addresses and actions', autocomplete: 'off', spellcheck: 'false' });
      const list = h('ul', { id: 'palette-results', role: 'listbox', 'aria-label': 'Results' });
      const live = h('span', { class: 'visually-hidden', role: 'status', 'aria-live': 'polite' });
      const dialog = h('div', { class: 'palette pop', role: 'dialog', 'aria-modal': 'true', 'aria-label': 'Search' },
        h('div', { class: 'palette-input' }, svg('search'), input), list, live,
        h('footer', { class: 'pop-foot' }, h('span', {}, h('kbd', {}, '↑↓'), ' move · ', h('kbd', {}, 'Enter'), ' open · ', h('kbd', {}, 'Esc'), ' close')));
      palette = h('div', { class: 'palette-backdrop', onclick: e => { if (e.target === palette) closePalette(); } }, dialog);
      document.body.append(palette);
      input.focus();
      // Focus stays in the dialog while it is open.
      dialog.addEventListener('keydown', e => { if (e.key === 'Tab') { e.preventDefault(); input.focus(); } });
      let results = [], sel = 0;
      const open = item => {
        closePalette();
        if (item.run) item.run();
        else if (item.href) location.hash = item.href;
        else if (item.button) item.button.click(); // the tab sets the address
        else if (item.tab) document.querySelector(`.nav-item[data-tab="${item.tab}"]`)?.click();
        else location.hash = `#/${item.plural}?open=${item.id}`;
      };
      const paint = () => {
        list.replaceChildren(...(results.length ? results.map((r, i) => h('li', { role: 'option', id: 'pal-' + i, 'aria-selected': i === sel ? 'true' : 'false', class: 'opt' + (i === sel ? ' active' : ''),
          onclick: () => open(r), onmousedown: e => e.preventDefault() }, svg(r.icon || 'hash'),
          h('span', { class: 'pal-name', text: r.name }), h('span', { class: 'd' }, r.hint ? h('span', { class: 'mono', translate: 'no', text: r.hint + ' · ' }) : null, r.kind))) :
          [h('li', { class: 'picker-none', text: !input.value ? 'Type to search.' : pending ? 'Searching…' : `Nothing matches “${input.value.trim()}”.` })]));
        if (results.length) input.setAttribute('aria-activedescendant', 'pal-' + sel); else input.removeAttribute('aria-activedescendant');
        list.querySelector('[aria-selected="true"]')?.scrollIntoView({ block: 'nearest' });
      };
      let asked = 0, timer = 0, pending = false;
      // Pages and actions filter at once; the server's object search
      // follows after a short pause in typing.
      const search = () => {
        const raw = input.value.trim(), q = raw.toLowerCase();
        const mine = ++asked;
        const local = q ? pages().filter(x => x.text.includes(q)) : pages().slice(0, 12);
        local.sort((a, b) => (b.name.toLowerCase().startsWith(q) ? 1 : 0) - (a.name.toLowerCase().startsWith(q) ? 1 : 0));
        results = [...actionsFor(raw), ...local.slice(0, 12), ...askFor(raw)];
        sel = 0;
        pending = !!q;
        paint();
        clearTimeout(timer);
        if (!q) return;
        timer = setTimeout(async () => {
          let found = [];
          try { found = await searchObjects(raw); } catch { found = []; }
          if (mine !== asked) return; // a newer query is on its way
          pending = false;
          const keep = results[sel];
          const hits = [...actionsFor(raw), ...local.slice(0, 8), ...found].slice(0, 39);
          // No hit: the question comes first; otherwise last.
          results = hits.length ? [...hits, ...askFor(raw)] : askFor(raw);
          sel = Math.max(0, results.indexOf(keep));
          live.textContent = `${results.length} results`;
          paint();
        }, 120);
      };
      input.addEventListener('input', search);
      input.addEventListener('keydown', e => {
        if (e.key === 'ArrowDown') { sel = Math.min(sel + 1, results.length - 1); paint(); e.preventDefault(); }
        else if (e.key === 'ArrowUp') { sel = Math.max(sel - 1, 0); paint(); e.preventDefault(); }
        else if (e.key === 'Enter' && results[sel]) { e.preventDefault(); open(results[sel]); }
        else if (e.key === 'Escape') { e.preventDefault(); closePalette(); }
      });
      search();
    }
    $('#ctx-search')?.addEventListener('click', openPalette);
    document.addEventListener('keydown', e => {
      if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'k') { e.preventDefault(); openPalette(); }
      else if (e.key === 'Escape' && palette) closePalette();
    });

    // ---- explanations on request ----
    // A section's explanatory paragraph (right after its title) is hidden
    // behind a "?" at the title; the page opens on its data, not on prose.
    let helpN = 0;
    window.helpify = (root = document) => {
      for (const p of root.querySelectorAll('.card > h2 + p.muted, .card > .card-head + p.muted, header + p.muted, header + p.dim')) {
        if (p.dataset.help) continue;
        const prev = p.previousElementSibling;
        const title = prev.matches('h2') ? prev : prev.querySelector('h2');
        if (!title) continue;
        p.dataset.help = '1';
        p.id ||= 'help-' + (++helpN);
        p.classList.add('help-text');
        p.hidden = true;
        const b = h('button', { type: 'button', class: 'help-btn', 'aria-expanded': 'false', 'aria-controls': p.id,
          'aria-label': 'What is this?', title: 'What is this?', onclick: () => {
            p.hidden = !p.hidden;
            b.setAttribute('aria-expanded', String(!p.hidden));
          } }, '?');
        title.append(b);
      }
    };
    window.helpify();

    // ---- the pending change ----
    const bar = $('#pending-bar');
    let deadline = 0, ticker = null;
    const what = h('span', { class: 'pending-what' }), time = h('span', { class: 'pending-time' }), msg = h('span', { class: 'muted' });
    const act = (path, body, done) => async ev => {
      // The pressed button is busy; the others wait with it.
      const others = [...bar.querySelectorAll('button')].filter(b => b !== ev?.currentTarget);
      const hold = v => others.forEach(b => b.toggleAttribute('disabled', v));
      hold(true);
      const send = () => fetch('/api/v1' + path, { method: 'POST', credentials: 'same-origin',
        headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body || {}) });
      const r = ev?.currentTarget && window.Feedback ? await Feedback.busy(ev.currentTarget, send) : await send();
      hold(false);
      if (!r) return;
      if (!r.ok) {
        let m = r.statusText;
        try { m = (await r.json()).message || m; } catch { /* not JSON */ }
        msg.textContent = r.status === 403 ? 'You may not settle this change.' : m;
        return;
      }
      msg.textContent = done;
      poll();
    };
    if (bar) {
      bar.append(what, time, msg, h('span', { class: 'spacer' }),
        h('button', { type: 'button', onclick: () => { location.hash = '#/changesets'; } }, 'Changes'),
        h('button', { type: 'button', onclick: act('/apply/rollback', { reason: 'rolled back from the pending bar' }, 'Rolled back.') }, 'Roll back'),
        h('button', { type: 'button', class: 'primary', onclick: act('/apply/confirm', null, 'Confirmed.') }, 'Confirm'));
    }
    const tick = () => {
      const left = Math.max(0, Math.round((deadline - Date.now()) / 1000));
      time.textContent = `rolls back in ${Math.floor(left / 60)}:${String(left % 60).padStart(2, '0')}`;
    };
    // The change waiting for confirmation comes from the apply store
    // (components/stores.js), which the Dashboard shares: one poll.
    const applyStore = window.Testudo?.stores?.apply;
    function paint(p) {
      if (!bar) return;
      if (!p) {
        // A change that waited is settled (confirmed or rolled back):
        // what was held for it may go on.
        if (!bar.hidden) document.dispatchEvent(new CustomEvent('testudo:settled'));
        bar.hidden = true;
        clearInterval(ticker);
        ticker = null;
        return;
      }
      deadline = new Date(p.deadline).getTime();
      what.textContent = `Change ${p.index} by ${p.actor} is applied and waits for confirmation`;
      bar.hidden = false;
      tick();
      ticker ||= setInterval(tick, 1000);
    }
    async function poll() {
      if (applyStore) { await applyStore.refresh(); return; }
      let p = null;
      try {
        const r = await fetch('/api/v1/apply', { credentials: 'same-origin' });
        if (r.ok) p = (await r.json()).pending;
      } catch { /* offline for a moment */ }
      paint(p);
    }
    if (applyStore) applyStore.subscribe(s => { if (!s.meta.loading) paint(s.state?.pending || null); });
    else { poll(); setInterval(poll, 5000); }
  });
})();
