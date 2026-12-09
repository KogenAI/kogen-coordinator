Feature: Protect a tracked .clippy.toml in Rust detection
  This feature checks the protected paths Detect returns for a Rust project.

  Scenario: Given a project whose committed root has a Cargo.toml and a tracked .clippy.toml, when Detect runs, the .clippy.toml file is listed among the protected paths
    Given protect-cargo-dot-clippy-toml: a project whose committed root tracks "Cargo.toml,.clippy.toml"
    When protect-cargo-dot-clippy-toml: Detect runs
    Then protect-cargo-dot-clippy-toml: the protected paths contain ".clippy.toml"
    And protect-cargo-dot-clippy-toml: the check names are exactly "cargo-format,cargo-test,cargo-clippy"

  Scenario: Given a project with a Cargo.toml and a tracked clippy.toml but no .clippy.toml, when Detect runs, the protected paths list clippy.toml and not .clippy.toml
    Given protect-cargo-dot-clippy-toml: a project whose committed root tracks "Cargo.toml,clippy.toml"
    When protect-cargo-dot-clippy-toml: Detect runs
    Then protect-cargo-dot-clippy-toml: the protected paths contain "clippy.toml"
    And protect-cargo-dot-clippy-toml: the protected paths do not contain ".clippy.toml"

  Scenario: Given a project with a Cargo.toml and no clippy configuration tracked at all, when Detect runs, no clippy check, no clippy fix command and no clippy protected path appear
    Given protect-cargo-dot-clippy-toml: a project whose committed root tracks "Cargo.toml"
    When protect-cargo-dot-clippy-toml: Detect runs
    Then protect-cargo-dot-clippy-toml: the check names are exactly "cargo-format,cargo-test"
    And protect-cargo-dot-clippy-toml: the fix commands are exactly "cargo fmt"
    And protect-cargo-dot-clippy-toml: the protected paths are empty
