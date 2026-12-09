# Detect go test without a second vet pass

Slug: detect-go-test-skip-duplicate-vet
Model: not applicable — a deterministic mapping from committed files to a detected check list, with no lifecycle state
Acceptance:
- .kogen/intents/detect-go-test-skip-duplicate-vet/acceptance.feature
- features/steps/detect-go-test-skip-duplicate-vet__detect.js

In `project/detect.go`, `detectGo` (behind `project.Detect`) emits for each tracked Go module a format check, a vet check and a test check. The test check runs `go test ./...`, and `go test` runs its own vet pass, so every Build vets each module twice. After this change the detected test check command is `go test -vet=off ./...`; the vet check stays and is the only vet. A tracked `cli/go.mod` module keeps its `(cd cli && ...)` wrapping, so its test command is `(cd cli && go test -vet=off ./...)`. With both modules the checks are still named `go-root-*` and `go-cli-*`, so `go-root-test` and `go-cli-test` carry the new commands while `go-root-vet` and `go-cli-vet` still run `go vet ./...` and `(cd cli && go vet ./...)`.

Unchanged: the format check, the vet check, check names and order, the setup command `go mod download` and the fix command `gofmt -w .` (wrapped for `cli/go.mod`), the Protect list, and every other detector. Nothing is removed and no option is added.

The Build updates the recorded expectations that pin the old test command: the Go cases of `project/detect_test.go` (`TestDetectGoModules`, including its `strings.Contains(c.Run, "go test ./...")` assertion and the expected root check list, and the Go cases of the mixed-stack tables), the Go check list in `TestDetectAndAcceptanceCommand` in `contract/config_test.go`, and the recorded Detect results of `project/testdata/golden.json` (and `project/testdata/parity.json` only if a recorded Detect result pins it), regenerated with the documented `go test ./... -update` and reviewed with `git diff -- project/testdata`, not edited by hand.

## Decisions
- The detected Go test check command is exactly `go test -vet=off ./...`, and for `cli/go.mod` exactly `(cd cli && go test -vet=off ./...)`; the vet check stays as the only vet, so each module is vetted once. (decision: D1, round 1) (constraint: the vet check of every detected module keeps running `go vet ./...` or `(cd cli && go vet ./...)`) (constraint: the test check is still emitted for every module) (evidence: project/detect.go; project/detect_test.go) (source: request)
- Only the Run string of the `-test` check changes; names, order, format and vet commands, `go mod download` setup and `gofmt -w .` fix commands are unchanged. (decision: D2, round 1) (constraint: Setup and Fix keep their exact values for root and cli modules) (evidence: project/detect.go) (source: request)
- Besides `project/detect_test.go`, the same old command is pinned by `contract/config_test.go` and the Detect results in `project/testdata/golden.json`, so the Build updates those too, regenerating the golden with `go test ./... -update`. (decision: D3, round 1) (evidence: project/detect_test.go; contract/config_test.go; project/testdata/golden.json; README.md) (assumption: a grep found Detect results with `go test ./...` in golden.json and one embedded recorded input in parity.json; the Build confirms by running the tests, and older Intents' historical acceptance features are not edited or re-run) (source: request)
- Acceptance drives the real exported `project.Detect` through the existing `features/steps/bundler_detect_probe` program, which writes the Detected result as JSON, and compares exact lists. (decision: D4, round 1) (evidence: features/steps/detect-go-vet-before-test__detect.js; features/steps/bundler_detect_probe/main.go) (source: request)

## Source comparison
- Addressed: acceptance 1, a tracked root go.mod gives checks go-format, go-vet, go-test with test command exactly `go test -vet=off ./...`; deleting the vet or test check is rejected (scenario "Given a committed root go.mod, detection returns a test check whose command is exactly `go test -vet=off ./...`").
- Addressed: acceptance 2, a tracked cli/go.mod and no root go.mod give `(cd cli && go test -vet=off ./...)`; dropping the wrapper or the flag is rejected (scenario "Given a committed `cli/go.mod` and no root go.mod, detection wraps the test command for the nested module").
- Addressed: acceptance 3, both manifests give go-root-test and go-cli-test with the new commands and go-root-vet and go-cli-vet unchanged (scenario "Given both a root go.mod and a `cli/go.mod`, detection names the checks per module").
- Addressed: acceptance 4, setup `go mod download` and fix `gofmt -w .` stay (scenario "Given a Go project, the detected fix and setup commands do not change").
- Addressed: updating `project/detect_test.go`; `contract/config_test.go` and `project/testdata/golden.json` are included because they pin the same command.
- Preserved literals: `detectGo`, `go test -vet=off ./...`, `(cd cli && go test -vet=off ./...)`, `go vet ./...`, `(cd cli && go vet ./...)`, `go-root-test`, `go-cli-test`, `go-root-vet`, `go-cli-vet`, `go mod download`, `gofmt -w .`, `cli/go.mod`.
- Omitted deliberately: any change to other detectors, the vet, format, setup or fix commands, or `kogen init`.

## Tests
- The Go test check command is `go test -vet=off ./...` (nested: wrapped in `(cd cli && ...)`), and vet stays: update `TestDetectGoModules` and the Go cases of the mixed-stack tables in `project/detect_test.go` (unit)
- Recorded Go check lists pin the same command: update `TestDetectAndAcceptanceCommand` in `contract/config_test.go` and regenerate the Detect results in `project/testdata/golden.json` through `go test ./... -update` (existing)
- The four requested outcomes through the real `project.Detect` entry point: the four scenarios of acceptance.feature, which run the existing built Go probe over `project.Detect` (scenario)

## Feasibility
- none
