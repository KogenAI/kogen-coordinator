Feature: Detect adds a fix command from an npm lint:fix script
  This feature covers project.Detect for a root package.json: a string lint:fix script with a non-blank body adds the chosen package manager's run command on lint:fix to the detected fix list, and nothing else does.

  Scenario: A package.json with a `lint:fix` script and a tracked package-lock.json is detected
    When detect-npm-lint-fix-script-command: Detect receives:
      """
      {"Files":{"package.json":"{\"scripts\":{\"lint\":\"eslint .\",\"lint:fix\":\"eslint . --fix\"}}"},"Tracked":["package.json","package-lock.json"]}
      """
    Then detect-npm-lint-fix-script-command: Fix commands are exactly:
      """
      ["npm run lint:fix"]
      """

  Scenario: A package.json with a `lint:fix` script and only a tracked yarn.lock is detected
    When detect-npm-lint-fix-script-command: Detect receives:
      """
      {"Files":{"package.json":"{\"scripts\":{\"lint:fix\":\"eslint . --fix\"}}"},"Tracked":["package.json","yarn.lock"]}
      """
    Then detect-npm-lint-fix-script-command: Fix commands are exactly:
      """
      ["yarn run lint:fix"]
      """

  Scenario: A package.json with a `lint` script but no `lint:fix` script is detected
    When detect-npm-lint-fix-script-command: Detect receives:
      """
      {"Files":{"package.json":"{\"scripts\":{\"lint\":\"eslint .\"}}"},"Tracked":["package.json","package-lock.json"]}
      """
    Then detect-npm-lint-fix-script-command: Fix commands are exactly:
      """
      []
      """

  Scenario: A package.json whose `lint:fix` script body is only whitespace is detected
    When detect-npm-lint-fix-script-command: Detect receives:
      """
      {"Files":{"package.json":"{\"scripts\":{\"lint\":\"eslint .\",\"lint:fix\":\" \\n  \"}}"},"Tracked":["package.json","package-lock.json"]}
      """
    Then detect-npm-lint-fix-script-command: Fix commands are exactly:
      """
      []
      """
