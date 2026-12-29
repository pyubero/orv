package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// Race builds otherwise sleep for a second whenever a process ends.
const noRaceSleep = "GORACE=atexit_sleep_ms=0"

// The test binary doubles as orv, so tests can start real processes.
func TestMain(m *testing.M) {
	if path := os.Getenv("ORV_TEST_APPEND"); path != "" {
		for range 10 {
			if err := appendCount(path); err != nil {
				os.Stderr.WriteString(err.Error())
				os.Exit(1)
			}
		}
		os.Exit(0)
	}
	if os.Getenv("ORV_TEST_MAIN") != "" {
		main()
		os.Exit(0)
	}
	os.Exit(m.Run())
}

// appendCount records how many events it saw, which repeats if two writers overlap.
func appendCount(path string) error {
	return updateLog(path, func(events []Event) (Event, error) {
		return Event{Actor: "t", Type: "count", Data: json.RawMessage(strconv.Itoa(len(events)))}, nil
	})
}

func newLog(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := createLog(dir, Event{Actor: "t", Type: "project.created"}); err != nil {
		t.Fatal(err)
	}
	return filepath.Join(dir, stateDir, logName)
}

func mustRead(t *testing.T, path string) []Event {
	t.Helper()
	events, err := readLog(path)
	if err != nil {
		t.Fatal(err)
	}
	return events
}

func TestSimultaneousWriters(t *testing.T) {
	path := newLog(t)
	var cmds []*exec.Cmd
	var outs []*bytes.Buffer
	for range 20 {
		cmd, out := exec.Command(os.Args[0]), new(bytes.Buffer)
		cmd.Env = append(os.Environ(), "ORV_TEST_APPEND="+path, noRaceSleep)
		cmd.Stderr = out
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		cmds, outs = append(cmds, cmd), append(outs, out)
	}
	for i, cmd := range cmds {
		if err := cmd.Wait(); err != nil {
			t.Errorf("%v: %s", err, outs[i])
		}
	}
	events := mustRead(t, path)
	if len(events) != 201 {
		t.Fatalf("got %d events, want 201", len(events))
	}
	for i, e := range events[1:] {
		if string(e.Data) != strconv.Itoa(i+1) {
			t.Fatalf("event %d was written by a process that saw %s events", i+1, e.Data)
		}
	}
}

func TestInterruptedWrite(t *testing.T) {
	path := newLog(t)
	if err := appendCount(path); err != nil {
		t.Fatal(err)
	}
	kept, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := appendCount(path); err != nil {
		t.Fatal(err)
	}
	full, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	// The padding leaves more behind than the next entry can cover by itself.
	full = append(full[:len(full)-1], bytes.Repeat([]byte("x"), 100)...)
	for cut := len(kept); cut <= len(full); cut++ {
		if err := os.WriteFile(path, full[:cut], 0o644); err != nil {
			t.Fatal(err)
		}
		if n := len(mustRead(t, path)); n != 2 {
			t.Fatalf("cut at %d: read %d events, want 2", cut, n)
		}
		if err := appendCount(path); err != nil {
			t.Fatalf("cut at %d: %v", cut, err)
		}
		now, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if n := len(mustRead(t, path)); n != 3 || !bytes.HasPrefix(now, kept) {
			t.Fatalf("cut at %d: earlier entries changed, or %d events instead of 3", cut, n)
		}
		if !bytes.HasSuffix(now, []byte("}\n")) {
			t.Fatalf("cut at %d: the unfinished line was left behind", cut)
		}
	}
}

func TestDamageIsReportedNotRepaired(t *testing.T) {
	path := newLog(t)
	for _, bad := range []string{"not json\n", "{}\n", "\n"} {
		good, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		damaged := append([]byte(bad), good...)
		if err := os.WriteFile(path, damaged, 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := readLog(path); err == nil || !strings.Contains(err.Error(), "line 1") {
			t.Errorf("%q: read gave %v", bad, err)
		}
		if err := appendCount(path); err == nil {
			t.Errorf("%q: write was accepted", bad)
		}
		if now, _ := os.ReadFile(path); !bytes.Equal(now, damaged) {
			t.Errorf("%q: the file was changed", bad)
		}
		if err := os.WriteFile(path, good, 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func TestRefusedChangeWritesNothing(t *testing.T) {
	path := newLog(t)
	before, _ := os.ReadFile(path)
	refusal := errors.New("no")
	err := updateLog(path, func([]Event) (Event, error) { return Event{}, refusal })
	if !errors.Is(err, refusal) {
		t.Fatalf("got %v", err)
	}
	if after, _ := os.ReadFile(path); !bytes.Equal(before, after) {
		t.Fatal("the file was changed")
	}
}

func TestInit(t *testing.T) {
	dir := t.TempDir()
	orv := func(dir, agent string, args ...string) (string, error) {
		cmd := exec.Command(os.Args[0], args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "ORV_TEST_MAIN=1", "ORV_AGENT="+agent, noRaceSleep)
		out, err := cmd.CombinedOutput()
		return string(out), err
	}
	path := filepath.Join(dir, stateDir, logName)

	// An init that stopped before its first entry must not block the next one.
	if err := os.Mkdir(filepath.Join(dir, stateDir), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := readLog(path); !errors.Is(err, errNoProject) {
		t.Fatalf("empty log: got %v", err)
	}
	if out, err := orv(dir, "", "init", "My app"); err != nil {
		t.Fatal(out)
	}
	e := mustRead(t, path)[0]
	if e.Actor != "unknown-agent" || string(e.Data) != `{"name":"My app"}` || e.Time.IsZero() {
		t.Fatalf("got %+v", e)
	}
	ignore := filepath.Join(dir, stateDir, ".gitignore")
	if got, _ := os.ReadFile(ignore); string(got) != "*\n" {
		t.Fatalf(".gitignore holds %q", got)
	}
	if err := os.WriteFile(ignore, []byte("edited"), 0o644); err != nil {
		t.Fatal(err)
	}
	before, _ := os.ReadFile(path)
	if out, err := orv(dir, "", "init", "Other"); err == nil || !strings.Contains(out, "already") {
		t.Fatalf("second init: %v %s", err, out)
	}
	if after, _ := os.ReadFile(path); !bytes.Equal(before, after) {
		t.Fatal("second init changed the log")
	}
	if got, _ := os.ReadFile(ignore); string(got) != "edited" {
		t.Fatal("second init changed .gitignore")
	}

	sub := filepath.Join(dir, "a", "b")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	if found, err := findLog(sub); err != nil || found != path {
		t.Fatalf("from a subfolder: %q %v", found, err)
	}
	if out, err := orv(sub, "backend", "init"); err != nil || !strings.Contains(out, "inside another") {
		t.Fatalf("nested init: %v %s", err, out)
	}
	e = mustRead(t, filepath.Join(sub, stateDir, logName))[0]
	if e.Actor != "backend" || string(e.Data) != `{"name":"b"}` {
		t.Fatalf("got %+v", e)
	}
}
