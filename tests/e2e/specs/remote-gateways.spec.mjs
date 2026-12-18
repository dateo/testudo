// pages: objects/remote-gateways
// Remote gateways (docs/decisions/0046-managed-guacd.md, issues #178 and
// #179): a managed gateway is made through the API and listed; one that
// would put guacd beyond loopback is refused; the Access tab says where
// sessions open; the session page without a grant says so. The gateway is
// made disabled: the test host has no guacd, and an enabled managed
// gateway is refused there (the stage checks it is installed).
import { test, expect, a11y } from '../fixtures.mjs';

test('remote gateways: list, loopback only, access tab, session page', async ({ page, api, consoleURL }) => {
  const name = 'e2e-gw-' + Date.now().toString(36);
  const wide = await api.send('POST', '/api/v1/remote-gateways', { name: name + '-wide', enabled: true, mode: 'managed', listen: '0.0.0.0:4822' });
  expect(wide.status, JSON.stringify(wide.body)).toBeGreaterThanOrEqual(400);
  expect(JSON.stringify(wide.body)).toContain('loopback');

  const made = await api.send('POST', '/api/v1/remote-gateways', { name, enabled: false, mode: 'managed', recording: true, retention_days: 7 });
  expect(made.status, JSON.stringify(made.body)).toBe(201);
  await api.send('POST', '/api/v1/apply/confirm');

  await page.evaluate(() => { location.hash = '#/remote-gateways'; });
  // The access pane keeps its other tabs' tables, hidden, in the page.
  const filter = page.locator('.pane.active input[aria-label="Filter rows"]:visible');
  await filter.fill(name);
  await expect(page.locator('.pane.active tr', { hasText: name })).toHaveCount(1);
  await a11y(page, 'the remote gateway list');

  await page.evaluate(() => { location.hash = '#/live/access'; });
  await expect(page.locator('#pam-broker')).toContainText('Remote gateways');

  await page.goto(consoleURL + '/console/session?grant=');
  await expect(page.locator('#session-notice')).toContainText('No session');
  await a11y(page, 'the session page without a grant');
  await page.goto(consoleURL + '/');

  const cur = (await api.send('GET', `/api/v1/remote-gateways/${made.body.id}`)).body;
  expect((await api.send('DELETE', `/api/v1/remote-gateways/${cur.id}`, undefined, { 'If-Match': String(cur.version) })).status).toBe(204);
  await api.send('POST', '/api/v1/apply/confirm');
});
