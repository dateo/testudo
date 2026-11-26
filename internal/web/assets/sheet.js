// The SideSheet (docs/design/components/SideSheet): the inspector docked to
// the right edge below the top bar, beside the list, never a modal over it.
// Anatomy, top to bottom: a navigation bar (kind, position, previous and
// next, Open as page, Close), the header the caller fills (name, state,
// facts, actions; its overflow menu here), the body, and the footer (at
// most three things: primary, Cancel, status). The discard question
// replaces the footer in place. One sheet at a time.
'use strict';

const Sheet = (() => {
  const MIN = 480;
  let cur = null;      // { o, root, nav, head, body, foot, back, more }
  let width = null;

  const narrow = () => window.matchMedia('(max-width: 899px)').matches;
  const clamp = w => Math.round(Math.max(MIN, Math.min(w, window.innerWidth * 0.9)));
  const startWidth = () => clamp(width ?? Prefs.get('sheet.width') ?? Prefs.get('sheet:width') ?? 560);
  const icon = (name, label) => {
    const s = document.createElementNS('http://www.w3.org/2000/svg', 'svg');
    s.setAttribute('class', 'i');
    if (label) { s.setAttribute('role', 'img'); s.setAttribute('aria-label', label); } else s.setAttribute('aria-hidden', 'true');
    const u = document.createElementNS('http://www.w3.org/2000/svg', 'use');
    u.setAttribute('href', '/static/vendor/lucide/sprite.svg#' + name);
    s.append(u);
    return s;
  };

  // place keeps the sheet below whatever is pinned at the top: measured
  // when those change size, never on scroll.
  function place() {
    if (!cur) return;
    let top = document.querySelector('.topbar')?.getBoundingClientRect().bottom || 0;
    const bar = document.getElementById('pending-bar');
    if (bar && !bar.hidden) top = Math.max(top, bar.getBoundingClientRect().bottom);
    cur.root.style.setProperty('--sheet-top', Math.max(0, Math.round(top)) + 'px');
    if (!narrow()) cur.root.style.width = startWidth() + 'px';
  }

  function grip(root) {
    // A focusable separator states its value: the panel's width in pixels.
    const g = el('div', { class: 'resize', role: 'separator', 'aria-orientation': 'vertical', 'aria-label': 'Resize the panel', tabindex: '0',
      'aria-valuemin': String(MIN), 'aria-valuemax': String(Math.round(window.innerWidth * 0.9)), 'aria-valuenow': String(startWidth()) });
    const set = w => { width = clamp(w); root.style.width = width + 'px'; g.setAttribute('aria-valuenow', String(width)); };
    g.addEventListener('pointerdown', e => {
      if (narrow()) return;
      e.preventDefault();
      g.setPointerCapture(e.pointerId);
      const move = ev => set(window.innerWidth - ev.clientX);
      const up = () => { g.removeEventListener('pointermove', move); g.removeEventListener('pointerup', up); Prefs.set('sheet.width', width); };
      g.addEventListener('pointermove', move);
      g.addEventListener('pointerup', up);
    });
    // The keyboard resizes too: left widens, right narrows.
    g.addEventListener('keydown', e => {
      const d = { ArrowLeft: 40, ArrowRight: -40 }[e.key];
      if (!d) return;
      e.preventDefault();
      set(root.getBoundingClientRect().width + d);
      Prefs.set('sheet.width', width);
    });
    return g;
  }

  // The navigation bar: what is open, where in the list, and the way out.
  function navBar(o) {
    const pos = o.position;
    const btn = (name, label, onclick, disabled) => el('button', { type: 'button', class: 'btn btn-sm btn-ghost btn-icon', 'aria-label': label, title: label, disabled: disabled || null, onclick }, icon(name));
    return el('div', { class: 'sheet-nav' },
      el('span', { class: 'kind' }, o.icon ? icon(o.icon) : null, el('span', { text: o.kind || '' })),
      pos ? el('span', { class: 'sheet-pos', text: `${pos.index} of ${pos.total}` }) : null,
      el('span', { class: 'spacer' }),
      o.step ? btn('chevron-up', 'Previous (K)', () => o.step(-1), pos && pos.index <= 1) : null,
      o.step ? btn('chevron-down', 'Next (J)', () => o.step(1), pos && pos.index >= pos.total) : null,
      o.pageHref ? el('a', { class: 'btn btn-sm btn-ghost btn-icon', href: o.pageHref, 'aria-label': 'Open as page', title: 'Open as page' }, icon('external-link')) : null,
      btn('x', 'Close (Esc)', () => close()));
  }

  // ask puts a question into the footer instead of a browser dialog: the
  // question, then the safe answer, then the one that loses something.
  function ask(text, yes, no, onYes) {
    const prev = [...cur.foot.childNodes];
    const wasHidden = cur.foot.hidden;
    const keep = () => { if (!cur) return; cur.foot.replaceChildren(...prev); cur.foot.hidden = wasHidden; cur.foot.classList.remove('asking'); };
    const box = el('div', { class: 'sheet-ask', role: 'alertdialog', 'aria-label': text },
      el('span', { text }),
      el('button', { type: 'button', class: 'btn', text: no, onclick: keep }),
      el('button', { type: 'button', class: 'btn btn-danger', text: yes, onclick: () => { keep(); (onYes || finish)(); } }));
    cur.foot.hidden = false;
    cur.foot.classList.add('asking');
    cur.foot.replaceChildren(box);
    box.querySelector('button')?.focus();
  }

  function finish(replaced) {
    if (!cur) return;
    const { o, root, back, ro } = cur;
    cur = null;
    ro?.disconnect();
    root.remove();
    document.body.classList.remove('sheet-open');
    if (!replaced) {
      o.onClose?.();
      if (back?.isConnected) back.focus();
      document.dispatchEvent(new CustomEvent('testudo:sheet-closed'));
    }
  }

  // close closes the sheet; with unsaved edits it asks first.
  function close() {
    if (!cur) return;
    const n = cur.parts?.dirty ? cur.parts.dirty() : cur.o.dirty?.();
    if (n) return ask(typeof n === 'number' ? `Discard ${n} unsaved ${n === 1 ? 'change' : 'changes'}?` : 'Discard the unsaved changes?', 'Discard', 'Keep editing');
    finish();
  }

  // The header's overflow menu: every action that is not the primary one
  // or a common next step; Delete last, in red.
  function overflow(items) {
    if (!cur) return;
    cur.more = [...(cur.more || []), ...items.filter(Boolean)];
    cur.head.querySelector('.sheet-more')?.remove();
    const row = cur.head.querySelector('.sheet-actions');
    if (!row || !cur.more.length) return;
    const list = [...cur.more].sort((a, b) => (a.danger ? 1 : 0) - (b.danger ? 1 : 0));
    const menu = el('div', { class: 'pop menu sheet-menu', role: 'menu', hidden: true });
    const btn = el('button', { type: 'button', class: 'btn btn-icon sheet-more', 'aria-label': 'More actions', title: 'More actions', 'aria-haspopup': 'menu', 'aria-expanded': 'false' }, icon('ellipsis'));
    const shut = () => { menu.hidden = true; btn.setAttribute('aria-expanded', 'false'); };
    for (const it of list) {
      menu.append(el('button', { type: 'button', role: 'menuitem', class: 'opt' + (it.danger ? ' danger' : ''), onclick: () => { shut(); it.run(); } },
        it.icon ? icon(it.icon) : el('span'), el('span', { text: it.label })));
    }
    btn.addEventListener('click', () => {
      const open = menu.hidden;
      menu.hidden = !open;
      btn.setAttribute('aria-expanded', String(open));
      if (open) menu.querySelector('button')?.focus();
    });
    menu.addEventListener('keydown', e => {
      const items = [...menu.querySelectorAll('button')];
      const i = items.indexOf(document.activeElement);
      if (e.key === 'Escape') { e.preventDefault(); e.stopPropagation(); shut(); btn.focus(); }
      if (e.key === 'ArrowDown') { e.preventDefault(); items[(i + 1) % items.length]?.focus(); }
      if (e.key === 'ArrowUp') { e.preventDefault(); items[(i - 1 + items.length) % items.length]?.focus(); }
    });
    menu.addEventListener('focusout', e => { if (!menu.contains(e.relatedTarget) && e.relatedTarget !== btn) shut(); });
    row.append(el('span', { class: 'sheet-more-wrap' }, btn, menu));
  }

  document.addEventListener('keydown', e => {
    if (!cur || e.defaultPrevented) return;
    if (e.key === 'Escape') {
      // A menu or a dialog over the sheet closes first.
      if (document.querySelector('.dt-popup, .palette-backdrop, .sheet-menu:not([hidden])')) return;
      e.preventDefault();
      if (cur.parts?.onEscape?.() || cur.o.onEscape?.()) return;
      close();
      return;
    }
    const typing = e.target.matches?.('input, select, textarea, [contenteditable="true"]');
    if (typing || e.ctrlKey || e.metaKey || e.altKey || !cur.o.step) return;
    const d = { j: 1, ArrowDown: 1, k: -1, ArrowUp: -1 }[e.key];
    if (!d) return;
    // Arrows move between rows only from the sheet itself or its bars, so
    // they still scroll the body and move through a focused list.
    if (e.key.startsWith('Arrow') && e.target !== cur.root && !cur.nav.contains(e.target) && !cur.head.contains(e.target)) return;
    e.preventDefault();
    cur.o.step(d);
  });
  window.addEventListener('resize', place);
  { const pb = document.getElementById('pending-bar'); if (pb) new MutationObserver(place).observe(pb, { attributes: true, attributeFilter: ['hidden'] }); }

  return {
    // open shows a sheet and returns its parts: head, body and foot to
    // fill. o: label (for assistive technology), kind and icon (the
    // navigation bar), position ({index, total} in the list), pageHref
    // (Open as page), onClose, dirty() (a count or true: asks before
    // closing), onEscape() (true when it handled Escape, as leaving edit
    // mode does), step(+1|-1) (the next or previous row of the list),
    // back (the element to focus again on close; defaults to the focused
    // one). Opening while one is open replaces its content and keeps where
    // focus returns to.
    open(o = {}) {
      const back = cur ? cur.back : (o.back || document.activeElement);
      if (cur) finish(true);
      const nav = navBar(o);
      const head = el('header', { class: 'sheet-head' });
      // The body scrolls on its own: the keyboard reaches it too.
      const body = el('div', { class: 'sheet-body', tabindex: '0' });
      const foot = el('footer', { class: 'sheet-foot' });
      const root = el('aside', { class: 'sheet cfg', role: 'dialog', 'aria-modal': 'false', 'aria-label': o.label || 'Detail', tabindex: '-1' });
      root.append(grip(root), nav, head, body, foot);
      cur = { o, root, nav, head, body, foot, back };
      document.body.append(root);
      document.body.classList.add('sheet-open');
      // Placement follows the top bar and the pending-change bar.
      const ro = new ResizeObserver(place);
      for (const n of [document.querySelector('.topbar'), document.getElementById('pending-bar')]) if (n) ro.observe(n);
      cur.ro = ro;
      place();
      // Focus goes into the sheet once its content is there.
      requestAnimationFrame(() => { if (cur?.root === root && !root.contains(document.activeElement)) root.focus(); });
      const mine = () => cur?.root === root;
      // The caller may set parts.onEscape and parts.dirty while it shows
      // (edit mode leaves on Escape; its form says what changed).
      const parts = { nav, head, body, foot, root, close,
        ask: (t, y, n, onYes) => mine() && ask(t, y, n, onYes),
        overflow: items => mine() && overflow(items),
        resetOverflow: () => { if (mine()) cur.more = []; } };
      cur.parts = parts;
      return parts;
    },
    close,
    // closeNow closes without asking (after a save).
    closeNow: () => finish(),
    // notice puts one line under the navigation bar, such as "Changed by
    // alice at 14:02", with at most one action; null removes it. What the
    // sheet shows stays as it is (ADR UI state U2.5).
    notice(n) {
      if (!cur) return;
      cur.root.querySelector(':scope > .sheet-notice')?.remove();
      if (!n) return;
      const box = el('div', { class: 'sheet-notice ' + (n.tone ? 'sheet-notice-' + n.tone : ''), role: 'status' }, el('span', { text: n.text }));
      if (n.action) box.append(el('button', { type: 'button', class: 'btn btn-sm', text: n.action.label, onclick: () => n.action.run() }));
      cur.nav.after(box);
    },
    isOpen: () => !!cur,
    root: () => cur?.root || null,
    icon,
  };
})();
