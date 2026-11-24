// Wall mode (ADR O6, docs/design/dashboards/adr-overviews.md): one
// overview at a time, large and read-only, rotating through the display's
// overviews. /console/wall/state says what this screen may show; without
// a wall cookie or a session it shows a pairing code and waits for an
// administrator to enter it under Users & authentication.
(function () {
  'use strict';
  const main = document.getElementById('wall-main');
  const mk = (tag, cls, text) => { const n = document.createElement(tag); if (cls) n.className = cls; if (text != null) n.textContent = text; return n; };
  const NS = 'http://www.w3.org/2000/svg';
  const icon = name => {
    const s = document.createElementNS(NS, 'svg');
    s.setAttribute('class', 'i'); s.setAttribute('aria-hidden', 'true');
    const u = document.createElementNS(NS, 'use');
    u.setAttribute('href', '/static/vendor/lucide/sprite.svg#' + name);
    s.append(u);
    return s;
  };
  const hhmm = d => d.toLocaleTimeString([], { hour: '2-digit', minute: '2-digit', hourCycle: 'h23' });
  const getJSON = async url => {
    const r = await fetch(url, { credentials: 'same-origin', cache: 'no-store' });
    return { status: r.status, body: await r.json().catch(() => ({})) };
  };

  // The clock in the bar: a wall is read from across a room.
  const clock = document.getElementById('wall-clock');
  const tick = () => { const d = new Date(); clock.textContent = hhmm(d); clock.dateTime = d.toISOString(); };
  tick();
  setInterval(tick, 10000);

  // A message in the middle of the screen: a title, a line, maybe more.
  function notice(iconName, title, ...lines) {
    const box = mk('section', 'wall-notice');
    box.append(icon(iconName), mk('h1', '', title), ...lines);
    main.replaceChildren(box);
    return box;
  }

  // ---- pairing ----
  let pairTimer = 0;
  async function pair() {
    clearTimeout(pairTimer);
    const r = await getJSON('/console/wall/pair').catch(() => null);
    if (!r || r.status !== 200) {
      notice('circle-x', 'This screen cannot be paired right now',
        mk('p', '', r?.status === 429 ? 'Too many screens are waiting to be paired. It tries again in a minute.' : 'The console does not answer. It tries again in a minute.'));
      pairTimer = setTimeout(pair, 60000);
      return;
    }
    const code = r.body.code;
    const codeEl = mk('p', 'wall-code', code);
    codeEl.setAttribute('aria-label', 'Pairing code ' + code.split('').join(' '));
    const until = new Date(r.body.expires);
    notice('monitor', 'Pair this screen',
      mk('p', '', 'In the console, open Users & authentication, then Wall displays, choose Pair a display and enter:'),
      codeEl,
      mk('p', 'wall-sub', `The code is good until ${hhmm(until)}; then this screen shows a new one.`));
    const poll = async () => {
      const p = await getJSON('/console/wall/pair?code=' + encodeURIComponent(code)).catch(() => null);
      if (p?.body?.state === 'paired') return start();
      if (!p || p.body.state === 'expired' || Date.now() > until.getTime()) return pair();
      pairTimer = setTimeout(poll, 3000);
    };
    pairTimer = setTimeout(poll, 3000);
  }

  // ---- the wall ----
  async function start() {
    clearTimeout(pairTimer);
    const r = await getJSON('/console/wall/state').catch(() => null);
    if (!r || r.status !== 200) {
      notice('circle-x', 'The console does not answer', mk('p', '', 'This screen tries again in a minute.'));
      return setTimeout(start, 60000);
    }
    const s = r.body;
    if (s.mode === 'pair') return pair();
    if (s.mode === 'pair-elsewhere') {
      const a = mk('a', 'btn btn-primary', 'Pair a display');
      a.href = '/#/wall-displays/new';
      return notice('shield', 'A wall does not run with a session that can change things',
        mk('p', '', `You are signed in as ${s.user}. Open this address on the screen itself: it shows a code to enter here.`), a);
    }
    document.getElementById('wall-name').textContent = s.name || '';
    show(s.overviews || ['home'], (s.rotate_seconds || 60) * 1000);
  }

  // show mounts one OverviewPage per overview and shows them in turn.
  function show(areas, every) {
    const dots = document.getElementById('wall-dots');
    const panes = areas.map(area => {
      const pane = mk('div', 'wall-pane');
      pane.dataset.pane = 'wall-' + area;
      pane.hidden = true;
      main.append(pane);
      return pane;
    });
    main.replaceChildren(...panes);
    dots.replaceChildren(...areas.map(() => mk('li', 'wall-dot')));
    dots.hidden = areas.length < 2;
    let at = -1;
    const turn = () => {
      at = (at + 1) % panes.length;
      panes.forEach((p, i) => { p.hidden = i !== at; dots.children[i]?.toggleAttribute('aria-current', i === at); });
      const pane = panes[at];
      if (!pane.dataset.mounted) {
        pane.dataset.mounted = '1';
        OverviewPage.mount(pane, areas[at], { wall: true, range: '24h', onUnauthorized: () => location.reload() });
      } else {
        document.dispatchEvent(new CustomEvent('testudo:pane', { detail: pane.dataset.pane }));
      }
    };
    turn();
    if (panes.length > 1) setInterval(turn, every);
  }

  document.addEventListener('DOMContentLoaded', start);
})();
