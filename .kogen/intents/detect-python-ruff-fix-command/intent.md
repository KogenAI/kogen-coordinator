# Detect a ruff fix command for Python projects

Slug: detect-python-ruff-fix-command
Model: not applicable — deterministic transformation of the files map and tracked list, with no lifecycle state
Acceptance:
- .kogen/intents/detect-python-ruff-fix-command/acceptance.feature
- features/steps/detect-python-ruff-fix-command__detect.js

In `project/detect.go`, `detectPython` (behind `project.Detect`) adds a `python-lint` check running `python -m ruff check .` when ruff is configured, but adds no fix command, so every violation ruff can correct itself fails the check and costs a Build round. After this change, under exactly the condition that adds the `python-lint` check (a tracked `pyproject.toml` whose text contains `[tool.ruff`, or a tracked `ruff.toml` or `.ruff.toml`), `detectPython` also appends the command `python -m ruff check --fix .` to the `Fix` list of the detected result, once. A Python project without ruff configured (for example only pytest mentioned) gets no such fix command.

Unchanged: setup commands, check names and commands, the `Protect` list, every other detector. `.kogen/project.yaml` is not edited. Nothing is removed and no option is added.

The Build adds table cases for the new behavior to `TestDetectPython` in `project/detect_test.go` and updates the existing cases of that table whose expected `Detected` already contains the `python-lint` check so they also expect the new `Fix` entry.

## Decisions
- Append `python -m ruff check --fix .` inside the existing `if` of `detectPython` that appends the `python-lint` check, so the fix command is added under exactly the same condition and exactly once even when several ruff sources are present. (decision: D1, round 1) (constraint: Fix gains exactly one entry `python -m ruff check --fix .` whenever python-lint is detected) (constraint: no Fix entry for a Python project without ruff configured) (evidence: project/detect.go) (source: request)
- Add table cases to `TestDetectPython` and update the existing lint cases of that table; do not touch `.kogen/project.yaml`. (decision: D2, round 1) (evidence: project/detect_test.go) (source: request)
- Acceptance drives the real exported `project.Detect` through the existing `features/steps/bundler_detect_probe` program, which writes the Detected result as JSON, and compares `Fix` and the check names. (decision: D3, round 1) (evidence: features/steps/detect-go-fix-command-gofmt__detect.js; features/steps/bundler_detect.js) (source: request)

## Source comparison
- Addressed: acceptance 1, a tracked pyproject.toml with a `[tool.ruff]` table yields a python-lint check and Fix exactly `["python -m ruff check --fix ."]` (first scenario).
- Addressed: acceptance 2, a tracked ruff.toml with a tracked requirements.txt and a pyproject.toml without ruff yields Fix exactly `["python -m ruff check --fix ."]`; a pyproject-text-only implementation is rejected (second scenario).
- Addressed: acceptance 3, a pyproject.toml mentioning pytest with no ruff configuration yields an empty Fix while python-test is still reported; an unconditional fix command is rejected (third scenario).
- Preserved literals: `python -m ruff check --fix .`, `python -m ruff check .`, `python-lint`, `python-test`, `detectPython`, `project/detect.go`, `project/detect_test.go`, `.kogen/project.yaml` (not edited).

## Tests
- A ruff-configured Python project (pyproject `[tool.ruff` table or subtable, tracked ruff.toml, tracked .ruff.toml, several sources) gets Fix `python -m ruff check --fix .` once; a project without ruff gets no Fix entry: add and update table cases in `TestDetectPython` in `project/detect_test.go` (unit)
- The three requested outcomes through the real `project.Detect` entry point: the three scenarios of acceptance.feature, which run a built Go probe over `project.Detect` (scenario)

## Feasibility
- none
