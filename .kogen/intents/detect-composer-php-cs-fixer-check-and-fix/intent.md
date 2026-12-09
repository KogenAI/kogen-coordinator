# Detect a PHP-CS-Fixer check and fix for Composer

Slug: detect-composer-php-cs-fixer-check-and-fix
Model: not applicable — deterministic transformation of the files map and tracked list, with no lifecycle state
Acceptance:
- .kogen/intents/detect-composer-php-cs-fixer-check-and-fix/acceptance.feature
- features/steps/detect-composer-php-cs-fixer-check-and-fix__detect.js

In `project/detect.go`, `detectComposer` (behind `project.Detect`) recognises a PHP project from a tracked root `composer.json` (with its text in the files map) and adds the PHPUnit check `composer-test` and the PHPStan check `composer-stan`. It never recognises PHP-CS-Fixer, so a formatting slip fails delivery late with no automatic fix. After this change, inside that same guard, when the `composer.json` text mentions `friendsofphp/php-cs-fixer` (a substring match), `detectComposer` also appends a check named `composer-format` running `vendor/bin/php-cs-fixer fix --dry-run --diff`, appends the fix command `vendor/bin/php-cs-fixer fix` to the Detected fix list, and appends the tracked root files `.php-cs-fixer.dist.php` and `.php-cs-fixer.php` to the protected paths, each only when it is tracked. A composer.json that does not mention the fixer gets no format check and no fix command. Without a tracked `composer.json` nothing is added.

Unchanged: the setup command, the PHPUnit and PHPStan checks, their protected files, every other detector, `.kogen/project.yaml`. Nothing is removed and no option is added.

The Build adds cases for the new behavior to `TestDetectComposer` in `project/detect_test.go`.

## Decisions
- Inside the existing guard of `detectComposer`, when the `composer.json` text contains the substring `friendsofphp/php-cs-fixer`, append the check `composer-format` running `vendor/bin/php-cs-fixer fix --dry-run --diff` and the fix command `vendor/bin/php-cs-fixer fix`. (decision: D1, round 1) (constraint: the additions are made only when the composer.json text mentions friendsofphp/php-cs-fixer) (constraint: the check name is composer-format and its command is vendor/bin/php-cs-fixer fix --dry-run --diff, with the dry-run flag) (constraint: the fix command is vendor/bin/php-cs-fixer fix, without the dry-run flag) (evidence: project/detect.go) (source: request)
- Append `.php-cs-fixer.dist.php` and then `.php-cs-fixer.php` to `Protect` only when each is in the tracked list, after the existing PHPUnit and PHPStan protected files. (decision: D2, round 1) (constraint: an untracked config file is never protected) (evidence: project/detect.go; project/detect_test.go) (assumption: protection of the two fixer config files is made only when composer.json mentions the fixer, as the sentence of the request sits under that condition, and the order after the existing protected files is a chosen default; acceptance asserts neither) (source: request)
- The `composer-format` check is appended after `composer-stan`, so the order of existing checks is unchanged. (decision: D3, round 1) (evidence: project/detect.go; project/detect_test.go) (assumption: the order relative to the existing checks is a chosen default; acceptance does not assert it) (source: request)
- Acceptance drives the exported `project.Detect` through the existing `features/steps/bundler_detect_probe` program (JSON in and out), with a new step file for this Intent. (decision: D4, round 1) (evidence: features/steps/bundler_detect_probe/main.go; features/steps/detect-bundler-rubocop-check-and-fix__detect.js) (source: request)

## Source comparison
- Addressed: acceptance 1, a tracked composer.json naming friendsofphp/php-cs-fixer with a tracked composer.lock yields exactly one check `composer-format` running `vendor/bin/php-cs-fixer fix --dry-run --diff` (first scenario); running the fixer without the dry-run flag is rejected.
- Addressed: acceptance 2, the fix list is exactly `vendor/bin/php-cs-fixer fix` (second scenario); putting the dry-run command in the fix list is rejected.
- Addressed: acceptance 3, with both fixer config files tracked the protect list names both; with `.php-cs-fixer.php` untracked it names only the other (third scenario); protecting an untracked file is rejected.
- Addressed: acceptance 4, a composer.json naming only phpunit/phpunit yields only `composer-test` and an empty fix list (fourth scenario); adding the format check or fix for every Composer project is rejected.
- Preserved literals: `composer-format`, `vendor/bin/php-cs-fixer fix --dry-run --diff`, `vendor/bin/php-cs-fixer fix`, `friendsofphp/php-cs-fixer`, `.php-cs-fixer.dist.php`, `.php-cs-fixer.php`, `detectComposer`, `project/detect.go`, `project/detect_test.go`, `features/steps/detect-composer-php-cs-fixer-check-and-fix__detect.js`.

## Tests
- A composer.json mentioning friendsofphp/php-cs-fixer gets the composer-format check, the `vendor/bin/php-cs-fixer fix` fix and its tracked config files protected; one without the mention, an untracked config file, or a missing tracked composer.json gets none: add cases to `TestDetectComposer` in `project/detect_test.go` (unit)
- The four requested outcomes through the real `project.Detect` entry point: the four scenarios of acceptance.feature, which run a built Go probe over `project.Detect` (scenario)
- The setup, PHPUnit and PHPStan behavior of Composer projects stays as it is: the existing cases of `TestDetectComposer` in `project/detect_test.go` (existing)

## Feasibility
- none
