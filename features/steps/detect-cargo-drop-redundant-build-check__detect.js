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
    buildDir = fs.mkdtempSync(path.join(os.tmpdir(), 'detect-cargo-build-'));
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

When('detect-cargo-drop-redundant-build-check: Detect receives:', { timeout: 120000 }, function (text) {
  JSON.parse(text); // a broken fixture fails here, not as product red
  const result = spawnSync(detectBinary(), [], { input: text, encoding: 'utf8', timeout: 10000, env: process.env });
  assert.equal(result.status, 0, `Detect binary: ${result.error || ''}\n${result.stdout}\n${result.stderr}`);
  this.cargoDetected = JSON.parse(result.stdout);
});

Then('detect-cargo-drop-redundant-build-check: the checks are exactly:', function (text) {
  const want = JSON.parse(text);
  const got = this.cargoDetected.Checks || [];
  assert.deepEqual(got, want, `Checks ${JSON.stringify(got)}, want ${JSON.stringify(want)}`);
});

Then('detect-cargo-drop-redundant-build-check: the check names are exactly:', function (text) {
  const want = JSON.parse(text);
  const got = (this.cargoDetected.Checks || []).map((c) => c.Name);
  assert.deepEqual(got, want, `Check names ${JSON.stringify(got)}, want ${JSON.stringify(want)}`);
});

Then('detect-cargo-drop-redundant-build-check: no check is named cargo-build and none runs cargo build', function () {
  const checks = this.cargoDetected.Checks || [];
  const bad = checks.filter((c) => c.Name === 'cargo-build' || /cargo build/.test(c.Run));
  assert.deepEqual(bad, [], `build checks present: ${JSON.stringify(bad)}`);
});

Then('detect-cargo-drop-redundant-build-check: the setup and fix commands are exactly:', function (text) {
  const want = JSON.parse(text);
  const got = { Setup: this.cargoDetected.Setup, Fix: this.cargoDetected.Fix };
  assert.deepEqual(got, want, `got ${JSON.stringify(got)}, want ${JSON.stringify(want)}`);
});
