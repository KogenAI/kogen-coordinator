# Run Go vet before Go test in detected checks

Slug: detect-go-vet-before-test
Model: not applicable — deterministic ordering of the detected check list, with no lifecycle state
Acceptance:
- .kogen/intents/detect-go-vet-before-test/acceptance.feature
- features/steps/detect-go-vet-before-test__detect.js

In `project/detect.go`, `detectGo` (the function behind `project.Detect` that handles a tracked root `go.mod` and a tracked `cli/go.mod`) appends each module's checks in the order format, test, vet, so a vet failure surfaces only after the whole test suite has run. After this change it appends, for each module, format, vet, test, so the cheap vet check fails fast and a failing Build is shorter. The single-module names are `go-format`, `go-vet`, `go-test` in that order; with both modules the names are `go-root-format`, `go-root-vet`, `go-root-test`, `go-cli-format`, `go-cli-vet`, `go-cli-test`, each module's trio kept together (root first, then cli), not grouped by check kind. For `cli/go.mod` the commands stay wrapped, so the check commands are the nested gofmt listing check, `(cd cli && go vet ./...)`, then `(cd cli && go test ./...)`. With go.mod and a pyproject.toml mentioning pytest, the check names are `go-format`, `go-vet`, `go-test`, then `python-test` last.

Unchanged: the check commands and names themselves, setup and fix commands, the `Protect` list, the Runner and every other detector. Nothing is removed and no option is added.

The Build updates the recorded expectations that pin the old order: the Go cases of `project/detect_test.go` (`TestDetectGoModules`, `TestDetectGoNeedsTrackedManifest` and the mixed-stack table cases containing `go-test` before `go-vet`), the Go check list in `TestDetectAndAcceptanceCommand` in `contract/config_test.go`, and the recorded Detect results of `project/testdata/golden.json` (and `project/testdata/parity.json` if any recorded result pins the order), regenerated with the documented `go test ./... -update` and reviewed with `git diff -- project/testdata`, not edited by hand.

## Decisions
- Swap the order of the vet and test checks inside the per-module `d.Checks = append(...)` of `detectGo`, so each module's trio stays together and the root module precedes the cli module. (decision: D1, round 1) (constraint: each module's checks are appended as format, vet, test, with no global grouping across modules) (constraint: the names and commands of the checks do not change, only their order) (evidence: project/detect.go; project/detect_test.go) (source: request)
- Update the recorded expectations that pin the old order: `project/detect_test.go`, `contract/config_test.go` and the Detect results in `project/testdata/golden.json` (regenerated with `go test ./... -update`). The parity fixture is regenerated the same way only if its recorded results pin the order. (decision: D2, round 1) (evidence: project/detect_test.go; contract/config_test.go; project/testdata/golden.json; README.md) (assumption: a grep found `go-vet` in golden.json and no `go-vet` string in parity.json; the Build confirms by running the tests, and older Intents' historical acceptance features are not edited or re-run) (source: request)
- Acceptance drives the real exported `project.Detect` through the existing `features/steps/bundler_detect_probe` program, which writes the Detected result as JSON, and compares check names or commands in order. (decision: D3, round 1) (evidence: features/steps/detect-go-fix-command-gofmt__detect.js; features/steps/bundler_detect_probe/main.go) (source: request)
- With go.mod and a pyproject.toml mentioning pytest, all tracked, the check names are go-format, go-vet, go-test, then python-test last. (decision: D4, round 1) (evidence: project/detect.go) (source: request)

## Source comparison
- Addressed: acceptance 1, a tracked root go.mod gives the names exactly `go-format`, `go-vet`, `go-test` (scenario "Root go.mod puts vet before test").
- Addressed: acceptance 2, a tracked cli/go.mod gives the commands the nested gofmt listing check, `(cd cli && go vet ./...)`, `(cd cli && go test ./...)`; reordering only the names or dropping the cd prefix is rejected (scenario "Nested cli go.mod puts vet before test").
- Addressed: acceptance 3, both manifests give `go-root-format`, `go-root-vet`, `go-root-test`, `go-cli-format`, `go-cli-vet`, `go-cli-test`; a global grouping is rejected (scenario "Two Go modules order each trio separately").
- Addressed: acceptance 4, go.mod plus a pytest pyproject.toml give `go-format`, `go-vet`, `go-test`, `python-test` (scenario "Go plus pytest puts python last").
- Addressed: updating `project/detect_test.go`, `project/testdata/golden.json` and `project/testdata/parity.json` where they pin the order; `contract/config_test.go` is included because it pins the same order.
- Preserved literals: `go-format`, `go-vet`, `go-test`, `go-root-*`, `go-cli-*`, `python-test`, `(cd cli && go vet ./...)`, `(cd cli && go test ./...)`, `project/detect.go`, `detectGo`.
- Omitted deliberately: any change to other detectors, commands, setup, fix or `kogen init`.

## Tests
- A root or cli go.mod yields format, vet, test; both modules yield each trio together root then cli: update `TestDetectGoModules` and `TestDetectGoNeedsTrackedManifest` in `project/detect_test.go` (unit)
- Mixed-stack table cases with Go checks list vet before test: update the `go` cases in `project/detect_test.go`, the Checks expectation in `TestDetectAndAcceptanceCommand` in `contract/config_test.go` and the recorded results in `project/testdata/golden.json` through `go test ./... -update` (existing)
- The four requested outcomes through the real `project.Detect` entry point: the four scenarios of acceptance.feature, which run a built Go probe over `project.Detect` (scenario)

## Feasibility
- none
