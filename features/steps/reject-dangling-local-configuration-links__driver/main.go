package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/KogenAI/kogen-coordinator/project"
	"github.com/KogenAI/kogen-loop/sys"
)

type failure struct {
	Code   string `json:"code"`
	Exit   int    `json:"exit"`
	Detail string `json:"detail"`
}

type result struct {
	Returned bool                    `json:"returned"`
	Error    *failure                `json:"error"`
	Models   map[string]project.Role `json:"models"`
	Checks   []project.Check         `json:"checks"`
}

func main() {
	if len(os.Args) != 3 {
		panic("expected loader and repository root")
	}
	var out result
	var err error
	switch os.Args[1] {
	case "LoadConfig":
		var cfg *project.Config
		cfg, err = project.LoadConfig(os.Args[2])
		out.Returned = cfg != nil
		if cfg != nil {
			out.Models, out.Checks = cfg.Models, cfg.Checks
		}
	case "LoadModels":
		var lineup *project.ModelLineup
		lineup, err = project.LoadModels(os.Args[2])
		out.Returned = lineup != nil
		if lineup != nil {
			out.Models = lineup.Roles
		}
	default:
		panic("unknown loader")
	}
	if err != nil {
		if e, ok := sys.AsError(err); ok {
			out.Error = &failure{Code: e.Class + "/" + e.Reason, Exit: e.Exit, Detail: e.Detail}
		} else {
			out.Error = &failure{Detail: err.Error()}
		}
	}
	if err := json.NewEncoder(os.Stdout).Encode(out); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
