// The assistant panel (docs/decisions/0034-ai-assistant.md;
// docs/development/design-system/components/Assistant): docked beside the
// page, opened from the top bar or with Ctrl+J. A question streams back as
// server-sent events: the checks it ran, then the answer as A2UI the server
// built and checked. The assistant never changes anything.
(() => {
  'use strict';

  const SUGGEST = ['What happens if I do not confirm a change?', 'How does the firewall decide which rule applies?', 'Where are private keys and passwords kept?'];

  function h(tag, attrs, ...kids) {
    const n = document.createElement(tag);
    for (const [k, v] of Object.entries(attrs || {})) {
      if (v == null || v === false) continue;
      if (k === 'class') n.className = v;
      else if (k === 'text') n.textContent = v;
      else if (k.startsWith('on')) n.addEventListener(k.slice(2), v);
      else n.setAttribute(k, v === true ? '' : v);
    }
    for (const k of kids.flat()) if (k != null && k !== false) n.append(k);
    return n;
  }
  function icon(name) {
    const svg = document.createElementNS('http://www.w3.org/2000/svg', 'svg');
    svg.setAttribute('aria-hidden', 'true');
    const use = document.createElementNS('http://www.w3.org/2000/svg', 'use');
    use.setAttribute('href', '/static/vendor/lucide/sprite.svg#' + name);
    svg.append(use);
    return svg;
  }
  const note = (tone, title, text) => h('div', { class: 'banner banner-' + tone + ' a2-banner', role: tone === 'danger' ? 'alert' : 'status' },
    icon(tone === 'warning' ? 'lock-keyhole' : tone === 'danger' ? 'circle-x' : 'info'), h('div', {}, h('b', { text: title + ' ' }), h('span', { text: text })));

  let status = null;
  let conv = '';
  let running = null;
  let returnFocus = null;
  let usePage = true;
  const r = window.A2UI ? window.A2UI.renderer() : null;

  const button = h('button', { type: 'button', class: 'ctx-assistant', id: 'ctx-assistant', 'aria-pressed': 'false', 'aria-controls': 'assistant',
    'aria-keyshortcuts': 'Control+J', title: 'Assistant (Ctrl J)', onclick: () => toggle() }, icon('message-square'), h('span', { text: 'Assistant' }));
  const badge = h('span', { class: 'as-model' });
  const log = h('div', { class: 'as-log', role: 'log', 'aria-live': 'polite', 'aria-label': 'Conversation' });
  const text = h('textarea', { id: 'as-ask', rows: '2', placeholder: 'Ask about Testudo' });
  const pageChip = h('span', { class: 'as-chip' });
  // The object the person asked about ("Ask about this"): kind, id, name.
  const selChip = h('span', { class: 'as-chip', hidden: true });
  let selection = null;
  const send = h('button', { type: 'submit', class: 'btn btn-primary as-send', 'aria-label': 'Send' }, icon('send'));
  const stop = h('button', { type: 'button', class: 'btn as-stop', hidden: true, onclick: () => running && running.abort() }, icon('circle-x'), 'Stop');
  const caption = h('div', { class: 'as-caption' });
  const form = h('form', { class: 'as-compose', onsubmit: e => { e.preventDefault(); ask(text.value); } },
    h('div', { class: 'as-chips' }, pageChip, selChip),
    h('label', { for: 'as-ask', class: 'visually-hidden', text: 'Ask the assistant' }),
    h('div', { class: 'as-input' }, text, send, stop),
    caption);
  const panel = h('aside', { class: 'assistant', id: 'assistant', 'aria-label': 'Assistant', hidden: true,
    onkeydown: e => { if (e.key === 'Escape' && !running) { e.stopPropagation(); toggle(false); } } },
    h('div', { class: 'as-head' }, h('h2', { text: 'Assistant' }), badge, h('span', { class: 'as-spacer' }),
      h('button', { type: 'button', class: 'ctx-btn', 'aria-label': 'New conversation', title: 'New conversation', onclick: () => start() }, icon('plus')),
      h('button', { type: 'button', class: 'ctx-btn', 'aria-label': 'Conversations', title: 'Conversations', onclick: () => history() }, icon('history')),
      h('button', { type: 'button', class: 'ctx-btn', 'aria-label': 'Close the assistant', title: 'Close', onclick: () => toggle(false) }, icon('x'))),
    log, form);

  text.addEventListener('keydown', e => {
    if (e.key === 'Enter' && !e.shiftKey && !e.isComposing) { e.preventDefault(); ask(text.value); }
  });

  function pageTitle() {
    const t = document.getElementById('view-title');
    return t ? t.textContent.trim() : '';
  }
  function chip() {
    const title = pageTitle();
    pageChip.replaceChildren();
    pageChip.hidden = !usePage || !title;
    if (!pageChip.hidden) {
      pageChip.append('Page: ' + title, h('button', { type: 'button', class: 'as-chip-x', 'aria-label': 'Leave the page out', onclick: () => { usePage = false; chip(); } }, icon('x')));
    }
    selChip.replaceChildren();
    selChip.hidden = !selection;
    if (selection) {
      selChip.append((selection.label || selection.kind) + ': ' + selection.name, h('button', { type: 'button', class: 'as-chip-x', 'aria-label': 'Leave ' + selection.name + ' out', onclick: () => { selection = null; chip(); } }, icon('x')));
    }
  }

  function toggle(open) {
    const show = open === undefined ? panel.hidden : open;
    if (show === !panel.hidden) return;
    panel.hidden = !show;
    document.body.classList.toggle('assistant-open', show);
    button.setAttribute('aria-pressed', String(show));
    if (show) {
      returnFocus = document.activeElement;
      usePage = true;
      chip();
      if (!log.childElementCount) start();
      text.focus();
    } else if (returnFocus && returnFocus.focus) {
      returnFocus.focus();
    }
  }

  // start shows the start state: what it can do, suggestions, recent
  // conversations; or why it cannot be asked here.
  async function start() {
    conv = '';
    const intro = h('div', { class: 'as-start' },
      h('p', { class: 'as-start-title', text: 'Ask about Testudo' }),
      h('p', { class: 'as-muted', text: 'I answer from the documentation and name my sources. I never change anything.' }));
    if (status && !status.enabled) {
      // Off: why, and how it is set up (two places in Settings).
      const setup = h('div', { class: 'as-setup' }, h('div', { class: 'as-label', text: 'To set it up' }),
        h('ol', {},
          h('li', {}, 'Add a model this node can reach under ', h('a', { href: '#/ai-endpoints', text: 'Settings › Assistant models' }),
            ' (an OpenAI-compatible address such as vLLM or Ollama), and switch it on (Enabled).'),
          status.settings_id
            // The narrowest node settings apply as a whole: name the ones
            // that count here, or switching on elsewhere does nothing.
            ? h('li', {}, 'Open ', h('a', { href: '#/node-settings?open=' + encodeURIComponent(status.settings_id), text: 'Settings › Node settings › ' + (status.settings_name || 'this node') }),
              ', the node settings that apply on this node, choose Edit, and in the section Assistant switch it on and choose that model.')
            : h('li', {}, 'Create ', h('a', { href: '#/node-settings', text: 'node settings' }), ' for this node or its site, and in the section Assistant switch it on and choose that model.')),
        h('p', { class: 'as-muted' }, 'Both need the right to change settings; ask an administrator otherwise. ',
          h('a', { href: '#/live/assistant-health', text: 'System › Health › Assistant' }), ' shows which link of the chain fails.'));
      log.replaceChildren(intro, note('info', 'Not set up here.', status.off || 'The assistant is off.'), setup);
      form.hidden = true;
      return;
    }
    form.hidden = false;
    const sugg = h('div', { class: 'as-suggest' }, h('div', { class: 'as-label', text: 'Try' }),
      SUGGEST.map(q => h('button', { type: 'button', class: 'as-suggestion', text: q, onclick: () => ask(q) })));
    log.replaceChildren(intro, sugg);
    const res = await fetch('/api/v1/assistant-conversations').catch(() => null);
    if (!res || !res.ok || conv) return;
    const list = await res.json();
    if (!list.length || log.firstChild !== intro) return;
    log.append(h('div', { class: 'as-recent' }, h('div', { class: 'as-label', text: 'Recent' }),
      list.slice(0, 3).map(c => h('button', { type: 'button', class: 'as-recent-item', onclick: () => open(c.id) }, h('span', { text: c.title || 'Untitled' }), h('span', { class: 'as-muted', text: when(c.updated) })))));
  }

  function when(t) {
    const d = (Date.now() - new Date(t).getTime()) / 1000;
    if (d < 90) return 'now';
    if (d < 3600) return Math.round(d / 60) + ' min ago';
    if (d < 86400) return Math.round(d / 3600) + ' h ago';
    return Math.round(d / 86400) + ' days ago';
  }

  async function history() {
    const res = await fetch('/api/v1/assistant-conversations').catch(() => null);
    if (!res || !res.ok) { log.replaceChildren(window.Empty.failed('The conversations could not be read', () => history())); return; }
    const list = await res.json();
    const items = list.map(c => h('li', {},
      h('button', { type: 'button', class: 'as-recent-item', onclick: () => open(c.id) }, h('span', { text: c.title || 'Untitled' }), h('span', { class: 'as-muted', text: when(c.updated) })),
      h('a', { class: 'as-muted', href: '/api/v1/assistant-conversations/' + encodeURIComponent(c.id) + '/export', download: 'conversation.md', text: 'Export' }),
      h('button', { type: 'button', class: 'ctx-btn', 'aria-label': 'Delete ' + (c.title || 'conversation'), onclick: async () => {
        const ok = await window.Feedback.confirm({ title: 'Delete this conversation?', body: 'It is removed for good. The audit log keeps what was checked.', confirmLabel: 'Delete', danger: true });
        if (!ok) return;
        const d = await fetch('/api/v1/assistant-conversations/' + encodeURIComponent(c.id), { method: 'DELETE' });
        if (d.ok) { if (c.id === conv) start(); else history(); }
      } }, icon('trash-2'))));
    log.replaceChildren(h('div', { class: 'as-label', text: 'Conversations' }),
      items.length ? h('ul', { class: 'as-history' }, items) : window.Empty.node('assistant.none', { compact: true }));
  }

  async function open(id) {
    const res = await fetch('/api/v1/assistant-conversations/' + encodeURIComponent(id)).catch(() => null);
    if (!res || !res.ok) return;
    const data = await res.json();
    conv = id;
    const nodes = [];
    for (const t of data.turns) {
      nodes.push(h('div', { class: 'as-q', text: t.question }));
      let msgs = [];
      try { msgs = JSON.parse(t.a2ui || '[]'); } catch { msgs = []; }
      const turn = h('div', { class: 'as-a' }, steps(JSON.parse(t.steps || '[]').map(s => ({ label: s.label, status: s.denied ? 'denied' : s.error ? 'failed' : 'ok' }))));
      for (const m of msgs) { const n = r && r.apply(m); if (n) turn.append(n); }
      nodes.push(turn);
    }
    log.replaceChildren(...nodes);
    form.hidden = false;
    log.scrollTop = log.scrollHeight;
    text.focus();
  }

  function steps(list) {
    if (!list.length) return null;
    const d = h('details', { class: 'as-steps' }, h('summary', { text: 'Checked ' + list.length + (list.length === 1 ? ' thing' : ' things') }),
      h('ol', {}, list.map(s => h('li', { class: 'as-step-' + s.status, text: s.label }))));
    return d;
  }

  async function ask(q) {
    q = (q || '').trim();
    if (!q || running) return;
    if (log.querySelector('.as-start')) log.replaceChildren();
    text.value = '';
    log.append(h('div', { class: 'as-q', text: q }));
    const turn = h('div', { class: 'as-a', 'aria-busy': 'true' });
    const live = [];
    const stepsBox = h('div', { class: 'as-working' }, h('span', { class: 'as-muted', text: 'Looking it up' }));
    turn.append(stepsBox);
    log.append(turn);
    log.scrollTop = log.scrollHeight;
    running = new AbortController();
    send.hidden = true;
    stop.hidden = false;
    let failed = '';
    try {
      const res = await fetch('/api/v1/assistant/turns', { method: 'POST', headers: { 'Content-Type': 'application/json', Accept: 'text/event-stream' }, signal: running.signal,
        body: JSON.stringify({ conversation: conv, text: q, page: usePage ? pageTitle() : '',
          selection: selection ? `${selection.label || selection.kind} ${selection.name}` + (selection.id ? ` (${selection.id})` : '') : '' }) });
      if (!res.ok) {
        let msg = 'The assistant did not answer (' + res.status + ').';
        try { const p = await res.json(); msg = p.message || msg; } catch { /* not JSON */ }
        failed = msg;
        turn.append(note(res.status === 403 || res.status === 429 || res.status === 503 ? 'warning' : 'danger', res.status === 429 ? 'Limit reached.' : res.status === 403 ? 'Not permitted.' : 'No answer.', msg));
      } else {
        const reader = res.body.getReader();
        const dec = new TextDecoder();
        let buf = '';
        for (;;) {
          const { done, value } = await reader.read();
          if (done) break;
          buf += dec.decode(value, { stream: true });
          let i;
          while ((i = buf.indexOf('\n\n')) >= 0) {
            const chunk = buf.slice(0, i);
            buf = buf.slice(i + 2);
            const data = chunk.split('\n').filter(l => l.startsWith('data:')).map(l => l.slice(5)).join('\n');
            if (!data) continue;
            let ev;
            try { ev = JSON.parse(data); } catch { continue; }
            if (ev.type === 'step') {
              live.push(ev.step);
              stepsBox.replaceChildren(h('span', { class: 'as-muted', text: ev.step.label }));
            } else if (ev.type === 'a2ui') {
              const n = r && r.apply(ev.a2ui);
              stepsBox.replaceWith(steps(live) || h('span'));
              if (n) turn.append(n);
            } else if (ev.type === 'error') {
              failed = ev.error;
              stepsBox.replaceWith(steps(live) || h('span'));
              turn.append(note('danger', 'No answer.', ev.error));
            } else if (ev.type === 'turn') {
              conv = ev.conversation || conv;
            }
          }
        }
      }
    } catch (e) {
      failed = e.name === 'AbortError' ? 'Stopped.' : 'The connection broke off.';
      turn.append(note('info', 'Stopped.', e.name === 'AbortError' ? 'You stopped this answer.' : 'The connection broke off. Ask again.'));
    } finally {
      if (stepsBox.isConnected) stepsBox.remove();
      turn.removeAttribute('aria-busy');
      running = null;
      send.hidden = false;
      stop.hidden = true;
      log.scrollTop = log.scrollHeight;
      if (window.Feedback && window.Feedback.announce) window.Feedback.announce(failed ? 'The assistant did not answer.' : 'The assistant answered.');
      text.focus();
    }
  }

  async function init() {
    const res = await fetch('/api/v1/assistant').catch(() => null);
    if (!res || !res.ok) return;
    status = await res.json();
    // Everyone who may ask sees the button; while no model is set up the
    // panel says how to set it up.
    if (!status.may) return;
    if (!status.enabled || !status.endpoint) {
      badge.textContent = 'Off';
      badge.className = 'as-model as-model-off';
      caption.textContent = 'The assistant is not set up on this node.';
    } else {
      badge.textContent = status.location === 'cloud' ? 'Cloud model · no personal data' : 'Local model';
      badge.className = 'as-model ' + (status.location === 'cloud' ? 'as-model-cloud' : 'as-model-local');
      caption.textContent = status.location === 'cloud'
        ? status.endpoint + ' at a provider, by your administrator\'s choice. It never sees personal data or secrets. Answers can be wrong: check the sources.'
        : status.endpoint + ' on your network. Nothing leaves it. Answers can be wrong: check the sources.';
    }
    const anchor = document.getElementById('ctx-drafts') || document.getElementById('ctx-activity');
    if (anchor) anchor.before(button);
    const app = document.querySelector('.app');
    if (app) app.append(panel);
    document.addEventListener('keydown', e => {
      if ((e.ctrlKey || e.metaKey) && !e.altKey && !e.shiftKey && (e.key === 'j' || e.key === 'J')) { e.preventDefault(); toggle(); }
    });
    window.addEventListener('hashchange', () => { if (!panel.hidden) chip(); });
  }

  // about opens the panel with an object as context and a suggested
  // question in the input ("Ask about this"); the person sends it.
  function about(obj, suggestion) {
    selection = obj && obj.name ? { kind: String(obj.kind || ''), id: String(obj.id || ''), name: String(obj.name), label: obj.label ? String(obj.label) : '' } : null;
    toggle(true);
    chip();
    if (suggestion && !running) { text.value = suggestion; text.focus(); text.select(); }
  }
  // available: whether the assistant can be asked here (for entry points).
  async function available() {
    try { const r = await fetch('/api/v1/assistant'); if (!r.ok) return false; const s = await r.json(); return !!s.enabled; } catch { return false; }
  }
  // on is known once at load, for menus built on the spot (row menus).
  let on = false;
  available().then(v => { on = v; });
  window.Assistant = { open: () => toggle(true), close: () => toggle(false), ask: q => { toggle(true); return ask(q); }, about, available, isOn: () => on };
  if (document.readyState === 'loading') document.addEventListener('DOMContentLoaded', init); else init();
})();
