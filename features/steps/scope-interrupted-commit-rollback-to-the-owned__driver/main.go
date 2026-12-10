package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/KogenAI/kogen-coordinator/git"
	"github.com/KogenAI/kogen-loop/sys"
)

// This driver uses real repositories and the public Commit entry point. The
// wrapper in the restore-race case only schedules a competing ref update; all
// command output and compare-and-swap behavior still come from real Git.
type report struct {
	Case           string `json:"case"`
	Start          string `json:"start"`
	Other          string `json:"other"`
	Landed         string `json:"landed"`
	Head           string `json:"head"`
	Returned       string `json:"returned"`
	Interrupted    bool   `json:"interrupted"`
	MessageRemoved bool   `json:"message_removed"`
	Worktree       string `json:"worktree"`
	Injected       bool   `json:"injected"`
}

type fixture struct {
	dir, repo, hooks, real string
	env                    []string
	spec                   git.CommitSpec
	other                  string
}

func must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}

func check(err error) {
	if err != nil {
		panic(err)
	}
}

func write(path, text string, mode os.FileMode) {
	check(os.WriteFile(path, []byte(text), mode))
}

func quote(s string) string { return "'" + strings.ReplaceAll(s, "'", "'\"'\"'") + "'" }

func (f *fixture) git(input string, extra []string, args ...string) string {
	cmd := exec.Command(f.real, args...)
	cmd.Dir, cmd.Env = f.repo, append(append([]string{}, f.env...), extra...)
	cmd.Stdin = strings.NewReader(input)
	out, err := cmd.CombinedOutput()
	if err != nil {
		panic(fmt.Sprintf("git %v: %v: %s", args, err, out))
	}
	return strings.TrimSpace(string(out))
}

func newFixture() *fixture {
	f := &fixture{dir: must(os.MkdirTemp("", "owned-rollback-")), real: must(exec.LookPath("git"))}
	f.repo, f.hooks = filepath.Join(f.dir, "repo"), filepath.Join(f.dir, "hooks")
	check(os.Mkdir(f.repo, 0o755))
	check(os.Mkdir(f.hooks, 0o755))
	for _, kv := range os.Environ() {
		if !strings.HasPrefix(kv, "GIT_") {
			f.env = append(f.env, kv)
		}
	}
	f.env = append(f.env, "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1", "GIT_TERMINAL_PROMPT=0")
	f.git("", nil, "init", "-q")
	for _, pair := range [][2]string{{"user.name", "Fixture"}, {"user.email", "fixture@example.invalid"}, {"commit.gpgsign", "false"}, {"core.hooksPath", f.hooks}} {
		f.git("", nil, "config", pair[0], pair[1])
	}
	write(filepath.Join(f.repo, "README.md"), "readme\n", 0o644)
	f.git("", nil, "add", ".")
	f.git("", nil, "commit", "-qm", "baseline")
	start := f.git("", nil, "rev-parse", "HEAD")
	write(filepath.Join(f.repo, "app.txt"), "verified edit\n", 0o644)
	r := git.New(f.repo, f.env)
	f.spec = git.CommitSpec{Start: start, Tree: must(r.Tree(start, nil)), Title: "Add the app", Slug: "add-app", MessageFile: filepath.Join(f.dir, "commit-message.txt")}
	// The independent operation's commit deliberately has the same parent,
	// reviewed tree, and message. Content resemblance is not operation ownership.
	f.other = f.git(git.CommitMessage(f.spec.Title, f.spec.Slug), []string{"GIT_AUTHOR_DATE=2000-01-01T00:00:00Z", "GIT_COMMITTER_DATE=2000-01-01T00:00:00Z"}, "commit-tree", f.spec.Tree, "-p", start)
	return f
}

func exists(path string) bool { _, err := os.Stat(path); return err == nil }

func waitFile(path string) {
	until := time.Now().Add(10 * time.Second)
	for time.Now().Before(until) {
		if exists(path) {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	panic("fixture did not reach hook: " + path)
}

func (f *fixture) snapshot(kind, landed, returned string, interrupted bool) report {
	_, err := os.Lstat(f.spec.MessageFile)
	return report{Case: kind, Start: f.spec.Start, Other: f.other, Landed: landed,
		Head: f.git("", nil, "rev-parse", "HEAD"), Returned: returned,
		Interrupted: interrupted, MessageRemoved: errors.Is(err, os.ErrNotExist),
		Worktree: string(must(os.ReadFile(filepath.Join(f.repo, "app.txt")))),
		Injected: exists(filepath.Join(f.dir, "injected"))}
}

func run(kind string) report {
	f := newFixture()
	defer os.RemoveAll(f.dir)
	hook := "post-commit"
	if kind == "before landing" {
		hook = "pre-commit"
	}
	started, release := filepath.Join(f.dir, "started"), filepath.Join(f.dir, "release")
	script := "#!/bin/sh\ntrap '' INT TERM HUP\ntouch " + quote(started) + "\n"
	script += "i=0\nwhile [ ! -f " + quote(release) + " ]; do i=$((i+1)); [ $i -lt 1000 ] || exit 99; sleep 0.02; done\n"
	if kind == "before landing" {
		script += "exit 1\n"
	}
	write(filepath.Join(f.hooks, hook), script, 0o755)
	if kind == "during restore" {
		bin := filepath.Join(f.dir, "bin")
		check(os.Mkdir(bin, 0o755))
		wrapper := "#!/bin/sh\nupdate=0\nprev=''\nfor arg do\n"
		wrapper += "  [ \"$arg\" != update-ref ] || update=1\n"
		wrapper += "  if [ $update = 1 ] && [ \"$prev\" = HEAD ] && [ \"$arg\" = " + quote(f.spec.Start) + " ]; then\n"
		wrapper += "    " + quote(f.real) + " update-ref -m independent HEAD " + quote(f.other) + " || exit 98\n"
		wrapper += "    touch " + quote(filepath.Join(f.dir, "injected")) + "\n  fi\n  prev=$arg\ndone\n"
		wrapper += "exec " + quote(f.real) + " \"$@\"\n"
		write(filepath.Join(bin, "git"), wrapper, 0o755)
		f.env = append(f.env, "PATH="+bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	}
	r := git.New(f.repo, f.env)
	s := sys.NewWith(f.env, f.repo)
	type result struct {
		head string
		err  error
	}
	done := make(chan result, 1)
	go func() { h, err := r.Commit(s, f.spec); done <- result{h, err} }()
	// Always release the hook, even after a fixture failure. The command deadline
	// and bounded hook loop prevent a failed fixture from waiting indefinitely.
	defer write(release, "", 0o644)
	waitFile(started)
	landed := f.git("", nil, "rev-parse", "HEAD")
	if kind == "before landing" {
		if landed != f.spec.Start {
			panic("pre-commit fixture already landed")
		}
		landed = ""
	} else if landed == f.spec.Start || landed == f.other {
		panic("post-commit fixture did not land its own distinct commit")
	}
	if kind == "before landing" || kind == "after landing" {
		f.git("", nil, "update-ref", "-m", "independent", "HEAD", f.other)
	}
	s.Interrupt("SIGINT")
	write(release, "", 0o644)
	var got result
	select {
	case got = <-done:
	case <-time.After(25 * time.Second):
		panic("Commit failed to finish after hook release")
	}
	var interrupted *sys.Interrupted
	return f.snapshot(kind, landed, got.head, errors.As(got.err, &interrupted))
}

// observerFixtures supplies known final states from real Git, independent of
// whether Commit has been fixed. It is not used by the acceptance scenarios.
func observerFixtures(bad bool) []report {
	var reports []report
	for _, kind := range []string{"before landing", "after landing", "during restore", "owned"} {
		f := newFixture()
		landed := ""
		if kind != "before landing" {
			f.git("", nil, "read-tree", f.spec.Tree)
			f.git(git.CommitMessage(f.spec.Title, f.spec.Slug), nil, "commit", "-q", "-F", "-")
			landed = f.git("", nil, "rev-parse", "HEAD")
		}
		want := f.other
		if kind == "owned" {
			want = f.spec.Start
		}
		if bad {
			want = f.spec.Start
			if kind == "owned" {
				want = landed
			}
		}
		f.git("", nil, "update-ref", "HEAD", want)
		if kind == "during restore" {
			write(filepath.Join(f.dir, "injected"), "", 0o644)
		}
		s := sys.NewWith(f.env, f.repo)
		s.Interrupt("SIGINT")
		var interrupted *sys.Interrupted
		reports = append(reports, f.snapshot(kind, landed, "", errors.As(s.Err(), &interrupted)))
		check(os.RemoveAll(f.dir))
	}
	return reports
}

func main() {
	defer func() {
		if p := recover(); p != nil {
			fmt.Fprintln(os.Stderr, p)
			os.Exit(2)
		}
	}()
	if len(os.Args) != 2 {
		panic("supply a case or observer-good/observer-bad")
	}
	var out []report
	switch os.Args[1] {
	case "observer-good":
		out = observerFixtures(false)
	case "observer-bad":
		out = observerFixtures(true)
	case "before landing", "after landing", "during restore", "owned":
		out = []report{run(os.Args[1])}
	default:
		panic("unknown case")
	}
	check(json.NewEncoder(os.Stdout).Encode(out))
}
