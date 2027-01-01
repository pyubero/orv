package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

func TestReport(t *testing.T) {
	p, _ := newRepo(t)
	if out := p.ok("o", "report", "--detailed"); !strings.HasPrefix(out, "# Demo\n\n0 of 0 issues closed, as of ") {
		t.Errorf("empty project: %q", out)
	}
	p.ok("o", "new", "Store accounts", "--text", "- one\n<b>two</b>", "--milestone", "v0.1", "--label", "backend")
	p.ok("o", "new", "Login", "--after", "1")
	p.ok("o", "new", "Schema")
	p.ok("a", "close", "3", "--note", "In docs/schema.md\nSee there")
	p.ok("backend", "start", "1")
	askDatabase(p)
	p.ok("a", "ask", "Which *colour*?")
	commit(t, p.dir, "Add table\n\nRefs: orv-1, orv-2, orv-1")

	contains := func(out string, wants ...string) {
		t.Helper()
		for _, want := range wants {
			if !strings.Contains(out, want) {
				t.Errorf("no %q in:\n%s", want, out)
			}
		}
	}
	short := p.ok("o", "report")
	contains(short, "1 of 3 issues closed",
		"## Waiting for an answer\n\n- q-1  Which database should we use?  (backend, decision, blocks orv-1)\n- q-2  Which \\*colour\\*?",
		"## Closed in the last 7 days\n\n- **orv-3** Schema (not reviewed yet)\n  > In docs/schema.md  \n  > See there\n\n## In",
		"## In progress\n\n- **orv-1** Store accounts (in progress: backend, blocked by q-1)\n",
		"## Blocked\n\n- **orv-2** Login (blocked by orv-1)\n",
		"- **v0.1**: 0 of 1 issues closed\n")
	if strings.Contains(short, "Add table") {
		t.Error("the short report has details")
	}
	long := p.ok("o", "report", "--detailed")
	contains(long, "## orv-1 Store accounts\n\n- Status: in progress: backend, blocked by q-1\n- Labels: backend\n",
		"> \\- one  \n> \\<b\\>two\\</b\\>\n", "1. SQLite: no server to run (recommended by backend)", "Not answered yet",
		"# Other questions\n\n**q-2** Which \\*colour\\*?", "backend  asked q-1 on orv-1")
	if n := strings.Count(long, "Add table"); n != 2 {
		t.Errorf("the commit is listed %d times, want once under each of its 2 issues", n)
	}
	p.ok("o", "reopen", "3")
	if out := p.ok("o", "report"); strings.Contains(out, "Closed in the last") {
		t.Error("a reopened issue still counts as closed")
	}
}

func TestMarkdownIsEscaped(t *testing.T) {
	for in, want := range map[string]string{
		"# not a heading": `\# not a heading`, "1. not a list": `1\. not a list`, "+ no": `\+ no`,
		"a\n- b": "a\n\\- b", "v0.1 - fine #1": "v0.1 - fine #1", "[x](y) `c`": "\\[x\\](y) \\`c\\`", "&lt;": `\&lt;`,
	} {
		if got := md(in); got != want {
			t.Errorf("md(%q) = %q, want %q", in, got, want)
		}
	}
}

// The "Done when" of step 5.
func TestMoveBetweenClones(t *testing.T) {
	p, top := newRepo(t)
	p.ok("o", "new", "Store accounts", "--milestone", "v0.1", "--label", "x")
	p.ok("o", "new", "Login", "--after", "1")
	askDatabase(p)
	p.ok("o", "answer", "q-1", "1", "--note", "For now")
	p.ok("a", "start", "1")
	commit(t, p.dir, "Add table\n\nRefs: orv-1")
	file := filepath.Join(top, "demo.jsonl")
	p.want("Saved \"Demo\" to "+file+": 2 issues, 1 questions, 6 log entries\n", "o", "export", file)

	gitIn(t, top, "clone", "-q", "main", "copy")
	copied := project{t, filepath.Join(top, "copy")}
	if out, err := copied.run("o", "list"); err == nil {
		t.Fatalf("the clone already has a project: %s", out)
	}
	copied.ok("o", "import", file)
	for _, args := range [][]string{
		{"list", "--all", "--json"}, {"questions", "--json"}, {"log", "--json"}, {"milestone"}, {"show", "1"},
	} {
		if there, here := copied.ok("o", args...), p.ok("o", args...); there != here {
			t.Errorf("orv %q differs:\n%s\n%s", args, there, here)
		}
	}
	if out := gitIn(t, copied.dir, "status", "--short"); out != "" {
		t.Errorf("import shows up in git status: %s", out)
	}
	copied.ok("o", "new", "Still works")
	copied.refused("already an orv project", "o", "import", file)
	before, _ := os.ReadFile(file)
	p.refused("already exists", "o", "export", file)
	if after, _ := os.ReadFile(file); string(before) != string(after) {
		t.Error("a refused export changed the file")
	}
}

// FAT and exFAT, so most USB sticks, have no hard links. Not parallel, because
// it replaces the link function of this process.
func TestWithoutHardLinks(t *testing.T) {
	link = func(from, to string) error { return &os.LinkError{Op: "link", Old: from, New: to, Err: syscall.EPERM} }
	defer func() { link = os.Link }()
	dir := t.TempDir()
	path := filepath.Join(dir, "demo.jsonl")
	if err := writeNew(path, []byte("one")); err != nil {
		t.Fatal(err)
	}
	if err := writeNew(path, []byte("two")); err == nil || !strings.Contains(err.Error(), "already exists") {
		t.Errorf("an existing file: %v", err)
	}
	if got, _ := os.ReadFile(path); string(got) != "one" {
		t.Errorf("the file holds %q", got)
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 1 {
		t.Errorf("something was left behind: %v", entries)
	}
}

func TestPrivateFilesStayPrivate(t *testing.T) {
	p := newProject(t)
	q := project{t, t.TempDir()}
	file := filepath.Join(p.dir, "demo.jsonl")
	for _, step := range []struct {
		dir, command, creates string
	}{{p.dir, "export", file}, {q.dir, "import", filepath.Join(q.dir, stateDir, logName)}} {
		cmd := exec.Command("sh", "-c", `umask 077; exec "$0" "$@"`, os.Args[0], step.command, file)
		cmd.Dir = step.dir
		cmd.Env = append(os.Environ(), "ORV_TEST_MAIN=1", "ORV_AGENT=o", noRaceSleep)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%s: %v %s", step.command, err, out)
		}
		info, err := os.Stat(step.creates)
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode().Perm() != 0o600 {
			t.Errorf("%s made a file with mode %v", step.command, info.Mode())
		}
	}
}

func TestBadImports(t *testing.T) {
	p := newProject(t)
	p.ok("o", "new", "Work")
	file := filepath.Join(p.dir, "good.jsonl")
	p.ok("o", "export", file)
	good, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	first := strings.SplitAfter(string(good), "\n")[0]
	for name, c := range map[string]struct{ content, why string }{
		"empty":     {"", "doesn't hold an orv project"},
		"cut":       {string(good[:len(good)-5]), "cut short"},
		"other":     {`{"type":"issue.noted"}` + "\n", "doesn't hold an orv project"},
		"not json":  {"hello\n", "damaged at line 1"},
		"bad issue": {first + `{"type":"issue.closed","data":{"id":"orv-4"}}` + "\n", "no issue orv-4"},
	} {
		q := project{t, t.TempDir()}
		bad := filepath.Join(q.dir, "bad.jsonl")
		if err := os.WriteFile(bad, []byte(c.content), 0o644); err != nil {
			t.Fatal(err)
		}
		if out, err := q.run("o", "import", "bad.jsonl"); err == nil || !strings.Contains(out, c.why) {
			t.Errorf("%s: %v %s", name, err, out)
		}
		if _, err := os.Stat(filepath.Join(q.dir, stateDir)); err == nil {
			t.Errorf("%s: a refused import left a folder behind", name)
		}
	}
	entries, err := os.ReadDir(p.dir)
	if err != nil || len(entries) != 2 {
		t.Errorf("export left something behind: %v %v", entries, err)
	}
}
