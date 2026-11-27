// A2UI v1.0 for the assistant (docs/decisions/0034-ai-assistant.md, AI4):
// the part of the protocol the server sends, drawn with the console's own
// components from the dateo catalog (Stack, Section, Text, Banner,
// NavigateButton, DiagnoseResult, EvidenceList). The
// server builds and checks every message; this renderer still draws only
// what it knows, as text, never as HTML, and links only inside the console.
//
//   const r = A2UI.renderer();
//   const node = r.apply(message);   // the surface's element, or null
(() => {
  'use strict';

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
    svg.setAttribute('class', 'i');
    svg.setAttribute('aria-hidden', 'true');
    const use = document.createElementNS('http://www.w3.org/2000/svg', 'use');
    use.setAttribute('href', '/static/vendor/lucide/sprite.svg#' + name);
    svg.append(use);
    return svg;
  }

  // inline turns one line of the Markdown subset into nodes: `code`,
  // **bold**, *emphasis*, [label](#/route or docs:id) and citations [n].
  const INLINE = /(`[^`]+`)|(\*\*[^*]+\*\*)|(\*[^*\s][^*]*\*)|(\[[^\]]+\]\((?:#\/|docs:)[^)\s]*\))|(\[\d+\])/g;
  function inline(text, ctx) {
    const out = [];
    let last = 0;
    for (const m of text.matchAll(INLINE)) {
      if (m.index > last) out.push(text.slice(last, m.index));
      const t = m[0];
      if (m[1]) out.push(h('code', { text: t.slice(1, -1) }));
      else if (m[2]) out.push(h('strong', { text: t.slice(2, -2) }));
      else if (m[3]) out.push(h('em', { text: t.slice(1, -1) }));
      else if (m[4]) {
        const label = t.slice(1, t.indexOf(']('));
        const href = t.slice(t.indexOf('](') + 2, -1);
        out.push(href.startsWith('#/') ? h('a', { href, text: label }) : h('span', { class: 'a2-doc', title: href.slice(5), text: label }));
      } else if (m[5]) {
        const n = Number(t.slice(1, -1));
        const src = ctx.sources && ctx.sources.find(s => s.n === n);
        out.push(src ? h('sup', { class: 'a2-cite' }, h('a', { href: '#', 'aria-label': 'Source ' + n + ': ' + src.title, text: String(n),
          onclick: e => { e.preventDefault(); const li = ctx.list && ctx.list.querySelector('[data-n="' + n + '"]'); if (li) { li.scrollIntoView({ block: 'nearest' }); li.focus(); } } })) : t);
      }
      last = m.index + t.length;
    }
    if (last < text.length) out.push(text.slice(last));
    return out;
  }

  // markdown turns the text into paragraphs and lists.
  function markdown(text, ctx) {
    const out = [];
    for (const block of String(text).split(/\n\s*\n/)) {
      const lines = block.split('\n').filter(l => l.trim() !== '');
      if (!lines.length) continue;
      if (lines.every(l => /^\s*[-*]\s+/.test(l))) {
        out.push(h('ul', {}, lines.map(l => h('li', {}, inline(l.replace(/^\s*[-*]\s+/, ''), ctx)))));
      } else if (lines.every(l => /^\s*\d+[.)]\s+/.test(l))) {
        out.push(h('ol', {}, lines.map(l => h('li', {}, inline(l.replace(/^\s*\d+[.)]\s+/, ''), ctx)))));
      } else {
        const p = h('p');
        lines.forEach((l, i) => { if (i) p.append(h('br')); p.append(...inline(l, ctx)); });
        out.push(p);
      }
    }
    return out;
  }

  // A NavigateButton opens a console route with the table's terms, an
  // object, a view or Diagnose's src and dst; the server built the
  // address, this checks it again.
  const ROUTE = /^#\/[a-z0-9][a-z0-9/-]*$/;
  function address(route, query) {
    if (!ROUTE.test(route || '')) return null;
    if (!query) return route;
    const q = new URLSearchParams(query);
    for (const k of q.keys()) if (!['q', 'open', 'view', 'src', 'dst'].includes(k)) return null;
    return route + '?' + q.toString().replace(/\+/g, '%20');
  }

  const TRUST = { verified: ['Verified', 'a2-trust ok'], not_reviewed: ['Not reviewed', 'a2-trust'] };
  const TONE = { info: 'info', warning: 'triangle-alert', danger: 'circle-x' };

  const components = {
    Stack: (c, draw) => h('div', { class: 'a2-stack' }, (c.children || []).map(draw)),
    Section: (c, draw) => h('section', { class: 'a2-section' }, h('h3', { text: c.title || '' }), (c.children || []).map(draw)),
    Text: c => {
      const sources = Array.isArray(c.sources) ? c.sources : [];
      const list = sources.length ? h('ol', { class: 'a2-sources', 'aria-label': 'Sources' }, sources.map(s => {
        const [label, cls] = TRUST[s.trust] || TRUST.not_reviewed;
        return h('li', { 'data-n': String(s.n), tabindex: '-1' },
          h('span', { class: 'a2-src-n', text: String(s.n) }),
          h('span', { class: 'a2-src-main' }, h('span', { class: 'a2-src-title', text: s.title || s.id }), h('span', { class: 'a2-src-id', text: s.id })),
          h('span', { class: 'a2-src-trust' }, h('span', { class: cls, text: label }), s.stale ? h('span', { class: 'a2-stale', text: 'older than its code' }) : null));
      })) : null;
      const ctx = { sources, list };
      return h('div', { class: 'a2-text' }, markdown(c.text || '', ctx), list ? h('div', { class: 'a2-src-head', text: 'Sources' }) : null, list);
    },
    Banner: c => h('div', { class: 'banner banner-' + (c.tone === 'danger' ? 'danger' : c.tone === 'warning' ? 'warning' : 'info') + ' a2-banner', role: c.tone === 'danger' ? 'alert' : null },
      icon(TONE[c.tone] || 'info'), h('div', {}, h('b', { text: (c.title || '') + ' ' }), h('span', { text: c.text || '' }))),
    // DiagnoseResult: the verdict first (verdict tokens), where it stops,
    // the deciding rule, then the stages, the stopping one marked.
    DiagnoseResult: c => {
      const v = ['pass', 'block'].includes(c.verdict) ? c.verdict : 'unknown';
      const word = { pass: 'Passes', block: 'Blocked', unknown: 'Not determined' }[v];
      const steps = Array.isArray(c.steps) ? c.steps : [];
      return h('div', { class: 'a2-diag', role: 'group', 'aria-label': c.title || 'Check' },
        h('div', { class: 'a2-diag-head' }, h('span', { class: 'a2-verdict ' + v, text: word }), h('span', { class: 'a2-diag-title', text: c.title || '' })),
        c.where ? h('div', { class: 'a2-diag-line' }, h('span', { class: 'a2-k', text: 'Stops at ' }), h('span', { text: c.where })) : null,
        c.rule ? h('div', { class: 'a2-diag-line' }, h('span', { class: 'a2-k', text: 'Rule ' }), h('span', { class: 'a2-mono', text: c.rule })) : null,
        steps.length ? h('ol', { class: 'a2-steps' }, steps.map(s => {
          const st = ['pass', 'block', 'warn', 'info'].includes(s.state) ? s.state : 'unknown';
          return h('li', { class: 'a2-step ' + st }, h('span', { class: 'a2-step-dot', 'aria-hidden': 'true' }),
            h('span', { class: 'a2-step-main' }, h('span', { class: 'a2-step-title', text: s.title || '' }), h('span', { class: 'a2-step-text', text: s.text || '' })),
            h('span', { class: 'visually-hidden', text: ' (' + st + ')' }));
        })) : null);
    },
    // EvidenceList: the records the answer rests on.
    EvidenceList: c => {
      const items = Array.isArray(c.items) ? c.items : [];
      const kind = { log: 'Log', anomaly: 'Anomaly', object: 'Object', diagnose: 'Diagnose', lookup: 'Lookup' };
      return h('div', { class: 'a2-evidence' }, h('div', { class: 'a2-src-head', text: 'Evidence' }),
        h('ul', { class: 'a2-ev-list' }, items.map(it => h('li', { 'data-id': String(it.id || '') },
          h('span', { class: 'a2-ev-kind', text: kind[it.kind] || 'Record' }),
          h('span', { class: 'a2-ev-main' }, h('span', { class: 'a2-ev-title', text: it.title || '' }),
            it.detail ? h('span', { class: 'a2-ev-detail', text: it.detail }) : null),
          it.time ? h('time', { class: 'a2-ev-time', datetime: it.time, text: new Date(it.time).toLocaleString() }) : null))));
    },
    NavigateButton: c => {
      const href = address(c.route, c.query);
      if (!href) return null;
      const path = Array.isArray(c.path) ? c.path.map(String) : [];
      return h('a', { class: 'a2-nav' + (c.primary ? ' primary' : ''), href, 'data-route': c.route },
        icon('chevron-right'),
        h('span', { class: 'a2-nav-main' }, h('span', { class: 'a2-nav-title', text: c.title || path[path.length - 1] || '' }),
          path.length ? h('span', { class: 'a2-nav-path', text: path.join(' › ') }) : null));
    },
  };

  function renderer() {
    const surfaces = new Map();
    function draw(s) {
      const seen = new Set();
      const one = id => {
        const c = s.components.get(id);
        if (!c || seen.has(id) || !components[c.component]) return null;
        seen.add(id);
        return components[c.component](c, one);
      };
      return one('root');
    }
    function redraw(s) {
      const node = draw(s) || h('div');
      if (s.node && s.node.parentNode) s.node.replaceWith(node);
      s.node = node;
      node.dataset.surface = s.id;
      return node;
    }
    return {
      apply(msg) {
        if (!msg || msg.version !== '1.0') return null;
        if (msg.createSurface) {
          const cs = msg.createSurface;
          const s = { id: cs.surfaceId, components: new Map(), data: cs.dataModel || {}, node: null };
          for (const c of cs.components || []) s.components.set(c.id, c);
          surfaces.set(s.id, s);
          return redraw(s);
        }
        if (msg.updateComponents) {
          const s = surfaces.get(msg.updateComponents.surfaceId);
          if (!s) return null;
          for (const c of msg.updateComponents.components || []) s.components.set(c.id, c);
          return redraw(s);
        }
        if (msg.deleteSurface) {
          const s = surfaces.get(msg.deleteSurface.surfaceId);
          if (s && s.node) s.node.remove();
          surfaces.delete(msg.deleteSurface.surfaceId);
        }
        return null;
      },
    };
  }

  window.A2UI = { renderer, markdown };
})();
