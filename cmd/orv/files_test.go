package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func (p project) writes(name, text string) string {
	p.t.Helper()
	path := filepath.Join(p.dir, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		p.t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		p.t.Fatal(err)
	}
	return path
}

func (p project) links(name, target string) {
	p.t.Helper()
	path := filepath.Join(p.dir, name)
	if err := os.RemoveAll(path); err != nil {
		p.t.Fatal(err)
	}
	if err := os.Symlink(target, path); err != nil {
		p.t.Fatal(err)
	}
}

func TestQuestionFiles(t *testing.T) {
	p := newProject(t)
	mockup := p.writes("design/Mock up.HTML", "<h1>Hi</h1>")
	p.writes("run.sh", "true")
	outside := project{t, t.TempDir()}.writes("secret.txt", "s")
	p.links("link.txt", outside)
	p.writes("two\nlines.txt", "")

	for file, why := range map[string]string{
		outside:          "is outside the project",
		"link.txt":       "is outside the project",
		"missing.html":   "there is no file",
		"design":         "isn't a file",
		"two\nlines.txt": "must be a single line",
	} {
		p.refused(why, "a", "ask", "Is it fine?", "--file", file)
	}
	p.want("", "o", "questions")

	// Agents name files from the folder they are in.
	below := project{t, filepath.Join(p.dir, "design")}
	below.ok("a", "ask", "Is it fine?", "--kind", "approval", "--file", "Mock up.HTML", "--file", "../run.sh")
	if out := p.ok("o", "show", "q-1"); !strings.Contains(out, "\nFiles\n  design/Mock up.HTML\n  run.sh\n") {
		t.Errorf("show: %s", out)
	}
	if out := p.ok("o", "report", "--detailed"); !strings.Contains(out, "Files: design/Mock up.HTML, run.sh") {
		t.Errorf("report: %s", out)
	}

	address, dir := p.view()
	const button = `name="file" value="`
	_, _, body := fetch(t, "GET", address+"/questions/q-1", "")
	if !strings.Contains(body, button+"design/Mock up.HTML\"") || strings.Contains(body, button+"run.sh") || !strings.Contains(body, "<code>run.sh</code>") {
		t.Errorf("the page should open the mockup, and only name the script:\n%s", body)
	}
	opened := func() string {
		data, _ := os.ReadFile(filepath.Join(dir, "xdg-open.log")) // missing until the first time
		return string(data)
	}
	open := func(file string) (int, string) {
		t.Helper()
		status, _, body := submit(t, address, "/questions/q-1/open", form("file", file))
		return status, body
	}
	if status, body := open("design/Mock up.HTML"); status != 204 {
		t.Fatalf("open: status %d\n%s", status, body)
	}
	real, err := filepath.EvalSymlinks(mockup)
	if err != nil {
		t.Fatal(err)
	}
	eventually(t, "the mockup", func() bool { return opened() == real+"\n" })

	// What the question named may be something else by now.
	refuse := func(file, why string) {
		t.Helper()
		if status, body := open(file); status != 422 || !strings.Contains(body, "Not opened: ") || !strings.Contains(body, why) {
			t.Errorf("open %s: status %d, want a refusal with %q\n%s", file, status, why, body)
		}
	}
	refuse("run.sh", "open this kind of file")
	refuse("link.txt", "name this file")
	refuse("", "name this file")
	p.links("design/Mock up.HTML", filepath.Join(p.dir, "run.sh"))
	refuse("design/Mock up.HTML", "open this kind of file")
	p.links("design/Mock up.HTML", outside)
	refuse("design/Mock up.HTML", "is outside the project")
	if err := os.Remove(mockup); err != nil {
		t.Fatal(err)
	}
	refuse("design/Mock up.HTML", "there is no file")
	if status, _, _ := submit(t, address, "/questions/q-1/open", form("file", "run.sh"), "Sec-Fetch-Site", "cross-site"); status != 403 {
		t.Errorf("another website got status %d", status)
	}
	if got := opened(); got != real+"\n" {
		t.Errorf("opened %q", got)
	}
}

func TestQuestionFileInWorktree(t *testing.T) {
	p, top := newRepo(t)
	commit(t, p.dir, "Base")
	tree := project{t, filepath.Join(top, "out")}
	gitIn(t, p.dir, "worktree", "add", "-q", "--detach", tree.dir)
	tree.writes("mock.png", "")
	project{t, top}.writes("beside.png", "")
	tree.ok("a", "ask", "Is it fine?", "--file", "mock.png")
	tree.refused("is outside the project", "a", "ask", "Is it?", "--file", "../beside.png")
	if out := p.ok("o", "show", "q-1"); !strings.Contains(out, "  ../out/mock.png\n") {
		t.Errorf("show: %s", out)
	}
	if status, _, body := submit(t, p.serve(), "/questions/q-1/open", form("file", "../out/mock.png")); status != 204 {
		t.Errorf("open: status %d\n%s", status, body)
	}
}

// Opening a file must not cost a half-written answer, nor the page's updates.
func TestOpeningKeepsThePage(t *testing.T) {
	p := newProject(t)
	p.writes("mock.html", "")
	p.ok("a", "ask", "Is it fine?", "--file", "mock.html")
	address, dir := p.view()
	b := newBrowser(t)
	t.Cleanup(func() { b.call("WebDriver:Navigate", map[string]any{"url": "about:blank"}) })
	b.call("WebDriver:Navigate", map[string]any{"url": address + "/questions/q-1"})
	b.typeInto("textarea", "half an ans")
	b.eval(`document.querySelector('button[name="file"]').click()`)
	eventually(t, "the mockup", func() bool {
		data, _ := os.ReadFile(filepath.Join(dir, "xdg-open.log")) // missing until the first time
		return strings.HasSuffix(string(data), "/mock.html\n")
	})
	const typed = "document.querySelector('textarea').value"
	if got := b.eval(typed); got != `"half an ans"` {
		t.Errorf("after opening the file, the answer holds %s", got)
	}
	b.eval("(document.activeElement.blur(), " + typed + " = '')")
	p.ok("o", "answer", "q-1", "Looks fine to me")
	eventually(t, "the update", func() bool { return b.shows("Looks fine to me") })
}
