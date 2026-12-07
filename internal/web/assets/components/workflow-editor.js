// WorkflowEditor (docs/decisions/0043-access-workflows-and-device-posture.md,
// decision 5): an access policy's workflow drawn as a flow from the person
// to the resource. Every step is a node; steps are added from a palette and
// moved along the flow, which stays one line because the order is the
// model. A step with a guard gets a bypass edge, labelled with who skips
// it, so the canvas shows every path a request can take; a guarded step
// with an otherwise branch puts that branch's check on the bypass, as a
// node of its own beside the step. Clicking a node
// opens its settings beside the canvas. Try it runs the workflow for one
// person against the live model and lights their path.
//
//   const w = WorkflowEditor({ value: steps, readOnly, sources: ['local', …],
//     field: (name, value) => ({ node, get }),      // a settings field of a step
//     names: async (kind, ids) => ['alice', …],     // names of referenced objects
//     people: async () => [{ id, name }],           // who Try it may run for
//     tryIt: async (steps, user) => result,         // POST /access-policies/try
//     onChange });
//   w.node; w.get() → steps; w.mark('steps[2].sources: …')
const SPRITE = '/static/vendor/lucide/sprite.svg#';
const SVG = 'http://www.w3.org/2000/svg';

// What every step type is, in the order a new workflow lists them. fields
// are the step's own settings; fixed steps (who, grant) cannot be moved,
// guarded or switched off; unguarded ones (device) take no guard.
export const STEPS = {
  who: { title: 'Who', icon: 'users', fields: ['users', 'groups', 'everyone'], fixed: true },
  signed_in_through: { title: 'Signed in through', icon: 'log-in', fields: ['sources'] },
  from: { title: 'From', icon: 'map-pin', fields: ['zones'] },
  device: { title: 'Device', icon: 'smartphone', fields: ['require_mdm', 'os', 'min_os_version', 'screen_lock', 'disk_encrypted', 'managed', 'compliant', 'not_jailbroken', 'max_report_age'], unguarded: true,
    note: 'Checked for everyone on the VPN: the Testudo app on a paired phone reports its state, or an MDM connection does for the phone, and the packet filter checks it while access lasts. Compliant and Not jailbroken need the MDM.' },
  time: { title: 'Time', icon: 'calendar-clock', fields: ['days', 'start_time', 'end_time', 'time_zone', 'calendar'], unguarded: true,
    note: 'Checked for everyone the policy names: the packet filter opens the access when the window opens and closes it, cutting its connections, when the window closes. A holiday calendar keeps it shut on public holidays and its own closed days, and opens it on its extra openings.' },
  second_factor: { title: 'Second factor', icon: 'key-round', fields: [] },
  approval: { title: 'Approval', icon: 'shield-check', fields: [] },
  grant: { title: 'Grant', icon: 'clock', fields: ['max_duration'], fixed: true },
};
const ORDER = Object.keys(STEPS);
// The checks an otherwise branch may be (model.ElseTypes).
export const ELSE_TYPES = ['signed_in_through', 'second_factor', 'approval'];

function h(tag, attrs = {}, ...kids) {
  const n = document.createElement(tag);
  for (const [k, v] of Object.entries(attrs)) {
    if (v == null || v === false) continue;
    if (k === 'text') n.textContent = v;
    else if (k.startsWith('on')) n.addEventListener(k.slice(2), v);
    else n.setAttribute(k, v === true ? '' : v);
  }
  for (const k of kids.flat()) if (k != null && k !== false) n.append(k);
  return n;
}
function icon(name) {
  const s = document.createElementNS(SVG, 'svg');
  s.setAttribute('class', 'i');
  s.setAttribute('aria-hidden', 'true');
  const u = document.createElementNS(SVG, 'use');
  u.setAttribute('href', SPRITE + name);
  s.append(u);
  return s;
}
const list = (xs, none) => xs.length ? xs.join(', ') : none;

// sentence says what a step checks, in words; refs are names already
// looked up (kind:id → name).
export function sentence(step, refs = {}) {
  const named = (kind, ids) => (ids || []).map(id => refs[kind + ':' + id] || '…');
  switch (step.type) {
    case 'who': {
      const parts = [...named('user', step.users), ...named('group', step.groups).map(g => g + ' (group)')];
      if (step.everyone) parts.unshift('every signed-in user');
      return parts.length ? list(parts) : 'nobody yet: name users or groups';
    }
    case 'signed_in_through': return 'through ' + list(step.sources || [], 'no source yet');
    case 'from': return 'from ' + list(named('zone', step.zones), 'no zone yet');
    case 'device': {
      const parts = [!step.os ? 'any system' : step.min_os_version ? `${step.os} ${step.min_os_version} or newer` : step.os];
      if (step.screen_lock) parts.push('screen lock');
      if (step.disk_encrypted) parts.push('encrypted');
      if (step.managed) parts.push('managed');
      if (step.compliant) parts.push('compliant');
      if (step.not_jailbroken) parts.push('not jailbroken');
      return `a phone with ${list(parts)}; ${step.require_mdm ? 'as an MDM reports it' : 'reported'} in the last ${step.max_report_age || '1h'}`;
    }
    case 'time': {
      if (!step.time_zone) return 'no time zone yet: pick one';
      const days = (step.days || []).length ? step.days.join(', ') : 'every day';
      const hours = step.start_time || step.end_time ? `${step.start_time || '00:00'}–${step.end_time || '24:00'}` : 'all day';
      const except = step.calendar ? `, closed on the days of ${named('holiday_calendar', [step.calendar])[0]}` : '';
      return `${days}, ${hours} (${step.time_zone})${except}`;
    }
    case 'second_factor': return 'a second factor when asking';
    case 'approval': return 'an approver says yes, never the requester';
    case 'grant': return step.max_duration ? `at most ${step.max_duration}` : 'no longest grant yet';
    default: return step.type;
  }
}

// guardText says who a guarded step applies to and what the others get:
// a skip, or the check of its otherwise branch (other).
export function guardText(step, sources) {
  const on = step.when?.signed_in_through || [];
  if (!on.length) return null;
  const rest = on.length < sources.length;
  const other = rest && step.else?.type ? step.else : null;
  return {
    applies: 'if signed in through ' + on.join(', '),
    skips: rest && !other ? 'otherwise: skip' : null,
    other,
    otherwise: other ? 'otherwise: ' + (STEPS[other.type]?.title || other.type).toLowerCase() : null,
  };
}

// clean drops a step's empty settings, so the stored workflow stays small.
function clean(step) {
  const out = {};
  for (const [k, v] of Object.entries(step)) {
    if (v === undefined || v === false || v === '' || (Array.isArray(v) && !v.length)) continue;
    if (k === 'when' && !(v.signed_in_through || []).length) continue;
    if (k === 'else' && !v?.type) continue;
    out[k] = v;
  }
  return out;
}

export function WorkflowEditor(o) {
  const sources = o.sources || [];
  const ro = !!o.readOnly;
  let steps = (o.value?.length ? o.value : [{ type: 'who' }, { type: 'grant', max_duration: '4h' }]).map(s => ({ ...s }));
  let selected = -1;
  let panelGet = null; // reads the open panel back into its step
  let lit = null;      // Try it's evaluation, by step index
  let refs = {};
  let marked = -1;
  let onPanel = null; // the open panel's handler of its edits

  const canvas = h('div', { class: 'wf-canvas', role: 'list', 'aria-label': 'Workflow steps, from the person to the resource' });
  const edges = document.createElementNS(SVG, 'svg');
  edges.setAttribute('class', 'wf-edges');
  edges.setAttribute('aria-hidden', 'true');
  const flow = h('div', { class: 'wf-flow' });
  canvas.append(edges, flow);
  const panel = h('aside', { class: 'wf-panel', 'aria-live': 'polite' });
  const palette = h('div', { class: 'wf-palette', role: 'group', 'aria-label': 'Add a step' });
  const tryBar = h('div', { class: 'wf-try' });
  const node = h('div', { class: 'wf' }, h('div', { class: 'wf-main' }, canvas, ro ? null : palette, o.tryIt ? tryBar : null), panel);

  const changed = () => { lit = null; o.onChange?.(); };
  // The panel is rebuilt per selection; its edits go to the open one.
  panel.addEventListener('input', () => onPanel?.());
  panel.addEventListener('change', () => onPanel?.());
  const commit = () => { if (panelGet && steps[selected]) steps[selected] = panelGet(steps[selected]); };
  const movable = i => !STEPS[steps[i]?.type]?.fixed;

  function move(from, to) {
    if (from === to || !movable(from) || to < 1 || to > steps.length - 2) return;
    commit();
    const [s] = steps.splice(from, 1);
    steps.splice(to, 0, s);
    selected = to;
    changed();
    render();
  }

  function stepNode(s, i) {
    const def = STEPS[s.type] || { title: s.type, icon: 'git-branch', fields: [] };
    const g = guardText(s, sources);
    const res = lit?.[i];
    // When the other branch ran, the step itself was gone round.
    const other = res?.branch === 'else';
    const mine = other ? { outcome: 'skip' } : res;
    const card = h('div', {
      class: ['wf-node', i === selected && 'sel', s.disabled && 'off', mine && 'lit-' + mine.outcome, i === marked && 'bad'].filter(Boolean).join(' '),
      role: 'listitem', tabindex: '0', 'data-index': i, draggable: !ro && movable(i) ? 'true' : null,
      'aria-label': `${i + 1}. ${def.title}: ${sentence(s, refs)}${g ? '; ' + g.applies : ''}${g?.otherwise ? '; ' + g.otherwise : ''}${s.disabled ? '; switched off' : ''}${mine ? '; ' + mine.outcome.replaceAll('_', ' ') : ''}`,
      onclick: () => select(i),
      onkeydown: e => {
        if (e.key === 'Enter' || e.key === ' ') { e.preventDefault(); select(i); }
        if (!ro && e.altKey && e.key === 'ArrowUp') { e.preventDefault(); move(i, i - 1); }
        if (!ro && e.altKey && e.key === 'ArrowDown') { e.preventDefault(); move(i, i + 1); }
      },
      ondragstart: e => { e.dataTransfer.setData('text/plain', String(i)); e.dataTransfer.effectAllowed = 'move'; },
      ondragover: e => { if (!ro && movable(i)) { e.preventDefault(); card.classList.add('drop'); } },
      ondragleave: () => card.classList.remove('drop'),
      ondrop: e => { e.preventDefault(); card.classList.remove('drop'); move(Number(e.dataTransfer.getData('text/plain')), i); },
    },
    h('span', { class: 'wf-ico' }, icon(def.icon)),
    h('span', { class: 'wf-body' },
      h('span', { class: 'wf-title', text: def.title }),
      h('span', { class: 'wf-says', text: sentence(s, refs) }),
      g ? h('span', { class: 'wf-chip', text: g.applies }) : null,
      s.disabled ? h('span', { class: 'wf-chip muted', text: 'switched off' }) : null,
      !other && res?.reason ? h('span', { class: 'wf-why', text: res.reason }) : null),
    !ro && movable(i) ? h('span', { class: 'wf-move' },
      h('button', { type: 'button', class: 'btn btn-ghost btn-sm btn-icon', title: 'Move up (Alt+↑)', 'aria-label': `Move ${def.title} up`, disabled: i <= 1,
        onclick: e => { e.stopPropagation(); move(i, i - 1); } }, icon('arrow-up')),
      h('button', { type: 'button', class: 'btn btn-ghost btn-sm btn-icon', title: 'Move down (Alt+↓)', 'aria-label': `Move ${def.title} down`, disabled: i >= steps.length - 2,
        onclick: e => { e.stopPropagation(); move(i, i + 1); } }, icon('arrow-down'))) : null);
    if (!g?.other || s.disabled) return card;
    // The otherwise branch: its own node beside the step, on the bypass.
    const od = STEPS[g.other.type] || { title: g.other.type, icon: 'git-branch' };
    const branch = h('div', {
      class: ['wf-node', 'wf-else', other && 'lit-' + res.outcome].filter(Boolean).join(' '), 'data-else': i,
      title: 'Otherwise: for the people the guard leaves out', onclick: () => select(i),
    },
    h('span', { class: 'wf-ico' }, icon(od.icon)),
    h('span', { class: 'wf-body' },
      h('span', { class: 'wf-title', text: od.title }),
      h('span', { class: 'wf-says', text: sentence(g.other, refs) }),
      other && res.reason ? h('span', { class: 'wf-why', text: res.reason }) : null));
    return h('div', { class: 'wf-row', role: 'none' }, card, branch);
  }

  function renderFlow() {
    flow.replaceChildren(
      h('div', { class: 'wf-end', text: 'Person asks' }),
      ...steps.map(stepNode),
      h('div', { class: 'wf-end', text: 'Access to the resource' }));
  }

  function render() {
    renderFlow();
    renderPalette();
    renderPanel();
    requestAnimationFrame(drawEdges);
  }

  // drawEdges joins the nodes top to bottom and draws, for every guarded
  // step, a bypass from the node before it to the node after it.
  function drawEdges() {
    const box = canvas.getBoundingClientRect();
    if (!box.width) return;
    edges.setAttribute('width', box.width);
    edges.setAttribute('height', box.height);
    edges.replaceChildren();
    // A step with an otherwise branch is a row: the step, then the branch.
    const kids = [...flow.children].map(n => n.classList.contains('wf-row') ? n.firstElementChild : n);
    const at = n => { const r = n.getBoundingClientRect(); return { x: r.left - box.left + r.width / 2, top: r.top - box.top, bottom: r.bottom - box.top, right: r.right - box.left }; };
    const path = (d, cls) => { const p = document.createElementNS(SVG, 'path'); p.setAttribute('d', d); p.setAttribute('class', cls); edges.append(p); return p; };
    for (let k = 0; k + 1 < kids.length; k++) {
      const a = at(kids[k]), b = at(kids[k + 1]);
      const i = k - 1; // the step kids[k] is (−1: the start)
      const goes = j => ['pass', 'skip', 'off', 'pending', 'per_device', 'on_schedule'].includes(lit?.[j]?.outcome);
      // An edge is on the person's path when its step let them on and the
      // next one was reached (the last edge: every step let them on).
      const on = lit && (i < 0 || goes(i)) && (i + 1 < steps.length ? !!lit[i + 1] : steps.every((_, j) => goes(j)));
      path(`M${a.x},${a.bottom} L${b.x},${b.top}`, 'wf-edge' + (on ? ' lit' : ''));
    }
    steps.forEach((s, i) => {
      const g = guardText(s, sources);
      if (!(g?.skips || g?.other) || s.disabled) return;
      const before = at(kids[i]), self = at(kids[i + 1]), after = at(kids[i + 2]);
      const y1 = before.bottom - 6, y2 = after.top + 6;
      const branch = flow.children[i + 1].querySelector('.wf-else');
      if (g.other && branch) {
        // Round the step through its otherwise branch.
        const b = at(branch);
        const on = lit?.[i]?.branch === 'else';
        const goesOn = on && ['pass', 'pending', 'per_device', 'on_schedule'].includes(lit[i].outcome);
        path(`M${before.right - 12},${y1} C${b.x},${y1} ${b.x},${y1} ${b.x},${b.top}`, 'wf-bypass' + (on ? ' lit' : ''));
        path(`M${b.x},${b.bottom} C${b.x},${y2} ${b.x},${y2} ${after.right - 12},${y2}`, 'wf-bypass' + (goesOn ? ' lit' : ''));
        const t = document.createElementNS(SVG, 'text');
        t.setAttribute('x', b.x + 6);
        t.setAttribute('y', (y1 + b.top) / 2);
        t.setAttribute('class', 'wf-bypass-label' + (on ? ' lit' : ''));
        t.textContent = 'otherwise';
        edges.append(t);
        return;
      }
      const x = self.right + 28;
      const on = lit?.[i]?.outcome === 'skip';
      path(`M${before.right - 12},${y1} C${x},${y1} ${x},${y1} ${x},${(y1 + y2) / 2} C${x},${y2} ${x},${y2} ${after.right - 12},${y2}`, 'wf-bypass' + (on ? ' lit' : ''));
      const t = document.createElementNS(SVG, 'text');
      t.setAttribute('x', x + 6);
      t.setAttribute('y', (y1 + y2) / 2);
      t.setAttribute('class', 'wf-bypass-label' + (on ? ' lit' : ''));
      t.textContent = g.skips;
      edges.append(t);
    });
  }

  function renderPalette() {
    if (ro) return;
    const have = new Set(steps.flatMap(s => [s.type, s.else?.type].filter(Boolean)));
    palette.replaceChildren(h('span', { class: 'wf-palette-lbl', text: 'Add a step' }),
      ...ORDER.filter(t => !STEPS[t].fixed).map(t => h('button', {
        type: 'button', class: 'btn btn-sm', disabled: have.has(t), title: have.has(t) ? 'A workflow has one step of each kind' : null,
        draggable: have.has(t) ? null : 'true',
        ondragstart: e => e.dataTransfer.setData('application/x-wf-new', t),
        onclick: () => add(t),
      }, icon(STEPS[t].icon), ' ' + STEPS[t].title)));
  }

  function add(type) {
    commit();
    // A new step goes where the canonical order puts it among the others.
    let at = steps.length - 1;
    for (let i = 1; i < steps.length - 1; i++) if (ORDER.indexOf(steps[i].type) > ORDER.indexOf(type)) { at = i; break; }
    steps.splice(at, 0, { type });
    selected = at;
    changed();
    render();
  }

  function select(i) {
    if (i === selected) return;
    commit();
    selected = i;
    render();
  }

  function renderPanel() {
    panelGet = null;
    onPanel = null;
    const s = steps[selected];
    if (!s) {
      panel.replaceChildren(h('p', { class: 'subtle', text: ro ? 'Click a step to see its settings.' : 'Click a step to change it, or add one below the flow.' }));
      return;
    }
    const def = STEPS[s.type];
    const ws = def.fields.map(name => [name, o.field(name, s[name])]);
    const guard = def.fixed || def.unguarded ? [] : sources.map(src => [src, h('input', { type: 'checkbox', checked: (s.when?.signed_in_through || []).includes(src), disabled: ro })]);
    const off = def.fixed ? null : h('input', { type: 'checkbox', checked: !!s.disabled, disabled: ro });
    // Otherwise: what the people the guard leaves out get instead of a skip.
    const elseKind = guard.length ? h('select', { 'aria-label': 'Otherwise', disabled: ro },
      h('option', { value: '', text: 'skip the step' }),
      ...ELSE_TYPES.filter(t => t !== s.type).map(t => h('option', { value: t, text: STEPS[t].title.toLowerCase(), selected: s.else?.type === t }))) : null;
    const elseSources = guard.length ? sources.map(src => [src, h('input', { type: 'checkbox', checked: (s.else?.sources || []).includes(src), disabled: ro })]) : [];
    const elseSourcesBox = guard.length ? h('span', { class: 'checks', hidden: s.else?.type !== 'signed_in_through' },
      elseSources.map(([src, b]) => h('label', { class: 'inline' }, b, ' ' + src))) : null;
    elseKind?.addEventListener('change', () => { elseSourcesBox.hidden = elseKind.value !== 'signed_in_through'; });
    panelGet = prev => {
      const next = { ...prev };
      for (const [name, w] of ws) next[name] = w.get();
      if (!def.fixed) {
        const on = guard.filter(([, b]) => b.checked).map(([src]) => src);
        next.when = on.length && !def.unguarded ? { signed_in_through: on } : undefined;
        const kind = next.when ? elseKind?.value : '';
        next.else = kind ? { type: kind, ...(kind === 'signed_in_through' ? { sources: elseSources.filter(([, b]) => b.checked).map(([src]) => src) } : {}) } : undefined;
        next.disabled = off.checked || undefined;
      }
      return next;
    };
    const update = () => { commit(); changed(); render(); };
    // replaceChildren would print a null as text: drop the parts left out.
    panel.replaceChildren(...[
      h('h3', { class: 'wf-panel-title' }, icon(def.icon), ' ' + def.title),
      ...ws.map(([, w]) => w.node),
      def.fixed ? h('p', { class: 'subtle', text: s.type === 'who' ? 'The flow starts here: whom the policy names.' : 'The flow ends here: the longest a grant lasts.' }) : null,
      guard.length ? h('fieldset', { class: 'wf-guard' }, h('legend', { text: 'Only when signed in through' }),
        h('span', { class: 'checks' }, guard.map(([src, b]) => h('label', { class: 'inline' }, b, ' ' + src))),
        h('small', { text: 'Leave all off to check everyone.' })) : null,
      guard.length ? h('fieldset', { class: 'wf-otherwise' }, h('legend', { text: 'Otherwise' }),
        elseKind, elseSourcesBox,
        h('small', { text: 'What the people of the other sources get: they skip the step, or another check is asked of them. Needs a guard.' })) : null,
      def.note ? h('p', { class: 'subtle', text: def.note }) : null,
      off ? h('label', { class: 'inline' }, off, ' Switched off (kept, not checked)') : null,
      !ro && !def.fixed ? h('button', { type: 'button', class: 'btn btn-sm btn-danger-outline', onclick: () => { steps.splice(selected, 1); selected = -1; changed(); render(); } }, icon('trash-2'), ' Remove step') : null].filter(Boolean));
    onPanel = update;
  }

  // Names of the referenced objects, for the sentences.
  async function lookUp() {
    if (!o.names) return;
    const want = { user: new Set(), group: new Set(), zone: new Set(), holiday_calendar: new Set() };
    for (const s of steps) {
      if (s.calendar) want.holiday_calendar.add(s.calendar);
      (s.users || []).forEach(id => want.user.add(id));
      (s.groups || []).forEach(id => want.group.add(id));
      (s.zones || []).forEach(id => want.zone.add(id));
    }
    for (const [kind, ids] of Object.entries(want)) {
      const missing = [...ids].filter(id => !refs[kind + ':' + id]);
      if (!missing.length) continue;
      const got = await o.names(kind, missing);
      missing.forEach((id, i) => { refs[kind + ':' + id] = got[i] || id.slice(0, 8); });
    }
    render();
  }

  if (o.tryIt) {
    const who = h('select', { 'aria-label': 'Person to try the workflow for' }, h('option', { value: '', text: 'Choose a person…' }));
    const out = h('p', { class: 'wf-try-out', 'aria-live': 'polite' });
    (async () => {
      for (const p of (await o.people?.()) || []) who.append(h('option', { value: p.id, text: p.name }));
    })();
    const run = h('button', { type: 'button', class: 'btn btn-sm' }, icon('play'), ' Try it');
    run.addEventListener('click', async () => {
      if (!who.value) { out.textContent = 'Choose a person first.'; return; }
      commit();
      run.disabled = true;
      try {
        const r = await o.tryIt(steps.map(clean), who.value);
        lit = Object.fromEntries((r.evaluation?.steps || []).map(s => [s.index, s]));
        const verdict = !r.named ? 'not named by the policy' : r.standing ? 'standing access: nothing to ask for'
          : r.evaluation.failed >= 0 ? 'refused' : 'may ask: ' + list([r.evaluation.needs_mfa && 'a second factor', r.evaluation.needs_approval && 'an approval'].filter(Boolean), 'nothing');
        out.textContent = `${r.user} (signs in through ${r.source || 'no known source'}): ${verdict}.`;
        renderFlow();
        requestAnimationFrame(drawEdges);
      } catch (e) {
        out.textContent = 'Try it failed: ' + (e?.message || e);
      } finally { run.disabled = false; }
    });
    tryBar.append(h('span', { class: 'wf-palette-lbl', text: 'Try it for' }), who, run, out);
  }

  canvas.addEventListener('dragover', e => { if (e.dataTransfer.types.includes('application/x-wf-new')) e.preventDefault(); });
  canvas.addEventListener('drop', e => { const t = e.dataTransfer.getData('application/x-wf-new'); if (t) { e.preventDefault(); add(t); } });
  if (typeof ResizeObserver !== 'undefined') new ResizeObserver(() => drawEdges()).observe(canvas);

  render();
  lookUp();
  return {
    node,
    get: () => { commit(); return steps.map(clean); },
    // mark shows a server error on its step: "steps[2].sources: …".
    mark: m => {
      const at = /^steps\[(\d+)\]/.exec(m || '');
      marked = at ? Number(at[1]) : -1;
      render();
    },
  };
}

if (typeof window !== 'undefined') {
  window.Testudo = window.Testudo || {};
  window.Testudo.ui = Object.assign(window.Testudo.ui || {}, { WorkflowEditor });
}
