// pages: objects/sign-in-settings
// A required second factor (docs/features/system/second-factor.md): a
// role that requires one, a user of it without one signs in and gets only
// the page that sets it up; the first code confirms it and the console
// opens; the next sign-in asks for the code. The sign-in settings list
// shows the switch and the sources Testudo asks.
import { createHmac } from 'node:crypto';
import { test, expect, a11y, console_ } from '../fixtures.mjs';

// totp is the current code of a base32 secret (RFC 6238, SHA-1, 6 digits).
function totp(secret, at = Date.now()) {
  const alphabet = 'ABCDEFGHIJKLMNOPQRSTUVWXYZ234567';
  let bits = '';
  for (const c of secret.replace(/[\s=]/g, '').toUpperCase()) bits += alphabet.indexOf(c).toString(2).padStart(5, '0');
  const key = Buffer.from(bits.match(/.{8}/g).map(b => parseInt(b, 2)));
  const msg = Buffer.alloc(8);
  msg.writeBigUInt64BE(BigInt(Math.floor(at / 30000)));
  const h = createHmac('sha1', key).update(msg).digest();
  const o = h[h.length - 1] & 0xf;
  return String((h.readUInt32BE(o) & 0x7fffffff) % 1_000_000).padStart(6, '0');
}

test('a role that requires a second factor: set up at the first sign-in, asked at the next', async ({ api, browser }) => {
  const tag = Date.now().toString(36);
  const role = await api.send('POST', '/api/v1/roles', { name: 'mfa-' + tag, permissions: ['*:read'], require_mfa: true });
  expect(role.status).toBe(201);
  await api.send('POST', '/api/v1/apply/confirm');
  const user = await api.send('POST', '/api/v1/users', { name: 'mfa-' + tag, username: 'mfa-' + tag, source: 'local', roles: [role.body.id] });
  expect(user.status).toBe(201);
  await api.send('POST', '/api/v1/apply/confirm');
  expect((await api.send('POST', `/api/v1/users/${user.body.id}/password`, { password: 'a-long-test-password-1' })).status).toBeLessThan(300);

  const ctx = await browser.newContext({ viewport: { width: 1440, height: 900 } });
  const p = await ctx.newPage();
  const signIn = async () => {
    await p.goto(console_().url + '/login');
    await p.fill('input[name="username"]', 'mfa-' + tag);
    await p.fill('input[type="password"]', 'a-long-test-password-1');
    await p.keyboard.press('Enter');
  };
  await signIn();
  // Only the set-up: no console, and the API refuses everything else.
  await expect(p.getByRole('heading', { name: 'Set up your one-time codes' })).toBeVisible();
  await expect(p.locator('.nav-group-label')).toHaveCount(0);
  const refused = await p.evaluate(async () => (await fetch('/api/v1/zones')).status);
  expect(refused).toBe(403);
  expect(await p.evaluate(async () => (await (await fetch('/api/me')).json()).mfa_setup)).toBe(true);
  await a11y(p, 'the set-up of a required second factor');

  await p.getByRole('button', { name: 'Show the code to scan' }).click();
  await expect(p.locator('#mfa-qr svg')).toBeVisible();
  await p.locator('details summary').click();
  const secret = (await p.locator('#mfa-uri').textContent()).replace(/\s/g, '');
  expect(secret.length).toBeGreaterThanOrEqual(16);
  // A wrong code says so and changes nothing.
  const wrong = totp(secret) === '000000' ? '111111' : '000000';
  await p.fill('#mfa-code', wrong);
  await p.getByRole('button', { name: 'Confirm and continue' }).click();
  await expect(p.getByRole('alert')).toContainText('not right');
  await p.fill('#mfa-code', totp(secret));
  await p.getByRole('button', { name: 'Confirm and continue' }).click();
  await p.waitForSelector('.nav-group-label', { state: 'attached' });
  expect(await p.evaluate(async () => (await fetch('/api/v1/zones')).status)).toBe(200);

  // The next sign-in asks for the code.
  await p.evaluate(() => fetch('/api/logout', { method: 'POST' }));
  await signIn();
  await expect(p.getByRole('heading', { name: 'Enter your code' })).toBeVisible();
  // Six digits send themselves (login.js).
  await p.fill('#code', totp(secret));
  await p.waitForSelector('.nav-group-label', { state: 'attached' });
  // Turning it off is refused while the role requires it.
  const off = await p.evaluate(async () => (await fetch('/api/me/totp/disable', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ password: 'a-long-test-password-1' }) })).status);
  expect(off).toBe(409);
  await ctx.close();

  // An administrator sees the factor and can take it away.
  expect((await api.send('GET', `/api/v1/users/${user.body.id}/credentials`)).body).toMatchObject({ password: true, mfa: true });
  const cur = (await api.send('GET', `/api/v1/users/${user.body.id}`)).body;
  await api.send('DELETE', `/api/v1/users/${user.body.id}`, undefined, { 'If-Match': String(cur.version) });
  await api.send('POST', '/api/v1/apply/confirm');
  const r = (await api.send('GET', `/api/v1/roles/${role.body.id}`)).body;
  await api.send('DELETE', `/api/v1/roles/${role.body.id}`, undefined, { 'If-Match': String(r.version) });
  await api.send('POST', '/api/v1/apply/confirm');
});

test('the sign-in settings: one object, the switch and the sources asked', async ({ page, api }) => {
  const made = await api.send('POST', '/api/v1/sign-in-settings', { name: 'sign-in', require_mfa: false, mfa_sources: ['local', 'ldap'] });
  expect(made.status, JSON.stringify(made.body)).toBe(201);
  await api.send('POST', '/api/v1/apply/confirm');
  const second = await api.send('POST', '/api/v1/sign-in-settings', { name: 'another' });
  expect(second.status).toBeGreaterThanOrEqual(400);

  await page.evaluate(() => { location.hash = '#/sign-in-settings'; });
  await expect(page.locator('.pane.active').getByRole('link', { name: 'sign-in', exact: true })).toHaveCount(1);
  await a11y(page, 'the sign-in settings list');

  expect((await api.send('DELETE', `/api/v1/sign-in-settings/${made.body.id}`, undefined, { 'If-Match': String(made.body.version) })).status).toBe(204);
  await api.send('POST', '/api/v1/apply/confirm');
});
