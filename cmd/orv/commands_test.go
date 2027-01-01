package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"
)

type project struct {
	t   *testing.T
	dir string
}

func newProject(t *testing.T) project {
	t.Parallel()
	p := project{t, t.TempDir()}
	p.ok("owner", "init", "Demo")
	return p
}

func (p project) run(agent string, args ...string) (string, error) {
	cmd := exec.Command(os.Args[0], args...)
	cmd.Dir = p.dir
	cmd.Env = append(os.Environ(), "ORV_TEST_MAIN=1", "ORV_AGENT="+agent, noRaceSleep)
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func (p project) ok(agent string, args ...string) string {
	p.t.Helper()
	out, err := p.run(agent, args...)
	if err != nil {
		p.t.Fatalf("orv %q: %v\n%s", args, err, out)
	}
	return out
}

// refused checks that a command fails, says why, and saves nothing.
func (p project) refused(why, agent string, args ...string) {
	p.t.Helper()
	path := filepath.Join(p.dir, stateDir, logName)
	before, _ := os.ReadFile(path)
	out, err := p.run(agent, args...)
	if err == nil || !strings.Contains(out, why) {
		p.t.Errorf("orv %q: got %v %q, want a refusal with %q", args, err, out, why)
	}
	if after, _ := os.ReadFile(path); string(before) != string(after) {
		p.t.Errorf("orv %q was refused but changed the log", args)
	}
}

func (p project) want(want, agent string, args ...string) {
	p.t.Helper()
	if out := p.ok(agent, args...); out != want {
		p.t.Errorf("orv %q:\n got %q\nwant %q", args, out, want)
	}
}

func TestReadmeExample(t *testing.T) {
	p := newProject(t)
	p.want("Note: created milestone v0.1\norv-1  Store user accounts  [backend]\n",
		"owner", "new", "Store user accounts", "--label", "backend", "--milestone", "v0.1")
	p.want("orv-2  Login screen  [frontend]  (blocked by orv-1)\n",
		"owner", "new", "Login screen", "--label", "frontend", "--milestone", "v0.1", "--after", "orv-1")
	p.want("orv-1  Store user accounts\n", "developer", "next", "--start")
	p.want("orv-1  Store user accounts  [backend]  (closed)\nNow ready: orv-2  Login screen  [frontend]\n"+
		"Note: this project's proactiveness is medium: go on with `orv next --start`, without asking, until no issue is ready\n",
		"developer", "close", "orv-1", "--note", "Added the table")
	p.want("v0.1  1 of 2 issues closed\n", "owner", "milestone")
	if out := p.ok("owner", "show", "orv-1"); !strings.Contains(out, "developer  closed orv-1: Added the table") {
		t.Errorf("show: %s", out)
	}
	if out := p.ok("owner"); !strings.Contains(out, "Demo: 1 of 2 issues closed") {
		t.Errorf("status: %s", out)
	}
}

func TestTwentyAgentsClaimDifferentIssues(t *testing.T) {
	p := newProject(t)
	for range 20 {
		p.ok("owner", "new", "Work")
	}
	var wg sync.WaitGroup
	outs := make([]string, 20)
	for i := range outs {
		wg.Go(func() {
			out, err := p.run("agent", "next", "--start")
			if err != nil {
				t.Errorf("%v: %s", err, out)
			}
			outs[i] = out
		})
	}
	wg.Wait()
	seen := map[string]bool{}
	for _, out := range outs {
		if seen[out] {
			t.Errorf("claimed twice: %s", out)
		}
		seen[out] = true
	}
	p.refused("no issue is ready", "agent", "next", "--start")
}

func TestClaims(t *testing.T) {
	p := newProject(t)
	p.ok("owner", "new", "Work")
	p.ok("a", "start", "1")
	before := p.ok("a", "log")
	p.ok("a", "start", "orv-1") // repeating it is harmless
	if after := p.ok("a", "log"); after != before {
		t.Error("starting it again added to the log")
	}
	p.refused("worked on by a", "b", "start", "1")
	p.want("orv-1  Work  (in progress: b)\n", "b", "start", "1", "--take")
	p.ok("b", "close", "1")
	p.refused("closed already", "b", "close", "1")
	p.refused("reopen it first", "b", "start", "1")
	p.want("orv-1  Work\n", "b", "reopen", "1")
	p.refused("open already", "b", "reopen", "1")
	p.ok("", "start", "1")
	p.refused("worked on by unknown-agent", "", "start", "1")
}

func TestBlocking(t *testing.T) {
	p := newProject(t)
	p.ok("o", "new", "First")
	p.ok("o", "new", "Second", "--after", "1")
	p.want("orv-2  Second  (blocked by orv-1)\n", "o", "list", "--status", "blocked")
	p.want("orv-1  First\n", "o", "list", "--status", "ready")
	p.ok("o", "close", "1")
	p.want("orv-2  Second\n", "o", "next")
	p.ok("o", "reopen", "1")
	p.want("orv-2  Second  (blocked by orv-1)\n", "o", "list", "--status", "blocked")
	p.want("orv-2  Second\n", "o", "edit", "2", "--not-after", "1")
	p.want("orv-1  First\norv-2  Second\n", "o", "list") // saved, not only shown
}

func TestLoops(t *testing.T) {
	p := newProject(t)
	p.ok("o", "new", "One")
	p.ok("o", "new", "Two", "--after", "1")
	p.ok("o", "new", "Three", "--after", "2")
	p.refused("forever", "o", "edit", "1", "--after", "3")
	p.refused("forever", "o", "edit", "1", "--after", "1")
	p.refused("forever", "o", "edit", "1", "--parent", "1")
	p.ok("o", "new", "Child", "--parent", "3")
	p.refused("forever", "o", "edit", "3", "--parent", "4")
	p.refused("forever", "o", "edit", "4", "--after", "3") // waiting for its own parent
}

func TestParentsAndMilestones(t *testing.T) {
	p := newProject(t)
	p.ok("o", "new", "Parent", "--milestone", "m")
	p.ok("o", "new", "Child", "--parent", "1")
	p.refused("open sub-issues: orv-2", "o", "close", "1")
	p.refused("with orv-1 still open; close the issue first", "o", "milestone", "close", "m")
	p.ok("o", "close", "2")
	p.ok("o", "close", "1")
	p.refused("or reopen orv-1", "o", "reopen", "2")
	p.refused("or reopen orv-1", "o", "new", "Late", "--parent", "1")
	p.ok("o", "milestone", "close", "m")
	p.refused("closed already", "o", "milestone", "close", "m")
	p.refused("or reopen the milestone", "o", "reopen", "1")
	p.refused("or reopen the milestone", "o", "new", "Late", "--milestone", "m")
	p.ok("o", "milestone", "reopen", "m")
	p.ok("o", "reopen", "1")
	p.refused("already a milestone", "o", "milestone", "new", "m")
	p.refused("no milestone", "o", "milestone", "close", "typo")
}

func TestInputs(t *testing.T) {
	p := newProject(t)
	p.want("orv-1  --odd title\n", "o", "new", "--", "--odd title")
	p.refused("quotes", "o", "new", "two", "words")
	p.refused("can't be empty", "o", "new", " ")
	p.refused("single line", "o", "new", "a\nb")
	p.refused("single line", "bad\x1b[2Jname", "new", "a")
	p.refused("no issue orv-9", "o", "show", "9")
	p.refused("no issue orv-9", "o", "note", "9", "text")
	p.refused("no issue orv-9", "o", "new", "a", "--after", "9")
	p.refused("no issue orv-9", "o", "edit", "1", "--parent", "9")
	p.refused("not an issue", "o", "start", "orv-x")
	p.refused("nothing to change", "o", "edit", "1")
	p.refused("unknown status", "o", "list", "--status", "done")
	p.refused("not defined", "o", "list", "--nope")
	p.refused("unknown command", "o", "nope")
	p.refused("put -- before it", "o", "note", "1", "- a list")
	p.refused("put -- before it", "o", "note", "1", "--- a line")
	p.refused("put -- before it", "o", "new", "--- a line")
	if out, _ := p.run("o", "new", "x", "--parent", "a b"); strings.Contains(out, "put --") {
		t.Errorf("a wrong value isn't text that looks like a flag: %s", out)
	}
	p.ok("o", "note", "1", "--", "- a list")
	p.refused("can't contain a comma", "o", "edit", "1", "--label", "a, b")

	p.ok("o", "note", "1", "before\x1b[2Jafter")
	if out := p.ok("o", "show", "1"); strings.Contains(out, "\x1b") || !strings.Contains(out, "before[2Jafter") {
		t.Errorf("control characters reached the terminal: %q", out)
	}
	p.want("Note: created milestone m\norv-1  New  [a, b]\n",
		"o", "edit", "1", "--title", "New", "--label", "b", "--label", "a", "--milestone", "m")
	p.want("orv-1  New  [a]\n", "o", "edit", "1", "--unlabel", "b", "--milestone", "none")
	p.want("", "o", "list", "--milestone", "m")
	p.ok("o", "edit", "1", "--unlabel", "a")
	p.want("orv-1  New\n", "o", "list")
}

func TestHandEditedLog(t *testing.T) {
	p := newProject(t)
	path := filepath.Join(p.dir, stateDir, logName)
	good, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for bad, why := range map[string]string{
		`{"type":"issue.created","data":{"id":"orv-1","after":["orv-7"]}}`: "no issue orv-7",
		`{"type":"issue.created","data":{"id":"orv-3"}}`:                   "log line 2",
		`{"type":"issue.closed","data":{"id":"orv-1"}}`:                    "log line 2",
		`{"type":"issue.created","data":{"id":5}}`:                         "log line 2",
		`{"type":"future.thing"}`:                                          "newer version",
	} {
		if err := os.WriteFile(path, append(good[:len(good):len(good)], bad+"\n"...), 0o644); err != nil {
			t.Fatal(err)
		}
		p.refused(why, "o", "list")
		p.refused(why, "o", "new", "Work")
	}
}

func TestParentWaitsForSubIssues(t *testing.T) {
	p := newProject(t)
	p.ok("o", "new", "Parent")
	p.ok("o", "new", "Child", "--parent", "1")
	p.want("orv-1  Parent  (blocked by orv-2)\n", "o", "list", "--status", "blocked")
	p.want("orv-2  Child\n", "a", "next", "--start")
	p.refused("no issue is ready", "a", "next")
	if out := p.ok("a", "close", "2"); !strings.HasPrefix(out, "orv-2  Child  (closed)\nNow ready: orv-1  Parent\n") {
		t.Errorf("close: %s", out)
	}
	p.want("orv-1  Parent\n", "a", "next")
}

func TestReopenReleasesClaim(t *testing.T) {
	p := newProject(t)
	p.ok("o", "new", "Work")
	p.ok("a", "next", "--start")
	p.refused("no issue is ready", "b", "next")
	p.want("orv-1  Work\n", "o", "reopen", "1", "--note", "a stopped")
	p.want("orv-1  Work\n", "b", "next", "--start")
	p.want("orv-1  Work  (in progress: b)\n", "o", "list")
}

func TestJSON(t *testing.T) {
	p := newProject(t)
	for _, args := range [][]string{{"list"}, {"milestone"}} {
		p.want("[]\n", "o", append(args, "--json")...)
	}
	text := "a <b> \x1b[2J \u009b \"q\"\nsecond"
	p.ok("o", "new", "One", "--text", text, "--label", "x", "--milestone", "m")
	p.ok("o", "new", "Two", "--parent", "1")

	decode := func(v any, args ...string) string {
		t.Helper()
		out := p.ok("a", append(args, "--json")...)
		if err := json.Unmarshal([]byte(out), v); err != nil {
			t.Fatalf("orv %q: %v\n%s", args, err, out)
		}
		return out
	}
	var next issueView
	decode(&next, "next", "--start")
	if next.ID != 2 || next.Owner != "a" || next.Status != statusInProgress || next.Ready || next.Parent != 1 {
		t.Errorf("next: %+v", next)
	}
	var issues []issueView
	decode(&issues, "list")
	if len(issues) != 2 || issues[0].Text != text || len(issues[0].BlockedBy) != 1 || issues[0].Labels[0] != "x" {
		t.Errorf("list: %+v", issues)
	}
	var shown struct {
		issueView
		SubIssues []ID    `json:"sub_issues"`
		History   []Event `json:"history"`
	}
	out := decode(&shown, "show", "1")
	if shown.ID != 1 || len(shown.SubIssues) != 1 || shown.SubIssues[0] != 2 || len(shown.History) != 1 {
		t.Errorf("show: %s", out)
	}
	if strings.ContainsAny(out, "\x1b\u009b") || strings.Contains(out, "null") {
		t.Errorf("show has raw control characters or null: %q", out)
	}
	var events []Event
	decode(&events, "log")
	if len(events) != 4 || events[3].Type != "issue.started" || events[3].Actor != "a" {
		t.Errorf("log: %+v", events)
	}
	var milestones []milestoneView
	decode(&milestones, "milestone")
	if len(milestones) != 1 || milestones[0] != (milestoneView{Name: "m", Issues: 1}) {
		t.Errorf("milestone: %+v", milestones)
	}
	var status struct {
		Name       string      `json:"name"`
		InProgress []issueView `json:"in_progress"`
		Ready      []issueView `json:"ready"`
	}
	decode(&status)
	if status.Name != "Demo" || len(status.InProgress) != 1 || status.Ready == nil || len(status.Ready) != 0 {
		t.Errorf("status: %+v", status)
	}
}

func TestNextShowsAnswersAsJSON(t *testing.T) {
	p := newProject(t)
	p.ok("o", "new", "Work")
	askDatabase(p)
	p.ok("o", "answer", "q-1", "1")
	p.ok("o", "new", "More")
	for _, c := range []struct {
		args []string
		want int // questions
	}{{[]string{"next"}, 1}, {[]string{"next", "--start"}, 1}, {[]string{"next"}, 0}} {
		var next struct {
			ID        ID
			Questions []Question
		}
		out := p.ok("", append(c.args, "--json")...)
		if err := json.Unmarshal([]byte(out[strings.Index(out, "{"):]), &next); err != nil {
			t.Fatal(err)
		}
		if next.ID == 0 || next.Questions == nil || len(next.Questions) != c.want {
			t.Errorf("orv %q: %s", c.args, out)
		} else if c.want == 1 && next.Questions[0].Answer == nil {
			t.Errorf("orv %q lacks the answer: %s", c.args, out)
		}
	}
}

// The README, the list of features, `orv help` and the program must name the same commands.
func TestCommandListsAgree(t *testing.T) {
	readme, err := os.ReadFile("../../README.md")
	if err != nil {
		t.Fatal(err)
	}
	_, section, _ := strings.Cut(string(readme), "\n## Commands\n")
	section, _, _ = strings.Cut(section, "\n## ")
	list := func(text string) (lines []string) {
		for line := range strings.Lines(text) {
			if fields := strings.Fields(line); len(fields) > 0 && fields[0] == "orv" {
				lines = append(lines, strings.Join(fields, " "))
			}
		}
		return lines
	}
	help := list(usage)
	if got := list(section); !slices.Equal(got, help) {
		t.Errorf("README.md and orv help differ:\n%s\n\n%s", strings.Join(got, "\n"), strings.Join(help, "\n"))
	}
	features, err := os.ReadFile("../../docs/FEATURES.md")
	if err != nil {
		t.Fatal(err)
	}
	for name := range commands {
		if !strings.Contains(string(features), "`orv "+name+"`") {
			t.Errorf("docs/FEATURES.md lacks orv %s", name)
		}
	}
	if len(help) != len(commands)+1 { // and orv on its own
		t.Errorf("orv help lists %d commands, but there are %d", len(help)-1, len(commands))
	}
	for name := range commands {
		if !slices.ContainsFunc(help, func(line string) bool { return strings.HasPrefix(line, "orv "+name+" ") }) {
			t.Errorf("orv help lacks %s", name)
		}
	}
}

func TestVersion(t *testing.T) {
	p := project{t, t.TempDir()} // works without a project
	out := p.ok("a", "version")
	if !regexp.MustCompile(`^orv \S.*, built with ` + regexp.QuoteMeta(runtime.Version()) + ` for \w+/\w+\n$`).MatchString(out) {
		t.Errorf("version: %q", out)
	}
	p.refused("usage: orv version", "a", "version", "x")
}

// The dashboard words the history its own way, but what the terminal and
// reports print stays exactly like this.
func TestHistoryText(t *testing.T) {
	p := newProject(t)
	p.ok("o", "new", "First", "--text", "Long story")
	p.ok("o", "new", "Second", "--label", "b", "--label", "a", "--milestone", "v1", "--parent", "1")
	p.ok("o", "edit", "2", "--title", "Other", "--unlabel", "a", "--unlabel", "b", "--milestone", "none", "--parent", "none", "--after", "1")
	p.ok("a", "start", "1")
	p.ok("a", "note", "1", "One line\nand another")
	p.ok("a", "ask", "Which?", "--issue", "1")
	p.ok("a", "ask", "Whose?")
	p.ok("o", "answer", "q-1", "This", "--note", "Because\nof that")
	p.ok("a", "withdraw", "q-2", "--note", "Found\nout")
	p.ok("a", "close", "1", "--note", "Done\nand checked")
	p.ok("o", "reopen", "1")
	p.ok("o", "milestone", "close", "v1", "--tag", "v1.0")
	p.ok("o", "milestone", "reopen", "v1")
	p.ok("o", "hold", "1", "--why", "Not now")
	p.ok("o", "hold", "1", "--end")
	want := `owner  created project Demo
o  created orv-1: title "First", description
o  created orv-2: title "Second", labels [a, b], milestone "v1", parent orv-1
o  edited orv-2: title "Other", labels [], milestone "", parent none, waits for [orv-1]
a  started orv-1
a  noted orv-1: One line
      and another
a  asked q-1 on orv-1: Which?
a  asked q-2: Whose?
o  answered q-1: This
      Because
of that
a  withdrew q-2: Found
      out
a  closed orv-1: Done
      and checked
o  reopened orv-1
o  closed milestone v1
o  reopened milestone v1
o  put orv-1 on hold: Not now
o  ended the hold on orv-1
`
	date := regexp.MustCompile(`(?m)^\d{4}-\d\d-\d\d \d\d:\d\d  `)
	if got := date.ReplaceAllString(p.ok("o", "log"), ""); got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}
