// pages: objects/ai-endpoints
// The assistant (docs/decisions/0034-ai-assistant.md): its model endpoints
// are objects; one whose provider may train on the data is refused.
import { test, expect, a11y } from '../fixtures.mjs';

test('model endpoints: listed, and one that may train is refused', async ({ page, api }) => {
  const name = 'e2e-model-' + Date.now().toString(36);
  const bad = await api.send('POST', '/api/v1/ai-endpoints', { name, enabled: true, url: 'https://models.example.net/v1', model: 'm',
    location: 'cloud', model_class: 'large', may_train: true });
  expect(bad.status, JSON.stringify(bad.body)).toBe(422);
  const r = await api.send('POST', '/api/v1/ai-endpoints', { name, enabled: true, url: 'http://127.0.0.1:9/v1', model: 'small-test',
    location: 'local', model_class: 'small' });
  expect(r.status, JSON.stringify(r.body)).toBe(201);
  await api.send('POST', '/api/v1/apply/confirm');

  await page.evaluate(() => { location.hash = '#/ai-endpoints'; });
  await expect(page.locator('.pane.active tr', { hasText: name })).toHaveCount(1, { timeout: 15000 });
  await a11y(page, 'the model endpoints');

  await api.send('DELETE', '/api/v1/ai-endpoints/' + r.body.id, null, { 'If-Match': `"${r.body.version}"` });
  await api.send('POST', '/api/v1/apply/confirm');
});
