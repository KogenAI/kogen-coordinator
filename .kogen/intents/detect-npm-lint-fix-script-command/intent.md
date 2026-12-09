# Detect an npm lint:fix script as a fix command

Slug: detect-npm-lint-fix-script-command
Model: not applicable — deterministic transformation of the files map and tracked list, with no lifecycle state
Acceptance:
- .kogen/intents/detect-npm-lint-fix-script-command/acceptance.feature
- features/steps/detect-npm-lint-fix-script-command__detect.js

In `project/detect.go`, `detectNpm` (behind the exported `project.Detect`) turns `package.json` scripts into checks but never adds a fix command, so a lint or format failure in Build cannot be auto-repaired for npm projects, although Go, Rust, Ruby, Python, PHP and Elixir projects already get one. After this change, when `package.json` declares a `lint:fix` script whose body is a non-blank string, the detected fix list gains one command: the package manager chosen from the tracked lockfiles (npm, yarn or pnpm, exactly as the check commands use) followed by `run lint:fix`.

Unchanged: the manager choice, the setup commands, the checks and their order, Cucumber runner detection, and every other detector. Nothing is removed and no option is added.

The Build adds coverage for the new behavior in `project/detect_test.go`.

## Decisions
- When package.json declares a `lint:fix` script whose body is a non-blank string, the detected fix list gains one command: the package manager chosen from the tracked lockfiles (npm, yarn or pnpm, exactly as the check commands use) followed by `run lint:fix`. (evidence: project/detect.go; project/detect_test.go) (source: request)
- Acceptance drives the exported `project.Detect` through the existing `features/steps/bundler_detect_probe` program with a new step file for this Intent, comparing the `Fix` list. (evidence: features/steps/bundler_detect_probe/main.go; features/steps/detect-npm-format-check-script__detect.js) (source: request)
- In detectNpm, after the check loop, append `<manager> run lint:fix` to d.Fix exactly once when scripts["lint:fix"] is a string with a non-blank trimmed body; the manager is the one chosen for check commands. (decision: D1, round 1) (constraint: fix command uses the chosen manager, not hardcoded npm) (constraint: no fix command derived from lint) (constraint: blank lint:fix body adds nothing) (evidence: project/detect.go; project/detect_test.go) (source: request)
- Acceptance drives exported project.Detect through the existing bundler_detect_probe program with a new step file, comparing the Fix list. (decision: D2, round 1) (evidence: features/steps/bundler_detect_probe/main.go; features/steps/detect-npm-format-check-script__detect.js) (source: request)
- When package.json declares a `lint:fix` script whose body is a non-blank string, the detected fix list gains one command: the package manager chosen from the tracked lockfiles (npm, yarn or pnpm, exactly as the check commands use) followed by `run lint:fix`. (decision: D3, round 1) (evidence: project/detect.go; project/detect_test.go) (source: request)
- Acceptance drives the exported project.Detect through the existing bundler_detect_probe program with a new step file, comparing the Fix list. (decision: D4, round 1) (evidence: features/steps/bundler_detect_probe/main.go; features/steps/detect-npm-format-check-script__detect.js) (source: request)

## Source comparison
- Addressed: acceptance 1, a `lint:fix` script tracked with package-lock.json gives fix commands exactly `npm run lint:fix` (first scenario).
- Addressed: acceptance 2, a `lint:fix` script tracked with yarn.lock only gives exactly `yarn run lint:fix` (second scenario); hardcoding npm is rejected.
- Addressed: acceptance 3, a `lint` script without `lint:fix` leaves the fix list empty (third scenario); deriving a fix command from `lint` is rejected.
- Addressed: acceptance 4, a whitespace-only `lint:fix` body leaves the fix list empty (fourth scenario); no blank command is produced.
- Preserved literals: `detectNpm`, `lint:fix`, `project/detect.go`, `project/detect_test.go`, `detect-npm-lint-fix-script-command__detect.js`, `features/steps`.

## Tests
- A non-blank string `lint:fix` script adds `<manager> run lint:fix` to Fix for npm, yarn and pnpm; a lone `lint` script and a blank `lint:fix` add nothing: add cases to `project/detect_test.go` alongside `TestDetectNpmEdgeCases` and `TestDetectPackageManagers` (unit)
- The four requested outcomes through the real `project.Detect` entry point: the four scenarios of acceptance.feature, which run a built Go probe over `project.Detect` (scenario)
- Existing checks, managers, other detectors and golden parity stay as they are: existing tests via go test ./... (existing)

## Feasibility
- none
