// The console's stores (docs/design/adr-rollout.md, D4): one per data
// area, shared by every component that shows it. Built on store.js.
import { createStore, fixtureStore, pausedStore } from './store.js';

const getJSON = async path => {
  const r = await fetch(path, { credentials: 'same-origin' });
  if (r.status === 401) { window.toLogin?.(); throw new Error('Signed out'); }
  if (!r.ok) throw new Error(`The server answered ${r.status}`);
  return r.json();
};
const post = async (path, body) => {
  const r = await fetch(path, { method: 'POST', credentials: 'same-origin', headers: body ? { 'Content-Type': 'application/json' } : {}, body: body ? JSON.stringify(body) : undefined });
  if (!r.ok) throw new Error((await r.json().catch(() => null))?.message || `The server answered ${r.status}`);
  return r.json().catch(() => null);
};

// apply: the change waiting for confirmation (the top bar, the Dashboard).
export const apply = createStore({
  load: () => getJSON('/api/v1/apply'),
  interval: 5000,
  actions: {
    confirm: () => post('/api/v1/apply/confirm'),
    rollback: (_, reason) => post('/api/v1/apply/rollback', { reason }),
  },
});

// live: the snapshot the server pushes (app.js owns the stream and sets
// it here). Stale when nothing came for a minute. Every live view reads
// it (Testudo.onLive, Testudo.liveState); nothing else carries snapshots.
export const live = createStore({ staleAfter: 60000 });

// objects: a kind's objects (GET /api/v1/<plural>), one store per kind,
// shared by the ObjectPicker, the names shown in tables and the forms.
// The model's change events invalidate a kind (changed), so every view of
// it reads the new objects; nothing keeps its own copy.
const byPlural = new Map();
export function objects(plural) {
  let st = byPlural.get(plural);
  if (!st) {
    st = createStore({ load: () => getJSON('/api/v1/' + plural) });
    byPlural.set(plural, st);
  }
  return st;
}
// list: the page of a kind's objects a list shows (with what uses each,
// at most limit; the total says whether the server filters the rest).
// Any change can change what uses an object, so every change invalidates
// every list; a list loads again when it is next shown.
const lists = new Map();
export function list(plural, limit) {
  const key = `${plural}?${limit}`;
  let st = lists.get(key);
  if (!st) {
    st = createStore({ load: async () => {
      const r = await fetch(`/api/v1/${plural}?with=used_by&limit=${limit}`, { credentials: 'same-origin' });
      if (r.status === 401) { window.toLogin?.(); }
      if (!r.ok) {
        const e = new Error((await r.json().catch(() => null))?.message || `The server answered ${r.status}`);
        e.status = r.status;
        throw e;
      }
      return { rows: (await r.json()) || [], total: Number(r.headers.get('Testudo-Total') || 0) };
    } });
    lists.set(key, st);
  }
  return st;
}
export function changed(plural) {
  byPlural.get(plural)?.invalidate();
  for (const st of lists.values()) st.invalidate();
}

window.Testudo = window.Testudo || {};
window.Testudo.stores = { apply, live, objects, list, changed };
window.Testudo.store = { createStore, fixtureStore, pausedStore };
window.Testudo.resolveStores?.(window.Testudo.stores);
