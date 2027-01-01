package main

import (
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

// waits starts `orv wait` and returns once others can see it. Stopping it ends
// the process as abruptly as a closed session does.
func (p project) waits(agent, question string) (stop func()) {
	p.t.Helper()
	cmd := exec.Command(os.Args[0], "wait", question)
	cmd.Dir = p.dir
	cmd.Env = append(os.Environ(), "ORV_TEST_MAIN=1", "ORV_AGENT="+agent, noRaceSleep)
	if err := cmd.Start(); err != nil {
		p.t.Fatal(err)
	}
	stop = func() {
		cmd.Process.Kill()
		cmd.Wait()
	}
	p.t.Cleanup(stop)
	var id QID
	if err := id.UnmarshalText([]byte(question)); err != nil {
		p.t.Fatal(err)
	}
	for range 200 {
		seen, err := someoneWaits(p.dir+"/.orv/log.jsonl", []*Question{{ID: id}})
		if err != nil {
			p.t.Fatal(err)
		}
		if seen {
			return stop
		}
		time.Sleep(50 * time.Millisecond)
	}
	p.t.Fatalf("nobody sees that %s waits for %s", agent, question)
	return nil
}

func TestAnswerAfterTheAgentLeft(t *testing.T) {
	p := newProject(t)
	p.ok("o", "new", "Store accounts")
	p.ok("backend", "start", "1")
	askDatabase(p)
	const answered = "q-1  Which database should we use?  (backend, decision, on orv-1)\n  Answer: SQLite: no server to run  (by o)\n"
	p.refused("there is no question q-9", "o", "answer", "q-9", "1", "--release")
	p.refused("options 1 to 2", "o", "answer", "q-1", "7", "--release") // and the claim stays
	p.want("orv-1  Store accounts  (in progress: backend, blocked by q-1)\n", "o", "list")

	// In one step: answer, release, and another agent carries on with the answer.
	p.want(answered+"Released orv-1 from backend, so that the next agent can take it\n", "o", "answer", "q-1", "1", "--release")
	if out := p.ok("other", "next", "--start"); !strings.HasPrefix(out, "orv-1  Store accounts\n") || !strings.Contains(out, "Answer: SQLite") {
		t.Errorf("next: %s", out)
	}

	// Without --release, orv only says so.
	p.ok("other", "ask", "And where?", "--issue", "1", "--blocking")
	if out := p.ok("o", "answer", "q-2", "Here"); !strings.Contains(out, "Note: no agent was waiting for this answer. other has orv-1, and last wrote something on "+time.Now().Format("2006-01-02")) ||
		!strings.Contains(out, "orv reopen orv-1") {
		t.Errorf("answer: %s", out)
	}
	p.want("orv-1  Store accounts  (in progress: other)\n", "o", "list")
}

func TestAnswerToAnAgentThatIsThere(t *testing.T) {
	p := newProject(t)
	p.ok("o", "new", "Store accounts")
	p.ok("backend", "start", "1")
	askDatabase(p)
	quiet := func(agent string, args ...string) {
		t.Helper()
		if out := p.ok(agent, args...); strings.Contains(out, "no agent was waiting") {
			t.Errorf("orv %q: %s", args, out)
		}
	}
	p.ok("backend", "ask", "Which port?", "--issue", "1", "--blocking")
	stop := p.waits("backend", "q-2")
	p.refused("an agent is waiting for q-1 now", "o", "answer", "q-1", "1", "--release") // for another question of the issue
	quiet("o", "answer", "q-1", "1")
	stop()
	if out := p.ok("o", "answer", "q-2", "80"); !strings.Contains(out, "no agent was waiting") {
		t.Errorf("the agent's session ended, but nothing says so: %s", out)
	}
	quiet("o", "answer", "q-2", "81") // the agent has gone on with the first answer

	p.ok("backend", "ask", "Recorded from the chat?", "--issue", "1", "--blocking")
	quiet("backend", "answer", "q-3", "Yes")
	p.ok("backend", "ask", "Any colour?", "--issue", "1") // it goes on without the answer
	quiet("o", "answer", "q-4", "Blue")
	p.ok("backend", "ask", "Still?", "--issue", "1", "--blocking")
	p.ok("o", "reopen", "1") // nobody has it
	quiet("o", "answer", "q-5", "Yes")
}

func TestReleaseForm(t *testing.T) {
	p := newProject(t)
	p.ok("o", "new", "Store accounts")
	p.ok("backend", "start", "1")
	askDatabase(p)
	address := p.serve()
	page := func() string {
		_, _, body := fetch(t, "GET", address+"/questions/q-1", "")
		return body
	}
	const button = `name="release" value="backend">Send and release orv-1</button>`
	if body := page(); !strings.Contains(body, "No agent was waiting for this answer") || !strings.Contains(body, button) {
		t.Errorf("the page doesn't offer to release the issue:\n%s", body)
	}
	stop := p.waits("backend", "q-1")
	if body := page(); strings.Contains(body, button) || !strings.Contains(body, ">Send answer</button>") {
		t.Errorf("the page offers to take the issue from an agent that waits:\n%s", body)
	}
	// The page is older than the waiting, and then than the claim.
	p.rejects(address, "/questions/q-1", "an agent is waiting for q-1 now", form("choice", "1", "release", "backend"))
	stop()
	p.rejects(address, "/questions/q-1", "nothing was released or answered", form("choice", "1", "release", "somebody"))
	p.rejects(address, "/questions/q-1", "can&#39;t be empty", form("answer", " ", "release", "backend"))
	p.saves(address, "/questions/q-1", "/issues/orv-1", form("choice", "1", "release", "backend"))
	if out := p.ok("other", "next", "--start"); !strings.Contains(out, "Answer: SQLite: no server to run  (by "+ownerName()+")") {
		t.Errorf("next: %s", out)
	}
	if strings.Contains(page(), button) {
		t.Error("the page still offers it")
	}
}
