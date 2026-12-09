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
    buildDir = fs.mkdtempSync(path.join(os.tmpdir(), 'detect-python-mypy-'));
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

When('detect-python-mypy-check: Detect receives:', { timeout: 120000 }, function (text) {
  JSON.parse(text); // a broken fixture fails here, not as product red
  const result = spawnSync(detectBinary(), [], { input: text, encoding: 'utf8', timeout: 10000, env: process.env });
  assert.equal(result.status, 0, `Detect binary: ${result.error || ''}\n${result.stdout}\n${result.stderr}`);
  const parsed = JSON.parse(result.stdout);
  this.detectedChecks = parsed.Checks === null || parsed.Checks === undefined ? [] : parsed.Checks;
  this.detectedProtect = parsed.Protect === null || parsed.Protect === undefined ? [] : parsed.Protect;
});

Then('detect-python-mypy-check: Check names are exactly:', function (text) {
  const want = JSON.parse(text); // the expectation itself must be valid JSON
  const got = this.detectedChecks.map((c) => c.Name);
  assert.deepStrictEqual(got, want, `Checks ${JSON.stringify(got)}, want ${JSON.stringify(want)}`);
});

Then('detect-python-mypy-check: Check {string} runs {string}', function (name, run) {
  const found = this.detectedChecks.filter((c) => c.Name === name);
  assert.equal(found.length, 1, `check ${name} appears ${found.length} times in ${JSON.stringify(this.detectedChecks)}`);
  assert.equal(found[0].Run, run, `check ${name} runs ${JSON.stringify(found[0].Run)}, want ${JSON.stringify(run)}`);
});

Then('detect-python-mypy-check: Check {string} is listed after {string}', function (name, earlier) {
  const names = this.detectedChecks.map((c) => c.Name);
  const at = names.indexOf(name);
  const before = names.indexOf(earlier);
  assert.notEqual(at, -1, `check ${name} missing from ${JSON.stringify(names)}`);
  assert.notEqual(before, -1, `check ${earlier} missing from ${JSON.stringify(names)}`);
  assert.ok(at > before, `check ${name} at ${at} is not after ${earlier} at ${before} in ${JSON.stringify(names)}`);
});

Then('detect-python-mypy-check: Protect includes {string}', function (name) {
  assert.ok(this.detectedProtect.includes(name), `Protect ${JSON.stringify(this.detectedProtect)} lacks ${JSON.stringify(name)}`);
});

Then('detect-python-mypy-check: Protect is exactly:', function (text) {
  const want = JSON.parse(text); // the expectation itself must be valid JSON
  assert.deepStrictEqual(this.detectedProtect, want, `Protect ${JSON.stringify(this.detectedProtect)}, want ${JSON.stringify(want)}`);
});
