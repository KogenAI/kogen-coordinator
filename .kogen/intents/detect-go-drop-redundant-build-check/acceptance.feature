Feature: Detect adds no redundant Go build check
  This feature covers project.Detect for Go modules: the format, test and vet checks stay and the build check is gone.

  Scenario: A project with only a tracked root go.mod is detected
    When detect-go-drop-redundant-build-check: Detect receives:
      """
      {"Files":{"go.mod":"module example.invalid/app\n\ngo 1.27\n"},"Tracked":["go.mod","main.go"]}
      """
    Then detect-go-drop-redundant-build-check: Detect writes exactly:
      """
      {"Setup":["go mod download"],"Fix":null,"Checks":[{"Name":"go-format","Run":"test -z \"$(gofmt -l .)\""},{"Name":"go-test","Run":"go test ./..."},{"Name":"go-vet","Run":"go vet ./..."}],"Protect":null,"Runner":""}
      """
    And detect-go-drop-redundant-build-check: no check name ends in build and no check runs go build

  Scenario: A project with only a tracked cli/go.mod is detected
    When detect-go-drop-redundant-build-check: Detect receives:
      """
      {"Files":{"cli/go.mod":"module example.invalid/cli\n\ngo 1.27\n"},"Tracked":["cli/go.mod","cli/main.go"]}
      """
    Then detect-go-drop-redundant-build-check: Detect writes exactly:
      """
      {"Setup":["(cd cli && go mod download)"],"Fix":null,"Checks":[{"Name":"go-format","Run":"(cd cli && test -z \"$(gofmt -l .)\")"},{"Name":"go-test","Run":"(cd cli && go test ./...)"},{"Name":"go-vet","Run":"(cd cli && go vet ./...)"}],"Protect":null,"Runner":""}
      """
    And detect-go-drop-redundant-build-check: no check name ends in build and no check runs go build

  Scenario: A project with both a tracked root go.mod and a tracked cli/go.mod is detected
    When detect-go-drop-redundant-build-check: Detect receives:
      """
      {"Files":{"go.mod":"module root\n","cli/go.mod":"module cli\n"},"Tracked":["go.mod","cli/go.mod"]}
      """
    Then detect-go-drop-redundant-build-check: Detect writes exactly:
      """
      {"Setup":["go mod download","(cd cli && go mod download)"],"Fix":null,"Checks":[{"Name":"go-root-format","Run":"test -z \"$(gofmt -l .)\""},{"Name":"go-root-test","Run":"go test ./..."},{"Name":"go-root-vet","Run":"go vet ./..."},{"Name":"go-cli-format","Run":"(cd cli && test -z \"$(gofmt -l .)\")"},{"Name":"go-cli-test","Run":"(cd cli && go test ./...)"},{"Name":"go-cli-vet","Run":"(cd cli && go vet ./...)"}],"Protect":null,"Runner":""}
      """
    And detect-go-drop-redundant-build-check: no check name ends in build and no check runs go build

  Scenario: A project with a tracked root go.mod is detected for its setup commands
    When detect-go-drop-redundant-build-check: Detect receives:
      """
      {"Files":{"go.mod":"module example.invalid/app\n"},"Tracked":["go.mod"]}
      """
    Then detect-go-drop-redundant-build-check: the setup commands are exactly:
      """
      ["go mod download"]
      """
