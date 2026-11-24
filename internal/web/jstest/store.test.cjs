// The stores' one interface (docs/design/Component-architecture.md):
// { state, actions, meta, subscribe }, loading and errors in meta, stale
// after twice the interval, fixture and paused stores.
'use strict';
const test = require('node:test');
const assert = require('node:assert/strict');
const path = require('node:path');
const url = require('node:url');
const mod = () => import(url.pathToFileURL(path.join(__dirname, '..', 'assets', 'components', 'store.js')).href);

test('a store loads, notifies and keeps errors in meta', async () => {
  const { createStore } = await mod();
  let n = 0, fail = false;
  const s = createStore({ load: async () => { if (fail) throw new Error('down'); return { n: ++n }; } });
  const seen = [];
  const off = s.subscribe(x => seen.push({ ...x.meta }));
  await s.refresh();
  assert.equal(s.state.n >= 1, true);
  assert.equal(s.meta.error, '');
  assert.ok(s.meta.updatedAt instanceof Date);
  assert.ok(seen.some(m => m.loading) && seen.some(m => !m.loading));
  fail = true;
  await s.refresh();
  assert.equal(s.meta.error, 'down');
  assert.equal(s.state.n >= 1, true, 'old data stays when a refresh fails');
  off();
});

test('actions run, then the store loads again', async () => {
  const { createStore } = await mod();
  let loads = 0, did = '';
  const s = createStore({ load: async () => ++loads, actions: { go: async (st, what) => { did = what; } } });
  await s.actions.go('confirm');
  assert.equal(did, 'confirm');
  assert.equal(loads, 1);
});

test('a store turns stale when no update came in time', async () => {
  const { createStore } = await mod();
  const s = createStore({ staleAfter: 20 });
  s.subscribe(() => {});
  s.set({ a: 1 });
  assert.equal(s.meta.stale, false);
  await new Promise(r => setTimeout(r, 40));
  assert.equal(s.meta.stale, true);
});

test('fixture and paused stores', async () => {
  const { createStore, fixtureStore, pausedStore } = await mod();
  const f = fixtureStore({ rows: [1] }, { stale: true });
  let got = null;
  f.subscribe(x => { got = x.state; });
  assert.deepEqual(got, { rows: [1] });
  assert.equal(f.meta.stale, true);
  const inner = createStore();
  const p = pausedStore(inner);
  const states = [];
  p.subscribe(x => states.push(x.state));
  inner.set(1);
  p.pause();
  inner.set(2);
  assert.deepEqual(states, [1]);
  p.resume();
  assert.deepEqual(states, [1, 2]);
});

test('get loads when needed; invalidate makes the next get load again', async () => {
  const { createStore } = await mod();
  let loads = 0;
  const s = createStore({ load: async () => ++loads });
  assert.equal(await s.get(), 1);
  assert.equal(await s.get(), 1, 'a fresh state is answered as it is');
  s.invalidate();
  assert.equal(s.meta.stale, true);
  assert.equal(await s.get(), 2, 'a stale state loads again');
  assert.equal(await s.get(0), 3, 'maxAge 0 always loads');
});

test('invalidate on a store someone listens to loads at once', async () => {
  const { createStore } = await mod();
  let loads = 0;
  const s = createStore({ load: async () => ++loads });
  const off = s.subscribe(() => {});
  await s.refresh();
  const before = loads;
  s.invalidate();
  await s.refresh();
  assert.ok(loads > before);
  off();
});

test('a failed load keeps its status, and the next get tries again', async () => {
  const { createStore } = await mod();
  let fail = true, loads = 0;
  const s = createStore({ load: async () => { loads++; if (fail) { const e = new Error('forbidden'); e.status = 403; throw e; } return 'ok'; } });
  await s.get();
  assert.equal(s.meta.error, 'forbidden');
  assert.equal(s.meta.status, 403);
  fail = false;
  assert.equal(await s.get(), 'ok', 'an error is not answered from the store');
  assert.equal(s.meta.status, 0);
  assert.equal(loads, 2);
});
