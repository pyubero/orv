// Command orv keeps track of work done by AI agents for the person supervising it.
package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strings"
	"syscall"
	"unsafe"
)

const usage = `Usage:
  orv               What needs you, and where things stand
  orv init          Set up orv in this folder
  orv config        Show this project's settings, and change them
  orv view          Open the dashboard

  orv new           Create an issue
  orv list          List issues, with filters
  orv show          Show an issue with its questions, commits and history, or a question
  orv edit          Change an issue's title, text, labels, milestone or links
  orv next          Show the next issue that is ready to start
  orv start         Claim an issue
  orv note          Add a progress note to an issue
  orv close         Close an issue, saying what was done
  orv reopen        Reopen a closed issue, or put a claimed one back
  orv hold          Put an issue on hold, so that nobody starts it, or end the hold
  orv milestone     Create, list, close and reopen milestones

  orv ask           Ask the project owner something
  orv assume        Go ahead with a choice that is easy to undo, for the owner to review
  orv keep          Agree with what an agent finished, answered for you or chose itself
  orv questions     List questions and answers
  orv answer        Answer a question
  orv rule          Make an answer a rule for the whole project, or list the rules
  orv recheck       Create an issue to check work that may have relied on an old answer
  orv withdraw      Withdraw a question that no longer matters
  orv wait          Wait until a question is answered or withdrawn

  orv log           Show the full history
  orv report        Write a Markdown summary, or a detailed report
  orv export        Save the project to a file
  orv import        Load a project from a file

  orv guide         Show agents how to work with orv
  orv integrate     Tell agents about orv in CLAUDE.md or AGENTS.md
  orv proactive     Show or set how much agents do without being asked
  orv version       Show which version this is

Add -h to a command to see its flags. Commands that show something accept --json. Agents should set ORV_AGENT to their name.`

const unknownAgent = "unknown-agent"

var commands = map[string]func([]string) error{
	"init": cmdInit, "config": cmdConfig, "new": cmdNew, "list": cmdList, "show": cmdShow, "edit": cmdEdit,
	"next": cmdNext, "start": cmdStart, "note": cmdNote, "close": cmdClose,
	"reopen": cmdReopen, "hold": cmdHold, "milestone": cmdMilestone, "log": cmdLog,
	"ask": cmdAsk, "assume": cmdAssume, "keep": cmdKeep, "questions": cmdQuestions, "answer": cmdAnswer, "rule": cmdRule, "recheck": cmdRecheck, "wait": cmdWait, "withdraw": cmdWithdraw,
	"view": cmdView, "report": cmdReport, "export": cmdExport, "import": cmdImport,
	"version": cmdVersion, "guide": cmdGuide, "integrate": cmdIntegrate, "proactive": cmdProactive,
}

func main() {
	if err := run(os.Args[1:]); err != nil && !errors.Is(err, flag.ErrHelp) {
		fmt.Fprint(os.Stderr, clean("orv: "+err.Error()+"\n"))
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		return cmdStatus(nil)
	}
	if args[0] == "help" || args[0] == "-h" || args[0] == "--help" {
		fmt.Println(usage)
		return nil
	}
	if command, ok := commands[args[0]]; ok {
		return command(args[1:])
	}
	if strings.HasPrefix(args[0], "-") {
		return cmdStatus(args)
	}
	return fmt.Errorf("unknown command %q; see `orv help`", args[0])
}

// cmdVersion shows what Go recorded when building: the Git tag, or the commit
// and its date, with +dirty if there were uncommitted changes.
func cmdVersion(args []string) error {
	if _, err := parse(newFlags("version"), args, "version", 0); err != nil {
		return err
	}
	version := "(unknown version)"
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" {
		version = info.Main.Version
	}
	say("orv %s, built with %s for %s/%s\n", version, runtime.Version(), runtime.GOOS, runtime.GOARCH)
	return nil
}

// newProjectDir is the current folder, if a project can be set up in it.
func newProjectDir() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	// A project inside an extra worktree would be invisible to the others, and
	// lost with it.
	checkout, extra := mainCheckout(dir)
	if checkout != "" {
		if path, err := findLog(dir); err == nil {
			return "", fmt.Errorf("this worktree already shares the project in %s", filepath.Dir(path))
		}
		return "", fmt.Errorf("this is an extra Git worktree; run `orv init` in %s so that all worktrees share the project", checkout)
	}
	existing, err := findLog(dir)
	if err != nil && !errors.Is(err, errNoProject) {
		return "", err
	}
	if existing != "" && projectDir(existing) != dir {
		note("this folder is inside another orv project (%s). Commands run here will use the new one.", existing)
	}
	if extra {
		note("this repository has no main checkout, so its other worktrees won't see this project, and removing this worktree deletes it.")
	}
	return dir, nil
}

func cmdInit(args []string) error {
	if len(args) == 1 && (args[0] == "-h" || args[0] == "--help") {
		fmt.Println("Usage: orv init [name]")
		return nil
	}
	if len(args) > 1 || len(args) == 1 && strings.HasPrefix(args[0], "-") {
		return errors.New("usage: orv init [name]")
	}
	dir, err := newProjectDir()
	if err != nil {
		return err
	}
	state := filepath.Join(dir, stateDir)
	// createLog checks this too, but only after all the questions.
	if _, err := readLog(filepath.Join(state, logName)); err == nil {
		return fmt.Errorf("there is already an orv project in %s; `orv config` shows its settings and can change them", state)
	} else if !errors.Is(err, errNoProject) && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	d := projectData{Name: filepath.Base(dir)}
	if len(args) == 1 {
		d.Name = args[0]
	}
	if d.Name, err = oneLine("project name", d.Name); err != nil {
		return err
	}
	if isTerminal(os.Stdin) {
		say("Press Enter to keep a value. You can change them later with `orv config`.\n")
		d.Proactive, d.AutoView = defaultLevel, new(true)
		if d, err = askSettings(bufio.NewReader(os.Stdin), d, len(args) == 0); err != nil {
			return err
		}
	}
	who, err := oneLine("name in ORV_AGENT", actor())
	if err != nil {
		return err
	}
	data, err := json.Marshal(d)
	if err != nil {
		return err
	}
	if err := createLog(dir, Event{Actor: who, Type: "project.created", Data: data}); err != nil {
		return err
	}
	say("Set up %q in %s\n", d.Name, state)
	return nil
}

// actor names whoever is making a change. Agents rarely have a terminal, so
// one that forgets ORV_AGENT is not recorded as the project owner.
func actor() string {
	if name := strings.TrimSpace(os.Getenv("ORV_AGENT")); name != "" {
		return name
	}
	if !isTerminal(os.Stdin) {
		return unknownAgent
	}
	return ownerName()
}

func ownerName() string {
	if out, err := exec.Command("git", "config", "user.name").Output(); err == nil {
		if name := strings.TrimSpace(string(out)); name != "" {
			return name
		}
	}
	if name := os.Getenv("USER"); name != "" {
		return name
	}
	return "owner"
}

func isTerminal(f *os.File) bool {
	var t syscall.Termios
	_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, f.Fd(), syscall.TCGETS, uintptr(unsafe.Pointer(&t)))
	return errno == 0
}
