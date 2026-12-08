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
    buildDir = fs.mkdtempSync(path.join(os.tmpdir(), 'detect-go-build-'));
    const out = path.join(buildDir, 'detect');
    const build = spawnSync('go', ['build', '-o', out, probe], { encoding: 'utf8', timeout: 100000, env: process.env });
    assert.equal(build.status, 0, `go build ${probe}: ${build.error || ''}\n${build.stdout}\n${build.stderr}`);
    binary = out;
  }
  return binary;
}

// Go's default json.Encoder HTML-escapes &, < and >; the expectations spell them literally.
function unescapeHTML(text) {
  return text.replace(/\\u0026/g, '&').replace(/\\u003c/g, '<').replace(/\\u003e/g, '>');
}

AfterAll(function () {
  if (buildDir) fs.rmSync(buildDir, { recursive: true, force: true });
});

When('detect-go-drop-redundant-build-check: Detect receives:', { timeout: 120000 }, function (text) {
  JSON.parse(text); // a broken fixture fails here, not as product red
  const result = spawnSync(detectBinary(), [], { input: text, encoding: 'utf8', timeout: 10000, env: process.env });
  assert.equal(result.status, 0, `Detect binary: ${result.error || ''}\n${result.stdout}\n${result.stderr}`);
  this.goDetectOutput = result.stdout;
});

Then('detect-go-drop-redundant-build-check: Detect writes exactly:', function (text) {
  JSON.parse(text); // the expectation itself must be valid JSON
  assert.equal(unescapeHTML(this.goDetectOutput), text + '\n', 'Detect output bytes differ from the expected JSON');
});

Then('detect-go-drop-redundant-build-check: the setup commands are exactly:', function (text) {
  const want = JSON.parse(text);
  const got = JSON.parse(this.goDetectOutput).Setup;
  assert.deepEqual(got, want, `Setup ${JSON.stringify(got)}, want ${JSON.stringify(want)}`);
});

Then('detect-go-drop-redundant-build-check: no check name ends in build and no check runs go build', function () {
  const checks = JSON.parse(this.goDetectOutput).Checks || [];
  const bad = checks.filter((c) => c.Name.endsWith('build') || /go build/.test(c.Run));
  assert.deepEqual(bad, [], `build checks present: ${JSON.stringify(bad)}`);
});
