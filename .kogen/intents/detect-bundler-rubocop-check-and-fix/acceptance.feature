Feature: Detect adds a RuboCop check, fix command and protected config for Bundler projects
  This feature covers project.Detect for a Ruby project with a tracked Gemfile and Gemfile.lock: when the Gemfile text mentions rubocop, a bundler-lint check, the fix command bundle exec rubocop -a and, with a tracked .rubocop.yml, protection of that file are detected.

  Scenario: Given a tracked Gemfile whose text contains the gem line `gem "rubocop"` and a tracked Gemfile.lock, Detect lists a check named bundler-lint whose command is `bundle exec rubocop`
    When detect-bundler-rubocop-check-and-fix: Detect receives:
      """
      {"Files":{"Gemfile":"source \"https://rubygems.org\"\ngem \"rubocop\"\n","Gemfile.lock":"GEM\n"},"Tracked":["Gemfile","Gemfile.lock"]}
      """
    Then detect-bundler-rubocop-check-and-fix: Check names are exactly:
      """
      ["bundler-lint"]
      """
    And detect-bundler-rubocop-check-and-fix: Check "bundler-lint" runs "bundle exec rubocop"

  Scenario: Given the same Gemfile mentioning rubocop, the detected fix commands include `bundle exec rubocop -a`
    When detect-bundler-rubocop-check-and-fix: Detect receives:
      """
      {"Files":{"Gemfile":"source \"https://rubygems.org\"\ngem \"rubocop\"\n","Gemfile.lock":"GEM\n"},"Tracked":["Gemfile","Gemfile.lock"]}
      """
    Then detect-bundler-rubocop-check-and-fix: Fix is exactly:
      """
      ["bundle exec rubocop -a"]
      """

  Scenario: Given a Gemfile mentioning rubocop, a Gemfile.lock and a tracked .rubocop.yml, Detect protects .rubocop.yml; given the same without .rubocop.yml tracked, it protects nothing
    When detect-bundler-rubocop-check-and-fix: Detect receives:
      """
      {"Files":{"Gemfile":"source \"https://rubygems.org\"\ngem \"rubocop\"\n","Gemfile.lock":"GEM\n",".rubocop.yml":"AllCops:\n  NewCops: enable\n"},"Tracked":["Gemfile","Gemfile.lock",".rubocop.yml"]}
      """
    Then detect-bundler-rubocop-check-and-fix: Protect is exactly:
      """
      [".rubocop.yml"]
      """
    When detect-bundler-rubocop-check-and-fix: Detect receives:
      """
      {"Files":{"Gemfile":"source \"https://rubygems.org\"\ngem \"rubocop\"\n","Gemfile.lock":"GEM\n"},"Tracked":["Gemfile","Gemfile.lock"]}
      """
    Then detect-bundler-rubocop-check-and-fix: Protect is exactly:
      """
      []
      """

  Scenario: Given a tracked Gemfile and Gemfile.lock whose Gemfile text does not mention rubocop, Detect adds no lint check, no fix command and no protected path
    When detect-bundler-rubocop-check-and-fix: Detect receives:
      """
      {"Files":{"Gemfile":"source \"https://rubygems.org\"\ngem \"rails\"\n","Gemfile.lock":"GEM\n",".rubocop.yml":"AllCops:\n  NewCops: enable\n"},"Tracked":["Gemfile","Gemfile.lock",".rubocop.yml"]}
      """
    Then detect-bundler-rubocop-check-and-fix: Check names are exactly:
      """
      []
      """
    And detect-bundler-rubocop-check-and-fix: Fix is exactly:
      """
      []
      """
    And detect-bundler-rubocop-check-and-fix: Protect is exactly:
      """
      []
      """
