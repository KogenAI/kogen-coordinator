// Steps of the Intent reject-empty-check-commands. Each scenario writes its project files in a new
// temporary folder. A small Go driver, built once per run from this checkout's module, calls
// project.ParseConfig or project.LoadConfig on them and prints JSON with the error (class, reason,
// exit code, detail and lines) or the checks of the loaded Config. The checkout is never written.
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const {spawnSync} = require('node:child_process');
const {Given, When, Then, After} = require('@cucumber/cucumber');

const PREFIX = 'reject-empty-check-commands: ';
const REPO = path.resolve(__dirname, '..', '..');

const DRIVER = `package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/KogenAI/kogen-coordinator/project"
	"github.com/KogenAI/kogen-loop/sys"
)

func main() {
	mode, root := os.Args[1], os.Args[2]
	out := map[string]any{}
	var cfg *project.Config
	var err error
	switch mode {
	case "parse":
		file := root + "/" + project.ConfigPath
		text, rerr := os.ReadFile(file)
		if rerr != nil {
			panic(rerr)
		}
		cfg, err = project.ParseConfig(string(text), file)
	case "load":
		cfg, err = project.LoadConfig(root)
	default:
		panic("unknown mode " + mode)
	}
	out["config"] = cfg != nil
	if err != nil {
		e, ok := sys.AsError(err)
		if !ok {
			out["text"] = err.Error()
		} else {
			lines := e.Lines
			if lines == nil {
				lines = []string{}
			}
			out["error"] = map[string]any{"class": e.Class, "reason": e.Reason, "exit": e.Exit, "detail": e.Detail, "lines": lines}
		}
	}
	if cfg != nil {
		checks := []map[string]string{}
		for _, c := range cfg.Checks {
			checks = append(checks, map[string]string{"name": c.Name, "run": c.Run})
		}
		out["checks"] = checks
		out["setup"] = cfg.Setup
		out["fix"] = cfg.Fix
		if cfg.Acceptance != nil {
			out["acceptance_run"] = cfg.Acceptance.Run
		}
	}
	b, merr := json.Marshal(out)
	if merr != nil {
		panic(merr)
	}
	fmt.Println(string(b))
}
`;

let driverBinary;
function driver() {
  if (driverBinary) return driverBinary;
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'reject-empty-check-commands-driver-'));
  process.on('exit', () => fs.rmSync(dir, {recursive: true, force: true}));
  const source = path.join(dir, 'main.go');
  fs.writeFileSync(source, DRIVER);
  const bin = path.join(dir, 'driver');
  const r = spawnSync('go', ['build', '-o', bin, source], {cwd: REPO, encoding: 'utf8', timeout: 110000});
  assert.equal(r.status, 0, `go build ${source} in ${REPO} exited ${r.status}:\n${r.stdout}${r.stderr}`);
  driverBinary = bin;
  return bin;
}

function root(world) {
  if (!world.root) world.root = fs.mkdtempSync(path.join(os.tmpdir(), 'reject-empty-check-commands-'));
  return world.root;
}

function write(world, rel, text) {
  const file = path.join(root(world), rel);
  fs.mkdirSync(path.dirname(file), {recursive: true});
  fs.writeFileSync(file, text);
}

Given(PREFIX + 'the committed project file is:', function (text) {
  write(this, '.kogen/project.yaml', text);
});

Given(PREFIX + 'the local checks file is:', function (text) {
  write(this, '.kogen/local/checks.yaml', text);
});

function run(world, mode) {
  const r = spawnSync(driver(), [mode, root(world)], {encoding: 'utf8', timeout: 60000});
  assert.equal(r.status, 0, `driver ${mode} exited ${r.status}: ${r.stdout}${r.stderr}`);
  world.result = JSON.parse(r.stdout);
  world.resultText = JSON.stringify(world.result);
}

When(PREFIX + 'ParseConfig runs on the committed project file', function () {
  run(this, 'parse');
});

When(PREFIX + 'LoadConfig runs on the root', function () {
  run(this, 'load');
});

Then(PREFIX + 'the error is {string} with exit code {int}', function (code, exit) {
  const e = this.result.error;
  assert.ok(e, `no error: ${this.resultText}`);
  assert.equal(`${e.class}/${e.reason}`, code, this.resultText);
  assert.equal(e.exit, exit, this.resultText);
});

Then(PREFIX + 'no Config is returned', function () {
  assert.equal(this.result.config, false, this.resultText);
});

Then(PREFIX + 'the error detail is the committed project file', function () {
  assert.equal(this.result.error.detail, path.join(this.root, '.kogen', 'project.yaml'), this.resultText);
});

Then(PREFIX + 'the error detail is the local checks file', function () {
  assert.equal(this.result.error.detail, path.join(this.root, '.kogen', 'local', 'checks.yaml'), this.resultText);
});

Then(PREFIX + 'the error has exactly one problem line, on line {int} or line {int}', function (a, b) {
  const lines = this.result.error.lines;
  assert.equal(lines.length, 1, this.resultText);
  assert.ok(lines[0].startsWith(`line ${a}: `) || lines[0].startsWith(`line ${b}: `), `want line ${a} or ${b}: ${this.resultText}`);
});

Then(PREFIX + 'the load succeeds with these checks in order:', function (table) {
  assert.equal(this.result.error, undefined, this.resultText);
  assert.equal(this.result.config, true, this.resultText);
  assert.deepEqual(this.result.checks, table.hashes().map((r) => ({name: r.name, run: r.run})), this.resultText);
});

Then(PREFIX + 'the load succeeds with no checks', function () {
  assert.equal(this.result.error, undefined, this.resultText);
  assert.equal(this.result.config, true, this.resultText);
  assert.deepEqual(this.result.checks, [], this.resultText);
});

Then(PREFIX + 'the load succeeds keeping the empty setup, fix and acceptance commands', function () {
  assert.equal(this.result.error, undefined, this.resultText);
  assert.equal(this.result.config, true, this.resultText);
  assert.deepEqual(this.result.setup, [''], this.resultText);
  assert.deepEqual(this.result.fix, [''], this.resultText);
  assert.equal(this.result.acceptance_run, '', this.resultText);
});

After(function () {
  if (this.root) fs.rmSync(this.root, {recursive: true, force: true});
});
