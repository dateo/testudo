// The sign-in page works without this file; it only helps: show or hide
// the password, warn about Caps Lock, keep the button's width while it
// says what happens, and send a six-digit code as soon as it is complete
// (pasted with or without a space).
(function () {
  'use strict';
  document.addEventListener('DOMContentLoaded', () => {
    const pw = document.getElementById('password');
    const toggle = document.getElementById('pw-toggle');
    if (pw && toggle) {
      toggle.hidden = false;
      toggle.addEventListener('click', () => {
        const show = pw.type === 'password';
        pw.type = show ? 'text' : 'password';
        const label = show ? 'Hide password' : 'Show password';
        toggle.setAttribute('aria-label', label);
        toggle.title = label;
        toggle.querySelector('use')?.setAttribute('href', '/static/vendor/lucide/sprite.svg#' + (show ? 'eye-off' : 'eye'));
        pw.focus();
      });
    }
    const caps = document.getElementById('caps');
    if (pw && caps) {
      const check = e => { if (e.getModifierState) caps.hidden = !e.getModifierState('CapsLock'); };
      pw.addEventListener('keydown', check);
      pw.addEventListener('keyup', check);
      pw.addEventListener('blur', () => { caps.hidden = true; });
    }
    for (const form of document.querySelectorAll('form')) {
      form.addEventListener('submit', () => {
        const b = form.querySelector('button[type="submit"]');
        if (!b || b.disabled) return;
        b.style.minWidth = b.offsetWidth + 'px';
        b.textContent = b.dataset.busy || b.textContent;
        b.disabled = true;
      });
    }
    const code = document.getElementById('code');
    const codeForm = document.getElementById('code-form');
    if (code && codeForm) {
      code.addEventListener('input', () => {
        const digits = code.value.replace(/\D/g, '').slice(0, 6);
        code.value = digits.length > 3 ? digits.slice(0, 3) + ' ' + digits.slice(3) : digits;
        if (digits.length === 6) codeForm.requestSubmit();
      });
    }
  });
})();
