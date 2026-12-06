// Logs: one page with a tab per category. Each category is the log of
// one kind of event; the address names the open one (#/live/logs?cat=).
'use strict';

(() => {
  const pane = document.querySelector('.pane[data-pane="logs"]');
  if (!pane) return;
  const bar = pane.querySelector('.logs-cats');
  const show = cat => {
    // A hidden tab (the audit log for whoever may not read it) is not shown.
    if (!bar.querySelector(`[data-cat="${cat}"]:not([hidden])`)) cat = bar.querySelector('[data-cat]').dataset.cat;
    for (const b of bar.querySelectorAll('[data-cat]')) {
      b.classList.toggle('active', b.dataset.cat === cat);
      b.setAttribute('aria-selected', b.dataset.cat === cat ? 'true' : 'false');
    }
    for (const c of pane.querySelectorAll('[data-logcat]')) c.hidden = c.dataset.logcat !== cat;
    if (cat === 'history') history();
  };

  // Search history: the log store (ADR 0011) by category, over a range,
  // with the table's terms asked of the server, and the records over time.
  let built = false;
  const COLS = {
    traffic: [['action', 'Action'], ['src', 'Source', 'address'], ['sport', 'Port', 'port'], ['dst', 'Destination', 'address'], ['dport', 'Port', 'port'],
      ['proto', 'Proto'], ['rule', 'Rule'], ['in_iface', 'In']],
    threat: [['severity', 'Severity'], ['src', 'Source', 'address'], ['dst', 'Destination', 'address'], ['dport', 'Port', 'port'], ['message', 'Signature']],
    alert: [['severity', 'Severity'], ['source', 'From'], ['message', 'Alert']],
    system: [['source', 'From'], ['message', 'Line']],
    audit: [['source', 'From'], ['action', 'Result'], ['message', 'What']],
    netdev: [['source', 'Device'], ['action', 'What'], ['message', 'Detail']],
    identity: [['action', 'What'], ['src', 'Address', 'address'], ['message', 'Who'], ['source', 'Known from']],
    nac: [['action', 'Answer'], ['src', 'Endpoint'], ['in_iface', 'Where'], ['rule', 'Policy'], ['message', 'Why']],
  };
  const BY = { traffic: 'action', threat: 'severity', alert: 'severity', system: 'source', audit: 'source', netdev: 'source', identity: 'action', nac: 'action' };
  function history() {
    if (built) return;
    built = true;
    const card = pane.querySelector('[data-logcat="history"]');
    const range = Charts.range('logs');
    const cat = document.createElement('select');
    cat.setAttribute('aria-label', 'Category');
    // Who signed in and who changed what only for whoever may read it.
    const noAudit = document.documentElement.hasAttribute('data-no-audit');
    for (const [v, t] of [['traffic', 'Traffic'], ['threat', 'Threats'], ['alert', 'Alerts'], ['system', 'System'], ['audit', 'Configuration & audit'], ['netdev', 'Network devices'], ['identity', 'Signed-in addresses'], ['nac', 'Network access']]) {
      if (noAudit && (v === 'audit' || v === 'identity')) continue;
      const o = document.createElement('option');
      o.value = v;
      o.textContent = t;
      cat.append(o);
    }
    const head = document.createElement('div');
    head.className = 'card-head';
    const title = document.createElement('h2');
    title.textContent = 'Stored logs';
    const tools = document.createElement('div');
    tools.className = 'card-tools';
    tools.append(cat, Charts.picker(range));
    head.append(title, tools);
    const chart = Charts.panel({ title: 'Records over time', unit: 'per second' });
    const tableHost = document.createElement('div');
    card.append(head, chart.el, tableHost);
    let terms = '';
    const span = () => { const to = Date.now(); return [to - range.span, to]; };
    Charts.timeseries(chart, { range, height: 120, stacked: true, fmt: v => (v >= 10 ? Math.round(v) : v.toFixed(2)) + ' /s',
      fetch: (from, to, step) => Charts.logLines(cat.value, terms, BY[cat.value])(from, to, step) });
    const ask = async q => {
      const [from, to] = span();
      const r = await fetch(`/api/v1/logs?category=${cat.value}&from=${from}&to=${to}&limit=1000&q=${encodeURIComponent(q || '')}`, { credentials: 'same-origin' });
      const b = await r.json().catch(() => ({}));
      if (!r.ok) throw new Error(b.message || 'HTTP ' + r.status);
      return { rows: b.records || [], total: (b.records || []).length + (b.next ? 1 : 0) };
    };
    const build = async () => {
      const cols = [{ key: 'time', label: 'Time', type: 'time' }, ...COLS[cat.value].map(([key, label, type]) => ({ key, label, ...(type ? { type } : {}) }))];
      const t = dataTable({ id: 'log-history-' + cat.value, rowKey: r => r.id, sort: [{ id: 'time', desc: true }], columns: cols,
        empty: { key: 'logs.stored' },
        remote: async q => {
          terms = q;
          chart.reload?.();
          try { return await ask(q); } catch (e) { Feedback.error('The stored logs could not be searched: ' + e.message); return null; }
        } });
      tableHost.replaceChildren(t.el);
      t.loading();
      try {
        const res = await ask(terms);
        t.set(res.rows, res.total);
      } catch (e) { t.error('The stored logs could not be read: ' + e.message, build); }
    };
    cat.onchange = () => { terms = ''; build(); chart.reload?.(); };
    range.on(() => build());
    build();
  }
  bar.addEventListener('click', e => {
    const b = e.target.closest('button[data-cat]');
    if (!b) return;
    show(b.dataset.cat);
    const want = '#/live/logs?cat=' + b.dataset.cat;
    if (location.hash !== want) window.history.replaceState(null, '', want);
  });
  const fromHash = () => {
    if (location.hash.startsWith('#/live/logs')) show(new URLSearchParams(location.hash.split('?')[1] || '').get('cat') || '');
  };
  window.addEventListener('hashchange', fromHash);
  show('');
  fromHash();
})();
