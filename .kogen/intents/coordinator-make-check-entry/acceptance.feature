Feature: One make check entry point
  This feature adds a Makefile with a check target that runs the repository's checks in order and stops at the first failure.

  Scenario: `make check` runs the listed checks in order
    When coordinator-make-check-entry: make -n check is run at the repository root
    Then coordinator-make-check-entry: it prints exactly these commands in this order:
      """
      test -z "$(gofmt -l .)"
      go build ./...
      go vet ./...
      GOFLAGS=-trimpath go test ./...
      """
    When coordinator-make-check-entry: make -n check is run in a scratch copy of the Makefile where a file named check also exists
    Then coordinator-make-check-entry: it prints exactly these commands in this order:
      """
      test -z "$(gofmt -l .)"
      go build ./...
      go vet ./...
      GOFLAGS=-trimpath go test ./...
      """

  Scenario: It stops at the first failure
    Given coordinator-make-check-entry: a scratch directory with stub gofmt and go programs that record their calls
    When coordinator-make-check-entry: make check is run in a scratch copy of the Makefile where "gofmt" fails
    Then coordinator-make-check-entry: make exits non-zero and the stub programs recorded exactly these calls:
      """
      gofmt -l .
      """
    When coordinator-make-check-entry: make check is run in a scratch copy of the Makefile where "go build" fails
    Then coordinator-make-check-entry: make exits non-zero and the stub programs recorded exactly these calls:
      """
      gofmt -l .
      go build ./... GOFLAGS=
      """

  Scenario: The README names it
    Then coordinator-make-check-entry: README.md has a paragraph that tells the reader to run make check before finishing a change

  Scenario: Nothing else changes
    Then coordinator-make-check-entry: the project configuration file is byte for byte as at the base commit
    And coordinator-make-check-entry: the commands make -n check prints are the check commands listed in the project configuration file
