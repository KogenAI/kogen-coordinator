// Package main is the Quint model and native replay contract driver: it publishes and resolves
// the versioned repository replay spec, records candidate evidence and resumes it through the
// production Coordinator contract. It is a thin adapter over project's portable encoder/reader
// and identity predicates; invocation of Quint and the fixture candidate lives here, while the
// shared contract decides acceptance and refusal.
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/KogenAI/kogen-coordinator/project"
)

func main() {
	if len(os.Args) < 4 {
		fail(fmt.Errorf("usage: %s <publish|resolve|record|resume> <original> <slug> [candidate tree evidence]", os.Args[0]))
	}
	verb, root, slug := os.Args[1], os.Args[2], os.Args[3]
	cfg, err := project.LoadConfig(root)
	if err != nil {
		fail(err)
	}
	switch verb {
	case "publish":
		publish(root, slug, cfg)
	case "resolve":
		resolve(root, slug, cfg)
	case "record":
		requireArgs(7)
		record(root, slug, cfg, os.Args[4], os.Args[5], os.Args[6])
	case "resume":
		requireArgs(7)
		resume(root, slug, cfg, os.Args[4], os.Args[5], os.Args[6])
	default:
		fail(fmt.Errorf("unknown verb %q", verb))
	}
}

func requireArgs(n int) {
	if len(os.Args) < n {
		fail(fmt.Errorf("expected %d arguments, got %d", n, len(os.Args)))
	}
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}

// emit prints the private observer array [outcome, intentDigest, candidateTree, subject, details]
// and exits 0. An ordinary refusal is an observation, not a process crash.
func emit(outcome, hash, tree, subject string, details any) {
	if details == nil {
		details = []string{}
	}
	if err := json.NewEncoder(os.Stdout).Encode([]any{outcome, hash, tree, subject, details}); err != nil {
		fail(err)
	}
	os.Exit(0)
}

func emitRefusal(res *project.ReplayResolution, tree string, ref *project.ReplayRefusal) {
	hash := ""
	if res != nil {
		hash = res.Hash
	}
	details := ref.Details
	if details == nil {
		details = []string{}
	}
	emit("refused", hash, tree, ref.Subject, details)
}

func publish(root, slug string, cfg *project.Config) {
	var input []any
	if err := json.NewDecoder(os.Stdin).Decode(&input); err != nil || len(input) != 4 {
		fail(fmt.Errorf("publish input must be [version, inputs, obligations, checks]"))
	}
	version, _ := input[0].(float64)
	spec := project.ReplaySpec{Version: int(version), Slug: slug, Inputs: stringsOf(input[1])}
	for _, name := range stringsOf(input[2]) {
		for _, check := range stringsOf(input[3]) {
			spec.Obligations = append(spec.Obligations, project.ReplayObligation{Path: name, Check: check})
		}
	}
	b, err := project.EncodeReplaySpec(spec, slug)
	if err != nil {
		fail(err)
	}
	descriptor := project.ReplaySpecPath(slug)
	target := filepath.Join(root, filepath.FromSlash(descriptor))
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		fail(err)
	}
	if err := os.WriteFile(target, b, 0o644); err != nil {
		fail(err)
	}
	res, ref := project.ResolveReplay(root, slug, cfg)
	if ref != nil {
		emitRefusal(nil, "", ref)
	}
	emit("accepted", res.Hash, "", "", []string{descriptor})
}

func resolve(root, slug string, cfg *project.Config) {
	res, ref := project.ResolveReplay(root, slug, cfg)
	if ref != nil {
		emitRefusal(nil, "", ref)
	}
	emit("accepted", res.Hash, "", "", res.Paths)
}

func record(root, slug string, cfg *project.Config, candidate, tree, evidenceDir string) {
	res, ref := project.ResolveReplay(root, slug, cfg)
	if ref != nil {
		emitRefusal(res, tree, ref)
	}
	if res.Spec == nil {
		emitRefusal(res, tree, &project.ReplayRefusal{Subject: project.ReplaySpecPath(slug), Reason: "Intent is not enrolled"})
	}
	approval, err := project.ReadApproval(root, slug)
	if err != nil || approval == nil || approval.SHA256 != res.Hash {
		emitRefusal(res, tree, &project.ReplayRefusal{Subject: "Intent", Reason: "approval does not match the resolved Intent"})
	}
	if !candidateTreeIs(candidate, tree) {
		emitRefusal(res, tree, &project.ReplayRefusal{Subject: "candidate", Reason: "candidate tree does not match the recorded identity"})
	}
	intent, err := project.LoadIntent(root, slug)
	if err != nil || intent.Model == nil || intent.Model.None {
		emitRefusal(res, tree, &project.ReplayRefusal{Subject: project.ModelPath(slug), Reason: "Intent declares no Quint model"})
	}
	node, quint := os.Getenv("KOGEN_NODE"), os.Getenv("KOGEN_QUINT")
	if node == "" || quint == "" {
		fail(fmt.Errorf("KOGEN_NODE and KOGEN_QUINT must name the Node runtime and Quint CLI"))
	}
	model := intent.Model
	// Layer 1: the declared Quint model verification (typecheck and bounded invariant checking).
	var modelLog strings.Builder
	modelStatus := 0
	run := func(args ...string) (string, int) {
		cmd := exec.Command(node, append([]string{quint}, args...)...)
		cmd.Dir = root
		out, err := cmd.CombinedOutput()
		status := 0
		if err != nil {
			if ee, ok := err.(*exec.ExitError); ok {
				status = ee.ExitCode()
			} else {
				status = 1
			}
		}
		return string(out), status
	}
	if out, status := run("typecheck", model.Path); status != 0 {
		modelLog.WriteString(out)
		modelStatus = status
	} else {
		modelLog.WriteString(out)
		for _, inv := range model.Invariants {
			out, status := run("run", model.Path, "--backend=typescript", "--invariant="+inv,
				"--seed="+model.Seed, "--max-samples="+model.Samples, "--max-steps="+model.Steps)
			modelLog.WriteString(out)
			if status != 0 {
				modelStatus = status
				break
			}
		}
	}
	if modelStatus != 0 {
		emitRefusal(res, tree, &project.ReplayRefusal{Subject: model.Path, Reason: "Quint model verification failed"})
	}
	// Layer 2: named deterministic ITF witnesses from Quint tests.
	witnessDir, err := os.MkdirTemp("", "quint-replay-witness-")
	if err != nil {
		fail(err)
	}
	defer os.RemoveAll(witnessDir)
	if out, status := run("test", model.Path, "--backend=typescript", "--seed="+model.Seed,
		"--out-itf="+filepath.Join(witnessDir, "{test}_{seq}.itf.json")); status != 0 {
		emitRefusal(res, tree, &project.ReplayRefusal{Subject: model.Path, Reason: "Quint test emission failed: " + out})
	}
	entries, err := os.ReadDir(witnessDir)
	if err != nil {
		fail(err)
	}
	// Layer 3: real native replay of each required trace against the candidate.
	artifacts := map[string][]byte{"model.log": []byte(modelLog.String())}
	e := &project.ReplayEvidence{
		Version:       project.ReplayVersion,
		Owner:         "kogen-coordinator",
		Slug:          slug,
		IntentSHA256:  res.Hash,
		CandidateTree: tree,
		Checks:        replayChecks(res.Checks),
		Model: project.ReplayModel{
			Path: model.Path, Invariants: model.Invariants, Seed: model.Seed,
			Samples: model.Samples, Steps: model.Steps, Status: modelStatus,
			Log: artifactRef("model.log", artifacts["model.log"]),
		},
		Tool: toolIdentity(node, quint),
	}
	if e.Sources, err = project.ReplaySourceDigests(root, res); err != nil {
		fail(err)
	}
	for _, ob := range res.Spec.Obligations {
		traceName, traceBytes, expect, ok := witnessFor(entries, witnessDir, ob.Path)
		if !ok {
			emitRefusal(res, tree, &project.ReplayRefusal{Subject: ob.Path, Details: []string{ob.Check}, Reason: "required Quint path has no witness"})
		}
		artifacts[traceName] = traceBytes
		e.Witnesses = append(e.Witnesses, project.ReplayWitness{Path: ob.Path, Check: ob.Check, Trace: artifactRef(traceName, traceBytes), Expect: expect})

		command := checkRun(res.Checks, ob.Check) + " " + ob.Path
		observed, logBytes, status := replay(candidate, command)
		match := status == 0 && observed == expect
		logName := "replay-" + ob.Path + ".log"
		artifacts[logName] = logBytes
		e.Replays = append(e.Replays, project.ReplayRecord{
			Path: ob.Path, Check: ob.Check, Command: command, Status: status,
			Observed: observed, Match: match, Log: artifactRef(logName, logBytes),
		})
		if !match {
			emitRefusal(res, tree, &project.ReplayRefusal{Subject: ob.Path, Details: []string{ob.Check}, Reason: "candidate replay result does not match the witness"})
		}
	}
	if err := project.WriteReplayEvidence(evidenceDir, e, artifacts); err != nil {
		fail(err)
	}
	manifest, err := os.ReadFile(filepath.Join(evidenceDir, project.ReplayManifestName))
	if err != nil {
		fail(err)
	}
	// The disposable observer's checkpoint is outside the candidate and evidence directory.
	if err := os.WriteFile(evidenceDir+".checkpoint", []byte(project.SHA256Hex(manifest)), 0o600); err != nil {
		fail(err)
	}
	pairs := make([][]string, 0, len(res.Spec.Obligations))
	for _, ob := range res.Spec.Obligations {
		pairs = append(pairs, []string{ob.Path, ob.Check})
	}
	emit("accepted", res.Hash, tree, "", pairs)
}

func resume(root, slug string, cfg *project.Config, candidate, tree, evidenceDir string) {
	if !candidateTreeIs(candidate, tree) {
		emitRefusal(nil, tree, &project.ReplayRefusal{Subject: "candidate", Reason: "candidate tree does not match the recorded identity"})
	}
	checkpoint, _ := os.ReadFile(evidenceDir + ".checkpoint")
	currentTool := toolIdentity(os.Getenv("KOGEN_NODE"), os.Getenv("KOGEN_QUINT"))
	res, e, ref := project.ResumeReplay(root, slug, tree, evidenceDir, string(checkpoint), currentTool, cfg)
	if ref != nil {
		emitRefusal(res, tree, ref)
	}
	pairs := make([][]string, 0, len(res.Spec.Obligations))
	for _, ob := range res.Spec.Obligations {
		pairs = append(pairs, []string{ob.Path, ob.Check})
	}
	_ = e
	emit("accepted", res.Hash, tree, "", pairs)
}

func stringsOf(v any) []string {
	arr, _ := v.([]any)
	out := make([]string, 0, len(arr))
	for _, item := range arr {
		if s, ok := item.(string); ok {
			out = append(out, s)
		}
	}
	return out
}

func replayChecks(checks []project.Check) []project.ReplayCheck {
	out := make([]project.ReplayCheck, 0, len(checks))
	for _, c := range checks {
		out = append(out, project.ReplayCheck{Name: c.Name, Run: c.Run})
	}
	return out
}

func checkRun(checks []project.Check, name string) string {
	for _, c := range checks {
		if c.Name == name {
			return c.Run
		}
	}
	return ""
}

func artifactRef(name string, data []byte) project.ReplayRef {
	return project.ReplayRef{Name: name, SHA256: project.SHA256Hex(data)}
}

// candidateTreeIs verifies the candidate's committed Git tree equals the recorded identity, so
// the candidate's path/mode/byte identity is bound under the caller's verification custody.
func candidateTreeIs(candidate, tree string) bool {
	cmd := exec.Command("git", "rev-parse", "HEAD^{tree}")
	cmd.Dir = candidate
	out, err := cmd.Output()
	if err != nil || strings.TrimSpace(string(out)) != tree {
		return false
	}
	status := exec.Command("git", "status", "--porcelain", "--untracked-files=all")
	status.Dir = candidate
	out, err = status.Output()
	return err == nil && len(out) == 0
}

// witnessFor finds the named test's ITF trace and reads its final-state expectation, including
// the terminating newline the fixture candidate must reproduce.
func witnessFor(entries []os.DirEntry, dir, name string) (string, []byte, string, bool) {
	for _, en := range entries {
		file := en.Name()
		if !strings.HasPrefix(file, name+"_") || !strings.HasSuffix(file, ".itf.json") {
			continue
		}
		b, err := os.ReadFile(filepath.Join(dir, file))
		if err != nil {
			return "", nil, "", false
		}
		var trace struct {
			States []map[string]any `json:"states"`
		}
		if err := json.Unmarshal(b, &trace); err != nil || len(trace.States) == 0 {
			return "", nil, "", false
		}
		last := trace.States[len(trace.States)-1]
		value, ok := last["expectText"].(string)
		if !ok {
			return "", nil, "", false
		}
		return "witness-" + name + ".itf.json", b, value + "\n", true
	}
	return "", nil, "", false
}

// replay runs the effective fixture command with the named path against the real candidate and
// returns its exact stdout, combined log and exit status.
func replay(candidate, command string) (string, []byte, int) {
	cmd := exec.Command("sh", "-c", command)
	cmd.Dir = candidate
	var stderr strings.Builder
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	status := 0
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			status = ee.ExitCode()
		} else {
			status = 1
		}
	}
	log := append([]byte{}, out...)
	log = append(log, stderr.String()...)
	return string(out), log, status
}

func toolIdentity(node, quint string) project.ReplayTool {
	version, _ := exec.Command(node, quint, "--version").Output()
	runtime, _ := exec.Command(node, "--version").Output()
	executable := ""
	if b, err := os.ReadFile(quint); err == nil {
		executable = project.SHA256Hex(b)
	}
	return project.ReplayTool{
		Name:       "quint",
		Version:    strings.TrimSpace(string(version)),
		Executable: executable,
		Runtime:    strings.TrimSpace(string(runtime)),
	}
}
