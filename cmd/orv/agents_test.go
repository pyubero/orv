package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"testing"
	"unsafe"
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

func TestAskSettings(t *testing.T) {
	now := projectData{Name: "App", Proactive: "high", AutoView: new(true)}
	for typed, want := range map[string]string{
		"\n\n\n":                           "App high yes",
		" New app \n Low \n N \n":          "New app low no",
		"\x1b[A\nB\nmax\nlow\nmaybe\nno\n": "B low no",
		"":                                 "",
		"New\n":                            "",
		"New\nlow\n":                       "",
		"New\nlow\nn":                      "", // no Enter
	} {
		d, err := askSettings(bufio.NewReader(strings.NewReader(typed)), now, true)
		got := ""
		if err == nil {
			got = d.Name + " " + d.Proactive + " " + yesNo(*d.AutoView)
		}
		if got != want {
			t.Errorf("typed %q: got %q, %v; want %q", typed, got, err, want)
		}
	}
}

// terminal runs orv in a terminal of its own. Each time orv asks something, it
// types what answer returns and presses Enter; an empty answer still does.
func (p project) terminal(answer func(n int) string, args ...string) (string, error) {
	p.t.Helper()
	fail := func(err error) {
		p.t.Helper()
		if err != nil {
			p.t.Fatal(err)
		}
	}
	ours, err := os.OpenFile("/dev/ptmx", os.O_RDWR|syscall.O_NOCTTY, 0)
	fail(err)
	defer ours.Close()
	var number, locked int32
	for request, value := range map[uintptr]*int32{syscall.TIOCGPTN: &number, syscall.TIOCSPTLCK: &locked} {
		if _, _, errno := syscall.Syscall(syscall.SYS_IOCTL, ours.Fd(), request, uintptr(unsafe.Pointer(value))); errno != 0 {
			p.t.Fatal(errno)
		}
	}
	theirs, err := os.OpenFile(fmt.Sprintf("/dev/pts/%d", number), os.O_RDWR|syscall.O_NOCTTY, 0)
	fail(err)
	cmd := exec.Command(os.Args[0], args...)
	cmd.Dir = p.dir
	cmd.Env = append(os.Environ(), "ORV_TEST_MAIN=1", "ORV_AGENT=o", noRaceSleep)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = theirs, theirs, theirs
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true, Setctty: true} // so that Ctrl-C reaches it
	fail(cmd.Start())
	theirs.Close()
	out, buf := "", make([]byte, 4096)
	for asked := 0; ; {
		n, err := ours.Read(buf)
		if err != nil { // it has ended
			break
		}
		out += string(buf[:n])
		if strings.HasSuffix(out, "]: ") {
			if asked == 10 {
				cmd.Process.Kill()
				p.t.Errorf("orv %q keeps asking", args)
			}
			_, err := ours.WriteString(answer(asked) + "\n")
			fail(err)
			asked++
		}
	}
	return strings.ReplaceAll(out, "\r\n", "\n"), cmd.Wait()
}

func typing(answers ...string) func(int) string {
	return func(n int) string {
		if n < len(answers) {
			return answers[n]
		}
		return ""
	}
}

func TestConfig(t *testing.T) {
	p := newProject(t)
	log := func() string { return p.ok("o", "log") }
	const integrate = "neither CLAUDE.md nor AGENTS.md"
	if out := p.ok("o", "config"); !strings.Contains(out, integrate) || strings.Contains(out, "[Demo]") {
		t.Errorf("without a terminal: %s", out)
	}
	p.ok("o", "integrate", "agents")
	const shown = `Name:           Demo
Proactiveness:  medium: agents go on with the other issues that are ready, and settle choices that are easy to undo
Dashboard:      agents open it when they start working
`
	p.want(shown, "o", "config")
	p.want("{\n  \"name\": \"Demo\",\n  \"proactive\": \"medium\",\n  \"auto_view\": true\n}\n", "o", "config", "--json")

	before := log()
	if out, err := p.terminal(typing(), "config"); err != nil || !strings.HasSuffix(out, "Nothing changed.\n") || log() != before {
		t.Errorf("only Enter: %v\n%s", err, out)
	}
	for _, stop := range []string{"\x03", "\x04"} { // Ctrl-C and Ctrl-D
		if out, err := p.terminal(typing("Other", "high", stop), "config"); err == nil || log() != before {
			t.Errorf("stopped with %q: %v\n%s", stop, err, out)
		}
	}

	const talk = shown + `
Press Enter to keep a value, or Ctrl-C to leave without saving.
Project name [Demo]: 

How proactive should agents be?
  low     agents do the issues you ask for, then stop
* medium  agents go on with the other issues that are ready, and settle choices that are easy to undo
  high    agents also work on another issue while a question waits for you
Level [medium]: max
Note: unknown level "max"; use low, medium or high
Level [medium]: high

Should agents open the dashboard when they start working? [yes]: no
Saved: proactiveness is now high; agents no longer open the dashboard
`
	if out, err := p.terminal(typing("", "max", "high", "no"), "config"); err != nil || out != talk {
		t.Errorf("%v\n got %q\nwant %q", err, out, talk)
	}
	if got := strings.TrimPrefix(log(), before); strings.Count(got, "\n") != 1 || !strings.HasSuffix(got, "  o  set the proactiveness of agents to high; told agents not to open the dashboard\n") {
		t.Errorf("log: %q", got)
	}

	// The level changes in the dashboard while the questions are open.
	before = log()
	out, err := p.terminal(func(n int) string {
		if n == 1 {
			p.ok("o", "proactive", "low")
		}
		return typing("New")(n)
	}, "config")
	if err != nil || !strings.HasSuffix(out, "Saved: the project is now called New\n") {
		t.Errorf("%v\n%s", err, out)
	}
	p.want("{\n  \"name\": \"New\",\n  \"proactive\": \"low\",\n  \"auto_view\": false\n}\n", "o", "config", "--json")
	project{t, t.TempDir()}.refused("run `orv init` first", "o", "config")
}

func TestInitInTerminal(t *testing.T) {
	t.Parallel()
	p := project{t, t.TempDir()}
	if out, err := p.terminal(typing("My app", "\x04"), "init"); err == nil || !strings.Contains(out, "nothing was saved") {
		t.Errorf("stopped halfway: %v\n%s", err, out)
	}
	if entries, _ := os.ReadDir(p.dir); len(entries) != 0 {
		t.Errorf("stopping halfway left %v", entries)
	}
	if out, err := p.terminal(typing("My app", "low", "n"), "init"); err != nil || !strings.Contains(out, `Set up "My app"`) {
		t.Errorf("%v\n%s", err, out)
	}
	p.want("{\n  \"name\": \"My app\",\n  \"proactive\": \"low\",\n  \"auto_view\": false\n}\n", "o", "config", "--json")
	if out := p.ok("o", "log"); !strings.HasSuffix(out, "created project My app, with low proactiveness; told agents not to open the dashboard\n") {
		t.Errorf("log: %s", out)
	}
	if out, err := p.terminal(typing(), "init"); err == nil || strings.Contains(out, "]: ") || !strings.Contains(out, "`orv config`") {
		t.Errorf("a second init should refuse before asking: %v\n%s", err, out)
	}
	named := project{t, t.TempDir()}
	if out, err := named.terminal(typing("high"), "init", "Named"); err != nil || strings.Contains(out, "Project name") {
		t.Errorf("%v\n%s", err, out)
	}
	named.want("{\n  \"name\": \"Named\",\n  \"proactive\": \"high\",\n  \"auto_view\": true\n}\n", "o", "config", "--json")
}

// set adds an entry that changes settings, as `orv config` does.
func (p project) set(data string) {
	p.t.Helper()
	err := updateLog(filepath.Join(p.dir, stateDir, logName), func([]Event) (Event, error) {
		return Event{Actor: "o", Type: "project.edited", Data: json.RawMessage(data)}, nil
	})
	if err != nil {
		p.t.Fatal(err)
	}
}

func TestSettingsChangeAlone(t *testing.T) {
	p := newProject(t)
	check := func(p project, name, level string, autoView bool) {
		t.Helper()
		st, err := rebuild(mustRead(t, filepath.Join(p.dir, stateDir, logName)))
		if err != nil {
			t.Fatal(err)
		}
		if st.Name != name || st.Proactive != level || st.AutoView != autoView {
			t.Errorf("got %q, %s, %v; want %q, %s, %v", st.Name, st.Proactive, st.AutoView, name, level, autoView)
		}
	}
	check(p, "Demo", "medium", true)
	p.set(`{"name":"New"}`)
	check(p, "New", "medium", true)
	p.set(`{"auto_view":false}`)
	check(p, "New", "medium", false)
	p.ok("o", "proactive", "low")
	check(p, "New", "low", false)
	p.set(`{"name":"Newer","proactive":"high","auto_view":true}`)
	check(p, "Newer", "high", true)
	out := p.ok("o", "log")
	for _, want := range []string{
		"o  renamed the project to New\n",
		"o  told agents not to open the dashboard\n",
		"o  set the proactiveness of agents to low\n",
		"o  renamed the project to Newer; set the proactiveness of agents to high; told agents to open the dashboard\n",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("the log lacks %q:\n%s", want, out)
		}
	}

	p.set(`{"auto_view":false}`)
	file := filepath.Join(t.TempDir(), "export")
	p.ok("o", "export", file)
	other := project{t, t.TempDir()}
	other.ok("o", "import", file)
	check(other, "Newer", "high", false)
}

func TestGuideFollowsDashboardSetting(t *testing.T) {
	p := newProject(t)
	has := func(yes, no string) {
		t.Helper()
		out := p.ok("a", "guide")
		if !strings.Contains(out, "## The dashboard\n\n"+agentText("dashboard/"+yes+".md")+"\n## ") ||
			strings.Contains(out, agentText("dashboard/"+no+".md")) || strings.Contains(out, "{{") {
			t.Errorf("the guide should have the text for %s:\n%s", yes, out[:min(len(out), 1200)])
		}
	}
	has("auto", "manual")
	p.set(`{"auto_view":false}`)
	has("manual", "auto")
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
