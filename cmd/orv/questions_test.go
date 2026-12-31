package main

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func askDatabase(p project) {
	p.t.Helper()
	p.want("q-1  waiting for an answer\n", "backend", "ask", "Which database should we use?",
		"--issue", "orv-1", "--kind", "decision", "--blocking",
		"--option", "SQLite: no server to run", "--option", "PostgreSQL: better for many writers",
		"--recommend", "1", "--why", "The spec doesn't name one")
}

// The point of step 2: the agent that asked is gone, and a new session has
// only the ordinary commands to go by.
func TestNewSessionFindsAnswer(t *testing.T) {
	for name, release := range map[string]bool{"same agent": false, "another agent": true} {
		t.Run(name, func(t *testing.T) {
			p := newProject(t)
			p.ok("owner", "new", "Store accounts")
			p.ok("backend", "next", "--start")
			askDatabase(p)
			if release {
				p.ok("owner", "reopen", "1")
			}
			p.refused("no issue is ready", "backend", "next", "--start")
			if out := p.ok("owner"); !strings.HasPrefix(out,
				"1 question needs you\n  q-1  Which database should we use?  (backend, decision, blocks orv-1)\n\nDemo:") {
				t.Errorf("status: %s", out)
			}
			p.ok("owner", "answer", "q-1", "1", "--note", "Revisit later")

			const answer = "Answer: SQLite: no server to run  (by owner)\n  Note: Revisit later"
			if release {
				if out := p.ok("other", "next", "--start"); !strings.Contains(out, answer) {
					t.Errorf("next: %s", out)
				}
				return
			}
			p.refused("you already have orv-1 in progress; `orv show orv-1`", "backend", "next", "--start")
			for _, command := range []string{"show", "start"} {
				if out := p.ok("backend", command, "orv-1"); !strings.Contains(out, answer) {
					t.Errorf("%s: %s", command, out)
				}
			}
		})
	}
}

// An agent that is already working must hear a changed answer and a note, and
// nothing that is its own, old or about another issue.
func TestWorkingAgentHearsNews(t *testing.T) {
	p := newProject(t)
	hears := func(agent string, args []string, want ...string) {
		t.Helper()
		out := p.ok(agent, args...)
		_, news, _ := strings.Cut(out, "since your last entry")
		if len(want) == 0 && news != "" {
			t.Errorf("orv %q told %s old news: %s", args, agent, out)
		}
		for _, text := range want {
			if !strings.Contains(news, text) {
				t.Errorf("orv %q didn't tell %s %q: %s", args, agent, text, out)
			}
		}
		if strings.Contains(news, "backend  ") || strings.Contains(news, "Elsewhere") {
			t.Errorf("orv %q told %s too much: %s", args, agent, out)
		}
	}
	p.ok("owner", "new", "Store accounts")
	p.ok("owner", "new", "Another issue")
	p.ok("owner", "note", "1", "Written before anyone started")
	p.ok("backend", "next", "--start")
	hears("backend", []string{"note", "1", "Looking at databases"})
	askDatabase(p)
	p.ok("owner", "answer", "q-1", "1")
	p.ok("backend", "wait", "q-1")
	p.ok("backend", "note", "1", "Using SQLite")

	p.ok("owner", "answer", "q-1", "2", "--note", "We need many writers")
	p.ok("owner", "note", "1", "Stop: do it differently")
	p.ok("owner", "note", "2", "Elsewhere")
	hears("backend", []string{"note", "1", "Half done"},
		"answered q-1: PostgreSQL", "We need many writers", "owner  noted orv-1: Stop: do it differently")
	hears("backend", []string{"note", "1", "Changed it"})

	p.ok("owner", "edit", "1", "--title", "Store all accounts")
	hears("backend", []string{"ask", "Which port?", "--issue", "1"}, `edited orv-1: title "Store all accounts"`)
	hears("backend", []string{"ask", "Unrelated?"})

	p.ok("owner", "note", "1", "One more thing")
	hears("owner", []string{"note", "1", "The owner never started it"})
	p.ok("other", "start", "1", "--take")
	hears("backend", []string{"close", "1"}, "One more thing", "other  started orv-1")
	hears("backend", []string{"note", "1", "Closed it"})
}

func TestAnswers(t *testing.T) {
	p := newProject(t)
	p.ok("o", "new", "Work")
	askDatabase(p)
	p.want("orv-1  Work  (blocked by q-1)\n", "o", "list")
	p.refused("options 1 to 2", "o", "answer", "1", "3")
	p.refused("can't be empty", "o", "answer", "1", " ")
	p.refused("no question q-2", "o", "answer", "2", "x")

	const head = "q-1  Which database should we use?  (backend, decision, on orv-1)\n"
	p.want(head+"  Answer: PostgreSQL: better for many writers  (by o)\nNow ready: orv-1  Work\n", "o", "answer", "q-1", "postgresql")
	p.want(head+"  Answer: Look into it more  (by backend, who also asked)\n", "backend", "answer", "q-1", "Look into it more")
	p.want("", "o", "questions", "--open")
	if out := p.ok("o", "log"); !strings.Contains(out, "answered q-1: PostgreSQL") || !strings.Contains(out, "answered q-1: Look into") {
		t.Errorf("the log should keep both answers: %s", out)
	}

	p.ok("a", "ask", "Add a dependency?", "--kind", "approval")
	p.ok("o", "answer", "q-2", "reject")
	p.ok("a", "ask", "How many?")
	p.ok("o", "answer", "q-3", "7") // no options, so a number is just text
	var questions []Question
	if err := json.Unmarshal([]byte(p.ok("o", "questions", "--json")), &questions); err != nil {
		t.Fatal(err)
	}
	if a := questions[1].Answer; a.Choice != 2 || a.Text != "Reject" || a.By != "o" {
		t.Errorf("approval: %+v", a)
	}
	if a := questions[2].Answer; a.Choice != 0 || a.Text != "7" {
		t.Errorf("question: %+v", a)
	}
}

// A number can be an option's position, its name, or both.
func TestNumbersAsOptions(t *testing.T) {
	p := newProject(t)
	p.ok("a", "ask", "How many retries?", "--option", "1", "--option", "3: the usual", "--option", "5", "--option", "30")
	p.refused("also the name of option 2", "o", "answer", "q-1", "3")
	for typed, want := range map[string]string{"1": "1", "2": "3: the usual", "3: the usual": "3: the usual", "4": "30", "30": "30"} {
		if out := p.ok("o", "answer", "q-1", typed); !strings.Contains(out, "Answer: "+want+"  (by o)") {
			t.Errorf("%q gave %s", typed, out)
		}
	}
	p.refused("options 1 to 4", "o", "answer", "q-1", "7")
}

func TestAskRefusals(t *testing.T) {
	p := newProject(t)
	p.refused("no issue orv-1", "a", "ask", "Q", "--issue", "1")
	p.refused("two --option", "a", "ask", "Q", "--kind", "decision", "--option", "one")
	p.refused("unknown kind", "a", "ask", "Q", "--kind", "plea")
	p.refused("match an option", "a", "ask", "Q", "--recommend", "1")
	p.refused("needs --issue", "a", "ask", "Q", "--blocking")
	p.refused("--why", "a", "ask", "two\nlines")
	p.refused("no question q-1", "a", "wait", "q-1")
	p.refused("no question q-1", "a", "show", "q-1")
}

func TestQuestionThatDoesNotBlock(t *testing.T) {
	p := newProject(t)
	p.ok("o", "new", "Work")
	p.ok("a", "ask", "Which colour?", "--issue", "1")
	if out := p.ok("a", "next"); !strings.HasPrefix(out, "orv-1  Work\n") || !strings.Contains(out, "Not answered yet") {
		t.Errorf("next: %s", out)
	}
	p.want("orv-1  Work  (closed)\nNote: orv-1 was closed with q-1 unanswered\n", "a", "close", "1")
}

func TestWait(t *testing.T) {
	p := newProject(t)
	p.ok("a", "ask", "Ready?")
	p.refused("no answer yet", "a", "wait", "q-1", "--timeout", "1ms")

	type result struct {
		out string
		err error
	}
	done := make(chan result, 1)
	go func() {
		out, err := p.run("a", "wait", "q-1", "--timeout", "30s")
		done <- result{out, err}
	}()
	select {
	case r := <-done:
		t.Fatalf("wait ended before the answer: %v %s", r.err, r.out)
	case <-time.After(600 * time.Millisecond):
	}
	p.ok("o", "new", "Unrelated change")
	p.ok("o", "answer", "q-1", "Yes")
	want := "q-1  Ready?  (a)\n  Answer: Yes  (by o)\n"
	if r := <-done; r.err != nil || r.out != want {
		t.Errorf("wait: %v %q", r.err, r.out)
	}
	p.want(want, "a", "wait", "q-1")
}

func TestWithdraw(t *testing.T) {
	p := newProject(t)
	p.ok("o", "new", "Work")
	askDatabase(p)
	p.refused("no question q-2", "a", "withdraw", "q-2")

	const head = "q-1  Which database should we use?  (backend, decision, on orv-1)\n"
	const withdrawn = head + "  Withdrawn by other\n  Note: The spec names one now\n"
	p.want(withdrawn+"Now ready: orv-1  Work\n", "other", "withdraw", "q-1", "--note", "The spec names one now")
	p.want("", "o", "questions", "--open")
	p.want(withdrawn, "o", "questions")
	p.want(withdrawn, "backend", "wait", "q-1", "--timeout", "1ms")
	p.refused("withdrawn already", "a", "withdraw", "q-1")
	if out := p.ok("o"); strings.Contains(out, "q-1") || strings.Contains(out, "needs you") {
		t.Errorf("the question still needs the owner: %s", out)
	}
	for _, command := range [][]string{{"log"}, {"show", "orv-1"}} {
		if out := p.ok("o", command...); !strings.Contains(out, "other  withdrew q-1: The spec names one now") {
			t.Errorf("%s doesn't show who withdrew it: %s", command, out)
		}
	}
	if out := p.ok("o", "report", "--detailed"); strings.Contains(out, "Waiting for an answer") || !strings.Contains(out, "Withdrawn by other") {
		t.Errorf("report: %s", out)
	}
	p.want("orv-1  Work  (closed)\n", "a", "close", "1") // no note about q-1

	p.want(head+"  Answer: SQLite: no server to run  (by o)\n", "o", "answer", "q-1", "1")
	p.refused("has an answer already", "a", "withdraw", "q-1")
	var q Question
	if err := json.Unmarshal([]byte(p.ok("o", "show", "q-1", "--json")), &q); err != nil {
		t.Fatal(err)
	}
	if q.Withdrawn != nil || q.Answer == nil {
		t.Errorf("the answer should replace the withdrawal: %+v", q)
	}
}

func assumeUnits(p project, agent string) {
	p.t.Helper()
	p.want("q-1  saved for the owner to review; go on\n", agent, "assume", "Which units first?", "--issue", "orv-1",
		"--option", "Metric: grams", "--option", "US: cups", "--choose", "1", "--why", "The samples use grams")
}

// An assumption never holds work up, and waits for someone else to look at it.
func TestAssume(t *testing.T) {
	p := newProject(t)
	p.ok("owner", "new", "Show recipes")
	p.ok("owner", "new", "Print recipes")
	p.ok("dev", "start", "1")
	assumeUnits(p, "dev")

	const head = "q-1  Which units first?  (dev, assumption, on orv-1)\n"
	const assumed = head + "  Assumed: Metric: grams  (by dev, not reviewed yet)\n"
	p.want(assumed, "dev", "wait", "q-1", "--timeout", "1ms")
	p.want("", "owner", "questions", "--open")
	if out := p.ok("owner"); !strings.HasPrefix(out, "Decided without you; `orv keep` or `orv answer` settles it\n"+
		"  q-1  Which units first?  (dev, assumption, on orv-1)\n    Assumed: Metric: grams  (by dev, not reviewed yet)\n\nDemo:") ||
		!strings.Contains(out, "(in progress: dev)") {
		t.Errorf("status: %s", out)
	}
	if out := p.ok("owner", "show", "q-1"); !strings.Contains(out, "To keep it: orv keep q-1\nTo change it: orv answer q-1 ") {
		t.Errorf("show: %s", out)
	}
	if out := p.ok("owner", "report"); !strings.Contains(out, "## Decided without the owner") || strings.Contains(out, "Waiting for an answer") {
		t.Errorf("report: %s", out)
	}
	if out := p.ok("owner", "log"); !strings.Contains(out, "dev  assumed q-1 on orv-1: Which units first? Metric: grams\n") {
		t.Errorf("log: %s", out)
	}

	// Its own agent can think again, but not review it.
	p.refused("your own choice", "dev", "keep", "q-1")
	p.want(head+"  Assumed: US: cups  (by dev, not reviewed yet)\n", "dev", "answer", "q-1", "2")
	p.want(head+"  Answer: US: cups  (by owner)\n", "owner", "keep", "q-1")
	if out := p.ok("owner"); strings.Contains(out, "without you") {
		t.Errorf("still to review: %s", out)
	}
	p.refused("isn't waiting for a review", "owner", "keep", "q-1")
	p.want(head+"  Answer: Metric: grams  (by owner)\n", "owner", "answer", "q-1", "1")
	if out := p.ok("dev", "note", "1", "Half done"); !strings.Contains(out, "answered q-1: Metric: grams") {
		t.Errorf("the agent doesn't hear about the change: %s", out)
	}
	if out := p.ok("other", "show", "orv-1"); !strings.Contains(out, "Answer: Metric: grams  (by owner)") {
		t.Errorf("the choice doesn't show on the issue: %s", out)
	}
}

func TestAssumeRefusals(t *testing.T) {
	p := newProject(t)
	p.ok("o", "new", "Work")
	all := []string{"assume", "Q", "--issue", "1", "--option", "A", "--option", "B", "--choose", "1", "--why", "W"}
	p.refused("this is for agents", ownerName(), all...)
	p.refused("--issue is needed", "a", "assume", "Q")
	p.refused("two --option", "a", append(all[:4:4], "--option", "A")...)
	p.refused("from 1 to 2", "a", all[:8]...)
	p.refused("from 1 to 2", "a", append(all[:8:8], "--choose", "3")...)
	p.refused("--why is needed", "a", all[:10]...)
	p.refused("no issue orv-9", "a", append(all[:len(all):len(all)], "--issue", "9")...)
	p.refused("no question q-1", "o", "keep", "q-1")
	p.refused("unknown kind", "a", "ask", "Q", "--kind", "assumption")
	p.ok("a", "ask", "Q")
	p.refused("isn't waiting for a review", "o", "keep", "q-1")

	if out := p.ok("a", all...); strings.Contains(out, "proactiveness") {
		t.Errorf("at medium: %s", out)
	}
	p.ok("o", "proactive", "low")
	if out := p.ok("a", all...); !strings.Contains(out, "use `orv ask` for the next choice") {
		t.Errorf("at low: %s", out)
	}
	var status struct {
		Questions []Question
		Review    []Question `json:"to_review"`
	}
	if err := json.Unmarshal([]byte(p.ok("o", "--json")), &status); err != nil {
		t.Fatal(err)
	}
	if len(status.Questions) != 1 || len(status.Review) != 2 || !status.Review[0].Unreviewed || status.Review[0].Answer.Choice != 1 {
		t.Errorf("status: %+v", status)
	}
}
