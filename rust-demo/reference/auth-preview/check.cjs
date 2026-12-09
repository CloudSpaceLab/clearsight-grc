'use strict';

const assert = require('node:assert/strict');
const path = require('node:path');
const { pathToFileURL } = require('node:url');
const { chromium } = require('../node_modules/playwright');

async function check() {
  const browser = await chromium.launch();
  const url = pathToFileURL(path.join(__dirname, 'index.html')).href;
  const sizes = [[320, 640], [390, 844], [768, 1024], [1024, 768], [1440, 900]];
  const headings = [
    'Sign in', 'Forgot password', 'Reset password',
    'Change password', 'Session expired', 'Access denied',
  ];

  try {
    for (const [width, height] of sizes) {
      const page = await browser.newPage({ viewport: { width, height } });
      try {
        await page.goto(url);
        const requests = [];
        page.on('request', request => requests.push(request.url()));
        for (const mode of ['light', 'dark']) {
          if (mode === 'dark') await page.getByRole('button', { name: 'Dark theme' }).click();
          const appliedTheme = await page.locator('html').getAttribute('data-theme');
          assert.equal(appliedTheme ?? 'light', mode);
          for (const heading of headings) {
            await page.getByRole('navigation', { name: 'Preview states' })
              .getByRole('link', { name: heading, exact: true }).click();
            const title = page.getByRole('heading', { level: 1, name: heading, exact: true });
            await title.waitFor({ state: 'visible' });
            assert.equal(await page.getByRole('heading', { level: 1 }).count(), 1);
            const overflow = await page.evaluate(() =>
              document.documentElement.scrollWidth > window.innerWidth,
            );
            assert.equal(overflow, false, `${heading} at ${width}px (${mode})`);
          }
        }

        await page.getByRole('navigation', { name: 'Preview states' })
          .getByRole('link', { name: 'Forgot password', exact: true }).click();
        const email = page.getByLabel('Work email');
        await email.fill('example@example.invalid');
        await page.getByRole('button', { name: 'Request reset link' }).click();
        await page.getByRole('status').filter({ hasText: 'If an eligible account matches' })
          .waitFor({ state: 'visible' });
        assert.deepEqual(requests, []);
      } finally {
        await page.close();
      }
    }
  } finally {
    await browser.close();
  }
  console.log('Six account screen previews checked in both themes at five viewport sizes.');
}

check().catch(error => {
  console.error(error);
  process.exitCode = 1;
});
