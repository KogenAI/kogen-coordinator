package git

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/KogenAI/kogen-loop/sys"
)

func TestInterruptedCommitPreservesIndependentRefUpdates(t *testing.T) {
	for _, boundary := range []string{"before landing", "after landing", "during restore"} {
		t.Run(boundary, func(t *testing.T) {
			f, spec := candidate(t)
			// Resemblance is not ownership: same tree, parent and Intent message,
			// but an independently created object with a distinct timestamp.
			res := must(f.RunEnv([]string{"GIT_AUTHOR_DATE=2000-01-01T00:00:00Z", "GIT_COMMITTER_DATE=2000-01-01T00:00:00Z"},
				"commit-tree", spec.Tree, "-p", spec.Start, "-m", CommitMessage(spec.Title, spec.Slug)))
			equal(t, "independent commit status", res.Status, 0)
			other := strings.TrimSpace(res.Stdout)
			dir := t.TempDir()
			hook := "post-commit"
			script := blockingHook(dir)
			if boundary == "before landing" {
				hook = "pre-commit"
				script += "exit 1\n"
			}
			f.hook(t, hook, script)
			if boundary == "during restore" {
				bin := t.TempDir()
				realGit := must(exec.LookPath("git"))
				// Move HEAD immediately before the actual compare-and-swap. Git
				// still supplies all output and enforces the expected old value.
				wrapper := fmt.Sprintf(`#!/bin/sh
if [ "$1" = update-ref ]; then
  '%s' update-ref -m independent HEAD '%s' || exit 98
  touch '%s/injected'
fi
exec '%s' "$@"
`, realGit, other, dir, realGit)
				noErr(t, os.WriteFile(filepath.Join(bin, "git"), []byte(wrapper), 0o755))
				f.Repo.Env = append(append([]string{}, f.Env...), "PATH="+bin+":"+os.Getenv("PATH"))
			}
			s := sys.NewWith(f.Repo.Env, f.Dir)
			done := make(chan commitResult, 1)
			go func() { head, err := f.Commit(s, spec); done <- commitResult{head, err} }()
			received := false
			releaseOnCleanup(t, dir, done, &received)
			waitFile(t, filepath.Join(dir, "started"))
			if boundary == "before landing" {
				equal(t, "not landed", f.Head(), spec.Start)
			} else if head := f.Head(); head == spec.Start || head == other {
				t.Fatal("fixture did not land a distinct owned commit")
			}
			if boundary != "during restore" {
				f.git(t, "update-ref", "-m", "independent", "HEAD", other)
			}
			s.Interrupt("SIGINT")
			noErr(t, os.WriteFile(filepath.Join(dir, "release"), nil, 0o644))
			got := <-done
			received = true
			if _, ok := got.err.(*sys.Interrupted); !ok {
				t.Fatalf("error = %v, want *sys.Interrupted", got.err)
			}
			equal(t, "returned", got.head, "")
			equal(t, "independent ref survives", f.Head(), other)
			if boundary == "during restore" {
				if _, err := os.Stat(filepath.Join(dir, "injected")); err != nil {
					t.Fatal("restore race was not exercised:", err)
				}
			}
			assertNothingAt(t, spec.MessageFile)
			equal(t, "edit stays", string(must(os.ReadFile(filepath.Join(f.Dir, "app.txt")))), "verified edit\n")
		})
	}
}

func TestInterruptedCommitWithReflogsDisabled(t *testing.T) {
	f, spec := candidate(t)
	f.configure(t, "core.logAllRefUpdates", "false")
	noErr(t, os.RemoveAll(filepath.Join(f.Dir, ".git", "logs")))
	dir := t.TempDir()
	f.hook(t, "post-commit", blockingHook(dir))
	s, _ := f.session()
	done := make(chan commitResult, 1)
	go func() { head, err := f.Commit(s, spec); done <- commitResult{head, err} }()
	received := false
	releaseOnCleanup(t, dir, done, &received)
	waitFile(t, filepath.Join(dir, "started"))
	if f.Head() == spec.Start {
		t.Fatal("commit did not land")
	}
	s.Interrupt("SIGINT")
	noErr(t, os.WriteFile(filepath.Join(dir, "release"), nil, 0o644))
	got := <-done
	received = true
	if _, ok := got.err.(*sys.Interrupted); !ok {
		t.Fatalf("error = %v, want *sys.Interrupted", got.err)
	}
	equal(t, "head undone", f.Head(), spec.Start)
	assertNothingAt(t, spec.MessageFile)
	equal(t, "edit stays", string(must(os.ReadFile(filepath.Join(f.Dir, "app.txt")))), "verified edit\n")
}
