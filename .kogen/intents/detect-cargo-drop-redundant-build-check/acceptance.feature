Feature: Detect adds no redundant Cargo build check
  This feature covers project.Detect for Cargo projects: the format, test and optional clippy checks stay and the build check is gone.

  Scenario: A project with a tracked root Cargo.toml and Cargo.lock is detected
    When detect-cargo-drop-redundant-build-check: Detect receives:
      """
      {"Files":{"Cargo.toml":"[package]\nname = \"app\"\n"},"Tracked":["Cargo.toml","Cargo.lock","src/main.rs"]}
      """
    Then detect-cargo-drop-redundant-build-check: the checks are exactly:
      """
      [{"Name":"cargo-format","Run":"cargo fmt --check"},{"Name":"cargo-test","Run":"cargo test"}]
      """
    And detect-cargo-drop-redundant-build-check: no check is named cargo-build and none runs cargo build

  Scenario: A project with a tracked Cargo.toml and a tracked clippy.toml is detected for its lint check
    When detect-cargo-drop-redundant-build-check: Detect receives:
      """
      {"Files":{"Cargo.toml":"[package]\nname = \"app\"\n"},"Tracked":["Cargo.toml","clippy.toml"]}
      """
    Then detect-cargo-drop-redundant-build-check: the checks are exactly:
      """
      [{"Name":"cargo-format","Run":"cargo fmt --check"},{"Name":"cargo-test","Run":"cargo test"},{"Name":"cargo-clippy","Run":"cargo clippy --all-targets -- -D warnings"}]
      """
    And detect-cargo-drop-redundant-build-check: no check is named cargo-build and none runs cargo build

  Scenario: A project with a tracked Cargo.toml and a tracked go.mod is detected
    When detect-cargo-drop-redundant-build-check: Detect receives:
      """
      {"Files":{"go.mod":"module example.invalid/app\n","Cargo.toml":"[package]\nname = \"app\"\n"},"Tracked":["go.mod","Cargo.toml"]}
      """
    Then detect-cargo-drop-redundant-build-check: no check is named cargo-build and none runs cargo build
    And detect-cargo-drop-redundant-build-check: the check names are exactly:
      """
      ["go-format","go-test","go-vet","cargo-format","cargo-test"]
      """

  Scenario: A project with a tracked Cargo.toml and no Cargo.lock is detected for its setup and fix commands
    When detect-cargo-drop-redundant-build-check: Detect receives:
      """
      {"Files":{"Cargo.toml":"[package]\nname = \"app\"\n"},"Tracked":["Cargo.toml"]}
      """
    Then detect-cargo-drop-redundant-build-check: the setup and fix commands are exactly:
      """
      {"Setup":["cargo fetch"],"Fix":["cargo fmt"]}
      """
