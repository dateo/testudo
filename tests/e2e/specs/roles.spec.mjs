// pages: objects/roles
// The role editor (ADR Z4): a permission is built from the catalogue
// (resource, action, the field groups an update is limited to) and saved
// as "<resource>:<action>[<groups>]".
import { test, expect } from '../fixtures.mjs';

test('a role is built from the permission catalogue', async ({ page, api }) => {
  const name = 'logging-only-' + Date.now().toString(36);
  await page.evaluate(() => { location.hash = '#/roles/new'; });
  await page.locator('.pane.active input').first().waitFor();
  await page.getByLabel(/^Name/).first().fill(name);
  const res = page.getByLabel('Permission resource');
  await expect(res.locator('option[value="firewall.filter_rule"]')).toHaveCount(1);
  await res.selectOption('firewall.filter_rule');
  await page.getByLabel('Permission action').selectOption('update');
  await page.locator('.perm-groups input[value="options"]').check();
  await page.getByRole('button', { name: 'Add permission' }).click();
  await expect(page.locator('.perm-chips code')).toHaveText(['firewall.filter_rule:update[options]']);
  await page.getByRole('button', { name: 'Apply', exact: true }).click();
  await expect.poll(async () => {
    const roles = (await api.send('GET', '/api/v1/roles')).body;
    return (Array.isArray(roles) ? roles : []).find(r => r.name === name)?.permissions;
  }).toEqual(['firewall.filter_rule:update[options]']);
  await api.send('POST', '/api/v1/apply/confirm');
});
