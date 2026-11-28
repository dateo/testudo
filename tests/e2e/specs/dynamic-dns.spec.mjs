// pages: objects/dynamic-dns
// Dynamic DNS (docs/decisions/0035-dynamic-dns.md): an entry on a fake
// dyndns2 provider takes its address from a fake lookup; the node updates
// it by itself, the list shows what was published, and "Update now" sends
// again. The provider's password never reaches the page.
import { createServer } from 'node:http';
import { test, expect, a11y } from '../fixtures.mjs';

// listen starts a server on a free loopback port and says where.
const listen = handler => new Promise(ok => {
  const s = createServer(handler);
  s.listen(0, '127.0.0.1', () => ok({ s, url: `http://127.0.0.1:${s.address().port}` }));
});

test('dynamic DNS: published by itself, state column, Update now', async ({ page, api }) => {
  const seen = [];
  const provider = await listen((req, res) => {
    seen.push({ url: req.url, auth: req.headers.authorization || '' });
    res.end('good 203.0.113.9\n');
  });
  const lookup = await listen((req, res) => res.end('203.0.113.9\n'));
  const tag = Date.now().toString(36);
  try {
    const cred = await api.send('POST', '/api/v1/credentials', { name: 'e2e-ddns-' + tag, type: 'basic', username: 'alice', value: 'pw-' + tag });
    expect(cred.status).toBe(201);
    const made = await api.send('POST', '/api/v1/dynamic-dns', {
      name: 'e2e-ddns-' + tag, enabled: true, provider: 'dyndns2', server: provider.url + '/nic/update',
      hostnames: ['home.example.org'], credential: cred.body.id, address_from: 'lookup', lookup_url: lookup.url + '/',
    });
    expect(made.status, JSON.stringify(made.body)).toBe(201);
    await api.send('POST', '/api/v1/apply/confirm');

    // The node publishes on its own: one request, with the account.
    await expect.poll(() => seen.length, { timeout: 20_000 }).toBeGreaterThan(0);
    expect(seen[0].url).toBe('/nic/update?hostname=home.example.org&myip=203.0.113.9');
    expect(seen[0].auth).toBe('Basic ' + Buffer.from(`alice:pw-${tag}`).toString('base64'));

    // The list's state column says what is published.
    await page.evaluate(() => { location.hash = '#/dynamic-dns'; });
    const row = page.locator('.pane.active tr', { hasText: 'e2e-ddns-' + tag });
    await expect(row).toHaveCount(1);
    await expect(row).toContainText('203.0.113.9');
    await a11y(page, 'the dynamic DNS list');

    // The sheet: the state on this node and Update now.
    await row.locator('a.dt-link, a').first().click();
    const sheet = page.locator('aside.sheet');
    await expect(sheet).toBeVisible();
    await sheet.getByRole('button', { name: 'Edit' }).click();
    const card = sheet.locator('.ddns-state');
    await expect(card).toContainText('Published address');
    await expect(card).toContainText('203.0.113.9');
    const before = seen.length;
    await card.getByRole('button', { name: 'Update now' }).click();
    await expect.poll(() => seen.length).toBe(before + 1);
    await expect(card).toContainText('good 203.0.113.9');
    await a11y(page, 'the dynamic DNS sheet');

    // The secret is nowhere in what the console answers.
    const rt = await api.send('GET', '/api/v1/runtime');
    expect(JSON.stringify(rt.body)).not.toContain('pw-' + tag);
    const audit = await api.send('GET', '/api/v1/audit?limit=50');
    const rows = JSON.stringify(audit.body);
    expect(rows).toContain('dynamic_dns.update');
    expect(rows).not.toContain('pw-' + tag);

    const cur = (await api.send('GET', `/api/v1/dynamic-dns/${made.body.id}`)).body;
    expect((await api.send('DELETE', `/api/v1/dynamic-dns/${cur.id}`, undefined, { 'If-Match': String(cur.version) })).status).toBe(204);
    await api.send('POST', '/api/v1/apply/confirm');
  } finally {
    provider.s.close();
    lookup.s.close();
  }
});
