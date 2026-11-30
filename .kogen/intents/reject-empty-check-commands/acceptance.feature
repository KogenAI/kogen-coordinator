Feature: Empty check commands are rejected
  This feature checks project.ParseConfig and project.LoadConfig on small committed and local check definitions: an empty run string is a configuration error, while non-empty commands, empty checks lists and empty setup, fix and acceptance commands keep loading.

  Scenario Outline: A committed check with an empty run string fails parsing
    Given reject-empty-check-commands: the committed project file is:
      """
      version: 1
      commands:
        checks:
          - name: format
            run: fmt
          - name: vet
            run: <empty>
      """
    When reject-empty-check-commands: ParseConfig runs on the committed project file
    Then reject-empty-check-commands: the error is "environment/project_config_invalid" with exit code 3
    And reject-empty-check-commands: no Config is returned
    And reject-empty-check-commands: the error detail is the committed project file
    And reject-empty-check-commands: the error has exactly one problem line, on line 6 or line 7

    Examples:
      | empty |
      | ''    |
      | ""    |

  Scenario: LoadConfig refuses a committed empty run string
    Given reject-empty-check-commands: the committed project file is:
      """
      version: 1
      commands:
        checks:
          - name: format
            run: ''
      """
    When reject-empty-check-commands: LoadConfig runs on the root
    Then reject-empty-check-commands: the error is "environment/project_config_invalid" with exit code 3
    And reject-empty-check-commands: no Config is returned
    And reject-empty-check-commands: the error detail is the committed project file
    And reject-empty-check-commands: the error has exactly one problem line, on line 4 or line 5

  Scenario: A local check override with an empty run string fails LoadConfig
    Given reject-empty-check-commands: the committed project file is:
      """
      version: 1
      commands:
        checks:
          - name: format
            run: fmt
          - name: vet
            run: vet
      """
    And reject-empty-check-commands: the local checks file is:
      """
      checks:
        - name: format
          run: nice fmt
        - name: vet
          run: ''
      """
    When reject-empty-check-commands: LoadConfig runs on the root
    Then reject-empty-check-commands: the error is "environment/project_config_invalid" with exit code 3
    And reject-empty-check-commands: no Config is returned
    And reject-empty-check-commands: the error detail is the local checks file
    And reject-empty-check-commands: the error has exactly one problem line, on line 4 or line 5

  Scenario: Non-empty committed and local commands still load
    Given reject-empty-check-commands: the committed project file is:
      """
      version: 1
      commands:
        checks:
          - name: format
            run: fmt
          - name: vet
            run: vet
      """
    And reject-empty-check-commands: the local checks file is:
      """
      checks:
        - name: vet
          run: nice vet
      """
    When reject-empty-check-commands: LoadConfig runs on the root
    Then reject-empty-check-commands: the load succeeds with these checks in order:
      | name   | run      |
      | format | fmt      |
      | vet    | nice vet |

  Scenario: A committed empty checks list still loads with no checks
    Given reject-empty-check-commands: the committed project file is:
      """
      version: 1
      commands:
        checks: []
      """
    When reject-empty-check-commands: LoadConfig runs on the root
    Then reject-empty-check-commands: the load succeeds with no checks

  Scenario: An empty local checks list still preserves the committed check
    Given reject-empty-check-commands: the committed project file is:
      """
      version: 1
      commands:
        checks:
          - name: format
            run: fmt
      """
    And reject-empty-check-commands: the local checks file is:
      """
      checks: []
      """
    When reject-empty-check-commands: LoadConfig runs on the root
    Then reject-empty-check-commands: the load succeeds with these checks in order:
      | name   | run |
      | format | fmt |

  Scenario: Empty setup, fix and acceptance commands are left as they are
    Given reject-empty-check-commands: the committed project file is:
      """
      version: 1
      commands:
        setup: ['']
        fix: ['']
        checks: []
        acceptance: {run: ''}
      """
    When reject-empty-check-commands: LoadConfig runs on the root
    Then reject-empty-check-commands: the load succeeds keeping the empty setup, fix and acceptance commands
