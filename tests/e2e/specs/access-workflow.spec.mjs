// pages: objects/access-policies
// Access workflows (docs/decisions/0043-access-workflows-and-device-posture.md):
// the policy editor draws the workflow as a flow with a bypass around a
// guarded step; Try it lights a person's path (an OIDC user skips the
// second factor, a local one is left with it); a guard set on a node is
// saved with the policy; steps are added, moved and removed between the
// fixed who and grant.
import { test, expect } from '../fixtures.mjs';

test('access workflow: flow, guard bypass, Try it, edit and save', async ({ page, api }) => {
  const tag = Date.now().toString(36);
  const mk = async (path, body) => {
    const r = await api.send('POST', path, body);
    expect(r.status, JSON.stringify(r.body)).toBe(201);
    await api.send('POST', '/api/v1/apply/confirm');
    return r.body;
  };
  const olga = await mk('/api/v1/users', { name: 'olga-' + tag, username: 'olga-' + tag, source: 'oidc' });
  const lars = await mk('/api/v1/users', { name: 'lars-' + tag, username: 'lars-' + tag, source: 'local' });
  const res = await mk('/api/v1/access-resources', { name: 'wf-db-' + tag, type: 'network', target: '192.0.2.40', protocol: 'tcp', ports: '5432' });
  const pol = await mk('/api/v1/access-policies', {
    name: 'wf-' + tag, resource: res.id, steps: [
      { type: 'who', users: [olga.id, lars.id] },
      { type: 'second_factor', when: { signed_in_through: ['local', 'ldap'] } },
      { type: 'approval' },
      { type: 'grant', max_duration: '4h' },
    ],
  });

  await page.evaluate(id => { location.hash = '#/access-policies/' + id; }, pol.id);
  const flow = page.locator('.wf-flow');
  const titles = () => flow.locator('.wf-node .wf-title').allTextContents();
  await expect(flow.locator('.wf-node')).toHaveCount(4);
  expect(await titles()).toEqual(['Who', 'Second factor', 'Approval', 'Grant']);
  await expect(page.locator('.wf-edges .wf-bypass')).toHaveCount(1);
  await expect(page.locator('.wf-edges text')).toHaveText('not local, ldap: skip');

  // Try it: the OIDC user goes round the second factor.
  const tryFor = async name => {
    await page.locator('.wf-try select').selectOption({ label: name });
    await page.locator('.wf-try button', { hasText: 'Try it' }).click();
    await expect(page.locator('.wf-try-out')).toContainText(name);
  };
  await tryFor('olga-' + tag);
  await expect(page.locator('.wf-try-out')).toContainText('may ask: an approval');
  await expect(flow.locator('.wf-node').nth(1)).toHaveClass(/lit-skip/);
  await expect(page.locator('.wf-edges .wf-bypass')).toHaveClass(/lit/);
  await tryFor('lars-' + tag);
  await expect(page.locator('.wf-try-out')).toContainText('a second factor, an approval');
  await expect(flow.locator('.wf-node').nth(1)).toHaveClass(/lit-pending/);

  // Add, move and remove a step between the fixed ends.
  await page.locator('.wf-palette button', { hasText: 'Signed in through' }).click();
  expect(await titles()).toEqual(['Who', 'Signed in through', 'Second factor', 'Approval', 'Grant']);
  await page.getByRole('button', { name: 'Move Signed in through down' }).click();
  expect(await titles()).toEqual(['Who', 'Second factor', 'Signed in through', 'Approval', 'Grant']);
  await page.locator('.wf-panel button', { hasText: 'Remove step' }).click();
  expect(await titles()).toEqual(['Who', 'Second factor', 'Approval', 'Grant']);
  await expect(flow.locator('.wf-node').first().locator('.wf-move')).toHaveCount(0);

  // A time step takes no guard; its panel holds the holiday calendar.
  await page.locator('.wf-palette button', { hasText: 'Time' }).click();
  await expect(page.locator('.wf-panel')).toContainText('Holiday calendar');
  await expect(page.locator('.wf-panel .wf-guard')).toHaveCount(0);
  await expect(page.locator('.wf-panel')).not.toContainText('null');
  await page.locator('.wf-panel button', { hasText: 'Remove step' }).click();
  expect(await titles()).toEqual(['Who', 'Second factor', 'Approval', 'Grant']);

  // A guard on the approval: only for local sign-ins; saved with Apply.
  await flow.locator('.wf-node', { hasText: 'Approval' }).click();
  await page.locator('.wf-guard label', { hasText: 'local' }).locator('input').check();
  await expect(flow.locator('.wf-node', { hasText: 'Approval' }).locator('.wf-chip')).toHaveText('only when signed in through local');
  await page.getByRole('button', { name: 'Apply', exact: true }).click();
  await expect.poll(async () => (await api.send('GET', `/api/v1/access-policies/${pol.id}`)).body.steps[2])
    .toEqual({ type: 'approval', when: { signed_in_through: ['local'] } });
});
