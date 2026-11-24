// The side sheet in a real browser at 1440, 1100 and 800 px: it sits
// below the top bar and reaches the bottom at any scroll position, the
// list under it keeps its width, focus goes in and comes back, it opens in
// view mode (no form, no footer), Edit switches the same panel, Escape
// over unsaved edits asks in the footer and goes back to the view, Escape
// closes, and j opens the next row. Run it
// like ui-smoke.mjs (TESTUDO_URL, TESTUDO_PASSWORD, TESTUDO_CHROMIUM);
// screenshots go to $TESTUDO_SHOTS (default ./ui-sheet/). It changes the
// description of a zone it does not keep: the edit is discarded.
import { createRequire } from 'node:module';
import { mkdirSync } from 'node:fs';
const pw = await import(createRequire(process.cwd() + '/').resolve('playwright'));
const { chromium } = pw.chromium ? pw : pw.default;
const browser = await chromium.launch(process.env.TESTUDO_CHROMIUM ? { executablePath: process.env.TESTUDO_CHROMIUM } : {});
const base = (process.env.TESTUDO_URL || 'http://127.0.0.1:18778') + '/';
const out = process.env.TESTUDO_SHOTS || 'ui-sheet';
mkdirSync(out, { recursive: true });
let fails = 0;
const check = (ok, what) => { console.log((ok ? 'ok   ' : 'FAIL ') + what); if (!ok) fails++; };
for (const w of [1440, 1100, 800]) {
  const page = await browser.newPage({ viewport: { width: w, height: 900 } });
  const errs = [];
  page.on('pageerror', e => errs.push(e.message));
  await page.goto(base);
  await page.fill('input[name="username"]', 'testudo');
  await page.fill('input[type="password"]', process.env.TESTUDO_PASSWORD);
  await page.keyboard.press('Enter');
  await page.waitForSelector('.nav-group-label', { state: 'attached' });
  await page.goto(base + '#/zones');
  await page.waitForSelector('#cfg-main .dt-table tbody tr:not(.dt-spacer) a.dt-link');
  const listW = await page.evaluate(() => Math.round(document.querySelector('#cfg-main .dt').getBoundingClientRect().width));
  await page.locator('#cfg-main .dt-table tbody tr:not(.dt-spacer) a.dt-link').first().click();
  await page.waitForSelector('.sheet .sheet-actions');
  check(await page.locator('.sheet .sheet-body input, .sheet .sheet-body textarea, .sheet .sheet-body select').count() === 0
    && await page.locator('.sheet .sheet-foot:visible').count() === 0, `${w}: the sheet opens in view mode: no form, no footer`);
  await page.waitForTimeout(400);
  const m = await page.evaluate(() => {
    const s = document.querySelector('.sheet').getBoundingClientRect();
    const top = document.querySelector('.topbar').getBoundingClientRect().bottom;
    return { top: Math.round(s.top), bottom: Math.round(s.bottom), left: Math.round(s.left), width: Math.round(s.width), barBottom: Math.round(top),
      list: Math.round(document.querySelector('#cfg-main .dt').getBoundingClientRect().width), hash: location.hash,
      focusIn: document.querySelector('.sheet').contains(document.activeElement) };
  });
  check(m.top === m.barBottom, `${w}: sheet starts below the top bar (${m.top} vs ${m.barBottom})`);
  check(m.bottom === 900, `${w}: sheet reaches the bottom (${m.bottom})`);
  check(m.list === listW, `${w}: list keeps its width (${m.list} vs ${listW})`);
  check(w > 900 ? m.width >= 480 && m.left > 0 : m.left === 0 && m.width === w, `${w}: sheet width ${m.width} at ${m.left}`);
  check(/open=/.test(m.hash), `${w}: open object in the address`);
  check(m.focusIn, `${w}: focus is in the sheet`);
  await page.screenshot({ path: `${out}/sheet-${w}.png` });
  await page.mouse.wheel(0, 500);
  await page.waitForTimeout(300);
  const t2 = await page.evaluate(() => Math.round(document.querySelector('.sheet').getBoundingClientRect().top));
  check(t2 === m.top, `${w}: sheet stays put when the page scrolls (${t2})`);
  // j: the next row
  const first = m.hash;
  await page.evaluate(() => document.querySelector('.sheet').focus());
  await page.keyboard.press('j');
  await page.waitForTimeout(600);
  const h2 = await page.evaluate(() => location.hash);
  check(h2 !== first && /open=/.test(h2), `${w}: j opens the next row`);
  // Edit switches the same panel; an edit, then Escape asks in the footer
  await page.locator('.sheet .sheet-actions .btn-primary').click();
  await page.waitForSelector('.sheet .sheet-foot .btn-split');
  check(await page.locator('.sheet .sheet-badges').innerText() === 'Editing', `${w}: edit mode says Editing`);
  await page.locator('.sheet textarea, .sheet input:not([type])').first().fill('changed');
  await page.evaluate(() => document.querySelector('.sheet').focus());
  await page.keyboard.press('Escape');
  check(await page.locator('.sheet .sheet-ask').count() === 1, `${w}: Escape over an edit asks first`);
  await page.locator('.sheet .sheet-ask .btn-danger').click();
  await page.waitForTimeout(300);
  check(await page.locator('.sheet .sheet-actions').count() === 1, `${w}: discarding goes back to the view`);
  await page.evaluate(() => document.querySelector('.sheet').focus());
  await page.keyboard.press('Escape');
  await page.waitForTimeout(300);
  const after = await page.evaluate(() => ({ open: !!document.querySelector('.sheet'), hash: location.hash,
    focus: document.activeElement?.closest?.('tr')?.className || document.activeElement?.tagName }));
  check(!after.open && !/open=/.test(after.hash), `${w}: discard closes and clears the address`);
  check(/dt-|TR|A/.test(after.focus || ''), `${w}: focus back on a row (${after.focus})`);
  // the rule table opens its rules in the sheet too
  await page.goto(base + '#/filter-rules');
  await page.waitForSelector('.rule-row');
  await page.locator('.rule-row a').first().click();
  await page.waitForTimeout(800);
  check(await page.locator('.sheet .sheet-title').count() === 1, `${w}: a rule opens in the sheet`);
  await page.keyboard.press('Escape');
  check(errs.length === 0, `${w}: no script errors ${JSON.stringify(errs)}`);
  await page.close();
}
await browser.close();
process.exit(fails ? 1 : 0);
