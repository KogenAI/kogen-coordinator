Feature: make check reports every failing check in one run
  This feature describes the check runner that make check calls.

  Scenario: All pass
    Given kogen-coordinator-check-all-failures: a command list file with the lines:
      """
      echo alpha
      true
      echo gamma
      """
    When kogen-coordinator-check-all-failures: the runner is run on the command list
    Then kogen-coordinator-check-all-failures: the runner exits with status 0
    And kogen-coordinator-check-all-failures: the summary lists exactly:
      """
      PASS echo alpha
      PASS true
      PASS echo gamma
      """
    And kogen-coordinator-check-all-failures: make check hands these commands to the runner in order:
      """
      test -z "$(gofmt -l .)"
      go build ./...
      go vet ./...
      GOFLAGS=-trimpath go test ./...
      """

  Scenario: Two failures shown together
    Given kogen-coordinator-check-all-failures: a command list file with the lines:
      """
      echo first-ok
      echo boom-one >&2; exit 3
      echo middle-ok
      echo boom-two; exit 4
      """
    When kogen-coordinator-check-all-failures: the runner is run on the command list
    Then kogen-coordinator-check-all-failures: the runner exits with a non-zero status
    And kogen-coordinator-check-all-failures: the output above the summary contains these lines in order:
      """
      == FAIL echo boom-one >&2; exit 3
      boom-one
      == FAIL echo boom-two; exit 4
      boom-two
      """
    And kogen-coordinator-check-all-failures: the summary lists exactly:
      """
      PASS echo first-ok
      FAIL echo boom-one >&2; exit 3
      PASS echo middle-ok
      FAIL echo boom-two; exit 4
      """

  Scenario: Later commands still run
    Given kogen-coordinator-check-all-failures: a command list file with the lines:
      """
      exit 1
      echo ran > second.marker
      exit 2
      """
    When kogen-coordinator-check-all-failures: the runner is run on the command list
    Then kogen-coordinator-check-all-failures: the summary lists exactly:
      """
      FAIL exit 1
      PASS echo ran > second.marker
      FAIL exit 2
      """
    And kogen-coordinator-check-all-failures: the file "second.marker" exists in the temporary directory
    And kogen-coordinator-check-all-failures: the runner exits with a non-zero status
