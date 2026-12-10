// Builds testudo from this tree and starts a console for the tests on a
// free port with an empty storage directory, development hooks on
// (--test-hooks: POST /api/test/live-push) and the topology's fixtures.
// TESTUDO_E2E_URL and TESTUDO_E2E_PASSWORD use a console already running;
// TESTUDO_E2E_BIN a testudo built beforehand (scripts/e2e-isolated.sh).
import { execFileSync, spawn } from 'node:child_process';
import { mkdtempSync, writeFileSync } from 'node:fs';
import { createServer } from 'node:net';
import { tmpdir } from 'node:os';
import { join, resolve } from 'node:path';

const state = resolve(import.meta.dirname, '.console.json');
const root = resolve(import.meta.dirname, '../..');

const freePort = () => new Promise((ok, fail) => {
  const s = createServer();
  s.listen(0, '127.0.0.1', () => { const { port } = s.address(); s.close(() => ok(port)); });
  s.on('error', fail);
});

export default async function setup() {
  if (process.env.TESTUDO_E2E_URL) {
    writeFileSync(state, JSON.stringify({ url: process.env.TESTUDO_E2E_URL, password: process.env.TESTUDO_E2E_PASSWORD, pid: 0 }));
    return;
  }
  const dir = mkdtempSync(join(tmpdir(), 'testudo-e2e-'));
  let bin = process.env.TESTUDO_E2E_BIN;
  if (!bin) {
    bin = join(dir, 'testudo');
    execFileSync('go', ['build', '-o', bin, './cmd/testudo'], { cwd: root, stdio: 'inherit' });
  }
  const port = await freePort();
  const child = spawn(bin, ['web', '--listen', `127.0.0.1:${port}`, '--storage', dir, '--db', join(dir, 'testudo.db'),
    '--privsep=false', '--test-hooks', '--topology-fixtures'], { stdio: ['ignore', 'ignore', 'pipe'], detached: true });
  const password = await new Promise((ok, fail) => {
    let err = '';
    const timer = setTimeout(() => fail(new Error('the console printed no first-run password:\n' + err)), 60_000);
    child.stderr.on('data', d => {
      err += d;
      const m = /password: (\S+)/.exec(err);
      if (m) { clearTimeout(timer); ok(m[1]); }
    });
    child.on('exit', code => fail(new Error(`the console exited (${code}):\n${err}`)));
  });
  child.stderr.removeAllListeners('data');
  child.stderr.resume();
  child.unref();
  const url = `http://127.0.0.1:${port}`;
  for (let i = 0; i < 100; i++) {
    try { if ((await fetch(url + '/login')).ok) break; } catch { /* not yet */ }
    await new Promise(r => setTimeout(r, 200));
  }
  writeFileSync(state, JSON.stringify({ url, password, pid: child.pid, dir }));
}
