Feature: Report every Gherkin syntax error at once

  This feature covers how the intent loader reports syntax errors of an acceptance.feature.

  Scenario: Several errors reported
    Given kogen-coordinator-show-all-problems: the loader reads this acceptance.feature
      """
      Feature: Broken
        Scenario: first
          Then ok
        stray words
        Scenario Outline: second
          Then ok
        more words
        Scenario: third
          Then ok
      """
    Then kogen-coordinator-show-all-problems: the loader reports exactly these lines
      """
      [
        "acceptance.feature line 4: unexpected text: stray words",
        "acceptance.feature line 5: Scenario Outline second has no Examples rows",
        "acceptance.feature line 7: unexpected text: more words",
        "title: the title must not end with a period"
      ]
      """
    Given kogen-coordinator-show-all-problems: the loader reads this acceptance.feature
      """
      Feature: Second
        Scenario Outline: o
          Then <a>
          Examples:
            | a | b |
            | 1 |
            | 2 | 3 |
        Scenario: s
          Then ok
        @x y
        Scenario: t
          Then ok
          ```
      """
    Then kogen-coordinator-show-all-problems: the loader reports exactly these lines
      """
      [
        "acceptance.feature line 6: this row has 1 cells, the header 2",
        "acceptance.feature line 10: a tag must start with @: y",
        "acceptance.feature line 13: the doc string is not closed",
        "title: the title must not end with a period"
      ]
      """

  Scenario: One error unchanged
    Given kogen-coordinator-show-all-problems: the loader reads this acceptance.feature
      """
      Feature: Single
        Scenario: only
          Then ok
        stray words
      """
    Then kogen-coordinator-show-all-problems: the loader reports exactly these lines
      """
      [
        "acceptance.feature line 4: unexpected text: stray words",
        "title: the title must not end with a period"
      ]
      """

  Scenario: Valid file unchanged
    Given kogen-coordinator-show-all-problems: ParseGherkin reads this feature
      """
      Feature: Valid
        Background:
          Given base
        Scenario: plain
          When act
          Then done
        Scenario Outline: out <x>
          Then use <x>
          Examples:
            | x |
            | 1 |
            | 2 |
      """
    Then kogen-coordinator-show-all-problems: the parsed scenarios are
      """
      [["plain", "base", "act", "done"], ["out 1", "base", "use 1"], ["out 2", "base", "use 2"]]
      """

  Scenario: Existing checks
    Then kogen-coordinator-show-all-problems: the configured format check passes
    Then kogen-coordinator-show-all-problems: the configured compile check passes
    Then kogen-coordinator-show-all-problems: the configured vet check passes
    Then kogen-coordinator-show-all-problems: the configured go-test check passes for the project and contract packages
