package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestCandidateTreeRejectsDirtyWorktree(t *testing.T) {
	dir := t.TempDir()
	git := func(args ...string) string {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %s: %v", args, out, err)
		}
		return strings.TrimSpace(string(out))
	}
	git("init", "-q")
	if err := os.WriteFile(filepath.Join(dir, "app"), []byte("approved"), 0644); err != nil {
		t.Fatal(err)
	}
	git("add", "app")
	git("-c", "user.name=Fixture", "-c", "user.email=fixture@example.invalid", "-c", "commit.gpgsign=false", "commit", "-qm", "snapshot")
	tree := git("rev-parse", "HEAD^{tree}")
	if !candidateTreeIs(dir, tree) {
		t.Fatal("clean tree refused")
	}
	if err := os.WriteFile(filepath.Join(dir, "app"), []byte("changed"), 0644); err != nil {
		t.Fatal(err)
	}
	if candidateTreeIs(dir, tree) {
		t.Fatal("dirty candidate accepted")
	}
}
