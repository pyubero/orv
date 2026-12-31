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
	{"medium", "agents go on with the other issues that are ready, and settle choices that are easy to undo",
		"go on with `orv next --start`, without asking, until no issue is ready"},
	{"high", "agents also work on another issue while a question waits for you",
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

// askSettings asks for each setting in d, and for the name only if askName is
// set. Just pressing Enter keeps what d has.
func askSettings(in *bufio.Reader, d projectData, askName bool) (projectData, error) {
	var err error
	if askName {
		d.Name, err = ask(in, "Project name", d.Name, func(answer string) (string, error) {
			return oneLine("project name", answer)
		})
		if err != nil {
			return d, err
		}
	}
	say("\nHow proactive should agents be?\n")
	sayLevels(d.Proactive)
	d.Proactive, err = ask(in, "Level", d.Proactive, func(answer string) (string, error) {
		answer = strings.ToLower(answer)
		if !isLevel(answer) {
			return "", unknownLevel(answer)
		}
		return answer, nil
	})
	if err != nil {
		return d, err
	}
	say("\n")
	open, err := ask(in, "Should agents open the dashboard when they start working?", yesNo(*d.AutoView), func(answer string) (string, error) {
		switch strings.ToLower(answer) {
		case "y", "yes":
			return yesNo(true), nil
		case "n", "no":
			return yesNo(false), nil
		}
		return "", errors.New("type yes or no")
	})
	d.AutoView = new(open == yesNo(true))
	return d, err
}

func yesNo(b bool) string {
	if b {
		return "yes"
	}
	return "no"
}

// ask repeats a question until check accepts the answer.
func ask(in *bufio.Reader, question, current string, check func(string) (string, error)) (string, error) {
	for {
		say("%s [%s]: ", question, current)
		answer, err := in.ReadString('\n')
		if err != nil {
			say("\n")
			return "", fmt.Errorf("no answer, so nothing was saved: %w", err)
		}
		if answer = strings.TrimSpace(answer); answer == "" {
			return current, nil
		}
		if answer, err = check(answer); err == nil {
			return answer, nil
		}
		note("%v", err)
	}
}

func cmdConfig(args []string) error {
	fs := newFlags("config")
	asJSON := jsonFlag(fs)
	if _, err := parse(fs, args, "config [--json]", 0); err != nil {
		return err
	}
	path, err := projectLog()
	if err != nil {
		return err
	}
	st, err := load()
	if err != nil {
		return err
	}
	now := projectData{Name: st.Name, Proactive: st.Proactive, AutoView: &st.AutoView}
	if *asJSON {
		return sayJSON(now)
	}
	say("Name:           %s\n", st.Name)
	for _, l := range levels {
		if l.Name == st.Proactive {
			say("Proactiveness:  %s: %s\n", l.Name, l.Means)
		}
	}
	if st.AutoView {
		say("Dashboard:      agents open it when they start working\n")
	} else {
		say("Dashboard:      agents leave it to you; `orv view` opens it\n")
	}
	if !hasAgentNote(projectDir(path)) {
		note("neither CLAUDE.md nor AGENTS.md has orv's note, so agents may not follow these settings; `orv integrate claude` or `orv integrate agents` adds it")
	}
	if !isTerminal(os.Stdin) {
		return nil
	}

	say("\nPress Enter to keep a value, or Ctrl-C to leave without saving.\n")
	d, err := askSettings(bufio.NewReader(os.Stdin), now, true)
	if err != nil {
		return err
	}
	// Only what was changed here, as the dashboard may have changed the rest meanwhile.
	d = d.changes(st)
	if d == (projectData{}) {
		say("Nothing changed.\n")
		return nil
	}
	if _, err := editProject(actor(), d); err != nil {
		return err
	}
	var saved []string
	if d.Name != "" {
		saved = append(saved, "the project is now called "+d.Name)
	}
	if d.Proactive != "" {
		saved = append(saved, "proactiveness is now "+d.Proactive)
	}
	if d.AutoView != nil {
		saved = append(saved, "agents "+map[bool]string{true: "now", false: "no longer"}[*d.AutoView]+" open the dashboard")
	}
	say("Saved: %s\n", strings.Join(saved, "; "))
	return nil
}

func hasAgentNote(dir string) bool {
	for _, name := range []string{"CLAUDE.md", "AGENTS.md"} {
		if text, err := os.ReadFile(filepath.Join(dir, name)); err == nil && strings.Contains(string(text), noteMark) {
			return true
		}
	}
	return false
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
	level, view, rules := defaultLevel, "auto", ""
	if st, err := load(); err == nil {
		level = st.Proactive
		if !st.AutoView {
			view = "manual"
		}
		for _, q := range st.rules() {
			rules += "- " + strings.ReplaceAll(q.ruleLine(), "\n", "\n  ") + "\n"
		}
		if rules != "" {
			rules = agentText("rules.md") + rules + "\n"
		}
	} else if !errors.Is(err, errNoProject) {
		return err
	}
	guide := strings.NewReplacer("{{dashboard}}\n", agentText("dashboard/"+view+".md"), "{{rules}}\n", rules).Replace(agentText("guide.md"))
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
