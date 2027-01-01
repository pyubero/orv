package main

import (
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"strings"
	"testing"
)

func TestReviewFinishedWork(t *testing.T) {
	p := newProject(t)
	p.ok("o", "new", "Search")
	p.ok("o", "new", "After it", "--after", "1")
	p.ok("dev", "start", "1")
	p.ok("dev", "close", "1", "--note", "Done.\nNot checked: accents")
	const listed = "Finished, not reviewed yet; `orv keep` accepts it, and `orv reopen` sends it back\n  orv-1  Search  (by dev)\n\nDemo:"
	if out := p.ok("o"); !strings.HasPrefix(out, listed) || !strings.Contains(out, "Ready to start\n  orv-2") { // it holds nothing up
		t.Errorf("status: %s", out)
	}
	p.want("orv-1  Search  (closed)\n", "o", "list", "--status", "to-review")
	if out := p.ok("o", "report"); !strings.Contains(out, "- **orv-1** Search (not reviewed yet)\n  > Done.") {
		t.Errorf("report: %s", out)
	}
	var status struct {
		Finished []issueView `json:"issues_to_review"`
	}
	if err := json.Unmarshal([]byte(p.ok("o", "--json")), &status); err != nil || len(status.Finished) != 1 || !status.Finished[0].ToReview {
		t.Errorf("status: %v %+v", err, status)
	}

	// Sent back, it is ready again, with the note.
	p.refused("closed orv-1 yourself", "dev", "keep", "orv-1")
	p.ok(ownerName(), "reopen", "1", "--note", "Accents matter")
	p.want("", "o", "list", "--status", "to-review")
	p.want("orv-1  Search\n", "b", "next", "--start")
	if out := p.ok("b", "show", "1"); !strings.Contains(out, "reopened orv-1: Accents matter") {
		t.Errorf("show: %s", out)
	}
	p.ok("b", "close", "1")
	p.want("orv-1  Search  (closed)\n", ownerName(), "keep", "orv-1")
	p.want("", "o", "list", "--status", "to-review")
	p.refused("isn't waiting for a review", ownerName(), "keep", "orv-1")
	p.refused("no issue orv-9", ownerName(), "keep", "orv-9")
	if out := p.ok("o", "log"); !strings.Contains(out, ownerName()+"  accepted orv-1\n") {
		t.Errorf("log: %s", out)
	}

	// The owner doesn't review their own work, or what an older version finished.
	p.ok(ownerName(), "close", "2")
	p.ok("o", "new", "Old work")
	f, err := os.OpenFile(p.dir+"/.orv/log.jsonl", os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	f.WriteString(`{"time":"2026-12-30T12:00:00Z","actor":"dev","type":"issue.closed","data":{"id":"orv-3","note":"Done"}}` + "\n")
	f.Close()
	p.want("", "o", "list", "--status", "to-review")
}

func TestConfirmRecordedAnswers(t *testing.T) {
	p := newProject(t)
	p.ok("o", "new", "Work")
	p.ok("dev", "ask", "May I?", "--issue", "1", "--kind", "approval", "--blocking")
	p.ok("dev", "answer", "q-1", "1", "--note", "From the chat")
	const line = "q-1  May I?  (dev, approval, on orv-1)\n"
	out := p.ok("o")
	if !strings.HasPrefix(out, "Answered for you; `orv keep` confirms it, and `orv answer` changes it\n  "+line+
		"    Answer: Approve  (by dev, who also asked)\n    Note: From the chat\n\nDemo:") || !strings.Contains(out, "Ready to start") {
		t.Errorf("status: %s", out)
	}
	if out := p.ok("o", "report"); !strings.Contains(out, "## Answered for the owner, not confirmed yet") {
		t.Errorf("report: %s", out)
	}
	p.refused("your own choice or answer", "dev", "keep", "q-1")
	p.want(line+"  Answer: Approve  (by "+ownerName()+")\n  Note: From the chat\n", ownerName(), "keep", "q-1")
	p.refused("isn't waiting for a review", ownerName(), "keep", "q-1")
	// An agent that changes the owner's answer has to be confirmed as well.
	p.ok("dev", "answer", "q-1", "2")
	if out := p.ok("o"); !strings.Contains(out, "Answered for you") {
		t.Errorf("a changed answer isn't listed: %s", out)
	}
	p.ok(ownerName(), "answer", "q-1", "1", "--rule") // the owner's own answer, and the rule made from it
	if out := p.ok("o"); strings.Contains(out, "Answered for you") {
		t.Errorf("still to confirm: %s", out)
	}
}

func TestFinishedForms(t *testing.T) {
	p := newProject(t)
	for i := range 7 {
		p.ok("o", "new", fmt.Sprintf("Work %d", i+1))
		p.ok("dev", "close", fmt.Sprint(i+1), "--note", "Checked <b>twice</b>")
	}
	p.ok("dev", "ask", "Which?", "--issue", "1")
	p.ok("dev", "answer", "q-1", "This")
	address := p.serve()
	get := func(path string) string {
		t.Helper()
		_, _, body := fetch(t, "GET", address+path, "")
		return body
	}
	seen := func(id string) string {
		t.Helper()
		m := regexp.MustCompile(`name="seen" value="([^"]+)"`).FindStringSubmatch(get("/issues/" + id))
		if m == nil {
			t.Fatalf("no button to accept %s", id)
		}
		return m[1]
	}
	body := get("/")
	for _, want := range []string{"Finished, not reviewed yet", "closed by dev", "Checked &lt;b&gt;twice&lt;/b&gt;", `href="/issues/orv-7#note"`, "All 7 issues to review", "Answered for you", ">Confirm</button>"} {
		if !strings.Contains(body, want) {
			t.Errorf("the overview lacks %q:\n%s", want, body)
		}
	}
	if n := strings.Count(body, ">Looks good</button>"); n != 3 || strings.Index(body, "Work 7") > strings.Index(body, "Work 6") {
		t.Errorf("%d issues to review, or not the newest first", n)
	}
	if body := get("/issues/orv-7"); !strings.Contains(body, `id="note"><h2>Review the finished work`) || !strings.Contains(body, ">Send back</button>") {
		t.Errorf("the issue can't be reviewed on its page:\n%s", body)
	}
	if body := get("/graph"); strings.Count(body, "To review") != 1 {
		t.Error("the graph doesn't show the answer to confirm")
	}
	for _, path := range []string{"/questions", "/questions/q-1", "/issues/orv-1"} {
		if !strings.Contains(get(path), ">Confirm</button>") {
			t.Errorf("%s has no button to confirm the answer", path)
		}
	}

	p.saves(address, "/issues/orv-7/accept", "/", form("seen", seen("orv-7"), "note", "Nice"))
	if out := p.ok("o", "log"); !strings.Contains(out, ownerName()+"  accepted orv-7: Nice") {
		t.Errorf("log: %s", out)
	}
	old := seen("orv-6")
	p.saves(address, "/issues/orv-6/reopen", "/issues/orv-6", form("note", "Not yet"))
	p.rejects(address, "/issues/orv-6/accept", "isn&#39;t waiting for a review", form("seen", old))
	p.ok("dev", "close", "6")
	p.rejects(address, "/issues/orv-6/accept", "changed in the meantime", form("seen", old)) // the page is older
	p.saves(address, "/questions/q-1/keep", "/", form("keep", "This"))
	if body := get("/"); strings.Contains(body, "Answered for you") || !strings.Contains(body, "All 6 issues") {
		t.Errorf("the overview still lists them:\n%s", body)
	}
}
