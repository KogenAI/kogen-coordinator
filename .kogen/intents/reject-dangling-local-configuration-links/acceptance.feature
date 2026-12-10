Feature: Reject dangling local configuration links
  This feature distinguishes an absent optional entry from an unreadable existing entry.

  Background:
    Given reject-dangling-local-configuration-links: a repository with project configuration:
      """
      version: 1
      commands:
        checks:
          - {name: format, run: fmt}
          - {name: compile, run: build}
          - {name: vet, run: vet}
      """
    And reject-dangling-local-configuration-links: the team models file contains:
      """
      models:
        shape: {provider: chatgpt, model: gpt-6.1-sol, effort: low}
        build: {provider: anthropic, model: claude-opus-5-5, effort: max}
        review: {executor: claude-code, model: claude-sonnet-5-5, effort: high}
      """
    And reject-dangling-local-configuration-links: the configuration files are committed with no local override entries

  Scenario: Dangling local models link with LoadConfig
    Given reject-dangling-local-configuration-links: ".kogen/local/models.yaml" is a symlink to a nonexistent file
    When reject-dangling-local-configuration-links: LoadConfig loads the repository
    Then reject-dangling-local-configuration-links: loading fails with "environment/project_config_invalid", exit 3, naming ".kogen/local/models.yaml" and returns no configuration

  Scenario: Dangling local checks link with LoadConfig
    Given reject-dangling-local-configuration-links: ".kogen/local/checks.yaml" is a symlink to a nonexistent file
    When reject-dangling-local-configuration-links: LoadConfig loads the repository
    Then reject-dangling-local-configuration-links: loading fails with "environment/project_config_invalid", exit 3, naming ".kogen/local/checks.yaml" and returns no configuration

  Scenario: Dangling local models link with LoadModels
    Given reject-dangling-local-configuration-links: ".kogen/local/models.yaml" is a symlink to a nonexistent file
    When reject-dangling-local-configuration-links: LoadModels loads the repository
    Then reject-dangling-local-configuration-links: loading fails with "environment/project_config_invalid", exit 3, naming ".kogen/local/models.yaml" and returns no configuration

  Scenario: Absent local overrides with LoadConfig
    When reject-dangling-local-configuration-links: LoadConfig loads the repository
    Then reject-dangling-local-configuration-links: loading succeeds with these committed models:
      """
      {
        "shape": {"Provider":"chatgpt","Model":"gpt-6.1-sol","Effort":"low"},
        "build": {"Provider":"anthropic","Model":"claude-opus-5-5","Effort":"max"},
        "review": {"Provider":"","Model":"claude-sonnet-5-5","Effort":"high","Executor":"claude-code"}
      }
      """
    And reject-dangling-local-configuration-links: the committed checks remain:
      """
      [{"Name":"format","Run":"fmt"},{"Name":"compile","Run":"build"},{"Name":"vet","Run":"vet"}]
      """

  Scenario: Absent local models override with LoadModels
    When reject-dangling-local-configuration-links: LoadModels loads the repository
    Then reject-dangling-local-configuration-links: loading succeeds with these committed models:
      """
      {
        "shape": {"Provider":"chatgpt","Model":"gpt-6.1-sol","Effort":"low"},
        "build": {"Provider":"anthropic","Model":"claude-opus-5-5","Effort":"max"},
        "review": {"Provider":"","Model":"claude-sonnet-5-5","Effort":"high","Executor":"claude-code"}
      }
      """
