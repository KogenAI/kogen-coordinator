# Protect a tracked .clippy.toml in Rust detection

Slug: protect-cargo-dot-clippy-toml
Model: not applicable — Detect is a deterministic transformation of the files map and tracked list, with no lifecycle state
Acceptance:
- .kogen/intents/protect-cargo-dot-clippy-toml/acceptance.feature
- features/steps/protect-cargo-dot-clippy-toml__detect.js
- features/steps/protect-cargo-dot-clippy-toml__driver/main.go

The Cargo branch of `Detect` in `project/detect.go` (`detectCargo`) already adds the `cargo-clippy` check and the clippy fix command when `clippy.toml` or `.clippy.toml` is tracked, but its protected-file list names only `rustfmt.toml`, `.rustfmt.toml` and `clippy.toml`. A project whose only clippy configuration is a tracked `.clippy.toml` therefore gets a clippy check whose configuration the Build may edit to make it pass. After this change a tracked `.clippy.toml` is also protected. Nothing is removed or replaced: the clippy check and fix conditions, the existing protected names and their order, and every other detector are unchanged. `.clippy.toml` is protected only when it is tracked; it is appended after `clippy.toml` in the protected list.

The existing `TestDetectCargo` cases in `project/detect_test.go` are extended: the `hidden configs` and `all configs` expectations now include `.clippy.toml` in `Protect`, and a case with only `Cargo.toml` and `.clippy.toml` tracked is added.

## Decisions
- Add `.clippy.toml` to the protected-file list in `detectCargo`, after `clippy.toml`, kept under the same "tracked" membership test as the other names, so it is protected only when tracked. (evidence: project/detect.go; project/detect_test.go) (source: request)
- A tracked `clippy.toml` without `.clippy.toml` protects `clippy.toml` and not `.clippy.toml`; a Cargo project with no clippy configuration tracked has no clippy check, no clippy fix command and no protected path. (evidence: project/detect.go) (source: request)
- The acceptance steps drive the exported `project.Detect` through a small Go driver owned by this Intent (reading `{"Files":..., "Tracked":...}` JSON from stdin), rather than reusing another Intent's step files. (evidence: features/steps/bundler_detect_probe/main.go) (source: request)
- Add .clippy.toml to detectCargo's protected list after clippy.toml, protected only when tracked (decision: D1, round 1) (constraint: not protected when untracked) (constraint: existing names and order unchanged) (evidence: project/detect.go; project/detect_test.go) (source: request)

## Source comparison
- Addressed: acceptance item 1 (tracked `.clippy.toml` is protected) is the first scenario; it fails on the current tree.
- Addressed: acceptance item 2 (tracked `clippy.toml` only: `clippy.toml` protected, `.clippy.toml` not) is the second scenario; it rejects an implementation that protects both names whenever one is tracked.
- Addressed: acceptance item 3 (no clippy configuration tracked: only `cargo-format` and `cargo-test` checks, no clippy fix command, empty protected list) is the third scenario; it rejects protecting `.clippy.toml` unconditionally.
- Literals preserved: `.clippy.toml`, `clippy.toml`, `rustfmt.toml`, `.rustfmt.toml`, `Cargo.toml`, `cargo-format`, `cargo-test`, `cargo-clippy`.
- Omitted deliberately: any change to the clippy check or fix conditions, to detection of other languages, or to `kogen init`.

## Tests
- A tracked `.clippy.toml` is protected, only when tracked, alongside the existing names in order: extend TestDetectCargo in project/detect_test.go (`hidden configs`, `all configs` and a new `.clippy.toml only` case) (unit)
- Tracked `.clippy.toml`, tracked `clippy.toml` only, and no clippy configuration give the three requested protected lists: the three acceptance scenarios through the exported Detect (scenario)
- Existing Detect, contract and golden tests stay as they are: the project's configured go-test check (existing)

## Feasibility
- none
