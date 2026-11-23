// The console's shell: theme and density (kept per browser), the search
// palette (Ctrl/Cmd+K) over pages and every object the user may read, and
// the pending change, always in sight with its countdown. It is loaded in
// the head: the theme is set before the page paints.
(function () {
  'use strict';
  const root = document.documentElement;
  const store = {
    get(k) { try { return localStorage.getItem('testudo.' + k); } catch { return null; } },
    set(k, v) { try { if (v == null) localStorage.removeItem('testudo.' + k); else localStorage.setItem('testudo.' + k, v); } catch { /* private mode */ } },
  };
  const theme = store.get('theme');
  if (theme === 'light' || theme === 'dark') root.dataset.theme = theme;
  if (store.get('density') === 'compact') root.dataset.density = 'compact';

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

    // ---- theme and density ----
    const themeBtn = $('#ctx-theme'), densityBtn = $('#ctx-density');
    const themeLabel = () => {
      const t = root.dataset.theme || 'auto';
      themeBtn?.setAttribute('aria-label', `Theme: ${t}. Switch theme`);
      themeBtn?.setAttribute('title', `Theme: ${t}`);
    };
    themeBtn?.addEventListener('click', () => {
      const next = { auto: 'light', light: 'dark', dark: 'auto' }[root.dataset.theme || 'auto'];
      if (next === 'auto') delete root.dataset.theme; else root.dataset.theme = next;
      store.set('theme', next === 'auto' ? null : next);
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

    // ---- the search palette ----
    let objects = null, loadedAt = 0;
    async function loadObjects() {
      if (objects && Date.now() - loadedAt < 60000) return objects;
      const res = await fetch('/api/v1/schema/ui.json', { credentials: 'same-origin' });
      if (!res.ok) return (objects = []);
      const forms = (await res.json()).forms || [];
      const lists = await Promise.all(forms.map(async f => {
        try {
          const r = await fetch('/api/v1/' + f.plural, { credentials: 'same-origin' });
          const list = r.ok ? await r.json() : null;
          if (!Array.isArray(list)) return [];
          return list.map(o => ({ kind: f.title, plural: f.plural, id: o.id, name: o.name || '',
            text: (o.name + ' ' + JSON.stringify(o)).toLowerCase() }));
        } catch { return []; }
      }));
      objects = lists.flat();
      loadedAt = Date.now();
      return objects;
    }
    // Every sidebar entry, and every tab of one ("Top talkers · Traffic").
    const pages = () => {
      const entry = sec => document.querySelector(`.tab[data-tab="${sec}"]`)?.textContent.trim() || '';
      const tabs = [...document.querySelectorAll('.cfg-bar[data-section] button')].map(b => {
        const name = `${b.textContent.trim()} · ${entry(b.closest('.cfg-bar').dataset.section)}`;
        return { kind: 'Page', name, button: b, text: name.toLowerCase() };
      });
      // The wizards are actions: "Port forward", "New network segment".
      const guided = (window.Wizards?.list || []).map(w => ({ kind: 'Guided', name: w.title, run: w.run, text: (w.title + ' ' + w.text).toLowerCase() }));
      return [...document.querySelectorAll('.tab[data-tab]')].map(b => ({
        kind: 'Page', name: b.textContent.trim(), tab: b.dataset.tab, text: b.textContent.trim().toLowerCase() })).concat(tabs, guided);
    };

    let palette = null;
    function closePalette() {
      palette?.remove();
      palette = null;
    }
    async function openPalette() {
      if (palette) return;
      const input = h('input', { type: 'search', placeholder: 'Search pages, objects, addresses…', 'aria-label': 'Search',
        'aria-controls': 'palette-results', autocomplete: 'off', spellcheck: 'false' });
      const list = h('ul', { id: 'palette-results', role: 'listbox', 'aria-label': 'Results' });
      const dialog = h('div', { class: 'palette', role: 'dialog', 'aria-modal': 'true', 'aria-label': 'Search' },
        input, list, h('footer', {}, h('kbd', {}, '↑↓'), ' move  ', h('kbd', {}, 'Enter'), ' open  ', h('kbd', {}, 'Esc'), ' close'));
      palette = h('div', { class: 'palette-backdrop', onclick: e => { if (e.target === palette) closePalette(); } }, dialog);
      document.body.append(palette);
      input.focus();
      let results = [], sel = 0;
      const open = item => {
        closePalette();
        if (item.run) item.run();
        else if (item.button) item.button.click(); // the tab sets the address
        else if (item.tab) document.querySelector(`.tab[data-tab="${item.tab}"]`)?.click();
        else location.hash = `#/${item.plural}/${item.id}`;
      };
      const paint = () => {
        list.replaceChildren(...(results.length ? results.map((r, i) => h('li', { role: 'option', 'aria-selected': i === sel ? 'true' : 'false',
          onclick: () => open(r) }, h('span', { class: 'pal-kind', text: r.kind }), h('span', { class: 'pal-name', text: r.name }),
          r.id ? h('span', { class: 'pal-hint', text: r.plural }) : null)) : [h('li', { class: 'pal-empty', text: input.value ? 'Nothing found' : 'Type to search' })]));
        list.querySelector('[aria-selected="true"]')?.scrollIntoView({ block: 'nearest' });
      };
      let asked = 0;
      const search = async () => {
        const q = input.value.trim().toLowerCase();
        const mine = ++asked;
        let found = [];
        try { found = q ? await loadObjects() : []; } catch { found = []; }
        if (mine !== asked) return; // a newer query is on its way
        const all = [...pages(), ...found];
        results = q ? all.filter(x => x.text.includes(q)).slice(0, 50) : pages().slice(0, 12);
        // Names that start with the query first.
        results.sort((a, b) => (b.name.toLowerCase().startsWith(q) ? 1 : 0) - (a.name.toLowerCase().startsWith(q) ? 1 : 0));
        sel = 0;
        paint();
      };
      input.addEventListener('input', search);
      input.addEventListener('keydown', e => {
        if (e.key === 'ArrowDown') { sel = Math.min(sel + 1, results.length - 1); paint(); e.preventDefault(); }
        else if (e.key === 'ArrowUp') { sel = Math.max(sel - 1, 0); paint(); e.preventDefault(); }
        else if (e.key === 'Enter' && results[sel]) open(results[sel]);
        else if (e.key === 'Escape') closePalette();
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
    async function poll() {
      if (!bar) return;
      let p = null;
      try {
        const r = await fetch('/api/v1/apply', { credentials: 'same-origin' });
        if (r.ok) p = (await r.json()).pending;
      } catch { /* offline for a moment */ }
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
      what.textContent = `Change ${p.index} by ${p.actor} is live and waits for confirmation`;
      msg.textContent = '';
      bar.hidden = false;
      tick();
      ticker ||= setInterval(tick, 1000);
    }
    poll();
    setInterval(poll, 5000);
  });
})();
