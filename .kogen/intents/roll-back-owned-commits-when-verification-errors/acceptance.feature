Feature: A commit whose verification fails is rolled back only while it is Kogen's own

  This feature covers Repo.Commit when a Git query that reads the new commit back fails after Git reported a successful commit.

  Scenario: Failed query rolls back
    When roll-back-owned-commits-when-verification-errors: Kogen commits the candidate once for each of these queries failing after the commit landed:
      | tree       |
      | parent     |
      | raw commit |
      | trailers   |
    Then roll-back-owned-commits-when-verification-errors: in every run HEAD is the starting commit again and the error carries the query failure

  Scenario: Foreign commit kept
    When roll-back-owned-commits-when-verification-errors: Kogen commits the candidate once for each of these queries failing after the commit landed and another process having moved HEAD to a different commit:
      | tree       |
      | parent     |
      | raw commit |
      | trailers   |
    Then roll-back-owned-commits-when-verification-errors: in every run HEAD is still the other process's commit, no rollback was applied and the error carries the query failure

  Scenario: Rejected rollback named
    When roll-back-owned-commits-when-verification-errors: Kogen commits the candidate once for each of these queries failing after the commit landed and the rollback being rejected:
      | tree       |
      | parent     |
      | raw commit |
      | trailers   |
    Then roll-back-owned-commits-when-verification-errors: in every run the error includes the full id of the retained commit, the query failure and the rollback failure

  Scenario: Existing checks
    Then roll-back-owned-commits-when-verification-errors: the configured check "format" passes
    And roll-back-owned-commits-when-verification-errors: the configured check "compile" passes
    And roll-back-owned-commits-when-verification-errors: the configured check "vet" passes
    And roll-back-owned-commits-when-verification-errors: the configured check "go-test" passes for the commit tests of the git package only
