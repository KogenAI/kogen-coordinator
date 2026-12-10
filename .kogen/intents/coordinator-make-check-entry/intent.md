# Add a make check entry point

Slug: coordinator-make-check-entry
Model: not applicable — a static Makefile and a README sentence, with no lifecycle state
Acceptance:
- .kogen/intents/coordinator-make-check-entry/acceptance.feature
- features/steps/coordinator-make-check-entry__make.js

Add a `Makefile` at the repository root with a `check` target, declared `.PHONY`, that runs exactly these commands, in this order:

1. `test -z "$(gofmt -l .)"`
2. `go build ./...`
3. `go vet ./...`
4. `GOFLAGS=-trimpath go test ./...`

The target stops at the first failure: make runs no later command and itself exits non-zero (make's own status, not the failing command's code). README.md mentions `make check` as the one command to run before a change is finished. `.kogen/project.yaml` stays as it is; no check is added, no command is changed and no test is touched. Nothing is replaced or removed.

## Decisions
- The recipe has one line per command, in the listed order, with no `-` or `@` prefix and no `||`, `;` or `&&` joining. In the Makefile the first command is written `test -z "$$(gofmt -l .)"`, because make would otherwise expand `$(gofmt -l .)` itself; `make -n check` must print it as `test -z "$(gofmt -l .)"`. (source: request)
- `check` is declared with `.PHONY: check`, so a file named `check` never makes the target up to date. (source: request)
- The target stops at the first failure: make's default recipe behavior, so make exits non-zero (status is not checked) and runs no later command. (source: request)
- README.md mentions `make check` as the one command to run before a change is finished. Where and in what words is the implementer's choice. (source: request)
- `.kogen/project.yaml` is unchanged and so are all test files. (source: request)

## Source comparison
- Addressed: the four commands in the stated order, `.PHONY`, and stopping at the first failure with make's own non-zero exit: scenarios "`make check` runs the listed checks in order" and "It stops at the first failure".
- Addressed: the README mention: scenario "The README names it".
- Addressed: `.kogen/project.yaml` byte-for-byte unchanged, and its four check commands being the Makefile's commands: scenario "Nothing else changes".
- Omitted deliberately: any other target, a Makefile variable, a `fix` target, a race-enabled test run and any change to tests, as the request lists none of them.
- Decided (technical): the exact non-zero exit value is not asserted, as the request says.

## Tests
- The Makefile `check` target prints the four commands in order and is phony: acceptance scenario "`make check` runs the listed checks in order" using `make -n check` (scenario)
- A failing command stops make with a non-zero exit and no later command runs: acceptance scenario "It stops at the first failure" using stub `gofmt` and `go` programs in a scratch copy (scenario)
- README.md names `make check`: acceptance scenario "The README names it" (scenario)
- `.kogen/project.yaml` is unchanged: acceptance scenario "Nothing else changes" (scenario)
- The configured checks keep covering the repository's Go code: the existing format, compile, vet and go-test checks (existing)

## Feasibility
- none
