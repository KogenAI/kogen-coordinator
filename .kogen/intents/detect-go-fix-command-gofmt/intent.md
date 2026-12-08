# Detect a gofmt fix command for Go projects

Slug: detect-go-fix-command-gofmt
Model: not applicable — deterministic transformation of the files map and tracked list, with no lifecycle state
Acceptance:
- .kogen/intents/detect-go-fix-command-gofmt/acceptance.feature
- features/steps/detect-go-fix-command-gofmt__detect.js

In `project/detect.go`, `detectGo` (the function behind `project.Detect` that handles a tracked root `go.mod` and a tracked `cli/go.mod`) adds a gofmt format check per module but never a fix command, so a Go attempt that fails the format check cannot auto-repair it. The Rust detector in the same file already appends `cargo fmt` to the `Fix` list. After this change `detectGo` also appends, for every detected module, a `gofmt -w .` fix command to the `Fix` list of the detected result, in the same wrapped form the detector uses for that module's other commands: `gofmt -w .` for a root `go.mod` and `(cd cli && gofmt -w .)` for `cli/go.mod`. With both modules the `Fix` list is `gofmt -w .` followed by `(cd cli && gofmt -w .)`, root first, with no duplicates. A project with no tracked Go manifest gets no `gofmt` fix entry.

Unchanged: setup commands, the check names and commands, the `Protect` list, the Runner and every other detector. Nothing is removed and no option is added.

The Build updates the existing Go cases in `project/detect_test.go` to match, and every other recorded expectation that pins an empty Fix for a Go project: the `go`-containing table cases of `project/detect_test.go` (their `Detected` values gain the appended `gofmt -w .` Fix entry), `TestDetectAndAcceptanceCommand` in `contract/config_test.go` (its `Fix` expectation for a go.mod project), and the recorded Detect results of `project/testdata/golden.json`, regenerated with the documented `go test ./... -update` and reviewed with `git diff -- project/testdata`, not edited by hand.

## Decisions
- Append the fix command inside the per-module loop of `detectGo`, using the loop's existing `command` wrapper, so a root module gets `gofmt -w .`, the `cli` module gets `(cd cli && gofmt -w .)`, and both modules get them in root-then-cli order with no duplicates. (decision: D1, round 1) (constraint: Fix is exactly one entry per detected module in manifest order go.mod then cli/go.mod) (constraint: a project with no tracked Go manifest gets no gofmt Fix entry) (evidence: project/detect.go; project/detect_test.go) (source: request)
- Update the Detect expectations that pin an empty Fix for Go projects: the Go cases of `project/detect_test.go`, `contract/config_test.go` and the recorded results of `project/testdata/golden.json`, regenerated with `go test ./... -update` as the README prescribes. (decision: D2, round 1) (evidence: project/detect_test.go; contract/config_test.go; project/golden_test.go; README.md) (assumption: the golden file holds Detect results with a go.mod project whose Fix will change; the Build confirms by running the tests, and older Intents' historical acceptance features are not edited or re-run) (source: request)
- Acceptance drives the real exported `project.Detect` through the existing `features/steps/bundler_detect_probe` program, which writes the Detected result as JSON, and compares the `Fix` list. (decision: D3, round 1) (evidence: features/steps/bundler_detect.js; features/steps/detect-go-drop-redundant-build-check__detect.js) (source: request)

## Source comparison
- Addressed: acceptance 1, a tracked root go.mod gives `Fix` exactly `["gofmt -w ."]` (scenario "A project with only a tracked root go.mod gets a fix command").
- Addressed: acceptance 2, a tracked cli/go.mod gives `Fix` exactly `["(cd cli && gofmt -w .)"]`; a bare `gofmt -w .` is rejected (scenario "A project with only a tracked cli/go.mod gets a fix command that runs inside the cli directory").
- Addressed: acceptance 3, both manifests give `["gofmt -w .","(cd cli && gofmt -w .)"]` in that order, no duplicates (scenario "A project with both a root go.mod and a cli/go.mod gets one fix command per module").
- Addressed: acceptance 4, a project with only a package.json has no `gofmt` Fix entry (scenario "A project with no Go manifest gets no Go fix command").
- Addressed: the request's "Update the Go cases in project/detect_test.go" is in Tests; `contract/config_test.go` and the golden are included because they pin the old empty Fix.
- Preserved literals: `gofmt -w .`, `(cd cli && gofmt -w .)`, `go.mod`, `cli/go.mod`, `Fix`, `detectGo`, `project/detect.go`, `project/detect_test.go`.
- Omitted deliberately: any change to other detectors, check commands, setup commands, or `kogen init`.

## Tests
- A tracked root go.mod or cli/go.mod yields a Fix list with the module's gofmt command in its wrapped form, both modules yield root then cli, and an untracked or missing manifest yields none: update `TestDetectGoModules` and `TestDetectGoNeedsTrackedManifest` in `project/detect_test.go` (unit)
- Mixed-stack tables that include Go list `gofmt -w .` in Fix: update the `go` cases in `project/detect_test.go`, `TestDetectAndAcceptanceCommand` in `contract/config_test.go` and the recorded results in `project/testdata/golden.json` through `go test ./... -update` (existing)
- The four requested outcomes through the real `project.Detect` entry point: the four scenarios of acceptance.feature, which run a built Go probe over `project.Detect` (scenario)

## Feasibility
- none
