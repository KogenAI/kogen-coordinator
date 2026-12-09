package project

import (
	"encoding/json"
	"slices"
	"strings"
)

// Detected is what Detect found: the commands `init` starts from (SET-10).
type Detected struct {
	Setup, Fix []string
	Checks     []Check
	Protect    []string
	// Runner is the steps folder of an existing Cucumber runner, or "".
	Runner string
}

const (
	npmCI          = "npm ci --no-audit --no-fund"
	npmPlaceholder = `echo "Error: no test specified" && exit 1`
)

var npmScripts = []string{"test", "lint", "typecheck", "check", "format:check"}

// Detect finds the project's commands deterministically from its committed root files (SET-10).
// files maps root file names to their committed text (absent when the file is); tracked lists
// every tracked path.
func Detect(files map[string]string, tracked []string) Detected {
	var d Detected
	if mix, ok := files["mix.exs"]; ok {
		detectMix(&d, mix, tracked)
	}
	if pkg := packageJSON(files); pkg != nil {
		detectNpm(&d, pkg, tracked)
	}
	detectGo(&d, files, tracked)
	detectBundler(&d, files, tracked)
	detectCargo(&d, files, tracked)
	detectPython(&d, files, tracked)
	detectComposer(&d, files, tracked)
	detectGradle(&d, tracked)
	detectMaven(&d, tracked)
	return d
}

// detectGradle recognises a Gradle build by a tracked root build or settings script. Recognition, the
// wrapper choice and protection use tracked alone; no build file is read.
func detectGradle(d *Detected, tracked []string) {
	if !slices.ContainsFunc([]string{"build.gradle", "build.gradle.kts", "settings.gradle", "settings.gradle.kts"}, func(m string) bool {
		return slices.Contains(tracked, m)
	}) {
		return
	}
	run := "gradle check --console=plain"
	if slices.Contains(tracked, "gradlew") {
		run = "./gradlew check --console=plain"
	}
	d.Checks = append(d.Checks, Check{Name: "gradle-check", Run: run})
	for _, protected := range []string{"gradlew", "gradle/wrapper/gradle-wrapper.properties", "gradle.properties"} {
		if slices.Contains(tracked, protected) {
			d.Protect = append(d.Protect, protected)
		}
	}
}

// detectMaven recognises a Maven build by a tracked root pom.xml, deciding like detectGradle.
func detectMaven(d *Detected, tracked []string) {
	if !slices.Contains(tracked, "pom.xml") {
		return
	}
	run := "mvn -B -ntp verify"
	if slices.Contains(tracked, "mvnw") {
		run = "./mvnw -B -ntp verify"
	}
	d.Checks = append(d.Checks, Check{Name: "maven-verify", Run: run})
	for _, protected := range []string{"mvnw", ".mvn/wrapper/maven-wrapper.properties", ".mvn/maven.config", ".mvn/jvm.config", ".mvn/extensions.xml"} {
		if slices.Contains(tracked, protected) {
			d.Protect = append(d.Protect, protected)
		}
	}
}

func detectMix(d *Detected, mix string, tracked []string) {
	formatter := slices.Contains(tracked, ".formatter.exs")
	credo := strings.Contains(mix, ":credo")
	d.Setup = append(d.Setup, "mix deps.get")
	if formatter {
		d.Fix = append(d.Fix, "mix format")
		d.Checks = append(d.Checks, Check{Name: "format", Run: "mix format --check-formatted"})
	}
	d.Checks = append(d.Checks, Check{Name: "compile", Run: "mix compile --warnings-as-errors"}, Check{Name: "test", Run: "mix test"})
	if credo {
		d.Checks = append(d.Checks, Check{Name: "credo", Run: "mix credo --strict"})
	}
	if formatter {
		d.Protect = append(d.Protect, ".formatter.exs")
	}
	if credo && slices.Contains(tracked, ".credo.exs") {
		d.Protect = append(d.Protect, ".credo.exs")
	}
	if slices.Contains(tracked, "test/test_helper.exs") {
		d.Protect = append(d.Protect, "test/test_helper.exs")
	}
}

func packageJSON(files map[string]string) map[string]any {
	text, ok := files["package.json"]
	if !ok {
		return nil
	}
	var m map[string]any
	if json.Unmarshal([]byte(text), &m) != nil {
		return nil
	}
	return m
}

func objectAt(m map[string]any, key string) map[string]any {
	o, _ := m[key].(map[string]any)
	return o
}

func detectNpm(d *Detected, pkg map[string]any, tracked []string) {
	manager := "npm"
	yarn := slices.Contains(tracked, "yarn.lock")
	pnpm := slices.Contains(tracked, "pnpm-lock.yaml")
	switch {
	case slices.Contains(tracked, "package-lock.json"):
		d.Setup = append(d.Setup, npmCI)
	case yarn && !pnpm:
		manager = "yarn"
		d.Setup = append(d.Setup, "yarn install --frozen-lockfile")
	case pnpm && !yarn:
		manager = "pnpm"
		d.Setup = append(d.Setup, "pnpm install --frozen-lockfile")
	case !yarn && !pnpm && (slices.Contains(tracked, "bun.lock") || slices.Contains(tracked, "bun.lockb")):
		manager = "bun"
		d.Setup = append(d.Setup, "bun install --frozen-lockfile")
	}
	scripts := objectAt(pkg, "scripts")
	var added []string
	for _, script := range npmScripts {
		body, ok := scripts[script].(string)
		body = strings.TrimSpace(body)
		if !ok || body == npmPlaceholder || slices.Contains(added, body) {
			continue
		}
		added = append(added, body)
		name := strings.ReplaceAll(script, ":", "-")
		if slices.ContainsFunc(d.Checks, func(c Check) bool { return c.Name == name }) {
			name = "npm-" + name
		}
		d.Checks = append(d.Checks, Check{Name: name, Run: manager + " run " + script})
	}
	if fix, ok := scripts["lint:fix"].(string); ok && strings.TrimSpace(fix) != "" {
		d.Fix = append(d.Fix, manager+" run lint:fix")
	}
	_, prod := objectAt(pkg, "dependencies")["@cucumber/cucumber"]
	_, dev := objectAt(pkg, "devDependencies")["@cucumber/cucumber"]
	d.Runner = ""
	if prod || dev {
		d.Runner = "features/steps"
		for _, dir := range []string{"features/steps", "features/step_definitions"} {
			if slices.ContainsFunc(tracked, func(p string) bool { return strings.HasPrefix(p, dir+"/") }) {
				d.Runner = dir
				break
			}
		}
	}
}

// detectGo handles the two supported layouts, `go.mod` and `cli/go.mod`, not arbitrary nested-module
// discovery.
func detectGo(d *Detected, files map[string]string, tracked []string) {
	var modules []string
	for _, m := range []string{"go.mod", "cli/go.mod"} {
		if _, ok := files[m]; ok && slices.Contains(tracked, m) {
			modules = append(modules, m)
		}
	}
	for _, manifest := range modules {
		nested := manifest == "cli/go.mod"
		command := func(run string) string {
			if nested {
				return "(cd cli && " + run + ")"
			}
			return run
		}
		prefix := "go"
		if len(modules) > 1 {
			prefix = "go-root"
			if nested {
				prefix = "go-cli"
			}
		}
		d.Setup = append(d.Setup, command("go mod download"))
		d.Fix = append(d.Fix, command("gofmt -w ."))
		d.Checks = append(d.Checks,
			Check{Name: prefix + "-format", Run: command(`test -z "$(gofmt -l .)"`)},
			Check{Name: prefix + "-vet", Run: command("go vet ./...")},
			Check{Name: prefix + "-test", Run: command("go test -vet=off ./...")},
		)
	}
}

func detectBundler(d *Detected, files map[string]string, tracked []string) {
	if _, ok := files["Gemfile"]; !ok || !slices.Contains(tracked, "Gemfile") || !slices.Contains(tracked, "Gemfile.lock") {
		return
	}
	d.Setup = append(d.Setup, "bundle install")
	if slices.Contains(tracked, "bin/rails") {
		name := "test"
		if slices.ContainsFunc(d.Checks, func(c Check) bool { return c.Name == name }) {
			name = "bundler-test"
		}
		d.Checks = append(d.Checks, Check{Name: name, Run: "bin/rails test"})
	}
	if strings.Contains(files["Gemfile"], "rspec") {
		d.Checks = append(d.Checks, Check{Name: "bundler-rspec", Run: "bundle exec rspec"})
		for _, protected := range []string{".rspec", "spec/spec_helper.rb"} {
			if slices.Contains(tracked, protected) {
				d.Protect = append(d.Protect, protected)
			}
		}
	}
	if strings.Contains(files["Gemfile"], "rubocop") {
		d.Checks = append(d.Checks, Check{Name: "bundler-lint", Run: "bundle exec rubocop"})
		d.Fix = append(d.Fix, "bundle exec rubocop -a")
		if slices.Contains(tracked, ".rubocop.yml") {
			d.Protect = append(d.Protect, ".rubocop.yml")
		}
	}
}

// detectCargo recognises a Rust project by a tracked root Cargo.toml with its text in files. The lock
// and config files count only through tracked.
func detectCargo(d *Detected, files map[string]string, tracked []string) {
	if _, ok := files["Cargo.toml"]; !ok || !slices.Contains(tracked, "Cargo.toml") {
		return
	}
	if slices.Contains(tracked, "Cargo.lock") {
		d.Setup = append(d.Setup, "cargo fetch --locked")
	} else {
		d.Setup = append(d.Setup, "cargo fetch")
	}
	d.Fix = append(d.Fix, "cargo fmt")
	d.Checks = append(d.Checks,
		Check{Name: "cargo-format", Run: "cargo fmt --check"},
		Check{Name: "cargo-test", Run: "cargo test"},
	)
	if slices.Contains(tracked, "clippy.toml") || slices.Contains(tracked, ".clippy.toml") {
		d.Checks = append(d.Checks, Check{Name: "cargo-clippy", Run: "cargo clippy --all-targets -- -D warnings"})
		d.Fix = append(d.Fix, "cargo clippy --fix --allow-dirty --allow-staged --all-targets")
	}
	for _, protected := range []string{"rustfmt.toml", ".rustfmt.toml", "clippy.toml", ".clippy.toml"} {
		if slices.Contains(tracked, protected) {
			d.Protect = append(d.Protect, protected)
		}
	}
}

// detectPython recognises a Python project by a tracked root pyproject.toml or requirements.txt with
// its text in files. Config files count only through tracked.
func detectPython(d *Detected, files map[string]string, tracked []string) {
	present := func(name string) bool {
		_, ok := files[name]
		return ok && slices.Contains(tracked, name)
	}
	pyproject, requirements := present("pyproject.toml"), present("requirements.txt")
	if !pyproject && !requirements {
		return
	}
	if requirements {
		d.Setup = append(d.Setup, "python -m pip install -r requirements.txt")
	} else {
		d.Setup = append(d.Setup, "python -m pip install -e .")
	}
	if (pyproject && strings.Contains(files["pyproject.toml"], "pytest")) || (requirements && strings.Contains(files["requirements.txt"], "pytest")) || slices.Contains(tracked, "pytest.ini") {
		d.Checks = append(d.Checks, Check{Name: "python-test", Run: "pytest"})
	}
	if (pyproject && strings.Contains(files["pyproject.toml"], "[tool.ruff")) || slices.Contains(tracked, "ruff.toml") || slices.Contains(tracked, ".ruff.toml") {
		d.Checks = append(d.Checks, Check{Name: "python-lint", Run: "python -m ruff check ."})
		d.Checks = append(d.Checks, Check{Name: "python-format", Run: "python -m ruff format --check ."})
		d.Fix = append(d.Fix, "python -m ruff check --fix .", "python -m ruff format .")
	}
	if (pyproject && strings.Contains(files["pyproject.toml"], "[tool.mypy")) || slices.Contains(tracked, "mypy.ini") || slices.Contains(tracked, ".mypy.ini") {
		d.Checks = append(d.Checks, Check{Name: "python-typecheck", Run: "python -m mypy ."})
	}
	for _, protected := range []string{"ruff.toml", ".ruff.toml", "pytest.ini", "mypy.ini", ".mypy.ini"} {
		if slices.Contains(tracked, protected) {
			d.Protect = append(d.Protect, protected)
		}
	}
}

// detectComposer recognises a PHP Composer project by a tracked root composer.json with its text in
// files. The lock and config files count only through tracked; tool mentions are substring matches
// of the composer.json text.
func detectComposer(d *Detected, files map[string]string, tracked []string) {
	manifest, ok := files["composer.json"]
	if !ok || !slices.Contains(tracked, "composer.json") {
		return
	}
	if slices.Contains(tracked, "composer.lock") {
		d.Setup = append(d.Setup, "composer install --no-interaction --prefer-dist")
	} else {
		d.Setup = append(d.Setup, "composer update --no-interaction --prefer-dist")
	}
	if strings.Contains(manifest, "pestphp/pest") {
		d.Checks = append(d.Checks, Check{Name: "composer-test", Run: "vendor/bin/pest"})
	} else if strings.Contains(manifest, "phpunit/phpunit") {
		d.Checks = append(d.Checks, Check{Name: "composer-test", Run: "vendor/bin/phpunit"})
	}
	if strings.Contains(manifest, "phpstan/phpstan") {
		d.Checks = append(d.Checks, Check{Name: "composer-stan", Run: "vendor/bin/phpstan analyse"})
	}
	for _, protected := range []string{"phpunit.xml", "phpunit.xml.dist", "phpstan.neon", "phpstan.neon.dist"} {
		if slices.Contains(tracked, protected) {
			d.Protect = append(d.Protect, protected)
		}
	}
	if strings.Contains(manifest, "friendsofphp/php-cs-fixer") {
		d.Checks = append(d.Checks, Check{Name: "composer-format", Run: "vendor/bin/php-cs-fixer fix --dry-run --diff"})
		d.Fix = append(d.Fix, "vendor/bin/php-cs-fixer fix")
		for _, protected := range []string{".php-cs-fixer.dist.php", ".php-cs-fixer.php"} {
			if slices.Contains(tracked, protected) {
				d.Protect = append(d.Protect, protected)
			}
		}
	}
}

// Runner says which Cucumber the acceptance command runs.
type Runner int

const (
	// ProjectRunner is the project's own Cucumber in node_modules.
	ProjectRunner Runner = iota
	// KogenRunner is the Cucumber Kogen ships (the acceptance bridge, SET-13).
	KogenRunner
)

// AcceptanceCommand is the acceptance command (SET-10, SET-13): the project's own Cucumber when it
// has one, else the one Kogen ships, whose node_modules also resolves the step files'
// `require('@cucumber/cucumber')`; both on Kogen's own Node.
func AcceptanceCommand(stepsDir string, runner Runner) string {
	args := `--strict --require '` + stepsDir + `/*.js' --format "message:$KOGEN_ACCEPTANCE_REPORT" "$KOGEN_ACCEPTANCE_FEATURES"`
	if runner == ProjectRunner {
		return `"$KOGEN_NODE" node_modules/@cucumber/cucumber/bin/cucumber.js ` + args
	}
	return `NODE_PATH="$KOGEN_CUCUMBER" "$KOGEN_NODE" "$KOGEN_CUCUMBER/@cucumber/cucumber/bin/cucumber.js" ` + args
}
