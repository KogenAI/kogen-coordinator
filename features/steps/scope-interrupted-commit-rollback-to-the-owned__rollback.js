const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { spawnSync } = require('node:child_process');

const PREFIX = 'scope-interrupted-commit-rollback-to-the-owned: ';
const SOURCE = 'features/steps/scope-interrupted-commit-rollback-to-the-owned__driver/main.go';
let buildDir;

function environment() {
  return Object.fromEntries(Object.entries(process.env).filter(([key]) => !key.startsWith('GIT_')));
}

function binary() {
  if (!buildDir) {
    buildDir = fs.mkdtempSync(path.join(os.tmpdir(), 'owned-rollback-driver-'));
    const result = spawnSync('go', ['build', '-o', path.join(buildDir, 'driver'), SOURCE], {
      encoding: 'utf8', env: environment(), timeout: 100000,
    });
    assert.equal(result.status, 0, `building rollback driver: ${result.error || ''}\n${result.stdout}${result.stderr}`);
  }
  return path.join(buildDir, 'driver');
}

function cleanup() {
  if (buildDir) fs.rmSync(buildDir, { recursive: true, force: true });
  buildDir = undefined;
}

function invoke(mode) {
  const result = spawnSync(binary(), [mode], {
    encoding: 'utf8', env: environment(), timeout: 40000,
  });
  assert.equal(result.status, 0, `rollback driver ${mode}: ${result.error || ''}\n${result.stdout}${result.stderr}`);
  return JSON.parse(result.stdout);
}

function checkCommon(r, edit) {
  assert.match(r.start, /^[0-9a-f]{40,64}$/, `${r.case}: missing starting commit`);
  assert.match(r.other, /^[0-9a-f]{40,64}$/, `${r.case}: missing competing commit`);
  assert.notEqual(r.other, r.start, `${r.case}: competing commit equals starting commit`);
  assert.equal(r.interrupted, true, `${r.case}: Commit did not return an interruption`);
  assert.equal(r.returned, '', `${r.case}: Commit returned a successful commit id`);
  assert.equal(r.message_removed, true, `${r.case}: message file was left behind`);
  assert.equal(r.worktree, edit, `${r.case}: verified edit was lost`);
  if (r.case === 'before landing') {
    assert.equal(r.landed, '', 'before landing: the operation unexpectedly landed a commit');
  } else {
    assert.match(r.landed, /^[0-9a-f]{40,64}$/, `${r.case}: no operation-owned commit landed`);
    assert.notEqual(r.landed, r.start, `${r.case}: owned commit equals start`);
    assert.notEqual(r.landed, r.other, `${r.case}: operation-owned and competing commits are indistinguishable`);
  }
}

function checkConcurrent(reports, cases, edit) {
  assert.deepEqual(reports.map(r => r.case), cases, 'not every requested concurrency schedule ran exactly once');
  for (const r of reports) {
    checkCommon(r, edit);
    assert.equal(r.head, r.other, `${r.case}: interrupted cleanup rewound the independent ref update`);
    if (r.case === 'during restore') assert.equal(r.injected, true, 'the competing update at the restoration boundary did not run');
  }
}

function checkOwned(reports, edit) {
  assert.equal(reports.length, 1, 'owned: expected exactly one commit operation');
  const r = reports[0];
  assert.equal(r.case, 'owned');
  checkCommon(r, edit);
  assert.equal(r.head, r.start, 'owned: interrupted cleanup left its owned commit on HEAD');
}

// Final-byte observer controls: real Git produces both known-good final refs
// and known-bad final refs independently of the unimplemented feature. Each
// validator runs separately so one failure cannot mask the other validator.
if (require.main === module) {
  try {
    const kind = process.argv[2];
    assert.ok(kind === 'good' || kind === 'bad', 'supply good or bad');
    const reports = invoke(`observer-${kind}`);
    let rejected = false;
    for (const [name, validate] of [
      ['concurrent', () => checkConcurrent(reports.slice(0, 3), ['before landing', 'after landing', 'during restore'], 'verified edit\n')],
      ['owned', () => checkOwned(reports.slice(3), 'verified edit\n')],
    ]) {
      try { validate(); console.log(`${name}: accepted`); }
      catch (error) {
        if (!(error instanceof assert.AssertionError)) throw error;
        rejected = true;
        console.log(`${name}: rejected`);
      }
    }
    process.exitCode = rejected ? 1 : 0;
  } catch (error) {
    console.log(`observer error: ${error.message}`);
    process.exitCode = 2;
  } finally { cleanup(); }
} else {
  const { Given, When, Then, AfterAll } = require('@cucumber/cucumber');
  AfterAll(cleanup);

  Given(PREFIX + 'the real Git rollback driver is available', { timeout: 110000 }, function () {
    binary();
  });

  When(PREFIX + 'the commit is interrupted with independent ref updates at these boundaries:', { timeout: 110000 }, function (table) {
    this.ownedRollbackReports = table.raw().flatMap(([kind]) => invoke(kind));
  });

  Then(PREFIX + 'each independent ref value survives and the verified edit remains:', function (text) {
    checkConcurrent(this.ownedRollbackReports, ['before landing', 'after landing', 'during restore'], text + '\n');
  });

  When(PREFIX + 'the commit is interrupted after its own commit lands without another ref update', { timeout: 50000 }, function () {
    this.ownedRollbackReports = invoke('owned');
  });

  Then(PREFIX + 'HEAD is restored to the starting commit and the verified edit remains:', function (text) {
    checkOwned(this.ownedRollbackReports, text + '\n');
  });

  When(PREFIX + 'the configured check {string} runs {string}', { timeout: 115000 }, function (name, command) {
    const config = fs.readFileSync('.kogen/project.yaml', 'utf8');
    const entries = [...config.matchAll(/- name: ([^\n]+)\n\s+run: '([^\n]*)'/g)];
    const entry = entries.find(match => match[1] === name);
    assert.ok(entry, `configured check ${name} is missing`);
    assert.equal(entry[2].replace(/''/g, "'"), command, `configured check ${name} changed`);
    this.ownedRollbackChecks ||= [];
    const result = spawnSync('/bin/sh', ['-c', command], {
      encoding: 'utf8', env: environment(), timeout: 110000, maxBuffer: 8 << 20,
    });
    this.ownedRollbackChecks.push({ name, command, status: result.status, output: `${result.stdout}${result.stderr}`, error: result.error });
  });

  Then(PREFIX + 'these configured checks pass:', function (table) {
    const results = this.ownedRollbackChecks;
    assert.deepEqual(results.map(r => r.name), table.raw().map(([name]) => name), 'configured checks did not all run exactly once');
    for (const r of results) assert.equal(r.status, 0, `${r.name}: ${r.command}: ${r.error || ''}\n${r.output}`);
  });
}
