# Detect an RSpec check for Bundler projects

Slug: detect-bundler-rspec-check
Model: not applicable — deterministic transformation of the files map and tracked list, with no lifecycle state
Acceptance:
- .kogen/intents/detect-bundler-rspec-check/acceptance.feature
- features/steps/detect-bundler-rspec-check__detect.js

In `/project/detect.go`, `detectBundler` (behind `project.Detect`) recognises a Ruby project from a tracked root `Gemfile` (with its text in the files map) and a tracked `Gemfile.lock`, adds `bundle install`, a Rails test check when `bin/rails` is tracked, and a RuboCop check when the Gemfile text mentions rubocop. It has no RSpec check, so a project that tests with RSpec gets no test check. After this change, inside that same guard, when the Gemfile text contains `rspec` (a substring match), `detectBundler` appends a check named `bundler-rspec` running `bundle exec rspec`, placed after the Rails test check and before the RuboCop check. It also appends to the protected paths, in this order, `.rspec` and `spec/spec_helper.rb`, each only when that path is in `tracked`; these come before `.rubocop.yml`. A Gemfile that does not mention rspec gets no RSpec check and no RSpec protected path, even when `.rspec` is tracked.

Unchanged: the recognition rule, the setup command, the Rails test check, the RuboCop check, fix and protection, every other detector, `.kogen/project.yaml`. Nothing is removed and no option is added.

The Build adds focused cases for the new behavior to `TestDetectBundler` in `/project/detect_test.go`.

## Decisions
- Inside the existing guard of `detectBundler`, when the Gemfile text contains the substring `rspec`, append the check `bundler-rspec` running `bundle exec rspec`. (constraint: the RSpec additions are made only when the Gemfile text contains rspec) (constraint: the check name is bundler-rspec and its command is bundle exec rspec) (evidence: project/detect.go) (source: request)
- The `bundler-rspec` check is appended after the Rails test check and before the RuboCop check, so a Rails project with rspec and rubocop lists `test`, `bundler-rspec`, `bundler-lint` in that order. (constraint: check order is test, bundler-rspec, bundler-lint) (evidence: project/detect.go; project/detect_test.go) (source: request)
- When the Gemfile text mentions rspec, append `.rspec` then `spec/spec_helper.rb` to `Protect`, each only when it is in `tracked`, before `.rubocop.yml`. (constraint: a path not in tracked is never protected) (constraint: Protect order is .rspec, spec/spec_helper.rb, .rubocop.yml) (constraint: a tracked .rspec alone, with no rspec in the Gemfile, protects nothing and adds no check) (evidence: project/detect.go) (source: request)
- Acceptance drives the exported `project.Detect` through the existing `features/steps/bundler_detect_probe` program (JSON in and out), with a new step file for this Intent. (evidence: features/steps/bundler_detect_probe/main.go; features/steps/detect-bundler-rubocop-check-and-fix__detect.js) (source: request)
- Inside the existing guard of detectBundler, when the Gemfile text contains the substring rspec, append the check bundler-rspec running bundle exec rspec. (decision: D1, round 1) (constraint: the RSpec additions are made only when the Gemfile text contains rspec) (constraint: the check name is bundler-rspec and its command is bundle exec rspec) (evidence: project/detect.go) (source: request)
- The bundler-rspec check is appended after the Rails test check and before the RuboCop check. (decision: D2, round 1) (constraint: check order is test, bundler-rspec, bundler-lint) (evidence: project/detect.go; project/detect_test.go) (source: request)
- When the Gemfile text mentions rspec, append .rspec then spec/spec_helper.rb to Protect, each only when in tracked, before .rubocop.yml. (decision: D3, round 1) (constraint: a path not in tracked is never protected) (constraint: Protect order is .rspec, spec/spec_helper.rb, .rubocop.yml) (constraint: a tracked .rspec alone protects nothing and adds no check) (evidence: project/detect.go) (source: request)
- Acceptance drives the exported project.Detect through the existing bundler_detect_probe program with a new step file. (decision: D4, round 1) (evidence: features/steps/bundler_detect_probe/main.go; features/steps/detect-bundler-rubocop-check-and-fix__detect.js) (source: request)

## Source comparison
- Addressed: acceptance 1, a Gemfile listing rspec-rails with Gemfile.lock tracked and no `bin/rails` yields exactly one check `bundler-rspec` running `bundle exec rspec` (first scenario); the name `test` or a missing `bundle exec` is rejected.
- Addressed: acceptance 2, a Rails project with a Gemfile mentioning rspec and rubocop yields check names `test`, `bundler-rspec`, `bundler-lint` in order (second scenario); appending RSpec after RuboCop is rejected.
- Addressed: acceptance 3, Protect is exactly `.rspec`, `spec/spec_helper.rb`, `.rubocop.yml` in that order when the Gemfile also mentions rubocop. When `.rspec` is not tracked, it is absent from Protect (third scenario).
- Addressed: acceptance 4, a Gemfile not mentioning rspec with `.rspec` tracked yields no `bundler-rspec` check and no `.rspec` Protect entry (fourth scenario).
- Preserved literals: `bundler-rspec`, `bundle exec rspec`, `.rspec`, `spec/spec_helper.rb`, `.rubocop.yml`, `detectBundler`, `/project/detect.go`, `/project/detect_test.go`.

## Tests
- A Gemfile mentioning rspec gets the `bundler-rspec` check after the Rails test check and before `bundler-lint`, and protects tracked `.rspec` and `spec/spec_helper.rb` before `.rubocop.yml`; a Gemfile without rspec or untracked paths gets none: add cases to `TestDetectBundler` in `/project/detect_test.go` (unit)
- The four requested outcomes through the real `project.Detect` entry point: the four scenarios of acceptance.feature, which run a built Go probe over `project.Detect` (scenario)

## Feasibility
- none
