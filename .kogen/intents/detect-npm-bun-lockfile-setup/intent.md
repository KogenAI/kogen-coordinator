# Detect Bun setup and runner for npm projects

Slug: detect-npm-bun-lockfile-setup
Model: not applicable — deterministic transformation of the files map and tracked list, with no lifecycle state
Acceptance:
- .kogen/intents/detect-npm-bun-lockfile-setup/acceptance.feature
- features/steps/detect-npm-bun-lockfile-setup__detect.js

In `project/detect.go`, `detectNpm` (behind the exported `project.Detect`) picks a package manager and install command from the tracked lockfiles and knows `package-lock.json`, `yarn.lock` and `pnpm-lock.yaml` only. A project with a `package.json` and a tracked `bun.lock` (or the older binary `bun.lockb`) gets no setup command, and its checks and lint fix command run through npm. After this change a tracked `bun.lock` or `bun.lockb`, with no `package-lock.json`, `yarn.lock` or `pnpm-lock.yaml` tracked, makes Detect add the setup command `bun install --frozen-lockfile` and prefix each detected script check and the `lint:fix` fix command with `bun run` instead of `npm run`. When any of the three other lockfiles is tracked, the existing behaviour applies unchanged, so Bun never overrides an existing npm lockfile.

Unchanged: check names and order, placeholder filtering, Cucumber runner detection, every other detector and `.kogen/project.yaml`. Nothing is removed and no option is added.

The Build adds cases to `TestDetectPackageManagers` in `project/detect_test.go`. Acceptance reuses the existing probe program `features/steps/bundler_detect_probe/main.go` (it calls `project.Detect` and writes the result as JSON) from the new step file `features/steps/detect-npm-bun-lockfile-setup__detect.js`.

## Decisions
- In `detectNpm` add a Bun branch after the yarn and pnpm branches: when `bun.lock` or `bun.lockb` is tracked and none of `package-lock.json`, `yarn.lock`, `pnpm-lock.yaml` is tracked, the manager is bun and Setup gains `bun install --frozen-lockfile`. (constraint: any tracked package-lock.json, yarn.lock or pnpm-lock.yaml keeps today's behaviour) (constraint: either bun.lock or bun.lockb selects Bun) (evidence: project/detect.go; project/detect_test.go) (source: request)
- The manager prefix `bun run` replaces `npm run` for every detected script check and for the `lint:fix` fix command, through the existing manager variable. (constraint: check names, order, placeholder filtering and runner detection stay unchanged) (evidence: project/detect.go) (source: request)
- Acceptance reuses the existing probe program `features/steps/bundler_detect_probe` through a new step file of this Intent, with a built binary rather than `go run`. (evidence: features/steps/bundler_detect_probe/main.go; features/steps/detect-mix-protect-test-helper__detect.js) (source: request)
- In detectNpm add a Bun branch after the yarn and pnpm branches: when bun.lock or bun.lockb is tracked and none of package-lock.json, yarn.lock, pnpm-lock.yaml is tracked, the manager is bun and Setup gains `bun install --frozen-lockfile`. (decision: D1, round 1) (constraint: package-lock.json, yarn.lock and pnpm-lock.yaml tracked combinations keep today's behaviour) (constraint: either bun.lock or bun.lockb selects Bun) (evidence: project/detect.go; project/detect_test.go) (source: request)
- The manager prefix `bun run` replaces `npm run` for every detected script check and for the lint:fix fix command, through the existing manager variable. (decision: D2, round 1) (constraint: check names, order, placeholder filtering and runner detection stay unchanged) (evidence: project/detect.go) (source: request)
- Acceptance reuses the existing probe program features/steps/bundler_detect_probe through a new step file of this Intent, with a built binary. (decision: D3, round 1) (evidence: features/steps/bundler_detect_probe/main.go; features/steps/detect-mix-protect-test-helper__detect.js) (source: request)

## Source comparison
- Addressed: acceptance 1, `package.json` with a test script and a tracked `bun.lock` only. Outcome: the Setup list is exactly [`bun install --frozen-lockfile`], where today it is empty.
- Addressed: acceptance 2, test and lint scripts and a tracked `bun.lockb` only. Outcome: Run values are `bun run test` and `bun run lint`; none starts with `npm run`, and an implementation that handles only `bun.lock` fails.
- Addressed: acceptance 3, a `lint:fix` script and a tracked `bun.lock` only. Outcome: the Fix list is exactly [`bun run lint:fix`], where today it is [`npm run lint:fix`].
- Addressed: acceptance 4, a test script with both a tracked `bun.lock` and `package-lock.json`. Outcome: Setup is exactly [`npm ci --no-audit --no-fund`] and the test check Run value is `npm run test`; Bun overriding the npm lockfile is rejected.
- Preserved literals: `bun install --frozen-lockfile`, `bun run`, `bun.lock`, `bun.lockb`, `package-lock.json`, `yarn.lock`, `pnpm-lock.yaml`, `lint:fix`, `project/detect.go`, `project/detect_test.go`, `Outcome:`.

## Tests
- A tracked `bun.lock` or `bun.lockb` alone selects Bun for setup, script checks and the lint:fix fix command, while a tracked package-lock.json keeps npm: add Bun cases to the table in `TestDetectPackageManagers` and to its lint:fix loop in `project/detect_test.go`, including `bun.lockb` and the case where Bun lockfiles are tracked with yarn.lock or pnpm-lock.yaml (unit)
- The four requested outcomes through the real `project.Detect` entry point: the four scenarios of acceptance.feature, which run a built Go probe over `project.Detect` (scenario)
- Existing npm, Yarn and pnpm behaviour and recorded parity: existing golden and Detect tests via go test ./... (existing)

## Feasibility
- none
