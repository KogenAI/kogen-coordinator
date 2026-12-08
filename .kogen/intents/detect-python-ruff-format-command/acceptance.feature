Feature: Detect adds a ruff format check and fix command for Python projects with ruff configured
  This feature covers project.Detect for Python projects: under the condition that adds the python-lint check, a python-format check and the fix command python -m ruff format . are also detected.

  Scenario: A Python project whose pyproject.toml contains a tool.ruff table gets the format check
    When detect-python-ruff-format-command: Detect receives:
      """
      {"Files":{"pyproject.toml":"[project]\nname = \"demo\"\n\n[tool.ruff]\nline-length = 100\n"},"Tracked":["pyproject.toml"]}
      """
    Then detect-python-ruff-format-command: Check names are exactly:
      """
      ["python-lint","python-format"]
      """
    And detect-python-ruff-format-command: Check "python-format" runs "python -m ruff format --check ."

  Scenario: A Python project with a tracked ruff.toml and requirements.txt gets the format fix command
    When detect-python-ruff-format-command: Detect receives:
      """
      {"Files":{"pyproject.toml":"[project]\nname = \"demo\"\n","requirements.txt":"requests\n","ruff.toml":"line-length = 100\n"},"Tracked":["pyproject.toml","requirements.txt","ruff.toml"]}
      """
    Then detect-python-ruff-format-command: Fix is exactly:
      """
      ["python -m ruff check --fix .","python -m ruff format ."]
      """
    And detect-python-ruff-format-command: Check names are exactly:
      """
      ["python-lint","python-format"]
      """

  Scenario: A Python project with pytest but no ruff configuration gets no format work
    When detect-python-ruff-format-command: Detect receives:
      """
      {"Files":{"pyproject.toml":"[tool.pytest.ini_options]\naddopts = \"-q\"\n"},"Tracked":["pyproject.toml"]}
      """
    Then detect-python-ruff-format-command: Check names are exactly:
      """
      ["python-test"]
      """
    And detect-python-ruff-format-command: Fix is exactly:
      """
      []
      """

  Scenario: A mixed project with a Go module and a ruff-configured Python project keeps both tool sets
    When detect-python-ruff-format-command: Detect receives:
      """
      {"Files":{"go.mod":"module demo\n","pyproject.toml":"[project]\nname = \"demo\"\n\n[tool.ruff]\nline-length = 100\n"},"Tracked":["go.mod","pyproject.toml"]}
      """
    Then detect-python-ruff-format-command: Check names are exactly:
      """
      ["go-format","go-vet","go-test","python-lint","python-format"]
      """
    And detect-python-ruff-format-command: Fix is exactly:
      """
      ["gofmt -w .","python -m ruff check --fix .","python -m ruff format ."]
      """
