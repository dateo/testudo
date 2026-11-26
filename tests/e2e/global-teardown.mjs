import { readFileSync, rmSync } from 'node:fs';
import { resolve } from 'node:path';

export default async function teardown() {
  const file = resolve(import.meta.dirname, '.console.json');
  let st;
  try { st = JSON.parse(readFileSync(file, 'utf8')); } catch { return; }
  if (st.pid) {
    try { process.kill(st.pid, 'SIGTERM'); } catch { /* gone */ }
    await new Promise(r => setTimeout(r, 1000));
    if (st.dir) rmSync(st.dir, { recursive: true, force: true });
  }
  rmSync(file, { force: true });
}
