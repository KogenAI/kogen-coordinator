package project

import (
	"encoding/json"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func checkNames(d Detected) []string {
	var out []string
	for _, c := range d.Checks {
		out = append(out, c.Name)
	}
	return out
}

func TestDetectGoModules(t *testing.T) {
	// ExUnit: SET-10: root and cli Go modules get real Go checks without protecting manifests
	for _, path := range []string{"go.mod", "cli/go.mod"} {
		d := Detect(map[string]string{path: "module example.invalid/app\n\ngo 1.27\n"}, []string{path})
		if !slices.Equal(checkNames(d), []string{"go-format", "go-vet", "go-test"}) {
			t.Errorf("%s checks %v", path, checkNames(d))
		}
		if !slices.ContainsFunc(d.Setup, func(s string) bool { return strings.Contains(s, "go mod download") }) {
			t.Errorf("%s setup %v", path, d.Setup)
		}
		if !slices.ContainsFunc(d.Checks, func(c Check) bool { return strings.Contains(c.Run, "go test -vet=off ./...") }) {
			t.Errorf("%s has no go test check", path)
		}
		if len(d.Protect) != 0 {
			t.Errorf("%s protects %v", path, d.Protect)
		}
		wantFix := "gofmt -w ."
		if path == "cli/go.mod" {
			wantFix = "(cd cli && gofmt -w .)"
		}
		if !slices.Equal(d.Fix, []string{wantFix}) {
			t.Errorf("%s fix %v, want %q", path, d.Fix, wantFix)
		}
		for _, c := range d.Checks {
			if strings.Contains(c.Run, "cd cli") && path != "cli/go.mod" {
				t.Errorf("%s: %q changes into cli", path, c.Run)
			}
			if path == "cli/go.mod" && !strings.HasPrefix(c.Run, "(cd cli && ") {
				t.Errorf("%s: %q does not run in cli", path, c.Run)
			}
		}
	}
	both := Detect(map[string]string{"go.mod": "module root", "cli/go.mod": "module cli"}, []string{"go.mod", "cli/go.mod"})
	names := checkNames(both)
	if !slices.Equal(names, []string{"go-root-format", "go-root-vet", "go-root-test", "go-cli-format", "go-cli-vet", "go-cli-test"}) {
		t.Errorf("both modules order: %v", names)
	}
	if !slices.Equal(both.Setup, []string{"go mod download", "(cd cli && go mod download)"}) {
		t.Errorf("both modules setup: %v", both.Setup)
	}
	if !slices.Equal(both.Fix, []string{"gofmt -w .", "(cd cli && gofmt -w .)"}) {
		t.Errorf("both modules fix: %v", both.Fix)
	}
	want := []Check{
		{Name: "go-format", Run: `test -z "$(gofmt -l .)"`},
		{Name: "go-vet", Run: "go vet ./..."},
		{Name: "go-test", Run: "go test -vet=off ./..."},
	}
	if got := Detect(map[string]string{"go.mod": "m"}, []string{"go.mod"}).Checks; !slices.Equal(got, want) {
		t.Errorf("root checks %v", got)
	}
}

func TestDetectGoNeedsTrackedManifest(t *testing.T) {
	if d := Detect(map[string]string{"go.mod": "module x"}, nil); len(d.Checks) != 0 || len(d.Setup) != 0 || len(d.Fix) != 0 {
		t.Errorf("an untracked go.mod was detected: %+v", d)
	}
	if d := Detect(nil, []string{"go.mod"}); len(d.Checks) != 0 || len(d.Fix) != 0 {
		t.Errorf("a go.mod without text was detected: %+v", d)
	}
	d := Detect(map[string]string{"cli/go.mod": "m", "go.mod": "m"}, []string{"go.mod"})
	if !slices.Equal(checkNames(d), []string{"go-format", "go-vet", "go-test"}) {
		t.Errorf("only the tracked module counts: %v", checkNames(d))
	}
	if !slices.Equal(d.Fix, []string{"gofmt -w ."}) {
		t.Errorf("only the tracked module is fixed: %v", d.Fix)
	}
}

func TestDetectMixWithFormatterAndCredo(t *testing.T) {
	// ExUnit: SET-10: a Mix project with a formatter and credo gets setup, fixer, checks and protect
	mix := `defp deps, do: [{:credo, "~> 1.7", only: :test}]`
	d := Detect(map[string]string{"mix.exs": mix}, []string{"mix.exs", ".formatter.exs", ".credo.exs", "lib/a.ex"})
	if !slices.Equal(d.Setup, []string{"mix deps.get"}) || !slices.Equal(d.Fix, []string{"mix format"}) {
		t.Errorf("setup/fix %v %v", d.Setup, d.Fix)
	}
	if !slices.Equal(checkNames(d), []string{"format", "compile", "test", "credo"}) {
		t.Errorf("checks %v", checkNames(d))
	}
	if !slices.Equal(d.Protect, []string{".formatter.exs", ".credo.exs"}) || d.Runner != "" {
		t.Errorf("protect/runner %v %q", d.Protect, d.Runner)
	}
	if d.Checks[0].Run != "mix format --check-formatted" || d.Checks[3].Run != "mix credo --strict" {
		t.Errorf("commands %v", d.Checks)
	}
	d = Detect(map[string]string{"mix.exs": mix}, []string{"mix.exs", "test/test_helper.exs", ".formatter.exs", ".credo.exs", "test/a_test.exs"})
	if !slices.Equal(d.Protect, []string{".formatter.exs", ".credo.exs", "test/test_helper.exs"}) {
		t.Errorf("protect order %v", d.Protect)
	}
	// credo without .credo.exs protects only the formatter settings; no formatter, no fixer.
	d = Detect(map[string]string{"mix.exs": mix}, []string{"mix.exs"})
	if len(d.Protect) != 0 || len(d.Fix) != 0 || !slices.Equal(checkNames(d), []string{"compile", "test", "credo"}) {
		t.Errorf("credo only: %+v", d)
	}
}

func TestDetectMixWithoutFormatterOrCredo(t *testing.T) {
	// ExUnit: SET-10: a Mix project without .formatter.exs or credo gets compile and test only
	d := Detect(map[string]string{"mix.exs": "defmodule A.MixProject do end"}, []string{"mix.exs"})
	if len(d.Fix) != 0 {
		t.Errorf("fix %v", d.Fix)
	}
	want := []Check{{Name: "compile", Run: "mix compile --warnings-as-errors"}, {Name: "test", Run: "mix test"}}
	if !slices.Equal(d.Checks, want) || len(d.Protect) != 0 {
		t.Errorf("got %+v", d)
	}
	for _, tc := range []struct {
		name    string
		tracked []string
		helper  bool
		protect []string
	}{
		{"tracked root helper", []string{"mix.exs", "test/test_helper.exs", "test/a_test.exs"}, false, []string{"test/test_helper.exs"}},
		{"untracked root helper", []string{"mix.exs", "lib/a.ex"}, true, nil},
		{"nested helper", []string{"mix.exs", "apps/web/test/test_helper.exs"}, false, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			files := map[string]string{"mix.exs": "defmodule A.MixProject do end"}
			if tc.helper {
				files["test/test_helper.exs"] = "ExUnit.start()"
			}
			d := Detect(files, tc.tracked)
			if !slices.Equal(d.Protect, tc.protect) {
				t.Errorf("protect %v, want %v", d.Protect, tc.protect)
			}
			if !slices.Equal(d.Checks, want) || !slices.Equal(d.Setup, []string{"mix deps.get"}) || len(d.Fix) != 0 {
				t.Errorf("commands changed: %+v", d)
			}
		})
	}
}

func pkgJSON(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestDetectNpmScripts(t *testing.T) {
	// ExUnit: SET-10: npm scripts become checks, npm's placeholder test does not, a taken name is prefixed
	pkg := pkgJSON(t, map[string]any{"scripts": map[string]any{
		"test":  `echo "Error: no test specified" && exit 1`,
		"lint":  "eslint .",
		"build": "vite build",
	}})
	d := Detect(map[string]string{"package.json": pkg}, []string{"package.json", "package-lock.json"})
	if !slices.Equal(d.Setup, []string{"npm ci --no-audit --no-fund"}) {
		t.Errorf("setup %v", d.Setup)
	}
	if !slices.Equal(d.Checks, []Check{{Name: "lint", Run: "npm run lint"}}) {
		t.Errorf("checks %v", d.Checks)
	}
	both := Detect(map[string]string{
		"mix.exs":      "",
		"package.json": pkgJSON(t, map[string]any{"scripts": map[string]any{"test": "jest"}}),
	}, []string{"mix.exs", "package.json"})
	if !slices.Equal(checkNames(both), []string{"compile", "test", "npm-test"}) || !slices.Equal(both.Setup, []string{"mix deps.get"}) {
		t.Errorf("mix and npm: %+v", both)
	}
}

func TestDetectNpmEdgeCases(t *testing.T) {
	cases := []struct {
		name, pkg string
		want      []string
	}{
		{"all four scripts in order", pkgJSON(t, map[string]any{"scripts": map[string]any{"check": "c", "typecheck": "t", "lint": "l", "test": "x"}}), []string{"test", "lint", "typecheck", "check"}},
		{"format:check is listed last", pkgJSON(t, map[string]any{"scripts": map[string]any{"format:check": "prettier --check .", "check": "c", "typecheck": "t", "lint": "l", "test": "x"}}), []string{"test", "lint", "typecheck", "check", "format-check"}},
		{"format:check alone", pkgJSON(t, map[string]any{"scripts": map[string]any{"format:check": "prettier --check ."}}), []string{"format-check"}},
		{"format:check repeats a body after trimming", pkgJSON(t, map[string]any{"scripts": map[string]any{"lint": "eslint .", "format:check": "  eslint .\n"}}), []string{"lint"}},
		{"format:check placeholder", pkgJSON(t, map[string]any{"scripts": map[string]any{"format:check": `echo "Error: no test specified" && exit 1`}}), nil},
		{"format:check not a string", `{"scripts": {"format:check": 1}}`, nil},
		{"format script only", pkgJSON(t, map[string]any{"scripts": map[string]any{"format": "prettier --write ."}}), nil},
		{"typecheck and check share a body", pkgJSON(t, map[string]any{"scripts": map[string]any{"typecheck": "tsc --noEmit", "check": "tsc --noEmit"}}), []string{"typecheck"}},
		{"bodies equal after trimming keep the first", pkgJSON(t, map[string]any{"scripts": map[string]any{"test": "vitest run", "lint": " vitest run\n", "check": "vitest run"}}), []string{"test"}},
		{"placeholder with spaces", pkgJSON(t, map[string]any{"scripts": map[string]any{"test": `  echo "Error: no test specified" && exit 1  `}}), nil},
		{"scripts not an object", `{"scripts": "nope"}`, nil},
		{"script not a string", `{"scripts": {"test": 1, "lint": null}}`, nil},
		{"not json", "not json", nil},
		{"json array", "[1,2]", nil},
		{"empty file", "", nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			d := Detect(map[string]string{"package.json": c.pkg}, []string{"package.json"})
			if !slices.Equal(checkNames(d), c.want) {
				t.Errorf("checks %v, want %v", checkNames(d), c.want)
			}
		})
	}
}

func TestDetectCucumberRunner(t *testing.T) {
	// ExUnit: SET-10: an existing Cucumber runner and its steps folder are found
	pkg := pkgJSON(t, map[string]any{"devDependencies": map[string]any{"@cucumber/cucumber": "13.3.0"}})
	cases := []struct {
		name    string
		pkg     string
		tracked []string
		want    string
	}{
		{"step_definitions exists", pkg, []string{"package.json", "features/step_definitions/a.js"}, "features/step_definitions"},
		{"none exists", pkg, []string{"package.json"}, "features/steps"},
		{"steps wins when both exist", pkg, []string{"features/step_definitions/a.js", "features/steps/b.js"}, "features/steps"},
		{"a file is not a folder", pkg, []string{"features/steps.js"}, "features/steps"},
		{"dependencies count", pkgJSON(t, map[string]any{"dependencies": map[string]any{"@cucumber/cucumber": "1"}}), []string{"features/step_definitions/x.js"}, "features/step_definitions"},
		{"no cucumber", pkgJSON(t, map[string]any{"devDependencies": map[string]any{"jest": "1"}}), []string{"features/steps/x.js"}, ""},
		{"dependencies not objects", pkgJSON(t, map[string]any{"dependencies": "x", "devDependencies": []any{}}), nil, ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := Detect(map[string]string{"package.json": c.pkg}, c.tracked).Runner; got != c.want {
				t.Errorf("runner %q, want %q", got, c.want)
			}
		})
	}
}

func TestDetectNothing(t *testing.T) {
	d := Detect(nil, nil)
	if len(d.Setup)+len(d.Fix)+len(d.Checks)+len(d.Protect) != 0 || d.Runner != "" {
		t.Errorf("got %+v", d)
	}
}

func TestAcceptanceCommand(t *testing.T) {
	project := `"$KOGEN_NODE" node_modules/@cucumber/cucumber/bin/cucumber.js --strict --require 'features/steps/*.js' --format "message:$KOGEN_ACCEPTANCE_REPORT" "$KOGEN_ACCEPTANCE_FEATURES"`
	if got := AcceptanceCommand("features/steps", ProjectRunner); got != project {
		t.Errorf("project: %s", got)
	}
	bridge := `NODE_PATH="$KOGEN_CUCUMBER" "$KOGEN_NODE" "$KOGEN_CUCUMBER/@cucumber/cucumber/bin/cucumber.js" --strict --require 'features/steps/*.js' --format "message:$KOGEN_ACCEPTANCE_REPORT" "$KOGEN_ACCEPTANCE_FEATURES"`
	if got := AcceptanceCommand("features/steps", KogenRunner); got != bridge {
		t.Errorf("bridge: %s", got)
	}
}

func TestDetectBundler(t *testing.T) {
	rspec := Check{Name: "bundler-rspec", Run: "bundle exec rspec"}
	lint := Check{Name: "bundler-lint", Run: "bundle exec rubocop"}
	fix := []string{"bundle exec rubocop -a"}
	cases := []struct {
		name    string
		files   map[string]string
		tracked []string
		want    Detected
	}{
		{"rspec substring", map[string]string{"Gemfile": `gem "rspec-rails"`}, []string{"Gemfile", "Gemfile.lock"}, Detected{Setup: []string{"bundle install"}, Checks: []Check{rspec}}},
		{"rspec rails and rubocop order", map[string]string{"Gemfile": "rails rspec rubocop"}, []string{"Gemfile", "Gemfile.lock", "bin/rails", ".rubocop.yml", "spec/spec_helper.rb", ".rspec"}, Detected{Setup: []string{"bundle install"}, Checks: []Check{{Name: "test", Run: "bin/rails test"}, rspec, lint}, Fix: fix, Protect: []string{".rspec", "spec/spec_helper.rb", ".rubocop.yml"}}},
		{"rspec without tracked options", map[string]string{"Gemfile": "rspec rubocop", ".rspec": ""}, []string{"Gemfile", "Gemfile.lock", "spec/spec_helper.rb", ".rubocop.yml"}, Detected{Setup: []string{"bundle install"}, Checks: []Check{rspec, lint}, Fix: fix, Protect: []string{"spec/spec_helper.rb", ".rubocop.yml"}}},
		{"rspec without tracked helper", map[string]string{"Gemfile": "rspec", "spec/spec_helper.rb": ""}, []string{"Gemfile", "Gemfile.lock", ".rspec"}, Detected{Setup: []string{"bundle install"}, Checks: []Check{rspec}, Protect: []string{".rspec"}}},
		{"configs without rspec", map[string]string{"Gemfile": `gem "rails"`}, []string{"Gemfile", "Gemfile.lock", ".rspec", "spec/spec_helper.rb"}, Detected{Setup: []string{"bundle install"}}},
		{"rspec untracked gemfile", map[string]string{"Gemfile": "rspec"}, []string{"Gemfile.lock", ".rspec", "spec/spec_helper.rb"}, Detected{}},
		{"rspec untracked lock", map[string]string{"Gemfile": "rspec", "Gemfile.lock": "GEM"}, []string{"Gemfile", ".rspec", "spec/spec_helper.rb"}, Detected{}},
		{"rspec configs without gemfile text", nil, []string{"Gemfile", "Gemfile.lock", ".rspec", "spec/spec_helper.rb"}, Detected{}},
		{"rubocop", map[string]string{"Gemfile": `gem "rubocop"`}, []string{"Gemfile", "Gemfile.lock"}, Detected{Setup: []string{"bundle install"}, Checks: []Check{lint}, Fix: fix}},
		{"rubocop tracked config", map[string]string{"Gemfile": `gem "rubocop"`}, []string{"Gemfile", "Gemfile.lock", ".rubocop.yml"}, Detected{Setup: []string{"bundle install"}, Checks: []Check{lint}, Fix: fix, Protect: []string{".rubocop.yml"}}},
		{"rubocop untracked config", map[string]string{"Gemfile": `gem "rubocop"`, ".rubocop.yml": "AllCops:"}, []string{"Gemfile", "Gemfile.lock"}, Detected{Setup: []string{"bundle install"}, Checks: []Check{lint}, Fix: fix}},
		{"config without rubocop", map[string]string{"Gemfile": `gem "rails"`}, []string{"Gemfile", "Gemfile.lock", ".rubocop.yml"}, Detected{Setup: []string{"bundle install"}}},
		{"rubocop substring with rails", map[string]string{"Gemfile": `gem "rubocop-rails"`}, []string{"Gemfile", "Gemfile.lock", "bin/rails"}, Detected{Setup: []string{"bundle install"}, Checks: []Check{{Name: "test", Run: "bin/rails test"}, lint}, Fix: fix}},
		{"rubocop untracked gemfile", map[string]string{"Gemfile": "rubocop"}, []string{"Gemfile.lock", ".rubocop.yml"}, Detected{}},
		{"rubocop untracked lock", map[string]string{"Gemfile": "rubocop", "Gemfile.lock": "GEM"}, []string{"Gemfile", ".rubocop.yml"}, Detected{}},
		{"rubocop missing lock", map[string]string{"Gemfile": "rubocop"}, []string{"Gemfile", ".rubocop.yml"}, Detected{}},
		{"config with missing gemfile text", nil, []string{"Gemfile", "Gemfile.lock", ".rubocop.yml"}, Detected{}},
		{"rails", map[string]string{"Gemfile": "source 'https://rubygems.org'", "Gemfile.lock": "GEM", "bin/rails": "ruby"}, []string{"Gemfile", "Gemfile.lock", "bin/rails"}, Detected{Setup: []string{"bundle install"}, Checks: []Check{{Name: "test", Run: "bin/rails test"}}}},
		{"no rails", map[string]string{"Gemfile": ""}, []string{"Gemfile", "Gemfile.lock"}, Detected{Setup: []string{"bundle install"}}},
		{"untracked rails", map[string]string{"Gemfile": "", "bin/rails": ""}, []string{"Gemfile", "Gemfile.lock"}, Detected{Setup: []string{"bundle install"}}},
		{"missing lock", map[string]string{"Gemfile": ""}, []string{"Gemfile", "bin/rails"}, Detected{}},
		{"untracked lock", map[string]string{"Gemfile": "", "Gemfile.lock": ""}, []string{"Gemfile", "bin/rails"}, Detected{}},
		{"untracked gemfile", map[string]string{"Gemfile": "", "Gemfile.lock": ""}, []string{"Gemfile.lock", "bin/rails"}, Detected{}},
		{"missing gemfile text", nil, []string{"Gemfile", "Gemfile.lock", "bin/rails"}, Detected{}},
		{"mix", map[string]string{"mix.exs": "", "Gemfile": ""}, []string{"mix.exs", "Gemfile", "Gemfile.lock", "bin/rails"}, Detected{Setup: []string{"mix deps.get", "bundle install"}, Checks: []Check{{Name: "compile", Run: "mix compile --warnings-as-errors"}, {Name: "test", Run: "mix test"}, {Name: "bundler-test", Run: "bin/rails test"}}}},
		{"npm", map[string]string{"package.json": `{"scripts":{"test":"jest"}}`, "Gemfile": ""}, []string{"package.json", "package-lock.json", "Gemfile", "Gemfile.lock", "bin/rails"}, Detected{Setup: []string{npmCI, "bundle install"}, Checks: []Check{{Name: "test", Run: "npm run test"}, {Name: "bundler-test", Run: "bin/rails test"}}}},
		{"go", map[string]string{"go.mod": "module x", "Gemfile": ""}, []string{"go.mod", "Gemfile", "Gemfile.lock", "bin/rails"}, Detected{Fix: []string{"gofmt -w ."}, Setup: []string{"go mod download", "bundle install"}, Checks: []Check{{Name: "go-format", Run: `test -z "$(gofmt -l .)"`}, {Name: "go-vet", Run: "go vet ./..."}, {Name: "go-test", Run: "go test -vet=off ./..."}, {Name: "test", Run: "bin/rails test"}}}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := Detect(c.files, c.tracked)
			if !reflect.DeepEqual(got, c.want) {
				t.Errorf("got %+v, want %+v", got, c.want)
			}
		})
	}
}

func TestDetectCargo(t *testing.T) {
	cargoChecks := []Check{{Name: "cargo-format", Run: "cargo fmt --check"}, {Name: "cargo-test", Run: "cargo test"}}
	clippy := Check{Name: "cargo-clippy", Run: "cargo clippy --all-targets -- -D warnings"}
	cargo := map[string]string{"Cargo.toml": "[package]"}
	cases := []struct {
		name    string
		files   map[string]string
		tracked []string
		want    Detected
	}{
		{"locked", map[string]string{"Cargo.toml": "[package]", "Cargo.lock": ""}, []string{"Cargo.toml", "Cargo.lock"}, Detected{Setup: []string{"cargo fetch --locked"}, Fix: []string{"cargo fmt"}, Checks: cargoChecks}},
		{"no lock", cargo, []string{"Cargo.toml"}, Detected{Setup: []string{"cargo fetch"}, Fix: []string{"cargo fmt"}, Checks: cargoChecks}},
		{"lock only in files", map[string]string{"Cargo.toml": "", "Cargo.lock": ""}, []string{"Cargo.toml"}, Detected{Setup: []string{"cargo fetch"}, Fix: []string{"cargo fmt"}, Checks: cargoChecks}},
		{"untracked manifest", cargo, []string{"Cargo.lock", "rustfmt.toml", "clippy.toml"}, Detected{}},
		{"nothing tracked", cargo, nil, Detected{}},
		{"manifest without text", nil, []string{"Cargo.toml", "Cargo.lock"}, Detected{}},
		{"nested manifest", map[string]string{"crates/app/Cargo.toml": ""}, []string{"crates/app/Cargo.toml", "Cargo.lock"}, Detected{}},
		{"clippy.toml", cargo, []string{"Cargo.toml", "clippy.toml"}, Detected{Setup: []string{"cargo fetch"}, Fix: []string{"cargo fmt", "cargo clippy --fix --allow-dirty --allow-staged --all-targets"}, Checks: append(slices.Clone(cargoChecks), clippy), Protect: []string{"clippy.toml"}}},
		{".clippy.toml only", cargo, []string{"Cargo.toml", ".clippy.toml"}, Detected{Setup: []string{"cargo fetch"}, Fix: []string{"cargo fmt", "cargo clippy --fix --allow-dirty --allow-staged --all-targets"}, Checks: append(slices.Clone(cargoChecks), clippy), Protect: []string{".clippy.toml"}}},
		{"hidden configs", cargo, []string{"Cargo.toml", ".rustfmt.toml", ".clippy.toml"}, Detected{Setup: []string{"cargo fetch"}, Fix: []string{"cargo fmt", "cargo clippy --fix --allow-dirty --allow-staged --all-targets"}, Checks: append(slices.Clone(cargoChecks), clippy), Protect: []string{".rustfmt.toml", ".clippy.toml"}}},
		{"all configs", cargo, []string{".clippy.toml", "clippy.toml", ".rustfmt.toml", "rustfmt.toml", "Cargo.lock", "Cargo.toml"}, Detected{Setup: []string{"cargo fetch --locked"}, Fix: []string{"cargo fmt", "cargo clippy --fix --allow-dirty --allow-staged --all-targets"}, Checks: append(slices.Clone(cargoChecks), clippy), Protect: []string{"rustfmt.toml", ".rustfmt.toml", "clippy.toml", ".clippy.toml"}}},
		{"untracked configs", map[string]string{"Cargo.toml": "", "rustfmt.toml": "", "clippy.toml": "", ".clippy.toml": ""}, []string{"Cargo.toml"}, Detected{Setup: []string{"cargo fetch"}, Fix: []string{"cargo fmt"}, Checks: cargoChecks}},
		{"go", map[string]string{"go.mod": "module x", "Cargo.toml": ""}, []string{"go.mod", "Cargo.toml", "Cargo.lock"}, Detected{Setup: []string{"go mod download", "cargo fetch --locked"}, Fix: []string{"gofmt -w .", "cargo fmt"}, Checks: append([]Check{{Name: "go-format", Run: `test -z "$(gofmt -l .)"`}, {Name: "go-vet", Run: "go vet ./..."}, {Name: "go-test", Run: "go test -vet=off ./..."}}, cargoChecks...)}},
		{"mix", map[string]string{"mix.exs": "", "Cargo.toml": ""}, []string{"mix.exs", ".formatter.exs", "Cargo.toml", "rustfmt.toml"}, Detected{Setup: []string{"mix deps.get", "cargo fetch"}, Fix: []string{"mix format", "cargo fmt"}, Checks: append([]Check{{Name: "format", Run: "mix format --check-formatted"}, {Name: "compile", Run: "mix compile --warnings-as-errors"}, {Name: "test", Run: "mix test"}}, cargoChecks...), Protect: []string{".formatter.exs", "rustfmt.toml"}}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := Detect(c.files, c.tracked)
			if !reflect.DeepEqual(got, c.want) {
				t.Errorf("got %+v, want %+v", got, c.want)
			}
		})
	}
}

func TestDetectPython(t *testing.T) {
	typecheck := Check{Name: "python-typecheck", Run: "python -m mypy ."}
	test := Check{Name: "python-test", Run: "pytest"}
	lint := Check{Name: "python-lint", Run: "python -m ruff check ."}
	editable := []string{"python -m pip install -e ."}
	reqSetup := []string{"python -m pip install -r requirements.txt"}
	format := Check{Name: "python-format", Run: "python -m ruff format --check ."}
	ruffFix := []string{"python -m ruff check --fix .", "python -m ruff format ."}
	cases := []struct {
		name    string
		files   map[string]string
		tracked []string
		want    Detected
	}{
		{"mypy table after ruff", map[string]string{"pyproject.toml": "[tool.pytest]\n[tool.ruff]\n[tool.mypy]"}, []string{"pyproject.toml"}, Detected{Setup: editable, Fix: ruffFix, Checks: []Check{test, lint, format, typecheck}}},
		{"mypy subtable", map[string]string{"pyproject.toml": "[tool.mypy.overrides]"}, []string{"pyproject.toml"}, Detected{Setup: editable, Checks: []Check{typecheck}}},
		{"tracked mypy.ini", map[string]string{"requirements.txt": "requests"}, []string{"requirements.txt", "mypy.ini"}, Detected{Setup: reqSetup, Checks: []Check{typecheck}, Protect: []string{"mypy.ini"}}},
		{"tracked hidden mypy.ini after ruff", map[string]string{"requirements.txt": "requests"}, []string{"requirements.txt", ".mypy.ini", "ruff.toml"}, Detected{Setup: reqSetup, Fix: ruffFix, Checks: []Check{lint, format, typecheck}, Protect: []string{"ruff.toml", ".mypy.ini"}}},
		{"all mypy sources and protection order", map[string]string{"pyproject.toml": "[tool.mypy]"}, []string{".mypy.ini", "mypy.ini", "pytest.ini", ".ruff.toml", "ruff.toml", "pyproject.toml"}, Detected{Setup: editable, Fix: ruffFix, Checks: []Check{test, lint, format, typecheck}, Protect: []string{"ruff.toml", ".ruff.toml", "pytest.ini", "mypy.ini", ".mypy.ini"}}},
		{"mypy mention in requirements", map[string]string{"requirements.txt": "mypy\nrequests"}, []string{"requirements.txt"}, Detected{Setup: reqSetup}},
		{"mypy mention in pyproject", map[string]string{"pyproject.toml": "[project]\ndependencies = [\"mypy\"]"}, []string{"pyproject.toml"}, Detected{Setup: editable}},
		{"mypy table outside pyproject", map[string]string{"requirements.txt": "[tool.mypy]", "README.md": "[tool.mypy]"}, []string{"requirements.txt", "README.md"}, Detected{Setup: reqSetup}},
		{"untracked mypy pyproject", map[string]string{"pyproject.toml": "[tool.mypy]", "requirements.txt": "requests"}, []string{"requirements.txt"}, Detected{Setup: reqSetup}},
		{"untracked mypy configs", map[string]string{"pyproject.toml": "[project]", "mypy.ini": "[mypy]", ".mypy.ini": "[mypy]"}, []string{"pyproject.toml"}, Detected{Setup: editable}},
		{"mypy configs without python manifest", map[string]string{"mypy.ini": "[mypy]", ".mypy.ini": "[mypy]"}, []string{"mypy.ini", ".mypy.ini"}, Detected{}},
		{"pyproject with pytest", map[string]string{"pyproject.toml": "[tool.pytest.ini_options]"}, []string{"pyproject.toml"}, Detected{Setup: editable, Checks: []Check{test}}},
		{"pyproject without pytest", map[string]string{"pyproject.toml": "[project]"}, []string{"pyproject.toml"}, Detected{Setup: editable}},
		{"pytest is case-sensitive", map[string]string{"pyproject.toml": "PyTest"}, []string{"pyproject.toml"}, Detected{Setup: editable}},
		{"requirements with pytest", map[string]string{"requirements.txt": "pytest>=8\n"}, []string{"requirements.txt"}, Detected{Setup: reqSetup, Checks: []Check{test}}},
		{"tracked pytest.ini with requirements only", map[string]string{"requirements.txt": "requests"}, []string{"requirements.txt", "pytest.ini"}, Detected{Setup: reqSetup, Checks: []Check{test}, Protect: []string{"pytest.ini"}}},
		{"pytest mention and config add one check", map[string]string{"requirements.txt": "pytest"}, []string{"requirements.txt", "pytest.ini"}, Detected{Setup: reqSetup, Checks: []Check{test}, Protect: []string{"pytest.ini"}}},
		{"untracked pytest.ini ignored", map[string]string{"requirements.txt": "requests", "pytest.ini": "[pytest]"}, []string{"requirements.txt"}, Detected{Setup: reqSetup}},
		{"pytest.ini without manifest", map[string]string{"pytest.ini": "[pytest]"}, []string{"pytest.ini"}, Detected{}},
		{"requirements without pytest", map[string]string{"requirements.txt": "requests"}, []string{"requirements.txt"}, Detected{Setup: reqSetup}},
		{"requirements preferred for setup", map[string]string{"pyproject.toml": "[project]", "requirements.txt": "pytest"}, []string{"pyproject.toml", "requirements.txt"}, Detected{Setup: reqSetup, Checks: []Check{test}}},
		{"pytest in pyproject with plain requirements", map[string]string{"pyproject.toml": "pytest", "requirements.txt": "requests"}, []string{"pyproject.toml", "requirements.txt"}, Detected{Setup: reqSetup, Checks: []Check{test}}},
		{"untracked requirements ignored", map[string]string{"pyproject.toml": "[project]", "requirements.txt": "pytest"}, []string{"pyproject.toml"}, Detected{Setup: editable}},
		{"untracked pyproject text ignored", map[string]string{"pyproject.toml": "pytest [tool.ruff]", "requirements.txt": "requests"}, []string{"requirements.txt"}, Detected{Setup: reqSetup}},
		{"untracked pyproject", map[string]string{"pyproject.toml": "pytest [tool.ruff]"}, []string{"README.md", "ruff.toml"}, Detected{}},
		{"manifest without text", nil, []string{"pyproject.toml", "requirements.txt", "ruff.toml", "pytest.ini"}, Detected{}},
		{"nested manifest", map[string]string{"app/pyproject.toml": "pytest"}, []string{"app/pyproject.toml"}, Detected{}},
		{"readme only", map[string]string{"README.md": "# demo"}, []string{"README.md"}, Detected{}},
		{"tool.ruff table", map[string]string{"pyproject.toml": "[tool.pytest]\n[tool.ruff]"}, []string{"pyproject.toml"}, Detected{Setup: editable, Fix: ruffFix, Checks: []Check{test, lint, format}}},
		{"tool.ruff subtable", map[string]string{"pyproject.toml": "[tool.ruff.lint]"}, []string{"pyproject.toml"}, Detected{Setup: editable, Fix: ruffFix, Checks: []Check{lint, format}}},
		{"ruff in requirements text is not a table", map[string]string{"requirements.txt": "ruff"}, []string{"requirements.txt"}, Detected{Setup: reqSetup}},
		{"tool.ruff in requirements text does not count", map[string]string{"requirements.txt": "[tool.ruff]"}, []string{"requirements.txt"}, Detected{Setup: reqSetup}},
		{"ruff.toml", map[string]string{"pyproject.toml": "[project]"}, []string{"pyproject.toml", "ruff.toml"}, Detected{Setup: editable, Fix: ruffFix, Checks: []Check{lint, format}, Protect: []string{"ruff.toml"}}},
		{"hidden ruff.toml", map[string]string{"pyproject.toml": "[project]"}, []string{"pyproject.toml", ".ruff.toml"}, Detected{Setup: editable, Fix: ruffFix, Checks: []Check{lint, format}, Protect: []string{".ruff.toml"}}},
		{"single lint with several sources", map[string]string{"pyproject.toml": "[tool.ruff]"}, []string{"pyproject.toml", "ruff.toml", ".ruff.toml"}, Detected{Setup: editable, Fix: ruffFix, Checks: []Check{lint, format}, Protect: []string{"ruff.toml", ".ruff.toml"}}},
		{"hidden ruff.toml with requirements only", map[string]string{"requirements.txt": ""}, []string{"requirements.txt", ".ruff.toml"}, Detected{Setup: reqSetup, Fix: ruffFix, Checks: []Check{lint, format}, Protect: []string{".ruff.toml"}}},
		{"ruff.toml with requirements", map[string]string{"pyproject.toml": "[project]", "requirements.txt": "requests"}, []string{"pyproject.toml", "requirements.txt", "ruff.toml"}, Detected{Setup: reqSetup, Fix: ruffFix, Checks: []Check{lint, format}, Protect: []string{"ruff.toml"}}},
		{"pytest without ruff has no fix", map[string]string{"pyproject.toml": "[tool.pytest.ini_options]"}, []string{"pyproject.toml"}, Detected{Setup: editable, Checks: []Check{test}}},
		{"all configs in order", map[string]string{"pyproject.toml": "[project]"}, []string{"pytest.ini", ".ruff.toml", "ruff.toml", "pyproject.toml"}, Detected{Setup: editable, Fix: ruffFix, Checks: []Check{test, lint, format}, Protect: []string{"ruff.toml", ".ruff.toml", "pytest.ini"}}},
		{"tracked pytest.ini with pyproject only", map[string]string{"pyproject.toml": "[project]"}, []string{"pyproject.toml", "pytest.ini"}, Detected{Setup: editable, Checks: []Check{test}, Protect: []string{"pytest.ini"}}},
		{"untracked configs", map[string]string{"pyproject.toml": "[tool.pytest]", "ruff.toml": "", "pytest.ini": ""}, []string{"pyproject.toml"}, Detected{Setup: editable, Checks: []Check{test}}},
		{"configs without a python project", map[string]string{"ruff.toml": "", "pytest.ini": ""}, []string{"ruff.toml", ".ruff.toml", "pytest.ini"}, Detected{}},
		{"go", map[string]string{"go.mod": "module x", "pyproject.toml": "[tool.pytest]"}, []string{"go.mod", "pyproject.toml"}, Detected{Fix: []string{"gofmt -w ."}, Setup: []string{"go mod download", "python -m pip install -e ."}, Checks: []Check{{Name: "go-format", Run: `test -z "$(gofmt -l .)"`}, {Name: "go-vet", Run: "go vet ./..."}, {Name: "go-test", Run: "go test -vet=off ./..."}, test}}},
		{"cargo before python and gradle after", map[string]string{"Cargo.toml": "", "pyproject.toml": "[tool.pytest]"}, []string{"Cargo.toml", "pyproject.toml", "build.gradle", "pom.xml"}, Detected{Setup: []string{"cargo fetch", "python -m pip install -e ."}, Fix: []string{"cargo fmt"}, Checks: []Check{{Name: "cargo-format", Run: "cargo fmt --check"}, {Name: "cargo-test", Run: "cargo test"}, test, {Name: "gradle-check", Run: "gradle check --console=plain"}, {Name: "maven-verify", Run: "mvn -B -ntp verify"}}}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := Detect(c.files, c.tracked)
			if !reflect.DeepEqual(got, c.want) {
				t.Errorf("got %+v, want %+v", got, c.want)
			}
		})
	}
}

func TestDetectComposer(t *testing.T) {
	format := Check{Name: "composer-format", Run: "vendor/bin/php-cs-fixer fix --dry-run --diff"}
	fix := []string{"vendor/bin/php-cs-fixer fix"}
	fixer := `{"require-dev":{"friendsofphp/php-cs-fixer":"^3"}}`
	test := Check{Name: "composer-test", Run: "vendor/bin/phpunit"}
	pest := Check{Name: "composer-test", Run: "vendor/bin/pest"}
	stan := Check{Name: "composer-stan", Run: "vendor/bin/phpstan analyse"}
	install := []string{"composer install --no-interaction --prefer-dist"}
	update := []string{"composer update --no-interaction --prefer-dist"}
	unit := `{"require-dev":{"phpunit/phpunit":"^11"}}`
	both := `{"require-dev":{"phpunit/phpunit":"^11","phpstan/phpstan":"^2"}}`
	cases := []struct {
		name    string
		files   map[string]string
		tracked []string
		want    Detected
	}{
		{"fixer with lock", map[string]string{"composer.json": fixer}, []string{"composer.json", "composer.lock"}, Detected{Setup: install, Checks: []Check{format}, Fix: fix}},
		{"fixer tracked configs", map[string]string{"composer.json": fixer}, []string{".php-cs-fixer.php", "composer.json", ".php-cs-fixer.dist.php"}, Detected{Setup: update, Checks: []Check{format}, Fix: fix, Protect: []string{".php-cs-fixer.dist.php", ".php-cs-fixer.php"}}},
		{"fixer untracked config", map[string]string{"composer.json": fixer, ".php-cs-fixer.php": ""}, []string{"composer.json", ".php-cs-fixer.dist.php"}, Detected{Setup: update, Checks: []Check{format}, Fix: fix, Protect: []string{".php-cs-fixer.dist.php"}}},
		{"fixer configs without mention", map[string]string{"composer.json": unit}, []string{"composer.json", ".php-cs-fixer.dist.php", ".php-cs-fixer.php"}, Detected{Setup: update, Checks: []Check{test}}},
		{"fixer untracked manifest", map[string]string{"composer.json": fixer}, []string{".php-cs-fixer.dist.php", ".php-cs-fixer.php"}, Detected{}},
		{"fixer missing manifest text", nil, []string{"composer.json", ".php-cs-fixer.dist.php", ".php-cs-fixer.php"}, Detected{}},
		{"all tools and configs in order", map[string]string{"composer.json": both + "friendsofphp/php-cs-fixer"}, []string{"composer.json", ".php-cs-fixer.php", "phpstan.neon", ".php-cs-fixer.dist.php", "phpunit.xml"}, Detected{Setup: update, Checks: []Check{test, stan, format}, Fix: fix, Protect: []string{"phpunit.xml", "phpstan.neon", ".php-cs-fixer.dist.php", ".php-cs-fixer.php"}}},
		{"phpunit with tracked lock", map[string]string{"composer.json": unit}, []string{"composer.json", "composer.lock"}, Detected{Setup: install, Checks: []Check{test}}},
		{"phpunit without lock", map[string]string{"composer.json": unit}, []string{"composer.json"}, Detected{Setup: update, Checks: []Check{test}}},
		{"untracked lock gives update", map[string]string{"composer.json": "{}", "composer.lock": "{}"}, []string{"composer.json"}, Detected{Setup: update}},
		{"neither tool", map[string]string{"composer.json": `{"require":{"monolog/monolog":"^3"}}`}, []string{"composer.json", "composer.lock"}, Detected{Setup: install}},
		{"phpstan only", map[string]string{"composer.json": `{"require-dev":{"phpstan/phpstan":"^2"}}`}, []string{"composer.json", "composer.lock"}, Detected{Setup: install, Checks: []Check{stan}}},
		{"tool mention is case-sensitive", map[string]string{"composer.json": `{"PHPUnit/PHPUnit":"1"}`}, []string{"composer.json"}, Detected{Setup: update}},
		{"both tools with tracked configs", map[string]string{"composer.json": both, "phpstan.neon": "", "phpunit.xml.dist": ""}, []string{"composer.json", "composer.lock", "phpstan.neon", "phpunit.xml.dist"}, Detected{Setup: install, Checks: []Check{test, stan}, Protect: []string{"phpunit.xml.dist", "phpstan.neon"}}},
		{"all configs in order", map[string]string{"composer.json": "{}"}, []string{"phpstan.neon.dist", "phpstan.neon", "phpunit.xml.dist", "phpunit.xml", "composer.json"}, Detected{Setup: update, Protect: []string{"phpunit.xml", "phpunit.xml.dist", "phpstan.neon", "phpstan.neon.dist"}}},
		{"untracked phpstan.neon", map[string]string{"composer.json": `{"phpstan/phpstan":"^2"}`, "phpstan.neon": ""}, []string{"composer.json", "composer.lock"}, Detected{Setup: install, Checks: []Check{stan}}},
		{"pest only", map[string]string{"composer.json": `{"require-dev":{"pestphp/pest":"^3"}}`}, []string{"composer.json", "composer.lock"}, Detected{Setup: install, Checks: []Check{pest}}},
		{"pest and phpunit run pest once", map[string]string{"composer.json": `{"require-dev":{"phpunit/phpunit":"^11","pestphp/pest":"^3"}}`}, []string{"composer.json", "composer.lock"}, Detected{Setup: install, Checks: []Check{pest}}},
		{"pest with phpstan in order", map[string]string{"composer.json": `{"require-dev":{"pestphp/pest":"^3","phpstan/phpstan":"^2"}}`}, []string{"composer.json"}, Detected{Setup: update, Checks: []Check{pest, stan}}},
		{"untracked pest composer.json", map[string]string{"composer.json": `{"require-dev":{"pestphp/pest":"^3"}}`}, []string{"README.md"}, Detected{}},
		{"untracked composer.json", map[string]string{"composer.json": unit}, []string{"README.md", "phpunit.xml"}, Detected{}},
		{"composer.json without text", nil, []string{"composer.json", "composer.lock", "phpunit.xml"}, Detected{}},
		{"configs without a composer project", map[string]string{"phpunit.xml": ""}, []string{"phpunit.xml", "phpstan.neon"}, Detected{}},
		{"nested composer.json", map[string]string{"app/composer.json": unit}, []string{"app/composer.json"}, Detected{}},
		{"go before composer", map[string]string{"go.mod": "module x", "composer.json": unit}, []string{"go.mod", "composer.json", "composer.lock"}, Detected{Fix: []string{"gofmt -w ."}, Setup: []string{"go mod download", install[0]}, Checks: []Check{{Name: "go-format", Run: `test -z "$(gofmt -l .)"`}, {Name: "go-vet", Run: "go vet ./..."}, {Name: "go-test", Run: "go test -vet=off ./..."}, test}}},
		{"python before composer and gradle after", map[string]string{"pyproject.toml": "[tool.pytest]", "composer.json": unit}, []string{"pyproject.toml", "composer.json", "build.gradle"}, Detected{Setup: []string{"python -m pip install -e .", update[0]}, Checks: []Check{{Name: "python-test", Run: "pytest"}, test, {Name: "gradle-check", Run: "gradle check --console=plain"}}}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := Detect(c.files, c.tracked)
			if !reflect.DeepEqual(got, c.want) {
				t.Errorf("got %+v, want %+v", got, c.want)
			}
		})
	}
}

func TestDetectGradle(t *testing.T) {
	plain := []Check{{Name: "gradle-check", Run: "gradle check --console=plain"}}
	wrapped := []Check{{Name: "gradle-check", Run: "./gradlew check --console=plain"}}
	cases := []struct {
		name    string
		files   map[string]string
		tracked []string
		want    Detected
	}{
		{"build.gradle", nil, []string{"build.gradle"}, Detected{Checks: plain}},
		{"build.gradle.kts", nil, []string{"build.gradle.kts"}, Detected{Checks: plain}},
		{"settings.gradle", nil, []string{"settings.gradle"}, Detected{Checks: plain}},
		{"settings.gradle.kts", map[string]string{"settings.gradle.kts": ""}, []string{"settings.gradle.kts"}, Detected{Checks: plain}},
		{"wrapper", nil, []string{"build.gradle", "gradlew"}, Detected{Checks: wrapped, Protect: []string{"gradlew"}}},
		{"untracked wrapper", map[string]string{"build.gradle": "", "gradlew": ""}, []string{"build.gradle"}, Detected{Checks: plain}},
		{"nested wrapper", nil, []string{"build.gradle", "sub/gradlew"}, Detected{Checks: plain}},
		{"all protected", nil, []string{"gradle.properties", "gradle/wrapper/gradle-wrapper.properties", "gradlew", "build.gradle"}, Detected{Checks: wrapped, Protect: []string{"gradlew", "gradle/wrapper/gradle-wrapper.properties", "gradle.properties"}}},
		{"properties without wrapper script", nil, []string{"settings.gradle", "gradle.properties", "gradle/wrapper/gradle-wrapper.properties"}, Detected{Checks: plain, Protect: []string{"gradle/wrapper/gradle-wrapper.properties", "gradle.properties"}}},
		{"untracked manifest", map[string]string{"build.gradle": ""}, nil, Detected{}},
		{"wrapper without manifest", nil, []string{"gradlew", "gradle.properties", "gradle/wrapper/gradle-wrapper.properties"}, Detected{}},
		{"nested manifest", map[string]string{"sub/build.gradle": ""}, []string{"sub/build.gradle", "sub/settings.gradle.kts"}, Detected{}},
		{"maven", nil, []string{"build.gradle", "pom.xml", "mvnw", "gradlew"}, Detected{Checks: []Check{wrapped[0], {Name: "maven-verify", Run: "./mvnw -B -ntp verify"}}, Protect: []string{"gradlew", "mvnw"}}},
		{"go", map[string]string{"go.mod": "module x"}, []string{"go.mod", "build.gradle"}, Detected{Fix: []string{"gofmt -w ."}, Setup: []string{"go mod download"}, Checks: []Check{{Name: "go-format", Run: `test -z "$(gofmt -l .)"`}, {Name: "go-vet", Run: "go vet ./..."}, {Name: "go-test", Run: "go test -vet=off ./..."}, plain[0]}}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := Detect(c.files, c.tracked)
			if !reflect.DeepEqual(got, c.want) {
				t.Errorf("got %+v, want %+v", got, c.want)
			}
		})
	}
}

func TestDetectMaven(t *testing.T) {
	plain := []Check{{Name: "maven-verify", Run: "mvn -B -ntp verify"}}
	wrapped := []Check{{Name: "maven-verify", Run: "./mvnw -B -ntp verify"}}
	cases := []struct {
		name    string
		files   map[string]string
		tracked []string
		want    Detected
	}{
		{"pom", map[string]string{"pom.xml": "<project/>"}, []string{"pom.xml"}, Detected{Checks: plain}},
		{"pom without text", nil, []string{"pom.xml"}, Detected{Checks: plain}},
		{"wrapper", nil, []string{"pom.xml", "mvnw"}, Detected{Checks: wrapped, Protect: []string{"mvnw"}}},
		{"both wrapper files", nil, []string{".mvn/wrapper/maven-wrapper.properties", "mvnw", "pom.xml"}, Detected{Checks: wrapped, Protect: []string{"mvnw", ".mvn/wrapper/maven-wrapper.properties"}}},
		{"properties without wrapper script", nil, []string{"pom.xml", ".mvn/wrapper/maven-wrapper.properties"}, Detected{Checks: plain, Protect: []string{".mvn/wrapper/maven-wrapper.properties"}}},
		{"maven config without text", nil, []string{"pom.xml", ".mvn/maven.config"}, Detected{Checks: plain, Protect: []string{".mvn/maven.config"}}},
		{"jvm config without text", nil, []string{"pom.xml", ".mvn/jvm.config"}, Detected{Checks: plain, Protect: []string{".mvn/jvm.config"}}},
		{"extensions without text", nil, []string{"pom.xml", ".mvn/extensions.xml"}, Detected{Checks: plain, Protect: []string{".mvn/extensions.xml"}}},
		{"all protected files once in order", nil, []string{".mvn/extensions.xml", ".mvn/jvm.config", ".mvn/maven.config", ".mvn/wrapper/maven-wrapper.properties", "mvnw", "pom.xml", ".mvn/extensions.xml", ".mvn/jvm.config", ".mvn/maven.config", "mvnw", ".mvn/wrapper/maven-wrapper.properties"}, Detected{Checks: wrapped, Protect: []string{"mvnw", ".mvn/wrapper/maven-wrapper.properties", ".mvn/maven.config", ".mvn/jvm.config", ".mvn/extensions.xml"}}},
		{"config and extensions only", nil, []string{"pom.xml", ".mvn/maven.config", ".mvn/extensions.xml"}, Detected{Checks: plain, Protect: []string{".mvn/maven.config", ".mvn/extensions.xml"}}},
		{"untracked extensions", map[string]string{".mvn/extensions.xml": "<extensions/>"}, []string{"pom.xml"}, Detected{Checks: plain}},
		{"extensions without tracked root pom", map[string]string{".mvn/extensions.xml": "<extensions/>"}, []string{".mvn/extensions.xml", "mvnw"}, Detected{}},
		{"untracked configs", map[string]string{".mvn/maven.config": "-T 1C", ".mvn/jvm.config": "-Xmx1g"}, []string{"pom.xml"}, Detected{Checks: plain}},
		{"configs without tracked root pom", map[string]string{"pom.xml": "<project/>"}, []string{"sub/pom.xml", ".mvn/maven.config", ".mvn/jvm.config"}, Detected{}},
		{"gradle with maven configs", nil, []string{"build.gradle", ".mvn/maven.config", ".mvn/jvm.config"}, Detected{Checks: []Check{{Name: "gradle-check", Run: "gradle check --console=plain"}}}},
		{"untracked wrapper", map[string]string{"pom.xml": "", "mvnw": ""}, []string{"pom.xml"}, Detected{Checks: plain}},
		{"nested wrapper", nil, []string{"pom.xml", "sub/mvnw"}, Detected{Checks: plain}},
		{"untracked manifest", map[string]string{"pom.xml": "<project/>"}, nil, Detected{}},
		{"wrapper without manifest", nil, []string{"mvnw", ".mvn/wrapper/maven-wrapper.properties"}, Detected{}},
		{"nested manifest", map[string]string{"sub/pom.xml": ""}, []string{"sub/pom.xml"}, Detected{}},
		{"go", map[string]string{"go.mod": "module x", "pom.xml": ""}, []string{"go.mod", "pom.xml"}, Detected{Fix: []string{"gofmt -w ."}, Setup: []string{"go mod download"}, Checks: []Check{{Name: "go-format", Run: `test -z "$(gofmt -l .)"`}, {Name: "go-vet", Run: "go vet ./..."}, {Name: "go-test", Run: "go test -vet=off ./..."}, plain[0]}}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := Detect(c.files, c.tracked)
			if !reflect.DeepEqual(got, c.want) {
				t.Errorf("got %+v, want %+v", got, c.want)
			}
		})
	}
}

func TestDetectPackageManagers(t *testing.T) {
	pkg := `{"scripts":{"check":"custom","typecheck":"tsc","lint":"eslint .","test":"jest"}}`
	files := map[string]string{"package.json": pkg, "yarn.lock": "", "pnpm-lock.yaml": "", "package-lock.json": "", "bun.lock": "", "bun.lockb": ""}
	cases := []struct {
		name    string
		tracked []string
		manager string
		setup   []string
	}{
		{"yarn", []string{"yarn.lock"}, "yarn", []string{"yarn install --frozen-lockfile"}},
		{"pnpm", []string{"pnpm-lock.yaml"}, "pnpm", []string{"pnpm install --frozen-lockfile"}},
		{"npm", []string{"package-lock.json"}, "npm", []string{npmCI}},
		{"ambiguous", []string{"yarn.lock", "pnpm-lock.yaml"}, "npm", nil},
		{"untracked", nil, "npm", nil},
		{"npm and yarn", []string{"package-lock.json", "yarn.lock"}, "npm", []string{npmCI}},
		{"npm and pnpm", []string{"package-lock.json", "pnpm-lock.yaml"}, "npm", []string{npmCI}},
		{"all", []string{"package-lock.json", "yarn.lock", "pnpm-lock.yaml"}, "npm", []string{npmCI}},
		{"nested lock", []string{"sub/yarn.lock"}, "npm", nil},
		{"bun", []string{"bun.lock"}, "bun", []string{"bun install --frozen-lockfile"}},
		{"bun binary", []string{"bun.lockb"}, "bun", []string{"bun install --frozen-lockfile"}},
		{"both bun locks", []string{"bun.lock", "bun.lockb"}, "bun", []string{"bun install --frozen-lockfile"}},
		{"bun and npm", []string{"bun.lock", "bun.lockb", "package-lock.json"}, "npm", []string{npmCI}},
		{"bun and yarn", []string{"bun.lock", "bun.lockb", "yarn.lock"}, "yarn", []string{"yarn install --frozen-lockfile"}},
		{"bun and pnpm", []string{"bun.lock", "bun.lockb", "pnpm-lock.yaml"}, "pnpm", []string{"pnpm install --frozen-lockfile"}},
		{"bun and ambiguous", []string{"bun.lock", "bun.lockb", "yarn.lock", "pnpm-lock.yaml"}, "npm", nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := Detect(files, c.tracked)
			want := Detected{Setup: c.setup, Checks: []Check{{Name: "test", Run: c.manager + " run test"}, {Name: "lint", Run: c.manager + " run lint"}, {Name: "typecheck", Run: c.manager + " run typecheck"}, {Name: "check", Run: c.manager + " run check"}}}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("got %+v, want %+v", got, want)
			}
		})
	}
	for manager, tracked := range map[string][]string{"npm": {"package-lock.json"}, "yarn": {"yarn.lock"}, "pnpm": {"pnpm-lock.yaml"}} {
		files := map[string]string{"package.json": `{"scripts":{"format:check":"prettier --check ."}}`}
		got := Detect(files, tracked).Checks
		want := []Check{{Name: "format-check", Run: manager + " run format:check"}}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s format:check: got %+v, want %+v", manager, got, want)
		}
	}
	for _, managerCase := range cases {
		manager, tracked := managerCase.manager, managerCase.tracked
		for _, c := range []struct {
			name, scripts string
			want          []string
		}{
			{"lint:fix", `{"lint":"eslint .","lint:fix":"eslint . --fix"}`, []string{manager + " run lint:fix"}},
			{"lint only", `{"lint":"eslint ."}`, nil},
			{"blank lint:fix", `{"lint":"eslint .","lint:fix":" \n  "}`, nil},
			{"lint:fix not a string", `{"lint:fix":1}`, nil},
		} {
			files := map[string]string{"package.json": `{"scripts":` + c.scripts + `}`}
			if got := Detect(files, tracked).Fix; !slices.Equal(got, c.want) {
				t.Errorf("%s %s: fix %v, want %v", manager, c.name, got, c.want)
			}
		}
	}
	for _, lock := range []string{"yarn.lock", "pnpm-lock.yaml", "package-lock.json"} {
		if got := Detect(nil, []string{lock}); !reflect.DeepEqual(got, Detected{}) {
			t.Errorf("without package.json %s: %+v", lock, got)
		}
		if got := Detect(map[string]string{"package.json": "invalid"}, []string{lock}); !reflect.DeepEqual(got, Detected{}) {
			t.Errorf("invalid package.json %s: %+v", lock, got)
		}
	}
}

func TestDetectAlternativeManagerScriptsAndRunner(t *testing.T) {
	for _, c := range []struct{ lock, manager string }{{"yarn.lock", "yarn"}, {"pnpm-lock.yaml", "pnpm"}} {
		t.Run(c.manager, func(t *testing.T) {
			pkg := `{"scripts":{"test":"echo \"Error: no test specified\" && exit 1","lint":"eslint ."},"devDependencies":{"@cucumber/cucumber":"*"}}`
			got := Detect(map[string]string{"package.json": pkg}, []string{c.lock, "features/step_definitions/a.js"})
			want := Detected{Setup: []string{c.manager + " install --frozen-lockfile"}, Checks: []Check{{Name: "lint", Run: c.manager + " run lint"}}, Runner: "features/step_definitions"}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("got %+v, want %+v", got, want)
			}
			got = Detect(map[string]string{"mix.exs": "", "package.json": `{"scripts":{"test":"jest","lint":"eslint ."}}`}, []string{c.lock})
			want = Detected{Setup: []string{"mix deps.get", c.manager + " install --frozen-lockfile"}, Checks: []Check{{Name: "compile", Run: "mix compile --warnings-as-errors"}, {Name: "test", Run: "mix test"}, {Name: "npm-test", Run: c.manager + " run test"}, {Name: "lint", Run: c.manager + " run lint"}}}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("got %+v, want %+v", got, want)
			}
		})
	}
}
