'use strict';

const assert = require('node:assert/strict');
const fs = require('node:fs/promises');
const path = require('node:path');
const os = require('node:os');
const { spawnSync } = require('node:child_process');
const { createHash } = require('node:crypto');
const { scenarios, profiles } = require('./cases.cjs');
const { fixedTime, prepareExpression } = require('./fixtures.cjs');
const { serve } = require('./serve.cjs');

const reference = path.resolve(__dirname, '..');
const original = path.resolve(reference, '../../clearsight-v2.15');
const frontend = path.resolve(reference, '../frontend');
const screenshots = path.join(reference, 'screenshots');
const manifestPath = path.join(screenshots, 'manifest.json');
const runtimeSettings = { fixedTime, locale: 'en-GB', timezoneId: 'Africa/Lagos', deviceScaleFactor: 1,
  reducedMotion: 'reduce', screenshot: { animations: 'disabled', caret: 'hide', scale: 'css' } };
const sha = data => createHash('sha256').update(data).digest('hex');
const json = data => JSON.stringify(data, null, 2) + '\n';
const routeName = route => route.split('?')[0];

const cases = scenarios.flatMap(scenario => scenario.profiles.flatMap(profile => scenario.themes.map(theme => ({
  scenario, profile, theme, file: [scenario.category, scenario.id, profile+'-'+theme+'.png'].join('/'),
}))));
assert.equal(new Set(cases.map(c => c.file)).size, cases.length, 'Duplicate screenshot paths');
const plan = {
  schemaVersion: 1,
  release: '2.15',
  scenarioPlanSha256: sha(json(scenarios)),
  settings: runtimeSettings,
  profiles,
  screenshots: cases.map(({scenario:s,profile,theme,file}) => ({
    file, route: s.expectedRoute || routeName(s.route), requestedRoute: s.route,
    entry: s.entry, actor: s.actor, state: s.id, profile, theme, density: s.density || 'comfortable',
    mode: s.viewportOnly ? 'viewport' : 'full-page', ...(s.fixture && { fixture: s.fixture }),
  })),
};

async function verifyPreservation() {
  const result = spawnSync('python3', [path.join(original, 'verify_reference.py')], { encoding: 'utf8' });
  if (result.error) throw result.error;
  assert.equal(result.status, 0, result.stderr);
  process.stdout.write(result.stdout);

  const manifest = await fs.readFile(path.join(original, 'MANIFEST.json'));
  assert.deepEqual(await fs.readFile(path.join(frontend, 'MANIFEST.json')), manifest, 'Copy manifest differs');
  const sourceFiles = JSON.parse(manifest).files;
  for (const file of sourceFiles) {
    const copy = path.join(frontend, file.path);
    assert.equal((await fs.lstat(copy)).isSymbolicLink(), false, file.path);
    assert.equal(sha(await fs.readFile(copy)), file.sha256, file.path);
  }
  console.log(`All ${sourceFiles.length} copied release files match their original hashes.`);
  return sha(manifest);
}

function seedBrowserRandomness() {
  // Deterministic visible IDs in synthetic fixture contexts only.
  let number = 0;
  Object.defineProperty(crypto, 'randomUUID', { value() {
    const hex = (++number).toString(16).padStart(8, '0');
    return hex + '-0000-4000-8000-000000000000';
  } });
  const originalValues = crypto.getRandomValues.bind(crypto);
  Object.defineProperty(crypto, 'getRandomValues', { value(array) {
    if (!(array instanceof Uint8Array)) return originalValues(array);
    const index = ++number;
    for (let offset = 0; offset < array.length; offset++) array[offset] = (index * 31 + offset * 17) % 256;
    return array;
  } });
}

async function openCase(browser, origin, test) {
  const { scenario, theme, profile } = test;
  const context = await browser.newContext({ ...profiles[profile], colorScheme: theme,
    locale: runtimeSettings.locale, timezoneId: runtimeSettings.timezoneId,
    deviceScaleFactor: runtimeSettings.deviceScaleFactor, reducedMotion: runtimeSettings.reducedMotion,
    acceptDownloads: true, serviceWorkers: 'block' });
  try {
    await context.addInitScript(seedBrowserRandomness);
    const page = await context.newPage();
    page.setDefaultTimeout(6000);
    const errors = [];
    const external = [];
    page.on('pageerror', error => errors.push(error.message));
    page.on('response', response => {
      if (response.status() >= 400 && new URL(response.url()).pathname !== '/favicon.ico') {
        errors.push(response.status() + ' ' + response.url());
      }
    });
    await context.route('**/*', async route => {
      const url = new URL(route.request().url());
      if (!['http:', 'https:'].includes(url.protocol) || url.origin === origin) return route.continue();
      external.push(url.href);
      return route.abort();
    });
    await page.clock.setFixedTime(new Date(fixedTime));
    page.on('requestfailed', request => {
      const url = new URL(request.url());
      if (url.origin === origin && url.pathname !== '/favicon.ico') {
        errors.push(request.failure()?.errorText + ' ' + url.pathname);
      }
    });
    const start = origin + '/' + scenario.entry;
    await page.goto(start, { waitUntil: 'load' });
    await page.locator('#main-content h1').first().waitFor();
    await page.evaluate(({ actor, theme, density }) => {
      S.governance.actorId = actor;
      pd213SetPreferences({ theme, density });
    }, { actor: scenario.actor, theme, density: scenario.density || 'comfortable' });

    const prepared = scenario.fixture ? await page.evaluate(prepareExpression(scenario.fixture, scenario.actor)) : {};
    if (prepared.recipientHtml) {
      const url = origin + '/baseline-recipient.html';
      await context.route(url, route => route.fulfill({ contentType: 'text/html', body: prepared.recipientHtml }));
      await page.goto(url, { waitUntil: 'load' });
      await page.locator('#response-form').waitFor();
    } else {
      const destination = prepared.route || scenario.route;
      await page.evaluate(({ actor, route, defaultEntry }) => {
        S.governance.actorId = actor;
        save();
        if (defaultEntry) render();
        else go(route);
      }, { actor: prepared.actor || scenario.actor, route: destination, defaultEntry: scenario.defaultEntry });
      await page.waitForFunction(({ name, defaultEntry }) =>
        current.name === name && document.querySelector('#main-content h1')
        && (defaultEntry ? !location.hash : location.hash.startsWith('#/')), {
        name: scenario.expectedRoute || routeName(scenario.route),
        defaultEntry: Boolean(scenario.defaultEntry),
      });
      if (scenario.blocked) assert(await page.evaluate('Boolean(current.blocked)'), 'Expected scope boundary');
      assert.equal(await page.locator('html').getAttribute('data-theme'), theme);
      const heading = await page.locator('#main-content h1').first().textContent();
      assert(heading.trim(), 'Page heading is blank');
    }
    return { page, context, errors, external, actor: prepared.actor || scenario.actor, route: prepared.route || scenario.route };
  } catch (error) {
    await context.close();
    throw error;
  }
}

async function perform(page, steps = []) {
  for (const step of steps) {
    if (step.kind === 'press') {
      await page.keyboard.press(step.key);
      continue;
    }
    const control = page.locator(step.selector).first();
    if (step.kind === 'click') await control.click();
    else if (step.kind === 'fill') await control.fill(step.value);
    else if (step.kind === 'check') await control.check();
    else if (step.kind === 'select') await control.selectOption({ index: step.index });
    else if (step.kind === 'visible') await control.waitFor();
    else throw new Error('Unknown step ' + step.kind);
  }
}

async function screenshotCase(browser, origin, test) {
  const opened = await openCase(browser, origin, test);
  try {
    const { page, errors, external } = opened;
    await perform(page, test.scenario.steps);
    await page.evaluate(async () => {
      await document.fonts.ready;
      if (typeof docLoadPreviews === 'function' && document.querySelector('[data-doc-preview], [data-dm212-comparison]')) {
        await docLoadPreviews();
      }
    });
    const options = { ...runtimeSettings.screenshot, fullPage: !test.scenario.viewportOnly, timeout: 15000 };
    let before = await page.screenshot(options);
    for (let attempt = 0; attempt < 3; attempt++) {
      const after = await page.screenshot(options);
      if (before.equals(after)) {
        assert.deepEqual(errors, [], 'Page errors');
        assert.deepEqual(external, [], 'Unexpected external requests');
        return { image: after, route: opened.route, actor: opened.actor };
      }
      before = after;
    }
    throw new Error('Screenshot changed across consecutive renders');
  } finally {
    await opened.context.close();
  }
}

async function saveImage(base, name, data) {
  const file = path.join(base, name);
  await fs.mkdir(path.dirname(file), { recursive: true });
  await fs.writeFile(file, data);
}

function comparePng(expected, actual, PNG) {
  if (expected.equals(actual)) return null;
  const a = PNG.sync.read(expected);
  const b = PNG.sync.read(actual);
  if (a.width !== b.width || a.height !== b.height) {
    return { reason: 'dimensions', expected: [a.width, a.height], actual: [b.width, b.height] };
  }
  const diff = new PNG({ width: a.width, height: a.height });
  let pixels = 0;
  for (let i = 0; i < a.data.length; i += 4) {
    const same = a.data[i] === b.data[i] && a.data[i+1] === b.data[i+1] &&
      a.data[i+2] === b.data[i+2] && a.data[i+3] === b.data[i+3];
    if (!same) pixels++;
    diff.data.set(same ? [245, 245, 245, 255] : [193, 21, 74, 255], i);
  }
  return pixels ? { reason: 'pixels', pixels, image: PNG.sync.write(diff) } : null;
}

function assertCaptureAvailable(manifest) {
  assert(
    manifest?.status !== 'captured' && !(manifest?.captured > 0),
    'Reference screenshots already exist. Use compare to review differences.',
  );
}

async function execute(command) {
  if (command === 'verify') { await verifyPreservation(); return; }
  if (command === 'plan') {
    if (process.argv.includes('--write')) {
      await fs.mkdir(screenshots, { recursive: true });
      await fs.writeFile(manifestPath, json({ ...plan, status: 'planned', captured: 0 }), { flag: 'wx' });
    } else {
      process.stdout.write(json(plan));
    }
    return;
  }
  if (!['capture', 'compare', 'behavior'].includes(command)) throw new Error('Use capture, compare, behavior, plan or verify');
  if (command === 'capture') {
    let current;
    try {
      current = JSON.parse(await fs.readFile(manifestPath));
    } catch (error) {
      if (error.code !== 'ENOENT') throw error;
    }
    assertCaptureAvailable(current);
  }
  const digest = command === 'capture' ? await verifyPreservation() : undefined;
  const manifest = command === 'compare' ? JSON.parse(await fs.readFile(manifestPath)) : undefined;
  if (manifest && manifest.status !== 'captured') throw new Error('Reference screenshots have not been captured. Run npm run capture first.');
  const suite = command === 'behavior' ? require('./behavior.cjs') : null;
  const { chromium } = require('playwright');
  const { PNG } = require('pngjs');
  let browser, server, staging;
  try {
    // Launch before binding so a browser permission failure is explicit.
    browser = await chromium.launch({ timeout: 12000 });
    server = await serve(command === 'capture' ? original : frontend);
    const environment = { playwright: require('playwright/package.json').version,
      chromium: browser.version(), platform: process.platform, arch: process.arch, osRelease: os.release() };
    if (suite) {
      const results = await suite.run({ browser, origin: server.origin, openCase });
      await fs.mkdir(path.join(reference, 'artifacts'), { recursive: true });
      await fs.writeFile(path.join(reference, 'artifacts/behavior-results.json'), json({ environment, results }));
      assert(results.every(r => r.status === 'passed'), 'One or more browser behavior checks failed');
      return;
    }
    if (manifest) {
      assert.deepEqual(environment, manifest.environment, 'Use the baseline browser and OS for exact pixel comparisons');
      assert.equal(plan.scenarioPlanSha256, manifest.scenarioPlanSha256, 'Scenario configuration differs from the reference');
      assert.deepEqual(runtimeSettings, manifest.settings, 'Capture settings differ from the reference');
      assert.deepEqual(profiles, manifest.profiles, 'Viewport profiles differ from the reference');
      assert.deepEqual(cases.map(c => c.file), manifest.screenshots.map(c => c.file), 'Scenario plan has changed');
    }
    staging = command === 'capture' ? await fs.mkdtemp(path.join(reference, '.capture-')) : null;
    const records = [];
    const errors = [];
    for (const [index, test] of cases.entries()) {
      try {
        const rendered = await screenshotCase(browser, server.origin, test);
        const { image } = rendered;
        if (command === 'capture') {
          await saveImage(staging, test.file, image);
          const metadata = PNG.sync.read(image);
          records.push({ ...plan.screenshots[index], resolvedRoute: rendered.route, actor: rendered.actor,
            width: metadata.width, height: metadata.height, sha256: sha(image) });
        } else {
          const expected = await fs.readFile(path.join(screenshots, test.file));
          assert.equal(sha(expected), manifest.screenshots[index].sha256, 'Reference PNG hash is invalid');
          const mismatch = comparePng(expected, image, PNG);
          if (mismatch) {
            const { image: diff, ...detail } = mismatch;
            const output = path.join(reference, 'artifacts/visual-diffs');
            await saveImage(output, test.file.replace(/\.png$/, '-actual.png'), image);
            if (diff) await saveImage(output, test.file.replace(/\.png$/, '-diff.png'), diff);
            errors.push({ file: test.file, ...detail });
          }
        }
      } catch (error) {
        errors.push({ file: test.file, reason: error.message });
      }
      if ((index+1) % 25 === 0 || index+1 === cases.length) console.log(command, index+1, '/', cases.length);
    }
    if (errors.length) {
      await fs.mkdir(path.join(reference, 'artifacts'), { recursive: true });
      await fs.writeFile(path.join(reference, 'artifacts', command+'-failures.json'), json(errors));
      throw new Error(errors.length + ' visual cases failed. See reference/artifacts/' + command + '-failures.json.');
    }
    if (staging) {
      for (const record of records) await saveImage(screenshots, record.file, await fs.readFile(path.join(staging, record.file)));
      await fs.writeFile(manifestPath, json({ ...plan, status: 'captured', captured: records.length,
        sourceManifestSha256: digest, environment, screenshots: records }));
    }
    console.log(command + ' passed for ' + cases.length + ' screenshots');
  } finally {
    if (server) server.close();
    if (browser) await browser.close();
    if (staging) await fs.rm(staging, { recursive: true, force: true });
  }
}

if (require.main === module) execute(process.argv[2]).catch(error => {
  console.error(error.message);
  process.exitCode = 1;
});
module.exports = { assertCaptureAvailable, comparePng, verifyPreservation };
