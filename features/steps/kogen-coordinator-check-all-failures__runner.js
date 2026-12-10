const assert = require('node:assert/strict');
const { spawnSync } = require('node:child_process');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { Given, When, Then, After } = require('@cucumber/cucumber');

const repoRoot = process.cwd();
const listFile = 'commands.txt';

After(function () {
  if (this.checkRunnerDir) fs.rmSync(this.checkRunnerDir, { recursive: true, force: true });
});

function isFile(rel) {
  try {
    return fs.statSync(path.join(repoRoot, rel)).isFile();
  } catch (e) {
    return false;
  }
}

// make -n prints the recipe without running any command of it. The runner is the first
// scripts/ path that is a file; the list is the next existing file path given beside it.
function discoverWiring() {
  const dry = spawnSync('make', ['-n', 'check'], { cwd: repoRoot, encoding: 'utf8', timeout: 30000 });
  const tokens = (dry.stdout || '').split(/\s+/).map((t) => t.replace(/^["']+|["';]+$/g, '').replace(/^\.\//, ''));
  const runner = tokens.find((t) => t.startsWith('scripts/') && isFile(t));
  const list = runner ? tokens.find((t) => t !== runner && t.startsWith('scripts/') && isFile(t)) : undefined;
  return { dry, runner, list };
}

Given('kogen-coordinator-check-all-failures: a command list file with the lines:', function (text) {
  this.checkRunnerDir = fs.mkdtempSync(path.join(os.tmpdir(), 'check-all-failures-'));
  fs.writeFileSync(path.join(this.checkRunnerDir, listFile), text + '\n');
});

When('kogen-coordinator-check-all-failures: the runner is run on the command list', { timeout: 60000 }, function () {
  // The runner the Makefile calls is copied into the temporary directory and run there.
  // No runner yet is not a fixture error: the run is recorded as failed and the Then steps report it.
  const { dry, runner } = discoverWiring();
  if (!runner) {
    this.checkRunnerResult = { status: null, stdout: '', stderr: '' };
    this.checkRunnerDescription = `make -n check names no script under scripts/ that exists:\n${dry.stdout}\n${dry.stderr}`;
    return;
  }
  const target = path.join(this.checkRunnerDir, runner);
  fs.mkdirSync(path.dirname(target), { recursive: true });
  fs.copyFileSync(path.join(repoRoot, runner), target);
  const result = spawnSync('sh', [runner, listFile], {
    cwd: this.checkRunnerDir,
    encoding: 'utf8',
    timeout: 30000,
  });
  this.checkRunnerResult = result;
  this.checkRunnerDescription = `sh ${runner} ${listFile} (status ${result.status}, error ${result.error || 'none'})\nstdout:\n${result.stdout}\nstderr:\n${result.stderr}`;
});

function splitOutput(world) {
  const lines = world.checkRunnerResult.stdout.split('\n');
  if (lines[lines.length - 1] === '') lines.pop();
  const headers = lines.reduce((acc, line, i) => (line === 'check summary:' ? acc.concat(i) : acc), []);
  assert.equal(headers.length, 1, `expected exactly one "check summary:" line, found ${headers.length}\n${world.checkRunnerDescription}`);
  return { above: lines.slice(0, headers[0]), summary: lines.slice(headers[0] + 1) };
}

Then('kogen-coordinator-check-all-failures: the runner exits with status 0', function () {
  assert.equal(this.checkRunnerResult.status, 0, this.checkRunnerDescription);
});

Then('kogen-coordinator-check-all-failures: the runner exits with a non-zero status', function () {
  assert.ok(this.checkRunnerResult.status !== 0 && this.checkRunnerResult.status !== null, this.checkRunnerDescription);
});

Then('kogen-coordinator-check-all-failures: the summary lists exactly:', function (text) {
  const { summary } = splitOutput(this);
  assert.deepEqual(summary, text.split('\n'), `summary lines differ\n${this.checkRunnerDescription}`);
});

Then('kogen-coordinator-check-all-failures: the output above the summary contains these lines in order:', function (text) {
  const { above } = splitOutput(this);
  const want = text.split('\n');
  const found = above.some((_, i) => want.every((line, j) => above[i + j] === line));
  assert.ok(found, `lines not found as one block above the summary:\n${text}\n${this.checkRunnerDescription}`);
});

Then('kogen-coordinator-check-all-failures: the file {string} exists in the temporary directory', function (name) {
  assert.ok(fs.existsSync(path.join(this.checkRunnerDir, name)), `${name} was not created, so the later command did not run\n${this.checkRunnerDescription}`);
});

Then('kogen-coordinator-check-all-failures: make check hands these commands to the runner in order:', { timeout: 60000 }, function (text) {
  const { dry, runner, list } = discoverWiring();
  assert.equal(dry.status, 0, `make -n check: status ${dry.status}\n${dry.stdout}\n${dry.stderr}`);
  assert.ok(runner, `make -n check names no existing script under scripts/:\n${dry.stdout}`);
  assert.ok(list, `make -n check passes no existing command-list file under scripts/ to ${runner}:\n${dry.stdout}`);
  const actual = fs.readFileSync(path.join(repoRoot, list), 'utf8').split('\n').filter((l) => l !== '');
  assert.deepEqual(actual, text.split('\n'), `${list} lines differ`);
});
