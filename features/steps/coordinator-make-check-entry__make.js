// Steps of the Intent coordinator-make-check-entry. They run the repository's Makefile with GNU make.
// The commands the Makefile would run are observed through `make -n check`, and the stop-at-first-failure
// behaviour through a scratch directory that holds a copy of the Makefile and stub `gofmt` and `go`
// programs on PATH, which record their calls in a log file. The checkout itself is never written.
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const {spawnSync, execFileSync} = require('node:child_process');
const {Given, When, Then, After} = require('@cucumber/cucumber');

const PREFIX = 'coordinator-make-check-entry: ';
const REPO = path.resolve(__dirname, '..', '..');
const scratchDirs = [];

function cleanEnv(extra) {
  const env = {...process.env, LC_ALL: 'C', ...extra};
  for (const k of ['MAKEFLAGS', 'MFLAGS', 'MAKELEVEL', 'MAKEOVERRIDES', 'GOFLAGS']) delete env[k];
  return env;
}

function runMake(cwd, args, env) {
  const r = spawnSync('make', args, {cwd, env: cleanEnv(env), encoding: 'utf8', timeout: 60000});
  return {status: r.status, signal: r.signal, error: r.error ? String(r.error) : '', stdout: r.stdout || '', stderr: r.stderr || ''};
}

function copyMakefile(dir) {
  const src = path.join(REPO, 'Makefile');
  if (fs.existsSync(src)) fs.copyFileSync(src, path.join(dir, 'Makefile'));
}

function scratch() {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'make-check-entry-'));
  scratchDirs.push(dir);
  return dir;
}

function describe(r) {
  return `make exit ${r.status} signal ${r.signal} ${r.error}\nstdout:\n${r.stdout}\nstderr:\n${r.stderr}`;
}

function makeNCheck(r, expectedLines, where) {
  assert.equal(r.status, 0, `make -n check ${where} should exit 0: ${describe(r)}`);
  assert.equal(r.stdout.trimEnd(), expectedLines.join('\n'), `make -n check ${where} should print exactly the check commands in order: ${describe(r)}`);
}

function projectChecks() {
  const text = fs.readFileSync(path.join(REPO, '.kogen', 'project.yaml'), 'utf8');
  const runs = [];
  for (const line of text.split('\n')) {
    const m = /^ {6}run: '(.*)'$/.exec(line);
    if (m) runs.push(m[1].replace(/''/g, "'"));
  }
  return runs;
}

After(function () {
  while (scratchDirs.length) fs.rmSync(scratchDirs.pop(), {recursive: true, force: true});
});

When(PREFIX + 'make -n check is run at the repository root', function () {
  this.makeResult = runMake(REPO, ['-n', 'check']);
});

When(PREFIX + 'make -n check is run in a scratch copy of the Makefile where a file named check also exists', function () {
  const dir = scratch();
  copyMakefile(dir);
  fs.writeFileSync(path.join(dir, 'check'), 'a file that must not make the target up to date\n');
  this.makeResult = runMake(dir, ['-n', 'check']);
});

Then(PREFIX + 'it prints exactly these commands in this order:', function (docString) {
  makeNCheck(this.makeResult, docString.split('\n'), 'run');
});

Given(PREFIX + 'a scratch directory with stub gofmt and go programs that record their calls', function () {
  const dir = scratch();
  const bin = path.join(dir, 'bin');
  fs.mkdirSync(bin);
  const log = path.join(dir, 'calls.log');
  fs.writeFileSync(path.join(bin, 'gofmt'), '#!/bin/sh\necho "gofmt $*" >> "$STUB_LOG"\nif [ "$STUB_FAIL" = gofmt ]; then echo bad.go; fi\nexit 0\n', {mode: 0o755});
  fs.writeFileSync(path.join(bin, 'go'), '#!/bin/sh\necho "go $* GOFLAGS=$GOFLAGS" >> "$STUB_LOG"\nif [ "$STUB_FAIL" = "go $1" ]; then exit 1; fi\nexit 0\n', {mode: 0o755});
  this.scratch = {dir, bin, log};
});

When(PREFIX + 'make check is run in a scratch copy of the Makefile where {string} fails', function (failing) {
  const {dir, bin, log} = this.scratch;
  copyMakefile(dir);
  fs.writeFileSync(log, '');
  this.makeResult = runMake(dir, ['check'], {PATH: bin + path.delimiter + process.env.PATH, STUB_LOG: log, STUB_FAIL: failing});
});

Then(PREFIX + 'make exits non-zero and the stub programs recorded exactly these calls:', function (docString) {
  const r = this.makeResult;
  assert.equal(r.error, '', `make could not run: ${describe(r)}`);
  assert.equal(r.signal, null, `make was killed: ${describe(r)}`);
  assert.notEqual(r.status, 0, `make check should exit non-zero when a command fails: ${describe(r)}`);
  assert.equal(fs.readFileSync(this.scratch.log, 'utf8').trimEnd(), docString, `recorded calls of the stub programs; ${describe(r)}`);
});

Then(PREFIX + 'the project configuration file is byte for byte as at the base commit', function () {
  const base = execFileSync('git', ['-C', REPO, 'show', 'HEAD:.kogen/project.yaml'], {maxBuffer: 1 << 20});
  const now = fs.readFileSync(path.join(REPO, '.kogen', 'project.yaml'));
  assert.ok(base.equals(now), '.kogen/project.yaml differs from HEAD:.kogen/project.yaml');
});

Then(PREFIX + 'the commands make -n check prints are the check commands listed in the project configuration file', function () {
  const expected = projectChecks();
  assert.equal(expected.length, 4, `expected 4 check commands in .kogen/project.yaml, found ${JSON.stringify(expected)}`);
  makeNCheck(runMake(REPO, ['-n', 'check']), expected, 'at the repository root');
});

Then(PREFIX + 'README.md has a paragraph that tells the reader to run make check before finishing a change', function () {
  const paragraphs = fs.readFileSync(path.join(REPO, 'README.md'), 'utf8').split(/\n[ \t]*\n/);
  const found = paragraphs.some((p) => p.includes('make check') && /before/i.test(p) && /change/i.test(p));
  assert.ok(found, 'no README.md paragraph mentions make check together with "before" and "change"');
});
