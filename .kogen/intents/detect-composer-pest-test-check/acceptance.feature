Feature: Detect lists a Pest test check for Composer projects
  This feature covers project.Detect for a PHP project with a tracked composer.json: when its text names pestphp/pest the single composer-test check runs vendor/bin/pest, otherwise a phpunit/phpunit mention keeps vendor/bin/phpunit.

  Scenario: Given a tracked composer.json whose text names pestphp/pest and not phpunit/phpunit, Detect lists a check named composer-test
    When detect-composer-pest-test-check: Detect receives:
      """
      {"Files":{"composer.json":"{\"require-dev\":{\"pestphp/pest\":\"^3\"}}"},"Tracked":["composer.json","composer.lock"]}
      """
    Then detect-composer-pest-test-check: Check names are exactly:
      """
      ["composer-test"]
      """
    And detect-composer-pest-test-check: Check "composer-test" runs "vendor/bin/pest"

  Scenario: Given a tracked composer.json whose text names both pestphp/pest and phpunit/phpunit, Detect lists one test check that runs Pest
    When detect-composer-pest-test-check: Detect receives:
      """
      {"Files":{"composer.json":"{\"require-dev\":{\"phpunit/phpunit\":\"^11\",\"pestphp/pest\":\"^3\"}}"},"Tracked":["composer.json","composer.lock"]}
      """
    Then detect-composer-pest-test-check: Check names are exactly:
      """
      ["composer-test"]
      """
    And detect-composer-pest-test-check: Check "composer-test" runs "vendor/bin/pest"

  Scenario: Given a tracked composer.json whose text names only phpunit/phpunit, Detect still lists the PHPUnit test check
    When detect-composer-pest-test-check: Detect receives:
      """
      {"Files":{"composer.json":"{\"require-dev\":{\"phpunit/phpunit\":\"^11\"}}"},"Tracked":["composer.json","composer.lock"]}
      """
    Then detect-composer-pest-test-check: Check names are exactly:
      """
      ["composer-test"]
      """
    And detect-composer-pest-test-check: Check "composer-test" runs "vendor/bin/phpunit"

  Scenario: Given a composer.json that is present in the files but not in the tracked list and names pestphp/pest, Detect treats the project as not Composer
    When detect-composer-pest-test-check: Detect receives:
      """
      {"Files":{"composer.json":"{\"require-dev\":{\"pestphp/pest\":\"^3\"}}"},"Tracked":["README.md"]}
      """
    Then detect-composer-pest-test-check: Check names are exactly:
      """
      []
      """
    And detect-composer-pest-test-check: Setup is exactly:
      """
      []
      """
