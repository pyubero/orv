package main

import (
	"bufio"
	"fmt"
	"io"
	"math"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

// fakePrograms returns a folder with programs that only write down what they
// were given, to stand in for the ones that show something on the desktop.
func fakePrograms(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	const fake = "#!/bin/sh\nprintf '%s\\n' \"$@\" >>\"$0.log\"\n"
	for _, name := range []string{"notify-send", "xdg-open"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(fake), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// serve starts a real dashboard on a free port and returns its address.
func (p project) serve() string {
	p.t.Helper()
	address, _ := p.view()
	return address
}

// view also returns a folder with what the dashboard writes to its terminal,
// and what it gives to notify-send. That one is always a fake, so that tests
// never show anything on a real desktop.
func (p project) view() (address, dir string) {
	p.t.Helper()
	dir = fakePrograms(p.t)
	terminal, err := os.Create(filepath.Join(dir, "terminal"))
	if err != nil {
		p.t.Fatal(err)
	}
	cmd := exec.Command(os.Args[0], "view", "--port", "0", "--no-open")
	cmd.Dir = p.dir
	cmd.Env = append(os.Environ(), "ORV_TEST_MAIN=1", noRaceSleep, "PATH="+dir+":"+os.Getenv("PATH"), "DISPLAY=:0")
	out, err := cmd.StdoutPipe()
	if err != nil {
		p.t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		p.t.Fatal(err)
	}
	p.t.Cleanup(func() { cmd.Process.Kill(); cmd.Wait(); terminal.Close() })
	lines := bufio.NewReader(out)
	line, err := lines.ReadString('\n')
	address, ok := strings.CutPrefix(strings.TrimSpace(line), "Dashboard: ")
	if err != nil || !ok || !strings.HasPrefix(address, "http://127.0.0.1:") {
		p.t.Fatalf("view printed %q (%v)", line, err)
	}
	go io.Copy(terminal, lines)
	return address, dir
}

func TestNewQuestionsAreAnnounced(t *testing.T) {
	p := newProject(t)
	p.ok("a", "ask", "Asked before?")
	_, dir := p.view()
	wrote := func(name string) string {
		data, _ := os.ReadFile(filepath.Join(dir, name)) // missing until the first notice
		return string(data)
	}
	p.ok("a", "ask", `Is <b>C:\new & co</b> fine?`, "--option", "Yes", "--option", "No")
	want := "--app-name=orv\n--\nDemo: a question from a\n" + `Is &lt;b&gt;C:\\new &amp; co&lt;/b&gt; fine?` + "\n"
	eventually(t, "the first notice", func() bool { return wrote("notify-send.log") == want })
	p.ok("o", "answer", "q-2", "Yes")
	p.ok("b", "ask", "--kind", "approval", "--", "-Add a library?")
	want += "--app-name=orv\n--\nDemo: a question from b\n-Add a library?\n"
	eventually(t, "the second notice", func() bool { return wrote("notify-send.log") == want })

	eventually(t, "the terminal", func() bool { return strings.Contains(wrote("terminal"), "orv answer q-3 ") })
	terminal := wrote("terminal")
	for _, text := range []string{`Is <b>C:\new & co</b> fine?`, "2. No", "orv answer q-2 ", "-Add a library?", "orv answer q-3 "} {
		if strings.Count(terminal, text) != 1 {
			t.Errorf("the terminal doesn't show %q once: %s", text, terminal)
		}
	}
	if strings.Contains(terminal, "Asked before?") {
		t.Errorf("the terminal shows an old question: %s", terminal)
	}
}

func fetch(t *testing.T, method, url, host string) (int, http.Header, string) {
	t.Helper()
	req, err := http.NewRequest(method, url, nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Host = host
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	return res.StatusCode, res.Header, string(body)
}

var allPages = []string{
	"/", "/issues", "/issues?status=all", "/issues/orv-1", "/issues/orv-2", "/questions",
	"/questions/q-1", "/questions/q-2", "/questions/q-3", "/milestones", "/activity", "/issues/new", "/issues/orv-1/edit", "/board", "/graph",
}

func TestPages(t *testing.T) {
	p := newProject(t)
	p.ok("o", "new", "Store accounts", "--label", "backend", "--milestone", "v0.1", "--text", "Blocks orv-2, not orv-77")
	p.ok("o", "new", "Login screen", "--after", "1")
	askDatabase(p)
	p.ok("a", "ask", "Which colour?")
	p.ok(ownerName(), "answer", "q-2", "Green", "--note", "Dark green")
	address := p.serve()
	for path, wants := range map[string][]string{
		"/":                     {"1 question needs you", "Which database", "<strong>0 of 2</strong> issues closed", "v0.1", `<span class="quiet">orv -</span> Demo</a>`},
		"/issues":               {"Store accounts", "blocked by q-1", "blocked by orv-1"},
		"/board":                {"Open <span class=\"count\">2</span>", "blocked by q-1", "None"},
		"/graph":                {"Store accounts", "blocked by q-1", "Answered", "0 of 1 closed", "No milestone"},
		"/issues?label=backend": {"Store accounts"},
		"/issues?status=closed": {"No issues match"},
		"/issues/orv-1":         {`Blocks <a href="/issues/orv-2">orv-2</a>, not orv-77`, "Which database", "History"},
		"/questions/q-1":        {`SQLite <span class="badge recommended">Recommended</span><span class="meta">no server to run</span>`, "Send answer", "The spec doesn&#39;t name one"},
		"/questions/q-2":        {"Green", "Dark green", "Answered by " + ownerName()},
		"/milestones":           {"0 of 1 closed"},
		"/activity":             {`answered <a href="/questions/q-2">q-2</a>: Green`},
		"/style.css":            {"--accent"},
	} {
		status, _, body := fetch(t, "GET", address+path, "")
		if status != 200 {
			t.Errorf("%s: status %d", path, status)
		}
		for _, want := range wants {
			if !strings.Contains(body, want) {
				t.Errorf("%s lacks %q:\n%s", path, want, body)
			}
		}
	}
	if _, _, body := fetch(t, "GET", address+"/issues?label=backend", ""); strings.Contains(body, "Login screen") {
		t.Error("the label filter let another issue through")
	}
	for _, path := range []string{"/nope", "/issues/orv-9", "/issues/none", "/issues/x", "/questions/q-9"} {
		if status, _, _ := fetch(t, "GET", address+path, ""); status != 404 {
			t.Errorf("%s: status %d, want 404", path, status)
		}
	}
	// A failed request must not affect later ones to the same page.
	if status, _, body := fetch(t, "GET", address+"/issues/orv-1", ""); status != 200 || !strings.Contains(body, "History") {
		t.Errorf("after a 404 the issue page gave status %d", status)
	}
	p.ok("o", "new", "Added later")
	if _, _, body := fetch(t, "GET", address+"/issues", ""); !strings.Contains(body, "Added later") {
		t.Error("a new issue doesn't show")
	}
}

func TestAgentTextStaysText(t *testing.T) {
	p := newProject(t)
	const evil = `<script>alert(1)</script><img src=x onerror=alert(1)>"' orv-1`
	p.ok(evil, "new", evil, "--text", evil, "--label", evil, "--milestone", evil)
	p.ok(evil, "new", "Second", "--after", "1")
	p.ok(evil, "start", "1")
	p.ok(evil, "note", "1", evil)
	p.ok(evil, "ask", evil, "--issue", "1", "--why", evil, "--option", evil, "--recommend", "1", "--blocking")
	p.ok(evil, "ask", evil)
	p.ok(evil, "answer", "q-2", evil, "--note", evil)
	p.ok(evil, "ask", evil)
	p.ok(evil, "withdraw", "q-3", "--note", evil)
	address := p.serve()
	for _, path := range allPages {
		status, _, body := fetch(t, "GET", address+path, "")
		if status != 200 || strings.Count(body, "<script") != 1 || strings.Contains(body, "<img") {
			t.Errorf("%s (status %d) let markup through:\n%s", path, status, body)
		}
	}
}

func TestOnlyThisMachineAndNothingElse(t *testing.T) {
	p := newProject(t)
	p.ok("o", "new", "Work")
	p.ok("o", "new", "More")
	p.ok("o", "ask", "One?")
	p.ok("o", "ask", "Two?")
	address := p.serve()
	port := address[strings.LastIndex(address, ":"):]
	for host, want := range map[string]int{
		"127.0.0.1" + port: 200, "localhost" + port: 200, "localhost": 200,
		"evil.example" + port: 403, "127.0.0.1.evil.example" + port: 403, "evil.example": 403,
	} {
		status, _, body := fetch(t, "GET", address+"/", host)
		if status != want || want == 403 && strings.Contains(body, "Demo") {
			t.Errorf("host %s: status %d, want %d", host, status, want)
		}
	}
	external := regexp.MustCompile(`(?i)(https?:)?//[a-z]|<script[^>]*>[^<]|<script src="[^/]|style=|\son[a-z]+=`)
	for _, path := range append(allPages, "/style.css", "/live.js") {
		_, header, body := fetch(t, "GET", address+path, "")
		if found := external.FindString(body); found != "" {
			t.Errorf("%s contains %q", path, found)
		}
		if !strings.HasPrefix(header.Get("Content-Security-Policy"), "default-src 'none'; style-src 'self'; script-src 'self'; connect-src 'self';") {
			t.Errorf("%s: policy %q", path, header.Get("Content-Security-Policy"))
		}
	}
}

func TestHistoryWording(t *testing.T) {
	p := newProject(t)
	p.ok("o", "new", "First")
	p.ok("o", "new", "<Second>", "--text", "Story", "--label", "b", "--label", "a", "--milestone", "v1", "--parent", "1")
	p.ok("o", "edit", "2", "--title", "Other", "--text", "New", "--unlabel", "a", "--unlabel", "b", "--milestone", "none", "--parent", "none", "--after", "1")
	p.ok("o", "edit", "2", "--not-after", "1", "--parent", "1")
	p.ok("a", "note", "1", "One line\nand <another>")
	f, err := os.OpenFile(p.dir+"/.orv/log.jsonl", os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	f.WriteString(`{"time":"2020-06-15T12:00:00Z","actor":"o","type":"issue.closed","data":{"id":"orv-2"}}` + "\n")
	f.Close()
	address := p.serve()
	_, _, body := fetch(t, "GET", address+"/activity", "")
	const one, two = `<a href="/issues/orv-1">orv-1</a>`, `<a href="/issues/orv-2">orv-2</a>`
	for _, want := range []string{
		"o created " + one + ": First</p>\n</div>",
		"o created " + two + `: &lt;Second&gt;</p>` + "\n" + `<p class="meta">labels: a, b · milestone: v1 · part of ` + one + "</p>",
		"o edited " + two + "</p>\n" + `<p class="meta">new title: Other · new description · no labels · no milestone · part of no other issue · waits for ` + one + "</p>",
		`<p class="meta">part of ` + one + " · waits for nothing</p>",
		"a noted on " + one + "</p>\n" + `<p class="text note">One line` + "\nand &lt;another&gt;</p>",
		">" + time.Now().Format("2 Jan "), `title="2020-06-15 `, ">15 Jun 2020 ",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("no %q in:\n%s", want, body)
		}
	}
	status, header, _ := fetch(t, "GET", address+"/icon.svg", "")
	if status != 200 || header.Get("Content-Type") != "image/svg+xml" || !strings.Contains(header.Get("Content-Security-Policy"), "; img-src 'self';") {
		t.Errorf("the icon: status %d, headers %v", status, header)
	}
}

func TestSavedTheme(t *testing.T) {
	address := newProject(t).serve()
	for saved, want := range map[string]string{"": "Ink", "Ink": "Ink", "Ember": "Ember", "Tide": "Tide", "Light": "Light", "Mauve": "Ink", "ember": "Ink"} {
		for _, path := range []string{"/", "/nowhere"} {
			r, err := http.NewRequest("GET", address+path, nil)
			if err != nil {
				t.Fatal(err)
			}
			r.Header.Set("Cookie", "orv-theme="+saved)
			response, err := http.DefaultClient.Do(r)
			if err != nil {
				t.Fatal(err)
			}
			data, err := io.ReadAll(response.Body)
			response.Body.Close()
			if err != nil {
				t.Fatal(err)
			}
			body := string(data)
			if !strings.Contains(body, `<html lang="en" data-theme="`+want+`">`) || !strings.Contains(body, "<option selected>"+want+"</option>") || strings.Contains(body, "Mauve") {
				t.Errorf("%s with %q saved doesn't use %s:\n%s", path, saved, want, body)
			}
		}
	}
}

// Every theme sets the same colours, and text on them is readable.
func TestThemeColours(t *testing.T) {
	css, err := webFiles.ReadFile("web/style.css")
	if err != nil {
		t.Fatal(err)
	}
	colours := map[string]map[string]float64{} // how bright each one is
	var names []string
	for _, block := range regexp.MustCompile(`(?m)^\[data-theme="(\w+)"\] \{([^}]*--page[^}]*)\}`).FindAllStringSubmatch(string(css), -1) {
		names = append(names, block[1])
		colours[block[1]] = map[string]float64{}
		for _, set := range regexp.MustCompile(`--([\w-]+): #(\w{6});`).FindAllStringSubmatch(block[2], -1) {
			rgb, err := strconv.ParseUint(set[2], 16, 32)
			if err != nil {
				t.Fatal(err)
			}
			light := func(shift int) float64 {
				c := float64(rgb>>shift&255) / 255
				if c <= 0.04045 {
					return c / 12.92
				}
				return math.Pow((c+0.055)/1.055, 2.4)
			}
			colours[block[1]][set[1]] = 0.2126*light(16) + 0.7152*light(8) + 0.0722*light(0)
		}
	}
	if !slices.Equal(names, themes) {
		t.Fatalf("style.css has the themes %v, web.go has %v", names, themes)
	}
	pairs := [][2]string{{"on-accent", "accent"}, {"problem", "panel"}, {"ready", "ready-tint"}, {"active", "active-tint"}, {"blocked", "blocked-tint"}, {"closed", "closed-tint"}}
	for _, text := range []string{"text", "quiet", "accent"} {
		for _, behind := range []string{"page", "side", "panel", "accent-tint"} {
			pairs = append(pairs, [2]string{text, behind})
		}
	}
	for _, tint := range []string{"ready-tint", "active-tint", "blocked-tint"} { // cards in the graph
		pairs = append(pairs, [2]string{"text", tint}, [2]string{"quiet", tint})
	}
	for _, used := range regexp.MustCompile(`var\(--([\w-]+)\)`).FindAllStringSubmatch(string(css), -1) {
		for _, theme := range themes {
			if _, ok := colours[theme][used[1]]; !ok {
				t.Errorf("%s doesn't set --%s", theme, used[1])
			}
		}
	}
	for _, theme := range themes {
		for _, pair := range pairs {
			a, b := colours[theme][pair[0]], colours[theme][pair[1]]
			if contrast := (max(a, b) + 0.05) / (min(a, b) + 0.05); contrast < 4.5 {
				t.Errorf("%s: %s on %s has a contrast of %.2f, want at least 4.5", theme, pair[0], pair[1], contrast)
			}
		}
	}
}

func TestOverviewLayout(t *testing.T) {
	p := newProject(t)
	p.ok("o", "new", "Started", "--milestone", "v0.1")
	p.ok("o", "new", "Waiting")
	p.ok("a", "start", "1")
	address := p.serve()
	_, _, body := fetch(t, "GET", address+"/", "")
	if !regexp.MustCompile(`(?s)class="split".*<h2>Questions.*<h2>In progress.*<h2>Ready to start.*<h2>Recent activity.*<h2>Milestones`).MatchString(body) {
		t.Errorf("the panels are missing or out of order:\n%s", body)
	}
	p.ok("a", "close", "1")
	p.ok("o", "milestone", "close", "v0.1")
	if _, _, body := fetch(t, "GET", address+"/", ""); strings.Contains(body, `class="split"`) || !strings.Contains(body, "Recent activity") {
		t.Errorf("without an open milestone there should be one wide column:\n%s", body)
	}
}

func TestActivityPages(t *testing.T) {
	p := newProject(t)
	p.ok("o", "new", "Work")
	path := p.dir + "/.orv/log.jsonl"
	f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	for range 150 {
		f.WriteString(`{"time":"2026-01-01T00:00:00Z","actor":"o","type":"issue.noted","data":{"id":"orv-1","note":"n"}}` + "\n")
	}
	f.Close()
	address := p.serve()
	_, _, newest := fetch(t, "GET", address+"/activity", "")
	_, _, older := fetch(t, "GET", address+"/activity?before=52", "")
	if strings.Count(newest, "<li>") != 100 || !strings.Contains(newest, "before=52") || strings.Contains(newest, ">Newest<") {
		t.Error("the newest page is wrong")
	}
	if strings.Count(older, "<li>") != 52 || strings.Contains(older, ">Older<") || !strings.Contains(older, ">Newest<") {
		t.Error("the older page is wrong")
	}
}

func TestBoard(t *testing.T) {
	p := newProject(t)
	for range 18 {
		p.ok("o", "new", "Old work")
	}
	p.ok("o", "new", "Waiting", "--after", "1", "--label", "x")
	p.ok("o", "new", "Doable", "--label", "x")
	p.ok("a", "start", "20")
	for i := range 17 {
		p.ok("o", "close", fmt.Sprint(i+2))
	}
	address := p.serve()
	_, _, body := fetch(t, "GET", address+"/board", "")
	for _, want := range []string{
		`Open <span class="count">2</span>`, `In progress <span class="count">1</span>`,
		`Closed <span class="count">17</span>`, "All closed issues", `<span class="badge blocked">Blocked</span>`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("no %q in:\n%s", want, body)
		}
	}
	if strings.Contains(body, "badge active") {
		t.Error("a badge repeats the heading of its column")
	}
	if n := strings.Count(body, `class="card"`); n != 2+1+closedOnBoard {
		t.Errorf("%d cards", n)
	}
	if _, _, body := fetch(t, "GET", address+"/board?label=x", ""); strings.Count(body, `class="card"`) != 2 {
		t.Error("the label filter doesn't work")
	}
}
