// Logs: one page with a tab per category. Each category is the log of
// one kind of event; the address names the open one (#/live/logs?cat=).
'use strict';

(() => {
  const pane = document.querySelector('.pane[data-pane="logs"]');
  if (!pane) return;
  const bar = pane.querySelector('.logs-cats');
  const show = cat => {
    if (!bar.querySelector(`[data-cat="${cat}"]`)) cat = bar.querySelector('[data-cat]').dataset.cat;
    for (const b of bar.querySelectorAll('[data-cat]')) {
      b.classList.toggle('active', b.dataset.cat === cat);
      b.setAttribute('aria-selected', b.dataset.cat === cat ? 'true' : 'false');
    }
    for (const c of pane.querySelectorAll('[data-logcat]')) c.hidden = c.dataset.logcat !== cat;
  };
  bar.addEventListener('click', e => {
    const b = e.target.closest('button[data-cat]');
    if (!b) return;
    show(b.dataset.cat);
    const want = '#/live/logs?cat=' + b.dataset.cat;
    if (location.hash !== want) history.replaceState(null, '', want);
  });
  const fromHash = () => {
    if (location.hash.startsWith('#/live/logs')) show(new URLSearchParams(location.hash.split('?')[1] || '').get('cat') || '');
  };
  window.addEventListener('hashchange', fromHash);
  show('');
  fromHash();
})();
