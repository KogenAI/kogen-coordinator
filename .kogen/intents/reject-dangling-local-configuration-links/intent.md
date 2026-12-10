# Reject dangling local configuration links

Slug: reject-dangling-local-configuration-links
Model: not applicable — this is stateless filesystem-read validation, not a workflow or state transition
Acceptance:
- .kogen/intents/reject-dangling-local-configuration-links/acceptance.feature
- features/steps/reject-dangling-local-configuration-links__load.js
- features/steps/reject-dangling-local-configuration-links__driver/main.go
- features/steps/reject-dangling-local-configuration-links__support/observer.js

Distinguish a genuinely absent optional override entry from an existing entry whose target cannot be read. In the local-file reader inside `applyFiles` in `project/config.go`, and in `project.LoadModels` in `project/models.go`, reject dangling local configuration symlinks as `environment/project_config_invalid`, naming the affected path. Replace silent fallback for those unreadable entries, not the supported fallback for absent overrides. Keep the existing model precedence, check overrides and other read/validation behavior.

The executable acceptance calls `project.LoadConfig(root)` and `project.LoadModels(root)` from a compiled Go adapter against temporary Git repositories holding committed `.kogen/project.yaml` and `.kogen/models.yaml`. The adapter serializes whether a value was returned, effective models/checks, and errors obtained through `sys.AsError` as code, exit and detail; it does not decide whether a file is absent. The protected JavaScript observer checks results semantically and allows operating-system wording to vary while requiring the affected path in the error detail. This is library/filesystem work, not a new CLI or UI.

## Decisions
- Treat only an absent optional override entry as optional; an existing entry, including a dangling symlink, whose target cannot be read fails with environment/project_config_invalid naming the affected path in both loaders. Use an entry-aware absence check rather than treating ReadFile not-exist alone as absence. (decision: D1, round 1) (evidence: project/config.go; project/models.go; README.md) (source: request)
- With no entry at all at .kogen/local/models.yaml or .kogen/local/checks.yaml, preserve successful loading and the committed models and checks. LoadModels still requires its team models file; LoadConfig still supports defaults when the team file is absent. (decision: D2, round 1) (evidence: project/config.go; project/models.go; contract/models_test.go; project/config_test.go; README.md) (source: request)
- Keep configuration errors at exit 3 and return no configuration on unreadable overrides; retain the configured repository checks without adding another acceptance invocation of the same checks. No settings, dependencies or exported API changes are needed. (decision: D3, round 1) (evidence: project/config.go; project/models.go; .kogen/project.yaml; README.md) (source: request)

## Source comparison
- Addressed: Request Background and Build 1 identify the not-exist fallbacks in `/project/config.go` and `/project/models.go`; the scope and D1 require the correction in repository paths `project/config.go` and `project/models.go`, and the three dangling-link scenarios exercise both public loaders.
- Addressed: Request Scenarios “Dangling local models link” and “Dangling local checks link” require environment/project_config_invalid and the literals `.kogen/local/models.yaml` and `.kogen/local/checks.yaml` in the diagnostic. The corresponding LoadConfig scenarios assert those results; the LoadModels scenario independently protects its separate read route.
- Addressed: Request “Absent local overrides” requires successful loading with committed models and checks rather than rejecting every missing file. Both absent-entry scenarios assert the effective committed models; the LoadConfig scenario also asserts the complete committed checks in order. Existing default/precedence coverage remains applicable.
- Addressed: Request “Repository checks” requires all checks listed in `.kogen/project.yaml` to pass. The unchanged configured format, compile, vet and go-test gates supply this obligation, as listed in Tests; they are not duplicated by acceptance.
- Addressed: Request Intent slug, owned step-name prefix and helper placement are preserved in Slug, Acceptance and every feature binding. No requested behavior or supplied counterexample is omitted, conflicting or superseded; no production route is retired.

## Tests
- Reject dangling local models and checks during project configuration loading: add a filesystem regression covering both paths through LoadConfig in project/config_test.go, reproduced by the two LoadConfig dangling-link acceptance scenarios (regression)
- Reject the dangling local models override through the lineup API: extend contract/models_test.go coverage of LoadModels with this filesystem regression, reproduced by the LoadModels dangling-link acceptance scenario (regression)
- Preserve genuinely absent optional overrides: the absent-entry acceptance scenarios assert committed effective models through both loaders and complete ordered checks through LoadConfig; retain TestLoadConfigReadsTheTemplate, TestConfigLocalOverlay and TestModelsLineup for existing default and override behavior (integration)
- Keep the repository checks passing: unchanged configured format, compile, vet and go-test commands from .kogen/project.yaml; follow README.md and run make check before finishing (existing)

## Feasibility
- evidence: {"id":"loader-result-observer","kind":"observer","inputs":[".kogen/intents/reject-dangling-local-configuration-links/observer-fixtures.json","features/steps/reject-dangling-local-configuration-links__driver/main.go"],"observers":["features/steps/reject-dangling-local-configuration-links__support/observer.js"],"checks":[{"name":"good","command":"\"$KOGEN_NODE\" features/steps/reject-dangling-local-configuration-links__support/observer.js .kogen/intents/reject-dangling-local-configuration-links/observer-fixtures.json good","exit":0,"output":"observer accepted good loader results\n"},{"name":"bad","command":"\"$KOGEN_NODE\" features/steps/reject-dangling-local-configuration-links__support/observer.js .kogen/intents/reject-dangling-local-configuration-links/observer-fixtures.json bad","exit":1,"output":"observer rejected all bad loader results\n"}]}
