'use strict';

const assert = require('node:assert/strict');
const fs = require('node:fs/promises');
const { action } = require('./cases.cjs');

function go(page, route) {
  return page.evaluate(route => { window.location.hash = '#/' + route; }, route);
}

function contextFor(route, options) {
  return {
    scenario: { route, actor: 'USR-02', entry: 'index.html', ...options },
    profile: options.profile || 'desktop', theme: 'light',
  };
}

const tests = [
  ['default entry and skip link focus', 'my-workspace', { defaultEntry: true }, async page => {
    assert.equal(new URL(page.url()).hash, '');
    await page.locator('a.skip').focus();
    await page.keyboard.press('Enter');
    await page.waitForFunction(() => document.activeElement?.id === 'main-content');
    assert.equal(new URL(page.url()).hash, '');
  }],
  ['display preferences survive a native reload', 'my-workspace', {}, async page => {
    await page.locator(action('pd213-display')).click();
    await page.locator('#pd213-dark').check();
    await page.locator('#dialog').getByRole('button', { name: 'Apply preferences' }).click();
    await page.waitForFunction(() => document.documentElement.dataset.theme === 'dark');
    await page.reload();
    await page.waitForFunction(() => document.documentElement.dataset.theme === 'dark');
  }],
  ['search uses arrow keys and restores focus on Escape', 'my-workspace', {}, async page => {
    await page.locator(action('search')).click();
    await page.locator('#global-query').fill('risk');
    await page.keyboard.press('ArrowDown');
    await page.waitForFunction(() => document.querySelector('#global-results [aria-current=true]'));
    await page.keyboard.press('Escape');
    await page.waitForFunction(() => !document.querySelector('#dialog').open);
    assert(await page.evaluate(() => document.activeElement?.matches('[data-action=search]')));
  }],
  ['mobile drawer encloses focus and restores opener', 'my-workspace', { profile: 'mobile' }, async page => {
    await page.locator(action('menu')).click();
    await page.waitForFunction(() => document.querySelector('#main-content').inert);
    await page.keyboard.press('Shift+Tab');
    assert(await page.evaluate(() => document.querySelector('.sidebar').contains(document.activeElement)));
    await page.keyboard.press('Escape');
    await page.waitForFunction(() => !document.querySelector('#main-content').inert);
    assert(await page.evaluate(() => document.activeElement?.matches('[data-action=menu]')));
  }],
  ['dirty modal requires a deliberate discard', 'work', {}, async page => {
    await page.locator(action('new-action')).click();
    await page.locator('#dialog [name=title]').fill('An unfinished baseline task');
    await page.keyboard.press('Escape');
    await page.locator('#ui211-discard').waitFor();
    assert(await page.locator('#dialog').evaluate(dialog => dialog.open));
    await page.locator(action('ui211-keep-editing')).click();
    assert.equal(await page.locator('#dialog [name=title]').inputValue(), 'An unfinished baseline task');
    await page.keyboard.press('Escape');
    await page.locator(action('ui211-discard')).click();
    await page.waitForFunction(() => !document.querySelector('#dialog').open);
  }],
  ['Inbox selection exposes native mixed state', 'inbox', {}, async page => {
    assert((await page.locator('input[data-n-select]').count()) > 1, 'Fixture needs multiple visible receipts');
    await page.locator('input[data-n-select]').first().check();
    const all = page.locator('input[data-n-all]');
    assert.equal(await all.getAttribute('aria-checked'), 'mixed');
    assert(await all.evaluate(input => input.indeterminate));
  }],
  ['document folder and file format survive opening an exact version', 'documents', {}, async page => {
    await page.locator('[data-action=doc-folder][data-id=F-COMPLIANCE]').click();
    await page.locator('[data-doc-filter=type]').selectOption('txt');
    const link = page.locator('a[href*="#/document?id="]').first();
    const href = await link.getAttribute('href');
    assert(new URLSearchParams(href.split('?')[1]).get('version'), 'Document link must pin a version');
    await link.click();
    await page.waitForFunction(() => current.name === 'document');
    await page.goBack();
    await page.waitForFunction(() => current.name === 'documents');
    assert.equal(await page.locator('[data-doc-filter=type]').inputValue(), 'txt');
  }],
  ['report edits keep the applied population until explicitly applied', 'loss-insights', {}, async page => {
    const filter = page.locator('#loss-report-filters [name=basis]');
    const before = await filter.inputValue();
    const alternate = await filter.locator('option').evaluateAll((options, current) =>
      options.find(o => o.value !== current)?.value, before);
    const applied = await page.locator('#loss-report-filters').getAttribute('data-sa215-applied');
    await filter.selectOption(alternate);
    await page.locator(action('sa215-revert-filters')).waitFor();
    assert.equal(await page.locator('#loss-report-filters').getAttribute('data-sa215-applied'), applied);
    assert(await page.locator(action('lrp-export-cohort')).first().isDisabled());
    await page.locator(action('sa215-revert-filters')).click();
    assert.equal(await filter.inputValue(), before);
  }],
  ['report export downloads the active synthetic snapshot', 'reports?view=executive', {}, async page => {
    const expected = page.waitForEvent('download');
    await page.locator(action('report-export')).first().click();
    const download = await expected;
    const data = JSON.parse(await fs.readFile(await download.path(), 'utf8'));
    assert(data.synthetic);
    assert.equal(data.asOf, '2026-11-13');
  }],
  ['unauthorized source stays blocked after native hash navigation', 'my-workspace',
    { actor: 'USR-01' }, async page => {
      await go(page, 'document?id=DOC-SAMPLE-VENDOR');
      await page.waitForFunction(() => current.name === 'document' && current.blocked);
      assert.equal(await page.locator('main [data-doc-preview]').count(), 0);
    }],
  ['external package renders on a separate document with a named recipient', 'external-assessment-request',
    { actor: 'USR-05', fixture: 'external-recipient' }, async page => {
      assert.match(await page.locator('#response-form').textContent(), /Describe the accountable service process/);
      assert.equal(await page.evaluate(() => typeof S), 'undefined');
      assert.doesNotMatch(await page.locator('body').innerText(), /My workspace|Roles & permissions/);
    }],
];

async function run({ browser, origin, openCase }) {
  const results = [];
  for (const [name, route, options, check] of tests) {
    let test;
    try {
      test = await openCase(browser, origin, contextFor(route, options));
      await check(test.page);
      assert.deepEqual(test.errors, []);
      assert.deepEqual(test.external, []);
      results.push({ name, status: 'passed' });
    } catch (error) {
      results.push({ name, status: 'failed', error: error.message });
    } finally {
      if (test) await test.context.close();
    }
  }
  return results;
}

module.exports = { run, tests };
