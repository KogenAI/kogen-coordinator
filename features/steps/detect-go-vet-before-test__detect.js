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
    buildDir = fs.mkdtempSync(path.join(os.tmpdir(), 'detect-go-vet-'));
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

When('detect-go-vet-before-test: Detect receives:', { timeout: 120000 }, function (text) {
  JSON.parse(text); // a broken fixture fails here, not as product red
  const result = spawnSync(detectBinary(), [], { input: text, encoding: 'utf8', timeout: 10000, env: process.env });
  assert.equal(result.status, 0, `Detect binary: ${result.error || ''}\n${result.stdout}\n${result.stderr}`);
  const parsed = JSON.parse(result.stdout);
  this.goVetChecks = parsed.Checks === null || parsed.Checks === undefined ? [] : parsed.Checks;
});

Then('detect-go-vet-before-test: the check names are exactly:', function (text) {
  const want = JSON.parse(text); // the expectation itself must be valid JSON
  const got = this.goVetChecks.map((c) => c.Name);
  assert.deepStrictEqual(got, want, `check names ${JSON.stringify(got)}, want ${JSON.stringify(want)}`);
});

Then('detect-go-vet-before-test: the check commands are exactly:', function (text) {
  const want = JSON.parse(text);
  const got = this.goVetChecks.map((c) => c.Run);
  assert.deepStrictEqual(got, want, `check commands ${JSON.stringify(got)}, want ${JSON.stringify(want)}`);
});
