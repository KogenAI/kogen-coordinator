# Detect a mypy type check for Python projects

Slug: detect-python-mypy-check
Model: not applicable — deterministic transformation of the files map and tracked list, with no lifecycle state
Acceptance:
- .kogen/intents/detect-python-mypy-check/acceptance.feature
- features/steps/detect-python-mypy-check__detect.js

In `project/detect.go`, `detectPython` (behind `project.Detect`) recognises a Python project by a tracked `pyproject.toml` or `requirements.txt`, adds pytest and ruff checks and protects `ruff.toml`, `.ruff.toml` and `pytest.ini`, but it adds no type check. After this change it also appends a check named `python-typecheck` running `python -m mypy .` when the tracked `pyproject.toml` text contains the table header `[tool.mypy`, or when `mypy.ini` or `.mypy.ini` is a tracked root file. A mere mention of mypy in `requirements.txt` (or anywhere else without a mypy table) does not count, and a `mypy.ini` or `.mypy.ini` that is not in the tracked list does not count even if its text is in the files map. The check goes after the `python-lint` check. `mypy.ini` and `.mypy.ini` join the protected list when tracked.

Unchanged: setup commands, the other check names and commands, the fix commands, the existing protected names and their order, every other detector. `.kogen/project.yaml` is not edited. Nothing is removed and no option is added.

The Build adds table cases for the new behavior to `TestDetectPython` in `project/detect_test.go`.

## Decisions
- Add `{Name: "python-typecheck", Run: "python -m mypy ."}` in `detectPython`, after the whole ruff block (so after `python-lint`), under exactly this condition: tracked `pyproject.toml` whose text contains `[tool.mypy`, or `mypy.ini` or `.mypy.ini` in the tracked list. (constraint: python-typecheck is listed after python-lint when ruff is also configured) (constraint: a bare mention of mypy in requirements.txt or elsewhere does not add the check) (constraint: an untracked mypy.ini or .mypy.ini does not add the check) (evidence: project/detect.go) (source: request)
- Append `mypy.ini` and `.mypy.ini` to the protected-name list, after `pytest.ini`, so each is protected only when it is in the tracked list. (decision: D2, round 1) (constraint: an untracked mypy.ini is not protected) (evidence: project/detect.go) (source: request)
- The check applies to a Python project (tracked pyproject.toml or requirements.txt); a tracked mypy.ini alone without either manifest is not a Python project and adds nothing, as the existing early return stays. (decision: D3, round 1) (evidence: project/detect.go) (assumption: the existing recognition of a Python project is unchanged by the mypy request) (source: request)
- Acceptance drives the real exported `project.Detect` through the existing `features/steps/bundler_detect_probe` program, which writes the Detected result as JSON, following the earlier Python Detect Intents' step files. (decision: D4, round 1) (evidence: features/steps/bundler_detect_probe/main.go; features/steps/detect-python-ruff-format-command__detect.js) (source: request)
- Add table cases to `TestDetectPython`; do not touch `.kogen/project.yaml`. (decision: D5, round 1) (evidence: project/detect_test.go) (source: request)
- Add python-typecheck (python -m mypy .) in detectPython after the ruff block, triggered by a tracked pyproject.toml containing [tool.mypy or tracked mypy.ini/.mypy.ini; protect those ini files when tracked. (decision: D1, round 1) (constraint: listed after python-lint) (constraint: bare mypy mention does not count) (constraint: untracked ini ignored) (evidence: project/detect.go; features/steps/bundler_detect_probe/main.go; features/steps/detect-python-ruff-format-command__detect.js) (assumption: Control patches were verified to apply with git apply on a scratch copy of detect.go; the acceptance suite itself was not run.) (source: request)

## Source comparison
- Addressed: acceptance 1, a pyproject.toml with `[tool.mypy]` yields python-typecheck running `python -m mypy .` after python-lint; placing it before python-lint is rejected (first scenario).
- Addressed: acceptance 2, requirements.txt with a tracked mypy.ini yields python-typecheck and Protect containing mypy.ini; consulting only pyproject.toml is rejected (second scenario).
- Addressed: acceptance 3, a requirements.txt listing mypy without any mypy table or ini file yields no python-typecheck; matching the word mypy anywhere is rejected (third scenario).
- Addressed: acceptance 4, a mypy.ini present in the files map but not tracked yields no python-typecheck and no mypy.ini protection; reading only the files map is rejected (fourth scenario).
- Addressed: `.mypy.ini` as a tracked trigger and protected file is stated by the request and covered by the unit table cases.
- Preserved literals: `python-typecheck`, `python -m mypy .`, `[tool.mypy`, `mypy.ini`, `.mypy.ini`, `python-lint`, `detectPython`, `project/detect.go`, `features/steps/detect-python-mypy-check__detect.js`.

## Tests
- A pyproject `[tool.mypy` table (or subtable), a tracked mypy.ini, a tracked .mypy.ini each add python-typecheck after python-lint and protect the ini file; a mypy mention in requirements.txt or pyproject, or an untracked ini file, adds nothing: add table cases to `TestDetectPython` in `project/detect_test.go` (unit)
- The four requested outcomes through the real `project.Detect` entry point: the four scenarios of acceptance.feature, which run a built Go probe over `project.Detect` (scenario)

## Feasibility
- none
