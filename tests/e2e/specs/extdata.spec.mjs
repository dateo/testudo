// pages: firewall
// External data in the rule table (ADR 0032, E8): a rule's countries are
// pills whose PreviewCard opens on hover and on focus, closes on Escape,
// and whose Enter opens the data object's page.
import { test, expect, a11y } from '../fixtures.mjs';

test('a country of a rule shows its preview card', async ({ page, api }) => {
  const name = 'e2e-from-de-' + Date.now().toString(36);
  const r = await api.send('POST', '/api/v1/filter-rules', { name, enabled: true, sequence: 900, action: 'drop', protocol: 'any',
    from_locations: { mode: 'include', countries: ['DE'] } });
  expect(r.status, JSON.stringify(r.body)).toBe(201);
  await api.send('POST', '/api/v1/apply/confirm');
  await page.locator('nav').getByRole('link', { name: 'Firewall rules', exact: true }).first().click();
  await page.getByRole('tab', { name: 'Rules', exact: true }).click();
  const pill = page.locator(`[data-extkey="country:DE"]`).first();
  await expect(pill).toBeVisible({ timeout: 15000 });

  // Hover: the card opens after a short rest, with its rows and the way on.
  await pill.hover();
  const card = page.locator('.preview-card');
  await expect(card).toBeVisible();
  await expect(card).toContainText('Country');
  await expect(card).toContainText('Matches today');
  await expect(card).toContainText('Used by');
  await expect(card.getByRole('link', { name: 'Open details' })).toHaveAttribute('href', '#/data/country%3ADE');
  await a11y(page, 'the preview card');

  // Keyboard: focus opens it, Escape closes it, Enter opens the page.
  await page.mouse.move(0, 0);
  await expect(card).toBeHidden();
  await pill.focus();
  await expect(card).toBeVisible();
  await page.keyboard.press('Escape');
  await expect(card).toBeHidden();
  await pill.focus();
  await page.keyboard.press('Enter');
  await expect.poll(() => page.evaluate(() => location.hash)).toBe('#/data/country%3ADE');

  const rules = await api.send('GET', '/api/v1/filter-rules');
  const mine = (rules.body.items || rules.body || []).find(x => x.name === name);
  if (mine) {
    await api.send('DELETE', '/api/v1/filter-rules/' + mine.id, null, { 'If-Match': `"${mine.version}"` });
    await api.send('POST', '/api/v1/apply/confirm');
  }
});

// The catalogue, a country's page with what uses it, and the lookup (E9).
test('external data pages: catalogue, a country, the lookup', async ({ page, api }) => {
  const name = 'e2e-from-fr-' + Date.now().toString(36);
  const r = await api.send('POST', '/api/v1/filter-rules', { name, enabled: true, sequence: 901, action: 'drop', protocol: 'any',
    from_locations: { mode: 'include', countries: ['FR'] } });
  expect(r.status, JSON.stringify(r.body)).toBe(201);
  await api.send('POST', '/api/v1/apply/confirm');

  await page.evaluate(() => { location.hash = '#/data'; });
  await expect(page.getByRole('heading', { name: 'External data', level: 2 })).toBeVisible();
  await a11y(page, 'the external data catalogue');

  await page.evaluate(() => { location.hash = '#/data/country%3AFR'; });
  const header = page.locator('.ed-header');
  await expect(header).toContainText('Country');
  await expect(header.getByRole('heading', { name: 'FR' })).toBeVisible();
  const sec = title => page.locator('.ed-section').filter({ has: page.getByRole('heading', { name: title, exact: true }) });
  await expect(sec('Used by')).toContainText(name);
  await expect(sec('Entries')).toBeVisible();
  await a11y(page, 'a country page');

  await page.evaluate(() => { location.hash = '#/data/lookup?q=192.0.2.1'; });
  await expect(page.getByRole('heading', { name: 'Look up', level: 2 })).toBeVisible();
  await expect(page.getByRole('searchbox', { name: 'Look up' })).toHaveValue('192.0.2.1');
  await a11y(page, 'the lookup');

  const rules = await api.send('GET', '/api/v1/filter-rules');
  const mine = (rules.body.items || rules.body || []).find(x => x.name === name);
  if (mine) {
    await api.send('DELETE', '/api/v1/filter-rules/' + mine.id, null, { 'If-Match': `"${mine.version}"` });
    await api.send('POST', '/api/v1/apply/confirm');
  }
});

// A rule that leaves hosting networks out says so in the rule table (E10).
test('a rule leaving out hosting networks shows it', async ({ page, api }) => {
  const name = 'e2e-not-hosting-' + Date.now().toString(36);
  const r = await api.send('POST', '/api/v1/filter-rules', { name, enabled: true, sequence: 902, action: 'accept', protocol: 'tcp', services: [{ literal: '443' }],
    from_locations: { mode: 'include', countries: ['DE'], exclude_network_kinds: ['hosting', 'cloud'] } });
  expect(r.status, JSON.stringify(r.body)).toBe(201);
  await api.send('POST', '/api/v1/apply/confirm');
  await page.locator('nav').getByRole('link', { name: 'Firewall rules', exact: true }).first().click();
  await page.getByRole('tab', { name: 'Rules', exact: true }).click();
  const row = page.locator('tr.rule-row', { hasText: name });
  await expect(row.locator('.pill-neg', { hasText: 'not hosting networks' })).toBeVisible();
  await expect(row.locator('.pill-neg', { hasText: 'not cloud networks' })).toBeVisible();
  await api.send('DELETE', '/api/v1/filter-rules/' + r.body.id, null, { 'If-Match': `"${r.body.version}"` });
  await api.send('POST', '/api/v1/apply/confirm');
});

// The rule editor flags an allowed country with many data centres and
// leaves them out in one click (E10). The share is the preview card's,
// answered here: the test server has no reference data.
test('the rule editor warns of data centres in an allowed country', async ({ page, api }) => {
  await page.route('**/extdata/country%3ADE/preview', route => route.fulfill({ json: { key: 'country:DE', kind: 'country', title: 'DE', hosting_share: 12 } }));
  const name = 'e2e-dc-' + Date.now().toString(36);
  const r = await api.send('POST', '/api/v1/filter-rules', { name, enabled: true, sequence: 903, action: 'accept', protocol: 'tcp', services: [{ literal: '443' }],
    from_locations: { mode: 'include', countries: ['DE'] } });
  expect(r.status, JSON.stringify(r.body)).toBe(201);
  await api.send('POST', '/api/v1/apply/confirm');
  await page.evaluate(id => { location.hash = '#/filter-rules/' + id; }, r.body.id);
  const warn = page.locator('.rule-dc').first();
  await expect(warn).toBeVisible({ timeout: 15000 });
  await expect(warn).toContainText('Includes data centres');
  await expect(warn).toContainText('12 %');
  await a11y(page, 'the data-centre warning in the rule editor');
  await warn.getByRole('button', { name: 'Leave them out' }).click();
  await expect(warn).toBeHidden();
  const kinds = page.locator('.cfg-field', { hasText: 'Not from these network kinds' }).first();
  await expect(kinds.getByRole('checkbox', { name: 'hosting', exact: true })).toBeChecked();
  await expect(kinds.getByRole('checkbox', { name: 'cloud', exact: true })).toBeChecked();
  await api.send('DELETE', '/api/v1/filter-rules/' + r.body.id, null, { 'If-Match': `"${r.body.version}"` });
  await api.send('POST', '/api/v1/apply/confirm');
});

// Attribution wherever enriched data shows (E11): the tables with
// countries and networks say where they come from and lead to the About
// page, which lists every source and what is built in.
test('enriched data carries its attribution', async ({ page }) => {
  // By route: the navigation's entries move (recent pages, alert counts).
  for (const [route, tab, what] of [['#/live/flows', 'Flows', 'flows'], ['#/live/logs', 'Logs', 'logged packets']]) {
    await page.evaluate(h => { location.hash = h; }, route);
    await page.getByRole('tab', { name: tab, exact: true }).click();
    const attr = page.locator('[data-ext-attr]:visible').first();
    await expect(attr, `the attribution of the ${what}`).toContainText('Countries and networks:');
    await expect(attr.getByRole('link', { name: 'About the sources' })).toHaveAttribute('href', '#/data/about');
  }
  await page.evaluate(() => { location.hash = '#/data/about'; });
  await expect(page.getByRole('heading', { name: 'About the sources', level: 2 })).toBeVisible();
  await expect(page.locator('.ed-section', { hasText: 'Built in' })).toContainText('IEEE');
  await a11y(page, 'the About page of the sources');
});
