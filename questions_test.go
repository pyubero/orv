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
