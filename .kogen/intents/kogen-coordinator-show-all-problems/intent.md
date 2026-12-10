# Report every Gherkin syntax error at once

Slug: kogen-coordinator-show-all-problems
Model: not applicable — a stateless parse of feature text into a list of problems
Acceptance:
- .kogen/intents/kogen-coordinator-show-all-problems/acceptance.feature
- features/steps/kogen-coordinator-show-all-problems__problems.js
- features/steps/kogen-coordinator-show-all-problems__driver/main.go

`project.CheckIntent` (project/intent.go) reports only the first Gherkin syntax error that `project.ParseGherkin` (project/gherkin.go) finds, so a file with three broken lines needs three runs to fix. The owner wants every problem shown in one pass.

`ParseGherkin` keeps parsing after a syntax error and returns every syntax error it found, each with its line number and message. The intent loader reports one line per syntax error, `acceptance.feature line <n>: <message>`, in line order, followed by the intent lint lines as today. A file with one syntax error produces the same single syntax line as today, and a valid file parses to the same scenarios as before. The checks in `.kogen/project.yaml` pass unchanged.

The acceptance steps drive the loader through `project.CheckIntent` on a temporary Git repository with an in-memory overlay (an `intent.md` whose title ends with a period, so one known lint line follows the syntax lines), and drive `project.ParseGherkin` directly for the valid file. The step file runs `go run ./features/steps/kogen-coordinator-show-all-problems__driver/main.go load` or `parse` with the feature text on stdin; the driver prints one JSON object. The Existing checks scenario reads the `run` command of each named check from `.kogen/project.yaml` and runs it, with the `go-test` check narrowed from `./...` to `./project ./contract`, the packages that contain `ParseGherkin` and pin its API.

## Decisions
- `ParseGherkin` keeps its signature. On failure it still returns a `*GherkinError` whose `Line` and `Message` are the first (lowest line) problem, so `Error()` and existing callers read it as before, and the error gains `Problems []GherkinProblem` (`Line int`, `Message string`) holding every syntax error found, the first included, in line order, with no scenarios returned. (decision: D1, round 1) (evidence: project/gherkin.go; project/intent.go; project/gherkin_test.go; contract/feature_test.go; project/golden_test.go) (source: request)
- Recovery rule: a line that fails is discarded and parsing resumes with the next line; each line yields at most one problem; an Outline without Examples rows is reported at its own Scenario Outline line even though it is detected later, and problems are ordered by line (stable). The unclosed doc string is reported at its opening line. (decision: D2, round 1) (evidence: project/gherkin.go) (source: request)
- To avoid cascades, `expected Feature:, got: ...` is reported once for the first non-Feature line before `Feature:`, later such lines are skipped silently, and `the file has no Feature:` is added only when no other problem exists, so files that today fail with one message still produce that one message. (decision: D3, round 1) (evidence: project/gherkin.go; project/gherkin_test.go) (assumption: which follow-on errors count as separate problems after an error is not specified; the cascade-avoiding rule above is the recommended reading) (source: request)
- `CheckIntent` writes one `acceptance.feature line <n>: <message>` line per entry of `Problems` in order, then the `lintIntent(intent, nil, false, ...)` lines as today, in the same `intent/parse` error; no flag or setting is added. (decision: D4, round 1) (evidence: project/intent.go) (source: request)
- The Existing checks scenario narrows `go-test` to `./project ./contract` to stay inside the 120 s per-step approval limit; the full `go-test` check still runs in the project's configured checks. (decision: D5, round 1) (evidence: .kogen/project.yaml) (assumption: a narrowed go test run is an acceptable acceptance proxy for the unchanged `go test ./...` check) (source: request)

## Source comparison
- Addressed: Build 1, `ParseGherkin` keeps parsing and returns every syntax error with line and message (D1, D2; scenario "Several errors reported" through the loader, with an Outline whose error is detected after a later one to pin line order).
- Addressed: Build 2, the loader's per-error `acceptance.feature line <n>: <message>` lines in line order followed by lint lines (D4; "Several errors reported").
- Addressed: Acceptance 2, one error unchanged ("One error unchanged"; existing single-error tests in `project/gherkin_test.go` and the golden test keep reading `Line` and `Message`).
- Addressed: Acceptance 3, valid file unchanged ("Valid file unchanged", plus the existing parser and golden tests).
- Addressed: Acceptance 4, existing checks ("Existing checks", D5).
- Omitted: nothing is replaced or retired.

## Tests
- `ParseGherkin` returns every syntax error in line order with `Line` and `Message`, with the first also in `Line` and `Message`: add a table test `TestGherkinReportsEveryProblem` in `project/gherkin_test.go` covering several errors, an Outline without Examples rows detected after a later error, an unclosed doc string, and a file without `Feature:` (unit)
- The loader reports one line per syntax error in line order before the lint lines: "Several errors reported" in the acceptance feature through `CheckIntent` (scenario)
- One syntax error gives the same single line as before: "One error unchanged", and keep the single-error cases of `TestGherkinProblems` and `TestGherkinMalformedOutlineReturnsLineProblem` (existing)
- A valid file parses to the same scenarios: "Valid file unchanged", and keep `TestGherkinMatchesElixir` and the other parser tests (existing)
- The project's configured checks pass unchanged: "Existing checks" in the acceptance feature (existing)

## Feasibility
- none
