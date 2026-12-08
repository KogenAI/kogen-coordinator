Feature: Detect adds a ruff fix command for Python projects with ruff configured
  This feature covers project.Detect for Python projects: under the condition that adds the python-lint check, the fix command python -m ruff check --fix . is also detected.

  Scenario: Given a tracked pyproject.toml whose text contains a [tool.ruff] table, Detect reports a python-lint check and also reports the fix command `python -m ruff check --fix .`
    When detect-python-ruff-fix-command: Detect receives:
      """
      {"Files":{"pyproject.toml":"[project]\nname = \"demo\"\n\n[tool.ruff]\nline-length = 100\n"},"Tracked":["pyproject.toml"]}
      """
    Then detect-python-ruff-fix-command: Check names are exactly:
      """
      ["python-lint"]
      """
    And detect-python-ruff-fix-command: Fix is exactly:
      """
      ["python -m ruff check --fix ."]
      """

  Scenario: Given a tracked ruff.toml and a tracked requirements.txt but a pyproject.toml without any ruff mention, Detect reports the same fix command
    When detect-python-ruff-fix-command: Detect receives:
      """
      {"Files":{"pyproject.toml":"[project]\nname = \"demo\"\n","requirements.txt":"requests\n","ruff.toml":"line-length = 100\n"},"Tracked":["pyproject.toml","requirements.txt","ruff.toml"]}
      """
    Then detect-python-ruff-fix-command: Check names are exactly:
      """
      ["python-lint"]
      """
    And detect-python-ruff-fix-command: Fix is exactly:
      """
      ["python -m ruff check --fix ."]
      """

  Scenario: Given a tracked pyproject.toml that mentions pytest but has no ruff table and no tracked ruff.toml or .ruff.toml, Detect reports no fix command
    When detect-python-ruff-fix-command: Detect receives:
      """
      {"Files":{"pyproject.toml":"[tool.pytest.ini_options]\naddopts = \"-q\"\n"},"Tracked":["pyproject.toml"]}
      """
    Then detect-python-ruff-fix-command: Check names are exactly:
      """
      ["python-test"]
      """
    And detect-python-ruff-fix-command: Fix is exactly:
      """
      []
      """
