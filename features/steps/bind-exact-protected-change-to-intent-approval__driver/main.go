package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"

	"github.com/KogenAI/kogen-coordinator/project"
)

func must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}

func main() {
	action, root, slug := os.Args[1], os.Args[2], os.Args[3]
	i := must(project.LoadIntent(root, slug))
	card, ok := any(i).(interface{ ProtectedDiff() ([]byte, error) })
	if !ok {
		panic("Intent.ProtectedDiff unavailable")
	}
	switch action {
	case "card":
		b, err := card.ProtectedDiff()
		if err != nil {
			fmt.Println("refuses")
		} else if b == nil {
			fmt.Println("absent")
		} else {
			os.Stdout.Write(b)
		}
	case "sign":
		b := must(card.ProtectedDiff())
		cfg := must(project.LoadConfig(root))
		paths := must(project.Baseline(root, slug, cfg))
		wire := map[string]any{"slug": slug, "sha256": project.Hash(root, paths), "base": os.Args[4], "approver": "Fixture", "approved_at": "2026-01-01T00:00:00Z"}
		if b != nil && os.Args[5] != "legacy" {
			origin := must(project.CaptureOrigin(root, cfg))
			if err := project.CaptureSource(root, slug, cfg, project.ShapeSource{Request: "Replace config.", Origin: origin}); err != nil {
				panic(err)
			}
			wire["source_provenance"] = must(project.BindSource(root, slug)).Map()
			wire["protected_diff_sha256"] = fmt.Sprintf("%x", sha256.Sum256(b))
		}
		var a project.Approval
		if err := json.Unmarshal(must(json.Marshal(wire)), &a); err != nil {
			panic(err)
		}
		if err := project.WriteApproval(root, a); err != nil {
			panic(err)
		}
	case "check":
		a := must(project.ReadApproval(root, slug))
		if a == nil {
			panic("no persisted approval")
		}
		consumer, ok := any(a).(interface {
			ValidateProtectedCandidate(string, string, string) error
		})
		if !ok {
			panic("Approval.ValidateProtectedCandidate unavailable")
		}
		if err := consumer.ValidateProtectedCandidate(root, slug, os.Args[4]); err != nil {
			fmt.Println("refuses")
		} else {
			fmt.Println("accepts")
		}
	default:
		panic(action)
	}
}
