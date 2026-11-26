// The console's one table (ADR 0006). Every list uses it: object lists,
// live views, history, audit, leases, peers.
//
// TQ is the part without a DOM (filter tokens, matching, URL state,
// formatting); Node's test runner loads it on its own. dataTable() builds
// the table: the toolbar, keyed rows that are updated in place, windowing
// for long lists, the freeze of live tables while the operator works in
// them, and rows that are links.
'use strict';

const TQ = (() => {
  // ---- filter tokens -----------------------------------------------------
  // "web zone:dmz -state:down port:443,8443 hits:>1000 name:\"two words\""
  // parse returns one token per term: { field, neg, values, raw }; a term
  // without a field is free text (field null).
  function parse(q) {
    const out = [];
    const re = /(-?)(?:([A-Za-z_][\w.-]*):)?("(?:[^"\\]|\\.)*"|[^\s"]+)?/y;
    let i = 0;
    const s = String(q || '');
    while (i < s.length) {
      if (/\s/.test(s[i])) { i++; continue; }
      re.lastIndex = i;
      const m = re.exec(s);
      if (!m || m[0] === '' || m.index !== i) { i++; continue; }
      i = re.lastIndex;
      const [raw, minus, field, body = ''] = m;
      const values = splitValues(body);
      if (!field && !values.length) continue;
      if (field && !values.length) { out.push({ field: field.toLowerCase(), neg: !!minus, values: [''], raw }); continue; }
      out.push({ field: field ? field.toLowerCase() : null, neg: !!minus, values, raw });
    }
    return out;
  }
  function splitValues(body) {
    if (body.startsWith('"')) return [body.slice(1, -1).replace(/\\(.)/g, '$1')];
    return body.split(',').filter(v => v !== '');
  }
  const quote = v => /[\s,"]/.test(v) ? '"' + v.replace(/(["\\])/g, '\\$1') + '"' : v;
  function format(tokens) {
    return tokens.map(t => (t.neg ? '-' : '') + (t.field ? t.field + ':' : '') +
      (t.values.length === 1 ? quote(t.values[0]) : t.values.map(quote).join(','))).join(' ');
  }
  // token makes the term for "filter to this value" (or exclude it).
  const token = (field, value, neg = false) => ({ field, neg, values: [String(value)], raw: '' });

  // ---- addresses ---------------------------------------------------------
  // ip parses an IPv4 or IPv6 address (no prefix) into { v: BigInt, bits }.
  function ip(s) {
    s = String(s).trim();
    if (/^\d{1,3}(\.\d{1,3}){3}$/.test(s)) {
      const p = s.split('.').map(Number);
      if (p.some(x => x > 255)) return null;
      return { v: p.reduce((a, x) => (a << 8n) | BigInt(x), 0n), bits: 32 };
    }
    if (!s.includes(':')) return null;
    s = s.replace(/%.*$/, '');
    let tail = [];
    const v4 = s.match(/^(.*:)(\d{1,3}(?:\.\d{1,3}){3})$/);
    if (v4) {
      const x = ip(v4[2]);
      if (!x) return null;
      tail = [Number(x.v >> 16n), Number(x.v & 0xffffn)];
      s = v4[1].endsWith('::') ? v4[1] : v4[1].slice(0, -1);
    }
    const halves = s.split('::');
    if (halves.length > 2) return null;
    const part = h => h === '' ? [] : h.split(':');
    const head = part(halves[0]), rest = halves.length === 2 ? part(halves[1]) : [];
    const words = [...head, ...rest].map(w => /^[0-9a-f]{1,4}$/i.test(w) ? parseInt(w, 16) : NaN);
    if (words.some(Number.isNaN)) return null;
    const fill = 8 - words.length - tail.length;
    if (halves.length === 1 ? fill !== 0 : fill < 1) return null;
    const all = [...words.slice(0, head.length), ...Array(halves.length === 2 ? fill : 0).fill(0), ...words.slice(head.length), ...tail];
    if (all.length !== 8) return null;
    return { v: all.reduce((a, x) => (a << 16n) | BigInt(x), 0n), bits: 128 };
  }
  // net parses an address or a network ("10.0.0.0/8", "2001:db8::/32"),
  // also the "addr:port" and "[v6]:port" of flow ends.
  function net(s) {
    s = String(s).trim();
    let m = s.match(/^\[([^\]]+)\](?::\d+)?$/);
    if (m) s = m[1];
    else if ((m = s.match(/^(\d{1,3}(?:\.\d{1,3}){3}):\d+$/))) s = m[1];
    const [a, l] = s.split('/');
    const x = ip(a);
    if (!x) return null;
    const len = l === undefined ? x.bits : Number(l);
    if (!Number.isInteger(len) || len < 0 || len > x.bits) return null;
    return { ...x, len };
  }
  // within reports whether address or network a lies inside network n.
  function within(a, n) {
    if (!a || !n || a.bits !== n.bits || a.len < n.len) return false;
    const shift = BigInt(n.bits - n.len);
    return (a.v >> shift) === (n.v >> shift);
  }

  // ---- numbers, durations, ports ----------------------------------------
  const UNIT = { k: 1e3, m: 1e6, g: 1e9, t: 1e12, kib: 1024, mib: 1024 ** 2, gib: 1024 ** 3, tib: 1024 ** 4 };
  const DUR = { ms: 1e-3, s: 1, m: 60, min: 60, h: 3600, d: 86400, w: 604800 };
  // number parses "1500", "1.2k", "5m" (minutes, in a duration column), "2h".
  function number(s, kind) {
    const m = String(s).trim().toLowerCase().match(/^(-?\d+(?:\.\d+)?)\s*([a-z]*)$/);
    if (!m) return NaN;
    const n = parseFloat(m[1]), u = m[2];
    if (!u) return n;
    if (kind === 'duration') return DUR[u] ? n * DUR[u] : NaN;
    return UNIT[u] ? n * UNIT[u] : NaN;
  }
  // compare matches "<5m", ">=10", "=3", "100-200" or a bare number.
  function compare(value, expr, kind) {
    const v = Number(value);
    if (!Number.isFinite(v)) return false;
    const m = String(expr).match(/^(<=|>=|<|>|=)?(.+)$/);
    const range = !m[1] && m[2].match(/^(\d[^-]*)-(\d.*)$/);
    if (range) return v >= number(range[1], kind) && v <= number(range[2], kind);
    const n = number(m[2], kind);
    if (Number.isNaN(n)) return false;
    switch (m[1]) {
      case '<': return v < n;
      case '<=': return v <= n;
      case '>': return v > n;
      case '>=': return v >= n;
      default: return v === n;
    }
  }
  const portRange = s => {
    const m = String(s).trim().match(/^(\d+)(?:[-:](\d+))?$/);
    return m ? [Number(m[1]), Number(m[2] ?? m[1])] : null;
  };
  const portMatch = (value, expr) => {
    const a = portRange(value), b = portRange(expr);
    return !!a && !!b && a[0] <= b[1] && b[0] <= a[1];
  };

  // ---- matching ----------------------------------------------------------
  const lower = v => String(v ?? '').toLowerCase();
  // matchValue tests one value of a column against one term value, by the
  // column's type. Arrays match when any element does.
  function matchValue(value, want, type) {
    if (Array.isArray(value)) return value.some(v => matchValue(v, want, type));
    switch (type) {
      case 'address': {
        const n = net(want), a = net(value);
        if (n && a) return within(a, n);
        return lower(value).includes(lower(want));
      }
      case 'port': return portMatch(value, want);
      case 'number': case 'bytes': case 'rate': case 'duration':
        return compare(value, want, type === 'duration' ? 'duration' : 'number');
      case 'exact': return lower(value) === lower(want);
      default: return lower(value).includes(lower(want));
    }
  }
  // filter keeps the rows every term matches. A term's field names a column
  // by key or by one of its aliases; several columns may share an alias
  // ("zone" for source and destination zone) and then any of them may
  // match. Free text matches any column's text. Unknown fields are
  // reported, and match nothing, so a typo shows instead of hiding.
  function filter(rows, tokens, columns) {
    const byField = new Map();
    for (const c of columns) for (const k of [c.key, ...(c.aliases || [])]) {
      const f = String(k).toLowerCase();
      if (!byField.has(f)) byField.set(f, []);
      byField.get(f).push(c);
    }
    const unknown = tokens.filter(t => t.field && !byField.has(t.field)).map(t => t.field);
    if (unknown.length) return { rows: [], unknown };
    const valueOf = (c, r) => c.value ? c.value(r) : r[c.key];
    const textOf = (c, r) => c.text ? c.text(r) : valueOf(c, r);
    const hit = (r, t) => {
      if (!t.field) return t.values.some(w => columns.some(c => matchValue(textOf(c, r), w, 'text')));
      // A reference matches by id or by the name it shows.
      return byField.get(t.field).some(c => t.values.some(w => matchValue(valueOf(c, r), w, c.type)
        || (c.text && matchValue(c.text(r), w, c.type === 'number' ? 'text' : c.type))));
    };
    return { rows: rows.filter(r => tokens.every(t => hit(r, t) !== t.neg)), unknown: [] };
  }
  // facets counts the values of a column in rows, most frequent first.
  function facets(rows, column) {
    const n = new Map();
    for (const r of rows) {
      const v = column.value ? column.value(r) : r[column.key];
      for (const x of Array.isArray(v) ? v : [v]) {
        if (x === undefined || x === null || x === '') continue;
        const k = column.text && !Array.isArray(v) ? String(column.text(r)) : String(x);
        n.set(k, (n.get(k) || 0) + 1);
      }
    }
    return [...n].sort((a, b) => b[1] - a[1] || a[0].localeCompare(b[0]));
  }

  // ---- URL state ---------------------------------------------------------
  // The table's view lives in the hash's query: q (the terms), sort
  // ("-hits,name": descending hits, then name) and open (the row shown
  // beside the list).
  // prefix keeps the state of several tables of one page apart in its
  // address ("procs.q=…"); the page's first table has none.
  function readState(search, prefix = '') {
    const p = new URLSearchParams(search);
    const sort = (p.get(prefix + 'sort') || '').split(',').filter(Boolean).map(s => ({ id: s.replace(/^-/, ''), desc: s.startsWith('-') }));
    return { q: p.get(prefix + 'q') || '', sort, open: p.get(prefix + 'open') || '' };
  }
  function writeState(search, st, prefix = '') {
    const p = new URLSearchParams(search);
    const set = (k, v) => { if (v) p.set(prefix + k, v); else p.delete(prefix + k); };
    set('q', st.q);
    set('sort', (st.sort || []).map(s => (s.desc ? '-' : '') + s.id).join(','));
    set('open', st.open);
    return p.toString().replace(/\+/g, '%20');
  }

  // ---- formatting --------------------------------------------------------
  function scaled(n, step, units, digits = 1) {
    let i = 0;
    n = Number(n) || 0;
    while (Math.abs(n) >= step && i < units.length - 1) { n /= step; i++; }
    return (i === 0 ? String(Math.round(n)) : n.toFixed(n >= 100 ? 0 : digits)) + ' ' + units[i];
  }
  // Decimal prefixes, as internal/units (ADR flow counters C6, QC1).
  const bytes = n => scaled(n, 1000, ['B', 'kB', 'MB', 'GB', 'TB']);
  const bits = n => scaled(n, 1000, ['bit/s', 'kbit/s', 'Mbit/s', 'Gbit/s', 'Tbit/s']);
  const count = n => scaled(n, 1000, ['', 'k', 'M', 'G']).replace(/ $/, '');
  // middle shortens long values in the middle, where addresses and keys
  // differ least: "2a04:4540:7002:…:ebdc:11c6".
  function middle(s, max = 32) {
    s = String(s ?? '');
    if (s.length <= max) return s;
    const keep = max - 1, head = Math.ceil(keep / 2);
    return s.slice(0, head) + '…' + s.slice(s.length - (keep - head));
  }
  // ago says how long ago a time was, in the largest whole unit.
  function ago(t, now = Date.now()) {
    const s = Math.round((now - new Date(t).getTime()) / 1000);
    if (!Number.isFinite(s)) return '';
    const a = Math.abs(s), fut = s < 0;
    const v = a < 45 ? [a, 's'] : a < 2700 ? [Math.round(a / 60), 'min'] : a < 129600 ? [Math.round(a / 3600), 'h'] : [Math.round(a / 86400), 'd'];
    return fut ? `in ${v[0]} ${v[1]}` : `${v[0]} ${v[1]} ago`;
  }
  // absolute is the one format for a point in time: 2026-11-22 11:33:26 CET.
  function absolute(t, zone) {
    const d = new Date(t);
    if (Number.isNaN(d.getTime())) return '';
    const parts = Object.fromEntries(new Intl.DateTimeFormat('en-GB', {
      timeZone: zone || undefined, year: 'numeric', month: '2-digit', day: '2-digit',
      hour: '2-digit', minute: '2-digit', second: '2-digit', hourCycle: 'h23', timeZoneName: 'short',
    }).formatToParts(d).map(p => [p.type, p.value]));
    return `${parts.year}-${parts.month}-${parts.day} ${parts.hour}:${parts.minute}:${parts.second} ${parts.timeZoneName}`;
  }

  return { parse, format, token, ip, net, within, number, compare, portMatch, matchValue, filter, facets,
    readState, writeState, bytes, bits, count, middle, ago, absolute };
})();

// ---- the user's preferences ----------------------------------------------
// Columns, sort and filters per table, kept for the user on the server
// (/api/v1/preferences): they follow the user to any browser.
const Prefs = (() => {
  let all = null, loading = null;
  const timers = {};
  const load = () => loading ||= fetch('/api/v1/preferences', { credentials: 'same-origin' })
    .then(r => r.ok ? r.json() : {}).catch(() => ({})).then(x => (all = x || {}));
  return {
    load,
    get: k => all?.[k],
    // set saves after a short pause, so a burst of changes is one write.
    set(k, v) {
      (all ||= {})[k] = v;
      clearTimeout(timers[k]);
      timers[k] = setTimeout(() => fetch('/api/v1/preferences/' + k, {
        method: v === undefined ? 'DELETE' : 'PUT', credentials: 'same-origin',
        headers: { 'Content-Type': 'application/json' }, body: v === undefined ? undefined : JSON.stringify(v),
      }).catch(() => { /* kept for this page; saved with the next change */ }), 400);
    },
  };
})();

// ---- small DOM helpers ----------------------------------------------------
function mk(tag, attrs = {}, ...kids) {
  const n = document.createElement(tag);
  for (const [k, v] of Object.entries(attrs)) {
    if (v === false || v == null) continue;
    if (k === 'class') n.className = v;
    else if (k === 'text') n.textContent = v;
    else if (k.startsWith('on')) n.addEventListener(k.slice(2), v);
    else n.setAttribute(k, v === true ? '' : v);
  }
  for (const c of kids.flat()) if (c != null && c !== false) n.append(c);
  return n;
}

// kebabIcon is the row menu's Lucide icon.
function kebabIcon() {
  const ns = 'http://www.w3.org/2000/svg';
  const svg = document.createElementNS(ns, 'svg');
  svg.setAttribute('class', 'i');
  svg.setAttribute('aria-hidden', 'true');
  const use = document.createElementNS(ns, 'use');
  use.setAttribute('href', '/static/vendor/lucide/sprite.svg#ellipsis');
  svg.append(use);
  return svg;
}

// copyText puts text on the clipboard; plain HTTP has no clipboard API, so
// it falls back to a selected text area.
async function copyText(text) {
  try { await navigator.clipboard.writeText(text); return true; } catch { /* not a secure context */ }
  const ta = mk('textarea', { class: 'dt-offscreen', 'aria-hidden': 'true' });
  ta.value = text;
  document.body.append(ta);
  ta.select();
  let ok = false;
  try { ok = document.execCommand('copy'); } catch { ok = false; }
  ta.remove();
  return ok;
}

// popup opens a small menu of actions next to an anchor. It closes on a
// choice, Escape, or a click elsewhere, and gives the focus back.
function popup(anchor, items, { label = 'Menu' } = {}) {
  document.querySelector('.dt-menu')?.remove();
  const back = document.activeElement;
  const menu = mk('div', { class: 'dt-menu', role: 'menu', 'aria-label': label });
  const close = () => { menu.remove(); document.removeEventListener('mousedown', outside, true); back?.focus?.(); };
  const outside = e => { if (!menu.contains(e.target)) close(); };
  for (const it of items.filter(Boolean)) {
    if (it.node) { menu.append(it.node); continue; }
    menu.append(mk('button', { type: 'button', role: 'menuitem', class: it.danger ? 'danger' : '', disabled: it.disabled, title: it.title || null,
      onclick: () => { close(); it.run(); } }, it.label, it.hint || it.title ? mk('span', { class: 'dt-hint', text: it.hint || it.title }) : null));
  }
  menu.addEventListener('keydown', e => {
    const b = [...menu.querySelectorAll('button:not([disabled]), input')];
    const i = b.indexOf(document.activeElement);
    if (e.key === 'Escape') { e.preventDefault(); close(); }
    else if (e.key === 'ArrowDown') { e.preventDefault(); b[(i + 1) % b.length]?.focus(); }
    else if (e.key === 'ArrowUp') { e.preventDefault(); b[(i - 1 + b.length) % b.length]?.focus(); }
  });
  document.body.append(menu);
  const r = anchor.getBoundingClientRect();
  const w = menu.offsetWidth, h = menu.offsetHeight;
  menu.style.left = Math.max(8, Math.min(r.left, innerWidth - w - 8)) + 'px';
  menu.style.top = (r.bottom + h + 8 > innerHeight ? Math.max(8, r.top - h - 4) : r.bottom + 4) + 'px';
  setTimeout(() => document.addEventListener('mousedown', outside, true), 0);
  menu.querySelector('button:not([disabled]), input')?.focus();
  return { close };
}

// download offers text as a file.
function download(name, type, text) {
  const a = mk('a', { href: URL.createObjectURL(new Blob([text], { type })), download: name });
  document.body.append(a);
  a.click();
  setTimeout(() => { URL.revokeObjectURL(a.href); a.remove(); }, 0);
}

// ---- the table -------------------------------------------------------------
// dataTable(o) builds a table and returns { el, set(rows), loading(),
// error(message, retry, status), refresh() }.
//
//   o.id         the table's name for the user's preferences
//   o.columns    [{ key, label, value(r), text(r), cell(r) -> Node, type
//                  ('text' | 'exact' | 'address' | 'port' | 'number' |
//                  'bytes' | 'rate' | 'duration' | 'time'), aliases,
//                  align, width, hidden, mono, copy, truncate, facet,
//                  filter (false: no "filter to this") }]
//   o.rowKey     row -> stable key (default r.id)
//   o.href       row -> address of its detail; the first column links there
//   o.sort       default sort, [{ id, desc }]
//   o.facets     column keys offered as quick filters
//   o.create     { label, run } the primary action, at the toolbar's end
//   o.actions    row -> [{ label, run, danger }] for the row's ⋮ menu
//   o.bulk       [{ label, run(rows), danger }]; rows become selectable
//   o.empty      { key, vars, run }: the empty.js entry when there are no rows
//   o.live       rows come and go: freeze while the operator works, pause
//   o.url        keep filters, sort and the open row in the address
//   o.urlKey     the keys' prefix when a page has several tables ("procs")
//   o.selected   key of the row shown as open
//   o.remote     (q, sort) -> { rows, total }: a list too large for the
//                browser; the server filters and sorts, the table shows
//                what came back and how many matched
function dataTable(o) {
  const TC = globalThis.TableCore;
  const key = o.rowKey || (r => r.id);
  const prefKey = 'table:' + o.id;
  const cols = o.columns.map(c => ({ ...c, label: c.label ?? c.key }));
  const colByKey = Object.fromEntries(cols.map(c => [c.key, c]));
  const valueOf = (c, r) => c.value ? c.value(r) : r[c.key];
  const textOf = (c, r) => {
    if (c.text) return String(c.text(r) ?? '');
    const v = valueOf(c, r);
    if (v == null) return '';
    switch (c.type) {
      case 'bytes': return TQ.bytes(v);
      case 'rate': return TQ.bits(v);
      case 'time': return v ? TQ.ago(v) : '';
      default: return Array.isArray(v) ? v.join(', ') : String(v);
    }
  };
  // o.url is the path of the view the table belongs to (#/aliases,
  // #/live/flows): it reads and writes the address only while that view
  // is shown, so two tables of one page never write over each other.
  const urlPath = typeof o.url === 'string' ? o.url : o.url ? location.hash.split('?')[0] : '';
  const mine = () => !!urlPath && location.hash.split('?')[0] === urlPath;
  // o.urlKey names this table's keys when its page holds several tables.
  const urlPrefix = o.urlKey ? o.urlKey + '.' : '';
  const fromURL = () => mine() ? TQ.readState(location.hash.split('?')[1] || '', urlPrefix) : { q: '', sort: [], open: '' };

  // What the user sees: terms, sort, columns, selection, and for live
  // tables the order of rows on screen.
  const init = fromURL();
  const st = {
    data: [], filtered: [], order: [], byKey: new Map(),
    tokens: TQ.parse(init.q), text: '',
    sorting: init.sort.length ? init.sort : (o.sort || []),
    hidden: new Set(cols.filter(c => c.hidden).map(c => c.key)),
    colOrder: cols.map(c => c.key),
    selected: new Set(), open: o.selected || init.open,
    loaded: false, err: null, paused: false, pausedAt: 0, updatedAt: 0, sortedAt: 0,
    hover: false, waiting: 0, focus: -1, unknown: [],
  };

  // table-core sorts (several keys, shift-click for the next) and keeps
  // the column state; the rows it sorts are already filtered.
  const sortFn = c => ['number', 'bytes', 'rate', 'duration'].includes(c.type) ? 'basic' : c.type === 'time' ? 'datetime' : 'alphanumeric';
  let tstate;
  const table = TC.createTable({
    data: [], state: {}, onStateChange: () => {}, renderFallbackValue: null,
    columns: cols.map(c => ({ id: c.key, accessorFn: r => {
      const v = c.sortValue ? c.sortValue(r) : valueOf(c, r);
      if (c.type === 'time') return v ? new Date(v) : undefined;
      return Array.isArray(v) ? v.join(', ') : (v ?? undefined);
    }, sortingFn: sortFn(c), sortUndefined: 'last' })),
    getRowId: r => String(key(r)),
    getCoreRowModel: TC.getCoreRowModel(), getSortedRowModel: TC.getSortedRowModel(),
    enableMultiSort: true, isMultiSortEvent: e => !!e?.shiftKey, enableSortingRemoval: false,
    // The table has no pages and no expanded rows: new data must not reset
    // them, since a reset is a state change and would ask again.
    autoResetAll: false, autoResetPageIndex: false, autoResetExpanded: false,
  });
  tstate = { ...table.initialState, sorting: st.sorting };
  table.setOptions(p => ({ ...p, state: tstate, onStateChange: up => {
    const was = tstate.sorting;
    tstate = typeof up === 'function' ? up(tstate) : up;
    table.setOptions(q => ({ ...q, state: tstate }));
    // Only a new sort changes what is shown.
    if (JSON.stringify(was) === JSON.stringify(tstate.sorting)) return;
    st.sorting = tstate.sorting;
    st.sortedAt = 0;
    savePrefs();
    saveURL();
    if (o.remote) fetchRemote(); else recompute(true);
  } }));

  // ---- the frame ----
  const input = mk('input', { type: 'search', class: 'dt-input', placeholder: 'Filter: text or field:value', 'aria-label': 'Filter rows',
    autocomplete: 'off', spellcheck: 'false' });
  const chips = mk('span', { class: 'dt-chips' });
  const filterBox = mk('div', { class: 'dt-filter', onclick: e => { if (e.target === filterBox || e.target === chips) input.focus(); } }, chips, input);
  const facetBtns = (o.facets || []).filter(k => colByKey[k]).map(k => mk('button', { type: 'button', class: 'dt-tool', 'aria-haspopup': 'menu',
    onclick: e => facetMenu(e.currentTarget, colByKey[k]) }, colByKey[k].label, ' ▾'));
  const count = mk('span', { class: 'dt-count', 'aria-live': 'polite' });
  const liveState = mk('span', { class: 'dt-live' });
  const newRows = mk('button', { type: 'button', class: 'dt-new', hidden: true, onclick: () => { st.hover = false; recompute(true); } });
  const pause = o.live ? mk('button', { type: 'button', class: 'dt-tool', 'aria-pressed': 'false', onclick: () => setPaused(!st.paused) }, 'Pause') : null;
  const colBtn = mk('button', { type: 'button', class: 'dt-tool', 'aria-haspopup': 'menu', title: 'Columns', onclick: e => columnMenu(e.currentTarget) }, 'Columns');
  const expBtn = mk('button', { type: 'button', class: 'dt-tool', 'aria-haspopup': 'menu', onclick: e => exportMenu(e.currentTarget) }, 'Export');
  // A create the user may not use stays visible, disabled, naming the
  // missing permission (ADR Z4).
  const createBtn = !o.create ? null : o.create.disabled
    ? mk('button', { type: 'button', class: 'dt-primary', 'aria-disabled': 'true', title: o.create.disabled }, o.create.label)
    : mk('button', { type: 'button', class: 'dt-primary', onclick: () => o.create.run() }, o.create.label);
  // The toolbar in the guide's order (DataTable): the filter, the quick
  // filters, then Columns, Export and the primary "New …" at its end; the
  // count, the last update and Pause sit in the footer.
  const tools = mk('div', { class: 'dt-tools' }, filterBox, facetBtns, newRows, mk('span', { class: 'dt-spacer' }), colBtn, expBtn, createBtn);
  const foot = mk('div', { class: 'dt-foot tbl-foot' }, count, liveState, mk('span', { class: 'dt-spacer' }), pause);
  const bulkBar = mk('div', { class: 'dt-bulk', hidden: true });
  const thead = mk('thead');
  const tbody = mk('tbody');
  const tbl = mk('table', { class: 'dt-table' }, thead, tbody);
  const scroll = mk('div', { class: 'dt-scroll' }, tbl);
  const root = mk('div', { class: 'dt' + (o.live ? ' dt-livetable' : '') }, tools, bulkBar, scroll, foot);

  // ---- terms ----
  function paintChips() {
    chips.replaceChildren(...st.tokens.map((t, i) => {
      const bad = t.field && st.unknown.includes(t.field);
      return mk('span', { class: 'dt-chip' + (t.neg ? ' neg' : '') + (bad ? ' bad' : ''), title: bad ? `No column is called ${t.field}` : null },
        TQ.format([t]),
        mk('button', { type: 'button', 'aria-label': `Remove ${TQ.format([t])}`, onclick: e => { e.stopPropagation(); st.tokens.splice(i, 1); termsChanged(); } }, '×'));
    }));
  }
  function addTerm(t) {
    const same = !t.neg && t.field && st.tokens.find(x => x.field === t.field && !x.neg);
    if (same) { for (const v of t.values) if (!same.values.includes(v)) same.values.push(v); }
    else st.tokens.push(t);
    termsChanged();
  }
  function termsChanged() {
    paintChips();
    saveURL();
    savePrefs();
    if (o.remote) fetchRemote(); else recompute(true);
    o.onTerms?.(TQ.format(allTerms()));
  }
  // fetchRemote asks the server for what the terms and the sort select;
  // a field named by a column's alias is sent by the column's key.
  let asked = 0;
  async function fetchRemote() {
    const mine = ++asked;
    const terms = allTerms().map(t => {
      if (!t.field) return t;
      const c = cols.find(c => c.key === t.field || (c.aliases || []).includes(t.field));
      return c ? { ...t, field: c.key } : t;
    });
    const res = await o.remote(TQ.format(terms), st.sorting);
    if (mine !== asked || !res) return;
    st.data = res.rows;
    st.total = res.total;
    st.loaded = true;
    recompute(true);
  }
  // Typing filters at once; a complete field:value term becomes a chip
  // with Enter or a space; Backspace in the empty field takes the last one.
  let typing = null;
  input.addEventListener('input', () => {
    const v = input.value;
    if (/\s$/.test(v)) {
      const t = TQ.parse(v);
      if (t.length && t.every(x => x.field)) { input.value = ''; st.text = ''; for (const x of t) addTerm(x); return; }
    }
    clearTimeout(typing);
    typing = setTimeout(() => { st.text = input.value; saveURL(); if (o.remote) fetchRemote(); else recompute(true); o.onTerms?.(TQ.format(allTerms())); }, o.remote ? 300 : 120);
  });
  input.addEventListener('keydown', e => {
    if (e.key === 'Enter') {
      e.preventDefault();
      const t = TQ.parse(input.value);
      if (t.length) { input.value = ''; st.text = ''; for (const x of t) addTerm(x); }
    } else if (e.key === 'Backspace' && !input.value && st.tokens.length) {
      st.tokens.pop();
      termsChanged();
    } else if (e.key === 'Escape' && input.value) {
      input.value = ''; st.text = ''; recompute(true);
    } else if (e.key === 'ArrowDown') {
      e.preventDefault();
      moveFocus(0);
    }
  });
  const allTerms = () => [...st.tokens, ...TQ.parse(st.text)];

  // ---- menus ----
  function facetMenu(btn, c) {
    const others = TQ.filter(st.data, allTerms().filter(t => !(t.field === c.key && !t.neg)), cols).rows;
    const vals = TQ.facets(others, c).slice(0, 30);
    popup(btn, vals.length ? vals.map(([v, n]) => ({ label: v, hint: n.toLocaleString(), run: () => addTerm(TQ.token(c.key, v)) }))
      : [{ label: 'No values', disabled: true, run() {} }], { label: c.label });
  }
  function columnMenu(btn) {
    const list = mk('div', { class: 'dt-cols' });
    const paint = () => list.replaceChildren(...st.colOrder.map((k, i) => {
      const c = colByKey[k];
      const box = mk('input', { type: 'checkbox', id: `dt-col-${o.id}-${k}`, checked: !st.hidden.has(k) ? true : null,
        disabled: i === 0 ? true : null, onchange: () => { if (box.checked) st.hidden.delete(k); else st.hidden.add(k); colsChanged(); } });
      const move = d => () => { const j = i + d; if (j < 1 || j >= st.colOrder.length || i === 0) return;
        [st.colOrder[i], st.colOrder[j]] = [st.colOrder[j], st.colOrder[i]]; colsChanged(); paint(); };
      return mk('div', { class: 'dt-colrow' }, box, mk('label', { for: box.id, text: c.label }),
        mk('button', { type: 'button', 'aria-label': `Move ${c.label} up`, disabled: i < 2 ? true : null, onclick: move(-1) }, '↑'),
        mk('button', { type: 'button', 'aria-label': `Move ${c.label} down`, disabled: i === 0 || i === st.colOrder.length - 1 ? true : null, onclick: move(1) }, '↓'));
    }));
    paint();
    popup(btn, [{ node: list }, { label: 'Reset columns', run: () => {
      st.hidden = new Set(cols.filter(c => c.hidden).map(c => c.key));
      st.colOrder = cols.map(c => c.key);
      colsChanged();
    } }], { label: 'Columns' });
  }
  function exportMenu(btn) {
    const shown = visibleCols();
    const rows = () => st.order.map(k => st.byKey.get(k)).filter(Boolean);
    const csvCell = s => /[",\n]/.test(s) ? '"' + s.replace(/"/g, '""') + '"' : s;
    popup(btn, [
      { label: 'CSV of these rows', run: () => download(`${o.id}.csv`, 'text/csv',
        [shown.map(c => csvCell(c.label)).join(','), ...rows().map(r => shown.map(c => csvCell(textOf(c, r))).join(','))].join('\n') + '\n') },
      { label: 'JSON of these rows', run: () => download(`${o.id}.json`, 'application/json', JSON.stringify(rows(), null, 2)) },
    ], { label: 'Export' });
  }
  function colsChanged() { savePrefs(); paintHead(); repaintRows(); }
  const visibleCols = () => st.colOrder.map(k => colByKey[k]).filter(c => c && !st.hidden.has(c.key));

  // ---- preferences and address ----
  let prefsApplied = false;
  function savePrefs() {
    if (!prefsApplied) return;
    Prefs.set(prefKey, { hidden: [...st.hidden], order: st.colOrder, sort: st.sorting });
  }
  Prefs.load().then(() => {
    const p = Prefs.get(prefKey);
    if (p) {
      if (Array.isArray(p.hidden)) st.hidden = new Set(p.hidden.filter(k => colByKey[k]));
      if (Array.isArray(p.order)) {
        const known = p.order.filter(k => colByKey[k]);
        st.colOrder = [...known, ...cols.map(c => c.key).filter(k => !known.includes(k))];
      }
      if (!init.sort.length && Array.isArray(p.sort) && p.sort.length) table.setSorting(p.sort.filter(s => colByKey[s.id]));
    }
    prefsApplied = true;
    paintHead();
    repaintRows();
  });
  function saveURL() {
    if (!mine()) return;
    const [path, search = ''] = location.hash.split('?');
    const q = TQ.writeState(search, { q: TQ.format(allTerms()), sort: st.sorting, open: st.open }, urlPrefix);
    history.replaceState(history.state, '', path + (q ? '?' + q : ''));
  }

  // ---- header ----
  let headSig = '';
  function paintHead() {
    const shown = visibleCols();
    // Rebuilt only when it shows something else: a live push must not take
    // the focus from a header button.
    const allSel = !!st.order.length && st.order.every(k => st.selected.has(k));
    const sig = JSON.stringify([shown.map(c => c.key), st.sorting, allSel]);
    if (sig === headSig) return;
    headSig = sig;
    const sortOf = k => st.sorting.findIndex(s => s.id === k);
    thead.replaceChildren(mk('tr', {},
      o.bulk ? mk('th', { class: 'dt-check' }, mk('input', { type: 'checkbox', 'aria-label': 'Select all shown rows',
        checked: st.order.length && st.order.every(k => st.selected.has(k)) ? true : null,
        onchange: e => { for (const k of st.order) e.target.checked ? st.selected.add(k) : st.selected.delete(k); selectionChanged(); } })) : null,
      shown.map(c => {
        const i = sortOf(c.key), s = st.sorting[i];
        return mk('th', { class: (c.align === 'right' || ['number', 'bytes', 'rate'].includes(c.type) ? 'num ' : '') + (s ? 'sorted' : ''),
          'aria-sort': s ? (s.desc ? 'descending' : 'ascending') : null, style: c.width ? `width:${c.width}` : null },
        mk('button', { type: 'button', class: 'dt-sort', title: 'Sort (shift-click: sort by this next)',
          onclick: e => table.getColumn(c.key).toggleSorting(s ? !s.desc : ['number', 'bytes', 'rate', 'time'].includes(c.type), e.shiftKey) },
        c.label, s ? mk('span', { class: 'dt-arrow', text: (s.desc ? ' ↓' : ' ↑') + (st.sorting.length > 1 ? i + 1 : '') }) : null));
      }),
      o.actions ? mk('th', { class: 'dt-act' }, mk('span', { class: 'dt-offscreen', text: 'Actions' })) : null));
  }

  // ---- rows ----
  // recompute filters and sorts the data into the order on screen. A live
  // table holds its rows while the operator works in it: rows do not move,
  // appear or disappear, values still update; new rows wait.
  function holding() { return o.live && (st.paused || st.hover || st.selected.size > 0 || selectingText()); }
  function selectingText() {
    const s = document.getSelection();
    return !!s && !s.isCollapsed && scroll.contains(s.anchorNode);
  }
  function recompute(force) {
    const terms = allTerms();
    const f = o.remote ? { rows: st.data, unknown: [] } : TQ.filter(st.data, terms, cols);
    st.unknown = f.unknown;
    if (f.unknown.length) paintChips();
    st.filtered = f.rows;
    st.byKey = new Map(f.rows.map(r => [String(key(r)), r]));
    if (o.live) {
      for (const [k, r] of st.byKey) last.set(k, r);
      if (last.size > 4 * st.byKey.size + 1000) for (const k of last.keys()) if (!st.byKey.has(k) && !st.order.includes(k)) last.delete(k);
    }
    if (holding() && !force) {
      const waiting = f.rows.filter(r => !st.order.includes(String(key(r)))).length;
      st.waiting = waiting;
      newRows.hidden = !waiting;
      newRows.textContent = `${waiting.toLocaleString()} new ${waiting === 1 ? 'row' : 'rows'}, show`;
      return repaintRows(true);
    }
    // Sorting a live table at most every 2 seconds keeps rows readable.
    const now = Date.now();
    if (o.live && !force && now - st.sortedAt < 2000) {
      const keep = st.order.filter(k => st.byKey.has(k));
      const known = new Set(keep);
      st.order = [...keep, ...f.rows.map(r => String(key(r))).filter(k => !known.has(k))];
    } else {
      table.setOptions(p => ({ ...p, data: f.rows, state: tstate }));
      st.order = table.getRowModel().rows.map(r => r.id);
      st.sortedAt = now;
    }
    st.waiting = 0;
    newRows.hidden = true;
    paintHead();
    repaintRows();
  }

  const rowEls = new Map(); // key -> { tr, sig: [] }
  let rowH = 0;
  const WINDOW_FROM = 200, OVERSCAN = 20;
  function repaintRows(holdOrder) {
    count.textContent = !st.loaded ? '' : o.remote && st.total > st.data.length
      ? `${st.data.length.toLocaleString()} of ${st.total.toLocaleString()} matching; narrow the filter for the rest`
      : st.filtered.length === st.data.length ? `${st.data.length.toLocaleString()} ${st.data.length === 1 ? 'row' : 'rows'}`
      : `${st.filtered.length.toLocaleString()} of ${st.data.length.toLocaleString()}`;
    const shown = visibleCols();
    const span = shown.length + (o.bulk ? 1 : 0) + (o.actions ? 1 : 0);
    // An empty table is one quiet line: no toolbar and no column heads over
    // nothing. A filter that empties it keeps them, to change the filter.
    root.classList.toggle('dt-empty', st.loaded && !st.err && !st.data.length && !allTerms().length);
    if (!st.loaded || st.err || !st.data.length || !st.order.length) {
      rowEls.clear();
      tbody.replaceChildren(stateRow(span));
      return;
    }
    // Windowing: only the rows in view (and a margin) exist.
    let from = 0, to = st.order.length;
    if (st.order.length > WINDOW_FROM && rowH) {
      from = Math.max(0, Math.floor(scroll.scrollTop / rowH) - OVERSCAN);
      to = Math.min(st.order.length, Math.ceil((scroll.scrollTop + scroll.clientHeight) / rowH) + OVERSCAN);
    }
    const want = st.order.slice(from, to);
    const keep = new Set(want);
    for (const [k, r] of rowEls) if (!keep.has(k)) { r.tr.remove(); rowEls.delete(k); }
    const top = spacer(topSpacer, from * rowH), bottom = spacer(bottomSpacer, (st.order.length - to) * rowH);
    let prev = top;
    if (tbody.firstChild !== top) tbody.prepend(top);
    for (const k of want) {
      // A held row whose data is gone keeps its last values, marked.
      const row = st.byKey.get(k), seen = row || last.get(k);
      if (!seen) continue;
      let r = rowEls.get(k);
      if (!r) { r = makeRow(k, seen, shown); rowEls.set(k, r); }
      else updateRow(r, seen, shown);
      r.tr.classList.toggle('dt-gone', !row);
      if (prev.nextSibling !== r.tr) prev.after(r.tr);
      prev = r.tr;
    }
    // Whatever is left after the last row (a state row) goes.
    while (prev.nextSibling) prev.nextSibling.remove();
    tbody.append(bottom);
    if (!rowH) {
      const first = rowEls.values().next().value;
      if (first) rowH = first.tr.getBoundingClientRect().height || 0;
      if (rowH && st.order.length > WINDOW_FROM) repaintRows(holdOrder);
    }
  }
  const topSpacer = mk('tr', { class: 'dt-spacer', 'aria-hidden': 'true' }, mk('td', { colspan: 999 }));
  const bottomSpacer = mk('tr', { class: 'dt-spacer', 'aria-hidden': 'true' }, mk('td', { colspan: 999 }));
  function spacer(s, h) {
    s.firstChild.style.height = h + 'px';
    s.hidden = !h;
    return s;
  }
  // The last values of every row seen, for rows held after they left.
  const last = new Map();
  function stateRow(span) {
    const td = mk('td', { colspan: span, class: 'dt-state' });
    // append writes null as the text "null"; absent parts are left out.
    const put = (...k) => td.append(...k.filter(x => x != null));
    // Empty, filtered and failed states come from empty.js: o.empty is
    // { key, vars, run } naming its catalogue entry.
    const E = window.Empty;
    const clear = () => { st.tokens = []; st.text = ''; input.value = ''; termsChanged(); };
    if (!st.loaded) put(...Array.from({ length: 5 }, () => mk('span', { class: 'dt-skeleton' })));
    else if (st.err) put(E ? (st.err.status === 403 ? E.denied(st.err.perm) : E.failed(st.err.message, st.err.retry))
      : mk('span', { class: 'err', text: st.err.message }));
    else if (!st.data.length) put(E && o.empty?.key ? E.node(o.empty.key, o.empty) : mk('span', { text: 'No rows.' }));
    else put(E ? E.filtered(TQ.format(allTerms()), clear) : mk('span', { text: 'No row matches.' }));
    return mk('tr', { class: 'dt-staterow' }, td);
  }
  function cellNode(c, r, i) {
    const txt = textOf(c, r);
    const full = c.type === 'time' && valueOf(c, r) ? TQ.absolute(valueOf(c, r)) : txt;
    const shownTxt = c.truncate ? TQ.middle(txt, c.truncate) : txt;
    let body;
    if (i === 0 && o.href) body = mk('a', { href: o.href(r), class: 'dt-link', text: shownTxt });
    else if (c.cell) body = c.cell(r);
    else if (c.type === 'time' && valueOf(c, r)) body = mk('time', { datetime: new Date(valueOf(c, r)).toISOString(), text: shownTxt });
    else body = document.createTextNode(shownTxt);
    const td = mk('td', { class: [c.mono || c.type === 'address' || c.type === 'port' ? 'mono' : '',
      c.align === 'right' || ['number', 'bytes', 'rate'].includes(c.type) ? 'num' : '', c.copy ? 'dt-copyable' : ''].filter(Boolean).join(' ') || null,
      title: full !== shownTxt || c.type === 'time' ? full : null, 'data-col': c.key }, body);
    if (c.copy && txt) td.append(mk('button', { type: 'button', class: 'dt-copy', 'aria-label': `Copy ${txt}`, tabindex: '-1',
      onclick: async e => { e.stopPropagation(); flash(e.currentTarget, await copyText(txt) ? 'Copied' : 'Copy failed'); } }, 'Copy'));
    return td;
  }
  const sigOf = (c, r) => textOf(c, r) + '\u0000' + (c.cell ? JSON.stringify(valueOf(c, r) ?? null) : '');
  function makeRow(k, row, shown) {
    const tr = mk('tr', { class: rowClass(k, row), 'data-key': k, tabindex: o.href ? null : '-1' });
    if (o.bulk) tr.append(mk('td', { class: 'dt-check' }, mk('input', { type: 'checkbox', 'aria-label': 'Select row', checked: st.selected.has(k) ? true : null,
      onchange: e => { e.target.checked ? st.selected.add(k) : st.selected.delete(k); selectionChanged(); } })));
    shown.forEach((c, i) => tr.append(cellNode(c, row, i)));
    if (o.actions) tr.append(mk('td', { class: 'dt-act' }, mk('button', { type: 'button', class: 'dt-kebab', 'aria-label': 'Actions', 'aria-haspopup': 'menu',
      title: 'Actions', onclick: e => popup(e.currentTarget, o.actions(st.byKey.get(k) || row), { label: 'Row actions' }) }, kebabIcon())));
    return { tr, sig: shown.map(c => sigOf(c, row)), cols: shown.map(c => c.key) };
  }
  function updateRow(r, row, shown) {
    r.tr.className = rowClass(r.tr.dataset.key, row);
    const sameCols = r.cols.length === shown.length && r.cols.every((k, i) => k === shown[i].key);
    if (!sameCols) { const n = makeRow(r.tr.dataset.key, row, shown); r.tr.replaceWith(n.tr); Object.assign(r, n); return; }
    const off = o.bulk ? 1 : 0;
    shown.forEach((c, i) => {
      const sig = sigOf(c, row);
      if (sig === r.sig[i]) return;
      r.sig[i] = sig;
      const td = cellNode(c, row, i);
      if (o.live) td.classList.add('dt-changed');
      r.tr.children[i + off].replaceWith(td);
      if (o.live) setTimeout(() => td.classList.remove('dt-changed'), 1000);
    });
  }
  function repaintAll() { for (const r of rowEls.values()) r.tr.remove(); rowEls.clear(); repaintRows(); }
  function rowClass(k, row) {
    return [o.rowClass?.(row), st.selected.has(k) ? 'dt-selected' : '', st.open === k ? 'dt-open' : ''].filter(Boolean).join(' ');
  }
  function flash(btn, text) {
    const was = btn.textContent;
    btn.textContent = text;
    setTimeout(() => { btn.textContent = was; }, 1200);
  }

  // ---- selection, cell menu, keyboard ----
  function selectionChanged() {
    for (const [k, r] of rowEls) {
      r.tr.classList.toggle('dt-selected', st.selected.has(k));
      const box = r.tr.querySelector('.dt-check input');
      if (box) box.checked = st.selected.has(k);
    }
    const n = st.selected.size;
    tools.hidden = n > 0;
    bulkBar.hidden = n === 0;
    if (n) {
      const rows = () => [...st.selected].map(k => st.byKey.get(k) || st.data.find(r => String(key(r)) === k)).filter(Boolean);
      bulkBar.replaceChildren(mk('span', { class: 'dt-count', text: `${n.toLocaleString()} selected` }),
        ...(o.bulk || []).map(b => mk('button', { type: 'button', class: 'dt-tool' + (b.danger ? ' danger' : ''), onclick: () => b.run(rows()) }, b.label)),
        mk('span', { class: 'dt-spacer' }),
        mk('button', { type: 'button', class: 'dt-tool', onclick: () => { st.selected.clear(); selectionChanged(); if (o.live) recompute(true); } }, 'Clear selection'));
    }
    paintHead();
  }
  tbody.addEventListener('click', e => {
    // A plain click (or Enter) on a row's link opens it beside the list when
    // the page offers that; a new tab or window still gets the full page.
    const link = e.target.closest('a.dt-link');
    if (link && o.onOpen && e.button === 0 && !e.ctrlKey && !e.metaKey && !e.shiftKey && !e.altKey) {
      const row = st.byKey.get(link.closest('tr').dataset.key);
      if (row) { e.preventDefault(); o.onOpen(row); }
      return;
    }
    const td = e.target.closest('td[data-col]');
    if (!td || e.target.closest('a, button, input, select, label') || selectingText()) return;
    const c = colByKey[td.dataset.col], tr = td.closest('tr'), row = st.byKey.get(tr.dataset.key);
    if (!c || !row || c.filter === false) return;
    const v = c.token ? c.token(row) : (Array.isArray(valueOf(c, row)) ? textOf(c, row) : (c.text ? textOf(c, row) : valueOf(c, row)));
    if (v === undefined || v === null || v === '') return;
    popup(td, [
      { label: 'Filter to this', hint: TQ.format([TQ.token(c.key, v)]), run: () => addTerm(TQ.token(c.key, v)) },
      { label: 'Exclude this', hint: TQ.format([TQ.token(c.key, v, true)]), run: () => addTerm(TQ.token(c.key, v, true)) },
      { label: 'Copy', run: () => copyText(textOf(c, row)) },
    ], { label: c.label });
  });
  // Arrows move between rows, Enter opens (the link), Space selects, "/"
  // goes to the filter.
  function moveFocus(i) {
    if (!st.order.length) return;
    st.focus = Math.max(0, Math.min(st.order.length - 1, i));
    if (rowH) {
      const y = st.focus * rowH;
      if (y < scroll.scrollTop) scroll.scrollTop = y;
      else if (y + rowH > scroll.scrollTop + scroll.clientHeight) scroll.scrollTop = y + rowH - scroll.clientHeight;
    }
    repaintRows(true);
    const tr = rowEls.get(st.order[st.focus])?.tr;
    (tr?.querySelector('a.dt-link') || tr)?.focus();
  }
  scroll.addEventListener('keydown', e => {
    const tr = e.target.closest?.('tbody tr[data-key]');
    if (!tr || e.target.matches('input, select, textarea')) return;
    const i = st.order.indexOf(tr.dataset.key);
    if (e.key === 'ArrowDown') { e.preventDefault(); moveFocus(i + 1); }
    else if (e.key === 'ArrowUp') { e.preventDefault(); if (i === 0) input.focus(); else moveFocus(i - 1); }
    else if (e.key === 'Home') { e.preventDefault(); moveFocus(0); }
    else if (e.key === 'End') { e.preventDefault(); moveFocus(st.order.length - 1); }
    else if (e.key === ' ' && o.bulk) {
      e.preventDefault();
      const k = tr.dataset.key;
      st.selected.has(k) ? st.selected.delete(k) : st.selected.add(k);
      selectionChanged();
    }
  });
  root.addEventListener('keydown', e => {
    if (e.key === '/' && !e.target.matches('input, select, textarea')) { e.preventDefault(); input.focus(); }
  });
  // Windows habits (docs/design/components/DataTable): right-click opens
  // the row's menu, double-click opens the row, Delete asks to delete it,
  // Ctrl+C copies the selected rows (or the focused one) as text.
  const rowOf = tr => tr && st.byKey.get(tr.dataset.key);
  const rowMenu = row => [
    ...(o.href ? [{ label: 'Open', run: () => { location.hash = o.href(row); } }] : []),
    ...(o.actions ? o.actions(row) : []),
    { label: 'Copy row', run: () => copyText(rowsText([row])) },
  ];
  const rowsText = rows => {
    const cs = visibleCols();
    return [cs.map(c => c.label).join('\t'), ...rows.map(r => cs.map(c => String(textOf(c, r) ?? '').replace(/\s+/g, ' ')).join('\t'))].join('\n') + '\n';
  };
  scroll.addEventListener('contextmenu', e => {
    const tr = e.target.closest('tbody tr[data-key]');
    const row = rowOf(tr);
    if (!row || e.target.closest('input, textarea, select') || selectingText()) return;
    e.preventDefault();
    popup(e.target.closest('td') || tr, rowMenu(row), { label: 'Row actions' });
  });
  scroll.addEventListener('dblclick', e => {
    const tr = e.target.closest('tbody tr[data-key]');
    if (!tr || e.target.closest('a, button, input, select, label')) return;
    tr.querySelector('a.dt-link')?.click();
  });
  scroll.addEventListener('keydown', e => {
    const tr = e.target.closest?.('tbody tr[data-key]');
    if (e.target.matches?.('input, select, textarea')) return;
    if (e.key === 'Delete' && tr && o.actions) {
      const del = o.actions(rowOf(tr)).find(a => a.danger && /delete/i.test(a.label));
      if (del) { e.preventDefault(); del.run(); }
    } else if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'c' && !selectingText()) {
      const rows = st.selected.size ? [...st.selected].map(k => st.byKey.get(k)).filter(Boolean) : tr ? [rowOf(tr)] : [];
      if (!rows.length) return;
      e.preventDefault();
      copyText(rowsText(rows)).then(ok => Feedback?.announce?.(ok ? `${rows.length} ${rows.length === 1 ? 'row' : 'rows'} copied` : 'Copy failed'));
    }
  });
  // ---- live: hold, pause, "updated" ----
  // Listeners on the document end when the table has left the page.
  let attached = false;
  const gone = () => { if (root.isConnected) { attached = true; return false; } return attached; };
  if (o.live) {
    scroll.addEventListener('mouseenter', () => { st.hover = true; });
    scroll.addEventListener('mouseleave', () => { st.hover = false; if (!holding()) recompute(true); });
    const onSel = () => { if (gone()) return document.removeEventListener('selectionchange', onSel); if (!holding() && st.waiting) recompute(true); };
    document.addEventListener('selectionchange', onSel);
    const tick = setInterval(() => {
      if (gone()) return clearInterval(tick);
      if (!root.isConnected) return;
      liveState.textContent = st.paused ? `Paused at ${new Date(st.pausedAt).toLocaleTimeString([], { hourCycle: 'h23' })}`
        : st.updatedAt ? `Updated ${TQ.ago(st.updatedAt)}` : '';
    }, 1000);
  }
  function setPaused(p) {
    st.paused = p;
    st.pausedAt = Date.now();
    pause.textContent = p ? 'Resume' : 'Pause';
    pause.setAttribute('aria-pressed', String(p));
    liveState.textContent = p ? `Paused at ${new Date(st.pausedAt).toLocaleTimeString([], { hourCycle: 'h23' })}` : '';
    if (!p) recompute(true);
  }
  scroll.addEventListener('scroll', () => { if (st.order.length > WINDOW_FROM) requestAnimationFrame(() => repaintRows(true)); }, { passive: true });

  // The list fills the window below its top; it scrolls on its own, so
  // the header and the detail beside it stay in place.
  function fit() {
    if (!root.isConnected) return;
    const top = scroll.getBoundingClientRect().top;
    scroll.style.maxHeight = Math.max(240, innerHeight - Math.max(top, 0) - 16) + 'px';
  }
  const onResize = () => { if (gone()) return removeEventListener('resize', onResize); requestAnimationFrame(fit); };
  addEventListener('resize', onResize);

  paintChips();
  paintHead();
  repaintRows();
  input.value = '';
  // A remote list opened with terms in the address asks the server first.
  if (o.remote && allTerms().length) fetchRemote();

  return {
    el: root,
    // set gives the table its rows; a live table keeps what the operator
    // is looking at (see recompute).
    // opts.flash marks the rows that changed since the last set for two
    // seconds (a change made elsewhere, ADR UI state QU2).
    set(rows, total, opts = {}) {
      st.stopUpdating?.(); st.stopUpdating = null;
      if (opts.flash && st.loaded) {
        const before = new Map(st.data.map(r => [String(key(r)), JSON.stringify(r)]));
        st.flash = new Set((rows || []).filter(r => before.get(String(key(r))) !== JSON.stringify(r)).map(r => String(key(r))));
      }
      st.data = rows || [];
      st.total = total ?? st.data.length;
      st.loaded = true;
      st.err = null;
      st.updatedAt = Date.now();
      if (st.paused) return;
      recompute(false);
      if (st.flash?.size) {
        const keys = st.flash;
        st.flash = null;
        for (const k of keys) rowEls.get(k)?.tr.classList.add('dt-row-changed');
        setTimeout(() => { for (const k of keys) rowEls.get(k)?.tr.classList.remove('dt-row-changed'); }, 2000);
      }
      requestAnimationFrame(fit);
    },
    // loading shows a skeleton the first time; a table with rows keeps
    // them, marked as updating, until set() brings the new ones.
    loading() {
      if (st.loaded && st.data.length && window.Feedback) { st.stopUpdating?.(); st.stopUpdating = Feedback.updating(root); return; }
      st.loaded = false; repaintRows();
    },
    error(message, retry, status) { st.stopUpdating?.(); st.stopUpdating = null; st.loaded = true; st.err = { message, retry, status }; repaintRows(); },
    refresh: repaintAll,
    // repaint redraws the cells whose value changed (a live column that
    // reads outside data), keeping the order, focus and selection.
    repaint: () => repaintRows(true),
    // open marks a row as the one shown beside the list.
    open(k) { st.open = k || ''; saveURL(); for (const [rk, r] of rowEls) r.tr.classList.toggle('dt-open', rk === st.open); },
    focusFilter: () => input.focus(),
    // next gives the row d places after the one with key k in the order
    // shown (d < 0: before), and link the element that opens a row, for
    // the side sheet's previous and next.
    next(k, d) { const i = st.order.indexOf(k); return i < 0 ? null : st.byKey.get(st.order[i + d]) || null; },
    // position is a row's place among the rows shown: { index (from 1), total }.
    position(k) { const i = st.order.indexOf(k); return i < 0 ? null : { index: i + 1, total: st.order.length }; },
    link: k => rowEls.get(k)?.tr.querySelector('a.dt-link') || rowEls.get(k)?.tr || null,
    // text and setText read and set the free text of the filter, for
    // another view that filters this table (the flows' Sankey).
    text: () => st.text,
    setText(s) { input.value = st.text = s || ''; saveURL(); if (o.remote) fetchRemote(); else recompute(true); o.onTerms?.(TQ.format(allTerms())); },
    // shows reports whether the table shows what an address's query asks
    // for, apart from the open row.
    shows(search) {
      const want = TQ.readState(search, urlPrefix);
      return TQ.format(TQ.parse(want.q)) === TQ.format(allTerms())
        && JSON.stringify(want.sort) === JSON.stringify(want.sort.length ? st.sorting : want.sort);
    },
    fit,
  };
}

if (typeof module !== 'undefined' && module.exports) module.exports = { TQ };
