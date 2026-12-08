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
    buildDir = fs.mkdtempSync(path.join(os.tmpdir(), 'detect-npm-dup-'));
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

When('detect-npm-drop-duplicate-script-body-check: Detect receives:', { timeout: 120000 }, function (text) {
  const input = JSON.parse(text); // a broken fixture fails here, not as product red
  JSON.parse(input.Files['package.json']);
  const result = spawnSync(detectBinary(), [], { input: text, encoding: 'utf8', timeout: 10000, env: process.env });
  assert.equal(result.status, 0, `Detect binary: ${result.error || ''}\n${result.stdout}\n${result.stderr}`);
  this.npmDetected = JSON.parse(result.stdout);
});

Then('detect-npm-drop-duplicate-script-body-check: the checks are exactly:', function (text) {
  const want = JSON.parse(text);
  const got = this.npmDetected.Checks || [];
  assert.deepEqual(got, want, `Checks ${JSON.stringify(got)}, want ${JSON.stringify(want)}`);
});

Then('detect-npm-drop-duplicate-script-body-check: no check is named {string}', function (name) {
  const got = (this.npmDetected.Checks || []).filter((c) => c.Name === name);
  assert.deepEqual(got, [], `check named ${name} present: ${JSON.stringify(got)}`);
});
