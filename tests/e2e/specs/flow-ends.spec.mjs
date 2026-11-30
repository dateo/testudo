// pages: flows
// §6.3 of docs/integration/journeys.md: a flow's ends show what they were
// (a pill for the host or device, the address beneath), an unknown
// internal address says so and offers Identify, and the relations are
// filters.
import { test, expect, a11y } from '../fixtures.mjs';

// pushAndHold pushes the flows and pauses the table with the pushed row in
// it. The engine's own updates replace the pushed rows: one that lands
// between the row showing and the pause (a slow runner) leaves the table
// held without it, so then it resumes and tries again. The pointer
// leaves the table first: a live table under it holds new rows back.
async function pushAndHold(page, api, table, row, flows) {
  const pause = table.locator('.dt-foot button[aria-pressed]');
  await expect(async () => {
    if (await pause.getAttribute('aria-pressed') === 'true') await pause.click();
    await page.mouse.move(0, 0);
    expect((await api.send('POST', '/api/test/live-push', { flows })).status).toBe(204);
    await expect(row).toHaveCount(1, { timeout: 5000 });
    await pause.click();
    await expect(pause).toHaveAttribute('aria-pressed', 'true');
    await expect(row).toHaveCount(1, { timeout: 1000 });
  }).toPass({ timeout: 30000 });
}

test('flow ends are pills, unknown devices offer Identify', async ({ page, api }) => {
  const tag = Date.now().toString(36);
  const flows = [
    { proto: 'tcp', iface: 'lan0', a: '10.9.0.10:50000', b: '20.190.151.68:443', a_label: { scope: 'private' }, b_label: { scope: 'public' },
      packets: 10, bytes: 1000, attrs: { zone: 'lan', country: 'US', asn: 8075, org: 'Microsoft', qname: 'graph.microsoft.com',
        ends: { a: { host_id: '00000000-0000-4000-8000-0000000000aa', name: 'nas-' + tag, quality: 'exact' }, b: { quality: 'unknown' } } } },
    { proto: 'tcp', iface: 'lan0', a: '10.9.0.77:50001', b: '203.0.113.9:443', a_label: { scope: 'private' }, b_label: { scope: 'public' },
      packets: 1, bytes: 100, attrs: { zone: 'lan' } },
  ];
  await page.evaluate(() => { location.hash = '#/live/flows'; });
  const pane = page.locator('.pane.active');
  const known = pane.locator('tr', { hasText: 'nas-' + tag });
  // The engine's own updates would replace the pushed rows: hold them.
  await pushAndHold(page, api, pane.locator('.dt', { has: page.locator('th', { hasText: 'Context' }) }), known, flows);
  await expect(known.locator('.flow-end .pill')).toHaveAttribute('title', /host · exact/);
  await expect(known.locator('.flow-end .flow-addr').first()).toContainText('10.9.0.10');
  const unknown = pane.locator('tr', { hasText: '10.9.0.77' });
  await expect(unknown.getByRole('button', { name: 'Unknown device · Identify' })).toBeVisible();
  await a11y(page, 'flows with their ends');

  // Identify opens the host form with the address.
  await pane.locator('tr', { hasText: '10.9.0.77' }).getByRole('button', { name: 'Unknown device · Identify' }).click();
  await expect(page).toHaveURL(/#\/hosts\/new/);

  // A relation filters: the name the client asked for (fresh rows, held).
  await page.evaluate(() => { location.hash = '#/live/flows'; });
  const table = pane.locator('.dt', { has: page.locator('th', { hasText: 'Context' }) });
  await pushAndHold(page, api, table, table.locator('tr', { hasText: 'nas-' + tag }), flows);
  await table.locator('input[aria-label="Filter rows"]').fill('qname:graph.microsoft.com');
  await expect(table.locator('tbody tr', { hasText: 'nas-' + tag })).toHaveCount(1);
  await expect(table.locator('tbody tr', { hasText: '10.9.0.77' })).toHaveCount(0);
});
