// Command orv keeps track of work done by AI agents for the person supervising it.
package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"
)

const usage = `Usage:
  orv init [name]   Set up orv in this folder`

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "orv:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 || args[0] == "help" || args[0] == "-h" || args[0] == "--help" {
		fmt.Println(usage)
		return nil
	}
	switch args[0] {
	case "init":
		return cmdInit(args[1:])
	}
	return fmt.Errorf("unknown command %q\n%s", args[0], usage)
}

func cmdInit(args []string) error {
	if len(args) > 1 || len(args) == 1 && strings.HasPrefix(args[0], "-") {
		return errors.New("usage: orv init [name]")
	}
	dir, err := os.Getwd()
	if err != nil {
		return err
	}
	existing, err := findLog(dir)
	if err != nil && !errors.Is(err, errNoProject) {
		return err
	}
	if existing != "" && filepath.Dir(filepath.Dir(existing)) != dir {
		fmt.Fprintf(os.Stderr, "Note: this folder is inside another orv project (%s). Commands run here will use the new one.\n", existing)
	}

	name := filepath.Base(dir)
	if len(args) == 1 {
		name = args[0]
	} else if isTerminal(os.Stdin) {
		fmt.Printf("Project name [%s]: ", name)
		answer, err := bufio.NewReader(os.Stdin).ReadString('\n')
		if err != nil {
			return fmt.Errorf("no project name read: %w", err)
		}
		if answer = strings.TrimSpace(answer); answer != "" {
			name = answer
		}
	}
	if name = strings.TrimSpace(name); name == "" {
		return errors.New("the project name can't be empty")
	}
	data, err := json.Marshal(map[string]string{"name": name})
	if err != nil {
		return err
	}
	if err := createLog(dir, Event{Actor: actor(), Type: "project.created", Data: data}); err != nil {
		return err
	}
	fmt.Printf("Set up %q in %s\n", name, filepath.Join(dir, stateDir))
	return nil
}

// actor names whoever is making a change. Agents rarely have a terminal, so
// one that forgets ORV_AGENT is not recorded as the project owner.
func actor() string {
	if name := strings.TrimSpace(os.Getenv("ORV_AGENT")); name != "" {
		return name
	}
	if !isTerminal(os.Stdin) {
		return "unknown-agent"
	}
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
