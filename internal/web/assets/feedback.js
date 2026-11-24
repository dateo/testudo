// How the console answers (docs/webui-concept-4.md §3): one place for
// toasts, error notices, dialogs, banners, skeletons and busy buttons.
//
//   Feedback.ok(text, {undo, action})
//                                  a success or a note; 5 s, held while
//                                  hovered or focused; Undo and one
//                                  action ({label, run}) when given
//   Feedback.error(text, {details, retry})
//                                  stays until dismissed; Copy details
//   Feedback.confirm({...})        a modal question; resolves true or false
//   Feedback.ask({fields})         a modal with fields; resolves values or null
//   Feedback.banner(host, key, {level, text, action}) / .unbanner(key)
//   Feedback.skeleton(lines)       a placeholder shaped like text
//   Feedback.updating(host)        keeps host's content, marked, while it
//                                  refreshes; returns the end of the mark
//   Feedback.busy(button, fn)      idle -> busy -> done, no double submit
//   Feedback.announce(text)        said to screen readers
//
// Errors never go into a toast: a toast leaves by itself, an error stays
// until the operator has read it.
(function () {
  'use strict';
  const mk = (tag, cls, text) => {
    const n = document.createElement(tag);
    if (cls) n.className = cls;
    if (text != null) n.textContent = text;
    return n;
  };
  let stack = null;
  const stackEl = () => {
    if (stack?.isConnected) return stack;
    stack = mk('div', 'fb-stack');
    stack.setAttribute('aria-live', 'polite');
    document.body.append(stack);
    return stack;
  };
  let live = null;
  function announce(text) {
    if (!live?.isConnected) {
      live = mk('div', 'fb-sr');
      live.setAttribute('role', 'status');
      live.setAttribute('aria-live', 'polite');
      document.body.append(live);
    }
    live.textContent = '';
    setTimeout(() => { live.textContent = text; }, 30);
  }

  // ok is a toast: it goes after 5 s unless the pointer or focus is on it.
  function ok(text, opts = {}) {
    const t = mk('div', 'fb-toast');
    t.append(mk('span', 'fb-text', text));
    let timer = null;
    const go = () => t.remove();
    const arm = () => { clearTimeout(timer); timer = setTimeout(go, opts.ms || 5000); };
    if (opts.undo) {
      const u = mk('button', 'fb-act', 'Undo');
      u.type = 'button';
      u.onclick = async () => { clearTimeout(timer); u.disabled = true; try { await opts.undo(); } finally { go(); } };
      t.append(u);
    }
    if (opts.action) {
      const a = mk('button', 'fb-act', opts.action.label);
      a.type = 'button';
      a.onclick = () => { go(); opts.action.run(); };
      t.append(a);
    }
    t.addEventListener('mouseenter', () => clearTimeout(timer));
    t.addEventListener('mouseleave', arm);
    t.addEventListener('focusin', () => clearTimeout(timer));
    t.addEventListener('focusout', arm);
    stackEl().append(t);
    arm();
    return t;
  }

  // error stays until dismissed. The same text twice is one notice.
  function error(text, opts = {}) {
    const s = stackEl();
    for (const n of s.querySelectorAll('.fb-error')) if (n.dataset.text === text) { n.classList.remove('fb-again'); void n.offsetWidth; n.classList.add('fb-again'); return n; }
    const n = mk('div', 'fb-error');
    n.setAttribute('role', 'alert');
    n.dataset.text = text;
    n.append(mk('span', 'fb-text', text));
    const acts = mk('span', 'fb-acts');
    if (opts.retry) {
      const r = mk('button', 'fb-act', 'Retry');
      r.type = 'button';
      r.onclick = () => { n.remove(); opts.retry(); };
      acts.append(r);
    }
    const copy = mk('button', 'fb-act', 'Copy details');
    copy.type = 'button';
    copy.onclick = () => {
      const d = [text, opts.details || '', `at ${new Date().toISOString()}`, `page ${location.hash || '#/'}`].filter(Boolean).join('\n');
      navigator.clipboard?.writeText(d).then(() => { copy.textContent = 'Copied'; }, () => { copy.textContent = 'Copy failed'; });
    };
    const close = mk('button', 'fb-close', '×');
    close.type = 'button';
    close.setAttribute('aria-label', 'Dismiss');
    close.onclick = () => n.remove();
    acts.append(copy, close);
    n.append(acts);
    s.append(n);
    return n;
  }

  // confirm asks in a modal dialog. danger marks the confirming button;
  // typeToConfirm makes the operator type that word or name first.
  function confirm({ title, body, impact, confirmLabel = 'Continue', cancelLabel = 'Cancel', danger = false, typeToConfirm = '' } = {}) {
    return new Promise(resolve => {
      const d = mk('dialog', 'cfg cfg-dialog fb-dialog');
      d.setAttribute('aria-labelledby', 'fb-dialog-title');
      const h = mk('h2', 'fb-title', title);
      h.id = 'fb-dialog-title';
      d.append(h);
      if (body) d.append(mk('p', '', body));
      if (impact) {
        const ul = mk('ul', 'fb-impact');
        for (const line of [].concat(impact)) ul.append(mk('li', '', line));
        d.append(ul);
      }
      const yes = mk('button', danger ? 'btn btn-danger' : 'btn btn-primary', confirmLabel);
      yes.type = 'button';
      let input = null;
      if (typeToConfirm) {
        const lbl = mk('label', 'fb-type');
        lbl.append(mk('span', '', `Type ${typeToConfirm} to confirm`));
        input = mk('input', 'input');
        input.autocomplete = 'off';
        input.spellcheck = false;
        lbl.append(input);
        d.append(lbl);
        yes.disabled = true;
        input.addEventListener('input', () => { yes.disabled = input.value.trim() !== typeToConfirm; });
      }
      const no = mk('button', 'btn', cancelLabel);
      no.type = 'button';
      const row = mk('div', 'actions');
      // The safe answer first, the action last (Dialog).
      row.append(no, yes);
      d.append(row);
      let answer = false;
      const done = v => { answer = v; d.close(); };
      yes.onclick = () => done(true);
      no.onclick = () => done(false);
      d.addEventListener('close', () => { d.remove(); resolve(answer); });
      document.body.append(d);
      d.showModal();
      (input || no).focus();
    });
  }

  // ask is a dialog with fields; it resolves to {name: value} or null.
  // A field: {name, label, type ('text', 'password', 'textarea'), help,
  // min (length), same (the name of a field it must equal)}.
  function ask({ title, body, fields = [], confirmLabel = 'Continue', danger = false } = {}) {
    return new Promise(resolve => {
      const d = mk('dialog', 'cfg cfg-dialog fb-dialog');
      d.setAttribute('aria-labelledby', 'fb-dialog-title');
      const h = mk('h2', 'fb-title', title);
      h.id = 'fb-dialog-title';
      const form = mk('form');
      form.method = 'dialog';
      form.append(h);
      if (body) form.append(mk('p', '', body));
      const inputs = {};
      for (const f of fields) {
        const lbl = mk('label', 'fb-type');
        lbl.append(mk('span', '', f.label));
        const inp = mk(f.type === 'textarea' ? 'textarea' : 'input');
        if (f.type !== 'textarea') inp.type = f.type || 'text';
        if (f.type === 'textarea') inp.rows = 4;
        inp.required = f.optional !== true;
        if (f.min) inp.minLength = f.min;
        inp.autocomplete = f.type === 'password' ? (f.current ? 'current-password' : 'new-password') : 'off';
        inp.spellcheck = false;
        lbl.append(inp);
        if (f.help) lbl.append(mk('small', '', f.help));
        inputs[f.name] = inp;
        form.append(lbl);
      }
      const msg = mk('p', 'err');
      msg.hidden = true;
      const yes = mk('button', danger ? 'btn btn-danger' : 'btn btn-primary', confirmLabel);
      yes.type = 'submit';
      const no = mk('button', 'btn', 'Cancel');
      no.type = 'button';
      const row = mk('div', 'actions');
      // The safe answer first, the action last (Dialog).
      row.append(no, yes);
      form.append(msg, row);
      d.append(form);
      let answer = null;
      form.addEventListener('submit', ev => {
        for (const f of fields) {
          if (f.same && inputs[f.name].value !== inputs[f.same].value) {
            ev.preventDefault();
            msg.textContent = `${f.label} differs from ${fields.find(x => x.name === f.same)?.label || f.same}.`;
            msg.hidden = false;
            inputs[f.name].focus();
            return;
          }
        }
        answer = Object.fromEntries(Object.entries(inputs).map(([k, v]) => [k, v.value]));
      });
      no.onclick = () => d.close();
      d.addEventListener('close', () => { d.remove(); resolve(answer); });
      document.body.append(d);
      d.showModal();
      (Object.values(inputs)[0] || no).focus();
    });
  }

  // banner is a lasting condition at the top of host, one per key.
  const banners = new Map();
  function banner(host, key, { level = 'info', text, action } = {}) {
    unbanner(key);
    const b = mk('div', `fb-banner fb-${level}`);
    b.setAttribute('role', level === 'error' ? 'alert' : 'status');
    b.append(mk('span', 'fb-text', text));
    if (action) {
      const a = mk('button', 'fb-act', action.label);
      a.type = 'button';
      a.onclick = action.run;
      b.append(a);
    }
    host.prepend(b);
    banners.set(key, b);
    return b;
  }
  function unbanner(key) { banners.get(key)?.remove(); banners.delete(key); }

  // skeleton is grey lines shaped like the text that will come.
  function skeleton(lines = 3) {
    const s = mk('div', 'fb-skeleton');
    s.setAttribute('aria-busy', 'true');
    s.setAttribute('aria-label', 'Loading');
    for (let i = 0; i < lines; i++) s.append(mk('span', 'dt-skeleton'));
    return s;
  }
  // later shows the skeleton only when the answer takes longer than 300 ms,
  // so quick answers do not flicker.
  function later(host, lines = 3) {
    const t = setTimeout(() => { if (host.isConnected) host.replaceChildren(skeleton(lines)); }, 300);
    return () => clearTimeout(t);
  }

  // updating marks host as being refreshed while it keeps what it shows
  // (stale while refreshing): aria-busy at once, a dimmed look after
  // 300 ms. It returns the function that ends the mark.
  function updating(host) {
    if (!host) return () => {};
    host.setAttribute('aria-busy', 'true');
    const t = setTimeout(() => host.classList.add('fb-updating'), 300);
    return () => { clearTimeout(t); host.removeAttribute('aria-busy'); host.classList.remove('fb-updating'); };
  }

  // busy runs fn with the button busy, then marks it done for a second.
  async function busy(button, fn) {
    if (button.dataset.busy) return undefined;
    button.dataset.busy = '1';
    button.setAttribute('aria-busy', 'true');
    button.style.minWidth = button.offsetWidth + 'px';
    button.disabled = true;
    try {
      const r = await fn();
      button.classList.add('fb-done');
      setTimeout(() => button.classList.remove('fb-done'), 1000);
      return r;
    } finally {
      delete button.dataset.busy;
      button.removeAttribute('aria-busy');
      button.disabled = false;
      if (document.activeElement === document.body) button.focus();
    }
  }

  window.Feedback = { ok, error, confirm, ask, banner, unbanner, skeleton, later, updating, busy, announce };
})();
