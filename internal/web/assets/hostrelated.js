// What a host brings with it (docs/integration/adr-journeys.md, step 3.6):
// in the host's form, the objects that publish and serve it are offered as
// checkboxes, each with its consequence in one line, where its defaults
// came from, and its conflicts with their fixes. Ticked ones are saved with
// the host into one change set, reviewed like a wizard's, and applied
// together with one confirmation.
//
// hostRelated(obj, f, panel) returns { active, save(body, ui) }, or
// null when the user cannot create hosts.
function hostRelated(obj, f, panel) {
  'use strict';
  const id = obj?.id || uuid();
  let props = [], timer = null, last = '';
  const choice = {};   // key → index of the chosen fix (default: the proposal's own write)
  const ticked = {};   // key → bool, once the user changed it
  const box = el('section', { class: 'cfg-card host-related', 'aria-labelledby': 'host-related-h' },
    el('h3', { id: 'host-related-h', text: 'With this host' }),
    el('p', { class: 'dim', text: 'Ticked objects are made or changed with the host, in one change you review before it applies.' }));
  const list = el('div', { class: 'hr-list' });
  box.append(list);
  panel.append(box);

  const current = () => {
    let b;
    try { b = f.collect(); } catch { return null; }
    return { id, name: b.name || '', addresses: b.addresses || [], fqdns: b.fqdns || [], mac: b.mac || '' };
  };
  // A new host starts with the proposals ticked; editing one offers them
  // unticked, so a plain edit stays a plain edit.
  const isOn = p => p.allowed && (ticked[p.key] ?? (obj ? false : p.checked));

  async function refresh() {
    const h = current();
    if (!h || !h.name) { fill(list, el('p', { class: 'dim', text: 'Name the host and give it an address to see what comes with it.' })); props = []; return; }
    const key = JSON.stringify(h);
    if (key === last) return;
    last = key;
    const r = await api('POST', '/hosts/related', h);
    if (!r.ok) { fill(list, el('p', { class: 'err', text: r.data?.message || 'What comes with the host could not be worked out.' })); props = []; return; }
    props = r.data.proposals || [];
    paint();
  }

  function paint() {
    if (!props.length) { fill(list, Empty.node('objects.hostRelated', { compact: true })); return; }
    fill(list, props.map(p => {
      const cb = el('input', { type: 'checkbox', id: 'hr-' + p.key, checked: isOn(p), disabled: !p.allowed,
        onchange: () => { ticked[p.key] = cb.checked; } });
      const row = el('div', { class: 'hr-item' + (p.allowed ? '' : ' hr-denied') },
        el('label', { for: 'hr-' + p.key }, cb, ' ', el('strong', { text: p.title })),
        el('p', { class: 'hr-consequence', text: p.consequence }),
        p.default ? el('p', { class: 'dim hr-default', text: 'From ' + p.default + '.' }) : null,
        p.allowed ? null : el('p', { class: 'dim', text: 'Needs ' + p.needs + '.' }));
      for (const c of p.conflicts || []) {
        const fixes = (c.fixes || []).map((fx, i) => el('label', { class: 'hr-fix' },
          el('input', { type: 'radio', name: 'hr-fix-' + p.key, checked: (choice[p.key] ?? 0) === i, onchange: () => { choice[p.key] = i; } }), ' ', fx.label));
        row.append(el('div', { class: 'hr-conflict', role: 'note' }, Sheet.icon('triangle-alert'), el('span', { text: c.message }),
          fixes.length ? el('fieldset', { class: 'hr-fixes' }, el('legend', { class: 'visually-hidden', text: 'What to do' }), fixes) : null));
      }
      return row;
    }));
  }

  // The write a ticked proposal makes: its chosen fix's, or its own.
  function writeOf(p) {
    const c = (p.conflicts || []).find(c => (c.fixes || []).length);
    if (c && choice[p.key] != null) return c.fixes[choice[p.key]].write || null;
    return p.write || null;
  }

  const form_ = panel.closest('form') || panel;
  form_.addEventListener('input', () => { clearTimeout(timer); timer = setTimeout(refresh, 400); });
  refresh();

  return {
    // active: something is ticked that the host's save brings along.
    active: () => props.some(p => isOn(p) && writeOf(p)),
    // save writes the host and the ticked objects into a change set, shows
    // the review, and applies on the user's word.
    async save(body, ui) {
      const cs = await api('POST', '/changesets', { name: 'host: ' + (body.name || id).slice(0, 50) });
      if (!cs.ok) { fill(ui.status, el('p', { class: 'err', text: cs.data?.message || 'The change could not be started.' })); return null; }
      const csID = cs.data.id;
      const drop = () => api('DELETE', '/changesets/' + csID);
      const fail = msg => { drop(); fill(ui.status, el('p', { class: 'err', text: msg })); return null; };
      const hostWrite = obj
        ? await api('PUT', `/hosts/${id}?changeset=${csID}`, { ...obj, ...body, id }, { 'If-Match': `"${obj.version}"` })
        : await api('POST', `/hosts?changeset=${csID}`, { ...body, id });
      if (!hostWrite.ok) return fail('The host: ' + (hostWrite.data?.message || hostWrite.status));
      const noPTR = !isOn(props.find(p => p.key === 'ptr') || { allowed: true, checked: true });
      for (const p of props) {
        const w = isOn(p) ? writeOf(p) : null;
        if (!w) continue;
        const o = { ...w.object };
        if (noPTR && p.write?.plural === 'dns-records') o.no_ptr = true;
        const r = w.method === 'PUT'
          ? await api('PUT', `/${w.plural}/${w.id}?changeset=${csID}`, o, { 'If-Match': `"${w.version}"` })
          : await api('POST', `/${w.plural}?changeset=${csID}`, o);
        if (!r.ok) return fail(`${p.title}: ${r.data?.message || r.status}` + (r.data?.fields || []).map(x => ` ${x.field} ${x.message}`).join(';'));
      }
      const plan = await api('POST', '/plan', { changesets: [csID] });
      if (!plan.ok) return fail('The model refuses the change. ' + (plan.data?.message || ''));
      // The review: every object, then one apply.
      const changes = plan.data.changes || [];
      const kindTitle = k => S.byKind[k]?.title || k;
      const im = plan.data.impact;
      const ok = await Feedback.confirm({ title: 'Apply the host and what comes with it?', confirmLabel: 'Apply all',
        body: `${changes.length} objects, applied as one change${im?.confirm ? ' that waits for your confirmation' : ''}:`,
        impact: changes.map(ch => `${ch.type === 'create' ? 'New' : 'Changed'} ${kindTitle(ch.kind).toLowerCase()} ${ch.name}`) });
      if (!ok) { drop(); return null; }
      const r = await api('POST', '/apply', { changesets: [csID], note: 'host ' + body.name + ' with what comes with it' });
      if (!r.ok) return fail('Not applied; nothing changed. ' + (r.data?.message || ''));
      afterWrite(r);
      return { id, name: body.name };
    },
  };
}

// hostRelease offers what deleting a host concerns (ADR I3): each object
// derived from it is detached (keeps the host's values as its own) or
// deleted with it, in one reviewed change. It answers false when nothing
// derives from the host, so the usual delete goes on.
async function hostRelease(obj, status, done) {
  'use strict';
  const r = await api('GET', `/hosts/${obj.id}/release`);
  if (!r.ok) return false;
  const deps = r.data.dependents || [], blocking = r.data.blocking || [];
  if (!deps.length) return false;
  if (blocking.length) {
    fill(status, el('p', { class: 'err', text: `${obj.name} is still used by these; change them first:` }),
      el('ul', { class: 'refs-list' }, blocking.map(u => el('li', {}, pill(u.kind, u.id, u.name, u.field)))));
    return true;
  }
  const pick = {};
  const rows = deps.map(d => {
    pick[d.id] = (d.options.find(o => o.key === 'detach') || d.options[0]).key;
    return el('li', {}, pill(d.kind, d.id, d.name), ' ', el('span', { text: d.what }),
      el('fieldset', { class: 'hr-fixes' }, el('legend', { class: 'visually-hidden', text: 'What happens to ' + d.name }),
        d.options.map(o => el('label', { class: 'hr-fix' }, el('input', { type: 'radio', name: 'rel-' + d.id, checked: pick[d.id] === o.key,
          onchange: () => { pick[d.id] = o.key; } }), ' ', o.label))));
  });
  const go = el('button', { type: 'button', class: 'danger', text: `Delete ${obj.name} with these` });
  go.onclick = () => Feedback.busy(go, async () => {
    const cs = await api('POST', '/changesets', { name: 'delete host ' + obj.name.slice(0, 40) });
    if (!cs.ok) return fill(status, el('p', { class: 'err', text: cs.data?.message || 'The change could not be started.' }));
    const id = cs.data.id;
    const fail = msg => { api('DELETE', '/changesets/' + id); fill(status, el('p', { class: 'err', text: msg })); };
    for (const d of deps) {
      for (const w of d.options.find(o => o.key === pick[d.id]).writes) {
        const res = await api(w.method, `/${w.plural}/${w.id}?changeset=${id}`, w.method === 'DELETE' ? undefined : w.object, { 'If-Match': `"${w.version}"` });
        if (!res.ok) return fail(`${d.name}: ${res.data?.message || res.status}`);
      }
    }
    const del = await api('DELETE', `/hosts/${obj.id}?changeset=${id}`, undefined, { 'If-Match': `"${obj.version}"` });
    if (!del.ok) return fail(del.data?.message || `${obj.name} could not be deleted.`);
    const res = await api('POST', '/apply', { changesets: [id], note: `delete host ${obj.name} and release what derived from it` });
    if (!res.ok) return fail('Not applied; nothing changed. ' + (res.data?.message || ''));
    afterWrite(res);
    if (done) done();
  });
  fill(status, el('div', { class: 'cfg-planned host-release' }, el('p', { text: `${deps.length === 1 ? 'One object derives' : deps.length + ' objects derive'} from ${obj.name}:` }),
    el('ul', { class: 'refs-list' }, rows), go));
  return true;
}
