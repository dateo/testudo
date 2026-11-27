// PreviewCard (docs/development/design-system/components/PreviewCard,
// ADR 0032 E8): what an external data object is before it is used. Any
// element with data-extkey gets the card: 300 ms after the pointer rests
// on it, at once on keyboard focus; Enter opens the object's page, Escape
// closes the card. One card at a time; the data comes from
// /api/v1/extdata/{key}/preview and is kept a minute.
(function () {
  'use strict';
  const mk = (tag, cls, text) => { const n = document.createElement(tag); if (cls) n.className = cls; if (text != null) n.textContent = text; return n; };
  const icon = name => {
    const s = document.createElementNS('http://www.w3.org/2000/svg', 'svg');
    s.setAttribute('class', 'i'); s.setAttribute('aria-hidden', 'true');
    const u = document.createElementNS('http://www.w3.org/2000/svg', 'use');
    u.setAttribute('href', '/static/vendor/lucide/sprite.svg#' + name);
    s.append(u);
    return s;
  };
  const KIND = { threat_list: 'Threat list', service_ranges: 'Service ranges', reference: 'Reference data', operator_list: 'Operator list',
    ips_source: 'IPS rule source', region: 'Region', category: 'Category', country: 'Country', network: 'Network' };
  const n = v => (v || 0).toLocaleString('en');
  const big = v => v >= 1e6 ? (v / 1e6).toFixed(v >= 1e7 ? 0 : 1) + ' M' : v >= 1e4 ? Math.round(v / 1e3) + ' k' : n(v);
  const ago = t => {
    if (!t) return '';
    const s = (Date.now() - new Date(t)) / 1000;
    return s < 3600 ? Math.max(1, Math.round(s / 60)) + ' min ago' : s < 86400 ? Math.round(s / 3600) + ' h ago' : Math.round(s / 86400) + ' days ago';
  };
  const cache = new Map(); // key -> {at, data | error}
  let card = null, owner = null, openTimer = 0, closeTimer = 0, seq = 0;

  async function load(key) {
    const c = cache.get(key);
    if (c && Date.now() - c.at < 60000) return c;
    const r = await fetch('/api/v1/extdata/' + encodeURIComponent(key) + '/preview', { credentials: 'same-origin' });
    const body = await r.json().catch(() => null);
    const v = { at: Date.now(), status: r.status, data: r.ok ? body : null, message: body?.message };
    cache.set(key, v);
    return v;
  }

  function row(label, value) {
    const r = mk('div', 'pc-row');
    r.append(mk('span', 'pc-label', label), typeof value === 'string' ? mk('span', 'pc-value', value) : value);
    return r;
  }

  function contents(p) {
    if (p.kind === 'country' || p.kind === 'network' || p.kind === 'region') {
      if (!p.v4 && !p.v6_48) return 'nothing yet';
      return `≈ ${big(p.v4)} IPv4` + (p.v6_48 ? ` · ${big(p.v6_48)} IPv6 /48` : '');
    }
    const t = Object.entries(p.types || {}).map(([k, v]) => `${n(v)} ${{ net: 'networks', domain: 'names', url: 'URLs', sha256: 'file hashes', rule: 'rules', country: 'countries' }[k] || k}`);
    return t.length ? t.join(' · ') : (p.entries ? n(p.entries) + ' entries' : 'nothing yet');
  }

  function render(key, v, label) {
    const box = mk('div', 'pc-body');
    const head = mk('div', 'pc-head');
    // A country's pill knows its name in words; the key only its code.
    head.append(mk('div', 'pc-title', (v?.data?.kind === 'country' || !v?.data) && label ? label : v?.data?.name || label || key));
    box.append(head);
    if (!v) { box.append(window.Feedback ? Feedback.skeleton(3) : mk('div')); return box; }
    if (v.status === 403) { box.append(mk('p', 'pc-muted', 'Needs firewall.extdata:view to show what this is.')); return box; }
    if (!v.data) {
      const p = mk('p', 'pc-muted', 'Could not be read. ');
      const a = mk('a', '', 'Try again'); a.href = '#'; a.addEventListener('click', e => { e.preventDefault(); cache.delete(key); show(owner, true); });
      p.append(a); box.append(p); return box;
    }
    const p = v.data;
    head.append(mk('div', 'pc-sub', [KIND[p.kind] || p.kind, p.publisher, p.licence].filter(Boolean).join(' · ')));
    box.append(row('Contains', contents(p)));
    if (p.kind !== 'country' && p.kind !== 'network' && p.kind !== 'region' && p.kind !== 'category') {
      box.append(row('Updated', p.updated ? ago(p.updated) + (p.interval ? ' · every ' + p.interval.replace(/0s$/, '').replace(/0m$/, '') : '') : 'not yet updated'));
    }
    if (p.confidence) box.append(row('Confidence', p.confidence + ' %'));
    if (p.hosting_share) box.append(row('Hosting and cloud', p.hosting_share.toFixed(0) + ' %'));
    if (p.biggest_as) box.append(row('Biggest network', `AS ${p.biggest_as.asn}${p.biggest_as.org ? ' ' + p.biggest_as.org : ''}`));
    const today = (p.blocked_today || 0) + (p.allowed_today || 0) + (p.dns_blocked_today || 0);
    box.append(row('Matches today', today ? [p.blocked_today && n(p.blocked_today) + ' blocked', p.allowed_today && n(p.allowed_today) + ' allowed',
      p.dns_blocked_today && n(p.dns_blocked_today) + ' refused by DNS'].filter(Boolean).join(' · ') : 'no matches today'));
    box.append(row('Used by', p.used_by ? (p.used_by_names || []).join(', ') + (p.used_by > (p.used_by_names || []).length ? ` and ${p.used_by - p.used_by_names.length} more` : '') : 'not used'));
    if (p.warning) {
      const w = mk('div', 'pc-warning');
      w.append(icon('triangle-alert'), mk('span', '', p.warning_text));
      box.append(w);
    }
    if (p.attribution) box.append(mk('p', 'pc-attr', p.attribution));
    const open = mk('a', 'pc-open', 'Open details');
    open.href = '#/data/' + encodeURIComponent(key);
    box.append(open);
    return box;
  }

  function place(target) {
    const r = target.getBoundingClientRect();
    const w = card.offsetWidth, h = card.offsetHeight;
    // In a picker, beside the highlighted option; elsewhere below the pill.
    const beside = target.closest('[role="listbox"], .picker');
    let x = beside ? beside.getBoundingClientRect().right + 8 : r.left;
    let y = beside ? r.top : r.bottom + 6;
    if (x + w > innerWidth - 8) x = beside ? beside.getBoundingClientRect().left - w - 8 : innerWidth - w - 8;
    if (y + h > innerHeight - 8) y = Math.max(8, (beside ? innerHeight : r.top) - h - 6);
    card.style.left = Math.max(8, x) + 'px';
    card.style.top = Math.max(8, y) + 'px';
  }

  const labelOf = t => (t.dataset.extlabel || t.querySelector('.t')?.textContent || t.textContent).trim();

  async function show(target, now) {
    const key = target.dataset.extkey;
    if (!key) return;
    owner = target;
    const my = ++seq;
    if (!card) {
      card = mk('div', 'preview-card');
      card.id = 'preview-card';
      card.setAttribute('role', 'tooltip');
      card.addEventListener('pointerenter', () => clearTimeout(closeTimer));
      card.addEventListener('pointerleave', () => hideSoon());
      document.body.append(card);
    }
    target.setAttribute('aria-describedby', card.id);
    const cached = cache.get(key);
    card.replaceChildren(render(key, cached && Date.now() - cached.at < 60000 ? cached : null, labelOf(target)));
    card.hidden = false;
    place(target);
    if (!cached || Date.now() - cached.at >= 60000 || now) {
      const v = await load(key);
      if (my !== seq || owner !== target) return;
      card.replaceChildren(render(key, v, labelOf(target)));
      place(target);
    }
  }

  function hide() {
    clearTimeout(openTimer); clearTimeout(closeTimer);
    if (owner) owner.removeAttribute('aria-describedby');
    owner = null; seq++;
    if (card) card.hidden = true;
  }
  function hideSoon() { clearTimeout(closeTimer); closeTimer = setTimeout(hide, 200); }

  const pillOf = e => e.target instanceof Element ? e.target.closest('[data-extkey]') : null;
  document.addEventListener('pointerover', e => {
    const t = pillOf(e);
    if (!t || e.buttons) return; // not while dragging or selecting
    clearTimeout(closeTimer);
    if (t === owner) return;
    clearTimeout(openTimer);
    openTimer = setTimeout(() => show(t), 300);
  });
  document.addEventListener('pointerout', e => {
    const t = pillOf(e);
    if (!t) return;
    clearTimeout(openTimer);
    if (t === owner) hideSoon();
  });
  document.addEventListener('focusin', e => { const t = pillOf(e); if (t) { clearTimeout(closeTimer); show(t); } });
  document.addEventListener('focusout', e => { if (pillOf(e) === owner) hideSoon(); });
  document.addEventListener('keydown', e => {
    if (e.key === 'Escape' && owner) { hide(); return; }
    // Enter on a focused pill opens its page, card open or not.
    const t = document.activeElement instanceof Element ? document.activeElement.closest('[data-extkey]') : null;
    if (e.key === 'Enter' && t && t === document.activeElement) {
      e.preventDefault();
      e.stopPropagation();
      hide();
      location.hash = '#/data/' + encodeURIComponent(t.dataset.extkey);
    }
  }, true);
  addEventListener('hashchange', hide);

  // Attribution (ADR 0032, E11): every element with data-ext-attr says
  // which reference sources the countries and networks beside it come
  // from, and leads to the About page of the sources.
  let attribution = null;
  async function attribute() {
    const hosts = document.querySelectorAll('[data-ext-attr]');
    if (!hosts.length) return;
    attribution ||= fetch('/api/v1/extdata/attribution', { credentials: 'same-origin' }).then(r => r.ok ? r.json() : null).catch(() => null);
    const a = await attribution;
    const refs = (a?.reference || []).map(r => r.attribution || r.name);
    for (const h of hosts) {
      const link = mk('a', '', 'About the sources');
      link.href = '#/data/about';
      h.replaceChildren(icon('globe'), mk('span', '', ' Countries and networks: ' + (refs.length ? [...new Set(refs)].join(' · ') : 'no reference data on this node') + ' · '), link);
    }
  }
  if (document.readyState === 'loading') document.addEventListener('DOMContentLoaded', attribute); else attribute();

  // A pill of a data object, for any page: kind icon and name.
  window.PreviewCard = {
    pill(key, label) {
      const p = mk('span', 'pill pill-ext');
      p.dataset.extkey = key;
      p.tabIndex = 0;
      const k = key.split(':')[0];
      p.append(icon({ country: 'globe', region: 'globe', as: 'network', category: 'shield-alert', source: 'shield-alert', list: 'list-filter', ips: 'shield' }[k] || 'hash'), mk('span', '', label || key));
      return p;
    },
    hide,
    // follow shows the card of a highlighted option at once (pickers).
    follow(el) { clearTimeout(openTimer); clearTimeout(closeTimer); if (el !== owner) show(el); },
  };
})();
