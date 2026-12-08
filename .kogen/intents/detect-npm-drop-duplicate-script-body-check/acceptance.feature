Feature: Detect adds no npm check that repeats another script's command
  This feature covers project.Detect for a package.json: a script whose trimmed body equals that of an earlier added script gets no check, and the first script in the order test, lint, typecheck, check keeps its check.

  Scenario: A package.json whose typecheck and check scripts both have the body `tsc --noEmit` is detected
    When detect-npm-drop-duplicate-script-body-check: Detect receives:
      """
      {"Files":{"package.json":"{\"scripts\":{\"typecheck\":\"tsc --noEmit\",\"check\":\"tsc --noEmit\"}}"},"Tracked":["package.json"]}
      """
    Then detect-npm-drop-duplicate-script-body-check: the checks are exactly:
      """
      [{"Name":"typecheck","Run":"npm run typecheck"}]
      """
    And detect-npm-drop-duplicate-script-body-check: no check is named "check"
    And detect-npm-drop-duplicate-script-body-check: no check is named "npm-check"

  Scenario: A package.json whose test and lint scripts have different bodies is detected
    When detect-npm-drop-duplicate-script-body-check: Detect receives:
      """
      {"Files":{"package.json":"{\"scripts\":{\"test\":\"jest\",\"lint\":\"eslint .\"}}"},"Tracked":["package.json"]}
      """
    Then detect-npm-drop-duplicate-script-body-check: the checks are exactly:
      """
      [{"Name":"test","Run":"npm run test"},{"Name":"lint","Run":"npm run lint"}]
      """

  Scenario: A package.json whose lint and check scripts have the same body apart from surrounding whitespace is detected
    When detect-npm-drop-duplicate-script-body-check: Detect receives:
      """
      {"Files":{"package.json":"{\"scripts\":{\"lint\":\"eslint .\",\"check\":\"  eslint .\\n\"}}"},"Tracked":["package.json"]}
      """
    Then detect-npm-drop-duplicate-script-body-check: the checks are exactly:
      """
      [{"Name":"lint","Run":"npm run lint"}]
      """
    And detect-npm-drop-duplicate-script-body-check: no check is named "check"

  Scenario: A package.json with test, lint and check scripts that all share one body is detected
    When detect-npm-drop-duplicate-script-body-check: Detect receives:
      """
      {"Files":{"package.json":"{\"scripts\":{\"check\":\"vitest run\",\"lint\":\"vitest run\",\"test\":\"vitest run\"}}"},"Tracked":["package.json"]}
      """
    Then detect-npm-drop-duplicate-script-body-check: the checks are exactly:
      """
      [{"Name":"test","Run":"npm run test"}]
      """
    And detect-npm-drop-duplicate-script-body-check: no check is named "lint"
    And detect-npm-drop-duplicate-script-body-check: no check is named "check"
