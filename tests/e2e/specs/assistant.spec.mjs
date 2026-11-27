// pages: objects/ai-endpoints, assistant, objects/hosts, assistant-health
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

// Not set up: the button is there for everyone who may ask, and the panel
// says how the assistant is set up instead of hiding it.
test('the assistant, not set up, says how to set it up', async ({ page }) => {
  await page.reload();
  await page.waitForSelector('.nav-group-label', { state: 'attached' });
  const open = page.getByRole('button', { name: /Assistant/ });
  await expect(open).toBeVisible({ timeout: 15000 });
  await expect(page.locator('#ctx-assistant')).toHaveCount(1);
  await page.keyboard.press('Control+j');
  const panel = page.getByRole('complementary', { name: 'Assistant' });
  await expect(panel.getByText('Not set up here.')).toBeVisible();
  await expect(panel.getByRole('link', { name: 'Settings › Assistant models' })).toHaveAttribute('href', '#/ai-endpoints');
  await expect(panel.getByRole('link', { name: /node settings/i }).first()).toHaveAttribute('href', /^#\/node-settings/);
  await expect(panel.locator('.as-model')).toHaveText('Off');
  await a11y(page, 'the assistant, not set up');
  await page.keyboard.press('Escape');

  // System › Health › Assistant names the link that fails.
  await page.evaluate(() => { location.hash = '#/live/assistant-health'; });
  const health = page.locator('.pane[data-pane="assistant-health"]');
  await expect(health.locator('.ah-check').first()).toBeVisible({ timeout: 15000 });
  await expect(health.locator('.ah-check.ah-fail', { hasText: /Node settings|Model/ }).first()).toBeVisible();
  await expect(health.getByRole('button', { name: 'Test the model' })).toBeDisabled();
  await a11y(page, 'the assistant health, not set up');
});

// A model on the network, scripted: it searches, reads the first concept
// found and answers citing it, as a small model that follows the
// instructions does; a "where" question goes to find_page and is
// answered with the first page and a filter. It speaks the
// OpenAI-compatible API, unstreamed.
function fakeModel() {
  return http.createServer((req, res) => {
    if (req.method === 'GET') { // GET /v1/models, for the health view
      res.setHeader('Content-Type', 'application/json');
      res.end(JSON.stringify({ data: [{ id: 'small-test' }] }));
      return;
    }
    let body = '';
    req.on('data', c => { body += c; });
    req.on('end', () => {
      const r = JSON.parse(body);
      const last = r.messages[r.messages.length - 1];
      const call = (name, args) => ({ id: 'c' + Math.random().toString(36).slice(2), type: 'function', function: { name, arguments: JSON.stringify(args) } });
      let msg;
      if (last.role === 'user' && /\ballow\b.*\d+\.\d+\.\d+\.\d+/is.test(last.content)) {
        const [src, dst] = last.content.match(/\d+\.\d+\.\d+\.\d+/g);
        msg = { role: 'assistant', content: '', tool_calls: [call('propose_rule', { action: 'accept', from: [src], to: [dst], services: ['443'], description: 'e2e' })] };
      } else if (last.role === 'tool' && last.content.includes('source="propose_rule"')) {
        const m = /result (proposal:[0-9a-f]+)/.exec(last.content);
        msg = { role: 'assistant', content: '', tool_calls: [call('answer', m ? { text: 'Here is the rule to review.', proposal: m[1] } : { text: 'It did not check.', gaps: ['the proposal'] })] };
      } else if (last.role === 'user' && /^\(?.*\bwhy\b.*\d+\.\d+\.\d+\.\d+/is.test(last.content)) {
        const [src, dst] = last.content.match(/\d+\.\d+\.\d+\.\d+/g);
        msg = { role: 'assistant', content: '', tool_calls: [call('policy_lookup', { src, dst, proto: 'tcp', port: 443 })] };
      } else if (last.role === 'tool' && last.content.includes('source="policy_lookup"')) {
        const id = /result (lookup:\d+)/.exec(last.content)[1];
        msg = { role: 'assistant', content: '', tool_calls: [call('answer', { text: 'The policy lookup shows what decides it.', diagnosis: id })] };
      } else if (last.role === 'user' && /\bwhere\b/i.test(last.content)) {
        msg = { role: 'assistant', content: '', tool_calls: [call('find_page', { query: last.content, kind: 'dhcp_scope' })] };
      } else if (last.role === 'tool' && last.content.includes('source="find_page"')) {
        const first = /\n- (page:\S+) \|/.exec(last.content)[1];
        msg = { role: 'assistant', content: '', tool_calls: [call('answer', { text: 'DHCP for a VLAN is set on its scope.', navigate: [{ page: first, filter: 'vlan 30' }] })] };
      } else if (last.role === 'user') {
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

// withAssistant switches the assistant on with the scripted model for fn,
// and off again afterwards.
async function withAssistant(api, fn) {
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
    await fn();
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
}

test('the assistant answers from the documentation with its sources', async ({ page, api }) => {
  await withAssistant(api, async () => {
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
  });
});

// Slice 2: a question from the command palette is answered with the page
// as a NavigateButton, which opens it with its filter; an object offers
// "Ask about this".
test('the assistant finds the page, from the command palette', async ({ page, api }) => {
  test.setTimeout(180000); // navigation, Ask about this, a diagnosis and a proposal
  const host = await api.send('POST', '/api/v1/hosts', { name: 'e2e-ask-' + Date.now().toString(36), addresses: ['10.250.0.7'] });
  expect(host.status, JSON.stringify(host.body)).toBe(201);
  await api.send('POST', '/api/v1/apply/confirm');
  try {
    await withAssistant(api, async () => {
      await page.reload();
      await page.waitForSelector('.nav-group-label', { state: 'attached' });
      await page.keyboard.press('Control+k');
      const input = page.getByRole('combobox', { name: /Search pages/ });
      await input.fill('Where do I change DHCP for VLAN 30?');
      const ask = page.getByRole('option', { name: /Ask the assistant: Where do I change DHCP for VLAN 30\?/ });
      await expect(ask).toBeVisible({ timeout: 10000 });
      await ask.click();
      const panel = page.getByRole('complementary', { name: 'Assistant' });
      const answer = panel.locator('.as-a').last();
      const go = answer.locator('a.a2-nav.primary');
      await expect(go).toBeVisible({ timeout: 20000 });
      await expect(go.locator('.a2-nav-path')).toContainText('DHCP');
      await expect(go).toHaveAttribute('href', '#/dhcp-scopes?q=vlan%2030');
      await a11y(page, 'a navigation answer');
      await go.click();
      await expect(page).toHaveURL(/#\/dhcp-scopes\?q=vlan%2030$/);

      // Ask about this: the host's sheet opens the panel with it as context.
      await page.evaluate(id => { location.hash = '#/hosts?open=' + id; }, host.body.id);
      const about = page.getByRole('button', { name: 'Ask about this' });
      await expect(about).toBeVisible({ timeout: 15000 });
      await about.click();
      await expect(panel.locator('.as-chip', { hasText: host.body.name })).toBeVisible();
      await expect(panel.getByLabel('Ask the assistant')).toHaveValue(/What is this host for/);

      // Slice 3: a troubleshooting question is answered with the check it
      // ran, as a DiagnoseResult with a way to Diagnose.
      await panel.getByLabel('Ask the assistant').fill('Why can my laptop 10.250.0.7 not reach 10.250.0.9 on 443?');
      await panel.getByLabel('Ask the assistant').press('Enter');
      const checked = panel.locator('.as-a').last();
      await expect(checked.locator('.a2-diag .a2-verdict')).toBeVisible({ timeout: 20000 });
      await expect(checked.locator('.a2-diag-title')).toContainText('10.250.0.7');
      await expect(checked.locator('a.a2-nav.primary')).toHaveAttribute('href', /^#\/live\/diagnose\?dst=10\.250\.0\.9&src=10\.250\.0\.7$/);
      await a11y(page, 'a troubleshooting answer');

      // Slice 4: a request to change the firewall is a proposal to review;
      // Add to my draft puts it into a change set, and nothing applies.
      await panel.getByLabel('Ask the assistant').fill('Allow 10.250.0.7 to reach 10.250.0.9 on 443');
      await panel.getByLabel('Ask the assistant').press('Enter');
      const card = panel.locator('.as-a').last().locator('.a2-cs');
      await expect(card).toBeVisible({ timeout: 20000 });
      await expect(card.locator('.a2-cs-sentence')).toContainText('10.250.0.9');
      await expect(card.getByText('Nothing changes until you commit and confirm.')).toBeVisible();
      await a11y(page, 'a proposal');

      // Its health: the whole chain passes, and the test question is answered.
      await page.evaluate(() => { location.hash = '#/live/assistant-health'; });
      const health = page.locator('.pane[data-pane="assistant-health"]');
      await expect(health.locator('.ah-check.ah-ok')).toHaveCount(4, { timeout: 15000 });
      await health.getByRole('button', { name: 'Test the model' }).click();
      await expect(health.locator('.ah-card', { hasText: 'Test question' })).toBeVisible({ timeout: 20000 });
      await a11y(page, 'the assistant health');
      await card.getByRole('button', { name: 'Add to my draft' }).click();
      const link = card.locator('.a2-cs-status a');
      await expect(link).toBeVisible({ timeout: 10000 });
      const csID = decodeURIComponent((await link.getAttribute('href')).split('open=')[1]);
      const cs = await api.send('GET', '/api/v1/changesets/' + csID);
      expect(cs.status, JSON.stringify(cs.body)).toBe(200);
      const rules = await api.send('GET', '/api/v1/filter-rules');
      expect(JSON.stringify(rules.body)).not.toContain('10.250.0.9');
      await api.send('DELETE', '/api/v1/changesets/' + csID);
    });
  } finally {
    const h = await api.send('GET', '/api/v1/hosts/' + host.body.id);
    if (h.status === 200) await api.send('DELETE', '/api/v1/hosts/' + host.body.id, null, { 'If-Match': `"${h.body.version}"` });
    await api.send('POST', '/api/v1/apply/confirm');
  }
});
