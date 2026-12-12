// A console session of an access grant through the managed remote
// gateway, and the player of the grant's recordings
// (docs/decisions/0046-managed-guacd.md). /console/session?grant=<id>
// opens the session; &play=1 plays the recordings instead. The server
// decides everything: which host, which login, the key; the page only
// draws the screen and sends the input.
(function () {
  'use strict';
  const $ = id => document.getElementById(id);
  const q = new URLSearchParams(location.search);
  const grant = q.get('grant') || '';
  const box = $('session-display');

  function state(text, bad) {
    const el = $('session-state');
    el.textContent = text;
    el.classList.toggle('bad', !!bad);
  }
  function notice(title, text) {
    box.hidden = true;
    $('session-prompt').hidden = true;
    $('session-player').hidden = true;
    $('session-notice-title').textContent = title;
    $('session-notice-text').textContent = text || '';
    $('session-notice').hidden = false;
  }
  const debounce = (fn, ms) => { let t; return (...a) => { clearTimeout(t); t = setTimeout(() => fn(...a), ms); }; };
  const clock = s => { s = Math.max(0, Math.round(s)); const h = Math.floor(s / 3600), m = Math.floor(s % 3600 / 60), r = s % 60;
    return (h ? h + ':' + String(m).padStart(2, '0') : m) + ':' + String(r).padStart(2, '0'); };

  if (!/^[a-z0-9-]{8,64}$/.test(grant) || typeof Guacamole === 'undefined') {
    notice('No session', 'The address names no grant.');
    $('session-clip').hidden = $('session-close').hidden = true;
    return;
  }
  $('session-name').textContent = grant.replace(/^grant-/, 'grant ');
  if (q.has('play')) { player(); return; }
  session();

  // The grant's remaining time, from the caller's own grants.
  function remaining(onEnd) {
    fetch('/api/v1/me/access/grants', { credentials: 'same-origin' }).then(r => r.ok ? r.json() : null).then(d => {
      const list = Array.isArray(d) ? d : (d && (d.grants || d.items)) || [];
      const g = list.find(x => x.id === grant);
      if (!g || !g.ends_at) return;
      if (g.resource_name) $('session-name').textContent = g.resource_name;
      const ends = Date.parse(g.ends_at), starts = Date.parse(g.starts_at || g.decided_at || g.requested_at) || Date.now();
      const el = $('session-time');
      el.hidden = false;
      const tick = () => {
        const left = (ends - Date.now()) / 1000, span = Math.max(1, (ends - starts) / 1000);
        $('session-time-label').textContent = left > 0 ? clock(left) + ' left' : 'grant ended';
        $('session-time-fill').style.width = Math.max(0, Math.min(100, left / span * 100)) + '%';
        el.classList.toggle('warn', left <= 300 && left > 60);
        el.classList.toggle('bad', left <= 60);
        if (left <= 0) { clearInterval(timer); onEnd(); }
      };
      const timer = setInterval(tick, 1000);
      tick();
    }).catch(() => { /* the bar is a convenience; the server ends the session */ });
  }

  // Why a session ended, from the Guacamole status the server sent.
  function why(status) {
    const msg = (status && status.message) || '';
    switch (status && status.code) {
      case 0x0208: return ['Closed for inactivity', msg];
      case 0x0303: return ['Not allowed', msg];
      case 0x031D: return ['Too many sessions', msg];
      case 0x0207: return ['The gateway does not answer', msg];
      default: return ['Session closed', msg];
    }
  }

  function session() {
    const tunnel = new Guacamole.WebSocketTunnel('/api/pam/sessions/' + encodeURIComponent(grant) + '/tunnel');
    const client = new Guacamole.Client(tunnel);
    const display = client.getDisplay();
    box.appendChild(display.getElement());
    let ended = false;
    const end = (title, text) => {
      if (ended) return;
      ended = true;
      try { client.disconnect(); } catch { /* closed already */ }
      state(title, true);
      notice(title, text);
    };

    const fit = () => {
      const w = display.getWidth(), h = display.getHeight();
      if (!w || !h) return;
      display.scale(Math.min(1, box.clientWidth / w, box.clientHeight / h));
    };
    display.onresize = fit;
    window.addEventListener('resize', debounce(() => { client.sendSize(box.clientWidth, box.clientHeight); fit(); }, 250));

    client.onstatechange = s => {
      if (s === 3) { state('connected'); box.focus(); }
      else if (s === 1 || s === 2) state('connecting…');
      else if (s === 5) end('Session closed', 'The session has ended.');
    };
    client.onerror = st => end(...why(st));
    tunnel.onerror = st => end(...why(st));

    // Clipboard both ways: the remote side's text lands in the panel (and
    // the browser's clipboard where it lets the page write it); text typed
    // or pasted into the panel goes to the remote side.
    const clipText = $('session-clip-text');
    client.onclipboard = (stream, mimetype) => {
      if (!/^text\//.test(mimetype)) return;
      const reader = new Guacamole.StringReader(stream);
      let data = '';
      reader.ontext = t => { data += t; };
      reader.onend = () => {
        clipText.value = data;
        if (navigator.clipboard && window.isSecureContext) navigator.clipboard.writeText(data).catch(() => {});
      };
    };
    clipText.addEventListener('input', debounce(() => {
      const w = new Guacamole.StringWriter(client.createClipboardStream('text/plain'));
      w.sendText(clipText.value);
      w.sendEnd();
    }, 300));
    $('session-clip').addEventListener('click', e => {
      const panel = $('session-clipboard');
      panel.hidden = !panel.hidden;
      e.currentTarget.setAttribute('aria-expanded', String(!panel.hidden));
      (panel.hidden ? box : clipText).focus();
    });

    // What guacd asks the person (RDP's password): sent as argument
    // streams, never stored.
    client.onrequired = params => {
      const form = $('session-prompt'), fields = $('session-prompt-fields');
      fields.replaceChildren(...params.map((p, i) => {
        const l = document.createElement('label');
        const input = document.createElement('input');
        input.name = p;
        input.type = /password|passphrase/.test(p) ? 'password' : 'text';
        input.autocomplete = input.type === 'password' ? 'current-password' : 'username';
        l.append(p.replace(/-/g, ' '), input);
        if (i === 0) setTimeout(() => input.focus());
        return l;
      }));
      form.hidden = false;
      form.onsubmit = e => {
        e.preventDefault();
        for (const input of fields.querySelectorAll('input')) {
          const w = new Guacamole.StringWriter(client.createArgumentValueStream('text/plain', input.name));
          w.sendText(input.value);
          w.sendEnd();
          input.value = '';
        }
        form.hidden = true;
        box.focus();
      };
    };

    // Input: the mouse on the screen, the keyboard while the screen has
    // the focus (the clipboard panel and the prompt keep their keys).
    const mouse = new Guacamole.Mouse(display.getElement());
    mouse.onEach(['mousedown', 'mouseup', 'mousemove'], e => client.sendMouseState(e.state, true));
    box.addEventListener('mousedown', () => box.focus());
    const keyboard = new Guacamole.Keyboard(box);
    keyboard.onkeydown = k => { client.sendKeyEvent(1, k); return false; };
    keyboard.onkeyup = k => client.sendKeyEvent(0, k);
    box.addEventListener('blur', () => keyboard.reset());

    $('session-close').addEventListener('click', () => end('Disconnected', 'You closed the session; the grant stays in force until it ends.'));
    window.addEventListener('pagehide', () => client.disconnect());
    remaining(() => end('The grant ended', 'Its time is over; the session was closed.'));

    const p = new URLSearchParams({ width: box.clientWidth, height: box.clientHeight, dpi: Math.round(96 * (window.devicePixelRatio || 1)) });
    try { p.set('timezone', Intl.DateTimeFormat().resolvedOptions().timeZone); } catch { /* none */ }
    for (const t of Guacamole.AudioPlayer.getSupportedTypes()) p.append('audio', t);
    client.connect(p.toString());
  }

  // The grant's recordings: graphical ones played here, typescripts
  // (text) downloaded.
  function player() {
    $('session-clip').hidden = $('session-close').hidden = true;
    box.hidden = true;
    $('session-player').hidden = false;
    state('recordings');
    const base = '/api/pam/sessions/' + encodeURIComponent(grant) + '/recordings';
    const select = $('session-recordings'), stage = $('session-playback');
    let rec = null;
    fetch(base, { credentials: 'same-origin' }).then(r => {
      if (!r.ok) throw new Error(r.status === 403 ? 'You may not view the recordings of access.' : 'The recordings cannot be listed (' + r.status + ').');
      return r.json();
    }).then(list => {
      if (!list.length) { notice('No recordings', 'This grant has no recorded sessions, or they are past the gateway\'s retention.'); return; }
      select.replaceChildren(...list.map(x => {
        const o = document.createElement('option');
        o.value = x.name;
        o.dataset.kind = x.kind;
        o.textContent = new Date(x.modified).toLocaleString() + ' · ' + (x.kind === 'typescript' ? 'typescript' : 'screen') + ' · ' + Math.ceil(x.size / 1024) + ' KiB';
        return o;
      }));
      select.onchange = load;
      load();
    }).catch(e => notice('No recordings', e.message));

    function load() {
      const o = select.selectedOptions[0];
      if (!o) return;
      $('session-download').href = base + '?name=' + encodeURIComponent(o.value);
      if (rec) { rec.pause(); rec = null; }
      stage.replaceChildren();
      const graphical = o.dataset.kind !== 'typescript';
      $('session-play').disabled = $('session-seek').disabled = !graphical;
      if (!graphical) { state('typescript: download it to read it'); return; }
      state('loading…');
      fetch(base + '?name=' + encodeURIComponent(o.value), { credentials: 'same-origin' }).then(r => r.blob()).then(blob => {
        rec = new Guacamole.SessionRecording(blob);
        const d = rec.getDisplay();
        stage.appendChild(d.getElement());
        const fit = () => { if (d.getWidth()) d.scale(Math.min(1, stage.clientWidth / d.getWidth(), stage.clientHeight / d.getHeight())); };
        d.onresize = fit;
        window.addEventListener('resize', fit);
        const seek = $('session-seek');
        const pos = ms => { $('session-position').textContent = clock(ms / 1000) + ' / ' + clock(rec.getDuration() / 1000); };
        rec.onload = () => { seek.max = rec.getDuration(); pos(0); state('ready'); };
        rec.onprogress = () => { seek.max = rec.getDuration(); };
        rec.onseek = ms => { seek.value = ms; pos(ms); };
        rec.onplay = () => { $('session-play').textContent = 'Pause'; state('playing'); };
        rec.onpause = () => { $('session-play').textContent = 'Play'; state('paused'); };
        rec.onerror = msg => state('cannot play: ' + msg, true);
        seek.oninput = () => rec.seek(Number(seek.value));
        $('session-play').onclick = () => (rec.isPlaying() ? rec.pause() : rec.play());
        rec.connect();
      }).catch(e => state('cannot load: ' + e.message, true));
    }
  }
})();
