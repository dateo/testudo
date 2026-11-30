// pages: wizard/Publish from a home line
// The wizard "Publish from a home line" (ADR 0035, DD7): NetBox at
// 192.168.1.10:8000, published as netbox.example.org from a line that gets
// its address by DHCP, with a new dyndns2 entry and its credential,
// HTTP-01 and access from two countries. Its checks say when the line is
// behind carrier-grade NAT; its review is one change set with every
// object. The console under test runs no proxy, so the change set is read,
// not applied.
import { test, expect, a11y } from '../fixtures.mjs';

test('publish from a home line: NetBox by name, one change set', async ({ page, api }) => {
  const tag = Date.now().toString(36);
  const zone = await api.send('POST', '/api/v1/zones', { name: 'home-' + tag, default_action: 'drop' });
  expect(zone.status, JSON.stringify(zone.body)).toBe(201);
  await api.send('POST', '/api/v1/apply/confirm');
  const dev = 'hl' + tag.slice(-6);
  const iface = await api.send('POST', '/api/v1/interfaces', { name: 'home-' + tag, device: dev, zone: zone.body.id, enabled: true });
  expect(iface.status, JSON.stringify(iface.body)).toBe(201);
  await api.send('POST', '/api/v1/apply/confirm');
  // The console under test has no DHCP client and no such device: the page
  // is told the interface takes its address by DHCP and has a CGNAT
  // address now.
  await page.route(/\/api\/v1\/interfaces(\?.*)?$/, async route => {
    if (route.request().method() !== 'GET') return route.continue();
    const res = await route.fetch();
    const body = await res.json();
    const mark = l => l.map(i => (i.id === iface.body.id ? { ...i, dhcp: true } : i));
    return route.fulfill({ response: res, json: Array.isArray(body) ? mark(body) : { ...body, items: mark(body.items || []) } });
  });
  await page.route(/\/api\/snapshot$/, async route => {
    const res = await route.fetch();
    const body = await res.json();
    return route.fulfill({ response: res, json: { ...body, ifaces: [...(body.ifaces || []), { name: dev, up: true, addrs: ['100.71.4.20/10'] }] } });
  });

  await page.keyboard.press('Control+k');
  await page.fill('.palette input', 'publish from a home line');
  await page.click('.palette li:has-text("Publish from a home line")');
  const sheet = page.locator('.wizard-sheet');
  const next = () => sheet.locator('.sheet-foot .btn-primary').click();

  await page.fill('input[aria-label="Name"]', 'netbox-' + tag);
  await page.fill('input[aria-label="Server inside"]', '192.168.1.10:8000');
  await next();
  await page.selectOption('select[aria-label="The line (its zone)"]', zone.body.id);
  await page.selectOption('select[aria-label="Name from"]', 'new');
  await page.fill('input[aria-label="Public name"]', 'netbox.example.org');
  await page.selectOption('select[aria-label="DNS provider"]', 'dyndns2');
  await page.selectOption('select[aria-label="dyndns2: the provider"]', { label: 'No-IP' });
  await page.fill('input[aria-label="User name"]', 'alice');
  await page.fill('input[aria-label="Password or token"]', 'pw-' + tag);
  await a11y(page, 'the public name step');
  await next();
  // dyndns2 cannot answer DNS-01: only HTTP-01 is offered.
  await expect(page.locator('select[aria-label="How Let\'s Encrypt checks the name"] option')).toHaveCount(1);
  await page.fill('input[aria-label="E-mail for Let\'s Encrypt"]', 'admin@example.org');
  await next();
  await page.selectOption('select[aria-label="Who may reach it"]', 'countries');
  await page.fill('input[aria-label="Countries"]', 'DE, AT');
  await next();
  // The checks: a dynamic line, HTTP-01 needs port 80, CGNAT is said.
  const checks = sheet.locator('.wizard-checks');
  await expect(checks).toContainText(`${dev} gets its address by DHCP`);
  await expect(checks).toContainText('carrier-grade NAT');
  await expect(checks).toContainText('HTTP-01');
  await a11y(page, 'the checks');
  await next();

  // The review plans the change, which asks every stage. Without a proxy
  // (CI) the plan says so; where Traefik is installed (a developer's
  // machine) the review lists the change. Either way the change set the
  // wizard made is read: one set with every object.
  await expect(sheet.locator('.wizard-err', { hasText: 'traefik' }).or(sheet.locator('.wizard-review'))).toBeVisible({ timeout: 20_000 });
  const sets = (await api.send('GET', '/api/v1/changesets')).body.filter(c => c.name === 'wizard: Publish from a home line');
  const cs = (await api.send('GET', `/api/v1/changesets/${sets.at(-1).id}`)).body;
  const all = cs.changes.map(c => c.after);
  const names = all.map(o => o.name).sort();
  expect(names).toEqual([`netbox-${tag}`, `netbox-${tag}-acme`, `netbox-${tag}-cert`, `netbox-${tag}-clients`, `netbox-${tag}-countries`,
    `netbox-${tag}-dns`, `netbox-${tag}-http`, `netbox-${tag}-https`, `netbox-${tag}-name`, `netbox-${tag}-servers`].sort());
  const by = n => all.find(o => o.name === `netbox-${tag}${n}`);
  expect(by('-name')).toMatchObject({ provider: 'dyndns2', server: 'https://dynupdate.no-ip.com/nic/update', hostnames: ['netbox.example.org'],
    address_from: 'interface', interface: iface.body.id, credential: by('-dns').id });
  expect(by('-dns')).toMatchObject({ type: 'basic', username: 'alice' });
  expect(by('-cert')).toMatchObject({ source: 'acme', challenge: 'http-01', domains: ['netbox.example.org'] });
  expect(by('')).toMatchObject({ hosts: ['netbox.example.org'], tls: 'terminate', service: by('-https').id, certificate: by('-cert').id, pool: by('-servers').id });
  expect(by('-https')).toMatchObject({ zone: zone.body.id, port: 443, protocol: 'https', mode: 'proxy' });
  expect(by('-servers').backends).toEqual([expect.objectContaining({ address: '192.168.1.10:8000' })]);
  expect(by('-countries')).toMatchObject({ type: 'geoip', entries: ['DE', 'AT'] });
  expect(by('-clients').from_addresses).toEqual([expect.objectContaining({ ref: by('-countries').id })]);
  // Port 80 is open to everyone for Let's Encrypt; 443 to the countries.
  expect(by('-acme').from_addresses || []).toEqual([]);
  expect(JSON.stringify(cs)).not.toContain('pw-' + tag);

  // Leaving drops the change set.
  await page.keyboard.press('Escape');
  await page.click('.sheet .sheet-ask .btn-danger');
});
