// The console's load guard (#176): the first script of the page. When one
// of the console's own scripts or stylesheets fails to load (a network
// change aborts every request in flight: net::ERR_NETWORK_CHANGED), the
// page would stay blank or half drawn. Then it reloads once; if that load
// fails too, it says so and offers a reload.
(function () {
  'use strict';
  const KEY = 'testudo.reloadedAt';
  const failed = [];
  // Load errors do not bubble; a listener on window in the capture phase
  // sees them.
  window.addEventListener('error', e => {
    const t = e.target;
    const url = t && (t.tagName === 'SCRIPT' ? t.src : t.tagName === 'LINK' && t.rel === 'stylesheet' ? t.href : '');
    if (url && new URL(url, location.href).origin === location.origin) failed.push(new URL(url).pathname);
  }, true);
  const store = {
    get() { try { return Number(sessionStorage.getItem(KEY)) || 0; } catch { return 0; } },
    set(v) { try { if (v) sessionStorage.setItem(KEY, String(v)); else sessionStorage.removeItem(KEY); } catch { /* private mode */ } },
  };
  window.addEventListener('load', () => {
    if (!failed.length) {
      store.set(0);
      return;
    }
    window.Testudo = window.Testudo || {};
    window.Testudo.loadFailed = failed.slice();
    // One reload a minute: a second failure right after is shown, not
    // looped.
    if (Date.now() - store.get() > 60_000) {
      store.set(Date.now());
      location.reload();
      return;
    }
    const box = document.createElement('div');
    box.setAttribute('role', 'alert');
    box.className = 'load-failed';
    Object.assign(box.style, {
      position: 'fixed', inset: '16px 16px auto 16px', zIndex: '2147483647', padding: '12px 16px',
      background: '#fff4e5', color: '#1f2328', border: '1px solid #d97706', borderRadius: '8px',
      font: '14px/1.4 system-ui, sans-serif', display: 'flex', gap: '12px', alignItems: 'center',
    });
    const text = document.createElement('span');
    text.textContent = `The console did not load completely (${failed.length} ${failed.length === 1 ? 'file' : 'files'}, for example ${failed[0]}). Check the connection and reload.`;
    const btn = document.createElement('button');
    btn.type = 'button';
    btn.textContent = 'Reload';
    btn.addEventListener('click', () => { store.set(0); location.reload(); });
    box.append(text, btn);
    document.body.append(box);
  });
})();
