'use strict';
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const {spawnSync} = require('node:child_process');
const {Given, When, Then, After} = require('@cucumber/cucumber');
const {observe} = require('./reject-dangling-local-configuration-links__support/observer');
const PREFIX = 'reject-dangling-local-configuration-links: ';
const REPO = path.resolve(__dirname, '../..');
const LIMIT = {timeout: 120000};
let binary;
let binaryDir;

function run(command, args, options = {}) {
  const r = spawnSync(command, args, {encoding: 'utf8', timeout: 110000, ...options});
  assert.equal(r.status, 0, `${command} ${args.join(' ')}: status ${r.status}, ${r.error || ''}\n${r.stdout}${r.stderr}`);
  return r.stdout;
}
function driver() {
  if (!binary) {
    binaryDir = fs.mkdtempSync(path.join(os.tmpdir(), 'dangling-local-driver-'));
    binary = path.join(binaryDir, 'driver');
    run('go', ['build', '-o', binary, './features/steps/reject-dangling-local-configuration-links__driver'], {cwd: REPO});
    process.on('exit', () => fs.rmSync(binaryDir, {recursive: true, force: true}));
  }
  return binary;
}
function fixture(world) {
  assert.ok(world.rejectDanglingLocalConfigurationLinks, 'repository fixture is missing');
  return world.rejectDanglingLocalConfigurationLinks;
}
function write(fx, rel, text) {
  const file = path.join(fx.root, rel);
  fs.mkdirSync(path.dirname(file), {recursive: true});
  fs.writeFileSync(file, text + '\n');
}

Given(PREFIX + 'a repository with project configuration:', function (text) {
  const root = fs.mkdtempSync(path.join(os.tmpdir(), 'dangling-local-repo-'));
  const env = {...process.env};
  for (const key of Object.keys(env)) if (key.startsWith('GIT_')) delete env[key];
  Object.assign(env, {GIT_CONFIG_NOSYSTEM: '1', GIT_CONFIG_GLOBAL: '/dev/null', GIT_TERMINAL_PROMPT: '0'});
  const fx = {root, env};
  this.rejectDanglingLocalConfigurationLinks = fx;
  run('git', ['init', '-q'], {cwd: root, env});
  write(fx, '.kogen/project.yaml', text);
  fs.mkdirSync(path.join(root, '.kogen/local'), {recursive: true});
});
Given(PREFIX + 'the team models file contains:', function (text) {
  write(fixture(this), '.kogen/models.yaml', text);
});
Given(PREFIX + 'the configuration files are committed with no local override entries', function () {
  const fx = fixture(this);
  run('git', ['add', '.kogen/project.yaml', '.kogen/models.yaml'], {cwd: fx.root, env: fx.env});
  run('git', ['-c', 'user.name=Fixture', '-c', 'user.email=fixture@example.invalid', '-c', 'core.hooksPath=/dev/null', '-c', 'commit.gpgsign=false', 'commit', '-qm', 'Fixture'], {cwd: fx.root, env: fx.env});
  for (const rel of ['.kogen/local/models.yaml', '.kogen/local/checks.yaml']) {
    assert.throws(() => fs.lstatSync(path.join(fx.root, rel)), {code: 'ENOENT'});
  }
});
Given(PREFIX + '{string} is a symlink to a nonexistent file', function (rel) {
  const fx = fixture(this);
  const target = path.join(fx.root, 'missing-target');
  assert.equal(fs.existsSync(target), false);
  fs.symlinkSync(target, path.join(fx.root, rel));
  assert.equal(fs.lstatSync(path.join(fx.root, rel)).isSymbolicLink(), true);
});
When(PREFIX + '{word} loads the repository', LIMIT, function (loader) {
  const fx = fixture(this);
  fx.loader = loader;
  fx.result = JSON.parse(run(driver(), [loader, fx.root], {cwd: REPO, env: fx.env}));
});
Then(PREFIX + 'loading fails with {string}, exit {int}, naming {string} and returns no configuration', function (code, exit, rel) {
  observe(fixture(this).result, {error: {code, exit, path: rel}});
});
Then(PREFIX + 'loading succeeds with these committed models:', function (text) {
  const fx = fixture(this);
  observe(fx.result, {models: JSON.parse(text)});
});
Then(PREFIX + 'the committed checks remain:', function (text) {
  const fx = fixture(this);
  observe(fx.result, {models: fx.result.models, checks: JSON.parse(text)});
});
After(function () {
  const fx = this.rejectDanglingLocalConfigurationLinks;
  if (fx) fs.rmSync(fx.root, {recursive: true, force: true});
});
