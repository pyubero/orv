package main

import (
	"strings"
	"testing"
)

// A changed answer lists what was finished under the old one, and nothing else.
func TestRecheck(t *testing.T) {
	p, _ := newRepo(t)
	p.ok("o", "new", "Save recipes")
	p.ok("o", "new", "Search recipes", "--after", "1")
	p.ok("o", "new", "Search faster", "--after", "2")
	p.ok("o", "new", "Unrelated")
	p.ok("o", "new", "Still open", "--after", "1")
	p.ok("o", "new", "Closed too early", "--after", "1")
	p.ok("o", "close", "6")
	p.ok("a", "ask", "Which format?", "--issue", "1", "--option", "JSON", "--option", "SQLite: "+strings.Repeat("fast ", 20))
	gitIn(t, p.dir, "commit", "-q", "--allow-empty", "--date", "2020-01-01T00:00:00Z", "-m", "Older\n\nRefs: orv-1")
	if out := p.ok("o", "answer", "q-1", "1"); strings.Contains(out, "Finished before") {
		t.Errorf("a first answer changes nothing: %s", out)
	}
	commit(t, p.dir, "Write JSON\n\nRefs: orv-1")
	commit(t, p.dir, "Something else\n\nRefs: orv-4")
	for _, id := range []string{"1", "2", "3", "4"} {
		p.ok("a", "close", id)
	}
	p.refused("no finished issue may have relied", "o", "recheck", "q-1")
	if out := p.ok("o", "answer", "q-1", "1"); strings.Contains(out, "Finished before") {
		t.Errorf("the same answer again changes nothing: %s", out)
	}

	out := p.ok("o", "answer", "q-1", "2", "--note", "One file")
	_, list, _ := strings.Cut(out, "Finished before the answer changed from \"JSON\", so it may not fit any more\n")
	lines := strings.Split(list, "\n")
	if len(lines) != 6 || lines[0] != "  orv-1  Save recipes" || !strings.HasSuffix(lines[1], "  Write JSON") ||
		lines[2] != "  orv-2  Search recipes" || lines[3] != "  orv-3  Search faster" || !strings.HasSuffix(lines[4], "orv recheck q-1") {
		t.Errorf("answer: %s", out)
	}
	if out := p.ok("o", "show", "q-1"); !strings.Contains(out, list) {
		t.Errorf("show: %s", out)
	}
	address := p.serve()
	if _, _, body := fetch(t, "GET", address+"/questions/q-1", ""); !strings.Contains(body, "May have relied on the old answer") ||
		!strings.Contains(body, "Write JSON") || strings.Contains(body, "Unrelated") {
		t.Errorf("the page lacks the list:\n%s", body)
	}

	p.saves(address, "/questions/q-1/recheck", "/issues/orv-7", form())
	out = p.ok("a", "show", "7")
	for _, want := range []string{
		`orv-7  Check the work done before q-1 changed to "SQLite"`, "Which format?\nBefore: JSON\nNow: SQLite: " + strings.TrimSpace(strings.Repeat("fast ", 20)) + "\nOne file\n",
		"- orv-1  Save recipes\n  - ", "Write JSON\n- orv-2  Search recipes\n- orv-3  Search faster\n",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("the new issue lacks %q:\n%s", want, out)
		}
	}
	p.refused("orv-7 is there to check this already", "o", "recheck", "q-1")
	p.rejects(address, "/questions/q-1/recheck", "orv-7 is there to check this already", form())
	if out := p.ok("o", "show", "q-1"); !strings.Contains(out, "orv-7 is there to check this\n") {
		t.Errorf("show: %s", out)
	}
	if out := p.ok("o", "show", "1"); !strings.Contains(out, "(closed)") {
		t.Errorf("orv-1 should stay closed: %s", out)
	}
}

// An assumption that the owner changes counts like an answer; keeping it doesn't.
func TestRecheckAssumption(t *testing.T) {
	p := newProject(t)
	p.ok("o", "new", "Whole")
	p.ok("o", "new", "Part", "--parent", "1")
	for _, choice := range []string{"1", "2"} {
		p.ok("a", "assume", "Which units?", "--issue", "2", "--option", "Metric", "--option", "US", "--choose", choice, "--why", "W")
	}
	p.ok("a", "close", "2")
	p.ok("a", "close", "1")
	if out := p.ok("o", "keep", "q-1"); strings.Contains(out, "Finished before") {
		t.Errorf("kept: %s", out)
	}
	if out := p.ok("o", "answer", "q-2", "1"); !strings.Contains(out, "changed from \"US\"") || !strings.Contains(out, "\n  orv-1  Whole\n  orv-2  Part\n") {
		t.Errorf("changed: %s", out)
	}
}
