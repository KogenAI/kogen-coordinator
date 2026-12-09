Feature: Detect adds a PHP-CS-Fixer check, fix command and protected config for Composer projects
  This feature covers project.Detect for a PHP project with a tracked composer.json: when its text mentions friendsofphp/php-cs-fixer, a composer-format check, the fix command vendor/bin/php-cs-fixer fix and protection of the tracked fixer config files are detected.

  Scenario: Given a tracked composer.json naming friendsofphp/php-cs-fixer and a tracked composer.lock, Detect lists a check named composer-format running the dry-run command
    When detect-composer-php-cs-fixer-check-and-fix: Detect receives:
      """
      {"Files":{"composer.json":"{\"require-dev\":{\"friendsofphp/php-cs-fixer\":\"^3\"}}","composer.lock":"{}"},"Tracked":["composer.json","composer.lock"]}
      """
    Then detect-composer-php-cs-fixer-check-and-fix: Check names are exactly:
      """
      ["composer-format"]
      """
    And detect-composer-php-cs-fixer-check-and-fix: Check "composer-format" runs "vendor/bin/php-cs-fixer fix --dry-run --diff"

  Scenario: Given a tracked composer.json naming friendsofphp/php-cs-fixer, the fix list holds the fixer command once
    When detect-composer-php-cs-fixer-check-and-fix: Detect receives:
      """
      {"Files":{"composer.json":"{\"require-dev\":{\"friendsofphp/php-cs-fixer\":\"^3\"}}"},"Tracked":["composer.json"]}
      """
    Then detect-composer-php-cs-fixer-check-and-fix: Fix is exactly:
      """
      ["vendor/bin/php-cs-fixer fix"]
      """

  Scenario: Given a tracked composer.json naming friendsofphp/php-cs-fixer, Detect protects the tracked fixer config files and no untracked one
    When detect-composer-php-cs-fixer-check-and-fix: Detect receives:
      """
      {"Files":{"composer.json":"{\"require-dev\":{\"friendsofphp/php-cs-fixer\":\"^3\"}}",".php-cs-fixer.dist.php":"<?php\n",".php-cs-fixer.php":"<?php\n"},"Tracked":["composer.json",".php-cs-fixer.dist.php",".php-cs-fixer.php"]}
      """
    Then detect-composer-php-cs-fixer-check-and-fix: Protect is exactly:
      """
      [".php-cs-fixer.dist.php",".php-cs-fixer.php"]
      """
    When detect-composer-php-cs-fixer-check-and-fix: Detect receives:
      """
      {"Files":{"composer.json":"{\"require-dev\":{\"friendsofphp/php-cs-fixer\":\"^3\"}}",".php-cs-fixer.dist.php":"<?php\n",".php-cs-fixer.php":"<?php\n"},"Tracked":["composer.json",".php-cs-fixer.dist.php"]}
      """
    Then detect-composer-php-cs-fixer-check-and-fix: Protect is exactly:
      """
      [".php-cs-fixer.dist.php"]
      """

  Scenario: Given a tracked composer.json naming only phpunit/phpunit, Detect adds no format check and no fix command
    When detect-composer-php-cs-fixer-check-and-fix: Detect receives:
      """
      {"Files":{"composer.json":"{\"require-dev\":{\"phpunit/phpunit\":\"^11\"}}"},"Tracked":["composer.json","composer.lock"]}
      """
    Then detect-composer-php-cs-fixer-check-and-fix: Check names are exactly:
      """
      ["composer-test"]
      """
    And detect-composer-php-cs-fixer-check-and-fix: Fix is exactly:
      """
      []
      """
