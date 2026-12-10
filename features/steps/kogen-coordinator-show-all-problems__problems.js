const assert = require('node:assert/strict');
const fs = require('node:fs');
const {execFileSync, spawnSync} = require('node:child_process');
const {Given, Then} = require('@cucumber/cucumber');

const driver = './features/steps/kogen-coordinator-show-all-problems__driver/main.go';

function runDriver(mode, text) {
  const output = execFileSync('go', ['run', driver, mode], {
    encoding: 'utf8', input: text, timeout: 100000,
  });
  return JSON.parse(output);
}

// configuredChecks reads each `- name: X` / `run: '<command>'` pair of .kogen/project.yaml.
function configuredChecks() {
  const yaml = fs.readFileSync('.kogen/project.yaml', 'utf8');
  const checks = {};
  for (const m of yaml.matchAll(/- name: (\S+)\n\s+run: '((?:[^']|'')*)'/g)) {
    checks[m[1]] = m[2].replaceAll("''", "'");
  }
  return checks;
}

function runCheck(name, command) {
  const result = spawnSync('sh', ['-c', command], {encoding: 'utf8', timeout: 110000});
  assert.equal(result.status, 0,
    `configured check ${name} (${command}) exited ${result.status}, signal ${result.signal}:\n${result.stdout}${result.stderr}`);
}

Given('kogen-coordinator-show-all-problems: the loader reads this acceptance.feature', {timeout: 110000}, function (text) {
  this.problemsResult = runDriver('load', text);
});

Then('kogen-coordinator-show-all-problems: the loader reports exactly these lines', function (expected) {
  assert.deepStrictEqual(this.problemsResult, {lines: JSON.parse(expected)});
});

Given('kogen-coordinator-show-all-problems: ParseGherkin reads this feature', {timeout: 110000}, function (text) {
  this.problemsResult = runDriver('parse', text);
});

Then('kogen-coordinator-show-all-problems: the parsed scenarios are', function (expected) {
  assert.deepStrictEqual(this.problemsResult, {scenarios: JSON.parse(expected)});
});

Then('kogen-coordinator-show-all-problems: the configured {word} check passes', {timeout: 115000}, function (name) {
  const command = configuredChecks()[name];
  assert.ok(command, `.kogen/project.yaml has no check named ${name}`);
  runCheck(name, command);
});

Then('kogen-coordinator-show-all-problems: the configured go-test check passes for the project and contract packages', {timeout: 115000}, function () {
  const command = configuredChecks()['go-test'];
  assert.ok(command && command.includes('./...'), '.kogen/project.yaml has no go-test check running ./...');
  runCheck('go-test', command.replace('./...', './project ./contract'));
});
