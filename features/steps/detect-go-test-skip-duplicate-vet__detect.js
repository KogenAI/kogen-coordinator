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
    buildDir = fs.mkdtempSync(path.join(os.tmpdir(), 'detect-go-test-'));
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

When('detect-go-test-skip-duplicate-vet: Detect receives:', { timeout: 120000 }, function (text) {
  JSON.parse(text); // a broken fixture fails here, not as product red
  const result = spawnSync(detectBinary(), [], { input: text, encoding: 'utf8', timeout: 10000, env: process.env });
  assert.equal(result.status, 0, `Detect binary: ${result.error || ''}\n${result.stdout}\n${result.stderr}`);
  this.detected = JSON.parse(result.stdout);
});

function list(value) {
  return value === null || value === undefined ? [] : value;
}

Then('detect-go-test-skip-duplicate-vet: the checks are exactly:', function (text) {
  const want = JSON.parse(text);
  const got = list(this.detected.Checks).map((c) => [c.Name, c.Run]);
  assert.deepStrictEqual(got, want, `checks ${JSON.stringify(got)}, want ${JSON.stringify(want)}`);
});

Then('detect-go-test-skip-duplicate-vet: the test check commands are exactly:', function (text) {
  const want = JSON.parse(text);
  const got = list(this.detected.Checks).filter((c) => c.Name.endsWith('-test')).map((c) => c.Run);
  assert.deepStrictEqual(got, want, `test check commands ${JSON.stringify(got)}, want ${JSON.stringify(want)}`);
});

Then('detect-go-test-skip-duplicate-vet: the setup commands are exactly:', function (text) {
  const want = JSON.parse(text);
  const got = list(this.detected.Setup);
  assert.deepStrictEqual(got, want, `setup ${JSON.stringify(got)}, want ${JSON.stringify(want)}`);
});

Then('detect-go-test-skip-duplicate-vet: the fix commands are exactly:', function (text) {
  const want = JSON.parse(text);
  const got = list(this.detected.Fix);
  assert.deepStrictEqual(got, want, `fix ${JSON.stringify(got)}, want ${JSON.stringify(want)}`);
});
