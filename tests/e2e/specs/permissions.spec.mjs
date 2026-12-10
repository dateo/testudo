// pages: objects/filter-rules
// Disabled with the reason (ADR Z4): a user whose role may change only a
// rule's options sees Create disabled, saying why in words and naming the
// missing permission, and
// the fields outside that group read-only with theirs.
import { test, expect, console_ } from '../fixtures.mjs';


test('controls the user may not use are disabled and say why', async ({ page, api, browser }) => {
  const tag = Date.now().toString(36);
  const role = await api.send('POST', '/api/v1/roles', { name: 'opts-' + tag, permissions: ['*:read', 'firewall.filter_rule:update[options]'] });
  expect(role.status).toBe(201);
  await api.send('POST', '/api/v1/apply/confirm');
  const user = await api.send('POST', '/api/v1/users', { name: 'opts-' + tag, username: 'opts-' + tag, source: 'local', roles: [role.body.id] });
  expect(user.status).toBe(201);
  await api.send('POST', '/api/v1/apply/confirm');
  expect((await api.send('POST', `/api/v1/users/${user.body.id}/password`, { password: 'a-long-test-password-1' })).status).toBeLessThan(300);
  const rule = await api.send('POST', '/api/v1/filter-rules', { name: 'opts-rule-' + tag, action: 'accept', protocol: 'tcp', to_zones: ['this-firewall'] });
  expect(rule.status).toBe(201);
  await api.send('POST', '/api/v1/apply/confirm');

  // Sign in as that user in a fresh context.
  const ctx = await browser.newContext({ viewport: { width: 1440, height: 900 } });
  const p = await ctx.newPage();
  await p.goto(console_().url + '/');
  await p.fill('input[name="username"]', 'opts-' + tag);
  await p.fill('input[type="password"]', 'a-long-test-password-1');
  await p.keyboard.press('Enter');
  await p.waitForSelector('.nav-group-label', { state: 'attached' });
  await p.evaluate(() => { location.hash = '#/filter-rules'; });
  await p.waitForTimeout(1500);
  const who = await p.evaluate(async () => (await (await fetch('/api/v1/whoami')).json()).may.filter_rule);
  expect(who.create).toBe(false);
  expect(who.update).toEqual(['options']);
  // New rule is there, disabled, and names the permission it needs.
  const add = p.locator('.pane.active button', { hasText: 'New rule' }).first();
  await expect(add).toHaveAttribute('aria-disabled', 'true');
  await expect(add).toHaveAttribute('title', /^Your role can view rules but not create them\..*\(firewall\.filter_rule:create\)\.$/);
  // In the rule's form, what the rule matches is locked with its reason.
  await p.evaluate(id => { location.hash = '#/filter-rules/' + id; }, rule.body.id);
  await p.waitForTimeout(1500);
  const locked = await p.evaluate(() => [...document.querySelectorAll('[data-locked]')].map(n => n.dataset.locked));
  expect(locked.length).toBeGreaterThan(0);
  expect(locked.every(t => /^Your role may not change these fields of rules\..*\(firewall\.filter_rule:update\[/.test(t))).toBe(true);
  expect(locked.some(t => t.includes('[options]'))).toBe(false);
  await ctx.close();

  for (const id of [rule.body.id]) {
    const cur = (await api.send('GET', `/api/v1/filter-rules/${id}`)).body;
    await api.send('DELETE', `/api/v1/filter-rules/${id}`, undefined, { 'If-Match': String(cur.version) });
    await api.send('POST', '/api/v1/apply/confirm');
  }
});
