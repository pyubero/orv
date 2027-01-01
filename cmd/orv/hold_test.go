package main

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestHold(t *testing.T) {
	p := newProject(t)
	p.ok("o", "new", "Deploy")
	p.ok("o", "new", "After it", "--after", "1")
	p.ok("o", "new", "Other work")
	const held = "orv-1  Deploy  (on hold: not before the launch)\n"

	p.refused("say why", "o", "hold", "1")
	p.refused("say why", "o", "hold", "1", "--why", " ")
	p.refused("single line", "o", "hold", "1", "--why", "a\nb")
	p.refused("isn't on hold", "o", "hold", "1", "--end")
	p.refused("no issue orv-9", "o", "hold", "9", "--why", "x")
	p.want(held, "o", "hold", "1", "--why", " not before the launch ")

	// An agent told to take the next issue skips it.
	p.want("orv-3  Other work\n", "a", "next", "--start")
	p.refused("no issue is ready", "b", "next", "--start")
	p.refused("on hold: not before the launch\n(if the owner says to go on, end the hold first: orv hold orv-1 --end)", "b", "start", "1")
	p.refused("on hold", "b", "start", "1", "--take")
	p.want(held, "o", "list", "--status", "on-hold")
	p.want("", "o", "list", "--status", "ready")
	p.want("orv-2  After it  (blocked by orv-1)\n", "o", "list", "--status", "blocked")
	if out := p.ok("o", "report"); !strings.Contains(out, "## On hold\n\n- **orv-1** Deploy (on hold: not before the launch)\n") {
		t.Errorf("report: %s", out)
	}
	var shown issueView
	if err := json.Unmarshal([]byte(p.ok("o", "show", "1", "--json")), &shown); err != nil || shown.OnHold != "not before the launch" || shown.Ready {
		t.Errorf("show: %v %+v", err, shown)
	}

	// The reason can change, and ending the hold makes it ready.
	p.want("orv-1  Deploy  (on hold: later)\n", "o", "hold", "1", "--why", "later")
	p.want("orv-1  Deploy\n", "o", "hold", "1", "--end")
	p.want("orv-1  Deploy\n", "b", "next", "--start")

	// Closing ends a hold as well.
	p.ok("o", "hold", "1", "--why", "again")
	p.ok("o", "close", "1")
	p.refused("closed", "o", "hold", "1", "--why", "x")
	p.want("orv-1  Deploy\n", "o", "reopen", "1")
}

func TestHoldTakesAnIssueFromItsAgent(t *testing.T) {
	p := newProject(t)
	p.ok("o", "new", "Work")
	p.ok("a", "start", "1")
	p.want("orv-1  Work  (on hold: wait for me)\n", "o", "hold", "1", "--why", "wait for me")
	if out := p.ok("a", "note", "1", "Halfway"); !strings.Contains(out, "put orv-1 on hold: wait for me") {
		t.Errorf("the agent at work isn't told: %s", out)
	}
	p.ok("o", "hold", "1", "--end")
	p.want("orv-1  Work\n", "b", "next", "--start")
}

func TestHoldCoversSubIssues(t *testing.T) {
	p := newProject(t)
	p.ok("o", "new", "Big")
	p.ok("o", "new", "Part", "--parent", "1")
	p.ok("o", "new", "Started part", "--parent", "1")
	p.ok("o", "new", "Detail", "--parent", "2")
	p.ok("a", "start", "3")
	p.want("orv-1  Big  (blocked by orv-2, orv-3, on hold: not now)\n", "o", "hold", "1", "--why", "not now")
	p.refused("no issue is ready", "b", "next")
	p.refused("orv-4 is on hold with orv-1: not now", "b", "start", "4")
	p.refused("part of orv-1, which is on hold", "o", "hold", "4", "--end")
	p.want("orv-3  Started part  (in progress: a)\n", "o", "list", "--status", "in-progress") // goes on
	p.want("orv-1  Big  (blocked by orv-2, orv-3)\nNow ready: orv-4  Detail\n", "o", "hold", "1", "--end")
}

func TestHoldForm(t *testing.T) {
	p := newProject(t)
	p.ok("o", "new", "Deploy")
	p.ok("o", "new", "Other")
	address := p.serve()
	get := func(path string) string {
		t.Helper()
		status, _, body := fetch(t, "GET", address+path, "")
		if status != 200 {
			t.Errorf("GET %s: status %d", path, status)
		}
		return body
	}
	if strings.Contains(get("/"), "on hold") {
		t.Error("the overview counts holds when there are none")
	}
	p.rejects(address, "/issues/orv-1/hold", "say why", form("note", ""))
	p.saves(address, "/issues/orv-1/hold", "/issues/orv-1", form("note", "after <launch>"))
	p.want("orv-2  Other\n", "a", "next")
	for path, want := range map[string]string{
		"/":                      "<strong>1</strong> on hold",
		"/issues?status=on-hold": "on hold: after &lt;launch&gt;",
		"/board":                 `<span class="badge held">On hold</span>`,
		"/graph":                 `<a class="node held" href="/issues/orv-1"`,
		"/issues/orv-1":          `name="end" value="yes">End hold</button>`,
		"/activity":              `put <a href="/issues/orv-1">orv-1</a> on hold</p>` + "\n" + `<p class="text note">after &lt;launch&gt;</p>`,
	} {
		if body := get(path); !strings.Contains(body, want) {
			t.Errorf("%s: no %q in:\n%s", path, want, body)
		}
	}
	p.saves(address, "/issues/orv-1/hold", "/issues/orv-1", form("note", "", "end", "yes"))
	p.rejects(address, "/issues/orv-1/hold", "isn&#39;t on hold", form("end", "yes"))
	p.want("orv-1  Deploy\n", "a", "next")
}
