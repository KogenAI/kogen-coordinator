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
    buildDir = fs.mkdtempSync(path.join(os.tmpdir(), 'protect-maven-ext-'));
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

When('protect-maven-dot-mvn-extensions-xml: Detect receives:', { timeout: 120000 }, function (text) {
  JSON.parse(text); // a broken fixture fails here, not as product red
  const result = spawnSync(detectBinary(), [], { input: text, encoding: 'utf8', timeout: 10000, env: process.env });
  assert.equal(result.status, 0, `Detect binary: ${result.error || ''}\n${result.stdout}\n${result.stderr}`);
  this.protectMavenExtDetected = JSON.parse(result.stdout);
});

Then('protect-maven-dot-mvn-extensions-xml: Check names are exactly:', function (text) {
  const want = JSON.parse(text);
  const got = (this.protectMavenExtDetected.Checks || []).map((c) => c.Name);
  assert.deepEqual(got, want, `check names ${JSON.stringify(got)}, want ${JSON.stringify(want)}`);
});

Then('protect-maven-dot-mvn-extensions-xml: Check commands are exactly:', function (text) {
  const want = JSON.parse(text);
  const got = (this.protectMavenExtDetected.Checks || []).map((c) => c.Run);
  assert.deepEqual(got, want, `check commands ${JSON.stringify(got)}, want ${JSON.stringify(want)}`);
});

Then('protect-maven-dot-mvn-extensions-xml: Protect is exactly:', function (text) {
  const want = JSON.parse(text);
  const got = this.protectMavenExtDetected.Protect || []; // Go encodes an empty list as null
  assert.deepEqual(got, want, `Protect ${JSON.stringify(got)}, want ${JSON.stringify(want)}`);
});
