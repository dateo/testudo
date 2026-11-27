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
