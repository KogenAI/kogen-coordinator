// Steps of roll-back-owned-commits-when-verification-errors: git.Repo.Commit on a real repository
// whose Git queries fail after the commit landed, through a Go driver built from the repository root.
// Each run is a repository with one baseline commit (README.md "readme\n"), the test identity
// Fixture <fixture@example.invalid>, commit.gpgsign=false, no global or system configuration, a hooks
// directory of its own (core.hooksPath) with a post-commit hook that creates the file "armed", and a
// "foreign" commit on top of the baseline made without moving HEAD. The candidate edits README.md and
// adds app.txt. A wrapper named git, first on the PATH the driver gives Commit, passes everything
// through to the real git until "armed" exists, i.e. until the commit landed. From then on it fails
// one query with the message "injected query failure: <query>" (status 1), optionally moves HEAD to the
// foreign commit with the real git first, and optionally rejects `update-ref` (the rollback) with
// "injected rollback rejection".
//
// Run directly, `node <this file> good|bad` is the observer control: the same checks on repository
// states built with plain git commands (a rolled-back, a foreign and a rejected state, with the result
// Commit would have returned). good pairs each check with its true state, bad with another state.
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { spawnSync } = require('node:child_process');

const TITLE = 'Add the app';
const SLUG = 'add-app';
const UNDO_REFLOG = 'kogen: undo the unverified commit';
// Existing tests of git.Repo.Commit and its undo: the go-test check is narrowed to them to stay within the step's time limit.
const COMMIT_TESTS = '^(TestCommitLandsTheReviewedTree|TestCommitUndoes.*|TestHookChanged.*|TestInterruptDuringPostCommitValidationUndoesTheCommit)$';
const QUERY_PATTERNS = {
  'tree': "rev-parse:--verify:*'^{tree}'",
  'parent': "rev-parse:--verify:*'^'",
  'raw commit': 'cat-file:commit:*',
  'trailers': 'log:-1:*',
};

const driverSource = `package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/KogenAI/kogen-coordinator/git"
	"github.com/KogenAI/kogen-loop/sys"
)

type request struct {
	Dir         string   \`json:"dir"\`
	Env         []string \`json:"env"\`
	Title       string   \`json:"title"\`
	Slug        string   \`json:"slug"\`
	MessageFile string   \`json:"message_file"\`
}

func main() {
	var req request
	if err := json.NewDecoder(os.Stdin).Decode(&req); err != nil {
		fmt.Fprintln(os.Stderr, "request:", err)
		os.Exit(2)
	}
	repo := git.New(req.Dir, req.Env)
	start := repo.Head()
	tree, err := repo.Tree(start, nil)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Tree:", err)
		os.Exit(1)
	}
	spec := git.CommitSpec{Tree: tree, Start: start, Title: req.Title, Slug: req.Slug, MessageFile: req.MessageFile}
	head, err := repo.Commit(sys.NewWith(req.Env, req.Dir), spec)
	out := map[string]any{"start": start, "head": head, "error": nil}
	if err != nil {
		out["error"] = err.Error()
	}
	json.NewEncoder(os.Stdout).Encode(out)
}
`;

// The process environment without Git's own variables: Go builds run with it.
function processEnv() {
  const env = {};
  for (const [k, v] of Object.entries(process.env)) if (!k.startsWith('GIT_')) env[k] = v;
  return env;
}

let driverDir = null;
function driverBinary() {
  if (driverDir) return path.join(driverDir, 'driver');
  driverDir = fs.mkdtempSync(path.join(os.tmpdir(), 'rollback-driver-'));
  const file = path.join(driverDir, 'main.go');
  fs.writeFileSync(file, driverSource);
  const res = spawnSync('go', ['build', '-o', path.join(driverDir, 'driver'), file], { cwd: process.cwd(), env: processEnv(), encoding: 'utf8', timeout: 100000 });
  assert.equal(res.status, 0, `go build of the commit driver failed (status ${res.status}, signal ${res.signal}, error ${res.error}):\n${res.stdout}${res.stderr}`);
  return path.join(driverDir, 'driver');
}

function removeDriver() {
  if (driverDir) fs.rmSync(driverDir, { recursive: true, force: true });
  driverDir = null;
}

function git(f, args) {
  const res = spawnSync('git', args, { cwd: f.repo, env: f.env, encoding: 'utf8', timeout: 60000 });
  assert.equal(res.status, 0, `git ${args.join(' ')} failed (status ${res.status}): ${res.stdout}${res.stderr}`);
  return res.stdout;
}

function write(f, rel, content) {
  fs.writeFileSync(path.join(f.repo, rel), content);
}

// newFixture is the baseline repository with the candidate edits in its working tree.
function newFixture(query) {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'rollback-'));
  const f = { query, dir, repo: path.join(dir, 'repo'), hooks: path.join(dir, 'hooks'), bin: path.join(dir, 'bin'), home: path.join(dir, 'home'), messageFile: path.join(dir, 'commit-message.txt') };
  for (const d of [f.repo, f.hooks, f.bin, f.home]) fs.mkdirSync(d);
  f.env = { ...processEnv(), HOME: f.home, XDG_CONFIG_HOME: path.join(dir, 'xdg'), GIT_CONFIG_GLOBAL: '/dev/null', GIT_CONFIG_NOSYSTEM: '1', GIT_TERMINAL_PROMPT: '0' };
  git(f, ['init', '-q']);
  git(f, ['config', 'user.name', 'Fixture']);
  git(f, ['config', 'user.email', 'fixture@example.invalid']);
  git(f, ['config', 'commit.gpgsign', 'false']);
  git(f, ['config', 'core.hooksPath', f.hooks]);
  write(f, 'README.md', 'readme\n');
  git(f, ['add', '.']);
  git(f, ['commit', '-qm', 'baseline']);
  f.start = git(f, ['rev-parse', 'HEAD']).trim();
  f.foreign = git(f, ['commit-tree', `${f.start}^{tree}`, '-p', f.start, '-m', 'foreign']).trim();
  const hook = path.join(f.hooks, 'post-commit');
  fs.writeFileSync(hook, `#!/bin/sh\ntouch '${f.dir}/armed'\n`);
  fs.chmodSync(hook, 0o755);
  write(f, 'app.txt', 'verified edit\n');
  write(f, 'README.md', 'readme\nchanged\n');
  return f;
}

// install puts the wrapper git first on the PATH of the commit.
function install(f, mode) {
  const real = spawnSync('sh', ['-c', 'command -v git'], { env: processEnv(), encoding: 'utf8' }).stdout.trim();
  assert.ok(real, 'no git on the PATH');
  const moveHead = mode === 'foreign' ? `'${real}' update-ref HEAD '${f.foreign}'\n      ` : '';
  const reject = mode === 'reject' ? `  case "$1" in update-ref) echo 'injected rollback rejection' >&2; exit 1;; esac\n` : '';
  const script = `#!/bin/sh
if [ -f '${f.dir}/armed' ]; then
  case "$1:$2:$4" in
    ${QUERY_PATTERNS[f.query]})
      ${moveHead}echo 'injected query failure: ${f.query}' >&2
      exit 1;;
  esac
${reject}fi
exec '${real}' "$@"
`;
  const file = path.join(f.bin, 'git');
  fs.writeFileSync(file, script);
  fs.chmodSync(file, 0o755);
  f.env = { ...f.env, PATH: `${f.bin}:${process.env.PATH}` };
}

function commit(f) {
  const env = Object.entries(f.env).map(([k, v]) => `${k}=${v}`);
  const req = { dir: f.repo, env, title: TITLE, slug: SLUG, message_file: f.messageFile };
  const res = spawnSync(driverBinary(), [], { input: JSON.stringify(req), env: processEnv(), encoding: 'utf8', timeout: 100000, maxBuffer: 16 << 20 });
  assert.equal(res.status, 0, `the commit driver failed (status ${res.status}, signal ${res.signal}, error ${res.error}):\n${res.stdout}${res.stderr}`);
  f.result = JSON.parse(res.stdout);
  assert.equal(f.result.start, f.start, `the driver started from ${f.result.start}, not the baseline commit ${f.start}`);
  assert.ok(fs.existsSync(path.join(f.dir, 'armed')), 'the post-commit hook did not run: no commit landed before the query failed');
}

// realGit runs the real git (never the wrapper) to observe a fixture.
function head(f) {
  return git({ ...f, env: processEnv_(f) }, ['rev-parse', 'HEAD']).trim();
}
function processEnv_(f) {
  const env = { ...f.env };
  env.PATH = process.env.PATH;
  return env;
}
function obs(f, args) {
  return git({ ...f, env: processEnv_(f) }, args);
}

// madeCommit is the commit Kogen made: the HEAD reflog entry whose only parent is the start.
function madeCommit(f) {
  const entries = obs(f, ['log', '-g', '--format=%H %P', 'HEAD']).split('\n').filter(Boolean).map(l => l.split(' '));
  const made = entries.find(([id, ...parents]) => id !== f.start && parents.length === 1 && parents[0] === f.start && id !== f.foreign);
  assert.ok(made, `[${f.query}] no commit made by Kogen on top of the start ${f.start} is in the HEAD reflog:\n${entries.map(e => e.join(' ')).join('\n')}`);
  return made[0];
}

function marker(f) {
  return `injected query failure: ${f.query}`;
}

function checkError(f) {
  const r = f.result;
  assert.equal(typeof r.error, 'string', `[${f.query}] Commit returned no error (head ${JSON.stringify(r.head)}) although the query failed`);
  assert.ok(r.error.includes(marker(f)), `[${f.query}] the error does not carry the query failure ${JSON.stringify(marker(f))}: ${JSON.stringify(r.error)}`);
  assert.equal(r.head, '', `[${f.query}] Commit returned the commit id ${r.head} with its error`);
}

function checkRolledBack(f) {
  checkError(f);
  assert.equal(head(f), f.start, `[${f.query}] HEAD is not back at the starting commit ${f.start}`);
  const reflog = obs(f, ['reflog', '-1', '--format=%gs']);
  assert.equal(reflog, `${UNDO_REFLOG}\n`, `[${f.query}] the latest HEAD reflog entry is not Kogen's undo: ${JSON.stringify(reflog)}`);
  assert.equal(obs(f, ['status', '--porcelain', '--untracked-files=all']), 'M  README.md\nA  app.txt\n', `[${f.query}] the working tree and index are not the candidate on top of the start commit`);
}

function checkForeignKept(f) {
  checkError(f);
  assert.equal(head(f), f.foreign, `[${f.query}] HEAD is not the other process's commit ${f.foreign}`);
  const reflog = obs(f, ['reflog', 'HEAD', '--format=%gs']).split('\n');
  assert.ok(!reflog.includes(UNDO_REFLOG), `[${f.query}] a rollback was applied although HEAD no longer pointed at Kogen's commit:\n${reflog.join('\n')}`);
}

function checkRejectedNamed(f) {
  const r = f.result;
  assert.equal(typeof r.error, 'string', `[${f.query}] Commit returned no error (head ${JSON.stringify(r.head)})`);
  const made = madeCommit(f);
  assert.equal(head(f), made, `[${f.query}] HEAD is not the retained commit ${made}`);
  assert.match(made, /^[0-9a-f]{40}$/, `[${f.query}] ${made} is not a full commit id`);
  assert.ok(r.error.includes(made), `[${f.query}] the error does not name the retained commit ${made}: ${JSON.stringify(r.error)}`);
  assert.ok(r.error.includes(marker(f)), `[${f.query}] the error does not carry the query failure ${JSON.stringify(marker(f))}: ${JSON.stringify(r.error)}`);
  assert.ok(r.error.includes('injected rollback rejection'), `[${f.query}] the error does not carry the rollback failure: ${JSON.stringify(r.error)}`);
  assert.equal(r.head, '', `[${f.query}] Commit returned the commit id ${r.head} with its error`);
}

// configured reads the run command of a check from .kogen/project.yaml.
function configured(name) {
  const text = fs.readFileSync(path.join(process.cwd(), '.kogen', 'project.yaml'), 'utf8');
  const m = new RegExp(`- name: ${name}\\n\\s+run: '((?:[^']|'')*)'`).exec(text);
  assert.ok(m, `no check named ${name} in .kogen/project.yaml`);
  return m[1].replace(/''/g, "'");
}

function runCheck(name, narrow) {
  let cmd = configured(name);
  if (narrow) cmd = cmd.replace('./...', () => `./git -run '${COMMIT_TESTS}'`);
  const res = spawnSync('sh', ['-c', cmd], { cwd: process.cwd(), env: process.env, encoding: 'utf8', timeout: 110000, maxBuffer: 64 << 20 });
  const tail = `${res.stdout}${res.stderr}`.split('\n').slice(-30).join('\n');
  assert.equal(res.status, 0, `check ${name} (${cmd}) failed (status ${res.status}, signal ${res.signal}, error ${res.error}):\n${tail}`);
}

// ---- observer control: node <this file> good|bad ----
function syntheticState(kind) {
  const f = newFixture('tree');
  git(f, ['add', '-A']);
  git(f, ['commit', '-qm', 'made']);
  const made = git(f, ['rev-parse', 'HEAD']).trim();
  const failure = 'git rev-parse --verify -q X^{tree} failed (status 1): injected query failure: tree';
  f.result = { start: f.start, head: '', error: failure };
  if (kind === 'rolled') git(f, ['update-ref', '-m', UNDO_REFLOG, 'HEAD', f.start, made]);
  if (kind === 'foreign') git(f, ['update-ref', 'HEAD', f.foreign]);
  if (kind === 'rejected') f.result.error = `${failure}; rolling back the commit ${made} also failed, so it is retained: git update-ref failed (status 1): injected rollback rejection`;
  return f;
}

if (require.main === module) {
  const kind = process.argv[2];
  const lines = [];
  const fixtures = [];
  const verdict = (name, fn) => {
    try {
      fn();
      lines.push(`${name}: match`);
    } catch (e) {
      if (!(e instanceof assert.AssertionError)) throw e;
      lines.push(`${name}: mismatch`);
    }
  };
  try {
    if (kind !== 'good' && kind !== 'bad') throw new Error(`unknown control ${JSON.stringify(kind)}`);
    const state = {};
    for (const k of ['rolled', 'foreign', 'rejected']) fixtures.push(state[k] = syntheticState(k));
    const good = kind === 'good';
    verdict('rolls back', () => checkRolledBack(good ? state.rolled : state.rejected));
    verdict('foreign', () => checkForeignKept(good ? state.foreign : state.rolled));
    verdict('rejected', () => checkRejectedNamed(good ? state.rejected : state.foreign));
    console.log(lines.join('\n'));
    process.exitCode = lines.every(l => l.endsWith(': match')) ? 0 : 1;
  } catch (e) {
    console.log(`error: ${e.message}`);
    process.exitCode = 2;
  } finally {
    for (const f of fixtures) fs.rmSync(f.dir, { recursive: true, force: true });
  }
} else {
  const { When, Then, After, AfterAll } = require('@cucumber/cucumber');
  const P = 'roll-back-owned-commits-when-verification-errors: ';

  After(function () {
    for (const f of this.rollbackRuns || []) fs.rmSync(f.dir, { recursive: true, force: true });
  });
  AfterAll(removeDriver);

  function runEach(world, table, mode) {
    const queries = table.raw().map(row => row[0]);
    assert.ok(queries.length > 0, 'no failing queries listed');
    world.rollbackRuns = [];
    for (const q of queries) {
      assert.ok(QUERY_PATTERNS[q], `unknown query ${JSON.stringify(q)}; known: ${Object.keys(QUERY_PATTERNS).join(', ')}`);
      const f = newFixture(q);
      world.rollbackRuns.push(f);
      install(f, mode);
      commit(f);
    }
  }

  function runs(world) {
    assert.ok(world.rollbackRuns && world.rollbackRuns.length, 'no runs: a When step must commit the candidate first');
    return world.rollbackRuns;
  }

  When(P + 'Kogen commits the candidate once for each of these queries failing after the commit landed:', { timeout: 120000 }, function (table) {
    runEach(this, table, 'plain');
  });

  When(P + 'Kogen commits the candidate once for each of these queries failing after the commit landed and another process having moved HEAD to a different commit:', { timeout: 120000 }, function (table) {
    runEach(this, table, 'foreign');
  });

  When(P + 'Kogen commits the candidate once for each of these queries failing after the commit landed and the rollback being rejected:', { timeout: 120000 }, function (table) {
    runEach(this, table, 'reject');
  });

  Then(P + 'in every run HEAD is the starting commit again and the error carries the query failure', function () {
    for (const f of runs(this)) checkRolledBack(f);
  });

  Then(P + 'in every run HEAD is still the other process\'s commit, no rollback was applied and the error carries the query failure', function () {
    for (const f of runs(this)) checkForeignKept(f);
  });

  Then(P + 'in every run the error includes the full id of the retained commit, the query failure and the rollback failure', function () {
    for (const f of runs(this)) checkRejectedNamed(f);
  });

  Then(P + 'the configured check {string} passes', { timeout: 120000 }, function (name) {
    runCheck(name, false);
  });

  Then(P + 'the configured check {string} passes for the commit tests of the git package only', { timeout: 120000 }, function (name) {
    runCheck(name, true);
  });
}
