# Stop Detect repeating an npm check's command

Slug: detect-npm-drop-duplicate-script-body-check
Model: not applicable — deterministic transformation of the files map and tracked list, with no lifecycle state
Acceptance:
- .kogen/intents/detect-npm-drop-duplicate-script-body-check/acceptance.feature
- features/steps/detect-npm-drop-duplicate-script-body-check__detect.js

In `project/detect.go`, `detectNpm` (called by `project.Detect` for a root `package.json`) adds one check for each of the scripts `test`, `lint`, `typecheck` and `check` found in `package.json`, even when two of them have the same body, so Build runs the same command twice. After this change `detectNpm` skips a script whose trimmed body is identical to the trimmed body of a script it already added as a check. The scripts are visited in the order test, lint, typecheck, check, so the first script of a group of identical bodies keeps its check and each later one gets none (no `npm-<script>` check either).

Unchanged: scripts with different bodies each keep their check and command (`<manager> run <script>`), the placeholder-body skip (a script whose trimmed body is the npm placeholder adds no check and does not count as an added body), the package-manager choice, the setup commands, the cucumber runner detection, the check naming (`npm-` prefix when another detector already took the name) and every other detector. The comparison covers only the checks `detectNpm` itself adds, not checks of other detectors.

The obsolete form is removed completely: no option or alias keeps the duplicate check.

Tests: no existing case in `project/detect_test.go` or recorded Detect result in `project/testdata/golden.json` pins a duplicate (every npm case there uses distinct bodies), so the recorded golden needs no regeneration and stays as it is; if the Build finds one that does, it is regenerated with the documented `go test ./... -update`, never by hand.

## Decisions
- In `detectNpm`, keep the trimmed bodies of the scripts already added in the loop over `npmScripts` and skip a later script whose trimmed body is already among them; the placeholder skip stays before this comparison so a placeholder is never recorded. (constraint: the first script in the order test, lint, typecheck, check keeps its check and the later duplicate gets none) (constraint: bodies are compared after strings.TrimSpace) (constraint: scripts with different bodies each keep their check) (evidence: project/detect.go; project/detect_test.go) (source: request)
- No existing test or golden pins a duplicate, so golden.json is not regenerated; the Build adds one duplicate-body case to the `TestDetectNpmEdgeCases` table in `project/detect_test.go` (typecheck and check sharing a body yield only the typecheck check) rather than a separate test function. (evidence: project/detect_test.go; project/testdata/golden.json) (assumption: the request's "regenerated only where they pin a duplicate" means no regeneration when nothing pins one) (source: request)
- Acceptance runs the exported `project.Detect` through the existing probe `features/steps/bundler_detect_probe/main.go`, which the sibling Cargo Intent's step file already uses, via a new step file of this Intent. (evidence: features/steps/coord-detect-cargo__detect.js; features/steps/bundler_detect_probe/main.go) (source: request)
- detectNpm keeps trimmed bodies of scripts already added and skips later scripts with an already added trimmed body; placeholder skip precedes it. (decision: D1, round 1) (constraint: first script in order test, lint, typecheck, check keeps its check) (constraint: bodies compared after TrimSpace) (constraint: scripts with different bodies each keep their check) (evidence: project/detect.go; project/detect_test.go) (source: request)
- No golden regeneration: no existing detect case or golden entry has duplicate npm script bodies; Build adds a duplicate case to TestDetectNpmEdgeCases. (decision: D2, round 1) (evidence: project/testdata/golden.json; project/detect_test.go) (assumption: A scratch python scan of golden.json (not a probe) showed no duplicates; the request's update-only-where-pinned wording is interpreted as no update when none pins.) (source: request)
- Acceptance runs project.Detect through the existing bundler_detect_probe via a new step file. (decision: D3, round 1) (evidence: features/steps/coord-detect-cargo__detect.js; features/steps/bundler_detect_probe/main.go) (source: request)

## Source comparison
- Addressed: acceptance 1, typecheck and check with the body `tsc --noEmit` give a typecheck check only and no `check` or `npm-check` entry (scenario "A package.json whose typecheck and check scripts both have the body `tsc --noEmit` is detected").
- Addressed: acceptance 2, test and lint with different bodies give both checks with their own commands (scenario "A package.json whose test and lint scripts have different bodies is detected").
- Addressed: acceptance 3, lint and check with the same body apart from surrounding whitespace give a lint check only (scenario "A package.json whose lint and check scripts have the same body apart from surrounding whitespace is detected").
- Addressed: acceptance 4, test, lint and check sharing one body give the test check only (scenario "A package.json with test, lint and check scripts that all share one body is detected").
- Addressed: updating npm cases in `project/detect_test.go` only where a duplicate matters, and the golden only where it pins one (none does), in Tests below.
- Preserved literals: `detectNpm`, `project.Detect`, `test`, `lint`, `typecheck`, `check`, `npm-check`, `tsc --noEmit`, `project/detect.go`, `project/detect_test.go`, `project/testdata/golden.json`, `go test ./... -update`.
- Omitted deliberately: any change to the package-manager choice, setup commands, placeholder skip, runner detection and other detectors.

## Tests
- A later npm script with a body equal (after trimming) to an already added script gets no check, and the first one keeps it: add a duplicate-body case to `TestDetectNpmEdgeCases` in `project/detect_test.go` (unit)
- Existing npm cases with distinct bodies, the placeholder skip, package managers, setup commands and runner detection keep passing: `TestDetectNpmScripts`, `TestDetectPackageManagers`, `TestDetectAlternativeManagerScriptsAndRunner` and the golden detect comparison (existing)
- The four requested outcomes through the real `project.Detect` entry point: the four scenarios of acceptance.feature, which run a built Go probe over `project.Detect` (scenario)

## Feasibility
- none
