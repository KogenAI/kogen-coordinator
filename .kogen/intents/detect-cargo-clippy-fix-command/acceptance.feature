Feature: Detect adds a clippy fix command for Rust projects with clippy configured
  This feature covers project.Detect for Rust projects: under the condition that adds the cargo-clippy check, the fix command cargo clippy --fix --allow-dirty --allow-staged --all-targets is also detected after cargo fmt.

  Scenario: A Rust project with a tracked Cargo.toml and a tracked clippy.toml gets a clippy fix command
    When detect-cargo-clippy-fix-command: Detect receives:
      """
      {"Files":{"Cargo.toml":"[package]\nname = \"demo\"\n","clippy.toml":"msrv = \"1.70\"\n"},"Tracked":["Cargo.toml","clippy.toml"]}
      """
    Then detect-cargo-clippy-fix-command: Check names are exactly:
      """
      ["cargo-format","cargo-test","cargo-clippy"]
      """
    And detect-cargo-clippy-fix-command: Fix is exactly:
      """
      ["cargo fmt","cargo clippy --fix --allow-dirty --allow-staged --all-targets"]
      """

  Scenario: A Rust project with a tracked Cargo.toml and a tracked .clippy.toml also gets the clippy fix command
    When detect-cargo-clippy-fix-command: Detect receives:
      """
      {"Files":{"Cargo.toml":"[package]\nname = \"demo\"\n",".clippy.toml":"msrv = \"1.70\"\n"},"Tracked":["Cargo.toml",".clippy.toml"]}
      """
    Then detect-cargo-clippy-fix-command: Check names are exactly:
      """
      ["cargo-format","cargo-test","cargo-clippy"]
      """
    And detect-cargo-clippy-fix-command: Fix is exactly:
      """
      ["cargo fmt","cargo clippy --fix --allow-dirty --allow-staged --all-targets"]
      """

  Scenario: A Rust project with a tracked Cargo.toml and no clippy config adds no clippy fix
    When detect-cargo-clippy-fix-command: Detect receives:
      """
      {"Files":{"Cargo.toml":"[package]\nname = \"demo\"\n"},"Tracked":["Cargo.toml"]}
      """
    Then detect-cargo-clippy-fix-command: Check names are exactly:
      """
      ["cargo-format","cargo-test"]
      """
    And detect-cargo-clippy-fix-command: Fix is exactly:
      """
      ["cargo fmt"]
      """

  Scenario: A clippy.toml that is present but not tracked, or a project with no Cargo.toml, adds no clippy fix
    When detect-cargo-clippy-fix-command: Detect receives:
      """
      {"Files":{"Cargo.toml":"[package]\nname = \"demo\"\n","clippy.toml":"msrv = \"1.70\"\n"},"Tracked":["Cargo.toml"]}
      """
    Then detect-cargo-clippy-fix-command: Fix has no command containing clippy
    When detect-cargo-clippy-fix-command: Detect receives:
      """
      {"Files":{"clippy.toml":"msrv = \"1.70\"\n"},"Tracked":["clippy.toml"]}
      """
    Then detect-cargo-clippy-fix-command: Fix has no command containing clippy
