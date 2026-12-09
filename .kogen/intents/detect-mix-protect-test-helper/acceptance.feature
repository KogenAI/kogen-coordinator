Feature: Detect protects a tracked Mix test_helper.exs
  This feature covers project.Detect for Mix projects: a tracked test/test_helper.exs is added to the Protect list after the formatter and credo files, and only then.

  Scenario: A tracked test helper is protected
    When detect-mix-protect-test-helper: Detect receives:
      """
      {"Files":{"mix.exs":"defmodule A.MixProject do end"},"Tracked":["mix.exs","test/test_helper.exs","test/a_test.exs"]}
      """
    Then detect-mix-protect-test-helper: Check names are exactly:
      """
      ["compile","test"]
      """
    And detect-mix-protect-test-helper: Protect is exactly:
      """
      ["test/test_helper.exs"]
      """

  Scenario: The test helper is protected after the other settings files
    When detect-mix-protect-test-helper: Detect receives:
      """
      {"Files":{"mix.exs":"defp deps, do: [{:credo, \"~> 1.7\", only: :test}]"},"Tracked":["mix.exs",".formatter.exs",".credo.exs","test/test_helper.exs","test/a_test.exs"]}
      """
    Then detect-mix-protect-test-helper: Protect is exactly:
      """
      [".formatter.exs",".credo.exs","test/test_helper.exs"]
      """

  Scenario: An untracked test helper is not protected
    When detect-mix-protect-test-helper: Detect receives:
      """
      {"Files":{"mix.exs":"defmodule A.MixProject do end","test/test_helper.exs":"ExUnit.start()"},"Tracked":["mix.exs","lib/a.ex"]}
      """
    Then detect-mix-protect-test-helper: Protect is exactly:
      """
      []
      """

  Scenario: A nested test helper is not protected
    When detect-mix-protect-test-helper: Detect receives:
      """
      {"Files":{"mix.exs":"defmodule A.MixProject do end"},"Tracked":["mix.exs","apps/web/test/test_helper.exs"]}
      """
    Then detect-mix-protect-test-helper: Protect is exactly:
      """
      []
      """
