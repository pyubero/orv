package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

// browserTimeout is long because the other tests keep the machine busy.
const browserTimeout = 60 * time.Second

// browser is a headless Firefox with an empty profile, driven through
// Marionette, the remote control that is built into it.
type browser struct {
	t    *testing.T
	conn net.Conn
	in   *bufio.Reader
	last int
}

func newBrowser(t *testing.T) *browser {
	t.Helper()
	firefox, err := exec.LookPath("firefox")
	if err != nil {
		t.Skip("Firefox isn't installed, so live updates are not tested")
	}
	profile := t.TempDir()
	if err := os.WriteFile(filepath.Join(profile, "user.js"), []byte(`user_pref("marionette.port", 0);`), 0o600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(firefox, "--headless", "--marionette", "--no-remote", "--profile", profile)
	cmd.Env = append(os.Environ(), "HOME="+profile)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true} // so its child processes can be stopped too
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL); cmd.Wait() })
	var port []byte
	eventually(t, "Firefox to start", func() bool {
		port, _ = os.ReadFile(filepath.Join(profile, "MarionetteActivePort"))
		return len(port) > 0
	})
	conn, err := net.Dial("tcp", "127.0.0.1:"+strings.TrimSpace(string(port)))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	b := &browser{t: t, conn: conn, in: bufio.NewReader(conn)}
	b.read() // the greeting
	b.call("WebDriver:NewSession", map[string]any{})
	return b
}

// read returns one message, which is sent as its length, a colon and JSON.
func (b *browser) read() []byte {
	b.t.Helper()
	b.conn.SetReadDeadline(time.Now().Add(browserTimeout))
	var size int
	if _, err := fmt.Fscanf(b.in, "%d:", &size); err != nil {
		b.t.Fatal("Firefox: ", err)
	}
	message := make([]byte, size)
	if _, err := io.ReadFull(b.in, message); err != nil {
		b.t.Fatal("Firefox: ", err)
	}
	return message
}

func (b *browser) call(name string, args map[string]any) json.RawMessage {
	b.t.Helper()
	b.last++
	message, err := json.Marshal([]any{0, b.last, name, args})
	if err != nil {
		b.t.Fatal(err)
	}
	if _, err := fmt.Fprintf(b.conn, "%d:%s", len(message), message); err != nil {
		b.t.Fatal(err)
	}
	var reply [4]json.RawMessage // type, number, error, result
	if err := json.Unmarshal(b.read(), &reply); err != nil {
		b.t.Fatal(err)
	}
	if string(reply[2]) != "null" {
		b.t.Fatalf("%s: %s", name, reply[2])
	}
	return reply[3]
}

// eval returns the value of a JavaScript expression in the page, as JSON.
func (b *browser) eval(expression string) string {
	b.t.Helper()
	var result struct{ Value json.RawMessage }
	if err := json.Unmarshal(b.call("WebDriver:ExecuteScript", map[string]any{"script": "return " + expression, "args": []any{}}), &result); err != nil {
		b.t.Fatal(err)
	}
	return string(result.Value)
}

// typeInto presses keys in a field, which also gives it the focus.
func (b *browser) typeInto(selector, text string) {
	b.t.Helper()
	var found struct{ Value map[string]string }
	if err := json.Unmarshal(b.call("WebDriver:FindElement", map[string]any{"using": "css selector", "value": selector}), &found); err != nil {
		b.t.Fatal(err)
	}
	for _, id := range found.Value {
		b.call("WebDriver:ElementSendKeys", map[string]any{"id": id, "text": text})
	}
}

func (b *browser) shows(text string) bool {
	b.t.Helper()
	return b.eval(fmt.Sprintf("document.querySelector('main').textContent.includes(%q)", text)) == "true"
}

func eventually(t *testing.T, what string, ok func() bool) {
	t.Helper()
	for end := time.Now().Add(browserTimeout); !ok(); time.Sleep(50 * time.Millisecond) {
		if time.Now().After(end) {
			t.Fatal("waited too long for ", what)
		}
	}
}

func TestOpenPageUpdates(t *testing.T) {
	p, _ := newRepo(t)
	p.ok("o", "new", "Work")
	// A proxy in front of the dashboard can hold an update back halfway.
	target, err := url.Parse(p.serve())
	if err != nil {
		t.Fatal(err)
	}
	proxy := httputil.NewSingleHostReverseProxy(target)
	var hold atomic.Bool
	held, release := make(chan bool, 1), make(chan bool)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/issues/orv-1" && hold.CompareAndSwap(true, false) {
			held <- true
			<-release
		}
		proxy.ServeHTTP(w, r)
	}))
	b := newBrowser(t)
	t.Cleanup(server.CloseClientConnections)
	b.call("WebDriver:Navigate", map[string]any{"url": server.URL + "/issues/orv-1"})

	const typed = "document.querySelector('textarea').value"
	const notice = "!document.getElementById('notice').hidden"
	keeps := func(when, text string) {
		t.Helper()
		eventually(t, "the notice, "+when, func() bool { return b.eval(notice) == "true" })
		if got := b.eval(typed); got != fmt.Sprintf("%q", text) {
			t.Errorf("%s: the field holds %s, want %q", when, got, text)
		}
	}
	clear := func() { b.eval("(document.activeElement.blur(), document.querySelector('textarea').value = '')") }

	p.ok("a", "note", "1", "first change")
	eventually(t, "the first change", func() bool { return b.shows("first change") })

	commit(t, p.dir, "Add a table\n\nRefs: orv-1")
	eventually(t, "the commit", func() bool { return b.shows("Add a table") })

	b.typeInto("textarea", "half a no")
	p.ok("a", "note", "1", "second change")
	keeps("while typing", "half a no")
	b.eval("document.activeElement.blur()")
	b.eval("document.getElementById('notice').hidden = true")
	p.ok("a", "note", "1", "third change")
	keeps("after leaving the field", "half a no")

	clear()
	p.ok("a", "note", "1", "fourth change")
	eventually(t, "the fourth change", func() bool { return b.shows("fourth change") })
	if b.eval(notice) == "true" {
		t.Error("the notice stays after an update")
	}

	hold.Store(true)
	p.ok("a", "note", "1", "fifth change")
	select {
	case <-held:
	case <-time.After(browserTimeout):
		t.Fatal("the page didn't ask for the fifth change")
	}
	b.typeInto("textarea", "just started")
	release <- true
	keeps("typing during an update", "just started")

	const theme = "document.documentElement.dataset.theme + document.getElementById('theme').value"
	if got := b.eval(theme); got != `"InkInk"` {
		t.Errorf("the page starts with the theme %s, want Ink", got)
	}
	b.typeInto("#theme", "Ember")
	eventually(t, "the new theme", func() bool { return b.eval(theme) == `"EmberEmber"` })
	keeps("switching the theme", "just started")
	b.call("WebDriver:Refresh", map[string]any{})
	if got := b.eval(theme); got != `"EmberEmber"` {
		t.Errorf("after a reload the theme is %s, want Ember", got)
	}
	// As if another tab had switched it: an open page follows at its next update.
	b.eval("document.cookie = 'orv-theme=Light; path=/'")
	clear()
	p.ok("a", "note", "1", "sixth change")
	eventually(t, "the theme of another tab", func() bool { return b.shows("sixth change") && b.eval(theme) == `"LightLight"` })

	// The graph stays where it was scrolled to.
	for id := range 7 {
		p.ok("o", "new", "Later work", "--after", fmt.Sprint(id+1))
	}
	b.call("WebDriver:Navigate", map[string]any{"url": server.URL + "/graph"})
	const scrolled = "document.querySelector('.graph').scrollLeft"
	b.eval(scrolled + " = 321")
	p.ok("o", "new", "Drawn later")
	eventually(t, "the new card", func() bool { return b.shows("Drawn later") })
	if got := b.eval(scrolled); got != "321" {
		t.Errorf("after an update the graph is scrolled to %s, want 321", got)
	}
}
