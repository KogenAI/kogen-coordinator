# Detect a Pest test check for Composer projects

Slug: detect-composer-pest-test-check
Model: not applicable — deterministic transformation of the files map and tracked list, with no lifecycle state
Acceptance:
- .kogen/intents/detect-composer-pest-test-check/acceptance.feature
- features/steps/detect-composer-pest-test-check__detect.js

In `project/detect.go`, `detectComposer` (behind `project.Detect`) adds the check `composer-test` running `vendor/bin/phpunit` only when the tracked root `composer.json` text mentions `phpunit/phpunit`. A project that tests with Pest therefore gets no test check, and a Pest project that also lists `phpunit/phpunit` would be tested through the wrong runner. After this change, inside the same guard (a tracked root `composer.json` with its text in the files map), when the `composer.json` text mentions `pestphp/pest` (a substring match), the check named `composer-test` runs `vendor/bin/pest`, whether or not `phpunit/phpunit` is also mentioned. Otherwise, when the text mentions only `phpunit/phpunit`, `composer-test` still runs `vendor/bin/phpunit`. Exactly one `composer-test` check is ever listed. A `composer.json` that is not tracked still makes the project not a Composer project: no check and no setup command.

Unchanged: the setup command, the `composer-stan` and `composer-format` checks, the fix command, protected files, every other detector, `.kogen/project.yaml`. Nothing is removed and no option is added.

The Build adds the cases to `TestDetectComposer` in `project/detect_test.go`. No recorded expectation of Detect output (`project/testdata`, the contract suite) names a Composer project with `pestphp/pest`, so none needs updating; if a golden check reports a drift, regenerate it only for such a case.

## Decisions
- Inside the existing guard of `detectComposer`, when the `composer.json` text contains the substring `pestphp/pest`, append exactly one check named `composer-test` running `vendor/bin/pest`; otherwise keep the existing `phpunit/phpunit` branch running `vendor/bin/phpunit`. (decision: D1, round 1) (constraint: exactly one composer-test check is ever listed) (constraint: when both pestphp/pest and phpunit/phpunit are named the check runs vendor/bin/pest and no vendor/bin/phpunit check is listed) (constraint: a composer.json naming only phpunit/phpunit still gets composer-test running vendor/bin/phpunit) (evidence: project/detect.go; project/detect_test.go) (source: request)
- The `composer.json` must still be tracked and have its text in the files map for any Composer detection, so an untracked composer.json naming `pestphp/pest` yields no check and no setup command. (decision: D2, round 1) (constraint: an implementation that reads the manifest without requiring it to be tracked is wrong) (evidence: project/detect.go) (source: request)
- Acceptance drives the exported `project.Detect` through the existing `features/steps/bundler_detect_probe` program (JSON in and out), with a new step file for this Intent. (decision: D3, round 1) (evidence: features/steps/bundler_detect_probe/main.go; features/steps/detect-composer-php-cs-fixer-check-and-fix__detect.js) (source: request)
- No recorded golden or contract expectation pins the old behaviour for a Composer project naming `pestphp/pest`, so no recorded file is edited. (decision: D4, round 1) (evidence: project/detect_test.go; project/detect.go) (assumption: a search of the tracked tree for phpunit found it only in project/detect.go and project/detect_test.go besides Intent files, so nothing recorded in project/testdata or contract mentions Composer Pest) (source: request)

## Source comparison
- Addressed: acceptance 1, a tracked composer.json naming pestphp/pest and not phpunit/phpunit yields exactly `composer-test` running `vendor/bin/pest` (first scenario); an empty check list is rejected.
- Addressed: acceptance 2, naming both yields exactly one `composer-test` running `vendor/bin/pest` (second scenario); listing both a Pest and a PHPUnit check, or letting PHPUnit win, is rejected.
- Addressed: acceptance 3, naming only phpunit/phpunit yields exactly `composer-test` running `vendor/bin/phpunit` (third scenario); switching every Composer project to Pest is rejected.
- Addressed: acceptance 4, an untracked composer.json naming pestphp/pest gives an empty check list and an empty setup list (fourth scenario); reading the manifest without requiring it to be tracked is rejected.
- Addressed: update of recorded Detect expectations: none names pestphp/pest, so nothing is changed (decision D4).
- Preserved literals: `composer-test`, `vendor/bin/pest`, `vendor/bin/phpunit`, `pestphp/pest`, `phpunit/phpunit`, `detectComposer`, `TestDetectComposer`, `project/detect.go`, `project/detect_test.go`, `features/steps/detect-composer-pest-test-check__detect.js`.

## Tests
- A composer.json naming pestphp/pest (alone or with phpunit/phpunit) gets exactly one composer-test check running vendor/bin/pest; one naming only phpunit/phpunit keeps vendor/bin/phpunit; an untracked one gets nothing: add cases to `TestDetectComposer` in `project/detect_test.go` (unit)
- The four requested outcomes through the real `project.Detect` entry point: the four scenarios of acceptance.feature, which run a built Go probe over `project.Detect` (scenario)
- The setup, PHPStan, PHP-CS-Fixer and protect behavior of Composer projects stays as it is: the existing cases of `TestDetectComposer` in `project/detect_test.go` (existing)

## Feasibility
- none
