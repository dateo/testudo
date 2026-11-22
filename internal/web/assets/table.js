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
  function readState(search) {
    const p = new URLSearchParams(search);
    const sort = (p.get('sort') || '').split(',').filter(Boolean).map(s => ({ id: s.replace(/^-/, ''), desc: s.startsWith('-') }));
    return { q: p.get('q') || '', sort, open: p.get('open') || '' };
  }
  function writeState(search, st) {
    const p = new URLSearchParams(search);
    const set = (k, v) => { if (v) p.set(k, v); else p.delete(k); };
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
  const bytes = n => scaled(n, 1024, ['B', 'KiB', 'MiB', 'GiB', 'TiB']);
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

if (typeof module !== 'undefined' && module.exports) module.exports = { TQ };
