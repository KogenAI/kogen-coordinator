# Stop Detect from adding a redundant Go build check

Slug: detect-go-drop-redundant-build-check
Model: not applicable — deterministic transformation of the files map and tracked list, with no lifecycle state
Acceptance:
- .kogen/intents/detect-go-drop-redundant-build-check/acceptance.feature
- features/steps/detect-go-drop-redundant-build-check__detect.js

In `project/detect.go`, `detectGo` (the function behind `project.Detect` that handles a tracked root `go.mod` and a tracked `cli/go.mod`) adds four checks per module today: format, test, vet and build. The build check (`go build -o /dev/null ./...`) only repeats the compile that `go vet ./...` and `go test ./...` already do. After this change `detectGo` adds only the format, test and vet checks per module and no build check, for the root module, for the nested `cli` module, and when both are present.

Unchanged: the check names `go-format`, `go-test`, `go-vet` (single module) or `go-root-*` / `go-cli-*` (both modules), their commands, the `(cd cli && ...)` wrapping of the nested module, the order (format, test, vet, root before cli), the setup commands (`go mod download`, `(cd cli && go mod download)`), and every other detector.

The obsolete form is removed completely: no `go-build`, `go-root-build` or `go-cli-build` check and no `go build -o /dev/null ./...` command is produced, with no option or alias to bring it back. The Build removes the build entries from the existing Go detection tests and recorded expectations that cover the retired check, and does not add a second test for the same behavior:
- `TestDetectGoModules` and `TestDetectGoNeedsTrackedManifest` in `project/detect_test.go`: expect three checks per module (six names for both modules) and the `want` list without `go-build`.
- The `go`-containing table cases in `project/detect_test.go` that spell out `go-build` (Bundler, Cargo, Python, Composer, Gradle and Maven mixed-stack cases).
- `TestDetectAndAcceptanceCommand` in `contract/config_test.go`: drop `go-build=go build -o /dev/null ./...` from the expected checks.
- The recorded Detect results of `project/testdata/golden.json` that hold `go-build`, regenerated with the documented `go test ./... -update` and reviewed with `git diff -- project/testdata` (the README's golden procedure), not edited by hand. `project/testdata/parity.json` records inputs, not Detect results, and is not changed.

## Decisions
- Remove the build check for both Go layouts in one place, inside the per-module loop of `detectGo`, so the root module, the `cli` module and the both-modules case all lose it together. (evidence: project/detect.go) (source: request)
- Keep the format, test and vet checks, their names and commands, and the setup commands exactly as they are; only the build check is removed. (evidence: project/detect.go; project/detect_test.go) (source: request)
- Update the stale expectations in `contract/config_test.go` and the Detect results recorded in `project/testdata/golden.json`, because they pin the removed check; the golden is regenerated with `go test ./... -update` as the README prescribes. (evidence: contract/config_test.go; project/golden_test.go; README.md) (source: request)
- Older Intents' own acceptance features under `.kogen/intents/` that quote `go-build` are historical records of their own deliveries and are not edited. (evidence: .kogen/intents/coord-detect-cargo/acceptance.feature) (assumption: those historical features are not re-run as part of this change) (source: request)
- Remove the build check inside the per-module loop of detectGo so root, cli and both-module cases lose it together; keep format, test, vet and setup. (decision: D1, round 1) (constraint: No go-build, go-root-build or go-cli-build check remains) (constraint: setup commands unchanged) (evidence: project/detect.go; project/detect_test.go) (source: request)
- Also update contract/config_test.go and regenerate project/testdata/golden.json Detect results with go test ./... -update, since they pin the removed check. (decision: D2, round 1) (evidence: contract/config_test.go; project/golden_test.go; README.md) (assumption: Older Intents' historical acceptance features quoting go-build are not edited and assumed not re-run.) (source: request)

## Source comparison
- Addressed: acceptance 1, root `go.mod` only gives exactly `go-format`, `go-test`, `go-vet`, none with a build command (scenario "A project with only a tracked root go.mod is detected").
- Addressed: acceptance 2, `cli/go.mod` only gives exactly the same three names, each run wrapped `(cd cli && ...)`, with no build check; a root-only removal is rejected (scenario "A project with only a tracked cli/go.mod is detected").
- Addressed: acceptance 3, both manifests give exactly `go-root-format`, `go-root-test`, `go-root-vet`, `go-cli-format`, `go-cli-test`, `go-cli-vet`, and no name ends in build; removing vet or test as well is rejected (scenario "A project with both a tracked root go.mod and a tracked cli/go.mod is detected").
- Addressed: acceptance 4, the setup list for a tracked root `go.mod` is still the single `go mod download`; emptying the Go results is rejected (scenario "A project with a tracked root go.mod is detected for its setup commands").
- Addressed: the request's "update the existing Go detection tests in project/detect_test.go" is in Tests below; the two other pinned places (contract and golden) are included because they fail otherwise.
- Preserved literals: `go-format`, `go-test`, `go-vet`, `go-root-*`, `go-cli-*`, `go mod download`, `go build -o /dev/null ./...` (the retired command), `go.mod`, `cli/go.mod`.
- Omitted deliberately: any change to Mix, npm, Bundler, Cargo, Python, Composer, Gradle or Maven detection, and to `kogen init`.

## Tests
- A tracked root or `cli` go.mod yields exactly the format, test and vet checks and no build check: update `TestDetectGoModules` and `TestDetectGoNeedsTrackedManifest` in `project/detect_test.go` (unit)
- Both modules yield exactly six checks in order go-root-format, go-root-test, go-root-vet, go-cli-format, go-cli-test, go-cli-vet, with setup still two download commands: update `TestDetectGoModules` (unit)
- Mixed-stack tables that include Go no longer list `go-build`: update the `go` cases in `project/detect_test.go`, `TestDetectAndAcceptanceCommand` in `contract/config_test.go` and the recorded Detect results in `project/testdata/golden.json` through `go test ./... -update` (existing)
- The four requested outcomes through the real `project.Detect` entry point: the four scenarios of acceptance.feature, which run a built Go probe over `project.Detect` (scenario)

## Feasibility
- none
