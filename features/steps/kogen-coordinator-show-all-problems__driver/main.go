package main

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"os"
	"os/exec"

	"github.com/KogenAI/kogen-coordinator/project"
	"github.com/KogenAI/kogen-loop/sys"
)

const slug = "sample"

const intentMD = `# Sample change.

Slug: sample
Model: not applicable — no state
Acceptance:
- .kogen/intents/sample/acceptance.feature

Prose.

## Decisions
- A choice. (source: request)

## Tests
- none: sample

## Feasibility
- none
`

func main() {
	text, err := io.ReadAll(os.Stdin)
	if err != nil {
		log.Fatal(err)
	}
	result := map[string]any{}
	switch os.Args[1] {
	case "parse":
		scenarios, err := project.ParseGherkin(string(text))
		if err != nil {
			result["error"] = err.Error()
			break
		}
		rows := make([][]string, 0, len(scenarios))
		for _, scenario := range scenarios {
			row := []string{scenario.Name}
			for _, step := range scenario.Steps {
				row = append(row, step.Text)
			}
			rows = append(rows, row)
		}
		result["scenarios"] = rows
	case "load":
		root, err := os.MkdirTemp("", "show-all-problems-")
		if err != nil {
			log.Fatal(err)
		}
		defer os.RemoveAll(root)
		if out, err := exec.Command("git", "init", "-q", root).CombinedOutput(); err != nil {
			log.Fatalf("git init: %v: %s", err, out)
		}
		overlay := map[string][]byte{
			project.IntentMDPath(slug): []byte(intentMD),
			project.FeaturePath(slug):  text,
		}
		_, _, err = project.CheckIntent(root, slug, overlay)
		var failure *sys.Error
		if errors.As(err, &failure) {
			result["lines"] = failure.Lines
		} else if err != nil {
			log.Fatal(err)
		} else {
			result["lines"] = []string{}
		}
	default:
		log.Fatalf("unknown mode %q", os.Args[1])
	}
	if err := json.NewEncoder(os.Stdout).Encode(result); err != nil {
		log.Fatal(err)
	}
}
