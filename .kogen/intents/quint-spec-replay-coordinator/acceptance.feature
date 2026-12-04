@quint-spec-replay-coordinator
Feature: Bind portable replay evidence to exact inputs
  This feature uses disposable plain-Git project repositories and synthetic approval records. It confers no approval or promotion.

  Scenario: Keep a frozen Intent in an existing layout
    Given quint-spec-replay-coordinator: a disposable project with a frozen Intent and steps outside the default layout
    When quint-spec-replay-coordinator: the existing check command is overridden locally
    Then quint-spec-replay-coordinator: the original Intent files and approval digest still match and the effective check is "behavior"

  Scenario: Resume with verified replay evidence from a fresh process
    Given quint-spec-replay-coordinator: a disposable project with a frozen Intent and steps outside the default layout
    When quint-spec-replay-coordinator: the versioned spec is published and resolved for the Intent
    Then quint-spec-replay-coordinator: the exact Intent and registered files are accepted
    When quint-spec-replay-coordinator: an approval is seeded for that Intent and evidence is produced on the candidate
    Then quint-spec-replay-coordinator: the exact candidate has accepted real replay for both declared paths under "behavior"
    When quint-spec-replay-coordinator: another process resumes the saved evidence
    Then quint-spec-replay-coordinator: the exact Intent and candidate are accepted on resume

  Scenario: Refuse a registered path through an outside link
    Given quint-spec-replay-coordinator: a disposable project with a frozen Intent and steps outside the default layout
    When quint-spec-replay-coordinator: the versioned spec is published and resolved with a registered input replaced by an outside link
    Then quint-spec-replay-coordinator: the spec is refused at "replay/input.txt"

  Scenario Outline: Refuse insufficient replay evidence
    Given quint-spec-replay-coordinator: a disposable project with a frozen Intent and steps outside the default layout
    When quint-spec-replay-coordinator: "<condition>" is present when the versioned spec is published and evidence is produced
    Then quint-spec-replay-coordinator: the candidate is refused for the second declared path under "behavior"
    Examples:
      | condition                               |
      | a required Quint path is missing        |
      | the candidate returns a wrong result    |

  Scenario Outline: Refuse reuse after exact-input drift
    Given quint-spec-replay-coordinator: a disposable project with a frozen Intent and steps outside the default layout
    When quint-spec-replay-coordinator: model and replay evidence for an approved Intent is saved and "<input>" changes
    Then quint-spec-replay-coordinator: a fresh resume refuses evidence for the changed "<input>"
    Examples:
      | input     |
      | Intent    |
      | candidate |
      | behavior  |
      | evidence  |
