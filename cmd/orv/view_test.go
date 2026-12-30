package main

import (
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
)

func TestBackgroundDashboard(t *testing.T) {
	p := newProject(t)
	fakes := fakePrograms(t)
	// A browser stays open, and must not keep the server's place after it ends.
	browser := "#!/bin/sh\necho \"$1\" >>\"$0.log\"\nexec sleep 8\n"
	if err := os.WriteFile(filepath.Join(fakes, "xdg-open"), []byte(browser), 0o755); err != nil {
		t.Fatal(err)
	}
	run := func(desktop string, args ...string) string {
		t.Helper()
		cmd := exec.Command(os.Args[0], append([]string{"view"}, args...)...)
		cmd.Dir = p.dir
		cmd.Env = append(os.Environ(), "ORV_TEST_MAIN=1", "ORV_AGENT=a", noRaceSleep, "PATH="+fakes+":"+os.Getenv("PATH"), "DISPLAY="+desktop, "WAYLAND_DISPLAY=")
		out, err := cmd.CombinedOutput() // also fails to end if the server keeps the output open
		if err != nil {
			t.Errorf("view %q: %v %s", args, err, out)
		}
		return string(out)
	}
	t.Cleanup(func() { run("", "--stop") })
	start := func(desktop string) (address, out string) {
		t.Helper()
		out = run(desktop, "--background", "--port", "0")
		m := regexp.MustCompile(`^Dashboard: (http://127\.0\.0\.1:\d+)\n`).FindStringSubmatch(out)
		if m == nil {
			t.Fatalf("view --background printed %q", out)
		}
		return m[1], out
	}
	answers := func(address string) bool {
		res, err := http.Get(address)
		if err == nil {
			res.Body.Close()
		}
		return err == nil && res.StatusCode == 200
	}
	opened := func() string {
		data, _ := os.ReadFile(filepath.Join(fakes, "xdg-open.log")) // missing until the first time
		return string(data)
	}

	// Agents that start together share one server, and one browser opens.
	outs := make([]string, 8)
	var wg sync.WaitGroup
	for i := range outs {
		wg.Go(func() { outs[i] = run(":0", "--background", "--port", "0") })
	}
	wg.Wait()
	all := strings.Join(outs, "")
	address, _ := start(":0")
	if strings.Count(all, "Dashboard: "+address+"\n") != len(outs) || strings.Count(all, "opened a browser") != 1 || strings.Count(all, "already running") != len(outs)-1 {
		t.Errorf("starting together:\n%s", all)
	}
	if !answers(address) {
		t.Errorf("%s doesn't answer", address)
	}
	eventually(t, "the browser", func() bool { return opened() == address+"\n" })
	if out := run("", "--no-open"); !strings.Contains(out, address) || !strings.Contains(out, "already running") {
		t.Errorf("a dashboard in the terminal should give way: %s", out)
	}

	if out := run("", "--stop"); out != "Stopped the dashboard at "+address+"\n" || answers(address) {
		t.Errorf("stop: %s", out)
	}
	if out := run("", "--stop"); !strings.Contains(out, "No dashboard is running") {
		t.Errorf("stopping again: %s", out)
	}

	// Without a desktop, and then after a crash.
	address, out := start("")
	if !strings.Contains(out, "opened no browser") {
		t.Errorf("without a desktop: %s", out)
	}
	eventually(t, "the server", func() bool { return answers(address) })
	data, err := os.ReadFile(filepath.Join(p.dir, stateDir, viewName))
	pid, _ := strconv.Atoi(strings.Fields(string(data) + " 0")[0])
	if err != nil || pid < 2 {
		t.Fatalf("%q, %v", data, err)
	}
	syscall.Kill(pid, syscall.SIGKILL)
	eventually(t, "a new server after a crash", func() bool {
		_, out := start("")
		return strings.Contains(out, "Started it")
	})

	// It ends by itself when the project is deleted.
	address, _ = start("")
	eventually(t, "the last server", func() bool { return answers(address) })
	if err := os.RemoveAll(filepath.Join(p.dir, stateDir)); err != nil {
		t.Fatal(err)
	}
	eventually(t, "the end of the server", func() bool { return !answers(address) })
	p.ok("o", "init", "Again") // for the cleanup
	if got := opened(); strings.Count(got, "\n") != 1 {
		t.Errorf("the browser opened more than once: %s", got)
	}
}
