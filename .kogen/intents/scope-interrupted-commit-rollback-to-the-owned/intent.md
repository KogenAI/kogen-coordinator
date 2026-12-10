# Scope interrupted rollback to the owned commit

Slug: scope-interrupted-commit-rollback-to-the-owned
Model: .kogen/intents/scope-interrupted-commit-rollback-to-the-owned/model.qnt invariants=ForeignRefSurvives,OwnedCommitRollsBack,RollbackRequiresOwnership seed=17 samples=1000 steps=20
Acceptance:
- .kogen/intents/scope-interrupted-commit-rollback-to-the-owned/acceptance.feature
- features/steps/scope-interrupted-commit-rollback-to-the-owned__rollback.js
- features/steps/scope-interrupted-commit-rollback-to-the-owned__driver/main.go

Establish ownership of the landed commit before rollback and require HEAD to still name that commit when restoring the starting ref. Interrupting a commit while another operation moves HEAD preserves the other operation's ref value. An interrupted commit proven to belong to the operation is rolled back when it still owns HEAD. The checks in `.kogen/project.yaml` pass.

Replace the interrupted-commit target selection that treats any changed HEAD as owned; do not keep that selection as a fallback. This is the defect identified on origin/main at `git/commit.go:63–68` and `git/commit.go:234–237`. Restrict implementation to commit ownership and guarded rollback, with focused regression coverage. No new public API, configuration, or user-facing option is needed.

## Decisions
- Establish ownership of the landed commit before rollback and require HEAD to still name that commit when restoring the starting ref. Ownership proof must distinguish the operation's landed commit from another operation's commit; the contract does not prescribe a particular attribution mechanism. (decision: D4, round 1) (evidence: git/commit.go) (revises: D1 because The request requires ownership proof and conditional restoration, not invocation-specific reflog attribution.) (source: request)
- Keep interruption cleanup safe at both existing calls to undoIfLanded, including a commit command that times out after landing; retain the existing interrupt and timeout error behavior, message-file cleanup, and working-tree edits. (decision: D2, round 1) (evidence: git/commit.go; git/commit_test.go; git/deadline_test.go; README.md) (source: request)
- Preserve the existing hook-validation and successful-commit behavior and existing useful checks; exercise the public Repo.Commit API with real Git and sys.Session interruption, and run all four configured checks without changing their commands. (decision: D3, round 1) (evidence: git/commit.go; git/commit_test.go; .kogen/project.yaml; scripts/check-commands.txt) (source: request)

## Source comparison
- Addressed — Request Build 1 and Acceptance 1: the ownership decision above and the complete `Concurrent ref update` scenario cover independent ref moves before landing, after landing, and at restoration. The competing commit can resemble the reviewed commit without belonging to this invocation; the scenario asserts the independent ref's actual object identity survives. Ownership proof is required, but no particular attribution mechanism is mandated.
- Addressed — Request Acceptance 2: `Owned commit` exercises an interrupted public Commit call whose own commit has landed and still owns HEAD, then checks restoration to the recorded starting commit and preservation of the edit.
- Addressed — Request Acceptance 3: `Existing checks` runs `format`, `compile`, `vet`, and `go-test` with the exact commands in `.kogen/project.yaml`, separately to keep each step bounded. The feature declares exactly one Scenario for each required name: `Concurrent ref update`, `Owned commit`, `Existing checks`.
- Addressed — Request's supplied slug, Intent paths, step-folder naming and sentence prefix are retained throughout this package. The model describes ownership proof, interruption, a competing update, and conditional restoration.
- Superseded — the unsafe changed-HEAD selection identified in the Request Background is replaced, not retained as compatibility behavior. No requested behavior is omitted or knowingly conflicting. Existing hook and timeout coverage remains supported, not retired.

## Tests
- Concurrent ref updates survive interrupted cleanup: add focused real-Git regression coverage in git/commit_test.go and exercise all scheduled ref moves through the Concurrent ref update scenario (regression)
- An owned landed commit is rolled back only while still owning HEAD: retain TestInterruptDuringCommitWaitsForGitAndUndoesALandedCommit and exercise the Owned commit scenario through Repo.Commit (integration)
- Configured checks pass: the Existing checks scenario runs the exact format, compile, vet, and go-test commands from .kogen/project.yaml (existing)

## Feasibility
- Git documentation discovery returned the official git-scm.com source. Retrieved https://git-scm.com/docs/git (GIT_REFLOG_ACTION), https://git-scm.com/docs/git-reflog (reference logs), and https://git-scm.com/docs/git-update-ref (three-argument expected-old-value semantics); these fetched pages were marked untrusted and used only as technical evidence. One initial update-ref text search returned not_found; the subsequent matching-heading fetch retrieved the relevant semantics.
- A real local Git probe observed invocation attribution as `kogen-ownership-probe: owned` and observed a stale expected-old-value update leave HEAD unchanged. The configured make check passed on the unchanged implementation. (probe: exit 0)
- Individual configured commands were measured separately: build 22 s, vet 5 s, and go-test 74 s, each inside the acceptance per-step limit. The earlier combined make check took 187 s, so acceptance does not put the combined suite into one step. (probe: exit 0)
- The first model typecheck found that head is a built-in name; the submitted model uses currentRef instead.
- evidence: {"id":"rollback-observer","kind":"observer","inputs":["features/steps/scope-interrupted-commit-rollback-to-the-owned__driver/main.go"],"observers":["features/steps/scope-interrupted-commit-rollback-to-the-owned__rollback.js","features/steps/scope-interrupted-commit-rollback-to-the-owned__driver/main.go"],"checks":[{"name":"good","command":"\"$KOGEN_NODE\" features/steps/scope-interrupted-commit-rollback-to-the-owned__rollback.js good","exit":0,"output":"concurrent: accepted\nowned: accepted\n"},{"name":"bad","command":"\"$KOGEN_NODE\" features/steps/scope-interrupted-commit-rollback-to-the-owned__rollback.js bad","exit":1,"output":"concurrent: rejected\nowned: rejected\n"}]}
