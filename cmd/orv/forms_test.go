package main

import (
	"bufio"
	"context"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// submit sends a form as a browser would and returns the status, where it
// redirects to and the page.
func submit(t *testing.T, address, path string, form url.Values, headers ...string) (int, string, string) {
	t.Helper()
	req, err := http.NewRequest("POST", address+path, strings.NewReader(form.Encode()))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Sec-Fetch-Site", "same-origin")
	for i := 0; i < len(headers); i += 2 {
		req.Header.Set(headers[i], headers[i+1])
	}
	res, err := http.DefaultTransport.RoundTrip(req) // doesn't follow redirects
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	return res.StatusCode, res.Header.Get("Location"), string(body)
}

// form builds form values from names and values in turn.
func form(pairs ...string) url.Values {
	values := url.Values{}
	for i := 0; i < len(pairs); i += 2 {
		values.Set(pairs[i], pairs[i+1])
	}
	return values
}

func (p project) saves(address, path, next string, values url.Values) {
	p.t.Helper()
	if status, to, body := submit(p.t, address, path, values); status != 303 || to != next {
		p.t.Errorf("POST %s: status %d to %q, want %q\n%s", path, status, to, next, body)
	}
}

func (p project) rejects(address, path, why string, values url.Values) string {
	p.t.Helper()
	log := filepath.Join(p.dir, stateDir, logName)
	before, _ := os.ReadFile(log)
	status, _, body := submit(p.t, address, path, values)
	if status != 422 || !strings.Contains(body, "Not saved: ") || !strings.Contains(body, why) {
		p.t.Errorf("POST %s: status %d, want a refusal with %q\n%s", path, status, why, body)
	}
	if after, _ := os.ReadFile(log); string(before) != string(after) {
		p.t.Errorf("POST %s was refused but changed the log", path)
	}
	return body
}

func TestIssueForms(t *testing.T) {
	p := newProject(t)
	address := p.serve()
	p.saves(address, "/issues", "/issues/orv-1", form("title", "First", "text", "one\r\ntwo", "labels", "b, a,", "milestone", "m"))
	p.saves(address, "/issues", "/issues/orv-2", form("title", "Second", "after", "orv-1"))
	p.want("orv-1  First  [a, b]\norv-2  Second  (blocked by orv-1)\n", "o", "list")
	if out := p.ok("o", "show", "1"); !strings.Contains(out, "one\ntwo\n") {
		t.Errorf("text: %q", out)
	}
	if out := p.ok("o", "log"); !strings.Contains(out, ownerName()+"  created orv-1") {
		t.Errorf("not saved under the owner's name: %s", out)
	}
	body := p.rejects(address, "/issues", "can&#39;t be empty", form("title", " ", "text", "keep me"))
	if !strings.Contains(body, "keep me") {
		t.Error("what was typed is gone")
	}
	p.rejects(address, "/issues", "no issue orv-9", form("title", "x", "after", "9"))

	p.saves(address, "/issues/orv-1/note", "/issues/orv-1", form("note", "Halfway"))
	p.rejects(address, "/issues/orv-1/note", "can&#39;t be empty", form("note", ""))
	p.ok("a", "start", "1")
	p.rejects(address, "/issues/orv-1/reopen", "claimed by a now", form("note", "I saw it closed"))
	p.ok("b", "start", "1", "--take")
	p.rejects(address, "/issues/orv-1/reopen", "claimed by b now", form("note", "a stopped", "release", "a"))
	if _, _, body := fetch(t, "GET", address+"/issues/orv-1", ""); !strings.Contains(body, `name="release" value="b"`) {
		t.Error("the release button doesn't say whose claim it means")
	}
	p.saves(address, "/issues/orv-1/reopen", "/issues/orv-1", form("note", "b stopped", "release", "b"))
	p.want("orv-1  First  [a, b]\n", "o", "next")
	p.saves(address, "/issues/orv-1/close", "/issues/orv-1", form("note", "Done"))
	p.rejects(address, "/issues/orv-1/close", "closed already", form("note", "Again"))
	p.rejects(address, "/issues/orv-1/reopen", "it is closed now", form("release", "b"))
	p.want("orv-2  Second\n", "o", "next")
	p.saves(address, "/issues/orv-1/reopen", "/issues/orv-1", form("note", "Not done"))
	p.saves(address, "/issues/orv-1/close", "/issues/orv-1", form())
	if status, _, _ := submit(t, address, "/issues/orv-9/note", form("note", "x")); status != 404 {
		t.Errorf("a missing issue gave status %d", status)
	}
	for _, path := range []string{"/issues/orv-1/close", "/milestones/closed"} { // reloading a refused form
		if status, _, _ := fetch(t, "GET", address+path, ""); status != 200 {
			t.Errorf("GET %s: status %d", path, status)
		}
	}
}

func TestEditKeepsOtherChanges(t *testing.T) {
	p := newProject(t)
	p.ok("o", "new", "Title", "--text", "old\r\ntext", "--label", "x", "--milestone", "m")
	p.ok("o", "new", "Other")
	address := p.serve()
	shown := func(changes ...string) url.Values {
		values := form("title", "Title", "was_title", "Title", "text", "old\r\ntext", "was_text", "old\r\ntext",
			"labels", "x", "was_labels", "x", "milestone", "m", "was_milestone", "m",
			"parent", "", "was_parent", "", "after", "", "was_after", "")
		for i := 0; i < len(changes); i += 2 {
			values.Set(changes[i], changes[i+1])
		}
		return values
	}
	log := p.ok("o", "log")
	p.saves(address, "/issues/orv-1/edit", "/issues/orv-1", shown())
	if p.ok("o", "log") != log {
		t.Error("saving without changes added to the log")
	}

	// An agent changes the title and labels while the form is open.
	p.ok("a", "edit", "1", "--title", "Agent's title", "--label", "y")
	p.saves(address, "/issues/orv-1/edit", "/issues/orv-1", shown("text", "new text", "after", "2"))
	p.want("orv-1  Agent's title  [x, y]  (blocked by orv-2)\n", "o", "list", "--label", "x")

	body := p.rejects(address, "/issues/orv-1/edit", "changed while you were editing", shown("title", "Mine", "was_text", "new text", "text", "new text"))
	if !strings.Contains(body, `name="title" required value="Mine"`) || !strings.Contains(body, `name="was_title" value="Agent&#39;s title"`) {
		t.Errorf("saving again wouldn't work:\n%s", body)
	}
	if !strings.Contains(body, `name="labels" value="x, y"`) {
		t.Error("an untouched field shows an outdated value")
	}
	p.saves(address, "/issues/orv-1/edit", "/issues/orv-1", form("title", "Mine", "was_title", "Agent's title", "labels", "", "was_labels", "x, y",
		"milestone", "", "was_milestone", "m", "after", "", "was_after", "orv-2"))
	p.want("orv-1  Mine\norv-2  Other\n", "o", "list")
	p.rejects(address, "/issues/orv-1/edit", "forever", form("parent", "orv-1", "was_parent", ""))

	// Saving again replaces every field in the form, so all of them are named,
	// even if another field is refused as well.
	p.ok("a", "edit", "1", "--title", "Theirs", "--label", "z")
	both := form("title", "Ours", "was_title", "Mine", "labels", "w", "was_labels", "")
	p.rejects(address, "/issues/orv-1/edit", "title (now &#34;Theirs&#34;), labels (now &#34;z&#34;)", both)
	p.rejects(address, "/issues/orv-1/edit", "labels (now &#34;z&#34;)", form("title", "", "was_title", "Theirs", "labels", "w", "was_labels", ""))
}

func TestQuestionAndMilestoneForms(t *testing.T) {
	p := newProject(t)
	p.ok("o", "new", "Work", "--milestone", "m")
	askDatabase(p)
	address := p.serve()
	if _, _, body := fetch(t, "GET", address+"/questions/q-1", ""); !strings.Contains(body, "None of these") || strings.Contains(body, `<input name="note" value`) {
		t.Errorf("the form should have a way to take back a pick, and one text box:\n%s", body)
	}
	p.rejects(address, "/questions/q-1", "can&#39;t be empty", form("choice", "", "answer", " "))
	const option = "PostgreSQL: better for many writers"
	for _, c := range []struct {
		sent         url.Values
		answer, note string
	}{
		{form("choice", "2", "answer", ""), option, ""},
		{form("choice", "2", "answer", "Only\r\nfor now"), option, "Only\n  for now"},
		{form("choice", "", "answer", "Neither"), "Neither", ""},
		{form("answer", "Still neither"), "Still neither", ""},
		// From a page that was open since before there was one text box.
		{form("choice", "2", "answer", "", "note", "For now"), option, "For now"},
		{form("choice", "2", "answer", "Mine", "note", "For now"), option, "Mine\n  For now"},
		{form("answer", "Neither", "note", "For now"), "Neither", "For now"},
	} {
		p.saves(address, "/questions/q-1", "/questions/q-1", c.sent)
		want := "q-1  Which database should we use?  (backend, decision, on orv-1)\n  Answer: " + c.answer + "  (by " + ownerName() + ")\n"
		if c.note != "" {
			want += "  Note: " + c.note + "\n"
		}
		p.want(want, "a", "wait", "q-1")
	}
	if body := p.rejects(address, "/questions/q-1", "can&#39;t be empty", form("answer", "", "note", "typed before")); !strings.Contains(body, "typed before") {
		t.Error("the note from an older page is gone")
	}
	if _, _, body := fetch(t, "GET", address+"/questions/q-1", ""); !strings.Contains(body, "Neither") {
		t.Error("the new answer doesn't show")
	}
	p.ok("a", "ask", "What colour?")
	if _, _, body := fetch(t, "GET", address+"/questions/q-2", ""); strings.Contains(body, "None of these") {
		t.Error("a question without options offers none of them")
	}

	p.ok("a", "ask", "How many?", "--option", "2", "--option", "3")
	for _, c := range []struct{ field, value, want string }{
		{"answer", "2", "2"}, {"answer", "1", "1"}, {"choice", "2", "3"}, // the page doesn't number the options
	} {
		p.saves(address, "/questions/q-3", "/questions/q-3", form(c.field, c.value))
		if out := p.ok("a", "show", "q-3"); !strings.Contains(out, "Answer: "+c.want+"  (by") {
			t.Errorf("%s %s gave %s", c.field, c.value, out)
		}
	}
	p.rejects(address, "/questions/q-3", "options 1 to 2", form("choice", "9"))

	p.rejects(address, "/milestones/closed", "with orv-1 still open", form("name", "m"))
	p.ok("o", "close", "1")
	p.saves(address, "/milestones/closed", "/milestones", form("name", "m", "tag", "v1"))
	p.saves(address, "/milestones/reopened", "/milestones", form("name", "m"))
	p.saves(address, "/milestones/created", "/milestones", form("name", "n"))
	p.rejects(address, "/milestones/created", "already a milestone", form("name", "n"))
	p.want("m  1 of 1 issues closed\nn  0 of 0 issues closed\n", "o", "milestone")
}

func TestWithdrawForm(t *testing.T) {
	p := newProject(t)
	p.ok("o", "new", "Work")
	askDatabase(p)
	address := p.serve()
	p.saves(address, "/questions/q-1/withdraw", "/questions/q-1", form("note", "Not needed"))
	p.want("q-1  Which database should we use?  (backend, decision, on orv-1)\n"+
		"  Withdrawn by "+ownerName()+"\n  Note: Not needed\n", "o", "questions")
	for path, want := range map[string]string{
		"/": "Nothing needs you", "/questions": "<h2>Withdrawn</h2>",
		"/questions/q-1": "Answer it anyway", "/issues/orv-1": "Withdrawn by " + ownerName(),
	} {
		if _, _, body := fetch(t, "GET", address+path, ""); !strings.Contains(body, want) {
			t.Errorf("%s lacks %q:\n%s", path, want, body)
		}
	}
	p.rejects(address, "/questions/q-1/withdraw", "withdrawn already", form())
	p.saves(address, "/questions/q-1", "/questions/q-1", form("choice", "1"))
	if _, _, body := fetch(t, "GET", address+"/questions/q-1", ""); strings.Contains(body, "Withdrawn") || !strings.Contains(body, "Answered by") {
		t.Errorf("the answer doesn't replace the withdrawal:\n%s", body)
	}
}

func TestReviewForms(t *testing.T) {
	p := newProject(t)
	p.ok("o", "new", "Show recipes")
	assumeUnits(p, "dev")
	address := p.serve()
	for path, wants := range map[string][]string{
		"/":              {"Nothing needs you right now", "Decided without you", "dev chose this", "Instead of: US: cups", "The samples use grams", `name="keep" value="Metric: grams"`},
		"/questions":     {"Decided without you"},
		"/questions/q-1": {"Decided without you", "Change it", "Send answer"},
		"/issues/orv-1":  {"Instead of: US: cups"},
		"/graph":         {"To review"},
	} {
		_, _, body := fetch(t, "GET", address+path, "")
		for _, want := range wants {
			if !strings.Contains(body, want) {
				t.Errorf("%s lacks %q:\n%s", path, want, body)
			}
		}
	}
	// The page is older than the agent's second thoughts.
	p.ok("dev", "answer", "q-1", "2")
	p.rejects(address, "/questions/q-1/keep", "changed in the meantime", form("keep", "Metric: grams"))
	p.saves(address, "/questions/q-1/keep", "/", form("keep", "US: cups"))
	p.want("q-1  Which units first?  (dev, assumption, on orv-1)\n  Answer: US: cups  (by "+ownerName()+")\n", "o", "questions")
	p.rejects(address, "/questions/q-1/keep", "waiting for a review", form("keep", "US: cups"))
	if _, _, body := fetch(t, "GET", address+"/", ""); strings.Contains(body, "Decided without you") {
		t.Error("the overview still asks for a review")
	}
}

func TestProactiveForm(t *testing.T) {
	p := newProject(t)
	address := p.serve()
	shows := func(level string) {
		t.Helper()
		_, _, body := fetch(t, "GET", address+"/", "")
		if !strings.Contains(body, "Proactiveness of agents: "+level+"<") || strings.Count(body, " checked>") != 1 || !strings.Contains(body, `value="`+level+`" checked>`) {
			t.Errorf("the overview doesn't show %s:\n%s", level, body)
		}
	}
	shows("medium")
	p.saves(address, "/proactive", "/", form("level", "high"))
	shows("high")
	if out := p.ok("a", "log"); !strings.Contains(out, ownerName()+"  set the proactiveness of agents to high\n") {
		t.Errorf("log: %s", out)
	}
	p.rejects(address, "/proactive", "unknown level", form("level", "max"))
	p.rejects(address, "/proactive", "unknown level", form())
}

func TestOtherWebsitesCantSubmit(t *testing.T) {
	p := newProject(t)
	address := p.serve()
	good := form("title", "Work")
	for _, headers := range [][]string{
		{"Sec-Fetch-Site", "cross-site"},
		{"Sec-Fetch-Site", "same-site"}, // another port on this machine
		{"Sec-Fetch-Site", "", "Origin", "https://evil.example"},
		{"Sec-Fetch-Site", "", "Origin", "null"},
	} {
		if status, _, _ := submit(t, address, "/issues", good, headers...); status != 403 {
			t.Errorf("%q: status %d, want 403", headers, status)
		}
	}
	if status, _, _ := submit(t, address, "/issues", form("title", strings.Repeat("x", maxForm))); status != 400 {
		t.Errorf("a huge form gave status %d", status)
	}
	p.want("", "o", "list")
}

// changes follows the announcements at a path. Each call returns the next one.
func changes(t *testing.T, address, path string) func() string {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	t.Cleanup(cancel)
	req, err := http.NewRequestWithContext(ctx, "GET", address+path, nil)
	if err != nil {
		t.Fatal(err)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { res.Body.Close() })
	lines := bufio.NewScanner(res.Body)
	return func() string {
		t.Helper()
		for lines.Scan() {
			if version, ok := strings.CutPrefix(lines.Text(), "data: "); ok {
				return version
			}
		}
		t.Fatalf("no announcement: %v", lines.Err())
		return ""
	}
}

func TestChangesAreAnnounced(t *testing.T) {
	p := newProject(t)
	address := p.serve()
	next := changes(t, address, "/changes")
	first := next()
	if _, _, body := fetch(t, "GET", address+"/", ""); !strings.Contains(body, `data-version="`+first+`"`) {
		t.Error("the page and the announcement disagree about the version")
	}
	p.ok("a", "new", "Work")
	if second := next(); second == first {
		t.Error("the version didn't change")
	}
}

func TestCommitsAreAnnounced(t *testing.T) {
	p, top := newRepo(t)
	p.ok("o", "new", "Work")
	commit(t, p.dir, "Start")
	gitIn(t, p.dir, "worktree", "add", "-q", "--detach", "../side")
	address := p.serve()
	next, others := changes(t, address, "/changes?commits"), changes(t, address, "/changes")
	version := func(path string) string {
		_, _, body := fetch(t, "GET", address+path, "")
		_, rest, _ := strings.Cut(body, `data-version="`)
		found, _, _ := strings.Cut(rest, `"`)
		return found
	}
	if first := next(); first != version("/issues/orv-1") {
		t.Error("the issue page and the announcement disagree about the version")
	}
	others()
	side := filepath.Join(top, "side")
	for _, step := range []struct {
		dir     string
		prepare []string
	}{
		{p.dir, nil},
		{side, nil}, // not on a branch
		{p.dir, []string{"switch", "-q", "-c", "fix/colours"}},
		{p.dir, []string{"pack-refs", "--all"}},
	} {
		if step.prepare != nil {
			gitIn(t, step.dir, step.prepare...)
		}
		before := version("/issues/orv-1")
		commit(t, step.dir, "Work\n\nRefs: orv-1")
		after := version("/issues/orv-1")
		if after == before {
			t.Errorf("a commit in %s after %q went unnoticed", step.dir, step.prepare)
			continue
		}
		for next() != after { // earlier steps may be announced first
		}
	}
	// Pages that don't show commits stay as they are.
	p.ok("a", "note", "1", "done")
	if others() != version("/") {
		t.Error("a commit was announced to a page that doesn't show commits")
	}
}
