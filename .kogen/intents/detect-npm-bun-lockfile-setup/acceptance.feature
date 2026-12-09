Feature: Detect selects Bun from a tracked Bun lockfile
  This feature covers project.Detect for package.json projects: a tracked bun.lock or bun.lockb, with no other tracked npm-family lockfile, selects Bun for setup, checks and the lint fix command.

  Scenario: Given a package.json with a test script and a tracked bun.lock only, Detect returns setup `bun install --frozen-lockfile`
    When detect-npm-bun-lockfile-setup: Detect receives:
      """
      {"Files":{"package.json":"{\"scripts\":{\"test\":\"jest\"}}"},"Tracked":["package.json","bun.lock"]}
      """
    Then detect-npm-bun-lockfile-setup: Setup is exactly:
      """
      ["bun install --frozen-lockfile"]
      """

  Scenario: Given a package.json with test and lint scripts and a tracked bun.lockb only, Detect returns the checks with Run values `bun run test` and `bun run lint`
    When detect-npm-bun-lockfile-setup: Detect receives:
      """
      {"Files":{"package.json":"{\"scripts\":{\"test\":\"jest\",\"lint\":\"eslint .\"}}"},"Tracked":["package.json","bun.lockb"]}
      """
    Then detect-npm-bun-lockfile-setup: Check runs are exactly:
      """
      ["bun run test","bun run lint"]
      """

  Scenario: Given a package.json with a lint:fix script and a tracked bun.lock only, Detect returns the fix command `bun run lint:fix`
    When detect-npm-bun-lockfile-setup: Detect receives:
      """
      {"Files":{"package.json":"{\"scripts\":{\"lint:fix\":\"eslint . --fix\"}}"},"Tracked":["package.json","bun.lock"]}
      """
    Then detect-npm-bun-lockfile-setup: Fix is exactly:
      """
      ["bun run lint:fix"]
      """

  Scenario: Given a package.json with a test script and both a tracked bun.lock and a tracked package-lock.json, Detect keeps the npm behaviour
    When detect-npm-bun-lockfile-setup: Detect receives:
      """
      {"Files":{"package.json":"{\"scripts\":{\"test\":\"jest\"}}"},"Tracked":["package.json","bun.lock","package-lock.json"]}
      """
    Then detect-npm-bun-lockfile-setup: Setup is exactly:
      """
      ["npm ci --no-audit --no-fund"]
      """
    And detect-npm-bun-lockfile-setup: Check runs are exactly:
      """
      ["npm run test"]
      """
