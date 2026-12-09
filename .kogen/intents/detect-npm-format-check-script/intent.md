# Detect an npm format:check script as a check

Slug: detect-npm-format-check-script
Model: not applicable — deterministic transformation of the files map and tracked list, with no lifecycle state
Acceptance:
- .kogen/intents/detect-npm-format-check-script/acceptance.feature
- features/steps/detect-npm-format-check-script__detect.js

In `project/detect.go`, `detectNpm` (behind the exported `project.Detect`) turns only the `package.json` scripts named `test`, `lint`, `typecheck` and `check`, held in the package-level `npmScripts` list, into checks. A project whose only quality gate is a `format:check` script (the usual Prettier convention) gets no format check. After this change a string script named `format:check` also becomes a check named `format-check` that runs `<manager> run format:check`, where the manager is the one `detectNpm` already chose from the tracked lockfiles (`npm run format:check`, `yarn run format:check` or `pnpm run format:check`). It is considered after the four existing scripts, so it is listed last, and it follows the same rules as they do: a placeholder, non-string or missing body adds nothing, and a body equal after trimming to a body already added is skipped.

Unchanged: the manager choice, the setup commands, the four existing checks and their order, Cucumber runner detection, and every other detector. Only the exact script name `format:check` matches; a script such as `format` adds nothing. Nothing is removed and no option is added.

The Build adds table cases for the new behavior to `TestDetectNpmEdgeCases` in `project/detect_test.go`.

## Decisions
- In `detectNpm`, treat a string script named `format:check` as a fifth script after test, lint, typecheck and check, in the same loop, so the placeholder, non-string and missing-body skips and the trimmed-body duplicate skip apply unchanged. (constraint: format:check is listed last) (constraint: a body equal after trimming to an added body is skipped) (constraint: only the exact script name format:check matches) (evidence: project/detect.go; project/detect_test.go) (source: request)
- The check is named `format-check` and runs `<manager> run format:check` with the manager already chosen from tracked lockfiles. (constraint: name format-check) (constraint: command uses the chosen manager, not hardcoded npm) (evidence: project/detect.go) (source: request)
- The existing collision rule (an `npm-` prefix when an earlier detector already took the check's name) applies to the check's own name, so a taken format-check would become npm-format-check; acceptance does not pin this. (evidence: project/detect.go) (assumption: the request does not mention name collisions for format-check; the prefix behavior is unverified by acceptance) (source: request)
- Acceptance drives the exported `project.Detect` through the existing `features/steps/bundler_detect_probe` program with a new step file for this Intent. (evidence: features/steps/bundler_detect_probe/main.go; features/steps/detect-bundler-rspec-check__detect.js) (source: request)
- detectNpm treats a string script named format:check as a fifth script after test, lint, typecheck and check, in the same loop, so the placeholder, non-string and missing-body skips and the trimmed-body duplicate skip apply unchanged. (decision: D1, round 1) (constraint: format:check is listed last) (constraint: a body equal after trimming to an added body is skipped) (constraint: only the exact script name format:check matches) (evidence: project/detect.go; project/detect_test.go) (source: request)
- The check is named format-check and runs `<manager> run format:check` with the manager already chosen from tracked lockfiles. (decision: D2, round 1) (constraint: name format-check) (constraint: command uses the chosen manager, not hardcoded npm) (evidence: project/detect.go) (source: request)
- The existing collision rule (an `npm-` prefix when an earlier detector already took the check's name) applies to the check's own name, so a taken format-check would become npm-format-check; acceptance does not pin this. (decision: D3, round 1) (evidence: project/detect.go) (assumption: The request does not mention name collisions for format-check; the prefix behavior is unverified by acceptance.) (source: request)
- Acceptance drives the exported project.Detect through the existing bundler_detect_probe program with a new step file for this Intent. (decision: D4, round 1) (evidence: features/steps/bundler_detect_probe/main.go; features/steps/detect-bundler-rspec-check__detect.js) (source: request)

## Source comparison
- Addressed: acceptance 1, a `format:check` of `prettier --check .` plus `lint` of `eslint .` tracked with package-lock.json gives check names exactly `lint` then `format-check`, and `format-check` runs `npm run format:check` (first scenario); listing it before `lint` is rejected.
- Addressed: acceptance 2, `format:check` tracked with yarn.lock only gives `format-check` running `yarn run format:check` (second scenario); hardcoding npm is rejected.
- Addressed: acceptance 3, a `format:check` body equal to the `lint` body after trimming gives only `lint` (third scenario); skipping the duplicate-body rule is rejected.
- Addressed: acceptance 4, a numeric `format:check` value, or scripts holding only `format`, give no checks (fourth scenario); matching any name containing `format` or accepting a non-string is rejected.
- Preserved literals: `detectNpm`, `npmScripts`, `format:check`, `format-check`, `project/detect.go`, `project/detect_test.go`, `TestDetectNpmEdgeCases`.

## Tests
- A string `format:check` script becomes `format-check` using the chosen manager, listed last; placeholder, non-string, missing and duplicate-body (after trimming) bodies add nothing; a `format` script adds nothing: add cases to the table in `TestDetectNpmEdgeCases` in `project/detect_test.go` (unit)
- Yarn and pnpm managers run `<manager> run format:check`: add a case in `project/detect_test.go` alongside `TestDetectPackageManagers` (unit)
- The four requested outcomes through the real `project.Detect` entry point: the four scenarios of acceptance.feature, which run a built Go probe over `project.Detect` (scenario)
- Existing four-script ordering, placeholder handling, managers and golden parity stay as they are: existing tests via go test ./... (existing)

## Feasibility
- none
