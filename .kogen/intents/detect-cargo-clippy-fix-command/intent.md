# Detect a clippy fix command for Rust projects

Slug: detect-cargo-clippy-fix-command
Model: not applicable — deterministic transformation of the files map and tracked list, with no lifecycle state
Acceptance:
- .kogen/intents/detect-cargo-clippy-fix-command/acceptance.feature
- features/steps/detect-cargo-clippy-fix-command__detect.js

In `project/detect.go`, `detectCargo` (behind `project.Detect`) adds a `cargo-clippy` check when a root `clippy.toml` or `.clippy.toml` is tracked, but adds no matching fix command. After this change, exactly when `detectCargo` adds the `cargo-clippy` check, it also appends the command `cargo clippy --fix --allow-dirty --allow-staged --all-targets` to the `Fix` list of the detected result, after the `cargo fmt` command. A Rust project without a tracked clippy config gets no new fix command, and neither does a project whose `Cargo.toml` is not tracked.

Unchanged: setup commands, check names and commands, the `Protect` list, every other detector. `.kogen/project.yaml` is not edited. Nothing is removed and no option is added.

The Build adds coverage in `project/detect_test.go`: it updates the existing `TestDetectCargo` cases whose expected `Detected` contains the `cargo-clippy` check so they also expect the new `Fix` entry after `cargo fmt`, and keeps the cases without a clippy check expecting only `cargo fmt`.

## Decisions
- Append `cargo clippy --fix --allow-dirty --allow-staged --all-targets` inside the existing `if` of `detectCargo` that appends the `cargo-clippy` check, so the fix is added exactly when that check is added, once, and after `cargo fmt`. (constraint: Fix gains exactly one entry `cargo clippy --fix --allow-dirty --allow-staged --all-targets` after `cargo fmt` whenever cargo-clippy is detected) (constraint: no clippy Fix entry without a tracked clippy.toml or .clippy.toml, or without a tracked Cargo.toml) (evidence: project/detect.go) (source: request)
- Update the clippy cases of `TestDetectCargo` and leave `.kogen/project.yaml` untouched. (evidence: project/detect_test.go) (source: request)
- Acceptance drives the real exported `project.Detect` through the existing `features/steps/bundler_detect_probe` program, which writes the Detected result as JSON, and compares `Fix` and the check names. (decision: D3, round 1) (evidence: features/steps/bundler_detect_probe/main.go; features/steps/detect-python-ruff-fix-command__detect.js) (source: request)
- Append the clippy fix command inside the existing if of detectCargo that adds the cargo-clippy check, after cargo fmt (decision: D1, round 1) (constraint: Fix gains exactly one entry after cargo fmt whenever cargo-clippy is detected) (constraint: no clippy Fix entry without tracked clippy config or tracked Cargo.toml) (evidence: project/detect.go; project/detect_test.go) (source: request)
- Acceptance drives project.Detect through the existing bundler_detect_probe program (decision: D2, round 1) (evidence: features/steps/bundler_detect_probe/main.go) (assumption: Controls patches were checked with git apply against a scratch copy only; acceptance was not run.) (source: request)

## Source comparison
- Addressed: acceptance 1, tracked Cargo.toml plus tracked clippy.toml yields Fix exactly `cargo fmt` then `cargo clippy --fix --allow-dirty --allow-staged --all-targets` (first scenario).
- Addressed: acceptance 2, tracked `.clippy.toml` yields the same Fix and still the cargo-clippy check (second scenario).
- Addressed: acceptance 3, no clippy config yields Fix exactly `cargo fmt` and no cargo-clippy check (third scenario).
- Addressed: acceptance 4, an untracked clippy.toml, or clippy.toml without a Cargo.toml, yields no Fix command containing `clippy` (fourth scenario).
- Preserved literals: `cargo clippy --fix --allow-dirty --allow-staged --all-targets`, `cargo fmt`, `cargo-clippy`, `detectCargo`, `project/detect.go`, `project/detect_test.go`.

## Tests
- A Rust project with a tracked clippy.toml or .clippy.toml (also both) gets Fix `cargo fmt` then the clippy fix; projects without tracked clippy config get only `cargo fmt`: update the clippy cases of `TestDetectCargo` in `project/detect_test.go` (unit)
- The four requested outcomes through the real `project.Detect` entry point: the four scenarios of acceptance.feature, which run a built Go probe over `project.Detect` (scenario)

## Feasibility
- none
