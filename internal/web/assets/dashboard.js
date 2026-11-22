// The dashboard's own additions: status tiles of the firewall and the
// cluster (pending change, HA, tunnels, certificates, conntrack), each
// opening the page behind it, and tiles each user hides and orders. The
// live tiles of app.js are rebuilt on every push; their order and
// visibility are applied again after each.
(function () {
  'use strict';
  const card = document.querySelector('.kpi-card');
  if (!card) return;
  let user = 'anyone';
  const key = () => 'testudo.tiles.' + user;
  const prefs = () => { try { return JSON.parse(localStorage.getItem(key())) || { hidden: [], order: [] }; } catch { return { hidden: [], order: [] }; } };
  const save = p => { try { localStorage.setItem(key(), JSON.stringify(p)); } catch { /* private mode */ } };
  const labelOf = t => t.querySelector('.kpi-label')?.textContent.replace(/[↑↓]/g, '').trim() || '';
  let editing = false;

  // Status tiles.
  const group = document.createElement('div');
  group.className = 'kpi-group';
  group.innerHTML = '<div class="kpi-group-label">Firewall &amp; cluster</div><div class="kpi-strip" id="kpi-status"></div>';
  card.querySelector('.kpi-group')?.before(group);
  const strip = group.querySelector('#kpi-status');
  const tile = (label, value, sub, state, go) => {
    const t = document.createElement('button');
    t.type = 'button';
    t.className = 'kpi-tile kpi-link' + (state ? ' ' + state : '') + (/^(0|0 %|none)$/.test(value) ? ' quiet' : '');
    t.innerHTML = '<div class="kpi-label"></div><div class="kpi-value"></div><div class="kpi-sub"></div>';
    t.querySelector('.kpi-label').textContent = label;
    t.querySelector('.kpi-value').textContent = value;
    t.querySelector('.kpi-sub').textContent = sub || '';
    t.addEventListener('click', () => { if (!editing) go(); });
    return t;
  };
  const open = (tab, hash) => () => {
    document.querySelector(`.tab[data-tab="${tab}"]`)?.click();
    if (hash) setTimeout(() => { location.hash = hash; }, 0);
  };
  const json = async p => { try { const r = await fetch(p, { credentials: 'same-origin' }); return r.ok ? r.json() : null; } catch { return null; } };
  async function status() {
    if (!document.querySelector('.pane[data-pane="dashboard"]')?.classList.contains('active')) return;
    const [apply, cluster, rt, snap] = await Promise.all([json('/api/v1/apply'), json('/api/v1/cluster'), json('/api/v1/runtime'), json('/api/snapshot')]);
    const tiles = [];
    const p = apply?.pending;
    tiles.push(tile('Pending change', p ? `#${p.index}` : 'none', p ? `by ${p.actor}, waits for confirmation` : 'the model is settled',
      p ? 'warn' : '', open('changes', '#/changesets')));
    if (cluster?.enabled) {
      const m = cluster.members || [];
      tiles.push(tile('Cluster', cluster.quorum ? `${m.length} members` : 'no majority', cluster.leader ? `led by ${cluster.leader}` : '',
        cluster.quorum ? '' : 'bad', open('cluster', '#/cluster-overview')));
    }
    const wg = snap?.wireguard || [], ipsec = snap?.ipsec || [];
    const peers = wg.flatMap(d => d.peers || []);
    const stale = peers.filter(x => x.severity && x.severity !== 'OK' && x.severity !== 'INFO').length;
    if (peers.length || ipsec.length) {
      tiles.push(tile('Tunnels', `${peers.length - stale + ipsec.filter(s => s.state === 'ESTABLISHED' || s.established).length}/${peers.length + ipsec.length}`,
        stale ? `${stale} WireGuard peers without a recent handshake` : 'up', stale ? 'warn' : '', open('wireguard')));
    }
    const certs = Object.values(rt?.certificates || {});
    const soon = certs.filter(c => c.not_after && (new Date(c.not_after) - Date.now()) < 21 * 864e5);
    if (certs.length) {
      tiles.push(tile('Certificates', soon.length ? `${soon.length} expire soon` : `${certs.length} valid`, soon.length ? 'within 21 days' : '',
        soon.length ? 'warn' : '', open('certs', '#/certificates')));
    }
    const ct = snap?.conntrack;
    if (ct?.max) {
      const pct = Math.round(100 * (ct.count || ct.entries || 0) / ct.max);
      tiles.push(tile('Connection table', `${pct} %`, `${(ct.count || ct.entries || 0).toLocaleString()} of ${ct.max.toLocaleString()}`,
        pct > 80 ? 'bad' : pct > 60 ? 'warn' : '', open('flows')));
    }
    strip.replaceChildren(...tiles);
    arrange();
  }

  // arrange applies the user's hidden tiles and order to every strip.
  function arrange() {
    const p = prefs();
    for (const t of card.querySelectorAll('.kpi-tile')) {
      const l = labelOf(t);
      t.hidden = !editing && p.hidden.includes(l);
      t.classList.toggle('kpi-hidden', editing && p.hidden.includes(l));
      const i = p.order.indexOf(l);
      t.style.order = i < 0 ? 1000 : String(i);
      t.querySelector('.kpi-tools')?.remove();
      if (editing) {
        const tools = document.createElement('span');
        tools.className = 'kpi-tools';
        const b = (text, label, fn) => {
          const x = document.createElement('button');
          x.type = 'button';
          x.textContent = text;
          x.setAttribute('aria-label', `${label} ${l}`);
          x.addEventListener('click', e => { e.stopPropagation(); fn(); });
          return x;
        };
        tools.append(b('←', 'Move earlier', () => move(t, -1)), b('→', 'Move later', () => move(t, 1)),
          b(p.hidden.includes(l) ? 'Show' : 'Hide', p.hidden.includes(l) ? 'Show' : 'Hide', () => {
            const q = prefs();
            q.hidden = q.hidden.includes(l) ? q.hidden.filter(x => x !== l) : [...q.hidden, l];
            save(q);
            arrange();
          }));
        t.append(tools);
      }
    }
  }
  function move(t, by) {
    const strip = t.parentElement;
    const labels = [...strip.querySelectorAll('.kpi-tile')].sort((a, b) => (+a.style.order || 0) - (+b.style.order || 0)).map(labelOf);
    const i = labels.indexOf(labelOf(t));
    const j = i + by;
    if (j < 0 || j >= labels.length) return;
    [labels[i], labels[j]] = [labels[j], labels[i]];
    const p = prefs();
    p.order = [...labels, ...p.order.filter(l => !labels.includes(l))];
    save(p);
    arrange();
  }

  const edit = document.createElement('button');
  edit.type = 'button';
  edit.className = 'kpi-edit';
  edit.textContent = 'Customise tiles';
  edit.setAttribute('aria-pressed', 'false');
  edit.addEventListener('click', () => {
    editing = !editing;
    edit.textContent = editing ? 'Done' : 'Customise tiles';
    edit.setAttribute('aria-pressed', String(editing));
    card.classList.toggle('kpi-editing', editing);
    arrange();
  });
  card.querySelector('h2')?.append(' ', edit);
  // Rebuilt by the live pushes: arranged again after each. Arranging
  // changes the tiles too, so the observer is off meanwhile.
  let pending = false;
  const watch = () => obs.observe(card, { childList: true, subtree: true });
  const obs = new MutationObserver(() => {
    if (pending) return;
    pending = true;
    requestAnimationFrame(() => { obs.disconnect(); arrange(); watch(); pending = false; });
  });
  watch();
  json('/api/v1/whoami').then(w => { if (w?.name) user = w.name; arrange(); });
  status();
  setInterval(status, 10000);
  document.querySelector('.tab[data-tab="dashboard"]')?.addEventListener('click', () => setTimeout(status, 50));
})();
