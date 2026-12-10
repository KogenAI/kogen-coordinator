'use strict';
const assert = require('node:assert/strict');

// Compare public loader results only; the OS-specific error wording is not contractual.
function observe(result, expected) {
  let actual;
  let wanted;
  if (expected.error) {
    actual = {
      returned: result.returned,
      code: result.error && result.error.code,
      exit: result.error && result.error.exit,
      namesPath: Boolean(result.error && result.error.detail.includes(expected.error.path)),
    };
    wanted = {returned: false, code: expected.error.code, exit: expected.error.exit, namesPath: true};
  } else {
    actual = {returned: result.returned, error: result.error, models: result.models};
    wanted = {returned: true, error: null, models: expected.models};
    if (Object.hasOwn(expected, 'checks')) {
      actual.checks = result.checks;
      wanted.checks = expected.checks;
    }
  }
  assert.deepEqual(actual, wanted, `loader result: ${JSON.stringify(result)}`);
}
module.exports = {observe};

// Final-byte controls use real loader output retained by Shape, not invented runner text.
if (require.main === module) {
  const fixtures = JSON.parse(require('node:fs').readFileSync(process.argv[2], 'utf8'));
  const mode = process.argv[3];
  if (mode === 'good') {
    for (const item of fixtures.good) observe(item.result, item.expected);
    console.log('observer accepted good loader results');
  } else if (mode === 'bad') {
    for (const item of fixtures.bad) {
      let rejected = false;
      try { observe(item.result, item.expected); } catch (error) {
        if (!(error instanceof assert.AssertionError)) throw error;
        rejected = true;
      }
      if (!rejected) {
        console.log('observer accepted a bad loader result');
        process.exit(0);
      }
    }
    console.log('observer rejected all bad loader results');
    process.exit(1);
  } else {
    throw new Error('expected good or bad control mode');
  }
}
