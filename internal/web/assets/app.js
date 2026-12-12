// Testudo web UI - single-page app with full feature parity to the TUI.
// All mutations POST JSON to /api/<feature>/<verb>; the snapshot endpoint
// returns the unified state that drives every read view.
(function () {
  'use strict';

  // ---- Tab switching ----
  const tabs = document.querySelectorAll('.nav-item[data-tab]');
  const panes = document.querySelectorAll('.pane');
  const viewTitle = document.getElementById('view-title');
  // showPane shows one view. Its sidebar entry is the section it belongs
  // to: some views are tabs of another entry (Top talkers of Traffic);
  // config.js says which (window.sectionOf).
  function showPane(target) {
    const entry = window.sectionOf ? window.sectionOf(target) : target;
    let btn = null;
    tabs.forEach(b => {
      const on = b.dataset.tab === entry;
      if (on) btn = b;
      b.classList.toggle('active', on);
      // aria-current marks the active nav item for assistive tech.
      if (on) b.setAttribute('aria-current', 'page');
      else b.removeAttribute('aria-current');
    });
    panes.forEach(p => p.classList.toggle('active', p.dataset.pane === target));
    // Reflect the active view in the content topbar (label = nav text).
    // A view without an entry of its own (Sites) is named by its pane.
    const paneEl = [...panes].find(p => p.dataset.pane === target);
    if (viewTitle) viewTitle.textContent = btn ? btn.textContent.trim() : (paneEl?.getAttribute('aria-label') || viewTitle.textContent);
    // On the mobile drawer, picking a destination closes the nav.
    closeNav();
    // History is opt-in: its query is not part of the live stream.
    // Load it lazily when the tab is shown.
    if (target === 'history') loadHistory();
    // The access log is on Logs, the rest on Access.
    if (target === 'access' || target === 'logs') loadAccess();
    // Hidden panes are not rendered on a push; paint this one now from
    // the last snapshot instead of waiting for the next one.
    renderActive();
    document.dispatchEvent(new CustomEvent('testudo:pane', { detail: target }));
  }
  window.showPane = showPane;
  // Entries are links: a plain click switches the view in place; Ctrl,
  // Shift or Cmd leave it to the browser, which opens the address in a new
  // tab or window (the other handlers on the entry do not run then).
  tabs.forEach(a => a.addEventListener('click', e => {
    if (e.ctrlKey || e.metaKey || e.shiftKey || e.altKey || e.button !== 0) { e.stopImmediatePropagation(); return; }
    e.preventDefault();
    showPane(a.dataset.tab);
  }));

  // ---- Mobile nav drawer (sidebar collapses below 1080px) ----
  const navToggle = document.getElementById('nav-toggle');
  const scrim = document.getElementById('scrim');
  function closeNav() {
    document.body.classList.remove('nav-open');
    if (navToggle) navToggle.setAttribute('aria-expanded', 'false');
  }
  if (navToggle) {
    navToggle.addEventListener('click', () => {
      const open = document.body.classList.toggle('nav-open');
      navToggle.setAttribute('aria-expanded', open ? 'true' : 'false');
    });
  }
  if (scrim) scrim.addEventListener('click', closeNav);
  document.addEventListener('keydown', (e) => { if (e.key === 'Escape') closeNav(); });

  // toLogin goes to the sign-in page when the session ended, and keeps the
  // address the admin was on: the console reopens it after sign-in.
  window.toLogin = () => {
    try { sessionStorage.setItem('testudo.return', location.hash); } catch { /* storage off */ }
    window.location.href = '/login?reason=expired';
  };

  // ---- Toast ----
  // A note leaves by itself; an error stays until dismissed (feedback.js).
  function showToast(msg, isErr) {
    if (isErr) Feedback.error(msg);
    else Feedback.ok(msg);
  }

  // ---- API helpers ----
  // Every request times out: a hung connection must not wedge refresh()
  // (it skips while a fetch is in flight) and freeze the console.
  const API_TIMEOUT_MS = 15000;
  async function api(path, method, body) {
    const init = { method: method || 'GET', signal: AbortSignal.timeout(API_TIMEOUT_MS) };
    if (body !== undefined) {
      init.headers = { 'Content-Type': 'application/json' };
      init.body = JSON.stringify(body);
    }
    const res = await fetch(path, init);
    if (res.status === 401) {
      window.toLogin();
      return null;
    }
    if (!res.ok) {
      let text = await res.text();
      // The app's routes answer a Problem: {"error": …, "message": …}.
      try { const p = JSON.parse(text); if (p && typeof p.message === 'string') text = p.message; } catch (_) { /* plain text */ }
      throw new Error(text || (res.status + ' ' + res.statusText));
    }
    if (res.status === 204) return null;
    return res.json();
  }
  async function post(path, body) {
    try {
      const r = await api(path, 'POST', body || {});
      return r;
    } catch (e) {
      showToast(String(e.message || e), true);
      throw e;
    }
  }

  // ---- Action dispatcher (single delegated listener) ----
  document.addEventListener('click', async (ev) => {
    const btn = ev.target.closest('[data-action]');
    if (!btn) return;
    const action = btn.dataset.action;
    try {
      await handleAction(action, btn);
      refresh();
    } catch (_) { /* showToast already happened */ }
  });

  async function handleAction(action, btn) {
    switch (action) {
      case 'capture-start': {
        const raw = document.getElementById('capture-ifaces-input').value.trim();
        const ifaces = raw ? raw.split(',').map(s => s.trim()).filter(Boolean) : [];
        await post('/api/capture/start', { ifaces });
        showToast('capture started');
        break;
      }
      case 'capture-stop':
        await post('/api/capture/stop');
        showToast('capture stopped');
        break;
      case 'capture-clear':
        await post('/api/capture/clear');
        showToast('flow table cleared');
        break;
      // ---- privileged access ----
      case 'pam-request':
        await post('/api/pam/request', {
          resource_id: val('pam-res'), ttl_sec: parseInt(val('pam-ttl') || '60', 10) * 60,
          justification: val('pam-just'), ticket: val('pam-ticket'),
        });
        showToast('access requested');
        clearInputs(['pam-just', 'pam-ticket']);
        await loadAccess();
        break;
      case 'pam-breakglass': {
        if (!await Feedback.confirm({ title: 'Break glass', danger: true, confirmLabel: 'Open access now', typeToConfirm: 'break glass',
          body: 'Opens access to the resource at once, without a policy or an approval.',
          impact: ['Raises a WARN alert and is recorded with your name and justification', 'Lasts at most 4 hours', 'Approvers see it immediately'] })) return;
        await post('/api/pam/breakglass', {
          resource_id: val('pam-res'), ttl_sec: parseInt(val('pam-ttl') || '60', 10) * 60,
          justification: val('pam-just'),
        });
        showToast('break-glass access active');
        clearInputs(['pam-just']);
        await loadAccess();
        break;
      }
      case 'pam-approve':
        await post('/api/pam/approve', { grant_id: btn.dataset.id });
        showToast('grant approved and activated');
        await loadAccess();
        break;
      case 'pam-deny': {
        const a = await Feedback.ask({ title: 'Deny the request?', confirmLabel: 'Deny', danger: true,
          body: `Request ${btn.dataset.id} is refused; the requester sees the reason.`, fields: [{ name: 'reason', label: 'Reason' }] });
        if (!a) return;
        const reason = a.reason;
        await post('/api/pam/deny', { grant_id: btn.dataset.id, reason });
        showToast('grant denied');
        await loadAccess();
        break;
      }
      case 'pam-revoke': {
        const a = await Feedback.ask({ title: 'Revoke the grant?', confirmLabel: 'Revoke', danger: true,
          body: `Grant ${btn.dataset.id} ends now and its live connections are cut.`, fields: [{ name: 'reason', label: 'Reason' }] });
        if (!a) return;
        const reason = a.reason;
        await post('/api/pam/revoke', { grant_id: btn.dataset.id, reason });
        showToast('grant revoked');
        await loadAccess();
        break;
      }
      case 'pam-ssh-cert': {
        const a = await Feedback.ask({ title: 'Sign an SSH key', confirmLabel: 'Sign',
          body: 'The key is signed for this grant only and expires with it.',
          fields: [{ name: 'pub', label: 'Public key', type: 'textarea', help: 'The contents of ~/.ssh/id_ed25519.pub' }] });
        if (!a) return;
        const pub = a.pub.trim();
        const r = await post('/api/pam/ssh/cert', { grant_id: btn.dataset.id, public_key: pub });
        if (r && r.certificate) {
          const box = document.getElementById('pam-cert-result');
          if (box) {
            box.hidden = false;
            document.getElementById('pam-cert-text').textContent = r.certificate;
            document.getElementById('pam-cert-hint').textContent = r.hint || '';
            box.scrollIntoView({ block: 'nearest' });
          }
          showToast('certificate issued for ' + (r.principals || []).join(','));
        }
        break;
      }
      case 'pam-ssh-host-cert': {
        const r = await post('/api/pam/ssh/host-cert', { resource_id: btn.dataset.id });
        if (r && r.certificate) {
          const box = document.getElementById('pam-cert-result');
          if (box) {
            box.hidden = false;
            document.getElementById('pam-cert-text').textContent = r.certificate;
            document.getElementById('pam-cert-hint').textContent = r.hint || '';
            box.scrollIntoView({ block: 'nearest' });
          }
          showToast('host certificate issued for ' + (r.principals || []).join(','));
          // The state next to the button follows (issue #13).
          await loadAccess();
        }
        break;
      }
      // ---- identity: my account + user management (admin) ----
      case 'me-passwd':
        await post('/api/me/passwd', { current: val('me-cur'), new: val('me-new') });
        showToast('password changed');
        clearInputs(['me-cur', 'me-new']);
        break;
      case 'me-totp-enroll': {
        const a = await Feedback.ask({ title: 'Enroll an authenticator app', confirmLabel: 'Continue',
          fields: [{ name: 'pw', label: 'Your password', type: 'password', current: true }] });
        if (!a) return;
        const pw = a.pw;
        const r = await post('/api/me/totp/enroll', { password: pw });
        showTOTP(r && r.otpauth);
        loadMe();
        break;
      }
      case 'me-phone-pair': {
        const r = await post('/api/v1/me/devices/pair', {});
        showPhonePair(r);
        break;
      }
      case 'me-phone-unpair': {
        const ok = await Feedback.ask({ title: `Unpair ${btn.dataset.name}?`, confirmLabel: 'Unpair', danger: true,
          body: 'The phone is signed out at once; pair it again to use it.' });
        if (!ok) return;
        await api('/api/v1/me/devices/' + encodeURIComponent(btn.dataset.id), 'DELETE');
        showToast(btn.dataset.name + ' unpaired');
        loadPhones();
        break;
      }
      case 'me-totp-disable': {
        const a = await Feedback.ask({ title: 'Turn off the second factor?', confirmLabel: 'Turn off', danger: true,
          body: 'You sign in with the password alone afterwards.', fields: [{ name: 'pw', label: 'Your password', type: 'password', current: true }] });
        if (!a) return;
        const pw = a.pw;
        await post('/api/me/totp/disable', { password: pw });
        showToast('MFA disabled');
        hideTOTP();
        loadMe();
        break;
      }
      case 'fw-reset': {
        if (!await Feedback.confirm({ title: 'Reset the counter?', confirmLabel: 'Reset',
          body: `The packet and byte counter of rule ${btn.dataset.handle} in ${btn.dataset.table}/${btn.dataset.chain} starts again at zero. The rule itself is not changed.` })) return;
        await post('/api/firewall/reset-counter', {
          family: btn.dataset.family,
          table:  btn.dataset.table,
          chain:  btn.dataset.chain,
          handle: parseInt(btn.dataset.handle, 10),
        });
        showToast('counter reset');
        break;
      }
      case 'ct-flush': {
        const f = JSON.parse(btn.dataset.flow);
        if (!await Feedback.confirm({ title: 'End this connection?', danger: true, confirmLabel: 'End connection',
          body: `${f.proto.toUpperCase()} ${f.orig_src}:${f.orig_sport} → ${f.orig_dst}:${f.orig_dport}`,
          impact: ['The firewall forgets the session; the next packet must pass the rules again', 'An application may reconnect at once'] })) return;
        await post('/api/conntrack/flush', {
          proto: f.proto,
          orig_src: f.orig_src,
          orig_dst: f.orig_dst,
          orig_sport: f.orig_sport,
          orig_dport: f.orig_dport,
          natted: f.natted,
        });
        showToast('Session ended');
        break;
      }
      case 'td-start':
        await post('/api/tcpdump/start', {
          iface:        val('td-iface'),
          name:         val('td-name'),
          max_size_mb:  parseInt(val('td-size') || '0', 10),
          duration_sec: parseInt(val('td-dur') || '0', 10),
          proto:        val('td-proto'),
          src_host:     val('td-srch'),
          dst_host:     val('td-dsth'),
          src_port:     val('td-srcp'),
          dst_port:     val('td-dstp'),
          raw_filter:   val('td-raw'),
        });
        showToast('capture started');
        break;
      case 'td-stop':
        await post('/api/tcpdump/stop', { id: btn.dataset.id });
        showToast('capture stopping…');
        break;
      case 'td-remove':
        if (!await Feedback.confirm({ title: 'Delete the capture?', danger: true, confirmLabel: 'Delete',
          body: `Capture ${btn.dataset.id} and its file are removed from the node. This cannot be undone.` })) return;
        await post('/api/tcpdump/remove', { id: btn.dataset.id });
        showToast('capture removed');
        break;
      case 'device-nmap-scan': {
        const target = val('nmap-target');
        if (!target) { showToast('Enter an address or a network to scan, such as 192.168.1.0/24.', true); break; }
        // The scan is a job: the activity centre shows it, and says how it
        // ended even when this page has moved on. Only a node that cannot
        // be reached is reported here.
        await Feedback.busy(btn, async () => {
          try {
            await api('/api/device/nmap-scan', 'POST', { target });
            await refresh();
          } catch (e) {
            if (e.name === 'TypeError') showToast('The scan could not be started: the node does not answer. Check the connection, then scan again.', true);
          }
        });
        break;
      }
      case 'probe-run': {
        const out = document.getElementById('probe-out');
        out.textContent = 'running…';
        try {
          const r = await api('/api/probe', 'POST', {
            kind: val('probe-kind'),
            target: val('probe-target'),
            port: parseInt(val('probe-port') || '0', 10),
          });
          out.textContent = JSON.stringify(r, null, 2);
        } catch (e) {
          out.textContent = 'error: ' + e.message;
        }
        break;
      }
      case 'settings-save':
        await post('/api/settings', collectSettings());
        showToast('settings saved');
        break;
      case 'baseline-reset':
        try {
          const r = await post('/api/baseline/reset', {});
          showToast('baseline reset for ' + (r && r.reset != null ? r.reset : 0) + ' target(s)');
        } catch (e) {
          showToast('The baseline was not reset: ' + e.message + '. Try again; the old baseline stays in use meanwhile.', true);
        }
        break;

      // History tab - read-only browse of past sessions.
      case 'history-refresh':
        await loadHistory();
        break;
      case 'history-snapshot':
        await inspectSnapshot(btn.dataset.id);
        break;
      case 'history-inspect-close':
        document.getElementById('history-inspect-card').hidden = true;
        break;
    }
  }

  function val(id) { return (document.getElementById(id).value || '').trim(); }
  function clearInputs(ids) { ids.forEach(id => { document.getElementById(id).value = ''; }); }

  function collectSettings() {
    return { allow_netops_write: document.getElementById('s-allow').checked };
  }

  // ---- Render helpers ----
  function escape(s) {
    return String(s == null ? '' : s)
      .replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;');
  }
  // ipBadge renders the routability classification from snapshot ipLabel
  // ({scope, class, detail}) as an inline pill, mirroring the TUI's scope·class
  // tag. Returns '' for an absent/unknown label so callers can append blindly.
  const SCOPE_SHORT = { public: 'pub', private: 'prv', internal: 'int', multicast: 'mcast' };
  function fmtBytes(n) {
    if (!n) return '0';
    // Decimal prefixes, as TQ.bytes and internal/units.
    const u = ['B', 'kB', 'MB', 'GB', 'TB'];
    let i = 0; let v = n;
    while (v >= 1000 && i < u.length - 1) { v /= 1000; i++; }
    return v.toFixed(i === 0 ? 0 : 1) + ' ' + u[i];
  }

  // ---- On-demand libraries ----
  // index.html lists each library's vendored files as
  // <meta name="lazy-script" data-lib="…" content="/static/…?v=hash">; they
  // load in order the first time a view needs them, so the console's first
  // paint does not wait for d3 or the QR encoder.
  const libLoads = {};
  function loadLib(name) {
    if (libLoads[name]) return libLoads[name];
    const urls = Array.from(document.querySelectorAll('meta[name="lazy-script"][data-lib="' + name + '"]'))
      .map(m => m.content);
    libLoads[name] = urls.reduce((chain, url) => chain.then(() => new Promise((resolve, reject) => {
      const el = document.createElement('script');
      el.src = url;
      el.onload = resolve;
      el.onerror = () => reject(new Error('failed to load ' + url));
      document.head.appendChild(el);
    })), Promise.resolve());
    libLoads[name].catch(() => { delete libLoads[name]; }); // allow a retry
    return libLoads[name];
  }

  // renderQR draws text as an SVG QR code (error correction M) into el.
  // Used for TOTP enrolment URIs and WireGuard client configs; both contain
  // secrets, so nothing is sent anywhere and no title/alt echoes the text.
  function renderQR(el, text, size) {
    if (!el) return;
    el.innerHTML = '<span class="muted">rendering QR…</span>';
    loadLib('qr').then(() => {
      window.qrcode.stringToBytes = window.qrcode.stringToBytesFuncs['UTF-8'];
      const q = window.qrcode(0, 'M');
      q.addData(text, 'Byte');
      q.make();
      el.innerHTML = q.createSvgTag({ cellSize: 4, margin: 4, scalable: true });
      const svg = el.querySelector('svg');
      if (svg) {
        svg.setAttribute('width', size);
        svg.setAttribute('height', size);
        svg.setAttribute('role', 'img');
        svg.setAttribute('aria-label', 'QR code');
        svg.classList.add('qr-svg');
      }
    }).catch(() => {
      el.innerHTML = '<span class="muted">QR unavailable - import the text above instead.</span>';
    });
  }

  // ---- Sparklines (inline SVG) ----
  // sparkLines draws one or more series on a shared zero-based scale. With
  // opts.threshold the alert threshold is drawn as a dashed line and included
  // in the scale, so a line's height reads against "when does this alert",
  // not against its own min/max: a calm 5 ms target hugs the floor, a target
  // creeping toward the threshold visibly climbs to it.
  const SPARK_W = 200;
  const SPARK_H = 26;
  function sparkLines(series, opts) {
    opts = opts || {};
    const open = '<svg class="spark-svg" viewBox="0 0 ' + SPARK_W + ' ' + SPARK_H
      + '" preserveAspectRatio="none" aria-hidden="true" focusable="false">';
    const all = [];
    series.forEach(s => (s.values || []).forEach(v => { if (v >= 0) all.push(v); }));
    if (!all.length) {
      return open + '<line x1="0" y1="' + (SPARK_H - 2) + '" x2="' + SPARK_W + '" y2="' + (SPARK_H - 2)
        + '" stroke="#2a313c" vector-effect="non-scaling-stroke"/></svg>';
    }
    const thr = opts.threshold > 0 ? opts.threshold : 0;
    const max = Math.max(Math.max(...all), thr) || 1;
    const y = v => ((SPARK_H - 2) - (Math.max(v, 0) / max) * (SPARK_H - 4)).toFixed(1);
    let out = open;
    if (thr) {
      out += '<line x1="0" x2="' + SPARK_W + '" y1="' + y(thr) + '" y2="' + y(thr)
        + '" stroke="#d29922" stroke-opacity="0.5" stroke-dasharray="3 3" vector-effect="non-scaling-stroke"/>';
    }
    series.forEach(s => {
      const v = (s.values || []).filter(x => x >= 0);
      if (!v.length) return;
      const step = v.length > 1 ? SPARK_W / (v.length - 1) : 0;
      const pts = v.map((x, i) => (i * step).toFixed(1) + ',' + y(x)).join(' ');
      out += '<polyline fill="none" stroke="' + s.color + '" stroke-width="1.5" stroke-linejoin="round"'
        + ' vector-effect="non-scaling-stroke" points="' + pts + '"/>';
    });
    return out + '</svg>';
  }

  // setHTML skips the DOM write when the markup is unchanged, so a push
  // that brings no news for a view keeps hover, focus and open tooltips
  // intact.
  function setHTML(el, html) {
    if (!el || el._html === html) return;
    el.innerHTML = html;
    el._html = html;
  }

  // The server classifies targets (metrics.ClassifyTarget) and ships only
  // probe targets with their kind; this fallback mirrors it for an older
  // server that sends neither.
  function targetKind(name) {
    if (/^(wifi|trace|bufferbloat):/.test(name)) return 'internal';
    if (/^https?:\/\//.test(name)) return 'http';
    if (/^(\[[^\]]+\]|[^:]+):\d+$/.test(name)) return 'tcp';
    return 'icmp';
  }

  // ---- Renderers (one per pane) ----
  // GRADE_HELP describes each Network Quality sub-score: what it measures and
  // how the value is derived. Surfaced as a hover/focus tooltip on each bar.
  const GRADE_HELP = {
    Loss:       'Packet loss, worse of two sources: ICMP/probe loss over the last 30 results, and the TCP retransmission rate (a retransmit is a lost segment). ICMP echo often survives a path that drops or resets TCP, so probe loss alone is optimistic - the worse figure is used. Threshold: your Packet-loss setting.',
    RTT:        'WAN round-trip latency. Mean RTT of recent probes to external targets, sharpened by the worst active TCP flow. Threshold: your RTT setting.',
    Jitter:     'Latency variation - the mean change between consecutive RTT samples. High jitter degrades VoIP/video/gaming. Threshold: your Jitter setting.',
    DNS:        'Resolver health. Blends DNS query latency with the failure/timeout rate across probed resolvers, so timeouts count even when nothing resolves. Threshold: DNS-latency setting + 5% failures.',
    LAN:        'LAN reachability. Blends loss and RTT to LAN hosts (50 ms comfort) and hard-penalises any active duplicate-IP (ARP) conflict.',
    HTTP:       'Service health of configured HTTP endpoints. Blends time-to-first-byte (500 ms comfort) with the request failure/timeout rate (2% comfort).',
    Stab:       'Interface stability. Error and drop ratio of the interfaces, unreachable neighbours, link changes and default-route changes (2 per minute is fine).',
    WiFi:       'Wireless link quality across associated radios. Blends RSSI (−60 dBm great, −90 unusable), signal-to-noise ratio, and the TX-failure rate - so a strong signal that keeps failing still scores low.',
    NAT:        'Session table use. Open sessions against the session limit; near the limit new connections fail on the whole firewall (70% is fine).',
    Congestion: 'TCP retransmissions per flow, weighted by bytes so busy flows count most. Threshold: your Retransmissions setting.',
    Throughput: 'Achievable speed. The best download/upload observed recently (while transferring) vs your configured expected link speed; reaching ~90% of the rated speed scores 100. Set Expected down/up in Settings - left unset or idle, this dimension shows no data. (Firewall DROP velocity is intentionally not part of the grade - a blocked packet is policy, not quality.)',
  };
  // GRADE_SCORING is appended to every tooltip: the shared 0–100 mapping.
  const GRADE_SCORING = ' - Scored 100 at zero, 50 at the comfort threshold, 0 at twice the threshold. Dimensions with no measurements yet are excluded from the overall grade.';

  // renderHealth renders the subsystem-status table, the privilege-separation
  // posture, and the read-only audit log of privileged mutations (mirrors the
  // TUI Health tab). The web server itself is unprivileged - the privsep line
  // states it explicitly.
  function renderHealth(subsystems, privsep) {
    const info = document.getElementById('privsep-info');
    if (info) info.textContent = privsep || '';

    // Subsystems that are not fine first; the healthy ones are quiet.
    const rank = st => st === 'failed' ? 0 : st === 'ok' ? 2 : 1;
    liveTable('subsystems-body', {
      url: '#/live/health',
      id: 'subsystems', rowKey: x => x.name, sort: [{ id: 'state', desc: false }, { id: 'name', desc: false }], facets: ['state'],
      rowClass: x => x.state === 'failed' ? 'bad' : x.state === 'ok' ? 'dim' : '',
      empty: { key: 'status.subsystems' },
      columns: [
        { key: 'name', label: 'Subsystem', type: 'exact', text: x => x.name + (x.core ? ' (core)' : '') },
        { key: 'state', label: 'State', type: 'exact', sortValue: x => rank(x.state),
          cell: x => stateCell(x.state, x.state === 'ok' ? 'on' : x.state === 'failed' ? 'off' : 'warn') },
        { key: 'restarts', label: 'Restarts', type: 'number' },
        { key: 'detail', label: 'Last error or what it needs', value: x => (x.state === 'unprivileged' && x.hint) ? x.hint : (x.last_err || ''), truncate: 120 },
      ],
    })?.set(subsystems || []);
  }

  // renderHostAudit is the privileged changes to the host (Logs →
  // Configuration & audit).
  function renderHostAudit(audit) {
    liveTable('audit-body', {
      id: 'host-audit', rowKey: e => [e.ts, e.op, e.actor].join(' '), sort: [{ id: 'ts', desc: true }], facets: ['op', 'actor', 'result'],
      rowClass: e => e.result && e.result !== 'ok' ? 'bad' : '',
      empty: { key: 'status.privileged' },
      columns: [
        { key: 'ts', label: 'When', type: 'time', aliases: ['time'] },
        { key: 'op', label: 'Operation', type: 'exact', aliases: ['what'] },
        { key: 'actor', label: 'Who', type: 'exact', aliases: ['who', 'user'] },
        { key: 'peer_uid', label: 'Process user', type: 'number', aliases: ['uid'], hidden: true },
        { key: 'result', label: 'Result', type: 'exact', value: e => e.result || 'ok',
          cell: e => stateCell(e.result || 'ok', !e.result || e.result === 'ok' ? 'on' : 'off') },
      ],
    })?.set(audit || []);
  }

  // Talkers: who moves the most bytes, by host, process and service.
  function renderTalkers(hosts, procs, services) {
    const counts = [
      { key: 'bytes', label: 'Bytes', type: 'bytes' },
      { key: 'packets', label: 'Packets', type: 'number', text: x => Number(x.packets || 0).toLocaleString() },
      { key: 'flows', label: 'Flows', type: 'number' },
    ];
    liveTable('talkers-hosts-body', {
      url: '#/live/talkers',
      id: 'talkers-hosts', rowKey: h => h.host, sort: [{ id: 'bytes', desc: true }], facets: ['side'], actions: h => addrActions(h.host),
      empty: { key: 'traffic.hosts' },
      columns: [
        { key: 'host', label: 'Host', type: 'address', aliases: ['addr', 'ip'], copy: true },
        { key: 'dns', label: 'Name', value: h => h.dns && h.dns !== h.host ? h.dns : '', truncate: 40 },
        { key: 'side', label: 'Side', type: 'exact', value: h => h.is_lan ? 'LAN' : 'WAN' },
        ...counts,
      ],
    })?.set(hosts || []);
    liveTable('talkers-procs-body', {
      url: '#/live/talkers', urlKey: 'procs',
      id: 'talkers-processes', rowKey: x => x.process, sort: [{ id: 'bytes', desc: true }],
      empty: { key: 'traffic.processes' },
      columns: [{ key: 'process', label: 'Process', type: 'exact', aliases: ['proc'] }, ...counts],
    })?.set(procs || []);
    liveTable('talkers-services-body', {
      url: '#/live/talkers', urlKey: 'services',
      id: 'talkers-services', rowKey: x => [x.service, x.proto, x.port].join(' '), sort: [{ id: 'bytes', desc: true }], facets: ['proto'],
      empty: { key: 'traffic.services' },
      columns: [
        { key: 'service', label: 'Service', type: 'exact', aliases: ['svc'] },
        { key: 'proto', label: 'Protocol', type: 'exact', text: x => (x.proto || '').toUpperCase() },
        { key: 'port', label: 'Port', type: 'port' },
        ...counts,
      ],
    })?.set(services || []);
  }

  // Probe targets: one row per real target with its trend inline, so the
  // dashboard no longer needs a separate sparkline card per protocol.
  // Internal pseudo-targets are dropped (see targetKind).
  // trendCell is a sparkline (SVG made from numbers only) in the data
  // colour of the theme.
  function trendCell(values, thr) {
    const span = document.createElement('span');
    span.className = 'trend';
    span.title = 'dashed line: the ' + thr + ' ms threshold';
    span.innerHTML = sparkLines([{ values, color: 'currentColor' }], { threshold: thr });
    return span;
  }

  // cssVar reads a colour of the theme, for what is drawn in SVG.
  const cssVar = n => getComputedStyle(document.documentElement).getPropertyValue(n).trim();

  // ---- live views on the console table (table.js, ADR 0006) ----
  // liveTable puts a console table in place of an old table, found by its
  // body's id, once; later pushes only give it rows, updated in place.
  const liveTables = {};
  function liveTable(bodyId, opts) {
    if (liveTables[bodyId]) return liveTables[bodyId];
    const body = document.getElementById(bodyId);
    if (!body || typeof dataTable !== 'function') return null;
    const t = dataTable({ live: true, ...opts });
    (body.closest('.table-wrap') || body.closest('table')).replaceWith(t.el);
    liveTables[bodyId] = t;
    return t;
  }
  // StatusBadge, link and health form (docs/design/components/StatusBadge):
  // a dot and a word. state is on (fine), warn, off (down or failed) or
  // nothing (neutral); STATUS_CLASS is the class for markup built as text.
  const STATUS_CLASS = { on: 'status status-ok', warn: 'status status-warn', off: 'status status-bad' };
  const statusClass = cls => STATUS_CLASS[cls] || 'status';
  function stateCell(text, cls) {
    const s = document.createElement('span');
    s.className = statusClass(cls);
    s.textContent = text;
    return s;
  }
  const statusHTML = (cls, text) => '<span class="' + statusClass(cls) + '">' + escape(text) + '</span>';
  const SEV_RANK = { CRITICAL: 4, ERROR: 3, WARN: 2, INFO: 1 };
  // severityBadge is an alert's severity as a StatusBadge: its icon and
  // word; colour repeats them.
  const SEV_BADGE = { INFO: ['badge', 'info', 'Info'], WARN: ['badge badge-warning', 'triangle-alert', 'Warning'],
    ERROR: ['badge badge-danger', 'circle-alert', 'Error'], CRITICAL: ['badge badge-danger badge-strong', 'circle-x', 'Critical'] };
  function severityBadge(sev) {
    const [cls, icon, word] = SEV_BADGE[sev] || ['badge', 'info', sev || ''];
    const b = document.createElement('span');
    b.className = cls;
    const svg = document.createElementNS('http://www.w3.org/2000/svg', 'svg');
    svg.setAttribute('class', 'i'); svg.setAttribute('aria-hidden', 'true');
    const use = document.createElementNS('http://www.w3.org/2000/svg', 'use');
    use.setAttribute('href', '/static/vendor/lucide/sprite.svg#' + icon);
    svg.append(use);
    b.append(svg, word);
    return b;
  }
  // addrCell is an address with its scope beside it (public, private…).
  function addrCell(addr, l) {
    const span = document.createElement('span');
    span.append(addr || '');
    if (l && l.scope) {
      const b = document.createElement('span');
      b.className = 'ipbadge ipbadge-' + l.scope;
      b.title = l.detail ? l.scope + ': ' + l.detail : l.scope;
      b.textContent = (SCOPE_SHORT[l.scope] || '?') + (l.class ? ' ' + l.class : '');
      span.append(b);
    }
    return span;
  }

  // endCell is one end of a flow as the model knew it then (§6.3 of
  // docs/integration/journeys.md): a pill for the host, device or user it
  // resolved to, with how sure on hover and the address in mono beneath;
  // an unknown internal address says so and offers Identify.
  const QUALITY = { exact: 'exact: a lease, a host or an authentication', derived: 'derived: what discovery saw', guessed: 'guessed', unknown: 'unknown' };
  function endCell(f, side) {
    const addr = side === 'a' ? f.a : f.b, label = side === 'a' ? f.a_label : f.b_label;
    const e = f.attrs?.ends?.[side];
    const box = document.createElement('span');
    box.className = 'flow-end';
    const known = e && (e.host_id || e.device_id || e.user);
    if (known) {
      const p = document.createElement('a');
      p.className = 'pill';
      const kind = e.host_id ? 'host' : e.device_id ? 'device' : 'user';
      p.href = e.host_id ? '#/hosts?open=' + e.host_id : '#/live/devices?open=' + encodeURIComponent(e.device_id || '');
      if (!e.host_id && e.device_id) p.addEventListener('click', ev => { ev.preventDefault(); window.openDevice?.(e.device_id); });
      p.title = `${kind}${e.behind ? ' behind the translation to ' + e.behind : ''} · ${QUALITY[e.quality] || e.quality || ''}`;
      const icon = { host: 'server', device: 'monitor-smartphone', user: 'user' }[kind];
      p.innerHTML = `<svg class="i" aria-hidden="true"><use href="/static/vendor/lucide/sprite.svg#${icon}"/></svg>`;
      const t = document.createElement('span');
      t.className = 't';
      t.textContent = e.name || e.user || (e.device_id || '').slice(0, 8);
      p.append(t);
      box.append(p);
    } else if (label?.scope === 'private' && addr) {
      const u = document.createElement('button');
      u.type = 'button';
      u.className = 'btn btn-sm btn-ghost flow-unknown';
      u.textContent = 'Unknown device · Identify';
      u.addEventListener('click', () => window.newHostFrom?.({ name: '', addresses: [hostOf(addr)] }));
      box.append(u);
    }
    const a = addrCell(addr, label);
    a.classList.add('flow-addr', 'mono');
    box.append(a);
    return box;
  }
  const endName = (f, side) => { const e = f.attrs?.ends?.[side]; return e ? e.name || e.user || '' : ''; };

  // ---- what to do from a live row ----
  // Capture the connection, put an address into an alias, or block it: a
  // drop rule drafted at the top of the rule table, to review and apply.
  const hostOf = x => {
    const v = String(x || '');
    const m = v.match(/^\[([^\]]+)\](?::\d+)?$/) || v.match(/^(\d{1,3}(?:\.\d{1,3}){3})(?::\d+)?$/);
    return m ? m[1] : v.replace(/%.*$/, '');
  };
  const portOf = x => (String(x || '').match(/\]:(\d+)$|^[\d.]+:(\d+)$/) || []).slice(1).find(Boolean) || '';
  async function captureConn(c) {
    const f = [`host ${c.src}`, `host ${c.dst}`, c.sport ? `port ${c.sport}` : '', c.dport ? `port ${c.dport}` : ''].filter(Boolean).join(' and ');
    // Sessions know no interface: then every interface ("any").
    await post('/api/tcpdump/start', { iface: c.iface || 'any', name: 'conn-' + Date.now().toString(36), max_size_mb: 50, duration_sec: 300,
      proto: ['tcp', 'udp', 'icmp'].includes(c.proto) ? c.proto : '', raw_filter: f });
    showToast(`Capturing ${c.src} ⇄ ${c.dst} for five minutes; the file is under System › Diagnostics › Captures.`);
  }
  // addToAlias saves an address as a host, or adds it to a host group (as
  // a host of its own, reused when one has that address already).
  async function addToAlias(addr) {
    const anchor = document.activeElement || document.body;
    const [hosts, groups] = await Promise.all([window.api('GET', '/hosts'), window.api('GET', '/host-groups')]);
    const slug = 'host-' + addr.replace(/[^\w]+/g, '-');
    const hostFor = async () => {
      const have = (hosts.data || []).find(h => (h.addresses || []).length === 1 && h.addresses[0] === addr);
      if (have) return have;
      const res = await window.api('POST', '/hosts', { name: slug, addresses: [addr] });
      if (!res.ok) { showToast(window.problem(res, `${addr} was not saved as a host`), true); return null; }
      window.afterWrite(res);
      return res.data;
    };
    const saveHost = async () => {
      const h = await hostFor();
      if (h) { showToast(`${addr} is the host ${h.name}${window.keep()}`); location.hash = '#/hosts/' + h.id; }
    };
    const add = async g => {
      const h = await hostFor();
      if (!h) return;
      if ((g.members || []).includes(h.id)) return showToast(`${addr} is in ${g.name} already.`);
      const res = await window.api('PUT', '/host-groups/' + g.id, { ...g, members: [...(g.members || []), h.id] }, { 'If-Match': `"${g.version}"` });
      if (!res.ok) return showToast(window.problem(res, `${addr} was not added to ${g.name}`), true);
      window.afterWrite(res);
      showToast(`${addr} added to ${g.name}${window.keep()}`);
    };
    popup(anchor, [{ label: 'Save as host', hint: slug, run: saveHost },
      ...(groups.data || []).map(g => ({ label: `Add to ${g.name}`, hint: `${(g.members || []).length} members`, run: () => add(g) }))],
      { label: `${addr} as a host` });
  }
  // Blocks the address's new connections through the firewall (any zones).
  const blockAddr = addr => window.draftRuleWith({ from_zones: [], to_zones: [], action: 'drop', protocol: 'any', log: true,
    name: 'block-' + addr.replace(/[^\w]+/g, '-'), from_addresses: [{ literal: addr + (addr.includes(':') ? '/128' : '/32') }] });
  // connActions are the actions of a row that is a connection.
  const connActions = c => [
    { label: 'Diagnose this connection', run: () => window.diagnoseConn(c) },
    // Ask about this (components/Assistant), where the assistant is on.
    ...(window.Assistant?.isOn?.() ? [{ label: 'Ask about this', run: () => window.Assistant.about(
      { kind: 'connection', label: 'Connection', name: `${c.proto || 'tcp'} ${c.src} → ${c.dst}${c.dport ? ':' + c.dport : ''}` },
      `Why does ${c.src} reach or not reach ${c.dst}${c.dport ? ' on port ' + c.dport : ''}?`) }] : []),
    { label: 'Capture this connection', run: () => captureConn(c) },
    ...[c.src, c.dst].filter(Boolean).flatMap(h => [
      { label: `Save ${h} as a host…`, run: () => addToAlias(h) },
      { label: `Block ${h}…`, run: () => blockAddr(h), danger: true }]),
  ];
  const addrActions = h => [{ label: `Save ${h} as a host…`, run: () => addToAlias(h) }, { label: `Block ${h}…`, run: () => blockAddr(h), danger: true }];

  // The flows: a flow's ends are A and B as the kernel keys them, not a
  // source and a destination. The Sankey filters this table by clicking.
  function flowsTable() {
    return liveTable('flows-body', {
      id: 'flows', url: '#/live/flows', rowKey: f => [f.proto, f.iface, f.a, f.b].join(' '),
      sort: [{ id: 'bytes', desc: true }], facets: ['proto', 'iface', 'zone', 'country'],
      empty: { key: 'traffic.flows', run: () => document.querySelector('[data-action="capture-start"]')?.click() },
      actions: f => connActions({ proto: f.proto, iface: f.iface, src: hostOf(f.a), dst: hostOf(f.b), sport: portOf(f.a), dport: portOf(f.b) }),
      onTerms: q => syncSankeyFilterPill(q),
      columns: [
        { key: 'proto', label: 'Protocol', type: 'exact', text: f => (f.proto || '').toUpperCase() },
        { key: 'iface', label: 'Interface', type: 'exact', aliases: ['if'] },
        { key: 'zone', label: 'Zone', type: 'exact', value: f => f.attrs && f.attrs.zone },
        { key: 'process', label: 'Process', type: 'exact', aliases: ['proc'] },
        // The client opened the connection; out is what it sent, in what
        // it received (ADR flow counters C3).
        { key: 'a', label: 'Client', type: 'address', aliases: ['addr', 'ip', 'client', 'src'], copy: true, truncate: 30, cell: f => endCell(f, 'a') },
        userCol('user', f => hostOf(f.a) && whoAt(hostOf(f.a)) ? hostOf(f.a) : hostOf(f.b)),
        { key: 'b', label: 'Server', type: 'address', aliases: ['addr', 'ip', 'server', 'dst'], copy: true, truncate: 30, cell: f => endCell(f, 'b') },
        // What the ends resolved to, to filter by (client:nas, device:…).
        { key: 'client_name', label: 'Client is', aliases: ['clientis'], value: f => endName(f, 'a'), hidden: true },
        { key: 'server_name', label: 'Server is', aliases: ['serveris'], value: f => endName(f, 'b'), hidden: true },
        { key: 'device', label: 'Device', type: 'exact', value: f => f.attrs?.ends?.a?.device_id || f.attrs?.ends?.b?.device_id || '', hidden: true },
        { key: 'host_id', label: 'Host', type: 'exact', value: f => f.attrs?.ends?.a?.host_id || f.attrs?.ends?.b?.host_id || '', hidden: true },
        { key: 'country', label: 'Country', type: 'exact', value: f => f.attrs?.country || '', hidden: true },
        { key: 'asn', label: 'AS', type: 'exact', value: f => f.attrs?.asn ? 'AS' + f.attrs.asn : '', text: f => f.attrs?.asn ? `AS${f.attrs.asn} ${f.attrs.org || ''}`.trim() : '', hidden: true },
        { key: 'qname', label: 'Asked for', value: f => f.attrs?.qname || '', hidden: true },
        { key: 'observer', label: 'Seen by', type: 'exact', value: f => f.attrs?.observer || 'this firewall', hidden: true },
        { key: 'service', label: 'Service', type: 'exact', aliases: ['svc'] },
        { key: 'dns', label: 'Name', aliases: ['host'], truncate: 28 },
        { key: 'where', label: 'Context', value: f => flowWhere(f), truncate: 40 },
        { key: 'rtt', label: 'RTT', type: 'number', value: f => f.rtt_ms, text: f => f.rtt_ms ? f.rtt_ms.toFixed(1) + ' ms' : '', hidden: true },
        { key: 'packets', label: 'Packets', type: 'number', text: f => Number(f.packets || 0).toLocaleString() },
        { key: 'bytes_out', label: 'Out', type: 'bytes', hidden: true },
        { key: 'bytes_in', label: 'In', type: 'bytes', hidden: true },
        { key: 'bytes', label: 'Bytes', type: 'bytes' },
      ],
    });
  }
  function renderFlows(rows) {
    const tel = (rows || []).filter(f => f.source === 'telemetry').length;
    sourceLine('flows-source', 'packet capture, IP bytes per interface, out from the client and in to it',
      tel ? `${tel} connections known from their sockets only: no byte counts` : '');
    flowsTable()?.set(rows || []);
  }

  // flowWhere says in a few words where a flow belongs in the appliance:
  // its zone, the tunnel and the person behind it, what address
  // translation did to it, what the load balancer did with it.
  function flowWhere(f) {
    const a = f.attrs;
    if (!a) return '';
    const parts = [];
    if (a.zone) parts.push(a.zone + (a.vrf ? '/' + a.vrf : ''));
    if (a.tunnel) {
      let t = a.tunnel === 'fabric' ? 'fabric' : 'tunnel ' + a.tunnel;
      if (a.peer) t += ' → ' + a.peer + (a.peer_site ? ' @' + a.peer_site : '');
      if (a.path) t += ' via ' + a.path;
      if (a.carrier) t += ' (encrypted)';
      parts.push(t);
    }
    if (a.user) parts.push('user ' + a.user);
    if (a.threat) parts.push('⚠ ' + a.threat);
    if (a.app) parts.push(a.app + (a.host ? ' ' + a.host : ''));
    if (a.service) parts.push(a.service);
    if (a.country || a.asn) parts.push([a.country, a.asn ? 'AS' + a.asn : '', a.org].filter(Boolean).join(' '));
    if (a.pre_nat && a.post_nat) parts.push('NAT ' + a.pre_nat.replace(/^\S+ /, '') + ' ⇒ ' + a.post_nat.replace(/^\S+ /, ''));
    if (a.lb_role) {
      let l = (a.lb_role === 'client' ? 'LB client of ' : 'LB backend of ') + (a.lb_service || '?');
      if (a.lb_router) l += ' / ' + a.lb_router;
      if (a.lb_host) l += ' (' + a.lb_host + ')';
      if (a.lb_role === 'client' && a.lb_backend) l += ' → ' + a.lb_backend;
      parts.push(l);
    }
    return parts.join(' · ');
  }

  // The traffic Sankey leads the Flows page: where traffic enters (zone,
  // else interface), what it is (service) and where it goes (the named end,
  // else the address; or its country). Captured flows are its source; while
  // the capture is off it draws the kernel's connection table, which a
  // firewall always has, so the page is never blank. Each column keeps its
  // top N by weight and rolls the rest into "(other)". Clicking a node or a
  // band filters the flow table below it.
  const SANKEY_VIEWS = {
    firewall: ['in', 'svc', 'dst'],
    geo: ['in', 'svc', 'country'],
    host: ['proc', 'iface', 'svc', 'dst'],
  };
  const SANKEY_COLS = {
    in: { label: 'Zone / interface', color: '--warning', of: f => f.attrs?.zone || f.iface || (f.tcp_source ? '(this host)' : '(no interface)') },
    iface: { label: 'Interface', color: '--warning', of: f => f.iface || '(no interface)' },
    proc: { label: 'Process', color: '--brand', of: f => f.process || '(forwarded)' },
    svc: { label: 'Service', color: '--chart-4', of: f => f.service || (f.port ? f.port + '/' + f.proto : (f.proto || '?').toUpperCase()) },
    dst: { label: 'Destination', color: '--fg-muted', of: f => serverEnd(f) || '?' },
    country: { label: 'Country', color: '--fg-muted', of: f => f.attrs?.country || (f.attrs?.asn ? 'AS' + f.attrs.asn : '(unknown)') },
  };
  // A connection of the kernel's table in the shape of a flow.
  const connAsFlow = c => ({ proto: c.proto, a: c.orig_src, b: c.orig_dst, port: c.orig_dport, bytes: c.bytes ?? 0, packets: c.packets ?? 0, conn: true });
  // serverEnd is the address a flow goes to: a flow's ends are A and B as
  // the kernel keys them, so the end with the lower port is the server.
  function serverEnd(f) {
    if (f.conn) return f.b;
    const pa = +portOf(f.a), pb = +portOf(f.b);
    return hostOf(pa && pb && pa < pb ? f.a : f.b);
  }

  function renderFlowsSankey(rows, ct) {
    const host = document.getElementById('flows-sankey');
    if (!host) return;
    const sub = document.getElementById('sankey-sub');
    if (typeof d3 === 'undefined' || !d3.sankey) {
      if (!host.querySelector('svg')) host.innerHTML = '<div class="sankey-empty">Drawing the traffic…</div>';
      loadLib('sankey').then(renderActive, () => {
        host.innerHTML = '<div class="sankey-empty">The chart library could not be loaded; the table below has the same traffic.</div>';
      });
      return;
    }
    let metric = document.getElementById('sankey-metric')?.value || 'bytes';
    const topN = parseInt(document.getElementById('sankey-topn')?.value, 10) || 12;
    let view = document.getElementById('sankey-view')?.value || 'firewall';
    const weightOf = f => metric === 'packets' ? (f.packets || 0) : metric === 'sessions' ? 1 : (f.bytes || 0);
    const fmtWeight = v => metric === 'packets' ? v.toLocaleString() + ' packets' : metric === 'sessions' ? v.toLocaleString() + (v === 1 ? ' session' : ' sessions') : fmtBytes(v);

    let data = rows || [];
    const fromConns = !data.length;
    if (fromConns) {
      data = (ct?.flows || []).map(connAsFlow);
      // The connection table knows no interface or process.
      if (view === 'host') view = 'firewall';
    }
    // Without the capture the flows carry no counts: they are weighed by
    // number, not dropped.
    let counted = true;
    if (metric !== 'sessions' && data.length && !data.some(f => weightOf(f) > 0)) { metric = 'sessions'; counted = false; }
    data = data.filter(f => weightOf(f) > 0);
    const cols = SANKEY_VIEWS[view].map(k => ({ key: k, ...SANKEY_COLS[k] }))
      .filter(c => !(fromConns && c.key === 'in'));
    if (fromConns) cols.unshift({ key: 'src', label: 'Source', color: '--warning', of: f => f.a || '?' });
    if (sub) sub.textContent = [cols.map(c => c.label.toLowerCase()).join(' → '),
      fromConns ? 'from the connection table' : `${data.length.toLocaleString()} flows`,
      counted ? '' : 'by sessions: byte counts need the capture',
      fromConns ? 'start the capture for zones and interfaces' : 'click to filter the table'].filter(Boolean).join(' · ');
    if (!data.length) {
      const box = document.createElement('div');
      box.className = 'sankey-empty';
      box.append(Empty.node(metric === 'bytes' || metric === 'packets' ? 'traffic.sankey' : 'traffic.sankeyConns'));
      host.replaceChildren(box);
      return;
    }

    // Top N per column, by weight; the rest is "(other)".
    const kept = cols.map(c => {
      const tot = new Map();
      data.forEach(f => { const k = c.of(f); tot.set(k, (tot.get(k) || 0) + weightOf(f)); });
      return new Set([...tot.entries()].sort((a, b) => b[1] - a[1]).slice(0, topN).map(e => e[0]));
    });
    const nodeKey = (i, f) => { const v = cols[i].of(f); return i + ':' + (kept[i].has(v) ? v : '(other)'); };
    const links = new Map(), count = new Map(), colTotal = cols.map(() => 0);
    data.forEach(f => {
      const v = weightOf(f);
      const keys = cols.map((_, i) => nodeKey(i, f));
      keys.forEach((k, i) => { count.set(k, (count.get(k) || 0) + 1); colTotal[i] += v; });
      for (let i = 0; i + 1 < keys.length; i++) {
        const k = keys[i] + '||' + keys[i + 1];
        const ex = links.get(k);
        if (ex) ex.value += v; else links.set(k, { source: keys[i], target: keys[i + 1], value: v });
      }
    });
    const names = new Set();
    links.forEach(l => { names.add(l.source); names.add(l.target); });
    const nodes = [...names].map(name => ({ name }));
    const idx = new Map(nodes.map((n, i) => [n.name, i]));
    const colOf = name => +name.slice(0, name.indexOf(':'));
    const strip = name => name.slice(name.indexOf(':') + 1);

    const width = host.clientWidth || 900;
    // The same traffic at the same size is not drawn again: a push that
    // changes nothing here leaves the drawing (and its tooltip) alone.
    const sig = JSON.stringify([width, metric, view, cols.map(c => c.key), [...links.values()]]);
    if (host.dataset.sig === sig && host.querySelector('svg')) return;
    host.dataset.sig = sig;
    const perCol = Math.max(...cols.map((_, i) => nodes.filter(n => colOf(n.name) === i).length));
    const height = Math.max(260, Math.min(640, perCol * 30));
    const graph = d3.sankey().nodeWidth(12).nodePadding(10).nodeAlign(d3.sankeyJustify)
      .extent([[1, 6], [width - 1, height - 6]])({
        nodes: nodes.map(d => ({ ...d })),
        links: [...links.values()].map(l => ({ source: idx.get(l.source), target: idx.get(l.target), value: l.value })),
      });
    const color = name => cssVar(cols[colOf(name)].color);

    const svg = d3.create('svg').attr('viewBox', `0 0 ${width} ${height}`).attr('preserveAspectRatio', 'xMidYMid meet')
      .attr('role', 'img').attr('aria-label', `Traffic by ${cols.map(c => c.label.toLowerCase()).join(', ')}`);
    const tip = document.getElementById('sankey-tip');
    const moveTip = evt => {
      if (!tip) return;
      const pad = 14, w = tip.offsetWidth, h = tip.offsetHeight;
      let x = evt.clientX + pad, y = evt.clientY + pad;
      if (x + w > window.innerWidth) x = evt.clientX - w - pad;
      if (y + h > window.innerHeight) y = evt.clientY - h - pad;
      tip.style.left = Math.max(4, x) + 'px';
      tip.style.top = Math.max(4, y) + 'px';
    };
    const showTip = (html, evt) => { if (!tip) return; tip.innerHTML = html; tip.style.display = 'block'; tip.setAttribute('aria-hidden', 'false'); moveTip(evt); };
    const hideTip = () => { if (!tip) return; tip.style.display = 'none'; tip.setAttribute('aria-hidden', 'true'); };
    const pct = (name, v) => { const t = colTotal[colOf(name)]; return t > 0 ? (100 * v / t).toFixed(1) + ' %' : '–'; };
    const useless = n => n === '(other)' || n.startsWith('(');
    const filter = terms => {
      if (fromConns) return;
      const t = flowsTable();
      if (!t) return;
      const next = terms.filter(x => !useless(x)).join(' ').trim();
      if (next) t.setText(t.text().trim() === next ? '' : next);
    };
    const hint = fromConns ? 'from the connection table' : 'click to filter the table; again to clear';

    svg.append('g').attr('class', 'sankey-links').selectAll('path').data(graph.links).join('path')
      .attr('class', 'sankey-link').attr('d', d3.sankeyLinkHorizontal())
      .attr('stroke', d => color(d.source.name)).attr('stroke-width', d => Math.max(1, d.width))
      .on('mouseover', (evt, d) => showTip(
        `<div class="tip-row"><span class="tip-muted">${escape(cols[colOf(d.source.name)].label)} → ${escape(cols[colOf(d.target.name)].label)}</span></div>`
        + `<div><b>${escape(strip(d.source.name))}</b> → <b>${escape(strip(d.target.name))}</b></div>`
        + `<div class="tip-row"><span class="tip-muted">${metric}</span><span>${escape(fmtWeight(d.value))}</span></div>`
        + `<div class="tip-hint">${hint}</div>`, evt))
      .on('mousemove', moveTip).on('mouseout', hideTip)
      .on('click', (evt, d) => { filter([strip(d.source.name), strip(d.target.name)]); hideTip(); });

    const node = svg.append('g').attr('class', 'sankey-nodes').selectAll('g').data(graph.nodes).join('g').attr('class', 'sankey-node');
    node.append('rect').attr('x', d => d.x0).attr('y', d => d.y0)
      .attr('width', d => Math.max(1, d.x1 - d.x0)).attr('height', d => Math.max(1, d.y1 - d.y0))
      .attr('fill', d => color(d.name))
      .on('mouseover', (evt, d) => showTip(
        `<div class="tip-row"><span class="tip-muted">${escape(cols[colOf(d.name)].label)}</span><span>${escape(pct(d.name, d.value || 0))}</span></div>`
        + `<div><b>${escape(strip(d.name))}</b></div>`
        + `<div class="tip-row"><span class="tip-muted">${metric}</span><span>${escape(fmtWeight(d.value || 0))}</span></div>`
        + `<div class="tip-row"><span class="tip-muted">${fromConns ? 'connections' : 'flows'}</span><span>${(count.get(d.name) || 0).toLocaleString()}</span></div>`
        + `<div class="tip-hint">${hint}</div>`, evt))
      .on('mousemove', moveTip).on('mouseout', hideTip)
      .on('click', (evt, d) => { filter([strip(d.name)]); hideTip(); });
    node.append('text').attr('class', 'sankey-label')
      .attr('x', d => d.x0 < width / 2 ? d.x1 + 6 : d.x0 - 6).attr('y', d => (d.y1 + d.y0) / 2).attr('dy', '0.35em')
      .attr('text-anchor', d => d.x0 < width / 2 ? 'start' : 'end')
      .text(d => { const l = strip(d.name); return l.length > 36 ? l.slice(0, 34) + '…' : l; });
    // Swapped in whole: the old drawing stays until the new one is ready.
    host.replaceChildren(svg.node());
  }

  // syncSankeyFilterPill mirrors the flows table's filter into the
  // dismissable pill next to the Sankey title. Called from renderFlows so
  // it stays in sync whether the filter was set by typing, by clicking a
  // Sankey node/link, or by clicking the pill itself to clear.
  // The Traffic Overview draws the same Sankey in its own row (overview.js).
  window.renderTrafficSankey = s => renderFlowsSankey(s.flows, s.conntrack);
  function syncSankeyFilterPill(raw) {
    const pill = document.getElementById('sankey-filter-pill');
    const text = document.getElementById('sankey-filter-pill-text');
    if (!pill || !text) return;
    const v = (raw || '').trim();
    if (!v) {
      pill.classList.remove('is-active');
      return;
    }
    text.textContent = 'filter: ' + v;
    pill.classList.add('is-active');
  }

  // scanDevice probes a device for the ports a connection can use.
  async function scanDevice(ip) {
    showToast('Scanning ' + ip + '…');
    const r = await post('/api/device/scan', { ip });
    const protos = (r && r.protocols) || [];
    showToast(protos.length ? ip + ' offers ' + protos.map(p => p.toUpperCase()).join(', ') : ip + ' has no connection port open');
  }
  // deviceForHost is a device in the form convertToHosts takes.
  const deviceForHost = d => ({ ip: d.ip, mac: d.mac_type === 'randomized' ? '' : d.mac, hostname: d.hostname || d.sys_name, vendor: d.vendor, ports: d.open_ports, os: d.os || d.device_type });
  // A resolved field's cell says where its value comes from on hover.
  const sourced = (d, attr, text) => { const s = document.createElement('span'); s.textContent = text || ''; const p = d.provenance?.[attr]; if (p && text) s.title = window.provenanceText?.(p) || ''; return s; };
  // Devices found on the networks; Scan and Connect are row actions.
  let devicesTable = null;
  // openDeviceRow opens a device beside the list, with previous and next
  // in the order the list shows.
  function openDeviceRow(d) {
    const k = d.id || d.ip;
    devicesTable?.open(k);
    window.openDevice?.(k, { position: devicesTable?.position(k), step: delta => { const n = devicesTable?.next(k, delta); if (n) openDeviceRow(n); },
      onClose: () => devicesTable?.open('') });
  }
  function renderDevices(rows) {
    devicesTable = liveTable('devices-body', {
      url: '#/live/devices',
      // A device is its ID: it keeps its row when its address changes. The
      // first column opens what every source said about it.
      id: 'devices', rowKey: d => d.id || d.ip, sort: [{ id: 'ip', desc: false }], facets: ['vendor', 'os_family', 'device_type'],
      href: d => '#/live/devices?open=' + encodeURIComponent(d.id || d.ip),
      onOpen: d => openDeviceRow(d),
      empty: { key: 'inventory.devices' },
      bulk: [{ label: 'Make hosts…', run: rows => window.convertToHosts(rows.map(deviceForHost)) },
        { label: 'Merge…', run: rows => window.openMerge?.(rows) }],
      actions: d => [
        { label: window.hostFor?.(d.ip, d.mac, d.id) ? 'Add to its host…' : 'Make a host…', run: () => window.convertToHosts([deviceForHost(d)]) },
        // J6: the host form, filled from the device, offers its DNS
        // records, reservation and services with it.
        ...(window.hostFor?.(d.ip, d.mac, d.id) ? [] : [{ label: 'Make a host with DNS and DHCP…',
          run: () => window.newHostFrom?.({ name: d.hostname || d.sys_name || '', addresses: d.addresses?.length ? d.addresses : [d.ip],
            mac: d.mac_type === 'randomized' ? '' : d.mac, devices: d.id ? [d.id] : [] }) }]),
        ...(d.merge_id ? [{ label: 'Separate…', run: () => window.separateDevices?.(d.merge_id) }] : []),
        { label: 'Scan open ports', run: () => scanDevice(d.ip) },
        ...addrActions(d.ip),
        ...(d.protocols || []).map(p => ({ label: 'Connect with ' + p.toUpperCase(),
          run: () => window.open('/api/connect?host=' + encodeURIComponent(d.ip) + '&proto=' + encodeURIComponent(p)
            + '&port=' + encodeURIComponent(portForProto(p, d.open_ports)), '_blank', 'noopener') })),
      ],
      columns: [
        { key: 'ip', label: 'Address', type: 'address', aliases: ['addr'], copy: true, cell: d => addrCell(d.ip, d.ip_label) },
        { key: 'hostname', label: 'Name', aliases: ['host'], truncate: 40, cell: d => sourced(d, 'name', d.hostname) },
        { key: 'os', label: 'System', truncate: 32, cell: d => sourced(d, 'os', d.os) },
        { key: 'device_type', label: 'Kind', type: 'exact', cell: d => sourced(d, 'kind', d.device_type) },
        { key: 'os_family', label: 'OS family', type: 'exact', hidden: true },
        { key: 'switch_port', label: 'Plugged in', value: d => d.switch_port ? `${d.switch || ''} ${d.switch_port}`.trim() : '',
          cell: d => sourced(d, 'switch_port', d.switch_port ? `${d.switch || ''} ${d.switch_port}${d.vlan ? ' · VLAN ' + d.vlan : ''}`.trim() : '') },
        { key: 'nac_role', label: 'NAC role', type: 'exact', hidden: true },
        // The device ↔ host link (docs/webui-concept-4.md §2.4).
        { key: 'managed', label: 'Managed as', type: 'exact', value: d => window.hostFor?.(d.ip, d.mac, d.id)?.name || '',
          cell: d => { const h = window.hostFor?.(d.ip, d.mac, d.id); if (!h) { const s = document.createElement('span'); s.className = 'dim'; s.textContent = 'not a host'; return s; }
            const l = document.createElement('a'); l.href = '#/hosts/' + h.id; l.textContent = h.name; return l; } },
        { key: 'vendor', label: 'Vendor', type: 'exact', value: d => d.vendor || (d.mac_type === 'randomized' ? 'randomized MAC' : ''), truncate: 36 },
        { key: 'open_ports', label: 'Open ports', type: 'port', aliases: ['port'], value: d => (d.open_ports || []).map(String), mono: true },
        { key: 'protocols', label: 'Connect with', type: 'exact', value: d => (d.protocols || []).map(p => p.toUpperCase()) },
      ],
    });
    devicesTable?.set(rows || []);
    // The suggestions follow the list, at most every 30 s.
    if (Date.now() - (renderDevices.suggested || 0) > 30000) { renderDevices.suggested = Date.now(); window.refreshDeviceSuggestions?.(); }
  }

  // neighStateClass maps a NUD state to a StatusBadge state. FAILED /
  // INCOMPLETE are the operationally bad states (gateway loss precursor).
  function neighStateClass(state) {
    if (state === 'REACHABLE' || state === 'PERMANENT' || state === 'NOARP') return 'on';
    if (state === 'FAILED' || state === 'INCOMPLETE') return 'off';
    return 'warn';
  }

  function renderNeighbours(rows, conflicts) {
    // Conflict banner: duplicate IPs are a hard local-network fault.
    const banner = document.getElementById('neigh-conflicts');
    if (banner) {
      if ((conflicts || []).length) {
        banner.style.display = '';
        banner.innerHTML = (conflicts || []).map(c =>
          statusHTML('off', 'Duplicate address ' + c.ip) + ' answered by '
          + escape((c.macs || []).join(', ')) + ' on ' + escape((c.devs || []).join(', '))
        ).join('<br>');
      } else {
        banner.style.display = 'none';
        banner.innerHTML = '';
      }
    }
    // Hosts that answer first; multicast and broadcast entries only on
    // request (state:NOARP), since they are not hosts.
    liveTable('neigh-body', {
      url: '#/live/neighbours',
      id: 'neighbours', rowKey: n => n.dev + ' ' + n.ip,
      sort: [{ id: 'conflict', desc: true }, { id: 'state', desc: false }, { id: 'ip', desc: false }], facets: ['state', 'dev'],
      rowClass: n => n.conflict ? 'bad' : '',
      empty: { key: 'inventory.neighbours' },
      columns: [
        { key: 'ip', label: 'Address', type: 'address', aliases: ['addr'], copy: true,
          cell: n => { const s = document.createElement('span'); s.append(n.ip); if (n.router) s.append(' ', stateCell('router')); return s; } },
        { key: 'mac', label: 'MAC', type: 'exact', mono: true, copy: true },
        { key: 'dev', label: 'Interface', type: 'exact', aliases: ['iface', 'if'] },
        { key: 'state', label: 'State', type: 'exact', cell: n => stateCell(n.state, neighStateClass(n.state)),
          sortValue: n => n.state === 'NOARP' ? 'z' : n.state },
        { key: 'conflict', label: 'Conflict', type: 'exact', value: n => n.conflict ? 'yes' : 'no', hidden: true },
        { key: 'family', label: 'Family', type: 'exact', hidden: true },
      ],
    })?.set((rows || []).map(n => ({ ...n })));
  }

  // portForProto returns the canonical port for a given protocol that the
  // device actually has open. Lets one-click Connect skip a port picker.
  function portForProto(proto, openPorts) {
    const order = {
      ssh:    [22],
      telnet: [23],
      rdp:    [3389, 3390],
      vnc:    [5900, 5901, 5800],
      http:   [80, 8080, 8081],
      https:  [443, 8443],
    };
    const candidates = order[proto] || [];
    const open = openPorts || [];
    for (const p of candidates) {
      if (open.includes(p)) return p;
    }
    // Fallback: any port that's open and not strictly mapped - empty so
    // the connect builder uses its protocol default.
    return '';
  }

  // wifiQualityScore mirrors the Go grade's scoreWiFi: blend RSSI with SNR and
  // the TX-failure rate so a strong-signal-but-failing link is scored honestly.
  // Returns 0..100, or null when the radio is unassociated / has no signal.
  function wifiQualityScore(w) {
    if (!w.associated || !w.signal_dbm) return null;
    const clamp = v => Math.max(0, Math.min(100, Math.round(v)));
    const comps = [clamp((w.signal_dbm + 90) / 30 * 100)];        // RSSI
    if (w.noise_dbm) comps.push(clamp((w.signal_dbm - w.noise_dbm - 10) / 20 * 100)); // SNR
    const tot = (w.tx_packets || 0) + (w.tx_failed || 0);
    if (tot >= 100) {                                             // TX-failure rate vs 5%
      const failPct = (w.tx_failed || 0) / tot * 100;
      const ratio = failPct / 5;
      comps.push(ratio <= 1 ? clamp(100 - 50 * ratio) : (ratio <= 2 ? clamp(50 - 50 * (ratio - 1)) : 0));
    }
    return Math.round(comps.reduce((a, b) => a + b, 0) / comps.length);
  }

  // apQualityScore mirrors the Go grade's APScore: how busy the channel is
  // (30 % or less is 100, 90 % is 0) and the clients' median signal.
  function apQualityScore(w) {
    const clamp = v => Math.max(0, Math.min(100, Math.round(v)));
    const comps = [];
    if (w.survey_ok) comps.push(clamp(100 - (w.channel_busy_pct - 30) * 100 / 60));
    const sig = (w.stations || []).map(s => s.signal_dbm).filter(Boolean).sort((a, b) => a - b);
    if (sig.length) comps.push(clamp((sig[Math.floor(sig.length / 2)] + 90) / 30 * 100));
    if (!comps.length) return null;
    return clamp(comps.reduce((a, b) => a + b, 0) / comps.length);
  }

  // wifiAPCard draws a radio that sends as an access point: the network,
  // the channel and how busy it is, and its clients (by MAC: who they
  // are is on the devices and users pages, for those allowed to see it).
  function wifiAPCard(w) {
    const q = apQualityScore(w);
    const badge = q === null ? '' : ' <span class="wifi-q ' + qualityClass(q) + '">' + q + '/100</span>';
    const st = w.stations || [];
    const sigCls = v => !v ? 'muted' : (v < -85 ? 'err' : (v < -75 ? 'warn' : 'ok'));
    const lines = [];
    lines.push('<div class="wifi-head"><b>' + escape(w.iface) + '</b> ' + statusHTML('on', 'Access point') + badge
      + ' <span class="muted">' + escape(w.hw_addr || '-') + '</span>'
      + (w.hw_addr ? ' <a class="btn btn-sm" href="#/live/netdev-device?id=' + encodeURIComponent(w.hw_addr) + '">Open the access point</a>' : '')
      + '</div>');
    lines.push('<dl class="wifi-grid">');
    lines.push('<dt>SSID</dt><dd>' + escape(w.ssid || '(unknown)') + '</dd>');
    if (w.frequency_mhz > 0) {
      const ch = w.channel_width_mhz > 0 ? (w.channel + ' (' + w.channel_width_mhz + ' MHz wide)') : String(w.channel);
      lines.push('<dt>Channel</dt><dd>' + escape(ch) + ' · ' + w.frequency_mhz + ' MHz · ' + escape(w.band) + '</dd>');
    }
    if (w.survey_ok) {
      const b = Math.round(w.channel_busy_pct);
      lines.push('<dt>Channel busy</dt><dd class="' + (b >= 70 ? 'warn' : '') + '">' + b + '%'
        + (w.noise_dbm ? ' · noise ' + Math.round(w.noise_dbm) + ' dBm' : '') + '</dd>');
    }
    if (w.tx_power_dbm > 0) lines.push('<dt>TX power</dt><dd>' + w.tx_power_dbm.toFixed(1) + ' dBm</dd>');
    lines.push('<dt>Clients</dt><dd>' + st.length + '</dd>');
    lines.push('</dl>');
    if (st.length) {
      const dur = ns => { const s = Math.floor((ns || 0) / 1e9); return s >= 3600 ? Math.floor(s / 3600) + 'h ' + Math.floor(s % 3600 / 60) + 'm' : (s >= 60 ? Math.floor(s / 60) + 'm' : s + 's'); };
      lines.push('<div class="table-wrap"><table class="wifi-clients"><thead><tr><th>Client</th><th>Signal</th><th>Bitrate tx / rx</th><th>Retries · failed</th><th>Traffic rx / tx</th><th>Connected</th></tr></thead><tbody>');
      for (const c of st) {
        lines.push('<tr><td class="mono">' + escape(c.mac) + '</td>'
          + '<td class="' + sigCls(c.signal_dbm) + '">' + (c.signal_dbm ? Math.round(c.signal_dbm) + ' dBm' : '-') + '</td>'
          + '<td>' + (c.tx_bitrate_mbps || 0).toFixed(1) + ' / ' + (c.rx_bitrate_mbps || 0).toFixed(1) + ' Mbit/s</td>'
          + '<td' + ((c.tx_failed || 0) > 0 ? ' class="warn"' : '') + '>' + (c.retries || 0) + ' · ' + (c.tx_failed || 0) + '</td>'
          + '<td>' + fmtBytes(c.rx_bytes || 0) + ' / ' + fmtBytes(c.tx_bytes || 0) + '</td>'
          + '<td>' + escape(dur(c.connected_ns)) + '</td></tr>');
      }
      lines.push('</tbody></table></div>');
    } else {
      lines.push('<div class="muted">no client connected</div>');
    }
    return '<div class="wifi-card">' + lines.join('') + '</div>';
  }

  function qualityClass(score) {
    if (score >= 85) return 'ok';
    if (score >= 60) return 'warn';
    return 'bad';
  }

  // setHTML replaces a card's markup only when it changed, so a push that
  // brings the same state leaves the card (and what is selected in it)
  // alone (ADR UI state U2.2).
  function setHTML(node, html) {
    if (node.dataset.html === html) return;
    node.dataset.html = html;
    node.innerHTML = html; // markup of this file's own, values escaped
  }

  // renderWiFiDetail draws the dedicated WiFi tab: a richer per-radio card with
  // a computed quality grade badge on top of the full counter set.
  function renderWiFiDetail(rows) {
    const host = document.getElementById('wifi-detail');
    if (!host) return;
    if (!rows || rows.length === 0) {
      setHTML(host, '<div class="muted">no wireless interfaces detected (no NICs under /sys/class/net/*/wireless). nl80211 needs CAP_NET_ADMIN - run with sudo or grant <code>setcap cap_net_admin+ep</code>.</div>');
      return;
    }
    setHTML(host, rows.map(w => {
      if (w.ap) return wifiAPCard(w);
      const assoc = w.associated;
      const headerClass = assoc ? 'wifi-card' : 'wifi-card idle';
      const q = wifiQualityScore(w);
      let badge = '';
      if (q !== null) {
        const cls = qualityClass(q);
        badge = '<span class="wifi-q ' + cls + '">' + q + '/100</span>';
      }
      const sigClass = !assoc || !w.signal_dbm ? 'muted'
        : (w.signal_dbm < -85 ? 'err' : (w.signal_dbm < -75 ? 'warn' : 'ok'));
      const lines = [];
      lines.push('<div class="wifi-head"><b>' + escape(w.iface) + '</b> '
        + (assoc ? statusHTML('on', 'Associated') : statusHTML('warn', 'Not associated'))
        + ' ' + badge
        + ' <span class="muted">' + escape(w.hw_addr || '-') + '</span>'
        + (w.source ? ' <span class="muted">(' + escape(w.source) + ')</span>' : '')
        + '</div>');
      if (!assoc) {
        lines.push('<div class="muted">radio is up but not joined to an AP - no SSID / channel / bitrate data</div>');
        return '<div class="' + headerClass + '">' + lines.join('') + '</div>';
      }
      lines.push('<dl class="wifi-grid">');
      lines.push('<dt>SSID</dt><dd>' + escape(w.ssid || '(unknown)') + '</dd>');
      lines.push('<dt>BSSID</dt><dd class="mono">' + escape(w.bssid || '-') + '</dd>');
      if (w.frequency_mhz > 0) {
        const ch = w.channel_width_mhz > 0 ? (w.channel + ' (' + w.channel_width_mhz + ' MHz wide)') : String(w.channel);
        lines.push('<dt>Channel</dt><dd>' + escape(ch) + ' · ' + w.frequency_mhz + ' MHz · ' + escape(w.band) + '</dd>');
      }
      const sigParts = ['<span class="' + sigClass + '">' + Math.round(w.signal_dbm) + ' dBm</span>'];
      if (w.signal_avg_dbm && w.signal_avg_dbm !== w.signal_dbm) sigParts.push('avg ' + Math.round(w.signal_avg_dbm));
      if (w.noise_dbm) sigParts.push('noise ' + Math.round(w.noise_dbm) + ' · SNR ' + Math.round(w.signal_dbm - w.noise_dbm) + ' dB');
      lines.push('<dt>Signal</dt><dd>' + sigParts.join(' · ') + '</dd>');
      if (w.tx_bitrate_mbps > 0 || w.rx_bitrate_mbps > 0) {
        lines.push('<dt>Bitrate</dt><dd>tx ' + w.tx_bitrate_mbps.toFixed(1) + ' Mbit/s · rx ' + w.rx_bitrate_mbps.toFixed(1) + ' Mbit/s</dd>');
      }
      if (w.tx_power_dbm > 0) lines.push('<dt>TX power</dt><dd>' + w.tx_power_dbm.toFixed(1) + ' dBm</dd>');
      if (w.link_quality > 0) {
        const max = w.link_quality_max || 70;
        lines.push('<dt>Quality</dt><dd>' + w.link_quality + '/' + max + ' (' + Math.round(w.link_quality / max * 100) + '%)</dd>');
      }
      const failHi = (w.tx_failed || 0) > 0 || (w.beacon_loss || 0) > 0;
      lines.push('<dt>Counters</dt><dd' + (failHi ? ' class="warn"' : '') + '>retries ' + (w.retries || 0)
        + ' · tx-failed ' + (w.tx_failed || 0) + ' · beacon-loss ' + (w.beacon_loss || 0) + '</dd>');
      if ((w.rx_bytes || 0) + (w.tx_bytes || 0) > 0) {
        lines.push('<dt>Station</dt><dd>rx ' + fmtBytes(w.rx_bytes) + ' (' + w.rx_packets + ' pkts) · tx ' + fmtBytes(w.tx_bytes) + ' (' + w.tx_packets + ' pkts)</dd>');
      }
      if (w.connected_for) lines.push('<dt>Up since</dt><dd>' + escape(w.connected_for) + ' ago</dd>');
      lines.push('</dl>');
      return '<div class="' + headerClass + '">' + lines.join('') + '</div>';
    }).join(''));
  }

  // Who is behind which address, as RADIUS accounting and peers report.
  // whoAt is the user bound to an address now (the live snapshot's
  // identities, ADR I5 in docs/design/identity): their name, or ''.
  function whoAt(addr) {
    const a = String(addr || '').replace(/^\[|\](:\d+)?$/g, '').replace(/:\d+$/, '');
    const b = (window.Testudo.liveState()?.identities || []).find(x => x.address === a);
    return b ? b.user : '';
  }
  // userCell shows that name as a pill to the user, filterable as user:.
  const userCol = (key, addr) => ({ key, label: 'User', type: 'exact', aliases: ['user'], value: r => whoAt(addr(r)),
    cell: r => { const u = whoAt(addr(r)); if (!u) return ''; const b = (window.Testudo.liveState()?.identities || []).find(x => x.user === u && x.user_id);
      return b ? pill('user', b.user_id, u) : el('span', { class: 'pill' }, Sheet.icon('user'), el('span', { class: 't', text: u })); } });
  function renderIdentities(rows) {
    liveTable('identities-body', {
      url: '#/live/devices', urlKey: 'identities',
      id: 'identities', rowKey: x => x.address, sort: [{ id: 'user', desc: false }], facets: ['source', 'confidence'],
      empty: { key: 'users.sessions' },
      columns: [
        { key: 'address', label: 'Address', type: 'address', aliases: ['addr', 'ip'], copy: true },
        { key: 'user', label: 'User', type: 'exact' },
        { key: 'group_names', label: 'Groups', type: 'exact', aliases: ['group'], value: x => (x.group_names || []).join(', ') },
        { key: 'source', label: 'Known from', type: 'exact', value: x => x.source + (x.device ? ' ' + x.device : '') },
        { key: 'confidence', label: 'Confidence', type: 'exact' },
        { key: 'since', label: 'Since', type: 'time' },
      ],
    })?.set(rows || []);
  }

  // Logged packets, newest first; each names the rule that logged it.
  function renderFirewallLog(rows) {
    const ep = (a, p) => a ? (p ? (a.includes(':') ? '[' + a + ']:' + p : a + ':' + p) : a) : '';
    const ruleCell = r => {
      if (!r.rule_id) return document.createTextNode(r.rule || '');
      const a = document.createElement('a');
      a.href = '#/filter-rules/' + r.rule_id;
      a.textContent = r.rule || r.rule_id;
      return a;
    };
    // A country as its code and name ("DE Germany"), empty when unknown.
    const countryWords = c => c ? `${c} ${window.Testudo?.ui?.countryName?.(c) || ''}`.trim() : '';
    liveTable('fw-log-body', {
      id: 'firewall-log', url: '#/live/logs', rowKey: r => [r.time, r.src, r.src_port, r.dst, r.dst_port, r.proto].join(' '),
      sort: [{ id: 'time', desc: true }], facets: ['action', 'rule', 'proto', 'src_country'],
      actions: r => connActions({ proto: r.proto, iface: r.in_iface, src: r.src, dst: r.dst, sport: r.src_port, dport: r.dst_port }),
      empty: { key: 'firewall.log' },
      columns: [
        { key: 'time', label: 'When', type: 'time' },
        { key: 'rule', label: 'Rule', type: 'exact', cell: ruleCell },
        { key: 'action', label: 'Action', type: 'exact' },
        { key: 'src', label: 'Source', type: 'address', aliases: ['addr', 'ip'], text: r => ep(r.src, r.src_port), copy: true },
        { key: 'dst', label: 'Destination', type: 'address', aliases: ['addr', 'ip'], text: r => ep(r.dst, r.dst_port), copy: true },
        userCol('user', r => r.src),
        { key: 'src_country', label: 'From country', type: 'exact', aliases: ['country'], text: r => countryWords(r.src_country) },
        { key: 'dst_country', label: 'To country', type: 'exact', aliases: ['country'], text: r => countryWords(r.dst_country) },
        { key: 'dst_port', label: 'Port', type: 'port', aliases: ['port'], hidden: true },
        { key: 'proto', label: 'Protocol', type: 'exact' },
        { key: 'in_iface', label: 'In', type: 'exact', aliases: ['in'] },
        { key: 'out_iface', label: 'Out', type: 'exact', aliases: ['out'] },
      ],
    })?.set(rows || []);
  }

  function renderRoutes(rows) {
    liveTable('routes-body', {
      id: 'routes', url: '#/live/kroutes', rowKey: r => [r.family, r.dst, r.gateway, r.iface, r.metric].join(' '),
      sort: [{ id: 'dst', desc: false }], facets: ['family', 'iface', 'proto'],
      empty: { key: 'firewall.routes' },
      columns: [
        { key: 'dst', label: 'Destination', type: 'address', aliases: ['to', 'net'], copy: true },
        { key: 'gateway', label: 'Gateway', type: 'address', aliases: ['via', 'gw'], copy: true },
        { key: 'iface', label: 'Interface', type: 'exact', aliases: ['dev', 'if'] },
        { key: 'family', label: 'Family', type: 'exact' },
        { key: 'proto', label: 'Learned from', type: 'exact', aliases: ['from'] },
        { key: 'metric', label: 'Metric', type: 'number' },
      ],
    })?.set(rows || []);
  }

  // renderWatcher mirrors the TUI's live/polled badge: the Interfaces and
  // Routes tables update the instant the kernel multicasts a change when the
  // RTNETLINK watcher is attached ("live"); if the subscription was refused it
  // falls back to the slow reconcile timer ("polled").
  function renderWatcher(w) {
    w = w || {};
    let html = '';
    if (w.mode === 'live') {
      const churn = (w.flap_rate || w.route_churn)
        ? ' · ' + Math.round(w.flap_rate || 0) + ' flaps/min, ' + Math.round(w.route_churn || 0) + ' route chg/min'
        : '';
      html = statusHTML('on', 'Live')
        + '<span class="muted"> push (sub-second)' + churn + '</span>';
    } else if (w.mode === 'polled') {
      html = statusHTML('warn', 'Polled')
        + '<span class="muted"> ' + escape(w.detail || 'Route changes are not watched: the routing table is read on each refresh') + '</span>';
    }
    ['ifaces-watcher', 'routes-watcher'].forEach(id => {
      const el = document.getElementById(id);
      if (el) setHTML(el, html);
    });
  }

  // ---- privileged access (Access tab) ----
  // Loaded when the tab is shown and again while it stays open whenever the
  // live stream reports a change of access (access_rev).
  let lastWG = [];
  function isPaneActive(name) {
    const p = document.querySelector('[data-pane="' + name + '"]');
    return !!(p && p.classList.contains('active'));
  }
  async function loadAccess() {
    let d;
    try { d = await api('/api/pam'); } catch (e) {
      const s = document.getElementById('pam-summary');
      if (s) s.textContent = 'unavailable: ' + (e.message || e);
      return;
    }
    if (!d) return;
    renderAccess(d);
  }
  function fmtWindow(g) {
    // A grant that waits has no end yet: its time starts when it comes
    // into force (ADR 0045).
    if (g.state === 'active' && (!g.ends_at || g.ends_at === '0001-01-01T00:00:00Z')) return (g.ttl_sec / 60) + ' min once in force';
    if (g.state === 'active') {
      const left = Math.max(0, Math.round((new Date(g.ends_at) - Date.now()) / 60000));
      return 'until ' + new Date(g.ends_at).toLocaleTimeString() + ' (' + left + ' min left)';
    }
    if (g.state === 'pending') return (g.ttl_sec / 60) + ' min requested';
    if (g.ended_at && g.ended_at !== '0001-01-01T00:00:00Z') return 'ended ' + new Date(g.ended_at).toLocaleString();
    return '-';
  }
  function renderAccess(d) {
    const ov = d.overview || {};
    // waitText says why a grant waits: the grant in its way and the policy.
    const waitText = g => {
      const w = (d.waiting || {})[g.id] || {}, other = (ov.grants || []).find(x => x.id === w.for);
      const what = other ? ((resById[other.resource_id] || {}).name || other.resource_id) : 'another grant of ' + g.user;
      return 'waiting while ' + what + ' is in force (one at a time' + (w.policy ? ' under ' + w.policy : '') + '); its time starts then';
    };
    const resById = {};
    (ov.resources || []).forEach(r => { resById[r.id] = r; });
    const summary = document.getElementById('pam-summary');
    if (summary) {
      const active = (ov.grants || []).filter(g => g.state === 'active').length;
      const pending = (ov.grants || []).filter(g => g.state === 'pending').length;
      const toDecide = Object.keys(d.decidable || {}).length;
      summary.textContent = d.me + ' (' + d.role + (d.mfa ? ', MFA' : '') + ') · ' + active + ' active · ' + pending + ' pending'
        + (toDecide ? ' (' + toDecide + ' for you to decide)' : '') + ' · tunnel ' + (ov.device || 'wg0');
    }
    const reqCard = document.getElementById('pam-request-card');
    if (reqCard) reqCard.hidden = !d.can_request;
    document.querySelectorAll('[data-pane="access"] [data-admin-only]').forEach(el => { el.hidden = !d.is_admin; });

    // A resource's address and its more targets (ADR 0041), the first two.
    const targets = r => { const t = [r.cidr, ...(r.more || [])].filter(Boolean); return t.slice(0, 2).join(', ') + (t.length > 2 ? ' +' + (t.length - 2) : ''); };
    const resOpts = (ov.resources || []).map(r => '<option value="' + escape(r.id) + '">' + escape(r.name) + ' (' + escape(targets(r)) + ')</option>').join('');
    ['pam-res'].forEach(id => {
      const sel = document.getElementById(id);
      if (!sel) return;
      const cur = sel.value;
      sel.innerHTML = resOpts || '<option value="">no resources yet</option>';
      if (cur) sel.value = cur;
    });

    // A button the page's click handler acts on (data-action).
    const act = (label, action, id, cls, title) => {
      const b = document.createElement('button');
      b.className = 'btn btn-sm' + (cls ? ' ' + cls : '');
      b.textContent = label;
      if (title) b.title = title;
      Object.assign(b.dataset, { action, id });
      return b;
    };
    const grantActions = g => {
      const res = resById[g.resource_id], mine = g.user === d.me, span = document.createElement('span');
      span.className = 'row-actions';
      // The server says which requests the caller may decide (never their own).
      if (g.state === 'pending' && (d.decidable || {})[g.id]) span.append(act('Approve', 'pam-approve', g.id, 'btn-primary'), act('Deny', 'pam-deny', g.id));
      // A grant that waits for another one under a policy's one at a time
      // (ADR 0045) opens nothing until that one ends.
      const waiting = !!(d.waiting || {})[g.id];
      if (g.state === 'active' && mine && !waiting) {
        const url = (d.launch_urls || {})[g.id];
        if (url) { const l = document.createElement('a'); l.className = 'btn btn-sm btn-primary'; l.href = url; l.target = '_blank'; l.rel = 'noopener'; l.textContent = 'Open session'; span.append(l); }
        if (res && res.kind === 'ssh') span.append(act('Sign SSH key', 'pam-ssh-cert', g.id, '', 'Sign your SSH public key for this grant window'));
      }
      // The recordings of a grant's sessions through the managed gateway,
      // played on the session page (who sees this tab may view access).
      if (d.gateway === 'managed' && g.state !== 'pending' && res && (res.kind === 'ssh' || res.kind === 'rdp')) {
        const l = document.createElement('a'); l.className = 'btn btn-sm'; l.href = '/console/session?play=1&grant=' + encodeURIComponent(g.id);
        l.target = '_blank'; l.rel = 'noopener'; l.textContent = 'Recordings'; span.append(l);
      }
      if ((g.state === 'active' || g.state === 'pending') && (mine || d.can_approve)) span.append(act(g.state === 'active' ? 'Revoke' : 'Withdraw', 'pam-revoke', g.id, 'btn-danger-outline'));
      return span;
    };
    liveTable('pam-grants-body', {
      url: '#/live/access', urlKey: 'grants',
      id: 'grants', rowKey: g => g.id, sort: [{ id: 'state', desc: false }, { id: 'id', desc: true }], facets: ['state', 'user'],
      rowClass: g => g.break_glass ? 'bad' : '',
      empty: { key: 'access.grants' },
      columns: [
        { key: 'id', label: 'Grant', type: 'exact', mono: true, text: g => g.id.replace('grant-', '') + (g.break_glass ? ' break-glass' : '') + (g.ticket ? ' ' + g.ticket : '') },
        { key: 'user', label: 'User', type: 'exact' },
        { key: 'resource', label: 'Resource', type: 'exact', value: g => (resById[g.resource_id] || {}).name || g.resource_id },
        // A grant that waits says for which grant and under which policy.
        { key: 'state', label: 'State', type: 'exact', value: g => ((d.waiting || {})[g.id] ? 'waiting' : g.state),
          sortValue: g => ({ pending: 0, active: 1, waiting: 2 })[(d.waiting || {})[g.id] ? 'waiting' : g.state] ?? 3,
          cell: g => (d.waiting || {})[g.id]
            ? stateCell(waitText(g), 'warn')
            : stateCell(g.state + (g.end_reason ? ': ' + g.end_reason : ''), g.state === 'active' ? 'on' : g.state === 'pending' ? 'warn' : '') },
        { key: 'window', label: 'Window', value: g => fmtWindow(g) },
        { key: 'approved_by', label: 'Approved by', type: 'exact' },
        { key: 'seen', label: 'Seen', value: g => g.observed_flows ? g.observed_flows + ' flows, ' + TQ.bytes(g.observed_bytes) : '' },
        { key: 'justification', label: 'Why', hidden: true, truncate: 80 },
        { key: 'do', label: '', value: () => '', filter: false, cell: grantActions },
      ],
    })?.set(ov.grants || []);

    const chain = document.getElementById('pam-chain');
    if (chain) {
      // One check per member: each keeps and chains its own log.
      const chains = (ov.chains && ov.chains.length) ? ov.chains
        : [{ member: '', checked: ov.chain_checked, broken_at: ov.chain_broken_at }];
      const bad = chains.some(c => c.broken_at || c.error);
      chain.textContent = chains.map(c => (c.member ? c.member + ': ' : '')
        + (c.error ? 'not checked (' + c.error + ')' : c.broken_at ? 'broken at row ' + c.broken_at : c.checked + ' events verified')).join(' · ');
      chain.className = statusClass(bad ? 'off' : 'on');
    }
    const caEl = document.getElementById('pam-ssh-ca');
    if (caEl) {
      caEl.textContent = d.ssh_ca_key ? d.ssh_ca_key + '   # ' + d.ssh_ca_fp : 'SSH CA unavailable' + (d.ssh_ca_error ? ': ' + d.ssh_ca_error : '');
    }
    const prevEl = document.getElementById('pam-ssh-previous');
    if (prevEl) {
      // Keys of this member from before the CA was the cluster's: still
      // trusted where they were installed, no longer signing.
      const p = d.ssh_ca_previous || {};
      const lines = [p.user && 'user CA (TrustedUserCAKeys): ' + p.user, p.host && 'host CA (known_hosts): ' + p.host].filter(Boolean);
      prevEl.hidden = !lines.length;
      prevEl.querySelector('pre').textContent = lines.join('\n');
    }
    const khEl = document.getElementById('pam-known-hosts');
    if (khEl) khEl.textContent = d.ssh_known_hosts || 'no ssh resource has a host key yet';
    const hostKeys = document.getElementById('pam-host-keys');
    if (hostKeys) {
      // One button per ssh resource with a host key: its host certificate.
      hostKeys.replaceChildren(...(d.ssh_host_keys || []).map(r => {
        const b = document.createElement('button');
        b.type = 'button';
        b.className = 'btn';
        b.dataset.action = 'pam-ssh-host-cert';
        b.dataset.id = r.id;
        b.textContent = 'Host certificate for ' + r.name;
        // The newest certificate's state (issue #13).
        const st = document.createElement('span');
        st.className = statusClass({ ok: 'on', expired: 'off', expiring: 'warn', stale: 'warn' }[r.state] || '');
        st.textContent = ' ' + (r.message || '') + ' ';
        const row = document.createElement('div');
        row.append(b, st);
        return row;
      }));
    }
    const brokerEl = document.getElementById('pam-broker');
    if (brokerEl) brokerEl.textContent = ({
      managed: 'Sessions open in the console through this node\'s guacd (remote gateway, managed); they are recorded when the gateway says so.',
      external: 'Sessions open in your Guacamole (remote gateway, external): a connection is copied for each grant.',
    })[d.gateway] || 'No remote gateway: SSH and RDP grants open the network path only. Add one under Access → Remote gateways.';
    liveTable('pam-events-body', {
      id: 'access-log', url: '#/live/access', rowKey: e => [e.ts, e.member, e.actor, e.action, e.grant_id].join(' '),
      sort: [{ id: 'ts', desc: true }], facets: ['action', 'actor', 'member'],
      empty: { key: 'access.events' },
      columns: [
        { key: 'ts', label: 'When', type: 'time' },
        { key: 'member', label: 'Member', type: 'exact' },
        { key: 'actor', label: 'Who', type: 'exact', aliases: ['who', 'user'] },
        { key: 'action', label: 'What', type: 'exact' },
        { key: 'grant_id', label: 'Grant', type: 'exact', mono: true, text: e => (e.grant_id || '').replace('grant-', '') },
        { key: 'detail', label: 'Detail', truncate: 100 },
      ],
    })?.set(ov.events || []);
  }

  // ---- identity ----
  // me is the logged-in user as reported by /api/me; the role decides which
  // admin-only cards render. The server enforces every permission regardless.
  let me = null;
  const roleNames = m => (m.roles?.length ? m.roles.join(', ') : m.role);
  async function loadMe() {
    try {
      me = await api('/api/me');
    } catch (_) { me = null; }
    // The audit log names people: its tab only for whoever may read it.
    const audit = !!me?.can_read_audit;
    document.documentElement.toggleAttribute('data-no-audit', !audit);
    if (!audit) document.querySelectorAll('.logs-cats [data-cat="audit"], [data-logcat="audit"]').forEach(e => { e.hidden = true; });
    const badge = document.getElementById('me-badge');
    if (badge) {
      // The user's roles by name (#157); the old level only without them.
      badge.textContent = me ? `${me.user} (${roleNames(me)})` : '';
      badge.title = me && !me.tls ? 'plain HTTP - enable --tls-auto before exposing this UI' : (me && me.mfa_enrolled ? 'Signed in with MFA' : 'Signed in without MFA');
    }
    // The scope (AppShell): node, its role in a cluster, a health dot.
    const scope = document.getElementById('ctx-scope');
    if (scope && me?.node) {
      const n = me.node;
      scope.replaceChildren(Object.assign(document.createElement('i'), { className: 'dot ' + (n.Healthy ? 'dot-success' : 'dot-warning') }),
        Object.assign(document.createElement('span'), { className: 'scope-node', textContent: n.Node, translate: false }),
        Object.assign(document.createElement('span'), { className: 'subtle', textContent: '· ' + n.Role + (n.Healthy ? '' : ' · degraded') }));
      scope.title = `${n.Node}: ${n.Role}, ${n.Healthy ? 'healthy' : 'degraded'}, Testudo ${n.Version}`;
      scope.hidden = false;
    }
    loadPhones();
    const sum = document.getElementById('me-summary');
    if (sum && me) sum.textContent = `${me.user} (${roleNames(me)})` + (me.mfa_enrolled ? ', MFA enrolled' : ', no MFA');
    document.querySelectorAll('[data-admin-only]').forEach(el => { el.hidden = !(me && me.role === 'admin'); });
    document.body.dataset.role = me ? me.role : '';
  }

  // showTOTP renders a one-shot otpauth:// URI (and a QR when an encoder is on
  // the page). Nothing here is sent back to the server.
  function showTOTP(uri) {
    const box = document.getElementById('totp-result');
    if (!box) return;
    if (!uri) { box.hidden = true; return; }
    document.getElementById('totp-uri').textContent = uri;
    renderQR(document.getElementById('totp-qr'), uri, 200);
    box.hidden = false;
    box.scrollIntoView({ block: 'nearest' });
  }
  // My phones (ADR 0042): the caller's paired phones and a pairing code,
  // shown as a QR code for five minutes.
  async function loadPhones() {
    const list = document.getElementById('me-phones');
    if (!list) return;
    let phones = [];
    try { phones = await api('/api/v1/me/devices') || []; } catch (_) { /* none to show */ }
    list.replaceChildren(...(phones.length ? phones.map(p => {
      const li = document.createElement('li');
      li.className = 'row';
      li.append(Object.assign(document.createElement('span'), { textContent: `${p.name} (${p.platform})${p.disabled ? ' · disabled' : ''}` }));
      const b = Object.assign(document.createElement('button'), { type: 'button', className: 'btn btn-danger-outline', textContent: 'Unpair' });
      Object.assign(b.dataset, { action: 'me-phone-unpair', id: p.id, name: p.name });
      li.append(b);
      return li;
    }) : [Object.assign(document.createElement('li'), { className: 'muted', textContent: 'No phone is paired.' })]));
  }
  let phoneTimer = null;
  function showPhonePair(r) {
    const box = document.getElementById('phone-pair');
    if (!box || !r) return;
    document.getElementById('phone-pair-code').textContent = r.code;
    renderQR(document.getElementById('phone-pair-qr'), r.uri, 240);
    document.querySelector('#phone-pair-qr svg')?.setAttribute('aria-label', 'QR code to scan with the Testudo app');
    const left = document.getElementById('phone-pair-left');
    const until = new Date(r.expires_at).getTime();
    clearInterval(phoneTimer);
    const tick = () => {
      const s = Math.max(0, Math.round((until - Date.now()) / 1000));
      left.textContent = s ? `good for ${Math.floor(s / 60)}:${String(s % 60).padStart(2, '0')}` : 'expired: pair again for a new code';
      if (!s) { clearInterval(phoneTimer); box.querySelector('#phone-pair-qr').replaceChildren(); loadPhones(); }
    };
    tick();
    phoneTimer = setInterval(tick, 1000);
    box.hidden = false;
    box.scrollIntoView({ block: 'nearest' });
  }

  function hideTOTP() {
    const box = document.getElementById('totp-result');
    if (box) box.hidden = true;
  }

  function renderFirewallPolicy(p) {
    const mode = document.getElementById('fw-policy-mode');
    const summary = document.getElementById('fw-policy-summary');
    if (!mode) return;
    if (!p) {
      mode.textContent = 'unavailable';
      summary.textContent = 'netops not initialized - the packet filter cannot be read';
      return;
    }
    if (!p.has_policy) {
      mode.textContent = 'no firewall policy in the model: nothing is filtered';
      mode.className = '';
    } else {
      mode.textContent = p.enforce ? 'Default deny: only what the rules allow passes' : 'Default allow: what no rule blocks passes';
      mode.className = p.enforce ? statusClass('on') : statusClass('warn');
    }
    const bits = [];
    bits.push(p.rule_count + ' rule' + (p.rule_count === 1 ? '' : 's'));
    bits.push(p.in_sync ? 'Applied' : 'Not applied: the firewall differs from the configuration and is being applied again');
    if (!p.writes_allowed) bits.push('Changes are off on this node (read-only)');
    if (p.policy) bits.push('policy ' + p.policy);
    if (p.error) bits.push('error: ' + p.error);
    summary.textContent = bits.join(' · ');
    summary.className = p.in_sync && !p.error ? 'muted' : 'muted warn';
  }

  // actionCell is a rule's action: what stops traffic in red.
  function actionCell(action) {
    const s = document.createElement('span');
    s.className = 'act act-' + (action || '').toLowerCase();
    s.textContent = (action || '').toLowerCase();
    return s;
  }
  // The firewall as loaded: the model's rules with their counters, the
  // kernel's tables and chains, every kernel rule with its counter.
  function renderFirewall(rules, system, ruleCounters) {
    liveTable('fw-rules-body', {
      url: '#/live/diagnostics',
      id: 'fw-running-rules', rowKey: r => r.id, sort: [{ id: 'packets', desc: true }], facets: ['action', 'direction', 'owner'],
      href: r => '#/filter-rules/' + encodeURIComponent(r.id),
      rowClass: r => r.enabled ? '' : 'dim',
      empty: { key: 'firewall.rules' },
      columns: [
        { key: 'name', label: 'Rule', type: 'exact' },
        { key: 'action', label: 'Action', type: 'exact', cell: r => actionCell(r.action) },
        { key: 'direction', label: 'Direction', type: 'exact' },
        { key: 'match', label: 'Match', mono: true, truncate: 80, value: r => r.match || 'any' },
        { key: 'owner', label: 'Owner', type: 'exact' },
        { key: 'packets', label: 'Packets', type: 'number', aliases: ['hits'], text: r => Number(r.packets || 0).toLocaleString() },
        { key: 'bytes', label: 'Bytes', type: 'bytes' },
      ],
    })?.set(rules || []);

    const chains = [];
    (system || []).forEach(t => (t.chains || []).forEach(c => chains.push({ family: t.family, table: t.name, ...c })));
    liveTable('fw-system-body', {
      url: '#/live/diagnostics', urlKey: 'system',
      id: 'fw-chains', rowKey: c => [c.family, c.table, c.name].join(' '), sort: [{ id: 'table', desc: false }, { id: 'name', desc: false }],
      facets: ['family', 'table'], empty: { key: 'firewall.tables' },
      columns: [
        { key: 'table', label: 'Table', type: 'exact' },
        { key: 'name', label: 'Chain', type: 'exact' },
        { key: 'hook', label: 'Hook', type: 'exact' },
        { key: 'type', label: 'Type', type: 'exact' },
        { key: 'family', label: 'Family', type: 'exact' },
        { key: 'rules', label: 'Rules', type: 'number' },
      ],
    })?.set(chains);

    // Every kernel rule; those that stop traffic and match most first.
    const resetCell = r => {
      if (!r.has_counter) {
        const s = document.createElement('span');
        s.className = 'muted';
        s.title = 'A rule made outside Testudo has no counter; recreate it in the model to count it';
        s.textContent = 'no counter';
        return s;
      }
      const b = document.createElement('button');
      b.className = 'btn btn-sm';
      b.textContent = 'Reset';
      Object.assign(b.dataset, { action: 'fw-reset', family: r.family, table: r.table, chain: r.chain, handle: String(r.handle) });
      return b;
    };
    liveTable('fw-rules-counter-body', {
      url: '#/live/diagnostics', urlKey: 'counters',
      id: 'fw-kernel-rules', rowKey: r => [r.family, r.table, r.chain, r.handle].join(' '),
      sort: [{ id: 'blocking', desc: true }, { id: 'packets', desc: true }], facets: ['chain', 'verdict'],
      empty: { key: 'firewall.kernel' },
      columns: [
        { key: 'chain', label: 'Chain', type: 'exact', text: r => r.family + '/' + r.table + '/' + r.chain },
        { key: 'handle', label: 'Handle', type: 'number', hidden: true },
        { key: 'match', label: 'Match', mono: true, truncate: 80, value: r => r.match || 'any' },
        { key: 'verdict', label: 'Verdict', type: 'exact', cell: r => actionCell(r.verdict || '') },
        { key: 'blocking', label: 'Stops traffic', type: 'exact', value: r => r.blocking ? 'yes' : 'no', hidden: true },
        { key: 'packets', label: 'Packets', type: 'number', aliases: ['hits'], text: r => r.has_counter ? Number(r.packets || 0).toLocaleString() : '' },
        { key: 'bytes', label: 'Bytes', type: 'bytes', text: r => r.has_counter ? TQ.bytes(r.bytes || 0) : '' },
        { key: 'reset', label: 'Counter', value: () => '', cell: resetCell, filter: false },
      ],
    })?.set(ruleCounters || []);
  }

  function renderNAT(rows) {
    liveTable('nat-body', {
      url: '#/live/diagnostics', urlKey: 'nat',
      id: 'nat-running', rowKey: n => n.id, sort: [{ id: 'packets', desc: true }], facets: ['direction'],
      href: n => '#/nat-rules/' + encodeURIComponent(n.id), rowClass: n => n.enabled ? '' : 'dim',
      empty: { key: 'firewall.nat' },
      columns: [
        { key: 'name', label: 'NAT rule', type: 'exact' },
        { key: 'direction', label: 'Direction', type: 'exact' },
        { key: 'match', label: 'Match', mono: true, truncate: 80, value: n => n.match || 'any' },
        { key: 'packets', label: 'Packets', type: 'number', aliases: ['hits'], text: n => Number(n.packets || 0).toLocaleString() },
        { key: 'bytes', label: 'Bytes', type: 'bytes' },
      ],
    })?.set(rows || []);
  }

  // translatedTo says where address translation sent a connection.
  function translatedTo(f) {
    if (!f.natted) return '';
    const parts = [];
    if (f.reply_src && f.reply_src !== f.orig_dst) parts.push('to ' + f.reply_src + (f.reply_sport ? ':' + f.reply_sport : ''));
    if (f.reply_dst && f.reply_dst !== f.orig_src) parts.push('from ' + f.reply_dst + (f.reply_dport ? ':' + f.reply_dport : ''));
    return parts.join(', ');
  }
  // countText shows a kernel counter, or why there is none (ADR flow
  // counters C1, C2): not counted, approximate on the fast path.
  function countText(f, v) {
    if (v == null) return 'not counted';
    if (f.counters === 'unavailable') return 'not available';
    return (f.counters === 'approximate' ? '≈ ' : '') + TQ.bytes(v);
  }
  // sourceLine names where a view's figures come from and when (C5).
  function sourceLine(id, text, note) {
    const el = document.getElementById(id);
    if (!el) return;
    const t = new Date().toLocaleTimeString([], { hour: '2-digit', minute: '2-digit', second: '2-digit', hourCycle: 'h23' });
    el.textContent = `Source: ${text} · ${t}` + (note ? ` · ${note}` : '');
  }
  function renderConntrack(ct, allowWrite) {
    ct = ct || {};
    const uncounted = (ct.flows || []).filter(f => f.bytes == null).length;
    const fast = (ct.flows || []).filter(f => f.counters === 'approximate').length;
    sourceLine('conntrack-source', 'connection tracking, IP bytes, out from the client and in to it',
      [uncounted ? `${uncounted} sessions not counted: connection accounting was off when they began` : '',
        fast ? `${fast} on the fast path: their counts lag (≈)` : ''].filter(Boolean).join(' · '));
    // Utilisation gauge: live entries / nf_conntrack_max.
    const gauge = document.getElementById('conntrack-util');
    if (gauge) {
      if (ct.max > 0) {
        const pct = Math.min(100, Math.round((ct.count / ct.max) * 100));
        const cls = pct >= 95 ? 'off' : pct >= 80 ? 'warn' : 'on';
        setHTML(gauge, statusHTML(cls, pct + ' % full') + ' '
          + '<span class="muted">' + ct.count + ' / ' + ct.max + ' entries</span>');
      } else {
        setHTML(gauge, '<span class="muted">The session table is not available on this node</span>');
      }
    }
    // actButton is a button the page's click handler acts on (data-action).
    const actButton = (label, data, opts) => {
      const b = document.createElement('button');
      b.className = 'btn btn-sm' + (opts && opts.danger ? ' btn-danger-outline' : '');
      b.textContent = label;
      if (opts && opts.disabled) { b.disabled = true; b.title = opts.disabled; }
      Object.assign(b.dataset, data);
      return b;
    };
    liveTable('conntrack-body', {
      id: 'connections', url: '#/live/sessions', rowKey: f => [f.proto, f.orig_src, f.orig_sport, f.orig_dst, f.orig_dport].join(' '),
      sort: [{ id: 'bytes', desc: true }], facets: ['proto', 'state', 'natted'],
      empty: { key: 'traffic.connections' },
      actions: f => connActions({ proto: f.proto, src: f.orig_src, dst: f.orig_dst, sport: f.orig_sport, dport: f.orig_dport }),
      columns: [
        { key: 'proto', label: 'Protocol', type: 'exact', text: f => (f.proto || '').toUpperCase() },
        { key: 'src', label: 'Source', type: 'address', aliases: ['addr', 'ip'], value: f => f.orig_src, text: f => f.orig_src + ':' + f.orig_sport, copy: true },
        { key: 'dst', label: 'Destination', type: 'address', aliases: ['addr', 'ip'], value: f => f.orig_dst, text: f => f.orig_dst + ':' + f.orig_dport, copy: true },
        userCol('user', f => f.orig_src),
        { key: 'port', label: 'Port', type: 'port', value: f => String(f.orig_dport), hidden: true },
        // What translation made of the connection: its destination when the
        // reply comes from elsewhere (DNAT), its source when the reply goes
        // elsewhere (SNAT); the reply tuple itself is not what was sent.
        { key: 'natted', label: 'Translated to', type: 'exact', value: f => translatedTo(f) },
        { key: 'state', label: 'State', type: 'exact' },
        { key: 'bytes', label: 'Bytes', type: 'bytes', value: f => f.bytes ?? -1, text: f => countText(f, f.bytes) },
        { key: 'bytes_out', label: 'Out', type: 'bytes', value: f => f.bytes_out ?? -1, text: f => countText(f, f.bytes_out), hidden: true },
        { key: 'bytes_in', label: 'In', type: 'bytes', value: f => f.bytes_in ?? -1, text: f => countText(f, f.bytes_in), hidden: true },
        { key: 'timeout_sec', label: 'Expires in', type: 'duration', text: f => f.timeout_sec + ' s' },
        { key: 'flush', label: 'Session', value: () => '', filter: false,
          cell: f => actButton('Kill session', { action: 'ct-flush', flow: JSON.stringify(f) },
            allowWrite ? { danger: true } : { disabled: 'Allow changes on this node (Settings, This node) to end sessions' }) },
      ],
    })?.set(ct.flows || []);
  }

  function renderTCPDump(rows) {
    const b = (label, action, id, danger) => {
      const x = document.createElement('button');
      x.className = 'btn btn-sm' + (danger ? ' btn-danger-outline' : '');
      x.textContent = label;
      Object.assign(x.dataset, { action, id });
      return x;
    };
    liveTable('td-body', {
      url: '#/live/tcpdump',
      id: 'captures', rowKey: j => j.id, sort: [{ id: 'state', desc: false }, { id: 'id', desc: true }], facets: ['state', 'iface'],
      empty: { key: 'traffic.captures' },
      columns: [
        { key: 'id', label: 'Capture', type: 'exact', mono: true },
        { key: 'state', label: 'State', type: 'exact', sortValue: j => j.state === 'running' ? 0 : j.state === 'failed' ? 1 : 2,
          cell: j => stateCell(j.full ? 'full (max size)' : j.state, j.state === 'running' ? 'on' : j.state === 'failed' ? 'off' : '') },
        { key: 'iface', label: 'Interface', type: 'exact', aliases: ['if'] },
        { key: 'bytes', label: 'Size', type: 'bytes' },
        { key: 'filter', label: 'Filter', mono: true, value: j => j.filter || 'any', truncate: 60 },
        { key: 'output_path', label: 'File', mono: true, truncate: 40, copy: true },
        { key: 'do', label: '', value: () => '', filter: false,
          cell: j => {
            if (j.state === 'running') return b('Stop', 'td-stop', j.id);
            const box = document.createElement('span');
            box.className = 'row-actions';
            if (j.bytes > 0) {
              const a = document.createElement('a');
              a.className = 'btn btn-sm';
              a.href = '/api/tcpdump/download?id=' + encodeURIComponent(j.id);
              a.setAttribute('download', '');
              a.textContent = 'Download';
              box.append(a);
            }
            box.append(b('Remove', 'td-remove', j.id, true));
            return box;
          } },
      ],
    })?.set(rows || []);
  }

  // Alerts: the worst first, then the newest.
  function renderAlerts(rows) {
    liveTable('alerts-body', {
      id: 'alerts', url: '#/live/alerts', rowKey: a => a.ts + ' ' + a.severity + ' ' + a.message,
      sort: [{ id: 'severity', desc: true }, { id: 'ts', desc: true }], facets: ['severity'],
      empty: { key: 'status.alerts' },
      columns: [
        { key: 'severity', label: 'Severity', type: 'exact', aliases: ['sev'], sortValue: a => SEV_RANK[a.severity] || 0,
          cell: a => severityBadge(a.severity) },
        { key: 'ts', label: 'When', type: 'time', aliases: ['time', 'since'] },
        { key: 'message', label: 'What', truncate: 160 },
      ],
    })?.set(rows || []);
  }

  function renderCapture(c) {
    const pill = document.getElementById('capture-pill');
    pill.textContent = c.running ? 'Capture on' : 'Capture off';
    pill.className = statusClass(c.running ? 'on' : '');
    document.getElementById('capture-ifaces').textContent =
      c.running ? (c.ifaces && c.ifaces.length ? c.ifaces.join(', ') : 'auto-discover') : '';
  }

  function renderIPFIX(view) {
    const el = document.getElementById('ipfix-status');
    if (!view) { el.textContent = 'IPFIX export: –'; return; }
    let line = view.enabled ? 'on' : 'off';
    if (view.dialed) line += ' · dialed ' + view.endpoint;
    if (view.last_send) line += ' · last send ' + view.last_send;
    if (view.last_err) line += ' · failed: ' + view.last_err;
    el.textContent = 'IPFIX export: ' + line;
  }

  let settingsLoaded = false;
  function renderSettings(t) {
    if (!t) return;
    // Filled once; after that the checkbox is the operator's until saved.
    if (settingsLoaded) return;
    settingsLoaded = true;
    document.getElementById('s-allow').checked = !!t.allow_netops_write;
  }

  // ---- History tab ---------------------------------------------------
  // The history view is opt-in (loaded when the tab is clicked or the
  // user hits Refresh). It is not part of the live stream because past
  // sessions don't change between page loads.
  function fmtDuration(ms) {
    if (!ms || ms <= 0) return 'running';
    const s = Math.round(ms / 1000);
    if (s < 60) return s + 's';
    const m = Math.floor(s / 60), rem = s % 60;
    if (m < 60) return m + 'm ' + rem + 's';
    const h = Math.floor(m / 60);
    return h + 'h ' + (m % 60) + 'm';
  }
  // Past sessions: a row opens the session's timeline below.
  async function loadHistory() {
    const t = liveTable('history-body', {
      url: '#/live/history',
      id: 'sessions', live: false, rowKey: x => x.id, sort: [{ id: 'started_at', desc: true }],
      href: x => '#/live/history?open=' + encodeURIComponent(x.id), onOpen: x => openHistorySession(x.id),
      empty: { key: 'replay.sessions' },
      columns: [
        { key: 'id', label: 'Session', type: 'exact', mono: true, truncate: 22 },
        { key: 'started_at', label: 'Started', type: 'time', aliases: ['started'] },
        { key: 'ended_at', label: 'Ended', type: 'time', aliases: ['ended'], text: x => x.ended_at ? TQ.ago(x.ended_at) : 'running' },
        { key: 'duration_ms', label: 'Length', type: 'number', aliases: ['length'], text: x => fmtDuration(x.duration_ms) },
        { key: 'targets', label: 'Probe targets', type: 'address', aliases: ['target'] },
      ],
    });
    if (!t) return;
    t.loading();
    try {
      const list = await api('/api/sessions');
      t.set(Array.isArray(list) ? list : []);
    } catch (e) {
      t.error('The sessions could not be loaded: ' + (e.message || e), loadHistory);
    }
  }

  // A session's timeline: its anomalies and the snapshots taken.
  async function openHistorySession(id) {
    if (!id) return;
    const card = document.getElementById('history-detail-card');
    const title = document.getElementById('history-detail-title');
    const meta = document.getElementById('history-detail-meta');
    const inspect = document.getElementById('history-inspect-card');
    inspect.hidden = true;
    card.hidden = false;
    title.textContent = 'Session ' + id;
    meta.textContent = '';
    const anomalies = liveTable('history-anomalies-body', {
      url: '#/live/history', urlKey: 'anomalies',
      id: 'session-anomalies', live: false, rowKey: a => [a.ts, a.severity, a.message].join(' '),
      sort: [{ id: 'ts', desc: false }], facets: ['severity'],
      empty: { key: 'replay.anomalies' },
      columns: [
        { key: 'ts', label: 'When', type: 'time' },
        { key: 'severity', label: 'Severity', type: 'exact', sortValue: a => SEV_RANK[a.severity] || 0,
          cell: a => severityBadge(a.severity) },
        { key: 'message', label: 'What', truncate: 160 },
      ],
    });
    const snapshots = liveTable('history-snapshots-body', {
      url: '#/live/history', urlKey: 'snapshots',
      id: 'session-snapshots', live: false, rowKey: e => String(e.id), sort: [{ id: 'ts', desc: false }], facets: ['kind'],
      empty: { key: 'replay.snapshots' },
      columns: [
        { key: 'id', label: 'Snapshot', type: 'number', mono: true },
        { key: 'kind', label: 'Kind', type: 'exact' },
        { key: 'ts', label: 'When', type: 'time' },
        { key: 'inspect', label: '', value: () => '', filter: false, cell: e => {
          const b = document.createElement('button');
          b.className = 'btn btn-sm';
          b.textContent = 'Inspect';
          Object.assign(b.dataset, { action: 'history-snapshot', id: String(e.id) });
          return b;
        } },
      ],
    });
    anomalies?.loading();
    snapshots?.loading();
    try {
      const d = await api('/api/session/detail?id=' + encodeURIComponent(id));
      if (!d) return;
      meta.textContent = (d.ended_at
        ? `Started ${TQ.absolute(d.started_at)}, ended ${TQ.absolute(d.ended_at)}, ${fmtDuration(d.duration_ms)} long. `
        : `Started ${TQ.absolute(d.started_at)}, still running. `) + `Probe targets: ${(d.targets || []).join(', ') || 'none'}.`;
      anomalies?.set(d.anomalies || []);
      snapshots?.set(d.snapshots || []);
    } catch (e) {
      const msg = 'The session could not be loaded: ' + (e.message || e);
      anomalies?.error(msg, () => openHistorySession(id));
      snapshots?.error(msg);
    }
  }

  async function inspectSnapshot(id) {
    if (!id) return;
    const card = document.getElementById('history-inspect-card');
    const title = document.getElementById('history-inspect-title');
    const body = document.getElementById('history-inspect-body');
    // The last snapshot stays, marked, until this one is there.
    const stop = card.hidden || !body.textContent ? Feedback.later(body, 6) : Feedback.updating(body);
    card.hidden = false;
    try {
      const r = await api('/api/session/snapshot?id=' + encodeURIComponent(id));
      stop();
      if (!r) return;
      title.textContent = 'Snapshot #' + r.id + ' · ' + r.kind + ' · ' + r.ts;
      body.textContent = r.payload || '(empty payload)';
    } catch (e) {
      stop();
      body.textContent = 'The snapshot could not be read: ' + (e.message || e);
    }
  }

  // ---- Refresh loop ----
  // Every push updates the snapshot, but only the visible pane renders:
  // hidden panes (the d3 Sankey layout above all) cost nothing until they
  // are opened, and a tab switch renders from the last snapshot at once.
  // The stream closes while the browser tab is in the background.
  let refreshing = false;
  let lastThresholds = {};
  let lastSnap = null;
  const PANE_RENDERERS = {
    flows: s => {
      renderCapture(s.capture || { running: false, ifaces: [] });
      renderFlows(s.flows);
      renderFlowsSankey(s.flows, s.conntrack);
    },
    talkers:   s => renderTalkers(s.top_hosts, s.top_processes, s.top_services),
    devices:   s => { renderDevices(s.devices); renderIdentities(s.identities); },
    neighbours: s => renderNeighbours(s.neighbours, s.ip_conflicts),
    wifi:      s => renderWiFiDetail(s.wifi),
    kroutes:   s => { renderRoutes(s.routes); renderWatcher(s.watcher); },
    // The raw state of the kernel, read-only; the object pages show what
    // each object does.
    diagnostics: s => { renderFirewall(s.model_rules, s.firewall, s.firewall_rules); renderNAT(s.model_nat); },
    sessions:  s => renderConntrack(s.conntrack, s.thresholds && s.thresholds.allow_netops_write),
    logs:      s => { renderFirewallLog(s.firewall_log); renderHostAudit(s.audit); },
    tcpdump:   s => renderTCPDump(s.tcpdump),
    alerts:    s => renderAlerts(s.anomalies),
    health:    s => renderHealth(s.subsystems, s.privsep),
    settings:  s => renderIPFIX(s.ipfix),
  };
  function activePaneName() {
    const p = document.querySelector('.pane.active');
    return p ? p.dataset.pane : 'dashboard';
  }
  function renderActive() {
    const fn = lastSnap && PANE_RENDERERS[activePaneName()];
    if (!fn) return;
    try { fn(lastSnap); } catch (e) { console.error('render failed', e); }
  }

  // The live views are pushed: /api/live sends the whole snapshot once and
  // then only the parts that changed, as the engine has news. refresh()
  // fetches it once, right after an action of this page.
  function showSnap() {
    const snap = lastSnap;
    lastThresholds = snap.thresholds || {};
    document.getElementById('session-id').textContent = snap.session || '-';
    document.getElementById('uptime').textContent = snap.uptime || '-';
    const upTop = document.getElementById('uptime-top');
    if (upTop) upTop.textContent = snap.uptime || '-';
    // Pulse the topbar live indicator on every push so the operator can
    // see the stream is actually breathing.
    const dot = document.getElementById('live-dot');
    if (dot) {
      dot.classList.remove('pulse', 'stale');
      dot.textContent = 'live';
      void dot.offsetWidth;
      dot.classList.add('pulse');
    }
    // Always, whatever pane is open: the firewall policy renderer carries
    // the commit-confirm, and the one-shot form prefills must land once.
    renderFirewallPolicy(snap.firewall_policy);
    renderSettings(snap.thresholds);
    lastWG = snap.wireguard || [];
    // Paused: the snapshot is kept and counted; the views get it on Resume.
    if (window.Testudo.paused) {
      window.Testudo.waiting++;
      document.dispatchEvent(new CustomEvent('testudo:live-held'));
    } else renderActive();
    // Every other live view reads it from the live store (D4).
    window.Testudo.storesReady.then(st => st.live.set(snap));
  }
  window.Testudo.onResume?.(() => { if (lastSnap) renderActive(); });
  function markStale() {
    // Say so instead of silently showing the last snapshot as if live.
    const dot = document.getElementById('live-dot');
    if (dot) { dot.classList.add('stale'); dot.textContent = 'offline'; }
  }

  async function refresh() {
    if (refreshing) return;
    refreshing = true;
    try {
      const snap = await api('/api/snapshot');
      if (!snap) return;
      lastSnap = snap;
      showSnap();
    } catch (e) {
      console.error('refresh failed', e);
      markStale();
    } finally {
      refreshing = false;
    }
  }

  let live = null;
  let liveRetry = null;
  function connectLive() {
    if (live || document.hidden) return;
    const es = new EventSource('/api/live');
    live = es;
    es.addEventListener('snapshot', ev => {
      lastSnap = JSON.parse(ev.data);
      showSnap();
      if (isPaneActive('access')) loadAccess();
    });
    es.addEventListener('patch', ev => {
      if (!lastSnap) return;
      const p = JSON.parse(ev.data);
      for (const k of Object.keys(p)) {
        if (p[k] === null) delete lastSnap[k]; else lastSnap[k] = p[k];
      }
      showSnap();
      if ('access_rev' in p && isPaneActive('access')) loadAccess();
    });
    es.addEventListener('end', () => { disconnectLive(); window.toLogin(); });
    es.onerror = () => {
      markStale();
      // The browser retries a dropped connection by itself; a refused one
      // (the session is gone, the server restarted) is closed for good.
      if (es.readyState !== EventSource.CLOSED) return;
      disconnectLive();
      clearTimeout(liveRetry);
      liveRetry = setTimeout(async () => {
        const res = await fetch('/api/me').catch(() => null);
        if (res && res.status === 401) { window.toLogin(); return; }
        connectLive();
      }, 3000);
    };
  }
  function disconnectLive() {
    if (live) { live.close(); live = null; }
  }
  // A hidden tab needs no pushes; it gets the whole snapshot when it shows.
  document.addEventListener('visibilitychange', () => {
    if (document.hidden) disconnectLive(); else connectLive();
  });

  // Live-update text filters without re-fetching.

  // Sankey filter pill: clears the flows' filter text. Same handler
  // for click and keyboard activation (Enter / Space) so the pill is usable
  // without a mouse.
  const sankeyPill = document.getElementById('sankey-filter-pill');
  if (sankeyPill) {
    const clearFlowFilter = () => { flowsTable()?.setText(''); };
    sankeyPill.addEventListener('click', clearFlowFilter);
    sankeyPill.addEventListener('keydown', (e) => {
      if (e.key === 'Enter' || e.key === ' ') { e.preventDefault(); clearFlowFilter(); }
    });
  }
  // Sankey controls re-render immediately; aggregation runs on the most-recent
  // flow snapshot, so we don't need to refetch.
  ['sankey-metric', 'sankey-topn', 'sankey-view'].forEach(id => {
    const el = document.getElementById(id);
    if (el) el.addEventListener('change', renderActive);
  });

  document.getElementById('logout').addEventListener('click', async () => {
    const res = await fetch('/api/logout', { method: 'POST' });
    // A session from the identity provider is ended there as well.
    let next = '/login';
    if (res.status === 200) { try { next = (await res.json()).logout_url || next; } catch { /* stay local */ } }
    window.location.href = next;
  });

  connectLive();
  loadMe();
})();
