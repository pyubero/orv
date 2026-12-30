package main

import (
	"bufio"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestIntegrateKeepsWhatIsThere(t *testing.T) {
	p := newProject(t)
	read := func(name string) string {
		t.Helper()
		data, err := os.ReadFile(filepath.Join(p.dir, name))
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	write := func(name, text string) {
		t.Helper()
		path := filepath.Join(p.dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if out := p.ok("o", "integrate"); !strings.Contains(out, "orv guide") {
		t.Errorf("without arguments: %s", out)
	}
	if entries, _ := os.ReadDir(p.dir); len(entries) != 1 {
		t.Error("showing the options changed the folder")
	}

	const mine, ask = "# Mine\r\nno newline at the end", ".claude/skills/orv-ask/SKILL.md"
	write("CLAUDE.md", mine)
	write(ask, "my own version")
	if out := p.ok("o", "integrate", "claude"); !strings.Contains(out, "orv-ask/SKILL.md is different") {
		t.Errorf("integrate: %s", out)
	}
	claude := read("CLAUDE.md")
	if claude != mine+"\n\n"+agentText("note.md") {
		t.Errorf("CLAUDE.md: %q", claude)
	}
	if read(ask) != "my own version" {
		t.Error("an existing skill was replaced")
	}
	if read(".claude/skills/orv-work/SKILL.md") != agentText("skills/orv-work/SKILL.md") {
		t.Error("a skill is wrong")
	}
	p.ok("o", "integrate", "claude")
	if read("CLAUDE.md") != claude {
		t.Error("the note was added twice")
	}
	p.ok("o", "integrate", "agents")
	if read("AGENTS.md") != agentText("note.md") {
		t.Errorf("AGENTS.md: %q", read("AGENTS.md"))
	}
	p.refused("usage", "o", "integrate", "nobody")
}

// The texts for agents must only mention commands and flags that exist.
func TestAgentTextsMatchCommands(t *testing.T) {
	p := newProject(t)
	command := regexp.MustCompile("`orv ([a-z]+)|(?m)^    (?:ORV_AGENT=\\S+ )?orv ([a-z]+)")
	flag := regexp.MustCompile(`--([a-z][a-z-]*)`)
	var help strings.Builder
	for name := range commands {
		help.WriteString(p.ok("o", name, "-h"))
	}
	count := 0
	err := fs.WalkDir(agentFiles, "agent", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		text := agentText(strings.TrimPrefix(path, "agent/"))
		for _, m := range command.FindAllStringSubmatch(text, -1) {
			count++
			if name := m[1] + m[2]; commands[name] == nil && name != "help" {
				t.Errorf("%s mentions `orv %s`, which doesn't exist", path, name)
			}
		}
		for _, m := range flag.FindAllStringSubmatch(text, -1) {
			if !regexp.MustCompile(`(?m)^  -` + m[1] + `\b`).MatchString(help.String()) {
				t.Errorf("%s mentions --%s, which doesn't exist", path, m[1])
			}
		}
		return nil
	})
	if err != nil || count < 20 {
		t.Errorf("only %d commands found in the texts (%v)", count, err)
	}
}

func TestProactive(t *testing.T) {
	p := newProject(t)
	level := func(p project) string {
		return regexp.MustCompile(`(?m)^\* (\w+)`).FindStringSubmatch(p.ok("o", "proactive"))[1]
	}
	if got := level(p); got != "medium" { // as in a log from before there were levels
		t.Errorf("without a choice: %s", got)
	}
	p.ok("o", "proactive", "high")
	if out := p.ok("o", "log"); level(p) != "high" || !strings.Contains(out, "o  set the proactiveness of agents to high\n") {
		t.Errorf("after a change: %s", out)
	}
	p.want("{\n  \"name\": \"Demo\",\n  \"proactive\": \"high\"\n}\n", "o", "proactive", "--json")
	p.refused(`unknown level "max"; use low, medium or high`, "o", "proactive", "max")
	p.refused("usage", "o", "proactive", "low", "high")

	entries := strings.Count(p.ok("o", "log"), "\n")
	p.ok("o", "proactive", "high")
	if got := strings.Count(p.ok("o", "log"), "\n"); got != entries {
		t.Error("setting the same level again was logged")
	}

	file := filepath.Join(t.TempDir(), "export")
	p.ok("o", "export", file)
	other := project{t, t.TempDir()}
	other.ok("o", "import", file)
	if got := level(other); got != "high" {
		t.Errorf("after import: %s", got)
	}
}

func TestAskLevel(t *testing.T) {
	for typed, want := range map[string]string{
		"\n": "medium", " High \n": "high", "max\n\x1b[A\nlow\nhigh\n": "low", "": "", "max\n": "",
	} {
		got, err := askLevel(bufio.NewReader(strings.NewReader(typed)))
		if got != want || (err == nil) != (want != "") {
			t.Errorf("typed %q: got %q, %v", typed, got, err)
		}
	}
}

func TestGuideFollowsLevel(t *testing.T) {
	p := newProject(t)
	guide := func(p project) string { return p.ok("a", "guide") }
	is := func(out, level string) bool {
		return strings.Count(out, "This project's level is **") == 1 && strings.HasSuffix(out, agentText("levels/"+level+".md"))
	}
	if !is(guide(p), "medium") || !is(guide(project{t, t.TempDir()}), "medium") { // also without a project
		t.Error("the guide should start with medium")
	}
	for _, l := range levels {
		p.ok("o", "proactive", l.Name)
		if out := guide(p); !is(out, l.Name) {
			t.Errorf("at %s the guide ends with %s", l.Name, out[max(0, len(out)-300):])
		}
		p.ok("o", "new", "One")
		p.ok("o", "new", "Two")
		if out := p.ok("a", "close", p.next()); !strings.Contains(out, "proactiveness is "+l.Name+": "+l.Next) {
			t.Errorf("closing at %s: %s", l.Name, out)
		}
		if out := p.ok(ownerName(), "close", p.next()); strings.Contains(out, "proactiveness") {
			t.Errorf("the owner is told what agents should do: %s", out)
		}
	}
	if out := p.ok("a", "list"); out != "" {
		t.Errorf("still open: %s", out)
	}
}

// next is the first issue that is ready.
func (p project) next() string {
	p.t.Helper()
	id, _, _ := strings.Cut(p.ok("o", "next"), " ")
	return id
}
