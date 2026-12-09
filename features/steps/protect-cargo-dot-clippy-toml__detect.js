const assert = require('node:assert/strict');
const { spawnSync } = require('node:child_process');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { Given, When, Then, AfterAll } = require('@cucumber/cucumber');

// The driver calls the exported project.Detect and writes its result as JSON.
const driver = './features/steps/protect-cargo-dot-clippy-toml__driver';
let buildDir;
let binary;

function detectBinary() {
  if (!binary) {
    buildDir = fs.mkdtempSync(path.join(os.tmpdir(), 'protect-clippy-'));
    const out = path.join(buildDir, 'detect');
    const build = spawnSync('go', ['build', '-o', out, driver], { encoding: 'utf8', timeout: 100000, env: process.env });
    assert.equal(build.status, 0, `go build ${driver}: ${build.error || ''}\n${build.stdout}\n${build.stderr}`);
    binary = out;
  }
  return binary;
}

AfterAll(function () {
  if (buildDir) fs.rmSync(buildDir, { recursive: true, force: true });
});

function list(text) {
  return text === '' ? [] : text.split(',');
}

Given('protect-cargo-dot-clippy-toml: a project whose committed root tracks {string}', function (tracked) {
  const names = list(tracked);
  assert.ok(names.includes('Cargo.toml'), 'the fixture must track Cargo.toml');
  this.protectInput = { Files: { 'Cargo.toml': '[package]\nname = "demo"\n' }, Tracked: names };
});

When('protect-cargo-dot-clippy-toml: Detect runs', { timeout: 120000 }, function () {
  const result = spawnSync(detectBinary(), [], { input: JSON.stringify(this.protectInput), encoding: 'utf8', timeout: 10000, env: process.env });
  assert.equal(result.status, 0, `Detect binary: ${result.error || ''}\n${result.stdout}\n${result.stderr}`);
  this.protectResult = JSON.parse(result.stdout);
});

function protectedPaths(world) {
  return world.protectResult.Protect || [];
}

Then('protect-cargo-dot-clippy-toml: the protected paths contain {string}', function (name) {
  assert.ok(protectedPaths(this).includes(name), `${name} is not in the protected paths ${JSON.stringify(protectedPaths(this))}`);
});

Then('protect-cargo-dot-clippy-toml: the protected paths do not contain {string}', function (name) {
  assert.ok(!protectedPaths(this).includes(name), `${name} is unexpectedly in the protected paths ${JSON.stringify(protectedPaths(this))}`);
});

Then('protect-cargo-dot-clippy-toml: the protected paths are empty', function () {
  assert.deepEqual(protectedPaths(this), []);
});

Then('protect-cargo-dot-clippy-toml: the check names are exactly {string}', function (names) {
  assert.deepEqual((this.protectResult.Checks || []).map((c) => c.Name), list(names));
});

Then('protect-cargo-dot-clippy-toml: the fix commands are exactly {string}', function (commands) {
  assert.deepEqual(this.protectResult.Fix || [], list(commands));
});
