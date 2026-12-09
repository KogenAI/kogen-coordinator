# Protect tracked Maven .mvn config files in Detect

Slug: protect-maven-dot-mvn-config-files
Model: not applicable — deterministic transformation of the files map and tracked list, with no lifecycle state
Acceptance:
- .kogen/intents/protect-maven-dot-mvn-config-files/acceptance.feature
- features/steps/protect-maven-dot-mvn-config-files__detect.js

In `project/detect.go`, `detectMaven` (behind `project.Detect`) recognises a Maven build by a tracked root `pom.xml` and protects the tracked wrapper files `mvnw` and `.mvn/wrapper/maven-wrapper.properties`. The files `.mvn/maven.config` and `.mvn/jvm.config` silently change the flags and JVM options the detected Maven verify check runs with, so a Build could weaken the check by editing them. After this change, each of `.mvn/maven.config` and `.mvn/jvm.config` is also added to the detected `Protect` list when it appears in the tracked list, using `tracked` alone and never reading file text, handled the same way as the wrapper files: only inside a recognised Maven build (tracked root `pom.xml`), only when tracked, once each, and after the wrapper entries in the order `mvnw`, `.mvn/wrapper/maven-wrapper.properties`, `.mvn/maven.config`, `.mvn/jvm.config`.

Unchanged: the `maven-verify` check and its `./mvnw` choice, every other detector (including Gradle), setup and fix commands. `.kogen/project.yaml` is not edited. Nothing is removed and no option is added.

The Build adds coverage in `project/detect_test.go` (new `TestDetectMaven` cases) for the cases below. The step file `features/steps/coord-detect-gradle-maven__detect.js` belongs to another Intent and is left unchanged; this Intent's acceptance uses its own step file `features/steps/protect-maven-dot-mvn-config-files__detect.js`.

## Decisions
- Extend the protected-file list of `detectMaven`, the same loop that protects `mvnw` and `.mvn/wrapper/maven-wrapper.properties`, with `.mvn/maven.config` then `.mvn/jvm.config`, so each is protected only when tracked and only after the `pom.xml` check returns; each protected path is then added at most once and never outside a recognised Maven build. (constraint: Protect gains `.mvn/maven.config` and `.mvn/jvm.config` only when tracked and only with a tracked root pom.xml) (constraint: file text is never read) (evidence: project/detect.go; project/detect_test.go) (source: request)
- When all four files are tracked the Protect order is `mvnw`, `.mvn/wrapper/maven-wrapper.properties`, `.mvn/maven.config`, `.mvn/jvm.config`; the request fixes only that the wrapper entries and `.mvn/jvm.config` are present with no duplicates, so appending after the wrapper entries is chosen. (evidence: project/detect.go) (assumption: the order of `.mvn/maven.config` relative to `.mvn/jvm.config` is not stated by the request; maven.config before jvm.config was chosen) (source: request)
- Acceptance drives the real exported `project.Detect` through the existing `features/steps/bundler_detect_probe` program (it writes the Detected result as JSON) from a new step file of this Intent, instead of editing the other Intent's step file. (evidence: features/steps/bundler_detect_probe/main.go; features/steps/coord-detect-gradle-maven__detect.js) (source: request)

## Source comparison
- Addressed: acceptance 1, tracked `pom.xml` and `.mvn/maven.config` yields check `maven-verify` and Protect exactly `.mvn/maven.config` (first scenario).
- Addressed: acceptance 2, tracked `pom.xml`, `mvnw`, `.mvn/jvm.config` and `.mvn/wrapper/maven-wrapper.properties` yields `./mvnw -B -ntp verify` and Protect exactly `mvnw`, `.mvn/wrapper/maven-wrapper.properties`, `.mvn/jvm.config` (second scenario).
- Addressed: acceptance 3, tracked only `pom.xml` yields the Maven check and an empty Protect list (third scenario).
- Addressed: acceptance 4, tracked `build.gradle` and `.mvn/maven.config` without `pom.xml` yields only `gradle-check` and an empty Protect list (fourth scenario).
- Superseded: the request's "update `features/steps/coord-detect-gradle-maven__detect.js` as needed" is met by a new step file of this Intent, because step files of other Intents may not be used.
- Preserved literals: `.mvn/maven.config`, `.mvn/jvm.config`, `mvnw`, `.mvn/wrapper/maven-wrapper.properties`, `./mvnw`, `project/detect.go`, `project/detect_test.go`.

## Tests
- Tracked `.mvn/maven.config` and `.mvn/jvm.config` are protected inside a Maven build, once, after the wrapper entries; untracked ones and ones without a tracked root pom.xml are not: add cases to `TestDetectMaven` in `project/detect_test.go` (unit)
- The four requested outcomes through the real `project.Detect` entry point: the four scenarios of acceptance.feature, which run a built Go probe over `project.Detect` (scenario)

## Feasibility
- none
