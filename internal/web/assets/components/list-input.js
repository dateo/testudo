// ListInput (docs/design/components/ListInput): the input for every field
// that holds a list of typed values (ADR P1 in docs/design/policy). Values
// become chips as soon as they are complete (Enter, comma, space, paste),
// each checked and normalised at once with the server's own rule; known
// values carry their name; a bad value stays, red, with the reason, and
// blocks saving; duplicates go with a note. Above 20 values the field
// collapses into a summary with Edit list (search, add, paste, check,
// import and export).
//
//   const l = ListInput({ type: 'port-range', rule: 'portrange', value: ['53'],
//     ordered: false, max: 64, label: 'Always-open UDP ports', id,
//     describe: v => 'DNS', suggest: q => [{ value, label, hint }], onChange });
//   l.node; l.get() → ['53', …]; l.invalid() → '' or the first reason
//
//   OrderedList({ …same… })   rows with a drag handle and their rank
//   KeyValue({ value: {k: v}, keyLabel, valueLabel, onChange })
//
// Keyboard: Backspace on an empty input removes the last chip, ← → move
// between chips, Delete or Backspace removes the focused chip, Ctrl+V
// pastes many, Esc closes the suggestions.
const SPRITE = '/static/vendor/lucide/sprite.svg#';
export const INLINE_MAX = 20;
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
// put replaces a node's children, leaving out the parts that are absent.
const put = (n, ...kids) => n.replaceChildren(...kids.flat().filter(k => k != null && k !== false && k !== ''));
function icon(name) {
  const s = document.createElementNS('http://www.w3.org/2000/svg', 'svg');
  s.setAttribute('class', 'i');
  s.setAttribute('aria-hidden', 'true');
  const u = document.createElementNS('http://www.w3.org/2000/svg', 'use');
  u.setAttribute('href', SPRITE + name);
  s.append(u);
  return s;
}

// ---- the values: the same rules as internal/model/validate.go -----------
// Every rule answers { ok, value, note, reason }: value is what is stored,
// note what the chip says about it (its name, where it came from), reason
// why it is refused. internal/model/testdata/listvalues.json holds good
// and bad values per rule; the Go tests and scripts/listvalues.mjs run
// both sides against it.

const V4 = /^(25[0-5]|2[0-4]\d|1\d\d|[1-9]?\d)(\.(25[0-5]|2[0-4]\d|1\d\d|[1-9]?\d)){3}$/;
export const isV4 = s => V4.test(s);
export function isV6(s) {
  if (!s.includes(':') || !/^[0-9a-fA-F:.]+$/.test(s) || (s.match(/::/g) || []).length > 1) return false;
  try { return new URL(`http://[${s}]/`).hostname.length > 2; } catch { return false; }
}
export const isIP = s => isV4(s) || isV6(s);
function isCIDR(s) {
  const [a, len, ...rest] = s.split('/');
  if (rest.length || len === undefined || !/^\d{1,3}$/.test(len)) return false;
  const n = Number(len);
  return (isV4(a) && n <= 32) || (isV6(a) && n <= 128);
}
function v4num(s) { return s.split('.').reduce((a, o) => a * 256 + Number(o), 0); }
function v6big(s) {
  // Expand to 8 groups (an embedded IPv4 tail counts as two).
  let t = s.toLowerCase();
  const tail = t.match(/(\d+\.\d+\.\d+\.\d+)$/);
  if (tail) { const n = v4num(tail[1]); t = t.slice(0, -tail[1].length) + (n >>> 16).toString(16) + ':' + (n & 0xffff).toString(16); }
  const [l, r] = t.split('::');
  const L = l ? l.split(':') : [], R = r !== undefined && r ? r.split(':') : [];
  const g = r === undefined ? L : [...L, ...Array(8 - L.length - R.length).fill('0'), ...R];
  return g.reduce((a, x) => a * 65536n + BigInt(parseInt(x || '0', 16)), 0n);
}
function isRange(s) {
  if (isCIDR(s)) return true;
  const i = s.indexOf('-');
  if (i < 0) return false;
  const a = s.slice(0, i).trim(), b = s.slice(i + 1).trim();
  if (isV4(a) && isV4(b)) return v4num(a) <= v4num(b);
  if (isV6(a) && isV6(b)) return v6big(a) <= v6big(b);
  return false;
}
const LABEL = /^[A-Za-z0-9_]([A-Za-z0-9_-]{0,61}[A-Za-z0-9_])?$/;
function isFQDNOrWildcard(s) {
  const t = s.startsWith('*.') ? s.slice(2) : s;
  return t.length > 0 && t.length <= 253 && t.split('.').every(l => LABEL.test(l));
}
const RFC1123 = /^([a-zA-Z0-9]|[a-zA-Z0-9][a-zA-Z0-9-]{0,61}[a-zA-Z0-9])(\.([a-zA-Z0-9]|[a-zA-Z0-9][a-zA-Z0-9-]{0,61}[a-zA-Z0-9]))*\.?$/;
const isHostOrIP = s => isIP(s) || (!s.startsWith('*') && isFQDNOrWildcard(s));
const port = s => /^\d{1,5}$/.test(s) && Number(s) >= 1 && Number(s) <= 65535;
function isHostPort(s) {
  let host, p;
  if (s.startsWith('[')) {
    const m = s.match(/^\[([^\]]+)\]:(\d+)$/);
    if (!m) return false;
    [, host, p] = m;
    return isV6(host) && port(p);
  }
  const i = s.lastIndexOf(':');
  if (i < 0) return false;
  host = s.slice(0, i); p = s.slice(i + 1);
  if (host.includes(':')) return false;
  return port(p) && (isV4(host) || (!host.startsWith('*') && isFQDNOrWildcard(host)));
}
function isDNSUpstream(s) {
  const [addr, name, ...more] = s.split('#');
  if (more.length || (name !== undefined && !isFQDNOrWildcard(name))) return false;
  const [hst, p, ...m2] = addr.split('@');
  if (m2.length || (p !== undefined && !port(p))) return false;
  return isIP(hst);
}
const EMAIL = /^[^\s@<>()[\]\\,;:"]+@[^\s@<>()[\]\\,;:"]+\.[^\s@<>()[\]\\,;:"]+$/;
const OBJNAME = /^[A-Za-z0-9][A-Za-z0-9._-]{0,62}$/;
const COMMUNITY = /^([0-9]{1,5}:[0-9]{1,5}|[0-9]{1,10}:[0-9]{1,10}:[0-9]{1,10}|no-export|no-advertise|local-as)$/;

// The server's rules (validate tags), by name: accept or not.
export const RULES = {
  portrange: s => /^\d{1,5}(-\d{1,5})?$/.test(s) && (() => { const [a, b] = s.split('-').map(Number); return a >= 1 && a <= 65535 && (b === undefined || (b >= a && b <= 65535)); })(),
  ip: isIP,
  cidr: isCIDR,
  cidr_or_ip: s => isIP(s) || isCIDR(s),
  iprange: isRange,
  hostaddr: s => isIP(s) || isCIDR(s) || isRange(s),
  fqdn_or_wildcard: isFQDNOrWildcard,
  hostname_rfc1123: s => s.length <= 253 && RFC1123.test(s),
  hostorip: isHostOrIP,
  ntpserver: s => isHostOrIP(s.replace(/^nts:/, '')),
  hostport: isHostPort,
  dnsupstream: isDNSUpstream,
  email: s => s.length <= 254 && EMAIL.test(s),
  objname: s => OBJNAME.test(s),
  community: s => COMMUNITY.test(s),
  // Not a validator of its own on the server: an alias's geoip entries.
  country: s => /^[A-Za-z]{2}$/.test(s),
};
const RULE_WORDS = {
  portrange: 'a port 1–65535 or a range such as 8000-8100', ip: 'an IP address', cidr: 'a network such as 10.0.0.0/24',
  cidr_or_ip: 'an address or a network', iprange: 'a range such as 10.0.0.10-10.0.0.20, or a network',
  hostaddr: 'an address, a network or a range', fqdn_or_wildcard: 'a domain name, *. allowed in front', hostname_rfc1123: 'a host name',
  hostorip: 'a host name or an address', ntpserver: 'a host name or an address, nts: in front for NTS', hostport: 'host:port',
  dnsupstream: 'an address, optionally @port and #TLS name', email: 'an email address', objname: 'letters, digits, dot, dash, underscore',
  community: 'a BGP community such as 65000:100', country: 'a two-letter country code such as DE',
};

// Well-known ports carry their service's name until the catalogue answers.
const PORTS = { 22: 'SSH', 25: 'SMTP', 53: 'DNS', 67: 'DHCP', 68: 'DHCP client', 80: 'HTTP', 110: 'POP3', 123: 'NTP', 143: 'IMAP', 161: 'SNMP',
  179: 'BGP', 389: 'LDAP', 443: 'HTTPS', 465: 'SMTPS', 500: 'IKE', 514: 'Syslog', 587: 'Submission', 636: 'LDAPS', 853: 'DNS over TLS',
  993: 'IMAPS', 995: 'POP3S', 1194: 'OpenVPN', 1433: 'SQL Server', 1812: 'RADIUS', 1813: 'RADIUS accounting', 3306: 'MySQL', 3389: 'RDP',
  4500: 'IPsec NAT-T', 5060: 'SIP', 5353: 'mDNS', 5432: 'PostgreSQL', 6379: 'Redis', 8080: 'HTTP alternative', 8443: 'HTTPS alternative',
  51820: 'WireGuard' };
export const portName = p => PORTS[Number(p)];

// Countries: every ISO 3166-1 code the browser can name, with its name.
const ISO = 'AD AE AF AG AI AL AM AO AQ AR AS AT AU AW AX AZ BA BB BD BE BF BG BH BI BJ BL BM BN BO BQ BR BS BT BV BW BY BZ CA CC CD CF CG CH CI CK CL CM CN CO CR CU CV CW CX CY CZ DE DJ DK DM DO DZ EC EE EG EH ER ES ET FI FJ FK FM FO FR GA GB GD GE GF GG GH GI GL GM GN GP GQ GR GS GT GU GW GY HK HM HN HR HT HU ID IE IL IM IN IO IQ IR IS IT JE JM JO JP KE KG KH KI KM KN KP KR KW KY KZ LA LB LC LI LK LR LS LT LU LV LY MA MC MD ME MF MG MH MK ML MM MN MO MP MQ MR MS MT MU MV MW MX MY MZ NA NC NE NF NG NI NL NO NP NR NU NZ OM PA PE PF PG PH PK PL PM PN PR PS PT PW PY QA RE RO RS RU RW SA SB SC SD SE SG SH SI SJ SK SL SM SN SO SR SS ST SV SX SY SZ TC TD TF TG TH TJ TK TL TM TN TO TR TT TV TW TZ UA UG UM US UY UZ VA VC VE VG VI VN VU WF WS XK YE YT ZA ZM ZW'.split(' ');
let regionNames = null;
export function countryName(code) {
  try { regionNames ||= new Intl.DisplayNames(['en'], { type: 'region' }); return regionNames.of(code.toUpperCase()) || code; } catch { return code; }
}
// countrySuggest finds countries by code or name ("ger" → DE Germany).
export function countrySuggest(q) {
  const t = q.trim().toLowerCase();
  if (!t) return [];
  return ISO.filter(c => c.toLowerCase().startsWith(t) || countryName(c).toLowerCase().includes(t))
    .sort((a, b) => (countryName(a).toLowerCase().startsWith(t) ? 0 : 1) - (countryName(b).toLowerCase().startsWith(t) ? 0 : 1))
    .slice(0, 6).map(c => ({ value: c, label: countryName(c), hint: 'country' }));
}

function maskBits(m) {
  if (!isV4(m)) return -1;
  const bits = v4num(m).toString(2).padStart(32, '0');
  return /^1*0*$/.test(bits) ? (bits.indexOf('0') === -1 ? 32 : bits.indexOf('0')) : -1;
}
function puny(name) {
  if (/^[\x00-\x7f]*$/.test(name)) return name;
  try { return new URL('http://' + name.replace(/^\*\./, 'wildcard-placeholder.') + '/').hostname.replace(/^wildcard-placeholder\./, '*.'); } catch { return name; }
}

// normalise turns what was typed into the stored form, by the field's
// type, with a note when it changed something worth saying.
function normalise(type, raw) {
  let s = raw.trim();
  let note = '', shown = '';
  switch (type) {
    case 'port': case 'port-range': {
      s = s.replace(/\s*[:–—]\s*|\s+-\s+/, '-');
      s = s.split('-').map(x => /^\d+$/.test(x) ? String(Number(x)) : x).join('-');
      break;
    }
    case 'address': case 'indicator': {
      const sp = s.split(/\s+/);
      if (sp.length === 2 && isV4(sp[0]) && maskBits(sp[1]) >= 0) { note = 'from ' + sp[1]; s = `${sp[0]}/${maskBits(sp[1])}`; }
      else if (/\s*[-–]\s*/.test(s) && !s.includes('/')) s = s.replace(/\s*[-–]\s*/, '-');
      if (isV6(s.split(/[/-]/)[0])) s = s.toLowerCase();
      break;
    }
    case 'domain': case 'fqdn': case 'server': {
      const lower = s.toLowerCase().replace(/\.$/, '');
      const ascii = lower.split(/([@#:])/).map(p => /[^\x00-\x7f]/.test(p) ? puny(p) : p).join('');
      if (ascii !== lower) { note = ascii; shown = lower; }
      s = ascii;
      break;
    }
    case 'email': {
      const i = s.lastIndexOf('@');
      if (i > 0) s = s.slice(0, i) + '@' + puny(s.slice(i + 1).toLowerCase());
      break;
    }
    case 'country': {
      // A country's name is taken for its code ("Germany" → DE).
      if (s.length > 2) { const hit = ISO.find(c => countryName(c).toLowerCase() === s.toLowerCase()); if (hit) s = hit; }
      s = s.toUpperCase();
      break;
    }
    case 'asn': {
      const m = s.match(/^(?:as)?\s*(\d{1,10})$/i);
      if (m) s = 'AS' + Number(m[1]);
      break;
    }
  }
  return { s, note, shown };
}

// check answers one value: normalised, judged by the rule, named.
export function check(type, rule, raw, o = {}) {
  const { s, note, shown } = normalise(type, raw);
  if (!s) return { ok: false, value: s, reason: 'empty' };
  let ok = true, reason = '', value = s, extra = note;
  if (type === 'port' && s.includes('-')) { ok = false; reason = `${s} is a range; this field takes single ports`; }
  else if (type === 'asn') { ok = /^AS\d{1,10}$/.test(s) && Number(s.slice(2)) <= 4294967295; reason = ok ? '' : `${raw.trim()} is not an AS number such as AS14061`; }
  else if (type === 'indicator') {
    ok = RULES.hostaddr(s) || isFQDNOrWildcard(s) || /^https?:\/\/\S+$/i.test(s);
    reason = ok ? '' : `${raw.trim()} is not an address, network, domain or URL`;
  } else if (rule && RULES[rule]) {
    // A bare address in a networks-only field is the host network.
    if (rule === 'cidr' && isIP(s)) { value = s + (isV4(s) ? '/32' : '/128'); extra = 'as ' + value; }
    ok = RULES[rule](value);
    if (!ok) {
      if ((type === 'port' || type === 'port-range') && /^\d+$/.test(s)) reason = `${s} is not a port. Ports are 1–65535; ranges like 8000-8100 are allowed.`;
      else reason = `${raw.trim()} is not ${RULE_WORDS[rule] || 'valid here'}`;
    }
  }
  if (ok && o.maxLen && value.length > o.maxLen) { ok = false; reason = `longer than ${o.maxLen} characters`; }
  if (ok && !extra && type === 'country') extra = countryName(value);
  if (ok && !extra) {
    if (type === 'port' || type === 'port-range') extra = o.describe?.(value) || (value.includes('-') ? 'range' : portName(value)) || '';
    else extra = o.describe?.(value) || '';
  }
  return { ok, value, note: extra, reason, shown: shown || value };
}

// split cuts pasted or typed text into values: newlines, commas,
// semicolons and spaces, except a space inside "address mask" or
// "a - b" and a comma inside nothing (the types have none).
export function split(type, text) {
  let t = text.replace(/\r/g, '');
  if (type === 'address' || type === 'indicator') {
    t = t.replace(/(\d+\.\d+\.\d+\.\d+)\s+(255\.\d+\.\d+\.\d+)/g, '$1\u0000$2').replace(/\s+[-–]\s+/g, '-');
  }
  return t.split(/[\n,;\s]+/).map(x => x.replace(/\u0000/g, ' ').trim()).filter(Boolean);
}

// ---- the component ----

export function ListInput(o) {
  const id = o.id || `li-${++seq}`;
  const type = o.type || 'text';
  const opts = { describe: o.describe, maxLen: o.maxLen };
  let items = [];          // { raw, ok, value, note, reason }
  let dupes = 0;
  let active = -1, sugg = [];
  const live = h('span', { class: 'visually-hidden', role: 'status', 'aria-live': 'polite' });
  const chips = h('span', { class: 'picker-chips', role: 'list' });
  const input = h('input', { id, type: 'text', autocomplete: 'off', spellcheck: 'false', disabled: o.readOnly || null,
    placeholder: o.placeholder || placeholderOf(type, o.rule), 'aria-describedby': id + '-msg', role: 'combobox',
    'aria-expanded': 'false', 'aria-controls': id + '-pop' });
  const box = h('div', { class: 'picker li-box', onclick: e => { if (e.target === box || e.target === chips) input.focus(); } }, chips, input);
  const pop = h('div', { id: id + '-pop', class: 'pop li-pop', role: 'listbox', hidden: true });
  const msg = h('div', { id: id + '-msg', class: 'li-msg' });
  const summary = h('div', { class: 'li-summary', hidden: true });
  const node = h('div', { class: 'picker-wrap li' }, box, pop, summary, msg, live);

  let last = '';
  function add(texts, { pasted = null } = {}) {
    let added = 0, bad = 0, d = 0;
    for (const t of texts) {
      const r = check(type, o.rule, t, opts);
      if (r.ok && items.some(x => x.ok && x.value === r.value)) { d++; continue; }
      items.push({ raw: t, ...r });
      r.ok ? added++ : bad++;
    }
    dupes += d;
    paint();
    if (pasted !== null) {
      const t = pasted.trim().replace(/\s*\n\s*/g, ', ');
      last = `Pasted "${t.length > 60 ? t.slice(0, 60) + '…' : t}": ${texts.length} value${texts.length === 1 ? '' : 's'}, ${bad} invalid, ${d} duplicate${d === 1 ? '' : 's'}.`;
      live.textContent = last;
      paint();
    }
    if (added || bad || d) changed();
  }
  function remove(i) {
    const [x] = items.splice(i, 1);
    paint();
    live.textContent = `${x.value || x.raw} removed`;
    changed();
  }
  const changed = () => o.onChange?.();

  function chip(x, i) {
    const label = h('span', { class: 't mono', text: x.ok ? x.shown || x.value : x.raw });
    const c = h('span', { class: 'pill li-chip' + (x.ok ? '' : ' pill-bad'), role: 'listitem', tabindex: '-1', 'data-i': i,
      title: x.ok ? (x.note || '') : x.reason },
    label, x.ok && x.note ? h('span', { class: 'd', text: x.note }) : null,
    o.readOnly ? null : h('button', { type: 'button', class: 'pill-x', 'aria-label': `Remove ${x.ok ? x.value : x.raw}`, onclick: e => { e.stopPropagation(); remove(i); input.focus(); } }, icon('x')));
    c.addEventListener('keydown', e => {
      const all = [...chips.querySelectorAll('.li-chip')];
      const at = all.indexOf(c);
      if (e.key === 'ArrowLeft' && at > 0) { e.preventDefault(); all[at - 1].focus(); }
      else if (e.key === 'ArrowRight') { e.preventDefault(); (all[at + 1] || input).focus(); }
      else if (e.key === 'Backspace' || e.key === 'Delete') { e.preventDefault(); remove(i); (chips.querySelectorAll('.li-chip')[Math.max(0, at - 1)] || input).focus(); }
    });
    return c;
  }

  function paint() {
    const big = items.length > INLINE_MAX;
    box.hidden = big;
    summary.hidden = !big;
    if (big) paintSummary(); else put(chips, ...items.map(chip));
    const bad = items.filter(x => !x.ok);
    put(msg, 
      ...(!big ? bad.slice(0, 3).map(x => h('p', { class: 'err' }, icon('circle-alert'), ' ' + x.reason)) : []),
      !big && bad.length > 3 ? h('p', { class: 'err', text: `${bad.length - 3} more invalid` }) : null,
      dupes ? h('p', { class: 'subtle', text: `${dupes} duplicate${dupes === 1 ? '' : 's'} removed` }) : null,
      last ? h('p', { class: 'subtle', text: last }) : null,
      o.max && items.length > o.max ? h('p', { class: 'err', text: `At most ${o.max} values; ${items.length} given.` }) : null);
    node.classList.toggle('bad', bad.length > 0);
    input.setAttribute('aria-invalid', String(bad.length > 0));
  }

  function paintSummary() {
    const bad = items.filter(x => !x.ok).length;
    put(summary, 
      h('span', { class: 'pill' }, icon('list'), h('span', { class: 't', text: `${items.length.toLocaleString()} entries` })),
      bad ? h('span', { class: 'badge badge-warning', text: `${bad} invalid` }) : null,
      dupes ? h('span', { class: 'badge', text: `${dupes} duplicate${dupes === 1 ? '' : 's'} removed` }) : null,
      h('span', { class: 'spacer' }),
      o.readOnly ? null : h('button', { type: 'button', class: 'btn btn-sm', onclick: () => editList() }, icon('pencil'), 'Edit list'),
      o.readOnly ? null : h('button', { type: 'button', class: 'btn btn-sm', onclick: () => importFile() }, icon('upload'), 'Import'),
      h('button', { type: 'button', class: 'btn btn-sm', onclick: exportFile }, icon('download'), 'Export'));
  }

  // ---- typing and pasting ----
  const commit = () => {
    if (active >= 0 && sugg[active]) { add([sugg[active].value]); }
    else if (input.value.trim()) add(split(type, input.value));
    input.value = '';
    closePop();
  };
  input.addEventListener('keydown', e => {
    if (e.key === 'Enter' || (e.key === ',' && type !== 'text')) { e.preventDefault(); commit(); }
    else if (e.key === ' ' && input.value.trim() && !(type === 'address' && /^\d+\.\d+\.\d+\.\d+$/.test(input.value.trim()))) { e.preventDefault(); commit(); }
    else if (e.key === 'Backspace' && !input.value && items.length) { e.preventDefault(); remove(items.length - 1); }
    else if (e.key === 'ArrowLeft' && !input.selectionStart && items.length) { e.preventDefault(); [...chips.querySelectorAll('.li-chip')].pop()?.focus(); }
    else if (e.key === 'ArrowDown' && sugg.length) { e.preventDefault(); active = (active + 1) % sugg.length; paintPop(); }
    else if (e.key === 'ArrowUp' && sugg.length) { e.preventDefault(); active = (active - 1 + sugg.length) % sugg.length; paintPop(); }
    else if (e.key === 'Escape') { closePop(); }
  });
  input.addEventListener('paste', e => {
    const t = e.clipboardData?.getData('text') || '';
    if (!/[\n,;\s]/.test(t.trim())) return;
    e.preventDefault();
    add(split(type, t), { pasted: t });
  });
  input.addEventListener('input', () => { active = -1; suggestFor(input.value.trim()); });
  input.addEventListener('blur', () => setTimeout(() => { if (input.value.trim()) commit(); closePop(); }, 150));

  function suggestFor(q) {
    sugg = [];
    if (q) {
      for (const s of (o.suggest || (type === 'country' ? countrySuggest : null))?.(q) || []) if (!items.some(x => x.value === s.value)) sugg.push(s);
      if ((type === 'port' || type === 'port-range') && /^\d+$/.test(q)) {
        for (const [p, n] of Object.entries(PORTS)) if (p.startsWith(q) && p !== q && sugg.length < 5 && !sugg.some(s => s.value === p)) sugg.push({ value: p, label: n, hint: 'service' });
      }
      const typed = check(type, o.rule, q, opts);
      if (typed.ok && !sugg.some(s => s.value === typed.value)) sugg.push({ value: typed.value, label: typed.note || '', hint: 'as typed' });
    }
    sugg = sugg.slice(0, 6);
    paintPop();
  }
  function paintPop() {
    if (!sugg.length) return closePop();
    put(pop, ...sugg.map((s, i) => h('div', { class: 'opt' + (i === active ? ' active' : ''), role: 'option', 'aria-selected': String(i === active),
      onmousedown: e => { e.preventDefault(); add([s.value]); input.value = ''; closePop(); } },
    h('span', { class: 'mono', text: s.value }), h('span', { text: s.label || '' }), h('span', { class: 'd', text: s.hint || '' }))),
    h('div', { class: 'pop-foot' }, h('span', { text: 'Enter adds · comma, space or paste splits' }), h('span', { text: 'Esc closes' })));
    pop.hidden = false;
    input.setAttribute('aria-expanded', 'true');
  }
  function closePop() { pop.hidden = true; sugg = []; active = -1; input.setAttribute('aria-expanded', 'false'); }

  // ---- the large list: Edit list, import, export ----
  function exportFile() {
    const blob = new Blob([items.map(x => x.ok ? x.value : x.raw).join('\n') + '\n'], { type: 'text/plain' });
    const a = h('a', { href: URL.createObjectURL(blob), download: (o.label || 'list').toLowerCase().replace(/[^a-z0-9]+/g, '-') + '.txt' });
    document.body.append(a); a.click(); a.remove();
    setTimeout(() => URL.revokeObjectURL(a.href), 1000);
  }
  function importFile(after) {
    const f = h('input', { type: 'file', accept: '.txt,.csv,text/plain,text/csv', hidden: true });
    f.addEventListener('change', async () => {
      const file = f.files?.[0];
      f.remove();
      if (!file) return;
      const text = await file.text();
      // CSV: the first column of each row, without a header that is not a value.
      const vals = file.name.endsWith('.csv') ? text.split(/\r?\n/).map(l => l.split(/[,;]/)[0].replace(/^"|"$/g, '').trim()).filter(Boolean) : split(type, text);
      if (vals.length && !check(type, o.rule, vals[0], opts).ok && /[a-z]/i.test(vals[0]) && type !== 'domain' && type !== 'text') vals.shift();
      add(vals, { pasted: `${file.name}` });
      after?.();
    });
    document.body.append(f); f.click();
  }
  function editList() {
    const q = h('input', { type: 'search', class: 'input', placeholder: 'Search the list…', 'aria-label': 'Search the list' });
    const addBox = h('input', { type: 'text', class: 'input mono', placeholder: placeholderOf(type, o.rule), 'aria-label': 'Add values' });
    const rows = h('div', { class: 'li-rows', role: 'list' });
    const count = h('span', { class: 'subtle' });
    let onlyBad = false;
    const badBtn = h('button', { type: 'button', class: 'btn btn-sm', 'aria-pressed': 'false', onclick: () => { onlyBad = !onlyBad; badBtn.setAttribute('aria-pressed', String(onlyBad)); draw(); } }, 'Invalid only');
    const draw = () => {
      const t = q.value.trim().toLowerCase();
      const shown = items.map((x, i) => [x, i]).filter(([x]) => (!onlyBad || !x.ok) && (!t || (x.value || x.raw).toLowerCase().includes(t) || (x.note || '').toLowerCase().includes(t)));
      put(rows, ...shown.slice(0, 500).map(([x, i]) => h('div', { class: 'li-row' + (x.ok ? '' : ' bad'), role: 'listitem' },
        h('span', { class: 'mono', text: x.ok ? x.value : x.raw }), h('span', { class: x.ok ? 'd' : 'err', text: x.ok ? x.note || '' : x.reason }),
        h('button', { type: 'button', class: 'pill-x', 'aria-label': 'Remove ' + (x.value || x.raw), onclick: () => { items.splice(i, 1); paint(); changed(); draw(); } }, icon('x')))),
      shown.length > 500 ? h('p', { class: 'subtle', text: `${shown.length - 500} more; search to narrow` }) : null);
      const bad = items.filter(x => !x.ok).length;
      count.textContent = `${items.length.toLocaleString()} entries${bad ? `, ${bad} invalid` : ''}${dupes ? `, ${dupes} duplicates removed` : ''}`;
    };
    q.addEventListener('input', draw);
    const addNow = () => { if (addBox.value.trim()) { add(split(type, addBox.value)); addBox.value = ''; draw(); } };
    addBox.addEventListener('keydown', e => { if (e.key === 'Enter') { e.preventDefault(); addNow(); } });
    addBox.addEventListener('paste', e => { const t = e.clipboardData?.getData('text') || ''; e.preventDefault(); add(split(type, t), { pasted: t }); draw(); });
    const d = h('dialog', { class: 'li-sheet', 'aria-label': o.label || 'Edit list' },
      h('header', {}, h('h2', { text: o.label || 'Edit list' }), count,
        h('button', { type: 'button', class: 'btn btn-ghost btn-icon', 'aria-label': 'Close', onclick: () => d.close() }, icon('x'))),
      h('div', { class: 'li-tools' }, q, badBtn,
        h('button', { type: 'button', class: 'btn btn-sm', onclick: () => importFile(draw) }, icon('upload'), 'Import'),
        h('button', { type: 'button', class: 'btn btn-sm', onclick: exportFile }, icon('download'), 'Export')),
      h('div', { class: 'li-add' }, addBox, h('button', { type: 'button', class: 'btn', onclick: addNow }, 'Add')),
      rows,
      h('footer', {}, h('button', { type: 'button', class: 'btn btn-primary', onclick: () => d.close() }, 'Done')));
    d.addEventListener('close', () => d.remove());
    document.body.append(d);
    d.showModal();
    draw();
    addBox.focus();
  }

  add((o.value || []).map(String));
  dupes = 0; last = '';
  paint();
  return {
    node, input,
    get: () => items.map(x => x.ok ? x.value : x.raw),
    invalid: () => items.find(x => !x.ok)?.reason || (o.max && items.length > o.max ? `at most ${o.max} values` : ''),
    // mark puts a server's word on one value: field[3] → the fourth chip.
    markValue(i, message) { if (items[i]) { items[i].ok = false; items[i].reason = message; paint(); } },
  };
}

const PLACEHOLDER = {
  port: 'Add port…', 'port-range': 'Add port or range…', address: 'Add address, network or range…', domain: 'Add domain…',
  fqdn: 'Add host name…', email: 'Add email address…', asn: 'Add AS number…', server: 'Add server…', indicator: 'Add address, domain or URL…',
  text: 'Add…', country: 'Add country code…',
};
// The placeholder says what the rule takes, not only the type.
const RULE_PLACEHOLDER = { ip: 'Add address…', cidr: 'Add network…', cidr_or_ip: 'Add address or network…', iprange: 'Add range or network…',
  hostaddr: 'Add address, network or range…', hostport: 'Add host:port…', dnsupstream: 'Add server…', ntpserver: 'Add server…', hostorip: 'Add server…' };
const placeholderOf = (type, rule, ordered) => (ordered && type === 'address' ? 'Add server…' : null) || RULE_PLACEHOLDER[rule] || PLACEHOLDER[type] || 'Add…';
const RANK = ['Primary', 'Second', 'Third', 'Fourth', 'Fifth', 'Sixth', 'Seventh', 'Eighth'];

// OrderedList: rows in rank order, moved by dragging the handle or with
// Alt+↑ and Alt+↓ on a row.
export function OrderedList(o) {
  const id = o.id || `ol-${++seq}`;
  const type = o.type || 'text';
  const opts = { describe: o.describe, maxLen: o.maxLen };
  let items = (o.value || []).map(v => ({ raw: String(v), ...check(type, o.rule, String(v), opts) }));
  const list = h('ol', { class: 'li-ordered', 'aria-label': o.label || 'Ordered list' });
  const addIn = h('input', { id, type: 'text', class: 'input mono', autocomplete: 'off', spellcheck: 'false', placeholder: o.placeholder || placeholderOf(type, o.rule, true), disabled: o.readOnly || null });
  const msg = h('div', { class: 'li-msg' });
  const live = h('span', { class: 'visually-hidden', role: 'status', 'aria-live': 'polite' });
  const addRow = o.readOnly ? null : h('div', { class: 'li-add' }, icon('plus'), addIn);
  const node = h('div', { class: 'li li-ord' }, list, addRow, msg, live);
  let drag = -1;
  const changed = () => o.onChange?.();
  const move = (from, to) => {
    if (to < 0 || to >= items.length || from === to) return;
    const [x] = items.splice(from, 1);
    items.splice(to, 0, x);
    paint();
    live.textContent = `${x.value} is now ${RANK[to] || 'number ' + (to + 1)}`;
    list.querySelectorAll('li')[to]?.focus();
    changed();
  };
  function paint() {
    put(list, ...items.map((x, i) => {
      const li = h('li', { class: 'li-orow' + (x.ok ? '' : ' bad'), tabindex: '0', draggable: o.readOnly ? null : 'true',
        'aria-label': `${RANK[i] || 'Number ' + (i + 1)}: ${x.ok ? x.value : x.raw}${x.ok ? '' : ', ' + x.reason}. Alt and arrow keys move it.` },
      o.readOnly ? null : h('span', { class: 'li-grip', 'aria-hidden': 'true' }, icon('grip-vertical')),
      h('span', { class: 'li-rank', text: RANK[i] || String(i + 1) }),
      h('span', { class: 'mono', text: x.ok ? x.value : x.raw }),
      h('span', { class: x.ok ? 'd' : 'err', text: x.ok ? x.note || '' : x.reason }),
      o.readOnly ? null : h('button', { type: 'button', class: 'pill-x', 'aria-label': 'Remove ' + (x.value || x.raw), onclick: () => { items.splice(i, 1); paint(); changed(); } }, icon('x')));
      li.addEventListener('keydown', e => {
        if (e.altKey && e.key === 'ArrowUp') { e.preventDefault(); move(i, i - 1); }
        else if (e.altKey && e.key === 'ArrowDown') { e.preventDefault(); move(i, i + 1); }
        else if (e.key === 'Delete') { e.preventDefault(); items.splice(i, 1); paint(); changed(); }
      });
      li.addEventListener('dragstart', e => { drag = i; e.dataTransfer.effectAllowed = 'move'; li.classList.add('dragging'); });
      li.addEventListener('dragend', () => li.classList.remove('dragging'));
      li.addEventListener('dragover', e => { e.preventDefault(); });
      li.addEventListener('drop', e => { e.preventDefault(); move(drag, i); drag = -1; });
      return li;
    }));
    const bad = items.filter(x => !x.ok);
    put(msg, ...bad.slice(0, 3).map(x => h('p', { class: 'err', text: x.reason })),
      o.max && items.length > o.max ? h('p', { class: 'err', text: `At most ${o.max}; ${items.length} given.` }) : null);
    node.classList.toggle('bad', bad.length > 0);
    if (addIn) addIn.placeholder = o.max && items.length >= o.max ? 'The list is full' : (o.placeholder || placeholderOf(type, o.rule, true));
  }
  const addNow = () => {
    for (const t of split(type, addIn.value)) {
      const r = check(type, o.rule, t, opts);
      if (r.ok && items.some(x => x.ok && x.value === r.value)) { live.textContent = `${r.value} is already in the list`; continue; }
      items.push({ raw: t, ...r });
    }
    addIn.value = '';
    paint();
    changed();
  };
  addIn.addEventListener('keydown', e => { if (e.key === 'Enter' || e.key === ',') { e.preventDefault(); if (addIn.value.trim()) addNow(); } });
  addIn.addEventListener('paste', e => { const t = e.clipboardData?.getData('text') || ''; if (/[\n,;\s]/.test(t.trim())) { e.preventDefault(); addIn.value = t; addNow(); } });
  addIn.addEventListener('blur', () => { if (addIn.value.trim()) addNow(); });
  paint();
  return {
    node, input: addIn,
    get: () => items.map(x => x.ok ? x.value : x.raw),
    invalid: () => items.find(x => !x.ok)?.reason || (o.max && items.length > o.max ? `at most ${o.max} values` : ''),
    markValue(i, message) { if (items[i]) { items[i].ok = false; items[i].reason = message; paint(); } },
  };
}

// KeyValue: two columns, Add and remove; a key appears once.
export function KeyValue(o) {
  const rows = [];
  const body = h('div', { class: 'li-kv', role: 'table', 'aria-label': o.label || 'Keys and values' });
  const msg = h('div', { class: 'li-msg' });
  const node = h('div', { class: 'li' }, body,
    o.readOnly ? null : h('button', { type: 'button', class: 'btn btn-ghost btn-sm', onclick: () => { addRow('', ''); rows.at(-1).k.focus(); } }, icon('plus'), ' ' + (o.addLabel || 'Add')), msg);
  const changed = () => { verify(); o.onChange?.(); };
  function addRow(k, v) {
    const r = {};
    r.k = h('input', { type: 'text', value: k, 'aria-label': o.keyLabel || 'Key', placeholder: o.keyLabel || 'Key', class: 'input mono', disabled: o.readOnly || null, oninput: changed });
    r.v = h('input', { type: 'text', value: v, 'aria-label': o.valueLabel || 'Value', placeholder: o.valueLabel || 'Value', class: 'input mono', disabled: o.readOnly || null, oninput: changed });
    r.node = h('div', { class: 'li-kvrow', role: 'row' }, r.k, r.v,
      o.readOnly ? null : h('button', { type: 'button', class: 'pill-x', 'aria-label': 'Remove', onclick: () => { rows.splice(rows.indexOf(r), 1); r.node.remove(); changed(); } }, icon('x')));
    rows.push(r);
    body.append(r.node);
  }
  let problem = '';
  function verify() {
    const seen = new Set();
    problem = '';
    for (const r of rows) {
      const k = r.k.value.trim();
      r.k.classList.remove('invalid');
      if (!k && r.v.value.trim()) { problem = 'A value needs a key'; r.k.classList.add('invalid'); }
      else if (k && seen.has(k)) { problem = `The key ${k} appears twice`; r.k.classList.add('invalid'); }
      else if (k && o.keyRule && !o.keyRule.test(k)) { problem = `${k} is not a valid key`; r.k.classList.add('invalid'); }
      seen.add(k);
    }
    put(msg, problem ? h('p', { class: 'err', text: problem }) : '');
  }
  for (const [k, v] of Object.entries(o.value || {})) addRow(k, String(v));
  if (!rows.length && !o.readOnly) addRow('', '');
  verify();
  return {
    node,
    get: () => { const out = {}; for (const r of rows) { const k = r.k.value.trim(); if (k) out[k] = r.v.value.trim(); } return Object.keys(out).length ? out : undefined; },
    invalid: () => problem,
  };
}

if (typeof window !== 'undefined') {
  window.Testudo = window.Testudo || {};
  window.Testudo.ui = Object.assign(window.Testudo.ui || {}, { ListInput, OrderedList, KeyValue, listCheck: check, listSplit: split, countryName });
}
