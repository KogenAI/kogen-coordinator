# Report every failing check in make check

Slug: kogen-coordinator-check-all-failures
Model: not applicable — a stateless shell runner whose output depends only on its command list
Acceptance:
- .kogen/intents/kogen-coordinator-check-all-failures/acceptance.feature
- features/steps/kogen-coordinator-check-all-failures__runner.js

`make check` today runs four commands in one recipe, so it stops at the first failing command and hides every later failure. After this change `make check` runs the same four commands in the same order (`test -z "$(gofmt -l .)"`, `go build ./...`, `go vet ./...`, `GOFLAGS=-trimpath go test ./...`), keeps going after a failure, and ends with one summary block.

The runner is a POSIX `sh` script in a new `scripts/` directory, called from the Makefile `check` target. Its interface: it is run as `sh <runner> <command-list-file>`, where the file holds one shell command per line (blank lines ignored). The Makefile `check` target runs the runner with the path of a command-list file that lives under `scripts/` and holds the four commands above, one per line, in that order; the Makefile no longer lists the commands itself. The recipe line names the runner and the list file by their `scripts/` paths, so that `make -n check` shows them. Acceptance finds both paths at run time from the `make -n check` output, so their file names are the Build's choice.

The runner runs each command with `sh -c` in the current directory, in file order, and prints to standard output:
- for each failed command, in order, a line `== FAIL <command>` followed by that command's full output (standard output and error), above the summary;
- after the last command, the line `check summary:` and then one line per command in order, `PASS <command>` or `FAIL <command>`, as the last lines of the output.
It exits non-zero when any command failed and zero when all passed. The output of a passing command is not printed. No new dependency.

## Decisions
- The runner is a `scripts/` script that takes a command-list file as its only argument, and the Makefile calls it with a list file under `scripts/`. The file names are the Build's choice; acceptance discovers them from `make -n check`.  (evidence: Makefile) (assumption: the runner interface of one list-file argument is acceptable) (source: request)
- `make check` runs every command it runs today, in the same order, and keeps going after a command fails. (evidence: Makefile; .kogen/project.yaml) (source: request)
- After the last command it prints one summary block that starts with the line `check summary:` and then one line per command, `PASS <command>` or `FAIL <command>`; the full output of each failed command appears above the summary under a line `== FAIL <command>`. (source: request)
- `make check` exits non-zero when any command failed and zero when all passed. (source: request)
- The output of passing commands is not printed, since the request asks only for failed output. (assumption: hiding passing command output is acceptable) (source: request)
- Acceptance runs the runner on its own command list in a temporary directory, so it does not depend on the repository's own tests failing. The repository list and the Makefile wiring are checked through `make -n check`, which does not run the commands; the full `make check` is exercised by the project's configured checks. (evidence: .kogen/project.yaml) (source: request)
- Runner is scripts/check.sh taking a command-list file; repository list scripts/check-commands.txt; Makefile check calls the runner. Acceptance drives the runner in a temp dir and checks Makefile wiring via make -n. (decision: D1, round 1) (evidence: Makefile; .kogen/project.yaml) (assumption: File names are shaper-chosen; full make check not run in acceptance because go test ./... could exceed the step limit.) (source: request)

## Source comparison
- Addressed: Build 1 (every command, same order, continue after failure): the runner and its list file; the order is asserted through the Makefile wiring step in "All pass" and the runner scenarios.
- Addressed: Build 2 (summary block, `== FAIL <command>` with full output above): scenarios "Two failures shown together" and "Later commands still run".
- Addressed: Build 3 (exit status): all three scenarios.
- Addressed: Build 4 (script under scripts/, no new dependency): POSIX sh script.
- Addressed: Acceptance 1-3 are the scenarios "All pass", "Two failures shown together" and "Later commands still run". The "two of the commands replaced" is realised as a temporary command list handed to the runner.
- Replaced: the four-line recipe in the Makefile `check` target is replaced by the runner call; no old recipe is kept.
- Unchanged: `.kogen/project.yaml` checks.

## Tests
- All commands pass: exit zero and every command PASS in the summary, plus the Makefile hands the four commands in order to the runner: scenario "All pass" (scenario)
- Two failing commands show together with output above the summary and a non-zero exit: scenario "Two failures shown together" (scenario)
- A failing first command does not stop later commands: scenario "Later commands still run" (scenario)
- The configured checks keep passing unchanged: go-test and the other configured checks (existing)

## Feasibility
- none
