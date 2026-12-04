const assert = require('node:assert/strict');
const { createHash } = require('node:crypto');
const { execFileSync, spawnSync } = require('node:child_process');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');

const slug = 'quint-spec-replay-coordinator';
const repo = path.resolve(__dirname, '../..');
const intent = '.kogen/intents/fixture/intent.md';
const feature = '.kogen/intents/fixture/acceptance.feature';
const step = 'examples/support/steps.js';
const model = '.kogen/intents/fixture/model.qnt';
const inputs = ['replay/input.txt'];
const check = 'behavior';
const approval = '.kogen/local/approvals/fixture.json';
const config = '.kogen/project.yaml';
const local = '.kogen/local/checks.yaml';
const source = 'module model {\n  var expectText: str\n  action init = expectText\' = "ready"\n  action step = expectText\' = "still ready"\n  val validText = Set("ready", "still ready").contains(expectText)\n  run firstTest = init.expect(expectText == "ready")\n  run secondTest = init.then(step).expect(expectText == "still ready")\n}\n';
const obligations = [...source.matchAll(/^  run (\w+) =/gm)].map(([, name]) => name);
const script = '#!/bin/sh\ncase "$1" in\nfirstTest) cat replay/input.txt ;;\nsecondTest) printf "still %s\\n" "$(cat replay/input.txt)" ;;\n*) exit 7 ;;\nesac\n';
const sha = bytes => createHash('sha256').update(bytes).digest('hex');
const read = (root, file) => fs.readFileSync(path.join(root, file));
function put(root, file, bytes) {
  const target = path.join(root, file);
  fs.mkdirSync(path.dirname(target), { recursive: true });
  fs.writeFileSync(target, bytes);
}
function digest(root, files) {
  return sha([...files].sort().map(p => `${p}\0${sha(read(root, p))}\n`).join(''));
}
function exec(cmd, args, opts) {
  return execFileSync(cmd, args, { encoding: 'utf8', timeout: 10000, stdio: ['ignore', 'pipe', 'pipe'], ...opts }).trim();
}
function git(root, ...args) {
  const env = Object.fromEntries(Object.entries(process.env).filter(([k]) => !k.startsWith('GIT_')));
  return exec('git', args, { cwd: root, env: { ...env, GIT_CONFIG_GLOBAL: '/dev/null', GIT_CONFIG_NOSYSTEM: '1' } });
}
function seedApproval(f, hash) {
  put(f.original, approval, JSON.stringify({ slug: 'fixture', sha256: hash,
    approver: 'Fixture <fixture@example.invalid>', approved_at: '2026-11-25T00:00:00Z', source_provenance: null }) + '\n');
}
function fixture(dir) {
  const original = path.join(dir, 'original');
  const candidate = path.join(dir, 'candidate');
  fs.mkdirSync(original);
  git(original, 'init', '-q');
  git(original, 'config', 'user.name', 'Fixture');
  git(original, 'config', 'user.email', 'fixture@example.invalid');
  git(original, 'config', 'commit.gpgsign', 'false');
  git(original, 'config', 'core.hooksPath', '/dev/null');
  put(original, '.gitignore', '.kogen/local/\n');
  put(original, config, 'version: 1\ncommands:\n  checks:\n    - name: behavior\n      run: sh replay/app.sh\n  acceptance:\n    run: sh examples/accept.sh\n    steps_dir: examples/support\n');
  put(original, intent, `# Keep fixture bytes\r\n\r\nSlug: fixture\r\nModel: ${model} invariants=validText seed=114 samples=20 steps=4\r\nAcceptance:\r\n- ${feature}\r\n- ${step}\r\n\r\n## Tests\r\n- none: fixture only\r\n\r\n## Feasibility\r\n- none\r\n`);
  put(original, feature, 'Feature: Fixture\n  Scenario: Show a result\n    Then the result is visible\n');
  put(original, step, '// existing step bytes\n');
  put(original, model, source);
  put(original, inputs[0], 'ready\n');
  put(original, 'replay/app.sh', script);
  const files = [intent, feature, step, model, config];
  const f = { original, candidate, files, legacyHash: digest(original, files), dir,
    evidence: path.join(dir, 'retained'), frozen: files.map(p => read(original, p)) };
  seedApproval(f, f.legacyHash);
  snapshot(original);
  git(dir, 'clone', '-q', '--local', original, candidate);
  return f;
}
function snapshot(root) {
  git(root, 'add', '-A');
  const tree = git(root, 'write-tree');
  git(root, '-c', 'user.name=Fixture', '-c', 'user.email=fixture@example.invalid', '-c', 'commit.gpgsign=false', '-c', 'core.hooksPath=/dev/null', 'commit', '-qm', 'Fixture snapshot');
  return tree;
}
function override(f) {
  // Same check name and candidate, different effective command.
  put(f.original, local, 'checks:\n  - name: behavior\n    run: sh ./replay/app.sh\n');
}
function legacy(f) {
  const tool = path.join(f.dir, 'legacy');
  exec('go', ['build', '-o', tool, `./features/steps/${slug}__legacy`], { cwd: repo, timeout: 75000 });
  return JSON.parse(exec(tool, [f.original, 'fixture']));
}
function findDriver(f) {
  const mains = exec('go', ['list', '-f', '{{if eq .Name "main"}}{{.ImportPath}}\t{{.Doc}}{{end}}', './contract/...'], { cwd: repo }).split('\n');
  const matching = mains.map(line => line.split('\t')).filter(([, doc]) => /quint.*replay/i.test(doc || '')).map(([name]) => name);
  if (matching.length === 0) return null;
  assert.equal(matching.length, 1, 'discovered multiple Coordinator Quint replay drivers');
  const tool = path.join(f.dir, 'interop');
  exec('go', ['build', '-o', tool, matching[0]], { cwd: repo, timeout: 48000 });
  return tool;
}
function call(f, verb, args = [], input) {
  if (!f.tool) return { stdout: '', unavailable: true };
  const result = spawnSync(f.tool, [verb, f.original, 'fixture', ...args], { cwd: repo, timeout: 18000,
    input: input === undefined ? undefined : JSON.stringify(input) + '\n', encoding: 'utf8' });
  if (result.error) throw result.error;
  return result;
}
function publish(f, outside = false) {
  f.tool = findDriver(f);
  const registered = call(f, 'publish', [], [1, inputs, obligations, [check]]);
  if (f.tool && !accepted(registered)) return registered;
  if (f.tool) {
    const [, , , , files] = JSON.parse(registered.stdout);
    [f.descriptor] = files;
  }
  if (outside) {
    put(f.dir, 'outside.txt', 'ready\n');
    const p = path.join(f.original, inputs[0]);
    fs.unlinkSync(p);
    fs.symlinkSync(path.join(f.dir, 'outside.txt'), p);
  }
  if (f.tool && !outside) f.intentHash = digest(f.original, [...f.files, f.descriptor, ...inputs]);
  return call(f, 'resolve');
}
function record(f, condition) {
  if (condition === 'a required Quint path is missing') put(f.original, model, source.split('\n').filter(l => !l.includes(`run ${obligations[1]} `)).join('\n'));
  f.result = f.resolved || publish(f);
  if (!f.tool || !accepted(f.result)) return;
  seedApproval(f, f.intentHash);
  fs.cpSync(path.join(f.original, '.kogen'), path.join(f.candidate, '.kogen'), { recursive: true, filter: p => path.basename(p) !== 'local' });
  put(f.candidate, 'replay/app.sh', condition === 'the candidate returns a wrong result'
    ? script.replace('still %s', 'wrong %s') : script + '# candidate bytes\n');
  f.tree = snapshot(f.candidate);
  f.result = call(f, 'record', [f.candidate, f.tree, f.evidence]);
}
function resume(f) {
  if (!f.tool || !accepted(f.result)) return f.result;
  return call(f, 'resume', [f.candidate, f.tree, f.evidence]);
}
function drift(f, subject) {
  if (!f.tool || !accepted(f.result)) return;
  if (subject === 'Intent') {
    put(f.original, intent, Buffer.concat([read(f.original, intent), Buffer.from('\r\n')]));
    f.intentHash = digest(f.original, [...f.files, f.descriptor, ...inputs]);
  } else if (subject === 'candidate') {
    put(f.candidate, 'replay/app.sh', script + '# different candidate bytes\n');
    f.tree = snapshot(f.candidate);
  } else if (subject === 'evidence') {
    fs.rmSync(f.evidence, { recursive: true });
  } else if (subject === check) {
    override(f);
  } else {
    throw new Error(`unknown fixture drift ${subject}`);
  }
}
function accepted(result) {
  return result.status === 0 && JSON.parse(result.stdout)[0] === 'accepted';
}
function observed(actual, expected) {
  assert.ok(!actual.unavailable, 'no Coordinator native Quint replay driver was discovered in the contract suite');
  assert.equal(actual.signal ?? null, null, actual.stderr);
  assert.equal(actual.status, 0, actual.stderr);
  assert.deepEqual(JSON.parse(actual.stdout), expected, actual.stderr);
}
function legacyExpected(f, name) {
  return [f.files, f.legacyHash, f.legacyHash, [{ Name: name, Run: 'sh ./replay/app.sh' }]];
}
function observeLegacy(f, name, actual) {
  assert.deepEqual(actual, legacyExpected(f, name));
  assert.deepEqual(f.files.map(p => read(f.original, p)), f.frozen);
}

function controls() {
  // Exercise the real baseline and the same observer used by all portable protocol assertions.
  // Wire controls are synthetic observations, not live production or qualification records.
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), `${slug}-observer-`));
  const mode = process.argv[2];
  const bad = mode === 'bad';
  try {
    const f = fixture(dir);
    if (mode === 'quint') {
      const node = process.env.KOGEN_NODE || process.execPath;
      const quint = process.env.KOGEN_QUINT;
      assert.ok(quint, 'KOGEN_QUINT must name the installed Quint CLI');
      exec(node, [quint, 'typecheck', model], { cwd: f.original });
      exec(node, [quint, 'run', model, '--backend=typescript', '--invariant=validText', '--seed=114', '--max-samples=20', '--max-steps=4'], { cwd: f.original });
      const collect = (target) => {
        fs.mkdirSync(target);
        exec(node, [quint, 'test', model, '--backend=typescript', '--seed=114', `--out-itf=${target}/{test}_{seq}.itf.json`], { cwd: f.original });
      };
      const all = path.join(dir, 'all');
      collect(all);
      for (const [name, expected] of obligations.map((p, i) => [p, i === 0 ? 'ready' : 'still ready'])) {
        const trace = JSON.parse(read(all, fs.readdirSync(all).find(file => file.startsWith(`${name}_`))));
        assert.equal(trace.states.at(-1).expectText, expected, name);
      }
      put(f.original, model, source.split('\n').filter(l => !l.includes(`run ${obligations[1]} `)).join('\n'));
      const only = path.join(dir, 'only');
      collect(only);
      assert.deepEqual(fs.readdirSync(only), ['firstTest_0.itf.json']);
      console.log('Quint emitted both paths; a model missing secondTest emitted only firstTest');
      return;
    }
    override(f);
    observeLegacy(f, check, legacy(f));
    const tree = git(f.candidate, 'write-tree');
    const expectations = [
      ['accepted', f.legacyHash, '', '', f.files],
      ['refused', '', '', inputs[0], []],
      ['accepted', f.legacyHash, tree, '', obligations.map(p => [p, check])],
      ['refused', f.legacyHash, tree, obligations[1], [check]],
      ['refused', f.legacyHash, tree, 'Intent', []],
      ['refused', f.legacyHash, tree, 'candidate', []],
      ['refused', f.legacyHash, tree, check, []],
      ['refused', f.legacyHash, tree, 'evidence', []],
    ];
    const corrupt = [
      x => { x[4].pop(); }, x => { x[3] = 'replay/another.txt'; },
      x => { x[2] = 'other tree'; }, x => { x[0] = 'accepted'; },
      x => { x[1] = 'other intent'; }, x => { x[2] = 'other tree'; },
      x => { x[3] = 'other check'; },
      x => { x[0] = 'accepted'; },
    ];
    let rejected = 0;
    expectations.forEach((want, i) => {
      const sample = JSON.parse(JSON.stringify(want));
      if (bad) corrupt[i](sample);
      try {
        observed({ status: 0, stdout: JSON.stringify(sample) }, want);
      } catch (e) {
        if (!(e instanceof assert.AssertionError)) throw e;
        rejected++;
      }
    });
    assert.equal(rejected, bad ? expectations.length : 0);
    assert.equal(exec('sh', ['replay/app.sh', 'secondTest'], { cwd: f.candidate }), 'still ready');
    console.log(bad ? 'wrong observations rejected' : 'matching observations accepted');
    process.exitCode = rejected === 0 ? 0 : 1;
  } finally {
    fs.rmSync(dir, { recursive: true, force: true });
  }
}

if (require.main === module) {
  controls();
} else {
  const { Given, When, Then, After } = require('@cucumber/cucumber');
  After({ tags: '@quint-spec-replay-coordinator' }, function () {
    if (this.quintDir) fs.rmSync(this.quintDir, { recursive: true, force: true });
  });
  const long = { timeout: 115000 };
  Given(`${slug}: a disposable project with a frozen Intent and steps outside the default layout`, long, function () {
    this.quintDir = fs.mkdtempSync(path.join(os.tmpdir(), `${slug}-`));
    this.fixture = fixture(this.quintDir);
  });
  When(`${slug}: the existing check command is overridden locally`, long, function () {
    override(this.fixture);
    this.actual = legacy(this.fixture);
  });
  Then(`${slug}: the original Intent files and approval digest still match and the effective check is {string}`, function (name) {
    observeLegacy(this.fixture, name, this.actual);
  });
  When(`${slug}: the versioned spec is published and resolved for the Intent`, long, function () {
    this.actual = publish(this.fixture);
    this.fixture.resolved = this.actual;
  });
  Then(`${slug}: the exact Intent and registered files are accepted`, function () {
    const f = this.fixture;
    observed(this.actual, ['accepted', f.intentHash, '', '', [...f.files, f.descriptor, ...inputs].sort()]);
    assert.deepEqual(f.files.map(p => read(f.original, p)), f.frozen);
  });
  When(`${slug}: an approval is seeded for that Intent and evidence is produced on the candidate`, long, function () {
    record(this.fixture);
  });
  Then(`${slug}: the exact candidate has accepted real replay for both declared paths under {string}`, function (checkName) {
    const f = this.fixture;
    observed(f.result, ['accepted', f.intentHash, f.tree, '', obligations.map(p => [p, checkName])]);
  });
  When(`${slug}: another process resumes the saved evidence`, long, function () {
    this.actual = resume(this.fixture);
  });
  Then(`${slug}: the exact Intent and candidate are accepted on resume`, function () {
    const f = this.fixture;
    observed(this.actual, ['accepted', f.intentHash, f.tree, '', obligations.map(p => [p, check])]);
  });
  When(`${slug}: the versioned spec is published and resolved with a registered input replaced by an outside link`, long, function () {
    this.actual = publish(this.fixture, true);
  });
  Then(`${slug}: the spec is refused at {string}`, function (file) {
    observed(this.actual, ['refused', '', '', file, []]);
  });
  When(`${slug}: {string} is present when the versioned spec is published and evidence is produced`, long, function (condition) {
    record(this.fixture, condition);
  });
  Then(`${slug}: the candidate is refused for the second declared path under {string}`, function (checkName) {
    const f = this.fixture;
    observed(f.result, ['refused', f.intentHash, f.tree, obligations[1], [checkName]]);
  });
  When(`${slug}: model and replay evidence for an approved Intent is saved and {string} changes`, long, function (subject) {
    record(this.fixture);
    drift(this.fixture, subject);
    this.actual = resume(this.fixture);
  });
  Then(`${slug}: a fresh resume refuses evidence for the changed {string}`, function (subject) {
    const f = this.fixture;
    observed(this.actual, ['refused', f.intentHash, f.tree, subject, []]);
  });
}
