# Detect a RuboCop check and fix for Bundler

Slug: detect-bundler-rubocop-check-and-fix
Model: not applicable — deterministic transformation of the files map and tracked list, with no lifecycle state
Acceptance:
- .kogen/intents/detect-bundler-rubocop-check-and-fix/acceptance.feature
- features/steps/detect-bundler-rubocop-check-and-fix__detect.js

In `project/detect.go`, `detectBundler` (behind `project.Detect`) recognises a Ruby project from a tracked root `Gemfile` (with its text in the files map) and a tracked `Gemfile.lock`, and adds `bundle install` and, for a tracked `bin/rails`, a Rails test check. It never recognises RuboCop. After this change, inside that same guard, when the Gemfile text mentions `rubocop` (a substring match), `detectBundler` also appends a check named `bundler-lint` running `bundle exec rubocop`, appends the fix command `bundle exec rubocop -a`, and, when the root file `.rubocop.yml` is tracked, appends `.rubocop.yml` to the protected paths. A Gemfile that does not mention rubocop gets no lint check, no fix command and no protected path, even when `.rubocop.yml` is tracked. Without a tracked Gemfile and Gemfile.lock nothing is added.

Unchanged: the setup command, the Rails test check, every other detector, `.kogen/project.yaml`. Nothing is removed and no option is added.

The Build adds cases for the new behavior to `TestDetectBundler` in `project/detect_test.go`.

## Decisions
- Inside the existing guard of `detectBundler`, when the Gemfile text contains the substring `rubocop`, append the check `bundler-lint` running `bundle exec rubocop` and the fix command `bundle exec rubocop -a`. (constraint: the RuboCop additions are made only when the Gemfile text contains rubocop) (constraint: the check name is bundler-lint and its command is bundle exec rubocop) (constraint: the fix command is bundle exec rubocop -a, never -A) (evidence: project/detect.go) (source: request)
- Add `.rubocop.yml` to `Protect` only when the Gemfile text mentions rubocop and the root file `.rubocop.yml` is tracked. (constraint: a tracked .rubocop.yml alone, with no rubocop in the Gemfile, protects nothing) (evidence: project/detect.go) (source: request)
- The `bundler-lint` check and the fix are appended after the existing Rails test check, so existing check order is unchanged. (evidence: project/detect.go; project/detect_test.go) (assumption: the order relative to the Rails test check is a chosen default and acceptance does not assert it) (source: request)
- Acceptance drives the exported `project.Detect` through the existing `features/steps/bundler_detect_probe` program (JSON in and out), with a new step file for this Intent. (evidence: features/steps/bundler_detect_probe/main.go; features/steps/detect-python-ruff-format-command__detect.js) (source: request)
- Inside the existing guard of detectBundler (tracked Gemfile with text, tracked Gemfile.lock), when the Gemfile text contains the substring rubocop, append the check bundler-lint running bundle exec rubocop and the fix command bundle exec rubocop -a. (decision: D1, round 1) (constraint: the RuboCop additions are made only when the Gemfile text contains rubocop) (constraint: the check name is bundler-lint and its command is bundle exec rubocop) (constraint: the fix command is bundle exec rubocop -a, never -A) (evidence: project/detect.go) (source: request)
- Add .rubocop.yml to Protect only when the Gemfile text mentions rubocop and the root file .rubocop.yml is in the tracked list. (decision: D2, round 1) (constraint: a tracked .rubocop.yml alone, with no rubocop in the Gemfile, protects nothing) (evidence: project/detect.go) (source: request)
- The bundler-lint check and the fix are appended after the existing Rails test check, so existing check order is unchanged. (decision: D3, round 1) (evidence: project/detect.go; project/detect_test.go) (assumption: The order relative to the Rails test check is a chosen default; acceptance does not assert it.) (source: request)
- Acceptance drives the exported project.Detect through the existing features/steps/bundler_detect_probe program (JSON in and out), with a new step file for this Intent. (decision: D4, round 1) (evidence: features/steps/bundler_detect_probe/main.go; features/steps/detect-python-ruff-format-command__detect.js) (source: request)

## Source comparison
- Addressed: acceptance 1, a Gemfile with the line `gem "rubocop"` and a tracked Gemfile.lock yields exactly one check `bundler-lint` running `bundle exec rubocop` (first scenario); a different name or a missing `bundle exec` is rejected.
- Addressed: acceptance 2, the same project yields the fix list `bundle exec rubocop -a` (second scenario); `-A` or plain `rubocop` is rejected.
- Addressed: acceptance 3, with `.rubocop.yml` tracked the protected list is `.rubocop.yml`, without it the list is empty (third scenario); always or never protecting is rejected.
- Addressed: acceptance 4, a Gemfile not mentioning rubocop, with `.rubocop.yml` tracked, yields no check, no fix and no protected path (fourth scenario); adding the RuboCop work for every Ruby project is rejected.
- Preserved literals: `bundler-lint`, `bundle exec rubocop`, `bundle exec rubocop -a`, `.rubocop.yml`, `detectBundler`, `project/detect.go`, `project/detect_test.go`.

## Tests
- A Gemfile mentioning rubocop gets the bundler-lint check, the `bundle exec rubocop -a` fix and, with a tracked `.rubocop.yml`, that protected path; a Gemfile without rubocop, an untracked `.rubocop.yml`, or a missing tracked Gemfile or Gemfile.lock gets none: add cases to `TestDetectBundler` in `project/detect_test.go` (unit)
- The four requested outcomes through the real `project.Detect` entry point: the four scenarios of acceptance.feature, which run a built Go probe over `project.Detect` (scenario)

## Feasibility
- none
