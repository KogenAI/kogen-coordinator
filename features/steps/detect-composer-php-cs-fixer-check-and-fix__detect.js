const assert = require('node:assert/strict');
const { spawnSync } = require('node:child_process');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { When, Then, AfterAll } = require('@cucumber/cucumber');

// The existing probe calls the exported project.Detect and writes its result as JSON.
const probe = './features/steps/bundler_detect_probe';
let buildDir;
let binary;

function detectBinary() {
  if (!binary) {
    buildDir = fs.mkdtempSync(path.join(os.tmpdir(), 'detect-composer-php-cs-fixer-'));
    const out = path.join(buildDir, 'detect');
    const build = spawnSync('go', ['build', '-o', out, probe], { encoding: 'utf8', timeout: 100000, env: process.env });
    assert.equal(build.status, 0, `go build ${probe}: ${build.error || ''}\n${build.stdout}\n${build.stderr}`);
    binary = out;
  }
  return binary;
}

AfterAll(function () {
  if (buildDir) fs.rmSync(buildDir, { recursive: true, force: true });
});

When('detect-composer-php-cs-fixer-check-and-fix: Detect receives:', { timeout: 120000 }, function (text) {
  JSON.parse(text); // a broken fixture fails here, not as product red
  const result = spawnSync(detectBinary(), [], { input: text, encoding: 'utf8', timeout: 10000, env: process.env });
  assert.equal(result.status, 0, `Detect binary: ${result.error || ''}\n${result.stdout}\n${result.stderr}`);
  const parsed = JSON.parse(result.stdout);
  this.detectedFix = parsed.Fix === null || parsed.Fix === undefined ? [] : parsed.Fix;
  this.detectedChecks = parsed.Checks === null || parsed.Checks === undefined ? [] : parsed.Checks;
  this.detectedProtect = parsed.Protect === null || parsed.Protect === undefined ? [] : parsed.Protect;
});

Then('detect-composer-php-cs-fixer-check-and-fix: Check names are exactly:', function (text) {
  const want = JSON.parse(text); // the expectation itself must be valid JSON
  const got = this.detectedChecks.map((c) => c.Name);
  assert.deepStrictEqual(got, want, `Checks ${JSON.stringify(got)}, want ${JSON.stringify(want)}`);
});

Then('detect-composer-php-cs-fixer-check-and-fix: Fix is exactly:', function (text) {
  const want = JSON.parse(text); // the expectation itself must be valid JSON
  assert.deepStrictEqual(this.detectedFix, want, `Fix ${JSON.stringify(this.detectedFix)}, want ${JSON.stringify(want)}`);
});

Then('detect-composer-php-cs-fixer-check-and-fix: Protect is exactly:', function (text) {
  const want = JSON.parse(text); // the expectation itself must be valid JSON
  assert.deepStrictEqual(this.detectedProtect, want, `Protect ${JSON.stringify(this.detectedProtect)}, want ${JSON.stringify(want)}`);
});

Then('detect-composer-php-cs-fixer-check-and-fix: Check {string} runs {string}', function (name, run) {
  const found = this.detectedChecks.filter((c) => c.Name === name);
  assert.equal(found.length, 1, `check ${name} appears ${found.length} times in ${JSON.stringify(this.detectedChecks)}`);
  assert.equal(found[0].Run, run, `check ${name} runs ${JSON.stringify(found[0].Run)}, want ${JSON.stringify(run)}`);
});
