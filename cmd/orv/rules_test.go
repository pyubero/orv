package main

import (
	"strings"
	"testing"
)

func TestRules(t *testing.T) {
	p := newProject(t)
	o := ownerName()
	p.ok(o, "new", "Write the help")
	p.ok(o, "new", "Write the website")
	p.ok("dev", "start", "1")
	p.ok("writer", "start", "2")
	p.ok("dev", "ask", "Which spelling?", "--issue", "1", "--option", "British", "--option", "American")
	if out := p.ok("dev", "guide"); strings.Contains(out, "The rules of this project") {
		t.Errorf("a guide without rules mentions them: %s", out)
	}

	p.refused("no answer yet", o, "rule", "q-1")
	p.refused("only the owner", "dev", "answer", "q-1", "1", "--rule")
	const line = "q-1  Which spelling? British\n  Not in code\n"
	p.want("q-1  Which spelling?  (dev, rule, on orv-1)\n  Answer: British  (by "+o+")\n  Note: Not in code\n",
		o, "answer", "q-1", "1", "--note", "Not in code", "--rule")
	p.refused("a rule already", o, "rule", "q-1")
	p.want(line, "dev", "rule")
	out := p.ok("dev", "guide")
	if !strings.Contains(out, "The rules of this project") || !strings.Contains(out, "\n- q-1  Which spelling? British\n    Not in code\n\n## ") {
		t.Errorf("the guide lacks the rule: %s", out)
	}

	// Also an agent on another issue hears about it, once.
	const news = "the rules for all work in this project changed since your last entry:\n  q-1  "
	p.ok("writer", "edit", "2", "--label", "web") // says nothing, so it doesn't count
	if out := p.ok("writer", "note", "2", "Half done"); !strings.Contains(out, news+"Which spelling? British") {
		t.Errorf("the other agent doesn't hear about the rule: %s", out)
	}
	if out := p.ok("writer", "note", "2", "More"); strings.Contains(out, "the rules") {
		t.Errorf("the agent hears about it again: %s", out)
	}

	p.refused("only the owner", "dev", "answer", "q-1", "2")
	p.ok(o, "answer", "q-1", "2")
	p.want("q-1  Which spelling? American\n", o, "rule")
	if out := p.ok("writer", "close", "2"); !strings.Contains(out, news+"Which spelling? American") {
		t.Errorf("the agent doesn't hear about the change: %s", out)
	}

	p.refused("only the owner", "dev", "rule", "q-1", "--end")
	if out := p.ok(o, "rule", "q-1", "--end"); strings.Contains(out, "rule") || !strings.Contains(out, "Answer: American") {
		t.Errorf("ended: %s", out)
	}
	p.want("", o, "rule")
	p.refused("isn't a rule", o, "rule", "q-1", "--end")
	p.ok(o, "new", "Another")
	if out := p.ok("writer", "start", "3"); !strings.Contains(out, news[:len(news)-5]+"q-1  is no longer a rule: Which spelling?") {
		t.Errorf("the agent doesn't hear that it ended: %s", out)
	}
	p.ok(o, "rule", "q-1")
	log := p.ok(o, "log")
	for _, want := range []string{"made a rule of q-1: British\n      Not in code\n", "answered q-1: American\n", "ended the rule q-1\n", "made a rule of q-1: American\n"} {
		if !strings.Contains(log, want) {
			t.Errorf("the history lacks %q: %s", want, log)
		}
	}

	// A choice that an agent made has to be reviewed first.
	p.ok("dev", "assume", "Which units?", "--issue", "1", "--option", "Metric", "--option", "US", "--choose", "1", "--why", "W")
	p.refused("isn't reviewed yet", o, "rule", "q-2")
	p.ok(o, "answer", "q-2", "2", "--rule")
	if out := p.ok(o, "rule"); !strings.HasSuffix(out, "q-2  Which units? US\n") {
		t.Errorf("rules: %s", out)
	}
}

func TestRuleForms(t *testing.T) {
	p := newProject(t)
	p.ok("dev", "ask", "Which spelling?", "--option", "British", "--option", "American")
	address := p.serve()
	shows := func(path, want string) {
		t.Helper()
		if _, _, body := fetch(t, "GET", address+path, ""); !strings.Contains(body, want) {
			t.Errorf("%s lacks %q:\n%s", path, want, body)
		}
	}
	shows("/questions/q-1", `type="checkbox" name="rule">`)
	if body := p.rejects(address, "/questions/q-1", "can&#39;t be empty", form("rule", "on")); !strings.Contains(body, `name="rule" checked>`) {
		t.Error("a refused form forgets the tick")
	}
	p.saves(address, "/questions/q-1", "/questions/q-1", form("choice", "1", "rule", "on"))
	shows("/questions/q-1", "End the rule")
	shows("/questions", "<h2>Rules</h2>")
	p.saves(address, "/questions/q-1", "/questions/q-1", form("choice", "2"))
	p.want("q-1  Which spelling? American\n", "o", "rule")
	p.saves(address, "/questions/q-1/rule", "/questions/q-1", form("rule", "off"))
	shows("/questions/q-1", "Make it a rule")
	p.want("", "o", "rule")
	p.saves(address, "/questions/q-1/rule", "/questions/q-1", form("rule", "on"))
	p.rejects(address, "/questions/q-1/rule", "a rule already", form("rule", "on"))
}
