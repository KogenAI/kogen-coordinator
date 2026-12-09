# Protect a tracked .mvn/extensions.xml in Detect

Slug: protect-maven-dot-mvn-extensions-xml
Model: not applicable — deterministic transformation of the files map and tracked list, with no lifecycle state
Acceptance:
- .kogen/intents/protect-maven-dot-mvn-extensions-xml/acceptance.feature
- features/steps/protect-maven-dot-mvn-extensions-xml__detect.js

In `project/detect.go`, `detectMaven` (behind the exported `project.Detect`) recognises a Maven build by a tracked root `pom.xml` and adds to the `Protect` list the tracked files `mvnw`, `.mvn/wrapper/maven-wrapper.properties`, `.mvn/maven.config` and `.mvn/jvm.config`, in that order. A tracked `.mvn/extensions.xml` can load build extensions that change what `mvn verify` checks, yet it is not protected today. After this change `.mvn/extensions.xml` is also added to `Protect` as the last name, counted only through the tracked list and only when `pom.xml` is tracked, once at most, never reading file text.

Unchanged: the `maven-verify` check and its `./mvnw` choice, every other detector, setup and fix commands. `.kogen/project.yaml` is not edited. Nothing is removed and no option is added.

The Build adds cases to `TestDetectMaven` in `project/detect_test.go`. Acceptance reuses the existing probe program `features/steps/bundler_detect_probe/main.go` (it calls `project.Detect` and writes the result as JSON) from the new step file `features/steps/protect-maven-dot-mvn-extensions-xml__detect.js`.

## Decisions
- Append `.mvn/extensions.xml` as the last element of the protected-file list in `detectMaven`, the same loop that protects the other four names, so it is protected only when tracked and only after the `pom.xml` check returns. (constraint: Protect gains `.mvn/extensions.xml` only when it is in the tracked list and a root pom.xml is tracked) (constraint: file text is never read) (constraint: fixed order mvnw, .mvn/wrapper/maven-wrapper.properties, .mvn/maven.config, .mvn/jvm.config, .mvn/extensions.xml) (evidence: project/detect.go; project/detect_test.go) (source: request)
- Acceptance drives the real exported `project.Detect` through the existing `features/steps/bundler_detect_probe` program from a new step file of this Intent, with a built binary rather than `go run`. (evidence: features/steps/bundler_detect_probe/main.go; features/steps/protect-maven-dot-mvn-config-files__detect.js) (source: request)

## Source comparison
- Addressed: acceptance 1, tracked `pom.xml` and `.mvn/extensions.xml`. Outcome: Detect returns Protect equal to [.mvn/extensions.xml] and the Maven check maven-verify; today Protect is empty, and an implementation that ignores the file is rejected.
- Addressed: acceptance 2, all six tracked files. Outcome: Protect is exactly [mvnw, .mvn/wrapper/maven-wrapper.properties, .mvn/maven.config, .mvn/jvm.config, .mvn/extensions.xml]; an implementation that places the new name earlier is rejected.
- Addressed: acceptance 3, tracked `pom.xml`, `.mvn/maven.config`, `.mvn/extensions.xml`. Outcome: Protect is exactly [.mvn/maven.config, .mvn/extensions.xml]; an implementation that protects the new name alone or adds absent names is rejected.
- Addressed: acceptance 4, tracked `.mvn/extensions.xml` and `mvnw` without `pom.xml`, extensions text also in the files map. Outcome: Protect is empty and no maven-verify check is listed; an implementation that protects .mvn/extensions.xml without a tracked pom.xml is rejected.
- Preserved literals: `.mvn/extensions.xml`, `mvnw`, `.mvn/wrapper/maven-wrapper.properties`, `.mvn/maven.config`, `.mvn/jvm.config`, `maven-verify`, `Outcome:`, `project/detect.go`, `project/detect_test.go`, `features/steps/bundler_detect_probe/main.go`.

## Tests
- A tracked `.mvn/extensions.xml` is protected last inside a Maven build, only when tracked and only with a tracked root pom.xml: add cases to `TestDetectMaven` in `project/detect_test.go` (unit)
- The four requested outcomes through the real `project.Detect` entry point: the four scenarios of acceptance.feature, which run a built Go probe over `project.Detect` (scenario)

## Feasibility
- none
