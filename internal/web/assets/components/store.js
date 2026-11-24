// Stores (docs/design/Component-architecture.md, "State"): one per data
// area, with one interface, { state, actions, meta, subscribe }.
// Components read state, call actions and show meta (loading, error,
// updatedAt, stale); they never call the API or the live stream
// themselves. The same component works with a live store, a fixture store
// (gallery, tests) and a paused store (Pause on live tables).

// createStore keeps what load() returns. With interval (ms) it loads again
// while anyone listens; stale turns true when no update came for twice
// the interval (or staleAfter ms). actions are named intents: each gets
// the store first and the store loads again after it.
export function createStore({ load, actions = {}, interval = 0, staleAfter = 0, initial = null } = {}) {
  const subs = new Set();
  let timer = 0, staleTimer = 0, inflight = null;
  const store = {
    state: initial,
    meta: { loading: false, error: '', updatedAt: null, stale: false },
    actions: {},
    subscribe(fn) {
      subs.add(fn);
      if (subs.size === 1) start();
      return () => { subs.delete(fn); if (!subs.size) stop(); };
    },
    refresh,
    // set replaces the state from outside (a pushed update) and notifies.
    set(state) { store.state = state; fresh(); notify(); },
    // get answers the state, loading it first when it was never loaded, is
    // stale or is older than maxAge ms: for callers that read once (a
    // picker opening) rather than listen.
    async get(maxAge = Infinity) {
      const m = store.meta;
      if (load && (!m.updatedAt || m.stale || m.error || Date.now() - m.updatedAt >= maxAge)) await refresh();
      return store.state;
    },
    // invalidate marks the state stale (the data changed elsewhere): a
    // listener's store loads again at once, any other on its next get.
    invalidate() {
      store.meta = { ...store.meta, stale: true };
      if (subs.size) refresh(); else notify();
    },
  };
  const notify = () => { for (const fn of [...subs]) { try { fn(store); } catch (e) { console.error('store listener', e); } } };
  const limit = staleAfter || (interval ? interval * 2 : 0);
  const fresh = () => {
    store.meta = { ...store.meta, error: '', status: 0, updatedAt: new Date(), stale: false };
    clearTimeout(staleTimer);
    if (limit) staleTimer = setTimeout(() => { store.meta = { ...store.meta, stale: true }; notify(); }, limit);
  };
  async function refresh() {
    if (!load) return store;
    if (inflight) return inflight;
    store.meta = { ...store.meta, loading: true };
    notify();
    inflight = (async () => {
      try {
        store.state = await load(store.state);
        fresh();
      } catch (e) {
        // status: the HTTP status when the loader gave one (401, 403…).
        store.meta = { ...store.meta, error: e?.message || String(e), status: e?.status || 0 };
      } finally {
        store.meta = { ...store.meta, loading: false };
        inflight = null;
        notify();
      }
      return store;
    })();
    return inflight;
  }
  function start() {
    if (load && !store.meta.updatedAt) refresh();
    if (interval) timer = setInterval(() => { if (typeof document === 'undefined' || !document.hidden) refresh(); }, interval);
  }
  function stop() { clearInterval(timer); timer = 0; }
  for (const [name, fn] of Object.entries(actions)) {
    store.actions[name] = async (...args) => { const out = await fn(store, ...args); await refresh(); return out; };
  }
  return store;
}

// fixtureStore holds fixed state and meta: the gallery's and the tests'.
export function fixtureStore(state, meta = {}) {
  return { state, meta: { loading: false, error: '', updatedAt: new Date(), stale: false, ...meta }, actions: {},
    subscribe(fn) { fn(this); return () => {}; }, refresh: async function () { return this; }, set() {},
    get: async function () { return this.state; }, invalidate() {} };
}

// pausedStore passes a store's updates on until paused; resume() passes
// the latest state on at once.
export function pausedStore(inner) {
  const subs = new Set();
  let paused = false, off = null;
  const view = {
    get state() { return held.state; }, get meta() { return held.meta; }, actions: inner.actions,
    get paused() { return paused; },
    pause() { paused = true; },
    resume() { paused = false; held = { state: inner.state, meta: inner.meta }; for (const fn of subs) fn(view); },
    subscribe(fn) {
      subs.add(fn);
      if (!off) off = inner.subscribe(s => { if (paused) return; held = { state: s.state, meta: s.meta }; for (const f of subs) f(view); });
      return () => { subs.delete(fn); if (!subs.size && off) { off(); off = null; } };
    },
    refresh: () => inner.refresh(),
  };
  let held = { state: inner.state, meta: inner.meta };
  return view;
}
