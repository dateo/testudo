// pages: objects/users
// A user's Access tab says what they may change and checks one access
// with the permission that decides it (ADR Z4).
import { test, expect } from '../fixtures.mjs';

test('what a user can change, and Check access', async ({ page, api }) => {
  const tag = Date.now().toString(36);
  const role = await api.send('POST', '/api/v1/roles', { name: 'ua-' + tag, permissions: ['*:read', 'firewall.filter_rule:update[options]'] });
  await api.send('POST', '/api/v1/apply/confirm');
  const user = await api.send('POST', '/api/v1/users', { name: 'ua-' + tag, username: 'ua-' + tag, source: 'local', roles: [role.body.id] });
  expect(user.status).toBe(201);
  await api.send('POST', '/api/v1/apply/confirm');
  await page.evaluate(id => { location.hash = '#/users?open=' + id; }, user.body.id);
  const sheet = page.locator('aside.sheet');
  await sheet.getByRole('tab', { name: 'Access' }).click();
  await expect(sheet.getByText(`What ua-${tag} can change`)).toBeVisible();
  await expect(sheet.locator('td', { hasText: 'firewall.filter_rule' })).toHaveCount(1);
  await sheet.getByLabel('Access resource').fill('firewall.filter_rule');
  await sheet.getByLabel('Access action').selectOption('create');
  await sheet.getByRole('button', { name: 'Check', exact: true }).last().click();
  await expect(sheet.locator('.id-check-out', { hasText: 'Not allowed' })).toHaveCount(1);
});
