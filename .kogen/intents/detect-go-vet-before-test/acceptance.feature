Feature: Detect runs Go vet before Go test
  This feature covers project.Detect for Go modules: each module's checks come out as format, vet, test.

  Scenario: Root go.mod puts vet before test. Detect is called with go.mod in the files map and in the tracked list, then the check names are read
    When detect-go-vet-before-test: Detect receives:
      """
      {"Files":{"go.mod":"module example.invalid/app\n\ngo 1.27\n"},"Tracked":["go.mod","main.go"]}
      """
    Then detect-go-vet-before-test: the check names are exactly:
      """
      ["go-format","go-vet","go-test"]
      """

  Scenario: Nested cli go.mod puts vet before test. Detect is called with cli/go.mod in the files map and in the tracked list, then the check commands are read
    When detect-go-vet-before-test: Detect receives:
      """
      {"Files":{"cli/go.mod":"module example.invalid/cli\n\ngo 1.27\n"},"Tracked":["cli/go.mod","cli/main.go"]}
      """
    Then detect-go-vet-before-test: the check commands are exactly:
      """
      ["(cd cli && test -z \"$(gofmt -l .)\")","(cd cli && go vet ./...)","(cd cli && go test ./...)"]
      """

  Scenario: Two Go modules order each trio separately. Detect is called with both go.mod and cli/go.mod in the files map and in the tracked list, then the check names are read
    When detect-go-vet-before-test: Detect receives:
      """
      {"Files":{"go.mod":"module root\n","cli/go.mod":"module cli\n"},"Tracked":["go.mod","cli/go.mod"]}
      """
    Then detect-go-vet-before-test: the check names are exactly:
      """
      ["go-root-format","go-root-vet","go-root-test","go-cli-format","go-cli-vet","go-cli-test"]
      """

  Scenario: Go plus pytest puts python last. Detect is called with go.mod and a pyproject.toml mentioning pytest, all tracked, then the check names are read
    When detect-go-vet-before-test: Detect receives:
      """
      {"Files":{"go.mod":"module x\n","pyproject.toml":"[tool.pytest]\n"},"Tracked":["go.mod","pyproject.toml"]}
      """
    Then detect-go-vet-before-test: the check names are exactly:
      """
      ["go-format","go-vet","go-test","python-test"]
      """
