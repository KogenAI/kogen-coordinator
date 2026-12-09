# Detect a pytest check from a tracked pytest.ini

Slug: detect-python-pytest-ini-test-check
Model: not applicable — deterministic transformation of the files map and tracked list, with no lifecycle state
Acceptance:
- .kogen/intents/detect-python-pytest-ini-test-check/acceptance.feature
- features/steps/detect-python-pytest-ini-test-check__detect.js

In `project/detect.go`, `detectPython` (behind `project.Detect`) adds the check `python-test` running `pytest` only when the text of a tracked `pyproject.toml` or `requirements.txt` mentions `pytest`. After this change a tracked root `pytest.ini` also adds that same check, so a project that configures pytest only through `pytest.ini` (installing it from a constraints file or a Makefile) gets a test check. The check is added once, whichever signals matched; its name, command and position among the checks are unchanged. Like the other config files in that function, `pytest.ini` counts only through the `tracked` list: a `pytest.ini` key in the files map that is not tracked does not count. The rule applies inside a recognised Python project (a tracked `pyproject.toml` or `requirements.txt` with its text in the files map), and it does not need `requirements.txt`: the setup stays `python -m pip install -e .` when only `pyproject.toml` is present. A tracked `pytest.ini` alone, with no manifest, is still not a Python project and adds nothing.

Unchanged: setup commands, the other checks, fix commands, the protected-name list and order, every other detector. Nothing is removed and no option is added.

The Build updates `TestDetectPython` in `project/detect_test.go`: it adds cases for the new rule, and changes the existing cases whose tracked list includes `pytest.ini` inside a Python project and whose expectation lacked `python-test` (including the case named "pytest.ini alone is not pytest mention", which now expects the test check; and the "all configs in order" and "all mypy sources and protection order" cases, where `python-test` is now listed first among the checks).

## Decisions
- Extend the existing `python-test` condition in `detectPython` with a tracked `pytest.ini`, so a single `if` appends the check once however many signals match. (constraint: exactly one check named python-test appears when a pytest mention and pytest.ini both match) (constraint: the check does not require requirements.txt) (constraint: a pytest.ini that is not in the tracked list does not count, even if its text is in the files map) (evidence: project/detect.go; project/detect_test.go) (source: request)
- A tracked `pytest.ini` without `pyproject.toml` or `requirements.txt` still adds nothing, because the existing early return for non-Python roots stays. (evidence: project/detect.go; project/detect_test.go) (assumption: the existing recognition of a Python project is unchanged by this request) (source: request)
- `pytest.ini` stays in the protected-name list as before. (evidence: project/detect.go) (source: request)
- Acceptance drives the real exported `project.Detect` through the existing `features/steps/bundler_detect_probe` program, following the earlier Python Detect Intents. (evidence: features/steps/bundler_detect_probe/main.go; features/steps/detect-python-mypy-check__detect.js) (source: request)
- Cover the rule in `TestDetectPython` in `project/detect_test.go`, updating the existing cases that expected no test check for a tracked `pytest.ini`; `.kogen/project.yaml` is not edited. (evidence: project/detect_test.go) (assumption: Control patches were verified to apply with git apply on a scratch copy of detect.go; the acceptance suite itself was not run.) (source: request)
- Extend the existing python-test condition in detectPython with a tracked pytest.ini so one if appends the check once. (decision: D1, round 1) (constraint: exactly one check named python-test when a pytest mention and pytest.ini both match) (constraint: the check does not require requirements.txt) (constraint: a pytest.ini not in the tracked list does not count) (evidence: project/detect.go; project/detect_test.go) (source: request)
- A tracked pytest.ini without pyproject.toml or requirements.txt still adds nothing; the early return for non-Python roots stays. (decision: D2, round 1) (evidence: project/detect.go; project/detect_test.go) (assumption: The request does not say whether pytest.ini alone should make a Python project; the existing recognition rule is kept.) (source: request)
- pytest.ini stays in the protected-name list unchanged. (decision: D3, round 1) (evidence: project/detect.go) (source: request)
- Acceptance drives project.Detect through the existing bundler_detect_probe program. (decision: D4, round 1) (evidence: features/steps/bundler_detect_probe/main.go; features/steps/detect-python-mypy-check__detect.js) (source: request)
- Cover the rule in TestDetectPython, updating existing cases that expected no test check for a tracked pytest.ini. (decision: D5, round 1) (evidence: project/detect_test.go) (assumption: The control patches were verified to apply with git apply on a scratch copy of detect.go; acceptance and go test were not run.) (source: request)

## Source comparison
- Addressed: acceptance 1, requirements.txt listing only `requests` with a tracked pytest.ini yields `python-test` running `pytest` (first scenario); ignoring pytest.ini is rejected.
- Addressed: acceptance 2, pyproject.toml without pytest mention, no requirements.txt, tracked pytest.ini yields `python-test` and setup `python -m pip install -e .` (second scenario); requiring requirements.txt is rejected.
- Addressed: acceptance 3, requirements.txt listing pytest plus tracked pytest.ini yields exactly one check named `python-test` (third scenario); one check per signal is rejected.
- Addressed: acceptance 4, a project without tracked pytest.ini yields no `python-test` (fourth scenario, which also puts a pytest.ini text in the files map untracked); adding it for every Python project or reading the files map is rejected.
- Preserved literals: `python-test`, `pytest`, `pytest.ini`, `python -m pip install -e .`, `requirements.txt`, `pyproject.toml`, `detectPython`, `project/detect.go`, `project/detect_test.go`.

## Tests
- A tracked pytest.ini adds `python-test` once (also with a pytest mention, with pyproject only, with requirements only); an untracked pytest.ini or a root without a Python manifest adds nothing; existing cases with a tracked pytest.ini now expect `python-test`: add and update table cases in `TestDetectPython` in `project/detect_test.go` (unit)
- The four requested outcomes through the real `project.Detect` entry point: the four scenarios of acceptance.feature, which run a built Go probe over `project.Detect` (scenario)

## Feasibility
- none
