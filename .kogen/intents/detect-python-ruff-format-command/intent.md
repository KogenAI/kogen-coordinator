# Detect a ruff format check and fix for Python

Slug: detect-python-ruff-format-command
Model: not applicable — deterministic transformation of the files map and tracked list, with no lifecycle state
Acceptance:
- .kogen/intents/detect-python-ruff-format-command/acceptance.feature
- features/steps/detect-python-ruff-format-command__detect.js

In `project/detect.go`, `detectPython` (behind `project.Detect`) adds a `python-lint` check running `python -m ruff check .` and the fix command `python -m ruff check --fix .` when ruff is configured, but nothing checks or fixes formatting. After this change, under exactly the condition that adds `python-lint` (a tracked `pyproject.toml` whose text contains `[tool.ruff`, or a tracked `ruff.toml` or `.ruff.toml`), `detectPython` also appends a check named `python-format` running `python -m ruff format --check .` right after the `python-lint` check, and appends the fix command `python -m ruff format .` right after `python -m ruff check --fix .`, so formatting runs last. A Python project without ruff configured gets neither the check nor the fix command. Fix commands that earlier detectors already added (for example `gofmt -w .`) are kept before the ruff ones.

Unchanged: setup commands, other check names and commands, the `Protect` list, every other detector. `.kogen/project.yaml` is not edited. Nothing is removed and no option is added.

The Build adds table cases for the new behavior to `TestDetectPython` in `project/detect_test.go` and updates the existing cases of that table whose expected `Detected` already contains the `python-lint` check so they also expect the `python-format` check after it and the `python -m ruff format .` fix entry after `python -m ruff check --fix .`.

## Decisions
- Append the `python-format` check right after the `python-lint` check, and `python -m ruff format .` right after `python -m ruff check --fix .`, inside the existing `if` of `detectPython`, so both are added under exactly the same condition and once even when several ruff sources are present. (decision: D1, round 1) (constraint: Checks order is python-lint then python-format) (constraint: Fix order is python -m ruff check --fix . then python -m ruff format .) (constraint: a Python project without ruff configuration gets no python-format check and no format fix) (evidence: project/detect.go) (source: request)
- The new check is `{Name: "python-format", Run: "python -m ruff format --check ."}`; the fix entry is the text `python -m ruff format .`. (decision: D2, round 1) (evidence: project/detect.go) (source: request)
- Add table cases to `TestDetectPython` and update its existing lint cases; do not touch `.kogen/project.yaml`. (decision: D3, round 1) (evidence: project/detect_test.go) (source: request)
- Acceptance drives the real exported `project.Detect` through the existing `features/steps/bundler_detect_probe` program, which writes the Detected result as JSON, following the earlier ruff fix Intent's step file. (decision: D4, round 1) (evidence: features/steps/bundler_detect_probe/main.go; features/steps/detect-python-ruff-fix-command__detect.js) (source: request)

## Source comparison
- Addressed: acceptance 1, a pyproject.toml with a tool.ruff table yields checks python-lint then python-format with run `python -m ruff format --check .`; python-format placed before python-lint is rejected (first scenario).
- Addressed: acceptance 2, a tracked ruff.toml with requirements.txt yields Fix `python -m ruff check --fix .` then `python -m ruff format .`; the reverse order is rejected (second scenario).
- Addressed: acceptance 3, pytest without ruff yields only python-test and an empty Fix; adding python-format for every Python project is rejected (third scenario).
- Addressed: acceptance 4, a Go module plus a ruff-configured Python project yields Fix `gofmt -w .`, then both ruff commands, and python-format among the Go checks; replacing earlier fix commands is rejected (fourth scenario).
- Preserved literals: `python-format`, `python -m ruff format --check .`, `python -m ruff format .`, `python-lint`, `python -m ruff check --fix .`, `detectPython`, `project/detect.go`, `project/detect_test.go`.

## Tests
- A ruff-configured Python project (pyproject `[tool.ruff` table or subtable, tracked ruff.toml, tracked .ruff.toml, several sources) gets the python-format check after python-lint and the format fix after the lint fix; a project without ruff gets neither: add and update table cases in `TestDetectPython` in `project/detect_test.go` (unit)
- The four requested outcomes through the real `project.Detect` entry point: the four scenarios of acceptance.feature, which run a built Go probe over `project.Detect` (scenario)

## Feasibility
- none
