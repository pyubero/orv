package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// gitIn runs git without the settings of whoever runs the tests.
func gitIn(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_SYSTEM=/dev/null",
		"GIT_AUTHOR_NAME=T", "GIT_AUTHOR_EMAIL=t@example.com", "GIT_COMMITTER_NAME=T", "GIT_COMMITTER_EMAIL=t@example.com")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %q: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func commit(t *testing.T, dir, message string) {
	t.Helper()
	gitIn(t, dir, "commit", "-q", "--allow-empty", "-m", message)
}

// newRepo makes a project in dir/main and leaves room for worktrees beside it.
func newRepo(t *testing.T) (project, string) {
	t.Parallel()
	top := t.TempDir()
	p := project{t, filepath.Join(top, "main")}
	gitIn(t, top, "init", "-q", "-b", "main", "main")
	p.ok("owner", "init", "Demo")
	return p, top
}

func (p project) commits(id string) string {
	p.t.Helper()
	var shown struct{ Commits []Commit }
	if err := json.Unmarshal([]byte(p.ok("o", "show", id, "--json")), &shown); err != nil {
		p.t.Fatal(err)
	}
	var subjects []string
	for _, c := range shown.Commits {
		subjects = append(subjects, c.Subject)
	}
	return strings.Join(subjects, "|")
}

// The "Done when" of step 3.
func TestCommitsFromWorktreesSurviveRebase(t *testing.T) {
	p, top := newRepo(t)
	p.ok("o", "new", "Work")
	if got := p.commits("1"); got != "" { // a repository without commits
		t.Errorf("got %q", got)
	}
	commit(t, p.dir, "Base")
	gitIn(t, p.dir, "worktree", "add", "-q", "-b", "a", "../a")
	gitIn(t, p.dir, "worktree", "add", "-q", "--detach", "../b")
	a, b := project{t, filepath.Join(top, "a")}, project{t, filepath.Join(top, "b")}
	commit(t, a.dir, "From a\n\nRefs: orv-1")
	commit(t, b.dir, "From b\n\nRefs: orv-1")
	gitIn(t, p.dir, "update-ref", "refs/remotes/origin/a", "a") // as if pushed
	gitIn(t, p.dir, "tag", "old", "a")
	commit(t, p.dir, "Main moves on")
	gitIn(t, a.dir, "rebase", "-q", "--force-rebase", "main")
	if gitIn(t, p.dir, "rev-parse", "a") == gitIn(t, p.dir, "rev-parse", "old") {
		t.Fatal("the rebase did nothing")
	}
	for _, from := range []project{p, a, b} {
		got := from.commits("1")
		if got != "From a|From b" && got != "From b|From a" {
			t.Errorf("in %s: got %q", from.dir, got)
		}
	}
	if out := a.ok("o", "show", "1"); !strings.Contains(out, "Commits found in Git\n") {
		t.Errorf("show: %s", out)
	}
}

func TestWhichCommitsCount(t *testing.T) {
	p, _ := newRepo(t)
	for range 12 {
		p.ok("o", "new", "Work")
	}
	commit(t, p.dir, "signed\n\nRefs: orv-1\n\nCo-Authored-By: X <x@example.com>")
	commit(t, p.dir, "two\n\nrefs: ORV-2, orv-1")
	commit(t, p.dir, "twelve\n\nRefs: orv-12")
	commit(t, p.dir, "prose about orv-1 only")
	if got := p.commits("1"); got != "two|signed" {
		t.Errorf("orv-1: got %q", got)
	}
	if got := p.commits("2"); got != "two" {
		t.Errorf("orv-2: got %q", got)
	}
	if got := p.commits("12"); got != "twelve" {
		t.Errorf("orv-12: got %q", got)
	}
}

func TestWorktreesShareOneProject(t *testing.T) {
	p, top := newRepo(t)
	commit(t, p.dir, "Base")
	inside := project{t, filepath.Join(p.dir, "trees", "in")}
	outside := project{t, filepath.Join(top, "out")}
	gitIn(t, p.dir, "worktree", "add", "-q", "--detach", inside.dir)
	gitIn(t, p.dir, "worktree", "add", "-q", "--detach", outside.dir)
	deep := project{t, filepath.Join(outside.dir, "a", "b")}
	if err := os.MkdirAll(deep.dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for i, from := range []project{inside, outside, deep} {
		from.ok("a", "new", "Work")
		if n := strings.Count(p.ok("o", "list"), "Work"); n != i+1 {
			t.Errorf("after adding from %s the main checkout has %d issues", from.dir, n)
		}
	}
	for _, from := range []project{inside, outside} {
		if out, err := from.run("a", "init"); err == nil || !strings.Contains(out, "already shares the project") {
			t.Errorf("init in a worktree: %v %s", err, out)
		}
	}
	if out := outside.ok("a", "next", "--start"); !strings.Contains(out, "`Refs: orv-1`") {
		t.Errorf("next: %s", out)
	}

	if err := os.RemoveAll(filepath.Join(p.dir, stateDir)); err != nil {
		t.Fatal(err)
	}
	if out, err := outside.run("a", "init"); err == nil || !strings.Contains(out, "run `orv init` in "+p.dir) {
		t.Errorf("init in a worktree without a project: %v %s", err, out)
	}
}

// A bare repository has no main checkout to keep a project in.
func TestBareRepository(t *testing.T) {
	p, top := newRepo(t)
	commit(t, p.dir, "Base")
	gitIn(t, top, "clone", "-q", "--bare", "main", "app.git")
	x, y := project{t, filepath.Join(top, "x")}, project{t, filepath.Join(top, "y")}
	gitIn(t, top, "-C", "app.git", "worktree", "add", "-q", "-b", "x", x.dir)
	gitIn(t, top, "-C", "app.git", "worktree", "add", "-q", "-b", "y", y.dir)
	if out := x.ok("o", "init", "X"); !strings.Contains(out, "other worktrees") {
		t.Errorf("init doesn't say who can't see the project: %s", out)
	}
	x.ok("o", "new", "Work")
	commit(t, y.dir, "From y\n\nRefs: orv-1")
	if got := x.commits("1"); got != "From y" {
		t.Errorf("commits: got %q", got)
	}
	if out, err := y.run("o", "list"); err == nil || !strings.Contains(out, "no orv project") {
		t.Errorf("another worktree: %v %s", err, out)
	}
	project{t, top}.ok("o", "init", "Shared")
	if out := y.ok("o"); !strings.HasPrefix(out, "Shared: ") {
		t.Errorf("a project in the folder above isn't found: %s", out)
	}
}

func TestMilestoneTag(t *testing.T) {
	p, _ := newRepo(t)
	commit(t, p.dir, "Base")
	gitIn(t, p.dir, "tag", "v1.0")
	p.ok("o", "milestone", "new", "one")
	p.refused("only goes with", "o", "milestone", "reopen", "one", "--tag", "v1.0")
	p.want("Milestone one closed\n", "o", "milestone", "close", "one", "--tag", "v1.0")
	p.want("one  0 of 0 issues closed  (closed, shipped as v1.0)\n", "o", "milestone")
	p.want("Note: Git has no tag v2.0 yet\nMilestone one closed\n", "o", "milestone", "close", "one", "--tag", "v2.0")
	p.ok("o", "milestone", "reopen", "one")
	p.want("one  0 of 0 issues closed\n", "o", "milestone")
}

func TestWithoutGit(t *testing.T) {
	p := newProject(t)
	p.ok("o", "new", "Work")
	p.want("orv-1  Work\n", "a", "next", "--start")
	if out := p.ok("o", "show", "1"); strings.Contains(out, "Commits") || strings.Contains(out, "Note") {
		t.Errorf("show: %s", out)
	}
}
