Feature: Detect adds a pytest check from a tracked pytest.ini
  This feature covers project.Detect for Python projects: a tracked root pytest.ini adds the python-test check running pytest, once, even when the manifests never mention pytest.

  Scenario: A tracked pytest.ini adds the test check
    When detect-python-pytest-ini-test-check: Detect receives:
      """
      {"Files":{"requirements.txt":"requests\n"},"Tracked":["requirements.txt","pytest.ini"]}
      """
    Then detect-python-pytest-ini-test-check: Check "python-test" runs "pytest"

  Scenario: A tracked pytest.ini works without requirements.txt
    When detect-python-pytest-ini-test-check: Detect receives:
      """
      {"Files":{"pyproject.toml":"[project]\nname = \"demo\"\n"},"Tracked":["pyproject.toml","pytest.ini"]}
      """
    Then detect-python-pytest-ini-test-check: Check "python-test" runs "pytest"
    And detect-python-pytest-ini-test-check: Setup is exactly:
      """
      ["python -m pip install -e ."]
      """

  Scenario: A pytest mention plus pytest.ini adds the check once
    When detect-python-pytest-ini-test-check: Detect receives:
      """
      {"Files":{"requirements.txt":"pytest\n"},"Tracked":["requirements.txt","pytest.ini"]}
      """
    Then detect-python-pytest-ini-test-check: Check names are exactly:
      """
      ["python-test"]
      """

  Scenario: A missing pytest.ini adds no test check
    When detect-python-pytest-ini-test-check: Detect receives:
      """
      {"Files":{"requirements.txt":"requests\n","pytest.ini":"[pytest]\n"},"Tracked":["requirements.txt"]}
      """
    Then detect-python-pytest-ini-test-check: Check names are exactly:
      """
      []
      """
