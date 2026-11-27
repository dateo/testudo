// ObjectPicker (docs/design/components/ObjectPicker): the one input for
// every field that refers to other things. A combobox over every source
// the field accepts, chips (ObjectPills) for what is chosen, typed
// addresses and ports as literal chips, and "Create …" for a new object.
//
//   const p = ObjectPicker({
//     label: 'Source', id: 'f-source',
//     sources: [{ kind: 'host', title: 'Hosts', icon: 'server', load: () => Promise<[obj]>, value: o => '10.0.0.1' }],
//     value: ['<uuid>', …], literals: ['10.20.0.0/24', …],
//     literal: 'address' | 'port' | null,     // what may be typed
//     multiple: true, readOnly: false, negatable: false,  // "not …" entries
//     onCreate: (kind, typed, add) => …,      // offers "Create …" when given
//     onChange: () => …,
//     remote: (q, kinds) => Promise<{ groups: [{ source, total, items }] }>,
//   });                                        // the server search (D5)
//   p.node; p.get() → { refs: [...], literals: [...] }
//
// Keyboard: ↑ ↓ move, Enter adds, Backspace removes the last chip, Esc
// closes. Screen readers get the combobox and listbox roles.
const SPRITE = '/static/vendor/lucide/sprite.svg#';
const MAX_PER_GROUP = 6;
let seq = 0;

function h(tag, attrs = {}, ...kids) {
  const n = document.createElement(tag);
  for (const [k, v] of Object.entries(attrs)) {
    if (v == null || v === false) continue;
    if (k === 'text') n.textContent = v;
    else if (k.startsWith('on')) n.addEventListener(k.slice(2), v);
    else n.setAttribute(k, v === true ? '' : v);
  }
  for (const k of kids.flat()) if (k != null) n.append(k);
  return n;
}
function icon(name) {
  const s = document.createElementNS('http://www.w3.org/2000/svg', 'svg');
  s.setAttribute('class', 'i');
  s.setAttribute('aria-hidden', 'true');
  const u = document.createElementNS('http://www.w3.org/2000/svg', 'use');
  u.setAttribute('href', SPRITE + name);
  s.append(u);
  return s;
}

// ---- literals (Postel: accept what admins type, store one form) ----

const v4 = s => /^(25[0-5]|2[0-4]\d|1?\d?\d)(\.(25[0-5]|2[0-4]\d|1?\d?\d)){3}$/.test(s);
const v6 = s => s.includes(':') && /^[0-9a-fA-F:.]+$/.test(s) && (s.match(/::/g) || []).length <= 1;
function maskBits(m) {
  if (!v4(m)) return -1;
  const n = m.split('.').reduce((a, o) => a * 256 + Number(o), 0);
  const bits = n.toString(2).padStart(32, '0');
  return /^1*0*$/.test(bits) ? bits.indexOf('0') === -1 ? 32 : bits.indexOf('0') : -1;
}
// parseAddress turns "10.20.0.0 255.255.0.0", "10.20.0.0/16", "10.20.0.5"
// or an IPv6 address into its canonical form, or null.
export function parseAddress(text) {
  const t = text.trim();
  const sp = t.split(/\s+/);
  if (sp.length === 2 && v4(sp[0])) {
    const b = maskBits(sp[1]);
    return b < 0 ? null : { canonical: `${sp[0]}/${b}`, what: 'network' };
  }
  const [a, len, ...rest] = t.split('/');
  if (rest.length) return null;
  if (len === undefined) return v4(a) || v6(a) ? { canonical: a.toLowerCase(), what: 'address' } : null;
  const n = Number(len);
  if (!/^\d+$/.test(len) || (v4(a) && n > 32) || (!v4(a) && !v6(a)) || n > 128) return null;
  return { canonical: `${a.toLowerCase()}/${n}`, what: 'network' };
}
// parsePort turns "443", "8000-8100" or "8000:8100" into "443" / "8000-8100".
export function parsePort(text) {
  const m = text.trim().match(/^(\d{1,5})(?:\s*[-:]\s*(\d{1,5}))?$/);
  if (!m) return null;
  const a = Number(m[1]), b = m[2] === undefined ? null : Number(m[2]);
  if (a < 1 || a > 65535 || (b !== null && (b < a || b > 65535))) return null;
  return { canonical: b === null ? String(a) : `${a}-${b}`, what: 'port' };
}

// ---- the component ----

export function ObjectPicker(o) {
  const id = o.id || `op-${++seq}`;
  const listId = id + '-list';
  // value and literals take IDs and strings, or { ref | literal, negate }.
  const entry = (k, v) => typeof v === 'object' && v ? { [k]: v[k], negate: !!v.negate } : { [k]: v };
  const chosen = [...(o.value || [])].map(v => entry('ref', v));
  for (const l of o.literals || []) chosen.push(entry('literal', l));
  const byId = new Map();         // id → { obj, source }
  let data = null;                // [{ source, items }]
  let tab = 'all', active = -1, options = [];
  let remoteRes = null, remoteTimer = 0;      // the server's answer for one query

  const chips = h('span', { class: 'picker-chips' });
  const input = h('input', { id, type: 'text', role: 'combobox', 'aria-expanded': 'false', 'aria-controls': listId,
    'aria-autocomplete': 'list', autocomplete: 'off', spellcheck: 'false', disabled: o.readOnly || null,
    placeholder: o.placeholder || (o.literal === 'port' ? 'Search services or type a port…' : o.literal ? 'Search objects or type an address…' : 'Search…') });
  const box = h('div', { class: 'picker', onclick: e => { if (e.target === box || e.target === chips) { input.focus(); if (pop.hidden) open(); } } }, chips, input);
  const tabs = h('div', { class: 'pop-tabs', role: 'tablist', 'aria-label': 'Sources' });
  const list = h('div', { id: listId, role: 'listbox', 'aria-label': o.label || 'Choices', class: 'picker-list' });
  const foot = h('div', { class: 'pop-foot' });
  const pop = h('div', { class: 'pop picker-pop', hidden: true }, tabs, list, foot);
  const live = h('span', { class: 'visually-hidden', role: 'status', 'aria-live': 'polite' });
  const node = h('div', { class: 'picker-wrap' }, box, pop, live);

  // A chip of a negatable field turns into "not …" and back when clicked.
  const negToggle = (i, chip, what) => {
    if (!o.negatable || o.readOnly) return chip;
    chip.classList.add('pill-toggle');
    chip.setAttribute('role', 'button');
    chip.setAttribute('tabindex', '0');
    chip.setAttribute('aria-pressed', String(!!chosen[i].negate));
    chip.title = `${chosen[i].negate ? 'not ' : ''}${what}: click to ${chosen[i].negate ? 'match it again' : 'exclude it (not …)'}`;
    const flip = e => { if (e.target.closest('.pill-x')) return; chosen[i].negate = !chosen[i].negate; paint(); changed(); live.textContent = chosen[i].negate ? `not ${what}` : what; };
    chip.addEventListener('click', flip);
    chip.addEventListener('keydown', e => { if (e.key === 'Enter' || e.key === ' ') { e.preventDefault(); flip(e); } });
    return chip;
  };
  function pillFor(c, i) {
    const neg = c.negate ? ' pill-neg' : '';
    if (c.literal !== undefined) {
      return negToggle(i, h('span', { class: 'pill' + neg, title: c.literal }, icon(o.literal === 'port' ? 'plug' : 'hash'),
        h('span', { class: 't mono', translate: 'no', text: o.literal === 'port' ? portLabel(c.literal) : c.literal }), removeBtn(i, c.literal)), c.literal);
    }
    const hit = byId.get(c.ref);
    const src = hit?.source;
    const name = hit?.obj?.name || c.ref.slice(0, 8);
    return negToggle(i, h('span', { class: 'pill' + neg, title: src ? `${src.title.replace(/s$/, '')} ${name}` : name },
      icon(src?.icon || 'hash'), h('span', { class: 't', text: name }), removeBtn(i, name)), name);
  }
  const portLabel = p => `${p}`;
  function removeBtn(i, what) {
    if (o.readOnly) return null;
    return h('button', { type: 'button', class: 'pill-x', 'aria-label': `Remove ${what}`, title: `Remove ${what}`,
      onclick: e => { e.stopPropagation(); chosen.splice(i, 1); paint(); changed(); input.focus(); } }, icon('x'));
  }
  function paint() {
    chips.replaceChildren(...chosen.map(pillFor));
  }
  const changed = () => o.onChange?.();
  const has = c => chosen.some(x => (c.ref && x.ref === c.ref) || (c.literal !== undefined && x.literal === c.literal));
  function add(c) {
    // A leading "!" typed into a negatable field adds the entry as "not …".
    if (o.negatable && input.value.trim().startsWith('!')) c = { ...c, negate: true };
    if (has(c)) return;
    if (!o.multiple) chosen.length = 0;
    chosen.push(c);
    paint();
    changed();
    input.value = '';
    live.textContent = 'Added';
    if (o.multiple) render(); else close();
  }

  async function ensure() {
    if (data) return;
    data = await Promise.all(o.sources.map(async s => ({ source: s, items: (await s.load()).filter(x => x.id !== o.self) })));
    for (const d of data) for (const obj of d.items) byId.set(obj.id, { obj, source: d.source });
    paint();
  }

  function matches(obj, src, q) {
    if (!q) return true;
    const hay = [obj.name, obj.description, src.value?.(obj)].filter(Boolean).join(' ').toLowerCase();
    return q.split(/\s+/).every(w => hay.includes(w));
  }

  function render() {
    const q = input.value.trim().replace(o.negatable ? /^!\s*/ : /^$/, '').toLowerCase();
    options = [];
    list.replaceChildren();
    // What was typed comes first: as a literal value (Enter takes it).
    const typed = o.negatable ? input.value.replace(/^\s*!\s*/, '') : input.value;
    const neg = typed !== input.value;
    const lit = o.literal === 'port' ? parsePort(typed) : o.literal ? parseAddress(typed) : null;
    if (lit && !has({ literal: lit.canonical })) {
      const opt = h('div', { class: 'opt create', role: 'option', id: `${id}-o${options.length}` }, icon(o.literal === 'port' ? 'plug' : 'hash'),
        h('span', { text: `${neg ? 'Exclude' : 'Use'} ${lit.canonical} as ${lit.what === 'port' ? 'a port' : lit.what === 'network' ? 'a network' : 'an address'}` }), h('span'));
      opt.addEventListener('mousedown', e => e.preventDefault());
      opt.addEventListener('click', () => add({ literal: lit.canonical }));
      options.push(opt);
      list.append(opt);
    }
    const fromServer = q && remoteRes && remoteRes.q === q;
    const groups = data.filter(d => tab === 'all' || d.source.kind === tab);
    let more = 0;
    for (const d of groups) {
      // The server ranks and counts what was typed; with nothing typed the
      // loaded objects show in name order.
      const remote = fromServer ? remoteRes.groups.find(g => g.source === d.source.kind) : null;
      const hits = remote ? remote.items.map(it => byId.get(it.id)?.obj || { id: it.id, name: it.name, _value: it.value })
        : d.items.filter(x => matches(x, d.source, q)).sort((a, b) => a.name.localeCompare(b.name));
      if (!hits.length) continue;
      const shown = tab === 'all' ? hits.slice(0, MAX_PER_GROUP) : hits;
      more += (remote ? remote.total : hits.length) - shown.length;
      list.append(h('div', { class: 'pop-group', role: 'presentation', text: d.source.title }));
      for (const obj of shown) {
        const sel = has({ ref: obj.id });
        const opt = h('div', { class: 'opt' + (sel ? ' chosen' : ''), role: 'option', id: `${id}-o${options.length}`, 'aria-selected': String(sel) },
          icon(d.source.icon), h('span', { class: 'opt-name', text: obj.name }),
          h('span', { class: 'd mono', translate: 'no', text: obj._value || d.source.value?.(obj) || '' }));
        // An external data object's option shows its PreviewCard beside the
        // list while highlighted (ADR 0032, E8).
        const ext = { geo_region: 'region', intel_source: 'source' }[d.source.kind] || (d.source.kind === 'alias' && obj.type === 'url_table' ? 'list' : '');
        if (ext) opt.dataset.extkey = ext + ':' + obj.id;
        opt.addEventListener('mousedown', e => e.preventDefault());
        opt.addEventListener('click', () => { if (!byId.has(obj.id)) byId.set(obj.id, { obj, source: d.source }); add({ ref: obj.id }); });
        options.push(opt);
        list.append(opt);
      }
    }
    if (o.onCreate && !o.readOnly) {
      // "Create host from 10.20.0.15": only kinds that are made from what
      // was typed (hosts from addresses, services from ports).
      for (const s of o.sources.filter(s => s.creatable && (o.literal === 'port' ? s.kind === 'service' : s.kind === 'host'))) {
        const typed = input.value.trim();
        const label = typed ? `Create ${s.noun} from ${typed}` : `Create ${s.noun}…`;
        const opt = h('div', { class: 'opt create', role: 'option', id: `${id}-o${options.length}` }, icon('plus'), h('span', { text: label }), h('span'));
        opt.addEventListener('mousedown', e => e.preventDefault());
        opt.addEventListener('click', () => { close(); o.onCreate(s.kind, typed, created => { byId.set(created.id, { obj: created, source: s }); data?.find(d => d.source === s)?.items.push(created); add({ ref: created.id }); }); });
        options.push(opt);
        list.append(opt);
      }
    }
    if (!options.length) list.append(h('div', { class: 'picker-none', text: q ? `Nothing matches “${input.value.trim()}”.` : 'Nothing to choose yet.' }));
    const total = data.reduce((n, d) => n + d.items.length, 0);
    foot.replaceChildren(h('span', { text: more ? `${more} more · refine the search` : `${total} ${total === 1 ? 'object' : 'objects'}` }),
      h('span', {}, h('kbd', { text: '↑↓' }), ' move · ', h('kbd', { text: 'Enter' }), ' add · ', h('kbd', { text: 'Esc' }), ' close'));
    active = options.length ? 0 : -1;
    mark();
  }
  function mark() {
    options.forEach((x, i) => x.classList.toggle('active', i === active));
    if (active >= 0) { input.setAttribute('aria-activedescendant', options[active].id); options[active].scrollIntoView({ block: 'nearest' }); }
    else input.removeAttribute('aria-activedescendant');
    const ext = active >= 0 && options[active].dataset.extkey;
    if (ext) window.PreviewCard?.follow(options[active]); else window.PreviewCard?.hide();
  }
  function paintTabs() {
    if (o.sources.length < 2) { tabs.hidden = true; return; }
    const b = (key, label) => h('button', { type: 'button', role: 'tab', 'aria-selected': String(tab === key),
      onmousedown: e => e.preventDefault(), onclick: () => { tab = key; paintTabs(); render(); } }, label);
    tabs.replaceChildren(b('all', 'All'), ...o.sources.map(s => b(s.kind, s.title)));
  }
  async function open() {
    if (o.readOnly) return;
    await ensure();
    pop.hidden = false;
    box.classList.add('open');
    input.setAttribute('aria-expanded', 'true');
    paintTabs();
    render();
  }
  function close() {
    window.PreviewCard?.hide();
    pop.hidden = true;
    box.classList.remove('open');
    input.setAttribute('aria-expanded', 'false');
    input.removeAttribute('aria-activedescendant');
  }
  // The list opens on a click, on typing or on ↓, never on focus alone (a
  // form or wizard that focuses its first field must not cover itself).
  input.addEventListener('click', () => { if (pop.hidden) open(); });
  input.addEventListener('input', () => {
    if (pop.hidden) open(); else render();
    if (!o.remote) return;
    clearTimeout(remoteTimer);
    const strip = v => (o.negatable ? v.replace(/^\s*!\s*/, '') : v).trim();
    const q = strip(input.value).toLowerCase();
    if (!q) return;
    remoteTimer = setTimeout(async () => {
      const res = await o.remote(strip(input.value), o.sources.map(x => x.kind)).catch(() => null);
      if (!res || strip(input.value).toLowerCase() !== q) return;
      remoteRes = { q, groups: res.groups || [] };
      if (!pop.hidden) render();
    }, 120);
  });
  input.addEventListener('blur', () => setTimeout(() => { if (!node.contains(document.activeElement)) close(); }, 0));
  input.addEventListener('keydown', e => {
    if (e.key === 'ArrowDown' || e.key === 'ArrowUp') {
      e.preventDefault();
      if (pop.hidden) return open();
      if (!options.length) return;
      active = (active + (e.key === 'ArrowDown' ? 1 : -1) + options.length) % options.length;
      mark();
    } else if (e.key === 'Enter') {
      if (pop.hidden) return;
      e.preventDefault();
      options[active]?.click();
    } else if (e.key === 'Escape') {
      if (!pop.hidden) { e.preventDefault(); e.stopPropagation(); close(); }
    } else if (e.key === 'Backspace' && !input.value && chosen.length) {
      chosen.pop();
      paint();
      changed();
      live.textContent = 'Removed';
    }
  });
  // Names for the chips before the list is opened.
  ensure();
  paint();

  return {
    node,
    input,
    get: () => ({ refs: chosen.filter(c => c.ref).map(c => c.ref), literals: chosen.filter(c => c.literal !== undefined).map(c => c.literal),
      entries: chosen.map(c => ({ ...(c.ref ? { ref: c.ref } : { literal: c.literal }), ...(c.negate ? { negate: true } : {}) })) }),
    focus: () => input.focus(),
  };
}

window.Testudo = window.Testudo || {};
window.Testudo.ui = Object.assign(window.Testudo.ui || {}, { ObjectPicker, parseAddress, parsePort });
