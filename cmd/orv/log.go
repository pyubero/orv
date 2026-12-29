package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"
	"time"
)

const (
	stateDir = ".orv"
	logName  = "log.jsonl"
)

var errNoProject = errors.New("no orv project here; run `orv init` first")

// Event is one line of the log. Everything orv knows is worked out from these.
type Event struct {
	Time  time.Time       `json:"time"`
	Actor string          `json:"actor"`
	Type  string          `json:"type"`
	Data  json.RawMessage `json:"data,omitempty"`
}

// findLog looks for a project in dir and then in each folder above it. At the
// top of an extra Git worktree it turns to the main checkout, so that all
// worktrees share one project.
func findLog(dir string) (string, error) {
	start := dir
	for {
		path := filepath.Join(dir, stateDir, logName)
		_, err := os.Stat(path)
		if err == nil {
			return path, nil
		}
		if !errors.Is(err, fs.ErrNotExist) && !errors.Is(err, syscall.ENOTDIR) {
			return "", err
		}
		// Worktrees and submodules have a .git file instead of a folder.
		if info, err := os.Stat(filepath.Join(dir, ".git")); err == nil && info.Mode().IsRegular() {
			if checkout, _ := mainCheckout(dir); checkout != "" {
				below, err := filepath.Rel(dir, start)
				if err != nil {
					return "", err
				}
				if path, err := findLog(filepath.Join(checkout, below)); !errors.Is(err, errNoProject) {
					return path, err
				}
			}
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", errNoProject
		}
		dir = parent
	}
}

// projectDir is the folder that a log belongs to.
func projectDir(log string) string { return filepath.Dir(filepath.Dir(log)) }

// createLog sets up a project in dir. An empty log left by an interrupted
// init counts as no project, so running init again finishes the job.
func createLog(dir string, first Event) error {
	state := filepath.Join(dir, stateDir)
	if err := os.MkdirAll(state, 0o755); err != nil {
		return err
	}
	path := filepath.Join(state, logName)
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return updateLog(path, func(events []Event) (Event, error) {
		if len(events) > 0 {
			return Event{}, fmt.Errorf("there is already an orv project in %s", state)
		}
		// Ignoring everything from inside keeps orv out of the project's own .gitignore.
		return first, os.WriteFile(filepath.Join(state, ".gitignore"), []byte("*\n"), 0o644)
	})
}

func readLog(path string) ([]Event, error) {
	f, err := openLocked(path, os.O_RDONLY, syscall.LOCK_SH)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	events, _, err := parseLog(f)
	if err == nil && len(events) == 0 {
		err = errNoProject
	}
	return events, err
}

// updateLog holds the lock while decide checks the current log and returns the
// event to add, so no other process can change anything in between.
func updateLog(path string, decide func([]Event) (Event, error)) (err error) {
	f, err := openLocked(path, os.O_RDWR, syscall.LOCK_EX)
	if err != nil {
		return err
	}
	defer f.Close()
	events, end, err := parseLog(f)
	if err != nil {
		return err
	}
	event, err := decide(events)
	if err != nil {
		return err
	}
	event.Time = time.Now().UTC()
	line, err := json.Marshal(event)
	if err != nil {
		return err
	}
	// Tidies away an unfinished last line, if a previous write was cut short.
	if err := f.Truncate(end); err != nil {
		return err
	}
	_, err = f.WriteAt(append(line, '\n'), end)
	if err == nil {
		err = f.Sync()
	}
	if err != nil {
		return errors.Join(fmt.Errorf("change not saved: %w", err), f.Truncate(end))
	}
	return nil
}

// openLocked waits for the lock. Closing the file releases it, as does the
// process ending for any reason.
func openLocked(path string, flag, lock int) (*os.File, error) {
	f, err := os.OpenFile(path, flag, 0)
	if err != nil {
		return nil, err
	}
	for {
		err = syscall.Flock(int(f.Fd()), lock)
		if err == nil {
			return f, nil
		}
		if err != syscall.EINTR {
			f.Close()
			return nil, fmt.Errorf("locking %s: %w", path, err)
		}
	}
}

// parseLog returns the finished events and the offset where they end. Text
// after the last newline is a write that never completed, so it is left out.
func parseLog(f *os.File) ([]Event, int64, error) {
	data, err := io.ReadAll(f)
	if err != nil {
		return nil, 0, err
	}
	return parseEvents(f.Name(), data)
}

func parseEvents(name string, data []byte) ([]Event, int64, error) {
	end := bytes.LastIndexByte(data, '\n') + 1
	var events []Event
	for line := range bytes.Lines(data[:end]) {
		var e Event
		err := json.Unmarshal(line, &e)
		if err == nil && e.Type == "" {
			err = errors.New("entry has no type")
		}
		if err != nil {
			return nil, 0, fmt.Errorf("%s is damaged at line %d, nothing was changed: %w", name, len(events)+1, err)
		}
		events = append(events, e)
	}
	return events, int64(end), nil
}
