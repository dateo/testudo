// pages: objects/ai-endpoints, assistant
// The assistant (docs/decisions/0034-ai-assistant.md): its model endpoints
// are objects; one whose provider may train on the data is refused.
import http from 'node:http';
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

// A model on the network, scripted: it searches, reads the first concept
// found and answers citing it, as a small model that follows the
// instructions does. It speaks the OpenAI-compatible API, unstreamed.
function fakeModel() {
  return http.createServer((req, res) => {
    let body = '';
    req.on('data', c => { body += c; });
    req.on('end', () => {
      const r = JSON.parse(body);
      const last = r.messages[r.messages.length - 1];
      const call = (name, args) => ({ id: 'c' + Math.random().toString(36).slice(2), type: 'function', function: { name, arguments: JSON.stringify(args) } });
      let msg;
      if (last.role === 'user') {
        msg = { role: 'assistant', content: '', tool_calls: [call('docs_search', { query: 'confirm change roll back' })] };
      } else if (last.content.includes('docs_search')) {
        const first = /\n- ([^:]+):/.exec(last.content)[1];
        msg = { role: 'assistant', content: '', tool_calls: [call('docs_get', { id: first })] };
      } else {
        const id = /Concept ([^:]+):/.exec(last.content)[1];
        msg = { role: 'assistant', content: '', tool_calls: [call('answer', { text: 'A change that is not confirmed is rolled back after 60 seconds [1].', sources: [id], gaps: ['How long a rollback takes on several sites.'] })] };
      }
      res.setHeader('Content-Type', 'application/json');
      res.end(JSON.stringify({ choices: [{ message: msg, finish_reason: 'tool_calls' }], usage: { prompt_tokens: 100, completion_tokens: 10 } }));
    });
  });
}

test('the assistant answers from the documentation with its sources', async ({ page, api }) => {
  const model = fakeModel();
  await new Promise(ok => model.listen(0, '127.0.0.1', ok));
  const port = model.address().port;
  const ep = await api.send('POST', '/api/v1/ai-endpoints', { name: 'e2e-lab-gpu-' + Date.now().toString(36), enabled: true, url: `http://127.0.0.1:${port}/v1`,
    model: 'small-test', location: 'local', model_class: 'small' });
  expect(ep.status, JSON.stringify(ep.body)).toBe(201);
  const list = await api.send('GET', '/api/v1/node-settings');
  const all = list.body.items || list.body || [];
  const global = all.find(s => (s.scope || 'global') === 'global');
  const assistantOn = { assistant_enabled: true, assistant_endpoint: ep.body.id, assistant_local_only: true };
  const set = global
    ? await api.send('PUT', '/api/v1/node-settings/' + global.id, { ...global, ...assistantOn }, { 'If-Match': `"${global.version}"` })
    : await api.send('POST', '/api/v1/node-settings', { name: 'e2e-settings', ...assistantOn });
  expect([200, 201], JSON.stringify(set.body)).toContain(set.status);
  await api.send('POST', '/api/v1/apply/confirm');
  try {
    await page.reload();
    await page.waitForSelector('.nav-group-label', { state: 'attached' });
    const open = page.getByRole('button', { name: /Assistant/ });
    await expect(open).toBeVisible({ timeout: 15000 });
    await page.keyboard.press('Control+j');
    const panel = page.getByRole('complementary', { name: 'Assistant' });
    await expect(panel).toBeVisible();
    await expect(panel.locator('.as-model')).toHaveText('Local model');
    await a11y(page, 'the assistant panel');

    await panel.getByLabel('Ask the assistant').fill('What happens if I do not confirm a change?');
    await panel.getByLabel('Ask the assistant').press('Enter');
    const answer = panel.locator('.as-a').last();
    await expect(answer.locator('.a2-text')).toContainText('rolled back after 60 seconds', { timeout: 20000 });
    await expect(answer.locator('.a2-cite a')).toHaveText('1');
    await expect(answer.locator('.a2-sources li')).toHaveCount(1);
    await expect(answer.locator('.a2-banner', { hasText: 'Not in the documentation' })).toBeVisible();
    await expect(answer.locator('.as-steps summary')).toHaveText('Checked 2 things');
    await a11y(page, 'an answer with its sources');

    // The conversation is kept, for its owner.
    await panel.getByRole('button', { name: 'Conversations' }).click();
    await expect(panel.locator('.as-history li', { hasText: 'What happens if I do not confirm a change?' })).toBeVisible();
    await page.keyboard.press('Escape');
    await expect(panel).toBeHidden();
  } finally {
    model.close();
    const now = await api.send('GET', '/api/v1/node-settings');
    const cur = (now.body.items || now.body || []).find(s => s.id === (global ? global.id : set.body.id));
    if (global && cur) await api.send('PUT', '/api/v1/node-settings/' + cur.id, { ...cur, assistant_enabled: false, assistant_endpoint: undefined, assistant_local_only: false }, { 'If-Match': `"${cur.version}"` });
    else if (cur) await api.send('DELETE', '/api/v1/node-settings/' + cur.id, null, { 'If-Match': `"${cur.version}"` });
    await api.send('POST', '/api/v1/apply/confirm');
    const e = await api.send('GET', '/api/v1/ai-endpoints/' + ep.body.id);
    if (e.status === 200) await api.send('DELETE', '/api/v1/ai-endpoints/' + ep.body.id, null, { 'If-Match': `"${e.body.version}"` });
    await api.send('POST', '/api/v1/apply/confirm');
  }
});
