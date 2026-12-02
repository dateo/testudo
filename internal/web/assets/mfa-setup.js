// The page of a session that has to set up its second factor before the
// console opens (internal/web/mfa.go): make a secret, show it as a QR code
// and as text, and confirm it with the first code from the app. The secret
// stays with the session until the code confirms it; nothing here is sent
// anywhere else.
(function () {
  'use strict';
  const post = (path, body) => fetch(path, {
    method: 'POST', credentials: 'same-origin',
    headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body || {}),
  });
  const say = msg => {
    const box = document.getElementById('mfa-error');
    box.replaceChildren();
    if (!msg) { box.hidden = true; return; }
    const banner = document.createElement('div');
    banner.className = 'banner banner-danger';
    banner.setAttribute('role', 'alert');
    banner.textContent = msg;
    box.append(banner);
    box.hidden = false;
  };
  // busy says what happens on a button; login.js does so on every form's
  // submit too, so the idle text comes from the button itself.
  const busy = (b, on) => {
    if (on) { b.style.minWidth = b.offsetWidth + 'px'; b.textContent = b.dataset.busy || b.textContent; }
    else b.textContent = b.dataset.idle || b.textContent;
    b.disabled = on;
  };
  const qr = (el, text) => new Promise(resolve => {
    const draw = () => {
      try {
        window.qrcode.stringToBytes = window.qrcode.stringToBytesFuncs['UTF-8'];
        const q = window.qrcode(0, 'M');
        q.addData(text, 'Byte');
        q.make();
        el.innerHTML = q.createSvgTag({ cellSize: 4, margin: 4, scalable: true });
        const svg = el.querySelector('svg');
        if (svg) {
          svg.setAttribute('width', 200);
          svg.setAttribute('height', 200);
          svg.setAttribute('role', 'img');
          svg.setAttribute('aria-label', 'QR code to scan with the authenticator app');
        }
      } catch (_) { el.textContent = 'The QR code cannot be drawn: type the text below into the app.'; }
      resolve();
    };
    if (window.qrcode) { draw(); return; }
    const s = document.createElement('script');
    s.src = '/static/vendor/qrcode.js';
    s.onload = draw;
    s.onerror = () => { el.textContent = 'The QR code cannot be drawn: type the text below into the app.'; resolve(); };
    document.head.append(s);
  });

  document.addEventListener('DOMContentLoaded', () => {
    const start = document.getElementById('mfa-start');
    const form = document.getElementById('mfa-form');
    const code = document.getElementById('mfa-code');
    if (!start || !form) return;
    start.addEventListener('click', async () => {
      say('');
      busy(start, true);
      const res = await post('/api/me/totp/enroll').catch(() => null);
      if (!res || !res.ok) {
        busy(start, false);
        say(res ? (await res.text()).trim() : 'The node cannot be reached. Try again.');
        return;
      }
      const { otpauth } = await res.json();
      const secret = new URL(otpauth).searchParams.get('secret') || '';
      document.getElementById('mfa-uri').textContent = secret.replace(/(.{4})/g, '$1 ').trim();
      await qr(document.getElementById('mfa-qr'), otpauth);
      document.getElementById('mfa-start-box').hidden = true;
      form.hidden = false;
      code.focus();
    });
    form.addEventListener('submit', async e => {
      e.preventDefault();
      say('');
      const b = form.querySelector('button[type="submit"]');
      busy(b, true);
      const res = await post('/api/me/totp/confirm', { code: code.value.replace(/\s/g, '') }).catch(() => null);
      if (res && res.ok) { location.replace('/'); return; }
      busy(b, false);
      say(res ? (await res.text()).trim() : 'The node cannot be reached. Try again.');
      code.select();
    });
    document.getElementById('mfa-signout')?.addEventListener('click', async () => {
      const res = await fetch('/api/logout', { method: 'POST', credentials: 'same-origin' }).catch(() => null);
      const to = res && res.headers.get('Content-Type')?.includes('json') ? (await res.json()).logout_url : '';
      location.replace(to || '/login');
    });
  });
})();
