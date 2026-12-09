Feature: Detect runs go test without a second vet pass
  This feature covers project.Detect for Go modules: the detected test check skips the vet pass that the vet check already runs.

  Scenario: Given a committed root go.mod, detection returns a test check whose command is exactly `go test -vet=off ./...`
    When detect-go-test-skip-duplicate-vet: Detect receives:
      """
      {"Files":{"go.mod":"module example.invalid/app\n\ngo 1.27\n"},"Tracked":["go.mod","main.go"]}
      """
    Then detect-go-test-skip-duplicate-vet: the checks are exactly:
      """
      [["go-format","test -z \"$(gofmt -l .)\""],["go-vet","go vet ./..."],["go-test","go test -vet=off ./..."]]
      """

  Scenario: Given a committed `cli/go.mod` and no root go.mod, detection wraps the test command for the nested module
    When detect-go-test-skip-duplicate-vet: Detect receives:
      """
      {"Files":{"cli/go.mod":"module example.invalid/cli\n\ngo 1.27\n"},"Tracked":["cli/go.mod","cli/main.go"]}
      """
    Then detect-go-test-skip-duplicate-vet: the checks are exactly:
      """
      [["go-format","(cd cli && test -z \"$(gofmt -l .)\")"],["go-vet","(cd cli && go vet ./...)"],["go-test","(cd cli && go test -vet=off ./...)"]]
      """

  Scenario: Given both a root go.mod and a `cli/go.mod`, detection names the checks per module
    When detect-go-test-skip-duplicate-vet: Detect receives:
      """
      {"Files":{"go.mod":"module root\n","cli/go.mod":"module cli\n"},"Tracked":["go.mod","cli/go.mod"]}
      """
    Then detect-go-test-skip-duplicate-vet: the checks are exactly:
      """
      [["go-root-format","test -z \"$(gofmt -l .)\""],["go-root-vet","go vet ./..."],["go-root-test","go test -vet=off ./..."],["go-cli-format","(cd cli && test -z \"$(gofmt -l .)\")"],["go-cli-vet","(cd cli && go vet ./...)"],["go-cli-test","(cd cli && go test -vet=off ./...)"]]
      """

  Scenario: Given a Go project, the detected fix and setup commands do not change
    When detect-go-test-skip-duplicate-vet: Detect receives:
      """
      {"Files":{"go.mod":"module root\n","cli/go.mod":"module cli\n"},"Tracked":["go.mod","cli/go.mod"]}
      """
    Then detect-go-test-skip-duplicate-vet: the setup commands are exactly:
      """
      ["go mod download","(cd cli && go mod download)"]
      """
    And detect-go-test-skip-duplicate-vet: the fix commands are exactly:
      """
      ["gofmt -w .","(cd cli && gofmt -w .)"]
      """
    And detect-go-test-skip-duplicate-vet: the test check commands are exactly:
      """
      ["go test -vet=off ./...","(cd cli && go test -vet=off ./...)"]
      """
