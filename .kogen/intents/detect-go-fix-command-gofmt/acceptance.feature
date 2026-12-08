Feature: Detect adds a gofmt fix command for Go modules
  This feature covers project.Detect for Go modules: every detected module adds a gofmt fix command in its wrapped form.

  Scenario: A project with only a tracked root go.mod gets a fix command. Given Detect is called with go.mod in the files map and in the tracked list. When the result is read
    When detect-go-fix-command-gofmt: Detect receives:
      """
      {"Files":{"go.mod":"module example.invalid/app\n\ngo 1.27\n"},"Tracked":["go.mod","main.go"]}
      """
    Then detect-go-fix-command-gofmt: Fix is exactly:
      """
      ["gofmt -w ."]
      """

  Scenario: A project with only a tracked cli/go.mod gets a fix command that runs inside the cli directory. Given Detect is called with cli/go.mod in the files map and in the tracked list. When the result is read
    When detect-go-fix-command-gofmt: Detect receives:
      """
      {"Files":{"cli/go.mod":"module example.invalid/cli\n\ngo 1.27\n"},"Tracked":["cli/go.mod","cli/main.go"]}
      """
    Then detect-go-fix-command-gofmt: Fix is exactly:
      """
      ["(cd cli && gofmt -w .)"]
      """

  Scenario: A project with both a root go.mod and a cli/go.mod gets one fix command per module. Given Detect is called with both manifests in the files map and in the tracked list. When the result is read
    When detect-go-fix-command-gofmt: Detect receives:
      """
      {"Files":{"go.mod":"module root\n","cli/go.mod":"module cli\n"},"Tracked":["go.mod","cli/go.mod"]}
      """
    Then detect-go-fix-command-gofmt: Fix is exactly:
      """
      ["gofmt -w .","(cd cli && gofmt -w .)"]
      """

  Scenario: A project with no Go manifest gets no Go fix command. Given Detect is called with only a package.json and no go.mod. When the result is read
    When detect-go-fix-command-gofmt: Detect receives:
      """
      {"Files":{"package.json":"{\"scripts\":{\"test\":\"jest\"}}"},"Tracked":["package.json","package-lock.json"]}
      """
    Then detect-go-fix-command-gofmt: Fix has no gofmt entry
