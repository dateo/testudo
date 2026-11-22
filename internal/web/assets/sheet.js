// The side sheet: one panel from the right edge for an object's detail, a
// quick edit, a rule being drafted and the wizards. It spans the viewport
// from below the top bar (and the pending-change bar) to the bottom, the
// page under it keeps its width and stays usable, the header and footer
// stay put while the body scrolls. One sheet at a time.
'use strict';

const Sheet = (() => {
  const MIN = 480;
  let cur = null;      // { o, root, head, body, foot, back }
  let width = null;

  const narrow = () => window.matchMedia('(max-width: 900px)').matches;
  const clamp = w => Math.round(Math.max(MIN, Math.min(w, window.innerWidth * 0.9)));
  const startWidth = () => clamp(width ?? Prefs.get('sheet:width') ?? window.innerWidth * 0.4);

  // place keeps the sheet below whatever is pinned at the top.
  function place() {
    if (!cur) return;
    let top = document.querySelector('.topbar')?.getBoundingClientRect().bottom || 0;
    const bar = document.getElementById('pending-bar');
    if (bar && !bar.hidden) top = Math.max(top, bar.getBoundingClientRect().bottom);
    cur.root.style.setProperty('--sheet-top', Math.max(0, Math.round(top)) + 'px');
    if (!narrow()) cur.root.style.width = startWidth() + 'px';
  }

  function grip(root) {
    const g = el('div', { class: 'sheet-grip', role: 'separator', 'aria-orientation': 'vertical', 'aria-label': 'Resize the panel', tabindex: '0' });
    const set = w => { width = clamp(w); root.style.width = width + 'px'; };
    g.addEventListener('pointerdown', e => {
      if (narrow()) return;
      e.preventDefault();
      g.setPointerCapture(e.pointerId);
      const move = ev => set(window.innerWidth - ev.clientX);
      const up = () => { g.removeEventListener('pointermove', move); g.removeEventListener('pointerup', up); Prefs.set('sheet:width', width); };
      g.addEventListener('pointermove', move);
      g.addEventListener('pointerup', up);
    });
    // The keyboard resizes too: left widens, right narrows.
    g.addEventListener('keydown', e => {
      const d = { ArrowLeft: 40, ArrowRight: -40 }[e.key];
      if (!d) return;
      e.preventDefault();
      set(root.getBoundingClientRect().width + d);
      Prefs.set('sheet:width', width);
    });
    return g;
  }

  // ask puts a question into the footer instead of a browser dialog.
  function ask(text, yes, no) {
    const prev = [...cur.foot.childNodes];
    const keep = () => { cur?.foot.replaceChildren(...prev); };
    const box = el('div', { class: 'sheet-ask', role: 'alertdialog', 'aria-label': text },
      el('span', { text }),
      el('button', { type: 'button', class: 'danger', text: yes, onclick: () => { keep(); finish(); } }),
      el('button', { type: 'button', text: no, onclick: keep }));
    cur.foot.replaceChildren(box);
    box.querySelector('button')?.focus();
  }

  function finish(replaced) {
    if (!cur) return;
    const { o, root, back } = cur;
    cur = null;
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
    if (cur.o.dirty?.()) return ask('Discard the changes?', 'Discard', 'Keep editing');
    finish();
  }

  document.addEventListener('keydown', e => {
    if (!cur || e.defaultPrevented) return;
    if (e.key === 'Escape') {
      // A menu or a dialog over the sheet closes first.
      if (document.querySelector('.dt-popup, .palette-backdrop')) return;
      e.preventDefault();
      close();
      return;
    }
    const typing = e.target.matches?.('input, select, textarea, [contenteditable="true"]');
    if (typing || e.ctrlKey || e.metaKey || e.altKey || !cur.o.step) return;
    const d = { j: 1, ArrowDown: 1, k: -1, ArrowUp: -1 }[e.key];
    if (!d) return;
    // Arrows move between rows only from the sheet itself or its header,
    // so they still scroll the body and move through a focused list.
    if (e.key.startsWith('Arrow') && e.target !== cur.root && !cur.head.contains(e.target)) return;
    e.preventDefault();
    cur.o.step(d);
  });
  window.addEventListener('resize', place);
  window.addEventListener('scroll', place, { passive: true });
  new MutationObserver(place).observe(document.getElementById('pending-bar') || document.body, { attributes: true, childList: true });

  return {
    // open shows a sheet and returns its parts: head, body and foot to
    // fill. o: label (for assistive technology), onClose, dirty() (asks
    // before closing), step(+1|-1) (the next or previous row of the list
    // under it), back (the element to focus again on close; defaults to
    // the focused one). Opening while one is open replaces its content
    // and keeps where focus returns to.
    open(o = {}) {
      const back = cur ? cur.back : (o.back || document.activeElement);
      if (cur) finish(true);
      const head = el('header', { class: 'sheet-head' });
      const body = el('div', { class: 'sheet-body' });
      const foot = el('footer', { class: 'sheet-foot' });
      const root = el('aside', { class: 'sheet cfg', role: 'dialog', 'aria-modal': 'false', 'aria-label': o.label || 'Detail', tabindex: '-1' });
      root.append(grip(root), head, body, foot);
      cur = { o, root, head, body, foot, back };
      document.body.append(root);
      document.body.classList.add('sheet-open');
      place();
      // Focus goes into the sheet once its content is there.
      requestAnimationFrame(() => { if (cur?.root === root && !root.contains(document.activeElement)) root.focus(); });
      return { head, body, foot, root, close, ask: (t, y, n) => cur?.root === root && ask(t, y, n) };
    },
    close,
    // closeNow closes without asking (after a save).
    closeNow: () => finish(),
    isOpen: () => !!cur,
    root: () => cur?.root || null,
  };
})();
