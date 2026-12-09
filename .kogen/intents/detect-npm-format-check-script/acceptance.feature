Feature: Detect adds a format-check from an npm format:check script
  This feature covers project.Detect for a root package.json: a string script named format:check becomes a check named format-check that runs the chosen package manager's run command on format:check, listed after the four existing script checks and skipped when its trimmed body repeats a body already added.

  Scenario: A package.json with a `format:check` script of `prettier --check .` and a `lint` script of `eslint .`, tracked with package-lock.json, is detected
    When detect-npm-format-check-script: Detect receives:
      """
      {"Files":{"package.json":"{\"scripts\":{\"format:check\":\"prettier --check .\",\"lint\":\"eslint .\"}}"},"Tracked":["package.json","package-lock.json"]}
      """
    Then detect-npm-format-check-script: Check names are exactly:
      """
      ["lint","format-check"]
      """
    And detect-npm-format-check-script: Check "format-check" runs "npm run format:check"

  Scenario: A package.json with a `format:check` script, tracked with yarn.lock only, is detected
    When detect-npm-format-check-script: Detect receives:
      """
      {"Files":{"package.json":"{\"scripts\":{\"format:check\":\"prettier --check .\"}}"},"Tracked":["package.json","yarn.lock"]}
      """
    Then detect-npm-format-check-script: Check names are exactly:
      """
      ["format-check"]
      """
    And detect-npm-format-check-script: Check "format-check" runs "yarn run format:check"

  Scenario: A package.json whose `format:check` script body is the same as its `lint` script body once trimmed of surrounding whitespace is detected
    When detect-npm-format-check-script: Detect receives:
      """
      {"Files":{"package.json":"{\"scripts\":{\"lint\":\"eslint .\",\"format:check\":\"  eslint .\\n\"}}"},"Tracked":["package.json","package-lock.json"]}
      """
    Then detect-npm-format-check-script: Check names are exactly:
      """
      ["lint"]
      """

  Scenario: A package.json whose `format:check` value is the number 1, or whose scripts hold only a `format` script of `prettier --write .`, is detected
    When detect-npm-format-check-script: Detect receives:
      """
      {"Files":{"package.json":"{\"scripts\":{\"format:check\":1}}"},"Tracked":["package.json","package-lock.json"]}
      """
    Then detect-npm-format-check-script: Check names are exactly:
      """
      []
      """
    When detect-npm-format-check-script: Detect receives:
      """
      {"Files":{"package.json":"{\"scripts\":{\"format\":\"prettier --write .\"}}"},"Tracked":["package.json","package-lock.json"]}
      """
    Then detect-npm-format-check-script: Check names are exactly:
      """
      []
      """
