package main

import (
	"bufio"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

//go:embed agent
var agentFiles embed.FS

const noteMark = "<!-- orv:start -->"

// level has its full instructions for agents in agent/levels. Next is the
// reminder of them after closing an issue.
type level struct{ Name, Means, Next string }

// levels say how much agents do without being asked, from least to most.
var levels = []level{
	{"low", "agents do the issues you ask for, then stop",
		"do only what the user asked for, then stop and tell them what is ready"},
	{"medium", "agents then go on with the other issues that are ready",
		"go on with `orv next --start`, without asking, until no issue is ready"},
	{"high", "agents also settle small unclear points themselves, and work on while a question waits",
		"go on with `orv next --start`, without asking, until no issue is ready, also while a question waits"},
}

const defaultLevel = "medium"

func isLevel(name string) bool {
	for _, l := range levels {
		if l.Name == name {
			return true
		}
	}
	return false
}

func unknownLevel(name string) error {
	return fmt.Errorf("unknown level %q; use low, medium or high", name)
}

func sayLevels(current string) {
	for _, l := range levels {
		mark := " "
		if l.Name == current {
			mark = "*"
		}
		say("%s %-6s  %s\n", mark, l.Name, l.Means)
	}
}

// askLevel asks until it gets a level. Just pressing Enter picks the default.
func askLevel(in *bufio.Reader) (string, error) {
	say("\nHow proactive should agents be? You can change it later with `orv proactive`.\n")
	sayLevels(defaultLevel)
	for {
		fmt.Printf("Level [%s]: ", defaultLevel)
		answer, err := in.ReadString('\n')
		if err != nil {
			return "", fmt.Errorf("no level read: %w", err)
		}
		answer = strings.ToLower(strings.TrimSpace(answer))
		if answer == "" {
			return defaultLevel, nil
		}
		if isLevel(answer) {
			return answer, nil
		}
		say("Type low, medium or high.\n")
	}
}

func cmdProactive(args []string) error {
	const synopsis = "proactive [--json]\n       orv proactive low|medium|high"
	fs := newFlags("proactive")
	if len(args) == 0 || strings.HasPrefix(args[0], "-") {
		asJSON := jsonFlag(fs)
		if _, err := parse(fs, args, synopsis, 0); err != nil {
			return err
		}
		st, err := load()
		if err != nil {
			return err
		}
		if *asJSON {
			return sayJSON(projectData{Name: st.Name, Proactive: st.Proactive})
		}
		sayLevels(st.Proactive)
		return nil
	}
	pos, err := parse(fs, args, synopsis, 1)
	if err != nil {
		return err
	}
	st, err := setProactive(actor(), pos[0])
	if err != nil {
		return err
	}
	sayLevels(st.Proactive)
	return nil
}

func agentText(name string) string {
	data, err := agentFiles.ReadFile("agent/" + name)
	if err != nil {
		panic(err) // built into the program, so it can't be missing
	}
	return string(data)
}

func cmdGuide(args []string) error {
	if _, err := parse(newFlags("guide"), args, "guide", 0); err != nil {
		return err
	}
	level, view := defaultLevel, "auto"
	if st, err := load(); err == nil {
		level = st.Proactive
		if !st.AutoView {
			view = "manual"
		}
	} else if !errors.Is(err, errNoProject) {
		return err
	}
	guide := strings.Replace(agentText("guide.md"), "{{dashboard}}\n", agentText("dashboard/"+view+".md"), 1)
	say("%s%s", guide, agentText("levels/"+level+".md"))
	return nil
}

func cmdIntegrate(args []string) error {
	const synopsis = "integrate claude|agents"
	if len(args) == 0 {
		say(`orv integrate claude   adds this note to CLAUDE.md, and the skills to .claude/skills
orv integrate agents   adds this note to AGENTS.md, which many other agents read

%s
What is already in those files stays as it is.
`, agentText("note.md"))
		return nil
	}
	pos, err := parse(newFlags("integrate"), args, synopsis, 1)
	if err != nil {
		return err
	}
	path, err := projectLog()
	if err != nil {
		return err
	}
	dir := projectDir(path)
	switch pos[0] {
	case "claude":
		if err := addAgentNote(filepath.Join(dir, "CLAUDE.md")); err != nil {
			return err
		}
		return addSkills(filepath.Join(dir, ".claude", "skills"))
	case "agents":
		return addAgentNote(filepath.Join(dir, "AGENTS.md"))
	}
	return errors.New("usage: orv " + synopsis)
}

// addAgentNote only ever adds to the end of a file.
func addAgentNote(path string) error {
	current, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if strings.Contains(string(current), noteMark) {
		say("%s already has the note\n", path)
		return nil
	}
	text := agentText("note.md")
	if len(current) > 0 {
		text = "\n" + text
		if current[len(current)-1] != '\n' {
			text = "\n" + text
		}
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	_, err = f.WriteString(text)
	if err = errors.Join(err, f.Close()); err != nil {
		return err
	}
	say("Added a note to %s\n", path)
	return nil
}

func addSkills(dir string) error {
	entries, err := agentFiles.ReadDir("agent/skills")
	if err != nil {
		return err
	}
	for _, entry := range entries {
		text := agentText("skills/" + entry.Name() + "/SKILL.md")
		path := filepath.Join(dir, entry.Name(), "SKILL.md")
		current, err := os.ReadFile(path)
		switch {
		case err == nil && string(current) == text:
			say("%s is up to date\n", path)
			continue
		case err == nil:
			note("%s is different from this version's, so it was left alone; delete it and run this again to replace it", path)
			continue
		case !errors.Is(err, fs.ErrNotExist):
			return err
		}
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return err
		}
		if err := writeNew(path, []byte(text)); err != nil {
			return fmt.Errorf("adding a skill: %w", err)
		}
		say("Added %s\n", path)
	}
	return nil
}
