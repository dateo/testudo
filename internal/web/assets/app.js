// Testudo web UI - single-page app with full feature parity to the TUI.
// All mutations POST JSON to /api/<feature>/<verb>; the snapshot endpoint
// returns the unified state that drives every read view.
(function () {
  'use strict';

  // ---- Tab switching ----
  const tabs = document.querySelectorAll('.tab');
  const panes = document.querySelectorAll('.pane');
  const viewTitle = document.getElementById('view-title');
  tabs.forEach(btn => btn.addEventListener('click', () => {
    tabs.forEach(b => {
      const on = b === btn;
      b.classList.toggle('active', on);
      // aria-current marks the active nav item for assistive tech.
      if (on) b.setAttribute('aria-current', 'page');
      else b.removeAttribute('aria-current');
    });
    const target = btn.dataset.tab;
    panes.forEach(p => p.classList.toggle('active', p.dataset.pane === target));
    // Reflect the active view in the content topbar (label = nav text).
    if (viewTitle) viewTitle.textContent = btn.textContent.trim();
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

  // ---- Toast ----
  const toast = document.getElementById('toast');
  let toastTimer = null;
  function showToast(msg, isErr) {
    toast.textContent = msg;
    toast.classList.toggle('error', !!isErr);
    toast.classList.add('show');
    if (toastTimer) clearTimeout(toastTimer);
    toastTimer = setTimeout(() => toast.classList.remove('show'), 3500);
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
      window.location.href = '/login';
      return null;
    }
    if (!res.ok) {
      const text = await res.text();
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
        if (!confirm('BREAK GLASS: immediate access without policy or approval, loudly logged. Continue?')) return;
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
        const reason = prompt('Reason for denying ' + btn.dataset.id + ':');
        if (reason === null) return;
        await post('/api/pam/deny', { grant_id: btn.dataset.id, reason });
        showToast('grant denied');
        await loadAccess();
        break;
      }
      case 'pam-revoke': {
        const reason = prompt('Reason for revoking ' + btn.dataset.id + ' (live connections will be cut):');
        if (reason === null) return;
        await post('/api/pam/revoke', { grant_id: btn.dataset.id, reason });
        showToast('grant revoked');
        await loadAccess();
        break;
      }
      case 'pam-ssh-cert': {
        const pub = prompt('Paste your SSH public key (contents of ~/.ssh/id_ed25519.pub). It is signed for this grant only:');
        if (!pub) return;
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
      // ---- identity: my account + user management (admin) ----
      case 'me-passwd':
        await post('/api/me/passwd', { current: val('me-cur'), new: val('me-new') });
        showToast('password changed');
        clearInputs(['me-cur', 'me-new']);
        break;
      case 'me-totp-enroll': {
        const pw = prompt('Confirm your password to enroll an authenticator app:');
        if (!pw) return;
        const r = await post('/api/me/totp/enroll', { password: pw });
        showTOTP(r && r.otpauth);
        loadMe();
        break;
      }
      case 'me-totp-disable': {
        const pw = prompt('Confirm your password to disable MFA:');
        if (!pw) return;
        await post('/api/me/totp/disable', { password: pw });
        showToast('MFA disabled');
        hideTOTP();
        loadMe();
        break;
      }
      case 'fw-reset': {
        if (!confirm('Reset counter on ' + btn.dataset.table + '/' + btn.dataset.chain + ' handle ' + btn.dataset.handle + '?')) return;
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
        if (!confirm('Flush ' + f.proto + ' flow ' + f.orig_src + ':' + f.orig_sport + ' -> ' + f.orig_dst + ':' + f.orig_dport + '?')) return;
        await post('/api/conntrack/flush', {
          proto: f.proto,
          orig_src: f.orig_src,
          orig_dst: f.orig_dst,
          orig_sport: f.orig_sport,
          orig_dport: f.orig_dport,
          natted: f.natted,
        });
        showToast('conntrack flow flushed');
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
        if (!confirm('Delete capture ' + btn.dataset.id + ' (file will be removed)?')) return;
        await post('/api/tcpdump/remove', { id: btn.dataset.id });
        showToast('capture removed');
        break;
      case 'device-nmap-scan': {
        const target = val('nmap-target');
        if (!target) { showToast('enter an IP or CIDR to scan'); break; }
        showToast('nmap scanning ' + target + '… (this can take a minute)');
        btn.disabled = true;
        try {
          const r = await post('/api/device/nmap-scan', { target });
          const n = (r && r.discovered) || 0;
          showToast(n
            ? 'nmap found ' + n + ' host' + (n === 1 ? '' : 's') + ' on ' + target
            : 'nmap found no hosts on ' + target);
          await refresh();
        } catch (e) {
          showToast('nmap scan failed: ' + e.message);
        } finally {
          btn.disabled = false;
        }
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
          showToast('baseline reset failed: ' + e.message);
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
    const u = ['B', 'KiB', 'MiB', 'GiB', 'TiB'];
    let i = 0; let v = n;
    while (v >= 1024 && i < u.length - 1) { v /= 1024; i++; }
    return v.toFixed(i === 0 ? 0 : 1) + ' ' + u[i];
  }
  function fmtUs(us) {
    // A negative latency is a "no sample" sentinel from the probe layer
    // (e.g. math.MinInt64), never a measurement.
    if (!us || us < 0) return '-';
    if (us < 1000) return us + 'µs';
    return (us / 1000).toFixed(1) + 'ms';
  }
  // Negotiated link speed (decimal, like ethtool / sysfs).
  function fmtMbps(mbps) {
    if (!mbps || mbps <= 0) return '-';
    if (mbps >= 1000) {
      const g = mbps / 1000;
      return (g % 1 === 0 ? g.toFixed(0) : g.toFixed(1)) + ' Gbps';
    }
    return mbps + ' Mbps';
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
  const KIND_ORDER = { icmp: 0, tcp: 1, http: 2 };
  // Alert threshold per probe kind, in ms. HTTP uses the TTFB comfort level
  // the grade scores against.
  function targetThreshold(kind) {
    if (kind === 'http') return 500;
    return Number(lastThresholds.rtt_ms) || 150;
  }

  function gradeLetter(score) {
    if (score >= 85) return 'A';
    if (score >= 70) return 'B';
    if (score >= 60) return 'C';
    if (score >= 50) return 'D';
    return 'F';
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
    Stab:       'Interface stability. Kernel error/drop ratio, unreachable-neighbour ratio, and link-flap / default-route churn from the netlink watcher (2/min comfort).',
    WiFi:       'Wireless link quality across associated radios. Blends RSSI (−60 dBm great, −90 unusable), signal-to-noise ratio, and the TX-failure rate - so a strong signal that keeps failing still scores low.',
    NAT:        'Connection-tracking pressure. Live conntrack entries ÷ nf_conntrack_max; near saturation new connections fail host-wide (70% comfort).',
    Congestion: 'Per-flow TCP retransmission rate from tcp_info (INET_DIAG/eBPF), byte-weighted so busy flows dominate. Threshold: your Retransmissions setting.',
    Throughput: 'Achievable speed. The best download/upload observed recently (while transferring) vs your configured expected link speed; reaching ~90% of the rated speed scores 100. Set Expected down/up in Settings - left unset or idle, this dimension shows no data. (Firewall DROP velocity is intentionally not part of the grade - a blocked packet is policy, not quality.)',
  };
  // GRADE_SCORING is appended to every tooltip: the shared 0–100 mapping.
  const GRADE_SCORING = ' - Scored 100 at zero, 50 at the comfort threshold, 0 at twice the threshold. Dimensions with no measurements yet are excluded from the overall grade.';

  function renderGrade(g) {
    const badge = document.getElementById('grade-badge');
    const hasData = g.has_data !== false;
    badge.textContent = hasData ? (g.letter || '-') : '?';
    badge.className = 'grade-badge ' + (hasData ? gradeLetter(g.score || 0) : 'nodata');
    document.getElementById('grade-score').textContent = hasData ? (g.score || 0) : 'no data';
    document.getElementById('grade-verdict').textContent = g.verdict || '-';
    const bars = document.getElementById('grade-bars');
    // Sub-scores listed in g.no_data produced no measurements yet -
    // render them as an empty hatched track so the operator can see they
    // were excluded from the overall grade instead of contributing a fake 100.
    const noData = new Set(g.no_data || []);
    const rows = [
      ['Loss',       g.loss_score],
      ['RTT',        g.rtt_score],
      ['Throughput', g.throughput_score],
      ['Congestion', g.congestion_score],
      ['DNS',        g.dns_score],
      ['LAN',        g.lan_score],
      ['Stab',       g.stab_score],
      ['Jitter',     g.jitter_score],
      ['HTTP',       g.http_score],
      ['WiFi',       g.wifi_score],
      ['NAT',        g.nat_score],
    ];
    setHTML(bars, rows.map(([label, score]) => {
      let tip = escape(GRADE_HELP[label] || '') + GRADE_SCORING;
      if (label === 'Loss' && g.loss_has_tcp) {
        tip += escape(' - now: ICMP ' + (g.loss_icmp_pct || 0).toFixed(1) + '%, TCP retrans '
          + (g.loss_tcp_pct || 0).toFixed(1) + '%, conn-fail ' + (g.loss_conn_fail_rate || 0).toFixed(1) + '/s.');
      }
      const attrs = ' data-tip="' + tip + '" tabindex="0"';
      if (noData.has(label)) {
        return '<div class="grade-bar is-nodata"' + attrs + '>'
          + '<span>' + escape(label) + '</span>'
          + '<div class="grade-bar-track"></div>'
          + '<span class="grade-bar-value">no data</span>'
          + '</div>';
      }
      // A healthy dimension stays graphite; colour is for the ones to look at.
      const color = score >= 85 ? 'var(--fg-dim)'
                 : score >= 70 ? 'var(--accent-yellow)'
                 : score >= 60 ? 'var(--accent-orange)'
                 :              'var(--accent-red)';
      return '<div class="grade-bar"' + attrs + '>'
        + '<span>' + escape(label) + '</span>'
        + '<div class="grade-bar-track"><div class="grade-bar-fill" style="width:' + (score || 0) + '%;background:' + color + '"></div></div>'
        + '<span class="grade-bar-value">' + (score || 0) + '</span>'
        + '</div>';
    }).join(''));
    renderQualityContext(g);
    // Self-health badge: a degraded core signal collector means the grade is
    // measured with reduced coverage - flag it so an A isn't read as "all good".
    const sh = document.getElementById('grade-selfhealth');
    if (sh) {
      if (g.self_health_degraded) {
        sh.textContent = '⚠ measuring with reduced coverage';
        sh.className = 'grade-selfhealth warn';
      } else if (g.self_health_state && g.self_health_state !== 'ok') {
        sh.textContent = 'some subsystems degraded';
        sh.className = 'grade-selfhealth muted';
      } else {
        sh.textContent = '';
        sh.className = 'grade-selfhealth';
      }
    }
  }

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
      id: 'subsystems', rowKey: x => x.name, sort: [{ id: 'state', desc: false }, { id: 'name', desc: false }], facets: ['state'],
      rowClass: x => x.state === 'failed' ? 'bad' : x.state === 'ok' ? 'dim' : '',
      empty: { text: 'No subsystems registered yet.' },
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
      empty: { text: 'No privileged changes to the host recorded.' },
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

  // renderQualityContext renders the baseline early-warning, bufferbloat letter,
  // and ISP-isolation verdict beneath the grade bars (mirrors the TUI card).
  function renderQualityContext(g) {
    const el = document.getElementById('grade-context');
    if (!el) return;
    const lines = [];
    if (g.has_baseline) {
      const r = (g.baseline_ratio || 0).toFixed(1);
      if (g.baseline_penalty > 0) {
        lines.push('<div class="grade-ctx warn">Baseline: ' + r + '× normal &#9650; (grade &minus;' + g.baseline_penalty + ', early warning)</div>');
      } else if (g.baseline_ratio <= 0.66) {
        lines.push('<div class="grade-ctx ok">Baseline: ' + r + '× normal &#9660; (better than usual)</div>');
      } else {
        lines.push('<div class="grade-ctx muted">Baseline: ' + r + '× normal (&#8776; usual for this hour)</div>');
      }
    }
    if (g.has_bufferbloat) {
      const cls = bufferbloatClass(g.bufferbloat_grade);
      lines.push('<div class="grade-ctx">Bufferbloat: <span class="bb-grade ' + cls + '">' + escape(g.bufferbloat_grade) + '</span> <span class="muted">(idle-vs-loaded latency)</span></div>');
    }
    if (g.has_fault) {
      const cls = (g.fault_layer && g.fault_layer !== 'none') ? 'warn' : 'ok';
      lines.push('<div class="grade-ctx ' + cls + '">' + escape(g.fault_verdict || '') + '</div>');
    }
    // Active-traffic connection faults (mirror the TUI dashboard penalty lines).
    if (g.pmtu_blackhole) {
      lines.push('<div class="grade-ctx bad">&#9888; PMTU black-hole detected (&minus;' + (g.pmtu_penalty || 0) + ') &mdash; a flow is retransmitting without progress</div>');
    }
    if (g.connect_stall) {
      lines.push('<div class="grade-ctx bad">&#9888; ' + (g.stalled_connects || 0) + ' connection(s) failing to establish (&minus;' + (g.connect_penalty || 0) + ') &mdash; stuck in TCP handshake (SYN_SENT)</div>');
    }
    if (g.conn_reset_spike) {
      lines.push('<div class="grade-ctx bad">&#9888; connections dropping at ' + (g.conn_reset_rate || 0).toFixed(1) + '/s (&minus;' + (g.reset_penalty || 0) + ') &mdash; refused/failed connects + resets</div>');
    }
    if (g.send_stall) {
      lines.push('<div class="grade-ctx warn">&#9888; ' + (g.send_stalls || 0) + ' connection(s) send-stalled (&minus;' + (g.stall_penalty || 0) + ') &mdash; peer zero-window or path blocked</div>');
    }
    if (g.ephemeral_exhaustion) {
      lines.push('<div class="grade-ctx bad">&#9888; ephemeral ports ' + ((g.ephemeral_util || 0) * 100).toFixed(0) + '% used (&minus;' + (g.ephemeral_penalty || 0) + ') &mdash; new outbound connections may start failing</div>');
    }
    el.innerHTML = lines.join('');
  }

  function bufferbloatClass(letter) {
    if (letter === 'A' || letter === 'A+' || letter === 'A-') return 'ok';
    if (letter === 'B' || letter === 'B+') return 'warn';
    if (letter === 'C') return 'warn';
    return 'bad';
  }

  // ---- Dashboard KPI strip --------------------------------------------
  // Aggregates snapshot fields into four compact rows of headline metrics.
  // Each tile picks its own ok/warn/err state so degradation is visible
  // without reading the numbers.
  function kpiTile(label, value, opts) {
    opts = opts || {};
    // A zero or "none" is drawn quiet, so the figures that matter stand out.
    const state = (opts.state ? ' ' + opts.state : '') + (/^(0|0 %|0 B|none|-|n\/a)$/i.test(String(value).trim()) ? ' quiet' : '');
    const arrow = opts.arrow
      ? '<span class="kpi-arrow ' + opts.arrow + '">' + (opts.arrow === 'down' ? '&darr;' : '&uarr;') + '</span>'
      : '';
    const sub = opts.sub ? '<div class="kpi-sub">' + opts.sub + '</div>' : '';
    return ''
      + '<div class="kpi-tile' + state + '">'
      +   '<div class="kpi-label">' + arrow + escape(label) + '</div>'
      +   '<div class="kpi-value">' + value + '</div>'
      +   sub
      + '</div>';
  }

  function renderKpis(snap) {
    const thr = snap.thresholds || {};

    // --- Network: aggregate Rx/Tx across non-loopback interfaces -------
    const bw = (snap.bandwidth || []).filter(b => b.iface !== 'lo');
    let curRx = 0, curTx = 0, peakRx = 0, peakTx = 0;
    for (const b of bw) {
      curRx  += (b.current_rx || 0);
      curTx  += (b.current_tx || 0);
      peakRx += (b.peak_rx    || 0);
      peakTx += (b.peak_tx    || 0);
    }
    // Negotiated link capacity of the upstream interface (the one carrying
    // the lowest-metric IPv4 default route). Summing every NIC would
    // double-count secondary NICs, USB adapters, bridges, etc.
    let uplinkIface = '';
    let uplinkMetric = Infinity;
    for (const r of (snap.routes || [])) {
      if (r.dst !== 'default') continue;
      if ((r.family || '').indexOf('6') !== -1) continue; // prefer v4
      const m = r.metric == null ? 0 : r.metric;
      if (m < uplinkMetric) { uplinkMetric = m; uplinkIface = r.iface; }
    }
    let linkMbps = 0;
    if (uplinkIface) {
      const i = (snap.ifaces || []).find(x => x.name === uplinkIface);
      if (i && (i.speed_mbps || 0) > 0) linkMbps = i.speed_mbps;
    }
    const linkSub = linkMbps > 0
      ? ' · ' + uplinkIface + ' link ' + fmtMbps(linkMbps)
      : '';
    document.getElementById('kpi-network').innerHTML = ''
      + kpiTile('Download', fmtBytes(curRx) + '/s', {
          arrow: 'down', sub: 'peak ' + fmtBytes(peakRx) + '/s' + linkSub })
      + kpiTile('Upload', fmtBytes(curTx) + '/s', {
          arrow: 'up', sub: 'peak ' + fmtBytes(peakTx) + '/s' + linkSub });

    // --- Health: live observability ------------------------------------
    const tel = snap.telemetry || {};
    const rttMs = tel.worst_rtt_ms || 0;
    const rttThr = thr.rtt_ms || 150;
    const rttState = rttMs <= 0 ? '' : (rttMs > rttThr * 2 ? 'err' : (rttMs > rttThr ? 'warn' : 'ok'));
    const rtx = tel.worst_rtx || 0;
    const rtxThr = thr.retransmissions_pct || 5;
    const rtxState = rtx <= 0 ? '' : (rtx > rtxThr * 2 ? 'err' : (rtx > rtxThr ? 'warn' : 'ok'));
    const ct = snap.conntrack || {};
    const ctUtil = (ct.max && ct.count) ? (ct.count / ct.max * 100) : 0;
    const ctState = ctUtil > 90 ? 'err' : (ctUtil > 70 ? 'warn' : '');

    // Connection-establishment / teardown health from the TCP telemetry source.
    let connVal = 'OK', connState = 'ok', connSub = 'connects healthy';
    if (tel.connect_stall) {
      connVal = (tel.stalled_conn || 0) + ' stalled'; connState = 'err'; connSub = 'stuck in handshake (SYN_SENT)';
    } else if (tel.conn_reset_spike) {
      connVal = (tel.conn_fail_rate || 0).toFixed(1) + '/s'; connState = 'err'; connSub = 'refused/failed + resets';
    } else if (tel.send_stall) {
      connVal = (tel.send_stalls || 0) + ' frozen'; connState = 'warn'; connSub = 'zero-window / path blocked';
    } else if (tel.ephemeral_exhaust) {
      connVal = (tel.ephemeral_util * 100).toFixed(0) + '% ports'; connState = 'err'; connSub = 'ephemeral near-exhaustion';
    } else if (!tel.source) {
      connVal = '-'; connState = ''; connSub = 'no telemetry';
    }

    // System clock (NTP discipline).
    const clk = snap.clock || {};
    let clkVal = '-', clkState = '', clkSub = 'disabled';
    if (clk.enabled) {
      if (!clk.synchronised) {
        clkVal = 'unsynced'; clkState = 'err'; clkSub = 'no NTP discipline';
      } else {
        const off = Math.abs(clk.offset_ms || 0);
        clkVal = (clk.offset_ms || 0).toFixed(1) + ' ms';
        clkState = off >= 100 ? 'warn' : 'ok';
        clkSub = 'offset · synced';
      }
    }

    document.getElementById('kpi-health').innerHTML = ''
      + kpiTile('Active flows', String(tel.flows || 0), {
          sub: (tel.source || '-') + (tel.ebpf_available ? ' · eBPF' : '') })
      + kpiTile('Worst RTT', rttMs > 0 ? rttMs.toFixed(1) + ' ms' : '-', {
          state: rttState, sub: 'threshold ' + rttThr + ' ms' })
      + kpiTile('Worst retrans', rtx > 0 ? rtx.toFixed(2) + ' %' : '-', {
          state: rtxState, sub: 'threshold ' + rtxThr + ' %' })
      + kpiTile('Connections', connVal, { state: connState, sub: connSub })
      + kpiTile('Conntrack', ct.max ? (ct.count || 0) + ' / ' + ct.max : '-', {
          state: ctState, sub: ct.max ? ctUtil.toFixed(1) + ' % used' : 'no data' })
      + kpiTile('System clock', clkVal, { state: clkState, sub: clkSub });

    // --- Security: blocked traffic + structural faults -----------------
    const anomalies = snap.anomalies || [];
    const sev = { CRITICAL: 0, ERROR: 0, WARN: 0, INFO: 0 };
    for (const a of anomalies) if (sev[a.severity] !== undefined) sev[a.severity]++;
    const alertState = sev.CRITICAL ? 'err' : ((sev.ERROR || sev.WARN) ? 'warn' : (anomalies.length ? '' : 'ok'));
    const alertSub = sev.CRITICAL + ' crit · ' + sev.ERROR + ' err · ' + sev.WARN + ' warn';

    let fwDropPkts = 0, fwDropBytes = 0;
    for (const r of (snap.firewall_rules || [])) {
      if (r.blocking && r.has_counter) { fwDropPkts += (r.packets || 0); fwDropBytes += (r.bytes || 0); }
    }
    const conflicts = (snap.ip_conflicts || []).length;
    const conflictState = conflicts > 0 ? 'err' : '';

    document.getElementById('kpi-security').innerHTML = ''
      + kpiTile('Open alerts', String(anomalies.length), {
          state: alertState, sub: alertSub })
      + kpiTile('Firewall drops', fmtCount(fwDropPkts), {
          state: fwDropPkts > 0 ? 'warn' : '', sub: fmtBytes(fwDropBytes) + ' blocked' })
      + kpiTile('IP conflicts', String(conflicts), {
          state: conflictState, sub: conflicts > 0 ? 'duplicate L2 owners' : 'L2 clean' })
      + kpiTile('Port forwards', String((snap.model_nat || []).filter(n => n.direction === 'dnat').length), {
          sub: 'active DNAT rules' });

    // --- Infrastructure: inventory & link health -----------------------
    const ifaces = (snap.ifaces || []).filter(i => i.name !== 'lo');
    let ifErr = 0, ifDrop = 0;
    for (const i of ifaces) {
      ifErr  += (i.rx_errors  || 0) + (i.tx_errors  || 0);
      ifDrop += (i.rx_dropped || 0) + (i.tx_dropped || 0);
    }
    const ifErrState = ifErr > 0 ? 'warn' : 'ok';

    let worstSig = null;
    for (const w of (snap.wifi || [])) {
      if (!w.associated || !w.signal_dbm) continue;
      if (worstSig === null || w.signal_dbm < worstSig) worstSig = w.signal_dbm;
    }
    const sigState = worstSig === null ? '' : (worstSig < -80 ? 'err' : (worstSig < -70 ? 'warn' : 'ok'));

    const subs = snap.subsystems || [];
    const degraded = subs.filter(s => s.state && s.state !== 'running' && s.state !== 'ok').length;
    const subState = degraded > 0 ? (subs.some(s => s.core && s.state !== 'running' && s.state !== 'ok') ? 'err' : 'warn') : 'ok';

    document.getElementById('kpi-infra').innerHTML = ''
      + kpiTile('Devices online', String((snap.devices || []).length), {
          sub: 'discovered hosts' })
      + kpiTile('Iface errors', fmtCount(ifErr), {
          state: ifErrState, sub: fmtCount(ifDrop) + ' drops · ' + ifaces.length + ' iface' + (ifaces.length === 1 ? '' : 's') })
      + kpiTile('WiFi signal', worstSig === null ? '-' : worstSig.toFixed(0) + ' dBm', {
          state: sigState, sub: worstSig === null ? 'no associated radio' : 'worst of associated' })
      + kpiTile('Subsystems', (subs.length - degraded) + ' / ' + subs.length, {
          state: subState, sub: degraded === 0 ? 'all running' : degraded + ' degraded' });
  }

  // One row per interface with rx and tx on a shared scale, busiest first.
  // Interfaces that moved no bytes in the whole window (idle bridges, veths,
  // libvirt) collapse into one line instead of a wall of flat sparklines.
  function renderBandwidth(rows) {
    const el = document.getElementById('bandwidth-list');
    if (!rows || rows.length === 0) {
      setHTML(el, '<div class="muted">…awaiting first sample</div>');
      return;
    }
    const moved = b => (b.rx || []).some(v => v > 0) || (b.tx || []).some(v => v > 0)
      || (b.current_rx || 0) > 0 || (b.current_tx || 0) > 0;
    const load = b => (b.current_rx || 0) + (b.current_tx || 0);
    const peak = b => (b.peak_rx || 0) + (b.peak_tx || 0);
    const active = rows.filter(moved).sort((a, b) => (load(b) - load(a)) || (peak(b) - peak(a)));
    const idle = rows.filter(b => !moved(b)).map(b => b.iface).sort();
    let html = active.map(b => {
      const rx = fmtBytes(b.current_rx || 0) + '/s';
      const tx = fmtBytes(b.current_tx || 0) + '/s';
      const tip = escape(b.iface) + ' · rx ' + rx + ' (peak ' + fmtBytes(b.peak_rx || 0) + '/s) · tx '
        + tx + ' (peak ' + fmtBytes(b.peak_tx || 0) + '/s)';
      return '<div class="spark" title="' + tip + '">'
        + '<span class="spark-label">' + escape(b.iface) + '</span>'
        + sparkLines([{ values: b.rx, color: cssVar('--accent-blue') }, { values: b.tx, color: cssVar('--fg-dim') }])
        + '<span class="spark-value spark-pair"><span class="rx">&darr; ' + rx + '</span>'
        + '<span class="tx">&uarr; ' + tx + '</span></span>'
        + '</div>';
    }).join('');
    if (!active.length) html = '<div class="muted">no traffic in the last 120 s</div>';
    if (idle.length) {
      html += '<div class="spark-idle" title="' + escape(idle.join(', ')) + '">'
        + idle.length + ' idle: ' + escape(idle.slice(0, 6).join(', ')) + (idle.length > 6 ? ', …' : '')
        + '</div>';
    }
    setHTML(el, html);
  }

  // Talkers: who moves the most bytes, by host, process and service.
  function renderTalkers(hosts, procs, services) {
    const counts = [
      { key: 'bytes', label: 'Bytes', type: 'bytes' },
      { key: 'packets', label: 'Packets', type: 'number', text: x => Number(x.packets || 0).toLocaleString() },
      { key: 'flows', label: 'Flows', type: 'number' },
    ];
    liveTable('talkers-hosts-body', {
      id: 'talkers-hosts', rowKey: h => h.host, sort: [{ id: 'bytes', desc: true }], facets: ['side'], actions: h => addrActions(h.host),
      empty: { text: 'No traffic yet. Start the capture under Flows.' },
      columns: [
        { key: 'host', label: 'Host', type: 'address', aliases: ['addr', 'ip'], copy: true },
        { key: 'dns', label: 'Name', value: h => h.dns && h.dns !== h.host ? h.dns : '', truncate: 40 },
        { key: 'side', label: 'Side', type: 'exact', value: h => h.is_lan ? 'LAN' : 'WAN' },
        ...counts,
      ],
    })?.set(hosts || []);
    liveTable('talkers-procs-body', {
      id: 'talkers-processes', rowKey: x => x.process, sort: [{ id: 'bytes', desc: true }],
      empty: { text: 'No traffic with a known process yet.' },
      columns: [{ key: 'process', label: 'Process', type: 'exact', aliases: ['proc'] }, ...counts],
    })?.set(procs || []);
    liveTable('talkers-services-body', {
      id: 'talkers-services', rowKey: x => [x.service, x.proto, x.port].join(' '), sort: [{ id: 'bytes', desc: true }], facets: ['proto'],
      empty: { text: 'No traffic matched to a service yet.' },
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
  const msCell = (us, warn) => {
    const s = document.createElement('span');
    s.textContent = fmtUs(us);
    if (warn) s.className = 'loss-warn';
    return s;
  };

  // Probe targets: the trend against the threshold, then the figures.
  function renderTargets(rows, series) {
    series = series || {};
    const list = (rows || []).map(t => Object.assign({}, t, { kind: t.kind || targetKind(t.target) })).filter(t => t.kind !== 'internal');
    liveTable('targets-body', {
      id: 'probe-targets', rowKey: t => t.target, sort: [{ id: 'target', desc: false }], facets: ['kind'],
      empty: { text: 'Waiting for the first probe.' },
      columns: [
        { key: 'target', label: 'Target', type: 'exact', sortValue: t => (KIND_ORDER[t.kind] ?? 9) + ' ' + t.target,
          cell: t => { const x = document.createElement('span'); const k = document.createElement('span'); k.className = 'probe-kind'; k.textContent = t.kind; x.append(k, t.target); return x; } },
        { key: 'kind', label: 'Kind', type: 'exact', hidden: true },
        { key: 'trend', label: 'Trend', filter: false, value: t => (series[t.target] || []).join(','), cell: t => trendCell(series[t.target], targetThreshold(t.kind)) },
        { key: 'last', label: 'Last', type: 'number', value: t => t.last_rtt_us, cell: t => msCell(t.last_rtt_us, t.last_rtt_us / 1000 > targetThreshold(t.kind)) },
        { key: 'avg', label: 'Average', type: 'number', value: t => t.avg_rtt_us, text: t => fmtUs(t.avg_rtt_us) },
        { key: 'p95', label: 'P95', type: 'number', value: t => t.p95_rtt_us, text: t => fmtUs(t.p95_rtt_us) },
        { key: 'p99', label: 'P99', type: 'number', value: t => t.p99_rtt_us, text: t => fmtUs(t.p99_rtt_us), hidden: true },
        { key: 'loss', label: 'Loss', type: 'number', value: t => t.loss_pct, text: t => t.loss_pct.toFixed(1) + ' %',
          cell: t => { const x = document.createElement('span'); x.textContent = t.loss_pct.toFixed(1) + ' %'; if (t.loss_pct >= 2) x.className = t.loss_pct >= 8 ? 'loss-err' : 'loss-warn'; return x; } },
        { key: 'jitter', label: 'Jitter', type: 'number', value: t => t.jitter_ms, text: t => t.jitter_ms.toFixed(1) + ' ms' },
        { key: 'baseline', label: 'Against normal', value: t => t.has_baseline ? (t.baseline_descr || '') : 'learning',
          cell: t => { const x = document.createElement('span'); x.textContent = t.has_baseline ? (t.baseline_descr || '') : 'learning';
            if (t.has_baseline) x.title = 'normal: p50 ' + Math.round(t.baseline_p50_ms) + ' ms, p95 ' + Math.round(t.baseline_p95_ms) + ' ms, ' + t.baseline_samples + ' samples';
            const d = t.baseline_descr || ''; if (d.includes('▲')) x.className = 'loss-warn'; return x; } },
      ],
    })?.set(list);
  }

  function renderDNS(rows, series) {
    series = series || {};
    const thr = Number(lastThresholds.dns_latency_ms) || 120;
    liveTable('dns-body', {
      id: 'dns-resolvers', rowKey: d => d.name, sort: [{ id: 'name', desc: false }],
      empty: { text: 'Waiting for the first query.' },
      columns: [
        { key: 'name', label: 'Resolver', type: 'exact' },
        { key: 'trend', label: 'Trend', filter: false, value: d => (series[d.name] || []).join(','), cell: d => trendCell(series[d.name], thr) },
        { key: 'last', label: 'Last', type: 'number', value: d => d.last_us, cell: d => msCell(d.last_us, d.last_us / 1000 > thr) },
        { key: 'avg', label: 'Average', type: 'number', value: d => d.avg_us, text: d => fmtUs(d.avg_us) },
        { key: 'queries', label: 'Queries', type: 'number' },
        { key: 'failures', label: 'Failures', type: 'number', cell: d => { const x = document.createElement('span'); x.textContent = String(d.failures || 0); if (d.failures > 0) x.className = 'loss-warn'; return x; } },
      ],
    })?.set(rows || []);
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
  // stateCell is a state word with its LED: cls is on, off or warn.
  function stateCell(text, cls) {
    const s = document.createElement('span');
    s.className = 'status-pill' + (cls ? ' ' + cls : '');
    s.textContent = text;
    return s;
  }
  const SEV_RANK = { CRITICAL: 4, ERROR: 3, WARN: 2, INFO: 1 };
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
    await post('/api/tcpdump/start', { iface: c.iface || '', name: 'conn-' + Date.now().toString(36), max_size_mb: 50, duration_sec: 300,
      proto: ['tcp', 'udp', 'icmp'].includes(c.proto) ? c.proto : '', raw_filter: f });
    showToast(`Capturing ${c.src} ⇄ ${c.dst} for five minutes; the file is under TCPDump.`);
  }
  async function addToAlias(addr) {
    const anchor = document.activeElement || document.body;
    const r = await window.api('GET', '/aliases');
    const fits = (r.data || []).filter(a => a.type === 'host' || a.type === 'network');
    const add = async a => {
      if ((a.entries || []).includes(addr)) return showToast(`${addr} is in ${a.name} already.`);
      const res = await window.api('PUT', '/aliases/' + a.id, { ...a, entries: [...(a.entries || []), addr] }, { 'If-Match': `"${a.version}"` });
      if (!res.ok) return showToast(window.problem(res, `${addr} was not added to ${a.name}`), true);
      window.afterWrite(res);
      showToast(`${addr} added to ${a.name}; confirm within the countdown to keep it.`);
    };
    popup(anchor, fits.length ? fits.map(a => ({ label: a.name, hint: `${(a.entries || []).length} entries`, run: () => add(a) }))
      : [{ label: 'No host or network alias yet', disabled: true, run() {} }], { label: `Add ${addr} to an alias` });
  }
  const blockAddr = addr => window.draftRuleWith({ direction: 'forward', action: 'drop', protocol: 'any', log: true,
    name: 'block-' + addr.replace(/[^\w]+/g, '-'), source_nets: [addr + (addr.includes(':') ? '/128' : '/32')] });
  // connActions are the actions of a row that is a connection.
  const connActions = c => [
    { label: 'Capture this connection', run: () => captureConn(c) },
    ...[c.src, c.dst].filter(Boolean).flatMap(h => [
      { label: `Add ${h} to an alias…`, run: () => addToAlias(h) },
      { label: `Block ${h}…`, run: () => blockAddr(h), danger: true }]),
  ];
  const addrActions = h => [{ label: `Add ${h} to an alias…`, run: () => addToAlias(h) }, { label: `Block ${h}…`, run: () => blockAddr(h), danger: true }];

  // The flows: a flow's ends are A and B as the kernel keys them, not a
  // source and a destination. The Sankey filters this table by clicking.
  function flowsTable() {
    return liveTable('flows-body', {
      id: 'flows', url: '#/live/flows', rowKey: f => [f.proto, f.iface, f.a, f.b].join(' '),
      sort: [{ id: 'bytes', desc: true }], facets: ['proto', 'iface', 'zone'],
      empty: { text: 'No flows yet. Start the capture above.' },
      actions: f => connActions({ proto: f.proto, iface: f.iface, src: hostOf(f.a), dst: hostOf(f.b), sport: portOf(f.a), dport: portOf(f.b) }),
      onTerms: q => syncSankeyFilterPill(q),
      columns: [
        { key: 'proto', label: 'Protocol', type: 'exact', text: f => (f.proto || '').toUpperCase() },
        { key: 'iface', label: 'Interface', type: 'exact', aliases: ['if'] },
        { key: 'zone', label: 'Zone', type: 'exact', value: f => f.attrs && f.attrs.zone },
        { key: 'process', label: 'Process', type: 'exact', aliases: ['proc'] },
        { key: 'a', label: 'End A', type: 'address', aliases: ['addr', 'ip'], copy: true, truncate: 30, cell: f => addrCell(f.a, f.a_label) },
        { key: 'b', label: 'End B', type: 'address', aliases: ['addr', 'ip'], copy: true, truncate: 30, cell: f => addrCell(f.b, f.b_label) },
        { key: 'service', label: 'Service', type: 'exact', aliases: ['svc'] },
        { key: 'dns', label: 'Name', aliases: ['host'], truncate: 28 },
        { key: 'where', label: 'Context', value: f => flowWhere(f), truncate: 40 },
        { key: 'rtt', label: 'RTT', type: 'number', value: f => f.rtt_ms, text: f => f.rtt_ms ? f.rtt_ms.toFixed(1) + ' ms' : '', hidden: true },
        { key: 'packets', label: 'Packets', type: 'number', text: f => Number(f.packets || 0).toLocaleString() },
        { key: 'bytes', label: 'Bytes', type: 'bytes' },
      ],
    });
  }
  function renderFlows(rows) {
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

  // Process -> Iface -> Service -> Host Sankey for the Flows tab. Aggregates
  // the live flow snapshot into a 4-column flow graph weighted by bytes or
  // packets. The Iface column makes tunnel traffic legible: a flow on wg0
  // is visually separated from the same {process, service} pair captured on
  // wlan0/eth0, so the encrypted underlay and decrypted inner traffic don't
  // pile into one bar. Each column is capped to top-N by weight; the
  // remainder rolls into "(other)" so the diagram stays legible under load.
  function renderFlowsSankey(rows) {
    const host = document.getElementById('flows-sankey');
    if (!host) return;
    if (typeof d3 === 'undefined' || !d3.sankey) {
      host.innerHTML = '<div class="sankey-empty">loading sankey library…</div>';
      loadLib('sankey').then(renderActive, () => {
        host.innerHTML = '<div class="sankey-empty">the Sankey library could not be loaded</div>';
      });
      return;
    }
    const metric = (document.getElementById('sankey-metric') || {}).value || 'bytes';
    const topN = parseInt((document.getElementById('sankey-topn') || {}).value, 10) || 12;
    const weightOf = f => metric === 'packets' ? (f.packets || 0) : (f.bytes || 0);
    const fmtWeight = v => metric === 'packets' ? (v.toLocaleString() + ' pkt') : fmtBytes(v);

    const data = (rows || []).filter(f => weightOf(f) > 0);
    if (!data.length) {
      host.innerHTML = '<div class="sankey-empty">no flows yet - start capture in this tab</div>';
      return;
    }

    // Tag node names with a column prefix so the same string in two columns
    // (e.g. an IP that's also a "service" label) can't collapse into one node.
    const TAG = { P: 'P:', I: 'I:', S: 'S:', H: 'H:' };
    const strip = n => n.slice(2);
    // Show the dst host with port for raw-IP flows so users can tell
    // 192.168.1.1:53 (DNS) apart from 192.168.1.1:443 (HTTPS) when there's
    // no DNS name available.
    const hostOf = f => f.dns || f.b || f.a || '?';
    const svcOf  = f => f.service || (f.proto ? f.proto.toUpperCase() : 'proto');
    const procOf = f => f.process || '(unknown)';
    const ifaceOf = f => f.iface || '(no iface)';

    // First pass: total weight per node so we can pick the top-N per column.
    const total = { P: new Map(), I: new Map(), S: new Map(), H: new Map() };
    const bump = (m, k, v) => m.set(k, (m.get(k) || 0) + v);
    data.forEach(f => {
      const v = weightOf(f);
      bump(total.P, procOf(f),  v);
      bump(total.I, ifaceOf(f), v);
      bump(total.S, svcOf(f),   v);
      bump(total.H, hostOf(f),  v);
    });
    const keep = col => {
      const sorted = [...total[col].entries()].sort((a, b) => b[1] - a[1]);
      return new Set(sorted.slice(0, topN).map(e => e[0]));
    };
    const keepP = keep('P'), keepI = keep('I'), keepS = keep('S'), keepH = keep('H');
    const project = (name, kept) => kept.has(name) ? name : '(other)';

    // Second pass: build links proc->iface->svc->host, rolling non-top into (other).
    const links = new Map();
    const addLink = (s, t, v) => {
      const k = s + '||' + t;
      const ex = links.get(k);
      if (ex) ex.value += v; else links.set(k, { source: s, target: t, value: v });
    };
    data.forEach(f => {
      const v = weightOf(f);
      const p = TAG.P + project(procOf(f),  keepP);
      const i = TAG.I + project(ifaceOf(f), keepI);
      const s = TAG.S + project(svcOf(f),   keepS);
      const h = TAG.H + project(hostOf(f),  keepH);
      addLink(p, i, v);
      addLink(i, s, v);
      addLink(s, h, v);
    });

    const names = new Set();
    links.forEach(l => { names.add(l.source); names.add(l.target); });
    const nodes = [...names].map(name => ({ name }));
    const idx = new Map(nodes.map((n, i) => [n.name, i]));
    const linkArr = [...links.values()].map(l => ({
      source: idx.get(l.source), target: idx.get(l.target), value: l.value,
    }));

    const width  = host.clientWidth || 900;
    const height = Math.max(420, Math.min(720, nodes.length * 18));

    const layout = d3.sankey()
      .nodeWidth(14)
      .nodePadding(10)
      .nodeAlign(d3.sankeyJustify)
      .extent([[1, 6], [width - 1, height - 6]]);
    const graph = layout({
      nodes: nodes.map(d => Object.assign({}, d)),
      links: linkArr.map(d => Object.assign({}, d)),
    });

    const color = name => {
      // Categories of the theme: the Sankey's columns are not states.
      if (name.startsWith(TAG.P)) return cssVar('--accent-blue'); // process
      if (name.startsWith(TAG.I)) return cssVar('--accent-orange'); // interface
      if (name.startsWith(TAG.S)) return cssVar('--accent-pink'); // service
      return cssVar('--fg-dim');                                   // host
    };
    const columnLabel = tag => {
      if (tag === TAG.P) return 'Process';
      if (tag === TAG.I) return 'Interface';
      if (tag === TAG.S) return 'Service';
      return 'Host';
    };

    // Per-node flow count (rows touching this node) - useful in the tip
    // to tell "one big flow" apart from "many small flows".
    const nodeFlows = { P: new Map(), I: new Map(), S: new Map(), H: new Map() };
    const bumpFlow = (m, k) => m.set(k, (m.get(k) || 0) + 1);
    data.forEach(f => {
      bumpFlow(nodeFlows.P, project(procOf(f),  keepP));
      bumpFlow(nodeFlows.I, project(ifaceOf(f), keepI));
      bumpFlow(nodeFlows.S, project(svcOf(f),   keepS));
      bumpFlow(nodeFlows.H, project(hostOf(f),  keepH));
    });
    // Grand total per column - used for percent-of-traffic in tips.
    const colTotal = { P: 0, I: 0, S: 0, H: 0 };
    data.forEach(f => {
      const v = weightOf(f);
      colTotal.P += v; colTotal.I += v; colTotal.S += v; colTotal.H += v;
    });
    const flowsForNode = name => {
      const tag = name.slice(0, 2);
      const stripped = name.slice(2);
      if (tag === TAG.P) return nodeFlows.P.get(stripped) || 0;
      if (tag === TAG.I) return nodeFlows.I.get(stripped) || 0;
      if (tag === TAG.S) return nodeFlows.S.get(stripped) || 0;
      return nodeFlows.H.get(stripped) || 0;
    };
    const pctForNode = (name, value) => {
      const tag = name.slice(0, 2);
      const tot = colTotal[tag === TAG.P ? 'P' : tag === TAG.I ? 'I' : tag === TAG.S ? 'S' : 'H'];
      return tot > 0 ? (100 * value / tot).toFixed(1) + '%' : '–';
    };

    host.innerHTML = '';
    const svg = d3.select(host).append('svg')
      .attr('viewBox', '0 0 ' + width + ' ' + height)
      .attr('preserveAspectRatio', 'xMidYMid meet');

    // --- tooltip + click-to-filter wiring --------------------------------
    const tip = document.getElementById('sankey-tip');
    const showTip = (html, evt) => {
      if (!tip) return;
      tip.innerHTML = html;
      tip.style.display = 'block';
      tip.setAttribute('aria-hidden', 'false');
      moveTip(evt);
    };
    const moveTip = evt => {
      if (!tip) return;
      const pad = 14;
      const w = tip.offsetWidth, h = tip.offsetHeight;
      let x = evt.clientX + pad, y = evt.clientY + pad;
      if (x + w > window.innerWidth)  x = evt.clientX - w - pad;
      if (y + h > window.innerHeight) y = evt.clientY - h - pad;
      tip.style.left = Math.max(4, x) + 'px';
      tip.style.top  = Math.max(4, y) + 'px';
    };
    const hideTip = () => {
      if (!tip) return;
      tip.style.display = 'none';
      tip.setAttribute('aria-hidden', 'true');
    };
    const applyFilter = (terms) => {
      const t = flowsTable();
      if (!t) return;
      const next = terms.filter(Boolean).join(' ').trim();
      // Toggle off on a second click of the same target.
      t.setText(t.text().trim() === next ? '' : next);
    };

    // --- links -----------------------------------------------------------
    svg.append('g').attr('class', 'sankey-links')
      .selectAll('path')
      .data(graph.links)
      .join('path')
        .attr('class', 'sankey-link')
        .attr('d', d3.sankeyLinkHorizontal())
        .attr('stroke', d => color(d.source.name))
        .attr('stroke-opacity', 0.35)
        .attr('stroke-width', d => Math.max(1, d.width))
        .on('mouseover', (evt, d) => {
          const sName = strip(d.source.name), tName = strip(d.target.name);
          const sCol  = columnLabel(d.source.name.slice(0, 2));
          const tCol  = columnLabel(d.target.name.slice(0, 2));
          const html =
            '<div class="tip-row"><span class="tip-muted">' + escape(sCol) + ' → ' + escape(tCol) + '</span></div>' +
            '<div><b>' + escape(sName) + '</b> → <b>' + escape(tName) + '</b></div>' +
            '<div class="tip-row"><span class="tip-muted">' + (metric === 'packets' ? 'packets' : 'bytes') + '</span>' +
              '<span>' + escape(fmtWeight(d.value)) + '</span></div>' +
            '<div class="tip-hint">click to filter flows table</div>';
          showTip(html, evt);
        })
        .on('mousemove', moveTip)
        .on('mouseout', hideTip)
        .on('click', (evt, d) => {
          applyFilter([strip(d.source.name), strip(d.target.name)]);
          hideTip();
        });

    // --- nodes -----------------------------------------------------------
    const node = svg.append('g').attr('class', 'sankey-nodes')
      .selectAll('g').data(graph.nodes).join('g').attr('class', 'sankey-node');

    node.append('rect')
      .attr('x', d => d.x0).attr('y', d => d.y0)
      .attr('width', d => Math.max(1, d.x1 - d.x0))
      .attr('height', d => Math.max(1, d.y1 - d.y0))
      .attr('fill', d => color(d.name))
      .attr('fill-opacity', 0.85)
      .on('mouseover', (evt, d) => {
        const col = columnLabel(d.name.slice(0, 2));
        const name = strip(d.name);
        const w = d.value || 0;
        const html =
          '<div class="tip-row"><span class="tip-muted">' + escape(col) + '</span>' +
            '<span>' + escape(pctForNode(d.name, w)) + '</span></div>' +
          '<div><b>' + escape(name) + '</b></div>' +
          '<div class="tip-row"><span class="tip-muted">' + (metric === 'packets' ? 'packets' : 'bytes') + '</span>' +
            '<span>' + escape(fmtWeight(w)) + '</span></div>' +
          '<div class="tip-row"><span class="tip-muted">flows</span>' +
            '<span>' + flowsForNode(d.name) + '</span></div>' +
          '<div class="tip-hint">click to filter - click again to clear</div>';
        showTip(html, evt);
      })
      .on('mousemove', moveTip)
      .on('mouseout', hideTip)
      .on('click', (evt, d) => {
        const name = strip(d.name);
        // "(other)" and "(unknown)" buckets aren't useful filter terms.
        if (name === '(other)' || name === '(unknown)' || name === '(no iface)') {
          hideTip();
          return;
        }
        applyFilter([name]);
        hideTip();
      });

    node.append('text')
      .attr('class', 'sankey-label')
      .attr('x', d => d.x0 < width / 2 ? d.x1 + 6 : d.x0 - 6)
      .attr('y', d => (d.y1 + d.y0) / 2)
      .attr('dy', '0.35em')
      .attr('text-anchor', d => d.x0 < width / 2 ? 'start' : 'end')
      .text(d => {
        const label = strip(d.name);
        // Trim very long DNS names so they don't blow past the SVG edge.
        return label.length > 36 ? label.slice(0, 34) + '…' : label;
      });
  }

  // syncSankeyFilterPill mirrors the flows table's filter into the
  // dismissable pill next to the Sankey title. Called from renderFlows so
  // it stays in sync whether the filter was set by typing, by clicking a
  // Sankey node/link, or by clicking the pill itself to clear.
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
  // Devices found on the networks; Scan and Connect are row actions.
  function renderDevices(rows) {
    liveTable('devices-body', {
      id: 'devices', rowKey: d => d.ip, sort: [{ id: 'ip', desc: false }], facets: ['vendor'],
      empty: { text: 'No devices discovered yet. Scan a network above.' },
      actions: d => [
        { label: 'Scan open ports', run: () => scanDevice(d.ip) },
        ...addrActions(d.ip),
        ...(d.protocols || []).map(p => ({ label: 'Connect with ' + p.toUpperCase(),
          run: () => window.open('/api/connect?host=' + encodeURIComponent(d.ip) + '&proto=' + encodeURIComponent(p)
            + '&port=' + encodeURIComponent(portForProto(p, d.open_ports)), '_blank', 'noopener') })),
      ],
      columns: [
        { key: 'ip', label: 'Address', type: 'address', aliases: ['addr'], copy: true, cell: d => addrCell(d.ip, d.ip_label) },
        { key: 'hostname', label: 'Name', aliases: ['host'], truncate: 40 },
        { key: 'vendor', label: 'Vendor', type: 'exact', value: d => d.vendor || (d.mac_type === 'randomized' ? 'randomized MAC' : ''), truncate: 36 },
        { key: 'open_ports', label: 'Open ports', type: 'port', aliases: ['port'], value: d => (d.open_ports || []).map(String), mono: true },
        { key: 'protocols', label: 'Connect with', type: 'exact', value: d => (d.protocols || []).map(p => p.toUpperCase()) },
      ],
    })?.set(rows || []);
  }

  // neighStateClass maps a NUD state to a status-pill colour. FAILED /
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
          '<span class="status-pill off">DUPLICATE ' + escape(c.ip) + '</span> answered by '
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
      id: 'neighbours', rowKey: n => n.dev + ' ' + n.ip,
      sort: [{ id: 'conflict', desc: true }, { id: 'state', desc: false }, { id: 'ip', desc: false }], facets: ['state', 'dev'],
      rowClass: n => n.conflict ? 'bad' : '',
      empty: { text: 'No neighbours learned yet. Reading them needs CAP_NET_ADMIN.' },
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

  function fmtCount(n) {
    return n > 0 ? '<b class="warn">' + n + '</b>' : String(n || 0);
  }

  // ifaceKind says what an interface is, by its name and flags.
  function ifaceKind(i) {
    const n = i.name;
    if (i.is_wireless || /^(wl|wlan)/.test(n)) return 'wifi';
    if (n === 'lo') return 'loopback';
    if (/^(docker|br-|virbr|veth|cni|flannel|cilium|kube)/.test(n)) return 'container';
    if (/^(tun|tap|wg|gre|sit|ipsec|nordlynx)/.test(n)) return 'tunnel';
    if (/^(en|eth)/.test(n)) return 'wired';
    return 'virtual';
  }
  // Interfaces: those that are down or count errors first.
  function renderIfaces(rows, wifi) {
    const wifiByIface = {};
    (wifi || []).forEach(w => { wifiByIface[w.iface] = w; });
    const errs = i => (i.rx_errors || 0) + (i.tx_errors || 0);
    liveTable('ifaces-body', {
      id: 'interfaces', rowKey: i => i.name,
      sort: [{ id: 'state', desc: false }, { id: 'errors', desc: true }, { id: 'name', desc: false }], facets: ['state', 'kind'],
      rowClass: i => errs(i) ? 'bad' : '',
      empty: { text: 'No interfaces visible.' },
      columns: [
        { key: 'name', label: 'Name', type: 'exact', aliases: ['if', 'iface'] },
        { key: 'state', label: 'State', type: 'exact', value: i => i.up ? 'up' : 'down', cell: i => stateCell(i.up ? 'up' : 'down', i.up ? 'on' : 'off') },
        { key: 'kind', label: 'Kind', type: 'exact', value: ifaceKind },
        { key: 'addrs', label: 'Addresses', type: 'address', aliases: ['addr', 'ip'], truncate: 56, copy: true },
        { key: 'mtu', label: 'MTU', type: 'number' },
        { key: 'hw', label: 'MAC', type: 'exact', mono: true, hidden: true },
        { key: 'rx_bytes', label: 'Received', type: 'bytes', aliases: ['rx'] },
        { key: 'tx_bytes', label: 'Sent', type: 'bytes', aliases: ['tx'] },
        { key: 'errors', label: 'Errors', type: 'number', value: errs },
        { key: 'dropped', label: 'Dropped', type: 'number', value: i => (i.rx_dropped || 0) + (i.tx_dropped || 0) },
        { key: 'collisions', label: 'Collisions', type: 'number', hidden: true },
        { key: 'wifi', label: 'WiFi', value: i => { const w = wifiByIface[i.name]; return !w ? '' : !w.associated ? 'not associated'
          : (w.signal_dbm ? Math.round(w.signal_dbm) + ' dBm' : 'associated') + (w.ssid ? ', ' + w.ssid : ''); }, hidden: !(wifi || []).length },
      ],
    })?.set(rows || []);
  }

  // renderWiFi renders one card per wireless interface on the
  // Dashboard. Empty when the host has no wifi NICs, otherwise the
  // operator sees SSID / BSSID / channel / signal / bitrate /
  // station-level counters for every radio the collector reports.
  function renderWiFi(rows) {
    const host = document.getElementById('wifi-list');
    if (!host) return;
    if (!rows || rows.length === 0) {
      host.innerHTML = '<div class="muted">no wireless interfaces detected (no NICs under /sys/class/net/*/wireless)</div>';
      return;
    }
    host.innerHTML = rows.map(w => {
      const headerClass = w.associated ? 'wifi-card' : 'wifi-card idle';
      const sigClass = !w.associated || w.signal_dbm === 0 ? 'muted'
        : (w.signal_dbm < -85 ? 'err' : (w.signal_dbm < -75 ? 'warn' : 'ok'));
      const lines = [];
      lines.push('<div class="wifi-head"><b>' + escape(w.iface) + '</b> '
        + (w.associated
            ? '<span class="status-pill on">associated</span>'
            : '<span class="status-pill warn">unassociated</span>')
        + ' <span class="muted">' + escape(w.hw_addr || '-') + '</span>'
        + (w.source ? ' <span class="muted">(' + escape(w.source) + ')</span>' : '')
        + '</div>');
      if (!w.associated) {
        lines.push('<div class="muted">radio is up but not joined to an AP - no SSID / channel / bitrate data</div>');
        return '<div class="' + headerClass + '">' + lines.join('') + '</div>';
      }
      lines.push('<dl class="wifi-grid">');
      lines.push('<dt>SSID</dt><dd>' + escape(w.ssid || '(unknown)') + '</dd>');
      lines.push('<dt>BSSID</dt><dd class="mono">' + escape(w.bssid || '-') + '</dd>');
      if (w.frequency_mhz > 0) {
        const ch = w.channel_width_mhz > 0
          ? (w.channel + ' (' + w.channel_width_mhz + ' MHz wide)')
          : String(w.channel);
        lines.push('<dt>Channel</dt><dd>' + escape(ch) + ' · ' + w.frequency_mhz + ' MHz · ' + escape(w.band) + '</dd>');
      }
      const sigParts = [];
      if (w.signal_dbm) sigParts.push('<span class="' + sigClass + '">' + Math.round(w.signal_dbm) + ' dBm</span>');
      if (w.signal_avg_dbm && w.signal_avg_dbm !== w.signal_dbm) sigParts.push('avg ' + Math.round(w.signal_avg_dbm));
      if (w.noise_dbm) sigParts.push('noise ' + Math.round(w.noise_dbm) + ' · SNR ' + Math.round(w.signal_dbm - w.noise_dbm) + ' dB');
      lines.push('<dt>Signal</dt><dd>' + sigParts.join(' · ') + '</dd>');
      if (w.tx_bitrate_mbps > 0 || w.rx_bitrate_mbps > 0) {
        lines.push('<dt>Bitrate</dt><dd>tx ' + w.tx_bitrate_mbps.toFixed(1) + ' Mbit/s · rx ' + w.rx_bitrate_mbps.toFixed(1) + ' Mbit/s</dd>');
      }
      if (w.tx_power_dbm > 0) {
        lines.push('<dt>TX power</dt><dd>' + w.tx_power_dbm.toFixed(1) + ' dBm</dd>');
      }
      if (w.link_quality > 0) {
        const max = w.link_quality_max || 70;
        const pct = Math.round(w.link_quality / max * 100);
        lines.push('<dt>Quality</dt><dd>' + w.link_quality + '/' + max + ' (' + pct + '%)</dd>');
      }
      lines.push('<dt>Counters</dt><dd>retries ' + (w.retries || 0)
        + ' · tx-failed ' + fmtCount(w.tx_failed)
        + ' · beacon-loss ' + fmtCount(w.beacon_loss) + '</dd>');
      if (w.rx_bytes + w.tx_bytes > 0) {
        lines.push('<dt>Station</dt><dd>rx ' + fmtBytes(w.rx_bytes) + ' (' + w.rx_packets + ' pkts) · tx ' + fmtBytes(w.tx_bytes) + ' (' + w.tx_packets + ' pkts)</dd>');
      }
      if (w.connected_for) {
        lines.push('<dt>Up since</dt><dd>' + escape(w.connected_for) + ' ago</dd>');
      }
      lines.push('</dl>');
      return '<div class="' + headerClass + '">' + lines.join('') + '</div>';
    }).join('');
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

  function qualityClass(score) {
    if (score >= 85) return 'ok';
    if (score >= 60) return 'warn';
    return 'bad';
  }

  // renderWiFiDetail draws the dedicated WiFi tab: a richer per-radio card with
  // a computed quality grade badge on top of the full counter set.
  function renderWiFiDetail(rows) {
    const host = document.getElementById('wifi-detail');
    if (!host) return;
    if (!rows || rows.length === 0) {
      host.innerHTML = '<div class="muted">no wireless interfaces detected (no NICs under /sys/class/net/*/wireless). nl80211 needs CAP_NET_ADMIN - run with sudo or grant <code>setcap cap_net_admin+ep</code>.</div>';
      return;
    }
    host.innerHTML = rows.map(w => {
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
        + (assoc ? '<span class="status-pill on">associated</span>'
                 : '<span class="status-pill warn">unassociated</span>')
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
    }).join('');
  }

  // Who is behind which address, as RADIUS accounting and peers report.
  function renderIdentities(rows) {
    liveTable('identities-body', {
      id: 'identities', rowKey: x => x.address, sort: [{ id: 'user', desc: false }], facets: ['source'],
      empty: { text: 'Nobody reported. Set up RADIUS accounting or give WireGuard peers a user.' },
      columns: [
        { key: 'address', label: 'Address', type: 'address', aliases: ['addr', 'ip'], copy: true },
        { key: 'user', label: 'User', type: 'exact' },
        { key: 'groups', label: 'Groups', type: 'exact', aliases: ['group'] },
        { key: 'source', label: 'Reported by', type: 'exact', value: x => x.source + (x.nas ? ' ' + x.nas : '') },
        { key: 'updated', label: 'Since', type: 'time' },
      ],
    })?.set(rows || []);
  }

  function renderIPsec(rows) {
    liveTable('ipsec-body', {
      id: 'ipsec', rowKey: x => x.name, sort: [{ id: 'state', desc: false }, { id: 'name', desc: false }],
      empty: { text: 'No IPsec tunnel on this node.' },
      columns: [
        { key: 'name', label: 'Tunnel', type: 'exact' },
        { key: 'state', label: 'IKE', type: 'exact', value: x => x.state === 'ESTABLISHED' ? 'established' : (x.state ? x.state.toLowerCase() : 'down'),
          cell: x => stateCell(x.state === 'ESTABLISHED' ? 'established' : (x.state ? x.state.toLowerCase() : 'down'), x.state === 'ESTABLISHED' ? 'on' : 'warn') },
        { key: 'child_up', label: 'Tunnel up', type: 'exact', value: x => x.child_up ? 'yes' : 'no' },
        { key: 'remote', label: 'Peer', type: 'address', copy: true },
        { key: 'established', label: 'Up for', type: 'duration', text: x => x.established ? x.established + ' s' : '' },
        { key: 'bytes_in', label: 'In', type: 'bytes' },
        { key: 'bytes_out', label: 'Out', type: 'bytes' },
      ],
    })?.set(rows || []);
  }

  function renderLogExports(rows) {
    liveTable('logx-body', {
      id: 'log-exports', rowKey: x => x.name, sort: [{ id: 'connected', desc: true }, { id: 'name', desc: false }],
      empty: { text: 'No log export. Set one up under Log export.' },
      columns: [
        { key: 'name', label: 'Export', type: 'exact' },
        { key: 'address', label: 'Collector', type: 'address', copy: true },
        { key: 'connected', label: 'State', type: 'exact', value: x => x.connected ? 'connected' : 'not connected',
          cell: x => stateCell(x.connected ? 'connected' : 'not connected', x.connected ? 'on' : 'warn') },
        { key: 'sent', label: 'Sent', type: 'number', text: x => Number(x.sent || 0).toLocaleString() },
        { key: 'dropped', label: 'Dropped', type: 'number', text: x => Number(x.dropped || 0).toLocaleString() },
        { key: 'last_error', label: 'Last error', truncate: 80 },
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
    liveTable('fw-log-body', {
      id: 'firewall-log', url: '#/live/firewall', rowKey: r => [r.time, r.src, r.src_port, r.dst, r.dst_port, r.proto].join(' '),
      sort: [{ id: 'time', desc: true }], facets: ['action', 'rule', 'proto'],
      actions: r => connActions({ proto: r.proto, iface: r.in_iface, src: r.src, dst: r.dst, sport: r.src_port, dport: r.dst_port }),
      empty: { text: "Nothing logged yet. Switch logging on for a rule, or the policy's drop logging." },
      columns: [
        { key: 'time', label: 'When', type: 'time' },
        { key: 'rule', label: 'Rule', type: 'exact', cell: ruleCell },
        { key: 'action', label: 'Action', type: 'exact' },
        { key: 'src', label: 'Source', type: 'address', aliases: ['addr', 'ip'], text: r => ep(r.src, r.src_port), copy: true },
        { key: 'dst', label: 'Destination', type: 'address', aliases: ['addr', 'ip'], text: r => ep(r.dst, r.dst_port), copy: true },
        { key: 'dst_port', label: 'Port', type: 'port', aliases: ['port'], hidden: true },
        { key: 'proto', label: 'Protocol', type: 'exact' },
        { key: 'in_iface', label: 'In', type: 'exact', aliases: ['in'] },
        { key: 'out_iface', label: 'Out', type: 'exact', aliases: ['out'] },
      ],
    })?.set(rows || []);
  }

  function renderRoutes(rows) {
    liveTable('routes-body', {
      id: 'routes', url: '#/live/routes', rowKey: r => [r.family, r.dst, r.gateway, r.iface, r.metric].join(' '),
      sort: [{ id: 'dst', desc: false }], facets: ['family', 'iface', 'proto'],
      empty: { text: 'No routes in the kernel.' },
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
      html = '<span class="status-pill on">● live</span>'
        + '<span class="muted"> push (sub-second)' + churn + '</span>';
    } else if (w.mode === 'polled') {
      html = '<span class="status-pill warn">● polled</span>'
        + '<span class="muted"> ' + escape(w.detail || 'netlink subscribe unavailable') + '</span>';
    }
    ['ifaces-watcher', 'routes-watcher'].forEach(id => {
      const el = document.getElementById(id);
      if (el) el.innerHTML = html;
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
    const resById = {};
    (ov.resources || []).forEach(r => { resById[r.id] = r; });
    const summary = document.getElementById('pam-summary');
    if (summary) {
      const active = (ov.grants || []).filter(g => g.state === 'active').length;
      const pending = (ov.grants || []).filter(g => g.state === 'pending').length;
      summary.textContent = d.me + ' (' + d.role + (d.mfa ? ', MFA' : '') + ') · ' + active + ' active · ' + pending + ' pending · tunnel ' + (ov.device || 'wg0');
    }
    const reqCard = document.getElementById('pam-request-card');
    if (reqCard) reqCard.hidden = !d.can_request;
    document.querySelectorAll('[data-pane="access"] [data-admin-only]').forEach(el => { el.hidden = !d.is_admin; });

    const resOpts = (ov.resources || []).map(r => '<option value="' + escape(r.id) + '">' + escape(r.name) + ' (' + escape(r.cidr) + ')</option>').join('');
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
      b.className = 'btn btn-small' + (cls ? ' ' + cls : '');
      b.textContent = label;
      if (title) b.title = title;
      Object.assign(b.dataset, { action, id });
      return b;
    };
    const grantActions = g => {
      const res = resById[g.resource_id], mine = g.user === d.me, span = document.createElement('span');
      span.className = 'row-actions';
      if (g.state === 'pending' && d.can_approve && !mine) span.append(act('Approve', 'pam-approve', g.id, 'btn-go'), act('Deny', 'pam-deny', g.id));
      if (g.state === 'active' && mine) {
        const url = (d.launch_urls || {})[g.id];
        if (url) { const l = document.createElement('a'); l.className = 'btn btn-small btn-go'; l.href = url; l.target = '_blank'; l.rel = 'noopener'; l.textContent = 'Open session'; span.append(l); }
        if (res && res.kind === 'ssh') span.append(act('Sign SSH key', 'pam-ssh-cert', g.id, '', 'Sign your SSH public key for this grant window'));
      }
      if ((g.state === 'active' || g.state === 'pending') && (mine || d.can_approve)) span.append(act(g.state === 'active' ? 'Revoke' : 'Withdraw', 'pam-revoke', g.id, 'btn-danger'));
      return span;
    };
    liveTable('pam-grants-body', {
      id: 'grants', rowKey: g => g.id, sort: [{ id: 'state', desc: false }, { id: 'id', desc: true }], facets: ['state', 'user'],
      rowClass: g => g.break_glass ? 'bad' : '',
      empty: { text: 'No grants yet. Request access above.' },
      columns: [
        { key: 'id', label: 'Grant', type: 'exact', mono: true, text: g => g.id.replace('grant-', '') + (g.break_glass ? ' break-glass' : '') + (g.ticket ? ' ' + g.ticket : '') },
        { key: 'user', label: 'User', type: 'exact' },
        { key: 'resource', label: 'Resource', type: 'exact', value: g => (resById[g.resource_id] || {}).name || g.resource_id },
        { key: 'state', label: 'State', type: 'exact', sortValue: g => ({ pending: 0, active: 1 })[g.state] ?? 2,
          cell: g => stateCell(g.state + (g.end_reason ? ': ' + g.end_reason : ''), g.state === 'active' ? 'on' : g.state === 'pending' ? 'warn' : '') },
        { key: 'window', label: 'Window', value: g => fmtWindow(g) },
        { key: 'approved_by', label: 'Approved by', type: 'exact' },
        { key: 'seen', label: 'Seen', value: g => g.observed_flows ? g.observed_flows + ' flows, ' + TQ.bytes(g.observed_bytes) : '' },
        { key: 'justification', label: 'Why', hidden: true, truncate: 80 },
        { key: 'do', label: '', value: () => '', filter: false, cell: grantActions },
      ],
    })?.set(ov.grants || []);

    liveTable('pam-res-body', {
      id: 'access-resources', rowKey: r => r.name, sort: [{ id: 'name', desc: false }], facets: ['kind'],
      empty: { text: 'No resources yet. Add them under Access, Resources.' },
      columns: [
        { key: 'name', label: 'Resource', type: 'exact' },
        { key: 'kind', label: 'Kind', type: 'exact' },
        { key: 'cidr', label: 'Address', type: 'address', aliases: ['addr'], copy: true },
        { key: 'port', label: 'Port', type: 'port', value: r => r.port_lo ? String(r.port_lo) + (r.port_hi ? '-' + r.port_hi : '') : '',
          text: r => r.port_lo ? (r.proto + '/' + r.port_lo + (r.port_hi ? '-' + r.port_hi : '')) : (r.proto || 'any') },
        { key: 'login', label: 'Login', type: 'exact' },
        { key: 'broker_ref', label: 'Broker', type: 'exact' },
      ],
    })?.set(ov.resources || []);

    liveTable('pam-pol-body', {
      id: 'access-policies', rowKey: p => p.name, sort: [{ id: 'name', desc: false }],
      empty: { text: 'No policy to ask under yet. Add one under Access, Policies.' },
      columns: [
        { key: 'name', label: 'Policy', type: 'exact' },
        { key: 'subject', label: 'Who may ask', type: 'exact', mono: true },
        { key: 'resource', label: 'Resource', type: 'exact', value: p => (resById[p.resource_id] || {}).name || p.resource_id },
        { key: 'ttl', label: 'At most', type: 'number', value: p => Math.round(p.max_ttl_sec / 60), text: p => Math.round(p.max_ttl_sec / 60) + ' min' },
        { key: 'approval', label: 'Approval', type: 'exact', value: p => p.requires_approval ? 'required' : 'automatic' },
        { key: 'mfa', label: 'MFA', type: 'exact', value: p => p.requires_mfa ? 'required' : 'no' },
      ],
    })?.set(ov.policies || []);

    const chain = document.getElementById('pam-chain');
    if (chain) {
      // One check per member: each keeps and chains its own log.
      const chains = (ov.chains && ov.chains.length) ? ov.chains
        : [{ member: '', checked: ov.chain_checked, broken_at: ov.chain_broken_at }];
      const bad = chains.some(c => c.broken_at || c.error);
      chain.textContent = chains.map(c => (c.member ? c.member + ': ' : '')
        + (c.error ? 'not checked (' + c.error + ')' : c.broken_at ? 'BROKEN at row ' + c.broken_at : c.checked + ' events verified')).join(' · ');
      chain.className = bad ? 'status-pill off' : 'status-pill on';
    }
    const caEl = document.getElementById('pam-ssh-ca');
    if (caEl) {
      caEl.textContent = d.ssh_ca_key ? d.ssh_ca_key + '   # ' + d.ssh_ca_fp : 'SSH CA unavailable';
    }
    const brokerEl = document.getElementById('pam-broker');
    if (brokerEl) brokerEl.textContent = d.broker_ready ? 'Guacamole brokering on' : 'Guacamole brokering off (set the API credentials in Settings → Node settings)';
    liveTable('pam-events-body', {
      id: 'access-log', url: '#/live/access', rowKey: e => [e.ts, e.member, e.actor, e.action, e.grant_id].join(' '),
      sort: [{ id: 'ts', desc: true }], facets: ['action', 'actor', 'member'],
      empty: { text: 'No access events yet.' },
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
  async function loadMe() {
    try {
      me = await api('/api/me');
    } catch (_) { me = null; }
    const badge = document.getElementById('me-badge');
    if (badge) {
      badge.textContent = me ? (me.user + ' (' + me.role + ')') : '';
      badge.title = me && !me.tls ? 'plain HTTP - enable --tls-auto before exposing this UI' : (me && me.mfa_enrolled ? 'Signed in with MFA' : 'Signed in without MFA');
    }
    const sum = document.getElementById('me-summary');
    if (sum && me) sum.textContent = me.user + ' (' + me.role + ')' + (me.mfa_enrolled ? ', MFA enrolled' : ', no MFA');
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
      mode.textContent = p.enforce ? 'DEFAULT-DENY (enforcing)' : 'default-accept (permissive)';
      mode.className = p.enforce ? 'status-pill on' : '';
    }
    const bits = [];
    bits.push(p.rule_count + ' rule' + (p.rule_count === 1 ? '' : 's'));
    bits.push(p.in_sync ? "the kernel holds the model's rules" : 'the kernel differs from the model (loaded again by itself)');
    if (!p.writes_allowed) bits.push('netops writes disabled (read-only)');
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
      id: 'fw-running-rules', rowKey: r => r.id, sort: [{ id: 'packets', desc: true }], facets: ['action', 'direction', 'owner'],
      href: r => '#/filter-rules/' + encodeURIComponent(r.id),
      rowClass: r => r.enabled ? '' : 'dim',
      empty: { text: 'No rules on this node. Add them under Rules.' },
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
      id: 'fw-chains', rowKey: c => [c.family, c.table, c.name].join(' '), sort: [{ id: 'table', desc: false }, { id: 'name', desc: false }],
      facets: ['family', 'table'], empty: { text: 'No nftables tables loaded.' },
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
      b.className = 'btn btn-small';
      b.textContent = 'Reset';
      Object.assign(b.dataset, { action: 'fw-reset', family: r.family, table: r.table, chain: r.chain, handle: String(r.handle) });
      return b;
    };
    liveTable('fw-rules-counter-body', {
      id: 'fw-kernel-rules', rowKey: r => [r.family, r.table, r.chain, r.handle].join(' '),
      sort: [{ id: 'blocking', desc: true }, { id: 'packets', desc: true }], facets: ['chain', 'verdict'],
      empty: { text: 'No kernel rules visible.' },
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
      id: 'nat-running', rowKey: n => n.id, sort: [{ id: 'packets', desc: true }], facets: ['direction'],
      href: n => '#/nat-rules/' + encodeURIComponent(n.id), rowClass: n => n.enabled ? '' : 'dim',
      empty: { text: 'No NAT rules on this node. Add them under NAT rules.' },
      columns: [
        { key: 'name', label: 'NAT rule', type: 'exact' },
        { key: 'direction', label: 'Direction', type: 'exact' },
        { key: 'match', label: 'Match', mono: true, truncate: 80, value: n => n.match || 'any' },
        { key: 'packets', label: 'Packets', type: 'number', aliases: ['hits'], text: n => Number(n.packets || 0).toLocaleString() },
        { key: 'bytes', label: 'Bytes', type: 'bytes' },
      ],
    })?.set(rows || []);
  }

  // Tiny unicode sparkline for per-peer throughput history.
  function wgSpark(values) {
    const bars = '▁▂▃▄▅▆▇█';
    const v = (values || []).filter(x => typeof x === 'number');
    if (!v.length) return '<span class="muted">-</span>';
    const max = Math.max.apply(null, v) || 1;
    return v.map(x => bars[Math.min(bars.length - 1, Math.floor((x / max) * (bars.length - 1)))]).join('');
  }

  // What a peer's live state says against netplan.
  const WG_DRIFT = { 'not-persistent': 'not in netplan, lost on the next apply', 'config-only': 'in netplan, not up',
    'config-mismatch': 'allowed addresses differ from netplan' };

  function wgSevClass(sev) {
    if (sev === 'CRITICAL' || sev === 'ERROR') return 'off';
    if (sev === 'WARN') return 'warn';
    return 'on';
  }

  // renderWGStats fills the WireGuard-only KPI strip from the WG snapshot.
  // rx/tx errors + drops are interface-level (WireGuard has no per-peer error
  // counters) and summed across every wg device for the global view.
  function renderWGStats(devs) {
    const el = document.getElementById('wg-stats');
    if (!el) return;
    let peers = 0, healthy = 0, warn = 0, down = 0, never = 0, rx = 0, tx = 0;
    let rxErr = 0, txErr = 0, rxDrop = 0, txDrop = 0;
    for (const d of devs) {
      rxErr += (d.rx_errors || 0); txErr += (d.tx_errors || 0);
      rxDrop += (d.rx_dropped || 0); txDrop += (d.tx_dropped || 0);
      for (const p of (d.peers || [])) {
        peers++;
        rx += (p.rx_bytes || 0);
        tx += (p.tx_bytes || 0);
        switch (p.severity) {
          case 'OK': healthy++; break;
          case 'WARN': warn++; break;
          case 'ERROR': down++; break;
          case 'CRITICAL': never++; break;
        }
      }
    }
    const unhealthy = warn + down + never;
    const healthState = peers === 0 ? '' : (down + never > 0 ? 'err' : (warn > 0 ? 'warn' : 'ok'));
    const errTotal = rxErr + txErr;
    const dropTotal = rxDrop + txDrop;
    el.innerHTML = ''
      + kpiTile('Devices', String(devs.length), { sub: 'wg interfaces' })
      + kpiTile('Peers', String(peers), { sub: healthy + ' healthy', state: healthState })
      + kpiTile('Degraded', String(unhealthy), {
          state: unhealthy ? (down + never ? 'err' : 'warn') : '',
          sub: warn + ' stale · ' + down + ' down · ' + never + ' never' })
      + kpiTile('RX', fmtBytes(rx), { arrow: 'down', sub: 'total received' })
      + kpiTile('TX', fmtBytes(tx), { arrow: 'up', sub: 'total sent' })
      + kpiTile('Errors', String(errTotal), {
          state: errTotal ? 'err' : '', sub: rxErr + ' rx · ' + txErr + ' tx (iface)' })
      + kpiTile('Drops', String(dropTotal), {
          state: dropTotal ? 'warn' : '', sub: rxDrop + ' rx · ' + txDrop + ' tx (iface)' });
  }

  // renderWGDashboard fills the dashboard's WireGuard section: an overall
  // "healthy/degraded" line + KPI tiles (D2) and a per-interface summary (D1).
  function renderWGDashboard(devices) {
    const card = document.getElementById('wg-dash-card');
    if (!card) return;
    const devs = devices || [];
    if (!devs.length) { card.hidden = true; return; }
    card.hidden = false;

    let ifaces = devs.length, peers = 0, active = 0, stale = 0, drift = 0, rx = 0, tx = 0, down = 0;
    for (const d of devs) {
      if (!d.up) down++;
      drift += (d.drift_count || 0);
      rx += (d.rx_bytes || 0); tx += (d.tx_bytes || 0);
      for (const p of (d.peers || [])) {
        peers++;
        if (p.severity === 'OK') active++;
        else if (p.severity === 'WARN' || p.severity === 'ERROR') stale++;
      }
    }
    const bad = down > 0 || stale > 0 || drift > 0;
    const overall = document.getElementById('wg-dash-overall');
    if (overall) {
      overall.innerHTML = bad
        ? '<span class="severity severity-WARN">degraded</span>'
        : '<span class="severity severity-INFO">healthy</span>';
    }
    document.getElementById('wg-dash-kpis').innerHTML = ''
      + kpiTile('Tunnels', String(ifaces), { state: down ? 'err' : 'ok', sub: down + ' down' })
      + kpiTile('Peers', active + '/' + peers, { state: stale ? 'warn' : 'ok', sub: 'active / total' })
      + kpiTile('Stale', String(stale), { state: stale ? 'warn' : '', sub: 'handshake stale/down' })
      + kpiTile('Drift', String(drift), { state: drift ? 'warn' : '', sub: 'live ≠ netplan' })
      + kpiTile('RX', fmtBytes(rx), { arrow: 'down', sub: 'total' })
      + kpiTile('TX', fmtBytes(tx), { arrow: 'up', sub: 'total' });

    document.getElementById('wg-dash-ifaces').innerHTML = devs.map(d => {
      const a = (d.peers || []).filter(p => p.severity === 'OK').length;
      const link = d.up ? '<span class="status-pill on">up</span>' : '<span class="status-pill off">down</span>';
      const dr = d.drift_count > 0 ? ' <span class="status-pill warn">drift ' + d.drift_count + '</span>' : '';
      const nm = d.label ? escape(d.label) + ' (' + escape(d.name) + ')' : escape(d.name);
      return '<div class="wg-dash-row"><b>' + nm + '</b> ' + link + dr
        + ' <span class="muted">:' + d.listen_port + ' · ' + a + '/' + (d.peers || []).length + ' peers · '
        + fmtBytes(d.rx_bytes) + '↓ ' + fmtBytes(d.tx_bytes) + '↑</span></div>';
    }).join('');
  }

  // WireGuard: a line per tunnel, then one table of every peer, the
  // worst handshake first, updated in place.
  function renderWireGuard(devices) {
    const el = document.getElementById('wg-body');
    const devs = devices || [];
    renderWGStats(devs);
    if (!el || typeof dataTable !== 'function') return;
    if (!el.querySelector('.wg-devs')) {
      el.replaceChildren();
      const lines = document.createElement('div');
      lines.className = 'wg-devs';
      el.append(lines);
    }
    const line = d => {
      const p = document.createElement('p');
      p.className = 'wg-dev-head';
      const b = document.createElement('b');
      b.textContent = d.label || d.name;
      const bits = [':' + d.listen_port, d.configured_address, (d.peers || []).length + ' peers',
        'received ' + TQ.bytes(d.rx_bytes || 0), 'sent ' + TQ.bytes(d.tx_bytes || 0)];
      const err = (d.rx_errors || 0) + (d.tx_errors || 0);
      if (err) bits.push(err + ' errors' + ((d.err_delta || 0) > 0 ? ', ' + d.err_delta + ' new' : ''));
      p.append(b, ' ', stateCell(!d.up ? 'down' : d.running ? 'up' : 'up, no carrier', !d.up ? 'off' : d.running ? 'on' : 'warn'), ' ',
        stateCell((d.health || 'OK').toLowerCase(), wgSevClass(d.health || 'OK')), ' ',
        stateCell(!d.netplan_known ? 'not in netplan' : d.drift_count > 0 ? d.drift_count + ' peers differ from netplan' : 'matches netplan',
          !d.netplan_known ? '' : d.drift_count > 0 ? 'warn' : 'on'),
        ' ', document.createTextNode(bits.filter(Boolean).join(', ')));
      return p;
    };
    el.querySelector('.wg-devs').replaceChildren(...(devs.length ? devs.map(line)
      : [Object.assign(document.createElement('p'), { className: 'muted', textContent: 'No WireGuard devices found. Reading them needs CAP_NET_ADMIN; a tunnel may still be up.' })]));
    let t = liveTables['wg-peers'];
    if (!t) {
      t = liveTables['wg-peers'] = dataTable({
        id: 'wg-peers', live: true, rowKey: p => p.dev + ' ' + p.public_key,
        sort: [{ id: 'severity', desc: true }, { id: 'name', desc: false }], facets: ['dev', 'severity'],
        empty: { text: 'No peers configured.' },
        columns: [
          { key: 'name', label: 'Peer', type: 'exact', value: p => p.name || p.short },
          { key: 'dev', label: 'Tunnel', type: 'exact', aliases: ['tunnel'] },
          { key: 'severity', label: 'Handshake', type: 'exact', sortValue: p => SEV_RANK[p.severity] || 0,
            text: p => p.handshake, cell: p => stateCell(p.handshake, wgSevClass(p.severity)) },
          { key: 'health', label: 'Health', type: 'exact', value: p => (p.health || p.severity || 'OK').toLowerCase(),
            cell: p => stateCell((p.health || p.severity || 'OK').toLowerCase() + (WG_DRIFT[p.drift] ? ', ' + WG_DRIFT[p.drift] : ''), wgSevClass(p.health || p.severity || 'OK')) },
          { key: 'endpoint', label: 'Endpoint', type: 'address', copy: true },
          { key: 'allowed_ips', label: 'Allowed addresses', type: 'address', aliases: ['allowed', 'addr'], truncate: 48 },
          { key: 'rx_bytes', label: 'Received', type: 'bytes' },
          { key: 'tx_bytes', label: 'Sent', type: 'bytes' },
          { key: 'trend', label: 'Sending', value: p => wgSpark(p.tx_history), filter: false },
          { key: 'public_key', label: 'Public key', type: 'exact', mono: true, truncate: 16, copy: true, hidden: true },
        ],
      });
      el.append(t.el);
    }
    t.set(devs.flatMap(d => (d.peers || []).map(p => ({ ...p, dev: d.label || d.name }))));
  }

  function renderConntrack(ct, allowWrite) {
    ct = ct || {};
    // Utilisation gauge: live entries / nf_conntrack_max.
    const gauge = document.getElementById('conntrack-util');
    if (gauge) {
      if (ct.max > 0) {
        const pct = Math.min(100, Math.round((ct.count / ct.max) * 100));
        const cls = pct >= 95 ? 'off' : pct >= 80 ? 'warn' : 'on';
        gauge.innerHTML = '<span class="status-pill ' + cls + '">' + pct + '% full</span> '
          + '<span class="muted">' + ct.count + ' / ' + ct.max + ' entries</span>';
      } else {
        gauge.innerHTML = '<span class="muted">conntrack not loaded</span>';
      }
    }
    // actButton is a button the page's click handler acts on (data-action).
    const actButton = (label, data, opts) => {
      const b = document.createElement('button');
      b.className = 'btn btn-small' + (opts && opts.danger ? ' btn-danger' : '');
      b.textContent = label;
      if (opts && opts.disabled) { b.disabled = true; b.title = opts.disabled; }
      Object.assign(b.dataset, data);
      return b;
    };
    liveTable('conntrack-body', {
      id: 'connections', url: '#/live/nat', rowKey: f => [f.proto, f.orig_src, f.orig_sport, f.orig_dst, f.orig_dport].join(' '),
      sort: [{ id: 'bytes', desc: true }], facets: ['proto', 'state', 'natted'],
      empty: { text: 'No connections in the table.' },
      actions: f => connActions({ proto: f.proto, src: f.orig_src, dst: f.orig_dst, sport: f.orig_sport, dport: f.orig_dport }),
      columns: [
        { key: 'proto', label: 'Protocol', type: 'exact', text: f => (f.proto || '').toUpperCase() },
        { key: 'src', label: 'Source', type: 'address', aliases: ['addr', 'ip'], value: f => f.orig_src, text: f => f.orig_src + ':' + f.orig_sport, copy: true },
        { key: 'dst', label: 'Destination', type: 'address', aliases: ['addr', 'ip'], value: f => f.orig_dst, text: f => f.orig_dst + ':' + f.orig_dport, copy: true },
        { key: 'port', label: 'Port', type: 'port', value: f => String(f.orig_dport), hidden: true },
        { key: 'natted', label: 'Translated to', type: 'exact', value: f => f.natted ? f.reply_src + ' → ' + f.reply_dst : '' },
        { key: 'state', label: 'State', type: 'exact' },
        { key: 'bytes', label: 'Bytes', type: 'bytes' },
        { key: 'timeout_sec', label: 'Expires in', type: 'duration', text: f => f.timeout_sec + ' s' },
        { key: 'flush', label: 'Connection', value: () => '', filter: false,
          cell: f => actButton('End', { action: 'ct-flush', flow: JSON.stringify(f) },
            allowWrite ? { danger: true } : { disabled: 'Allow netops writes in Settings to end connections' }) },
      ],
    })?.set(ct.flows || []);
  }

  function renderTCPDump(rows) {
    const b = (label, action, id, danger) => {
      const x = document.createElement('button');
      x.className = 'btn btn-small' + (danger ? ' btn-danger' : '');
      x.textContent = label;
      Object.assign(x.dataset, { action, id });
      return x;
    };
    liveTable('td-body', {
      id: 'captures', rowKey: j => j.id, sort: [{ id: 'state', desc: false }, { id: 'id', desc: true }], facets: ['state', 'iface'],
      empty: { text: 'No captures yet. Start one above.' },
      columns: [
        { key: 'id', label: 'Capture', type: 'exact', mono: true },
        { key: 'state', label: 'State', type: 'exact', sortValue: j => j.state === 'running' ? 0 : j.state === 'failed' ? 1 : 2,
          cell: j => stateCell(j.state, j.state === 'running' ? 'on' : j.state === 'failed' ? 'off' : '') },
        { key: 'iface', label: 'Interface', type: 'exact', aliases: ['if'] },
        { key: 'bytes', label: 'Size', type: 'bytes' },
        { key: 'filter', label: 'Filter', mono: true, value: j => j.filter || 'any', truncate: 60 },
        { key: 'output_path', label: 'File', mono: true, truncate: 40, copy: true },
        { key: 'do', label: '', value: () => '', filter: false,
          cell: j => j.state === 'running' ? b('Stop', 'td-stop', j.id) : b('Remove', 'td-remove', j.id, true) },
      ],
    })?.set(rows || []);
  }

  // Alerts: the worst first, then the newest.
  function renderAlerts(rows) {
    liveTable('alerts-body', {
      id: 'alerts', url: '#/live/alerts', rowKey: a => a.ts + ' ' + a.severity + ' ' + a.message,
      sort: [{ id: 'severity', desc: true }, { id: 'ts', desc: true }], facets: ['severity'],
      empty: { text: 'No open alerts.' },
      columns: [
        { key: 'severity', label: 'Severity', type: 'exact', aliases: ['sev'], sortValue: a => SEV_RANK[a.severity] || 0,
          cell: a => { const s = document.createElement('span'); s.className = 'severity severity-' + a.severity; s.textContent = a.severity; return s; } },
        { key: 'ts', label: 'When', type: 'time', aliases: ['time', 'since'] },
        { key: 'message', label: 'What', truncate: 160 },
      ],
    })?.set(rows || []);
  }

  function renderCapture(c) {
    const pill = document.getElementById('capture-pill');
    pill.textContent = c.running ? 'capture ON' : 'capture OFF';
    pill.classList.toggle('on', c.running);
    pill.classList.toggle('off', !c.running);
    document.getElementById('capture-ifaces').textContent =
      c.running ? (c.ifaces && c.ifaces.length ? c.ifaces.join(', ') : 'auto-discover') : '';
  }

  function renderIPFIX(view) {
    const el = document.getElementById('ipfix-status');
    if (!view) { el.textContent = 'status: -'; return; }
    let line = view.enabled ? 'enabled' : 'disabled';
    if (view.dialed) line += ' · dialed ' + view.endpoint;
    if (view.last_send) line += ' · last send ' + view.last_send;
    if (view.last_err) line += ' · ERROR: ' + view.last_err;
    el.textContent = 'status: ' + line;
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
    const status = document.getElementById('history-status');
    const t = liveTable('history-body', {
      id: 'sessions', live: false, rowKey: x => x.id, sort: [{ id: 'started_at', desc: true }],
      href: x => '#/live/history?open=' + encodeURIComponent(x.id), onOpen: x => openHistorySession(x.id),
      empty: { text: 'No sessions recorded yet.' },
      columns: [
        { key: 'id', label: 'Session', type: 'exact', mono: true, truncate: 22 },
        { key: 'started_at', label: 'Started', type: 'time', aliases: ['started'] },
        { key: 'ended_at', label: 'Ended', type: 'time', aliases: ['ended'], text: x => x.ended_at ? TQ.ago(x.ended_at) : 'running' },
        { key: 'duration_ms', label: 'Length', type: 'number', aliases: ['length'], text: x => fmtDuration(x.duration_ms) },
        { key: 'targets', label: 'Probe targets', type: 'address', aliases: ['target'] },
      ],
    });
    if (!t) return;
    if (status) status.textContent = '';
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
      id: 'session-anomalies', live: false, rowKey: a => [a.ts, a.severity, a.message].join(' '),
      sort: [{ id: 'ts', desc: false }], facets: ['severity'],
      empty: { text: 'No anomalies were recorded in this session.' },
      columns: [
        { key: 'ts', label: 'When', type: 'time' },
        { key: 'severity', label: 'Severity', type: 'exact', sortValue: a => SEV_RANK[a.severity] || 0,
          cell: a => { const x = document.createElement('span'); x.className = 'severity severity-' + (a.severity || ''); x.textContent = a.severity || ''; return x; } },
        { key: 'message', label: 'What', truncate: 160 },
      ],
    });
    const snapshots = liveTable('history-snapshots-body', {
      id: 'session-snapshots', live: false, rowKey: e => String(e.id), sort: [{ id: 'ts', desc: false }], facets: ['kind'],
      empty: { text: 'No snapshots were taken in this session.' },
      columns: [
        { key: 'id', label: 'Snapshot', type: 'number', mono: true },
        { key: 'kind', label: 'Kind', type: 'exact' },
        { key: 'ts', label: 'When', type: 'time' },
        { key: 'inspect', label: '', value: () => '', filter: false, cell: e => {
          const b = document.createElement('button');
          b.className = 'btn btn-small';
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
    card.hidden = false;
    title.textContent = 'Snapshot #' + id + ' - loading…';
    body.textContent = '';
    try {
      const r = await api('/api/session/snapshot?id=' + encodeURIComponent(id));
      if (!r) return;
      title.textContent = 'Snapshot #' + r.id + ' · ' + r.kind + ' · ' + r.ts;
      body.textContent = r.payload || '(empty payload)';
    } catch (e) {
      body.textContent = 'error: ' + (e.message || e);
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
    dashboard: s => {
      renderGrade(s.grade || {});
      renderKpis(s);
      renderWGDashboard(s.wireguard);
      renderBandwidth(s.bandwidth || []);
      renderWiFi(s.wifi);
      renderTargets(s.targets, s.latency_series);
      renderDNS(s.dns, s.dns_series);
    },
    flows: s => {
      renderCapture(s.capture || { running: false, ifaces: [] });
      renderFlows(s.flows);
      renderFlowsSankey(s.flows);
    },
    talkers:   s => renderTalkers(s.top_hosts, s.top_processes, s.top_services),
    devices:   s => { renderDevices(s.devices); renderIdentities(s.identities); },
    neighbours: s => renderNeighbours(s.neighbours, s.ip_conflicts),
    ifaces:    s => { renderIfaces(s.ifaces, s.wifi); renderWatcher(s.watcher); },
    wifi:      s => renderWiFiDetail(s.wifi),
    kroutes:   s => { renderRoutes(s.routes); renderWatcher(s.watcher); },
    // The raw state of the kernel, read-only; the object pages show what
    // each object does.
    diagnostics: s => { renderFirewall(s.model_rules, s.firewall, s.firewall_rules); renderNAT(s.model_nat); },
    connections: s => renderConntrack(s.conntrack, s.thresholds && s.thresholds.allow_netops_write),
    logs:      s => { renderFirewallLog(s.firewall_log); renderHostAudit(s.audit); },
    wireguard: s => { renderWireGuard(s.wireguard); renderIPsec(s.ipsec); },
    tcpdump:   s => renderTCPDump(s.tcpdump),
    alerts:    s => renderAlerts(s.anomalies),
    health:    s => renderHealth(s.subsystems, s.privsep),
    settings:  s => { renderIPFIX(s.ipfix); renderLogExports(s.log_exports); },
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
    // The object pages read the newest snapshot for their live columns.
    window.liveSnap = snap;
    renderActive();
    // The dashboard's attention strip and charts read every push.
    document.dispatchEvent(new CustomEvent('testudo:snapshot', { detail: snap }));
  }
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
    es.addEventListener('end', () => { disconnectLive(); window.location.href = '/login'; });
    es.onerror = () => {
      markStale();
      // The browser retries a dropped connection by itself; a refused one
      // (the session is gone, the server restarted) is closed for good.
      if (es.readyState !== EventSource.CLOSED) return;
      disconnectLive();
      clearTimeout(liveRetry);
      liveRetry = setTimeout(async () => {
        const res = await fetch('/api/me').catch(() => null);
        if (res && res.status === 401) { window.location.href = '/login'; return; }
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
  ['sankey-metric', 'sankey-topn'].forEach(id => {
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
