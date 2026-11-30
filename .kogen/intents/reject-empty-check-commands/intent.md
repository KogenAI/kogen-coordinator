# Reject empty check commands

Slug: reject-empty-check-commands
Model: not applicable — configuration validation is a stateless parse with no state transitions
Acceptance:
- .kogen/intents/reject-empty-check-commands/acceptance.feature
- features/steps/reject-empty-check-commands__load.js

A check definition whose `run` is the empty string is a configuration error, in the committed `.kogen/project.yaml` (`project.ParseConfig` and `project.LoadConfig`) and in the host-local `.kogen/local/checks.yaml` override (`project.LoadConfig`), so a blank command cannot reach command execution. The error is the existing `environment/project_config_invalid` (exit 3) with one `line N: <message>` entry on the line of the offending check; for the local file the detail is the local checks file and no Config is returned. A missing or non-string `run` keeps its existing error. Non-empty check commands, an empty committed `checks: []` list and an empty local `checks: []` list keep their current behavior. Setup, fix and acceptance commands are unchanged (empty values there keep loading). The production change is confined to `project/config.go` and `project/config_test.go`, plus one golden fixture correction: `TestConfigMatchesElixir` case 37 currently records the committed empty check command `run: ''` as accepted, so that single record changes from the empty command to `fmt`, in `project/testdata/golden-gen.exs` (the input line) and in `project/testdata/golden.json` (the case 37 `text` input and its parsed expected check, `["x", "fmt"]`). Every other golden case, the renderer fixtures and the generator logic stay unchanged.

## Decisions
- An empty `run` string is rejected in both check parsers (committed `checks` and local `checks.yaml`) with the same `project_config_invalid` mechanism as the other check errors, reported on the line of the check entry. (evidence: project/config.go; project/config_test.go) (source: request)
- Only the literal empty string is rejected; whitespace-only commands, and empty values for setup, fix and acceptance, are left as they are. (evidence: project/config.go) (source: request)
- Empty collections stay valid: committed `checks: []` loads with zero checks and local `checks: []` changes nothing. (evidence: project/config_test.go) (source: request)
- The error wording is not fixed; acceptance asserts class, reason, exit code, detail file, a single problem line and its line number. (assumption: no exact message text is required) (source: request)
- An empty run string is rejected in both check parsers (committed checks and local checks.yaml) with the existing project_config_invalid mechanism, reported on the line of the check entry. (decision: D1, round 1) (constraint: only the literal empty string is rejected) (evidence: project/config.go; project/config_test.go) (assumption: Scratch run of the feature with the correct patch passed 7/7 and each wrong patch failed its named scenario; this external session's run is not Kogen's record.) (source: request)
- Only the literal empty string is rejected; setup, fix and acceptance empty values and whitespace-only commands are untouched. (decision: D2, round 1) (evidence: project/config.go) (source: request)
- Empty collections stay valid: committed checks: [] loads with zero checks, local checks: [] changes nothing. (decision: D3, round 1) (evidence: project/config_test.go) (source: request)
- Error wording is not fixed; acceptance asserts class, reason, exit, detail file, one problem line and its line number. (decision: D4, round 1) (assumption: No exact message text is required by the request.) (source: request)
- Golden case 37 keeps its nonempty check-route coverage: only the committed empty command `run: ''` becomes `run: fmt` (name `x` unchanged) in the generator input line of `project/testdata/golden-gen.exs` and in the matching `text` and parsed `checks` of case 37 in `project/testdata/golden.json`; the old empty value would now be rejected, so leaving it would make `TestConfigMatchesElixir` fail. The parent parser and the corrected parser both accept the `fmt` case. (decision: D5, round 3) (evidence: project/golden_test.go; project/testdata/golden-gen.exs; project/testdata/golden.json) (source: request)
- The canonical generator needs a Mix project this Go checkout lacks, so the one-record correspondence between the generator line and the golden record is verified explicitly (same text, same parsed check) instead of by regeneration; `-update` is not used because it never rewrites recorded inputs. (decision: D6, round 3) (evidence: README.md golden files section) (source: request)
- The existing wrong-implementation controls are kept unchanged, including "empty acceptance run rejected", which guards that empty acceptance commands keep loading. (decision: D7, round 3) (evidence: .kogen/intents/reject-empty-check-commands/controls.json) (source: request)

## Source comparison
- Committed empty run rejected with a line-specific error (addressed, acceptance scenarios 1 and 2; project/config_test.go case).
- Local override empty run fails LoadConfig with no Config (addressed, scenario 3; local malformed-file table case).
- Non-empty commands and empty checks lists keep behavior (addressed, scenarios 4 to 6).
- Setup, fix and acceptance empty values keep loading (addressed, scenario 7; control "empty acceptance run rejected" preserved).
- Golden case 37 fixture correction `run: ''` to `fmt` in golden-gen.exs and golden.json (addressed, D5, D6; protected by the existing `TestConfigMatchesElixir`). Earlier statement "no golden artifact changes" is superseded by this correction.
- Other golden cases, renderer fixtures, generator logic (omitted on purpose, unchanged).

## Tests
- Committed empty run string is rejected by ParseConfig with a line-specific error: add a case to project/config_test.go (unit)
- Local check override with an empty run string fails LoadConfig and returns no Config: add a case to the malformed local file table in project/config_test.go (unit)
- Non-empty commands and empty checks lists keep loading: existing tests plus acceptance scenarios (existing)
- Empty setup, fix and acceptance run values are still accepted: scenario in acceptance.feature (scenario)
- End to end through the real entry points: scenarios in acceptance.feature (scenario)
- Golden case 37 with the nonempty fmt command still parses to the recorded check: TestConfigMatchesElixir in project/golden_test.go over the corrected record (existing)
- Empty-command regressions must fail on the old parser: the committed and local cases added to project/config_test.go fail when the old parser is restored and pass with the fix (regression)

## Feasibility
- none
