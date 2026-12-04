package main

import (
	"encoding/json"
	"os"

	"github.com/KogenAI/kogen-coordinator/project"
)

func main() {
	root, slug := os.Args[1], os.Args[2]
	cfg, err := project.LoadConfig(root)
	if err != nil {
		panic(err)
	}
	paths, err := project.Baseline(root, slug, cfg)
	if err != nil {
		panic(err)
	}
	approval, err := project.ReadApproval(root, slug)
	if err != nil {
		panic(err)
	}
	if err := json.NewEncoder(os.Stdout).Encode([]any{paths, project.Hash(root, paths), approval.SHA256, cfg.Checks}); err != nil {
		panic(err)
	}
}
