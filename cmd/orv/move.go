package main

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"
	"time"
)

func cmdExport(args []string) error {
	pos, err := parse(newFlags("export"), args, "export <file>", 1)
	if err != nil {
		return err
	}
	path, err := projectLog()
	if err != nil {
		return err
	}
	f, err := openLocked(path, os.O_RDONLY, syscall.LOCK_SH)
	if err != nil {
		return err
	}
	defer f.Close()
	data, err := io.ReadAll(f)
	if err != nil {
		return err
	}
	events, end, err := parseEvents(path, data)
	if err != nil {
		return err
	}
	st, err := checkProject(events)
	if err != nil {
		return err
	}
	if err := writeNew(pos[0], data[:end]); err != nil {
		return err
	}
	say("Saved %q to %s: %s\n", st.Name, pos[0], st.size())
	return nil
}

func cmdImport(args []string) error {
	pos, err := parse(newFlags("import"), args, "import <file>", 1)
	if err != nil {
		return err
	}
	data, err := os.ReadFile(pos[0])
	if err != nil {
		return err
	}
	events, end, err := parseEvents(pos[0], data)
	if err != nil {
		return err
	}
	if end != int64(len(data)) {
		return fmt.Errorf("%s is cut short; export it again", pos[0])
	}
	st, err := checkProject(events)
	if err != nil {
		return fmt.Errorf("%s can't be imported: %w", pos[0], err)
	}
	dir, err := newProjectDir()
	if err != nil {
		return err
	}
	state := filepath.Join(dir, stateDir)
	path := filepath.Join(state, logName)
	if info, err := os.Stat(path); err == nil {
		if info.Size() == 0 {
			return fmt.Errorf("an interrupted `orv init` left an empty %s; delete it and import again", path)
		}
		return fmt.Errorf("there is already an orv project in %s; nothing was imported", state)
	} else if !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if err := os.MkdirAll(state, 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(state, ".gitignore"), []byte("*\n"), 0o644); err != nil {
		return err
	}
	if err := writeNew(path, data); err != nil {
		return err
	}
	say("Set up %q in %s: %s\n", st.Name, state, st.size())
	return nil
}

func checkProject(events []Event) (*State, error) {
	if len(events) == 0 || events[0].Type != "project.created" {
		return nil, errors.New("it doesn't hold an orv project")
	}
	return rebuild(events)
}

func (st *State) size() string {
	return fmt.Sprintf("%d issues, %d questions, %d log entries", len(st.Issues), len(st.Questions), len(st.Events))
}

var link = os.Link // replaced in a test

// writeNew creates a file that appears complete or not at all, and never
// replaces one that exists.
func writeNew(path string, data []byte) error {
	tmp := filepath.Join(filepath.Dir(path), fmt.Sprintf(".orv-%d-%d.tmp", os.Getpid(), time.Now().UnixNano()))
	if err := createFile(tmp, data); err != nil {
		return err
	}
	defer os.Remove(tmp)
	// Unlike a rename, a link fails if something is already there.
	err := link(tmp, path)
	if err != nil && !errors.Is(err, fs.ErrExist) {
		// shortcut: FAT and exFAT have no hard links, so there a power cut can
		// leave half a file; use renameat2 if anyone runs into that.
		err = createFile(path, data)
	}
	if errors.Is(err, fs.ErrExist) {
		return fmt.Errorf("%s already exists; nothing was written", path)
	}
	return err
}

// createFile fails if the file exists, and removes it again if it can't be
// finished. Its permissions follow the user's umask.
func createFile(path string, data []byte) error {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	_, err = f.Write(data)
	if err == nil {
		err = f.Sync()
	}
	if err = errors.Join(err, f.Close()); err != nil {
		return errors.Join(err, os.Remove(path))
	}
	return nil
}
