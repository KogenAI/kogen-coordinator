# Protect a tracked Mix test_helper.exs in Detect

Slug: detect-mix-protect-test-helper
Model: not applicable — deterministic transformation of the files map and tracked list, with no lifecycle state
Acceptance:
- .kogen/intents/detect-mix-protect-test-helper/acceptance.feature
- features/steps/detect-mix-protect-test-helper__detect.js

In `project/detect.go`, `detectMix` (behind the exported `project.Detect`) recognises a Mix project by a `mix.exs` manifest and protects the tracked `.formatter.exs` and, when the manifest lists credo, the tracked `.credo.exs`. The ExUnit setup file `test/test_helper.exs` is not protected, so a Build can edit it to exclude failing tests, skip cases or loosen the `mix test` check, and the delivery is then refused at the protected-edit gate after a long Build. After this change `test/test_helper.exs` is also added to `Protect` when it is in the tracked list, placed after the formatter and credo files. Only that exact root-relative path counts: an untracked helper, a nested one such as `apps/web/test/test_helper.exs`, and other files under `test/` are not protected.

Unchanged: the setup, fix and checks of Mix detection, every other detector, and `.kogen/project.yaml`. Nothing is removed and no option is added.

The Build adds cases to `TestDetectMixWithFormatterAndCredo` and `TestDetectMixWithoutFormatterOrCredo` in `project/detect_test.go`. Acceptance reuses the existing probe program `features/steps/bundler_detect_probe/main.go` (it calls `project.Detect` and writes the result as JSON) from the new step file `features/steps/detect-mix-protect-test-helper__detect.js`.

## Decisions
- Append `test/test_helper.exs` to `d.Protect` in `detectMix` after the formatter and credo blocks, only when the exact string `test/test_helper.exs` is in the tracked list. (constraint: Protect gains `test/test_helper.exs` only when it is in the tracked list) (constraint: order is .formatter.exs, .credo.exs, test/test_helper.exs) (constraint: nested paths ending in test_helper.exs and other files under test/ are not protected) (constraint: file text is never read) (evidence: project/detect.go; project/detect_test.go) (source: request)
- Acceptance drives the real exported `project.Detect` through the existing `features/steps/bundler_detect_probe` program from a new step file of this Intent, with a built binary rather than `go run`. The first two scenarios also track an extra `test/a_test.exs` so that protecting every file under `test/` is told apart from protecting the helper only. (evidence: features/steps/bundler_detect_probe/main.go; features/steps/protect-maven-dot-mvn-extensions-xml__detect.js) (assumption: the extra tracked test/a_test.exs fixture is an addition to the request's listed files, needed to reject protecting all of test/) (source: request)
- Append test/test_helper.exs to Protect in detectMix after the formatter and credo files, only when that exact path is in the tracked list. (decision: D1, round 1) (constraint: exact tracked path only) (constraint: order .formatter.exs, .credo.exs, test/test_helper.exs) (evidence: project/detect.go; project/detect_test.go) (source: request)
- Acceptance reuses the bundler_detect_probe program with a new step file; scenarios 1 and 2 also track test/a_test.exs to reject protecting all of test/. (decision: D2, round 1) (evidence: features/steps/bundler_detect_probe/main.go; features/steps/protect-maven-dot-mvn-extensions-xml__detect.js) (assumption: The extra tracked test/a_test.exs goes beyond the request's listed tracked files.) (source: request)

## Source comparison
- Addressed: acceptance 1, mix.exs without credo, tracked mix.exs and test/test_helper.exs. Outcome: Protect equals [test/test_helper.exs], today empty; protecting every file under test/ is rejected.
- Addressed: acceptance 2, credo manifest, tracked mix.exs, .formatter.exs, .credo.exs, test/test_helper.exs. Outcome: Protect is [.formatter.exs, .credo.exs, test/test_helper.exs] in that order; placing the helper first is rejected.
- Addressed: acceptance 3, tracked mix.exs and lib/a.ex, helper only on disk. Outcome: Protect is empty; unconditional protection is rejected.
- Addressed: acceptance 4, tracked mix.exs and apps/web/test/test_helper.exs. Outcome: Protect is empty; matching any path ending in test_helper.exs is rejected.
- Preserved literals: `test/test_helper.exs`, `.formatter.exs`, `.credo.exs`, `mix.exs`, `apps/web/test/test_helper.exs`, `project/detect.go`, `project/detect_test.go`, `Outcome:`.

## Tests
- A tracked `test/test_helper.exs` is protected after the formatter and credo files, only when tracked and only at the root: add cases to `TestDetectMixWithFormatterAndCredo` and `TestDetectMixWithoutFormatterOrCredo` in `project/detect_test.go` (unit)
- The four requested outcomes through the real `project.Detect` entry point: the four scenarios of acceptance.feature, which run a built Go probe over `project.Detect` (scenario)

## Feasibility
- none
