Feature: Detect adds a mypy type check for Python projects
  This feature covers project.Detect for Python projects: a python-typecheck check running python -m mypy . is detected from a mypy table in pyproject.toml or a tracked mypy.ini or .mypy.ini.

  Scenario: A pyproject.toml containing a mypy table adds the type check
    When detect-python-mypy-check: Detect receives:
      """
      {"Files":{"pyproject.toml":"[project]\nname = \"demo\"\n\n[tool.ruff]\nline-length = 100\n\n[tool.mypy]\nstrict = true\n"},"Tracked":["pyproject.toml"]}
      """
    Then detect-python-mypy-check: Check "python-typecheck" is listed after "python-lint"
    And detect-python-mypy-check: Check "python-typecheck" runs "python -m mypy ."

  Scenario: A tracked mypy.ini alone triggers the type check and is protected
    When detect-python-mypy-check: Detect receives:
      """
      {"Files":{"requirements.txt":"requests\n","mypy.ini":"[mypy]\nstrict = True\n"},"Tracked":["requirements.txt","mypy.ini"]}
      """
    Then detect-python-mypy-check: Check names are exactly:
      """
      ["python-typecheck"]
      """
    And detect-python-mypy-check: Protect includes "mypy.ini"

  Scenario: A bare mention of mypy does not trigger the type check
    When detect-python-mypy-check: Detect receives:
      """
      {"Files":{"requirements.txt":"mypy\nrequests\n"},"Tracked":["requirements.txt"]}
      """
    Then detect-python-mypy-check: Check names are exactly:
      """
      []
      """

  Scenario: An untracked mypy.ini is ignored
    When detect-python-mypy-check: Detect receives:
      """
      {"Files":{"pyproject.toml":"[project]\nname = \"demo\"\n","mypy.ini":"[mypy]\nstrict = True\n"},"Tracked":["pyproject.toml"]}
      """
    Then detect-python-mypy-check: Check names are exactly:
      """
      []
      """
    And detect-python-mypy-check: Protect is exactly:
      """
      []
      """
