package main

import (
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
