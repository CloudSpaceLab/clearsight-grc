'use strict';

const assert = require('node:assert/strict');
const { PNG } = require('pngjs');
const { createRuntime } = require('../../frontend/tests/runtime_harness');
const { scenarios } = require('./cases.cjs');
const { prepareExpression, fixedTime } = require('./fixtures.cjs');
const { assertCaptureAvailable, comparePng } = require('./run.cjs');

async function preflight() {
  const fixtures = new Map(scenarios.filter(s => s.fixture).map(s => [s.fixture, s]));
  for (const scenario of fixtures.values()) {
    const h = createRuntime();
    h.context.baselineDate = fixedTime;
    h.run(`const RealDate=Date;
      Date=class extends RealDate {
        constructor(...args){super(...(args.length?args:[baselineDate]));}
        static now(){return +new RealDate(baselineDate);}
      };`);
    h.navigate('my-workspace');
    const setup = await h.run(prepareExpression(scenario.fixture, scenario.actor));
    if (setup.recipientHtml) {
      assert.match(setup.recipientHtml, /Describe the accountable service process/);
      assert.match(setup.recipientHtml, /response-form/);
    } else {
      assert.equal(setup.route.split('?')[0], scenario.route.split('?')[0], scenario.fixture);
      h.run('S.governance.actorId='+JSON.stringify(setup.actor || scenario.actor));
      assert.match(h.navigate(setup.route), /<h1[^>]*>[^<]+/, scenario.fixture);
      assert.equal(h.run('!!current.blocked'), false, scenario.fixture);
    }
  }

  function image(width, pigment) {
    const png = new PNG({ width, height: 1 });
    for (let i = 0; i < width; i++) png.data.set([pigment, 12, 9, 255], i*4);
    return PNG.sync.write(png);
  }
  assert.equal(comparePng(image(1, 0), image(1, 0), PNG), null);
  assert.equal(comparePng(image(1, 0), image(1, 1), PNG).pixels, 1);
  assert.equal(comparePng(image(1, 0), image(2, 0), PNG).reason, 'dimensions');
  assert.doesNotThrow(() => assertCaptureAvailable({ status: 'blocked', captured: 0 }));
  assert.throws(() => assertCaptureAvailable({ status: 'captured', captured: 766 }), /already exist/);
  assert.throws(() => assertCaptureAvailable({ status: 'blocked', captured: 1 }), /already exist/);
  console.log(fixtures.size+' source fixtures, three pixel-comparison checks and three capture guard checks passed. Browser acceptance is separate.');
}
preflight().catch(error => { console.error(error); process.exitCode=1; });
