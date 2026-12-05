// What the server refuses, the console does not offer: the audit log (it
// names people) is for administrators and auditors, and testing a name
// makes the node reach out (the diagnose action). A reader of everything
// sees neither; the administrator sees both.
import { test, expect, console_ } from '../fixtures.mjs';

async function reader(api, browser) {
  const tag = Date.now().toString(36);
  const role = await api.send('POST', '/api/v1/roles', { name: 'reader-' + tag, permissions: ['*:read'] });
  expect(role.status).toBe(201);
  await api.send('POST', '/api/v1/apply/confirm');
  const user = await api.send('POST', '/api/v1/users', { name: 'reader-' + tag, username: 'reader-' + tag, source: 'local', roles: [role.body.id] });
  expect(user.status).toBe(201);
  await api.send('POST', '/api/v1/apply/confirm');
  expect((await api.send('POST', `/api/v1/users/${user.body.id}/password`, { password: 'a-long-test-password-1' })).status).toBeLessThan(300);
  const ctx = await browser.newContext({ viewport: { width: 1440, height: 900 } });
  const p = await ctx.newPage();
  await p.goto(console_().url + '/');
  await p.fill('input[name="username"]', 'reader-' + tag);
  await p.fill('input[type="password"]', 'a-long-test-password-1');
  await p.keyboard.press('Enter');
  await p.waitForSelector('.nav-group-label', { state: 'attached' });
  return { p, ctx };
}

async function offers(p) {
  await p.evaluate(() => { location.hash = '#/changesets'; });
  await expect(p.locator('#cfg-main')).toBeVisible();
  const auditTab = await p.locator('a, button', { hasText: /^Audit log$/ }).filter({ visible: true }).count();
  await p.evaluate(() => { location.hash = '#/naming'; });
  await expect(p.locator('#cfg-main h2', { hasText: 'Name resolution' })).toBeVisible();
  const nameTest = await p.locator('#cfg-main button', { hasText: 'Resolve and read the clock' }).count();
  await p.evaluate(() => { location.hash = '#/live/logs'; });
  await expect(p.locator('.pane.active[data-pane="logs"]')).toBeVisible();
  const auditCat = await p.locator('.logs-cats [data-cat="audit"]').filter({ visible: true }).count();
  await p.locator('.logs-cats [data-cat="history"]').click();
  const cats = await p.locator('[data-logcat="history"] select[aria-label="Category"] option').evaluateAll(os => os.map(o => o.value));
  return { auditTab, nameTest, auditCat, cats };
}

test('a reader is not offered the audit log or the name test', async ({ api, browser }) => {
  const { p, ctx } = await reader(api, browser);
  const got = await offers(p);
  expect(got.auditTab, 'Audit log tab').toBe(0);
  expect(got.nameTest, 'name test').toBe(0);
  expect(got.auditCat, 'Configuration & audit tab').toBe(0);
  expect(got.cats).not.toContain('audit');
  expect(got.cats).not.toContain('identity');
  expect(got.cats).toContain('traffic');
  await ctx.close();
});

test('the administrator is offered both', async ({ page }) => {
  const got = await offers(page);
  expect(got.auditTab).toBeGreaterThan(0);
  expect(got.nameTest).toBe(1);
  expect(got.auditCat).toBe(1);
  expect(got.cats).toEqual(expect.arrayContaining(['audit', 'identity']));
});
