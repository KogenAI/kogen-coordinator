# Stop Detect from adding a redundant Cargo build

Slug: detect-cargo-drop-redundant-build-check
Model: not applicable — deterministic transformation of the files map and tracked list, with no lifecycle state
Acceptance:
- .kogen/intents/detect-cargo-drop-redundant-build-check/acceptance.feature
- features/steps/detect-cargo-drop-redundant-build-check__detect.js

In `project/detect.go`, `detectCargo` (called by `project.Detect` for a tracked root `Cargo.toml`) adds three checks today: `cargo-format`, `cargo-build` (running `cargo build --all-targets`) and `cargo-test`. The build check only repeats the compilation that `cargo test` already does. After this change `detectCargo` adds only `cargo-format` and `cargo-test`, plus the optional `cargo-clippy` check when `clippy.toml` or `.clippy.toml` is tracked, and never a `cargo-build` check.

Unchanged: the check names `cargo-format`, `cargo-test`, `cargo-clippy`, their commands (`cargo fmt --check`, `cargo test`, `cargo clippy --all-targets -- -D warnings`), their order (format, test, clippy), the setup commands (`cargo fetch --locked` with a tracked `Cargo.lock`, otherwise `cargo fetch`), the fix command `cargo fmt`, the protected config files, and every other detector.

The obsolete form is removed completely: no `cargo-build` check and no `cargo build --all-targets` command is produced, with no option or alias to bring it back. The Build updates the existing Cargo expectations in `project/detect_test.go` that cover the retired check, and adds no second test for the same behavior: `TestDetectCargo` (its `cargoChecks` list drops the `cargo-build` entry) and the mixed-stack table case "cargo before python and gradle after" (drop its `cargo-build` entry). The other mixed-stack cases (go, mix) reuse `cargoChecks` and follow from that edit. `.kogen/project.yaml`, `project/testdata` and the existing files under `.kogen/intents` are not edited.

## Decisions
- Remove the `cargo-build` check from the one `d.Checks = append(...)` call in `detectCargo`; keep `cargo-format`, `cargo-test`, the conditional `cargo-clippy`, the setup and fix commands and protect list as they are. (decision: D1, round 1) (constraint: no cargo-build check or `cargo build` command is ever produced) (constraint: clippy stays when clippy.toml or .clippy.toml is tracked) (evidence: project/detect.go; project/detect_test.go) (source: request)
- Update only `TestDetectCargo` and the mixed-stack "cargo before python and gradle after" case in `project/detect_test.go`; no other file pins the check (the repository's only `cargo-build` mentions are in detect.go, detect_test.go and older Intents' historical features, which are not edited and are assumed not re-run). (decision: D2, round 1) (evidence: project/detect_test.go; .kogen/intents/detect-go-drop-redundant-build-check/intent.md) (assumption: older Intents' historical acceptance features quoting cargo-build are not re-run as part of this change) (source: request)
- Acceptance runs the exported `project.Detect` through the existing probe that the sibling Go Intent already uses, via a new step file of this Intent. (decision: D3, round 1) (evidence: features/steps/detect-go-drop-redundant-build-check__detect.js) (source: request)

## Source comparison
- Addressed: acceptance 1, tracked root `Cargo.toml` and `Cargo.lock` gives exactly `cargo-format` (`cargo fmt --check`) then `cargo-test` (`cargo test`), no build (scenario "A project with a tracked root Cargo.toml and Cargo.lock is detected").
- Addressed: acceptance 2, tracked `Cargo.toml` and `clippy.toml` gives exactly `cargo-format`, `cargo-test`, `cargo-clippy` with the unchanged clippy command; dropping clippy along with build is rejected (scenario "A project with a tracked Cargo.toml and a tracked clippy.toml is detected for its lint check").
- Addressed: acceptance 3, tracked `Cargo.toml` and `go.mod` gives no `cargo-build` name and no `cargo build` command, with `go-format`, `go-test`, `go-vet`, `cargo-format`, `cargo-test` in that order (scenario "A project with a tracked Cargo.toml and a tracked go.mod is detected").
- Addressed: acceptance 4, tracked `Cargo.toml` without `Cargo.lock` gives setup exactly `cargo fetch` and fix exactly `cargo fmt` (scenario "A project with a tracked Cargo.toml and no Cargo.lock is detected for its setup and fix commands").
- Addressed: updating the existing Cargo expectations in `project/detect_test.go` without a second test, in Tests below.
- Preserved literals: `cargo-format`, `cargo-build` (retired), `cargo-test`, `cargo-clippy`, `cargo build --all-targets` (retired), `cargo fmt --check`, `cargo test`, `cargo fetch`, `cargo fmt`, `clippy.toml`, `.clippy.toml`, `Cargo.toml`, `Cargo.lock`.
- Omitted deliberately: any change to other detectors, `.kogen/project.yaml`, `project/testdata` and existing Intents.

## Tests
- A tracked Cargo.toml yields cargo-format and cargo-test (plus cargo-clippy with a tracked clippy config) and no build check: update `cargoChecks` in `TestDetectCargo` in `project/detect_test.go` (unit)
- Mixed stacks that include Cargo no longer list `cargo-build`: update the "cargo before python and gradle after" case in `project/detect_test.go` (unit)
- The four requested outcomes through the real `project.Detect` entry point: the four scenarios of acceptance.feature, which run a built Go probe over `project.Detect` (scenario)

## Feasibility
- none
