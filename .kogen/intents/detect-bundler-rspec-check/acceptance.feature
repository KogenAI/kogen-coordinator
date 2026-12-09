Feature: Detect adds an RSpec check and protected files for Bundler projects
  This feature covers project.Detect for a Ruby project with a tracked Gemfile and Gemfile.lock: when the Gemfile text mentions rspec, a bundler-rspec check running bundle exec rspec is added between the Rails test check and the RuboCop check, and tracked .rspec and spec/spec_helper.rb are protected before .rubocop.yml.

  Scenario: A Gemfile that lists rspec-rails, with Gemfile.lock tracked and no `bin/rails`, gets an RSpec check
    When detect-bundler-rspec-check: Detect receives:
      """
      {"Files":{"Gemfile":"source \"https://rubygems.org\"\ngem \"rspec-rails\"\n","Gemfile.lock":"GEM\n"},"Tracked":["Gemfile","Gemfile.lock"]}
      """
    Then detect-bundler-rspec-check: Check names are exactly:
      """
      ["bundler-rspec"]
      """
    And detect-bundler-rspec-check: Check "bundler-rspec" runs "bundle exec rspec"

  Scenario: A Rails project with `bin/rails` tracked, a Gemfile that mentions both rspec and rubocop, and Gemfile.lock tracked gets all three Bundler checks
    When detect-bundler-rspec-check: Detect receives:
      """
      {"Files":{"Gemfile":"source \"https://rubygems.org\"\ngem \"rails\"\ngem \"rspec-rails\"\ngem \"rubocop\"\n","Gemfile.lock":"GEM\n"},"Tracked":["Gemfile","Gemfile.lock","bin/rails"]}
      """
    Then detect-bundler-rspec-check: Check names are exactly:
      """
      ["test","bundler-rspec","bundler-lint"]
      """

  Scenario: A Gemfile that mentions rspec, with `.rspec`, `spec/spec_helper.rb` and `.rubocop.yml` tracked, gets RSpec protect entries
    When detect-bundler-rspec-check: Detect receives:
      """
      {"Files":{"Gemfile":"source \"https://rubygems.org\"\ngem \"rspec\"\ngem \"rubocop\"\n","Gemfile.lock":"GEM\n"},"Tracked":["Gemfile","Gemfile.lock",".rspec","spec/spec_helper.rb",".rubocop.yml"]}
      """
    Then detect-bundler-rspec-check: Protect is exactly:
      """
      [".rspec","spec/spec_helper.rb",".rubocop.yml"]
      """
    When detect-bundler-rspec-check: Detect receives:
      """
      {"Files":{"Gemfile":"source \"https://rubygems.org\"\ngem \"rspec\"\ngem \"rubocop\"\n","Gemfile.lock":"GEM\n"},"Tracked":["Gemfile","Gemfile.lock","spec/spec_helper.rb",".rubocop.yml"]}
      """
    Then detect-bundler-rspec-check: Protect is exactly:
      """
      ["spec/spec_helper.rb",".rubocop.yml"]
      """

  Scenario: A Gemfile that does not mention rspec, with Gemfile.lock tracked and `.rspec` tracked, gets no RSpec behaviour
    When detect-bundler-rspec-check: Detect receives:
      """
      {"Files":{"Gemfile":"source \"https://rubygems.org\"\ngem \"rails\"\n","Gemfile.lock":"GEM\n"},"Tracked":["Gemfile","Gemfile.lock",".rspec"]}
      """
    Then detect-bundler-rspec-check: Check names are exactly:
      """
      []
      """
    And detect-bundler-rspec-check: Protect is exactly:
      """
      []
      """
