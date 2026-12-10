Feature: Scope interrupted commit rollback to the owned commit
  This feature exercises git.Repo.Commit against real local Git repositories.
  The competing commit deliberately has the reviewed tree, starting parent,
  and Kogen-Intent message, but is created by an independent operation.

  Scenario: Concurrent ref update
    Given scope-interrupted-commit-rollback-to-the-owned: the real Git rollback driver is available
    When scope-interrupted-commit-rollback-to-the-owned: the commit is interrupted with independent ref updates at these boundaries:
      | before landing |
      | after landing  |
      | during restore |
    Then scope-interrupted-commit-rollback-to-the-owned: each independent ref value survives and the verified edit remains:
      """
      verified edit
      """

  Scenario: Owned commit
    Given scope-interrupted-commit-rollback-to-the-owned: the real Git rollback driver is available
    When scope-interrupted-commit-rollback-to-the-owned: the commit is interrupted after its own commit lands without another ref update
    Then scope-interrupted-commit-rollback-to-the-owned: HEAD is restored to the starting commit and the verified edit remains:
      """
      verified edit
      """

  Scenario: Existing checks
    When scope-interrupted-commit-rollback-to-the-owned: the configured check "format" runs "test -z \"$(gofmt -l .)\""
    And scope-interrupted-commit-rollback-to-the-owned: the configured check "compile" runs "go build ./..."
    And scope-interrupted-commit-rollback-to-the-owned: the configured check "vet" runs "go vet ./..."
    And scope-interrupted-commit-rollback-to-the-owned: the configured check "go-test" runs "GOFLAGS=-trimpath go test ./..."
    Then scope-interrupted-commit-rollback-to-the-owned: these configured checks pass:
      | format  |
      | compile |
      | vet     |
      | go-test |
