package main

import (
	"bytes"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"html/template"
	"io/fs"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

//go:embed web
var webFiles embed.FS

var pages = func() map[string]*template.Template {
	out := map[string]*template.Template{}
	for _, name := range []string{"overview", "issues", "board", "graph", "issue", "questions", "question", "edit", "milestones", "activity", "error"} {
		out[name] = template.Must(template.ParseFS(webFiles, "web/layout.html", "web/"+name+".html"))
	}
	return out
}()

// announce shows each question after the first seen ones in the terminal and on
// the desktop, because a browser doesn't update a tab that is out of sight. In
// the background nobody would stop the dashboard of a project that was deleted,
// so it ends by itself.
func announce(path string, seen int, background bool) {
	last := ""
	for ; ; time.Sleep(500 * time.Millisecond) {
		version, err := pageVersion(path, "")
		if background && errors.Is(err, fs.ErrNotExist) {
			os.Exit(0)
		}
		if err != nil || version == last {
			continue
		}
		st, err := load()
		if err != nil {
			continue // tried again, as last hasn't changed
		}
		last = version
		for _, q := range st.Questions[min(seen, len(st.Questions)):] {
			if q.Open() {
				say("\n")
				q.sayFull()
				notify(fmt.Sprintf("%s: a question from %s", st.Name, q.AskedBy), q.Text)
			}
		}
		seen = len(st.Questions)
	}
}

// A notice's text can hold simple markup, and notify-send reads backslashes.
var noticeText = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `\`, `\\`)

func notify(title, text string) {
	notice := exec.Command("notify-send", "--app-name=orv", "--", clean(title), noticeText.Replace(clean(text)))
	if notice.Start() == nil {
		go notice.Wait()
	}
}

// guard refuses requests that other websites could cause, and tells the
// browser to load nothing but orv's own files.
func guard(next http.Handler) http.Handler {
	next = http.NewCrossOriginProtection().Handler(next)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Any website can point its own name at 127.0.0.1 and then read the
		// pages here, but the browser still sends that name.
		host, _, err := net.SplitHostPort(r.Host)
		if err != nil {
			host = r.Host
		}
		if host != "127.0.0.1" && host != "localhost" {
			http.Error(w, "orv only answers to 127.0.0.1 and localhost", http.StatusForbidden)
			return
		}
		h := w.Header()
		h.Set("Content-Security-Policy", "default-src 'none'; style-src 'self'; script-src 'self'; connect-src 'self'; img-src 'self'; form-action 'self'; base-uri 'none'; frame-ancestors 'none'")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Cache-Control", "no-store")
		next.ServeHTTP(w, r)
	})
}

// themes are the looks to choose from, the default first. Each has its colours
// in style.css, and live.js saves the choice in the browser.
var themes = []string{"Ink", "Ember", "Tide", "Light"}

func savedTheme(r *http.Request) string {
	if saved, err := r.Cookie("orv-theme"); err == nil && slices.Contains(themes, saved.Value) {
		return saved.Value
	}
	return themes[0]
}

// page is what every template gets.
type page struct {
	Title   string
	Section string // the menu entry to mark as current
	State   *State
	Data    any
	Theme   string
	Who     string     // whose name changes are saved under
	Version string     // changes whenever what the page shows does
	Commits bool       // whether it shows commits
	Problem string     // why a form was refused
	Form    url.Values // what was typed into it
}

// row is an issue in a list.
type row struct {
	*Issue
	Badges []badge
	Detail string // who has it and what blocks it
}

// badge is a status in words, with a style from the stylesheet.
type badge struct{ Style, Text string }

func (st *State) row(is *Issue) row {
	r := row{Issue: is}
	if is.Status == statusClosed {
		r.Badges = []badge{{"closed", "Closed"}}
		return r
	}
	var details []string
	if is.Status == statusInProgress {
		r.Badges = append(r.Badges, badge{"active", "In progress"})
		details = append(details, "claimed by "+is.Owner)
	}
	if blocked := st.blockedBy(is); len(blocked) > 0 {
		r.Badges = append(r.Badges, badge{"blocked", "Blocked"})
		details = append(details, "blocked by "+strings.Join(blocked, ", "))
	}
	if hold := st.holdText(is); hold != "" {
		r.Badges = append(r.Badges, badge{"held", "On hold"})
		details = append(details, hold)
	}
	if len(r.Badges) == 0 {
		r.Badges = []badge{{"ready", "Ready"}}
	}
	r.Detail = strings.Join(details, " · ")
	return r
}

var errNotFound = errors.New("there is nothing at this address")

type builder func(*State, *http.Request) (page, error)

func routes() http.Handler {
	// Whoever uses the page is taken to be the owner, even if an agent started it.
	who := ownerName()
	mux := http.NewServeMux()
	for _, name := range []string{"style.css", "live.js", "icon.svg"} {
		mux.HandleFunc("GET /"+name, func(w http.ResponseWriter, r *http.Request) {
			http.ServeFileFS(w, r, webFiles, "web/"+name)
		})
	}
	// shortcut: looked up once, so a repository created while the dashboard runs
	// isn't watched until it restarts; look again if anyone runs into that.
	gitDir := sync.OnceValue(func() string {
		path, err := projectLog()
		if err != nil {
			return ""
		}
		return commonGitDir(projectDir(path))
	})
	mux.HandleFunc("GET /changes", func(w http.ResponseWriter, r *http.Request) {
		watched := ""
		if r.URL.Query().Has("commits") {
			watched = gitDir()
		}
		sendChanges(w, r, watched)
	})
	show := func(w http.ResponseWriter, r *http.Request, name string, build builder, refused error) {
		commits, watched := name == "issue", ""
		if commits {
			watched = gitDir()
		}
		path, err := projectLog()
		var version string
		if err == nil {
			version, err = pageVersion(path, watched) // before loading, so a change in between is noticed
		}
		var st *State
		if err == nil {
			st, err = load()
		}
		var p page
		if err == nil {
			p, err = build(st, r)
		}
		status := http.StatusOK
		if err != nil {
			name, status = "error", http.StatusInternalServerError
			if errors.Is(err, errNotFound) {
				status = http.StatusNotFound
			}
			p = page{Title: "Something went wrong", Data: err.Error()}
		} else if refused != nil {
			status, p.Problem, p.Form = http.StatusUnprocessableEntity, refused.Error(), r.PostForm
		}
		if st == nil {
			st = &State{}
		}
		p.State, p.Theme, p.Who, p.Version, p.Commits = st, savedTheme(r), who, version, commits
		render(w, name, status, p)
	}
	handle := func(pattern, name string, build builder) {
		mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) { show(w, r, name, build, nil) })
	}
	// A refused form is shown again on its own page, with what was typed.
	act := func(pattern, name string, build builder, do func(who string, r *http.Request) (string, error)) {
		mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
			r.Body = http.MaxBytesReader(w, r.Body, maxForm)
			if err := r.ParseForm(); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			next, err := do(who, r)
			if err != nil {
				show(w, r, name, build, err)
				return
			}
			if next == "" {
				w.WriteHeader(http.StatusNoContent) // the browser stays on the page as it is
				return
			}
			http.Redirect(w, r, next, http.StatusSeeOther)
		})
	}
	handle("GET /{$}", "overview", overviewPage)
	handle("GET /issues", "issues", issuesPage)
	handle("GET /board", "board", boardPage)
	handle("GET /graph", "graph", graphPage)
	handle("GET /issues/{id}", "issue", issuePage)
	handle("GET /issues/new", "edit", newIssuePage)
	handle("GET /issues/{id}/edit", "edit", editPage)
	act("POST /issues", "edit", newIssuePage, createFromForm)
	act("POST /issues/{id}/edit", "edit", editPage, editFromForm)
	act("POST /issues/{id}/note", "issue", issuePage, issueAction(func(who string, id ID, text string) error {
		_, err := addNote(who, id, text)
		return err
	}))
	act("POST /issues/{id}/close", "issue", issuePage, issueAction(func(who string, id ID, text string) error {
		_, _, err := closeIssue(who, id, text)
		return err
	}))
	act("POST /issues/{id}/reopen", "issue", issuePage, reopenFromForm)
	act("POST /issues/{id}/hold", "issue", issuePage, holdFromForm)
	act("POST /issues/{id}/accept", "issue", issuePage, acceptFromForm)
	act("POST /questions/{id}", "question", questionPage, answerFromForm)
	act("POST /questions/{id}/open", "question", questionPage, openFromForm)
	act("POST /questions/{id}/withdraw", "question", questionPage, withdrawFromForm)
	act("POST /questions/{id}/keep", "question", questionPage, keepFromForm)
	act("POST /questions/{id}/rule", "question", questionPage, ruleFromForm)
	act("POST /questions/{id}/recheck", "question", questionPage, recheckFromForm)
	act("POST /milestones/{action}", "milestones", milestonesPage, milestoneFromForm)
	act("POST /proactive", "overview", overviewPage, func(who string, r *http.Request) (string, error) {
		_, err := setProactive(who, formValue(r.PostForm, "level"))
		return "/", err
	})
	// The address of a refused form, if it is reloaded.
	mux.HandleFunc("GET /issues/{id}/{action}", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/issues/"+url.PathEscape(r.PathValue("id")), http.StatusSeeOther)
	})
	mux.HandleFunc("GET /questions/{id}/{action}", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/questions/"+url.PathEscape(r.PathValue("id")), http.StatusSeeOther)
	})
	mux.Handle("GET /milestones/{action}", http.RedirectHandler("/milestones", http.StatusSeeOther))
	mux.Handle("GET /proactive", http.RedirectHandler("/", http.StatusSeeOther))
	handle("GET /questions", "questions", questionsPage)
	handle("GET /questions/{id}", "question", questionPage)
	handle("GET /milestones", "milestones", milestonesPage)
	handle("GET /activity", "activity", activityPage)
	handle("GET /", "error", func(*State, *http.Request) (page, error) { return page{}, errNotFound })
	return mux
}

// render finishes the page before sending any of it, so an error can't leave
// half a page behind.
func render(w http.ResponseWriter, name string, status int, p page) {
	var buf bytes.Buffer
	if err := pages[name].ExecuteTemplate(&buf, "layout", p); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	w.Write(buf.Bytes())
}

var reference = regexp.MustCompile(`\b(?:orv|q)-[1-9][0-9]*\b`)

// Link escapes text and turns the issues and questions it mentions into links.
func (p page) Link(text string) template.HTML {
	return template.HTML(reference.ReplaceAllStringFunc(html.EscapeString(text), func(name string) string {
		var id ID
		var qid QID
		if id.UnmarshalText([]byte(name)) == nil {
			if _, err := p.State.issue(id); err == nil {
				return fmt.Sprintf(`<a href="/issues/%s">%s</a>`, id, id)
			}
		} else if qid.UnmarshalText([]byte(name)) == nil {
			if _, err := p.State.question(qid); err == nil {
				return fmt.Sprintf(`<a href="/questions/%s">%s</a>`, qid, qid)
			}
		}
		return name
	}))
}

// Time shows a moment briefly, with all of it on hover.
func (p page) Time(t time.Time) template.HTML {
	t = t.Local()
	brief := "2 Jan 15:04"
	if t.Year() != time.Now().Year() {
		brief = "2 Jan 2006 15:04"
	}
	return template.HTML(fmt.Sprintf(`<time datetime="%s" title="%s">%s</time>`,
		t.Format(time.RFC3339), t.Format("2006-01-02 15:04:05"), t.Format(brief)))
}

// entry words an event as something that Actor did.
type entry struct {
	Event
	What, Details, Note template.HTML
}

func (p page) Entry(e Event) entry {
	what, note := headline(e)
	var details []string
	switch e.Type {
	case "issue.created", "issue.edited":
		what, details = fieldChanges(e)
	case "issue.noted":
		what = strings.Replace(what, "noted", "noted on", 1)
	}
	return entry{e, p.Link(what), p.Link(strings.Join(details, " · ")), p.Link(note)}
}

// fieldChanges words a new or edited issue, and lists the fields that were set.
func fieldChanges(e Event) (what string, details []string) {
	var c issueChange
	json.Unmarshal(e.Data, &c) // already read once by rebuild
	if e.Type == "issue.created" {
		what = "created " + c.ID.String()
		if c.Title != nil {
			what += ": " + *c.Title
		}
	} else {
		what = "edited " + c.ID.String()
		if c.Title != nil {
			details = append(details, "new title: "+*c.Title)
		}
		if c.Text != nil {
			details = append(details, "new description")
		}
	}
	add := func(name, value, none string) {
		if value == "" {
			details = append(details, none)
		} else {
			details = append(details, name+value)
		}
	}
	if c.Labels != nil {
		add("labels: ", strings.Join(*c.Labels, ", "), "no labels")
	}
	if c.Milestone != nil {
		add("milestone: ", *c.Milestone, "no milestone")
	}
	if c.Parent != nil {
		if *c.Parent == 0 {
			details = append(details, "part of no other issue")
		} else {
			details = append(details, "part of "+c.Parent.String())
		}
	}
	if c.After != nil {
		add("waits for ", joinIDs(*c.After), "waits for nothing")
	}
	return what, details
}

func (p page) Themes() []string { return themes }

func (p page) Levels() []level { return levels }

func (p page) Waiting() int { return len(p.State.unanswered()) }

func (p page) Opens(file string) bool { return opens(file) }

// Position numbers options from 1, as `orv answer` does.
func (p page) Position(index int) int { return index + 1 }

// Option splits "SQLite: no server to run" into its name and what it means.
func (p page) Option(text string) struct{ Name, Detail string } {
	name, detail, _ := strings.Cut(text, ": ")
	return struct{ Name, Detail string }{name, detail}
}

func (st *State) rows(issues []*Issue) []row {
	var out []row
	for _, is := range issues {
		out = append(out, st.row(is))
	}
	return out
}

// without drops the badges that would only repeat the heading above the rows.
func without(style string, rows []row) []row {
	for i := range rows {
		rows[i].Badges = slices.DeleteFunc(rows[i].Badges, func(b badge) bool { return b.Style == style })
	}
	return rows
}

func (st *State) milestoneViews() []milestoneView {
	views := []milestoneView{}
	for _, m := range st.Milestones {
		v := milestoneView{Name: m.Name, Closed: m.Closed, Tag: m.Tag}
		for _, is := range st.Issues {
			if is.Milestone == m.Name {
				v.Issues++
				if is.Status == statusClosed {
					v.Done++
				}
			}
		}
		views = append(views, v)
	}
	return views
}

func newestFirst(events []Event) []Event {
	events = slices.Clone(events)
	slices.Reverse(events)
	return events
}

func overviewPage(st *State, _ *http.Request) (page, error) {
	blocked, err := st.filter(issueFilter{Status: "blocked"}) // started or not
	if err != nil {
		return page{}, err
	}
	by := st.group(st.Issues)
	finished := st.toReview()
	data := struct {
		Closed, Active, Startable, Blocked, Held int
		Questions, Review, Recorded              []*Question
		Finished                                 []row
		ToReview                                 int // with those that are left out
		InProgress, Ready                        []row
		Milestones                               []milestoneView
		Events                                   []Event
	}{
		Closed: len(by.Closed), Active: len(by.Started), Startable: len(by.Ready), Blocked: len(blocked), Held: len(by.Held),
		Questions: st.unanswered(), Review: st.unreviewed(), Recorded: st.unconfirmed(), Events: newestFirst(st.Events[max(0, len(st.Events)-8):]),
		Finished:   st.rows(finished[:min(len(finished), 3)]),
		ToReview:   len(finished),
		InProgress: without("active", st.rows(by.Started)),
		Ready:      without("ready", st.rows(by.Ready[:min(len(by.Ready), 8)])),
	}
	for _, m := range st.milestoneViews() {
		if !m.Closed {
			data.Milestones = append(data.Milestones, m)
		}
	}
	return page{Title: "Overview", Section: "overview", Data: data}, nil
}

func issuesPage(st *State, r *http.Request) (page, error) {
	f := issueFilter{
		Status: r.FormValue("status"), Label: r.FormValue("label"), Milestone: r.FormValue("milestone"),
	}
	found, err := st.filter(f)
	if err != nil {
		return page{}, err
	}
	return page{Title: "Issues", Section: "issues", Data: struct {
		Filter   issueFilter
		Statuses []string
		Labels   []string
		Rows     []row
	}{f, issueStatuses, st.labels(), st.rows(found)}}, nil
}

func (st *State) labels() []string {
	var labels []string
	for _, is := range st.Issues {
		labels = append(labels, is.Labels...)
	}
	return *merge(nil, labels, nil)
}

type column struct {
	Name string
	Rows []row
	More int // how many are left out
}

const closedOnBoard = 15

func boardPage(st *State, r *http.Request) (page, error) {
	f := issueFilter{Status: "all", Label: r.FormValue("label"), Milestone: r.FormValue("milestone")}
	found, err := st.filter(f)
	if err != nil {
		return page{}, err
	}
	by := st.group(found)
	slices.Reverse(by.Closed) // the newest matter most
	shown := min(len(by.Closed), closedOnBoard)
	return page{Title: "Board", Section: "board", Data: struct {
		Filter  issueFilter
		Labels  []string
		Columns []column
	}{f, st.labels(), []column{
		{Name: "Open", Rows: st.rows(slices.Concat(by.Ready, by.Blocked, by.Held))},
		{Name: "In progress", Rows: without("active", st.rows(by.Started))},
		{Name: "Closed", Rows: st.rows(by.Closed[:shown]), More: len(by.Closed) - shown},
	}}}, nil
}

func newIssuePage(*State, *http.Request) (page, error) {
	return page{Title: "New issue", Section: "issues", Data: (*Issue)(nil)}, nil
}

func editPage(st *State, r *http.Request) (page, error) {
	id, err := parseID(r.PathValue("id"))
	if err != nil {
		return page{}, errNotFound
	}
	is, err := st.issue(id)
	if err != nil {
		return page{}, errNotFound
	}
	return page{Title: "Edit " + id.String(), Section: "issues", Data: is}, nil
}

func issuePage(st *State, r *http.Request) (page, error) {
	id, err := parseID(r.PathValue("id"))
	if err != nil {
		return page{}, errNotFound
	}
	is, err := st.issue(id)
	if err != nil {
		return page{}, errNotFound
	}
	data := struct {
		Issue                   row
		Parent, Children, After []row
		Questions               []*Question
		Commits                 []Commit
		CommitError             string
		History                 []Event
	}{Issue: st.row(is), Questions: st.questionsOn(id), Children: st.rows(st.children(id)), History: st.history(id)}
	if is.Parent != 0 {
		data.Parent = st.rows([]*Issue{st.Issues[is.Parent-1]})
	}
	for _, other := range is.After {
		data.After = append(data.After, st.rows([]*Issue{st.Issues[other-1]})...)
	}
	path, err := projectLog()
	if err != nil {
		return page{}, err
	}
	if data.Commits, err = commitsFor(projectDir(path), id); err != nil {
		data.CommitError = err.Error()
	}
	return page{Title: is.Title, Section: "issues", Data: data}, nil
}

func questionsPage(st *State, _ *http.Request) (page, error) {
	var answered, withdrawn []*Question
	for _, q := range st.Questions {
		if q.Answer != nil && !q.ToReview() && !q.Rule {
			answered = append(answered, q)
		} else if q.Withdrawn != nil {
			withdrawn = append(withdrawn, q)
		}
	}
	slices.Reverse(answered)
	slices.Reverse(withdrawn)
	return page{Title: "Questions", Section: "questions", Data: struct{ Open, Review, Recorded, Rules, Answered, Withdrawn []*Question }{st.unanswered(), st.unreviewed(), st.unconfirmed(), st.rules(), answered, withdrawn}}, nil
}

func questionPage(st *State, r *http.Request) (page, error) {
	var id QID
	if err := id.UnmarshalText([]byte(r.PathValue("id"))); err != nil {
		return page{}, errNotFound
	}
	q, err := st.question(id)
	if err != nil {
		return page{}, errNotFound
	}
	gone, err := st.absent(q, ownerName())
	if err != nil {
		return page{}, err
	}
	relied, err := st.reliedOn(q)
	return page{Title: q.Text, Section: "questions", Data: struct {
		*Question
		Relied reliance
		Gone   *absence
	}{q, relied, gone}}, err
}

func milestonesPage(st *State, _ *http.Request) (page, error) {
	return page{Title: "Milestones", Section: "milestones", Data: st.milestoneViews()}, nil
}

const eventsPerPage = 100

func activityPage(st *State, r *http.Request) (page, error) {
	end := len(st.Events)
	if n, err := strconv.Atoi(r.FormValue("before")); err == nil && n > 0 && n < end {
		end = n
	}
	start := max(0, end-eventsPerPage)
	return page{Title: "Activity", Section: "activity", Data: struct {
		Events []Event
		Older  int
		Newest bool
	}{newestFirst(st.Events[start:end]), start, end == len(st.Events)}}, nil
}

// Query builds the address of a filtered list, for links from other pages.
func (p page) Query(key, value string) string {
	return "/issues?" + url.Values{key: {value}, "status": {"all"}}.Encode()
}

// With passes part of a page to a shared template that also needs its methods.
func (p page) With(data any) page {
	p.Data = data
	return p
}

// pageVersion is cheap to read and differs after every change to the log, and
// after every new commit if gitDir is given.
func pageVersion(path, gitDir string) (string, error) {
	info, err := os.Stat(path)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%d-%d", info.Size(), info.ModTime().UnixNano()) + refsVersion(gitDir), nil
}

// sendChanges tells an open page its version, now and after each change.
func sendChanges(w http.ResponseWriter, r *http.Request, gitDir string) {
	// Only once, because finding the project from an extra worktree runs Git.
	path, err := projectLog()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	out := http.NewResponseController(w)
	tick := time.NewTicker(500 * time.Millisecond)
	defer tick.Stop()
	sent := ""
	for {
		version, err := pageVersion(path, gitDir)
		if err != nil {
			return // the browser tries again by itself
		}
		if version != sent {
			if _, err := fmt.Fprintf(w, "data: %s\n\n", version); err != nil {
				return
			}
			if err := out.Flush(); err != nil {
				return
			}
			sent = version
		}
		select {
		case <-r.Context().Done():
			return
		case <-tick.C:
		}
	}
}

// Total counts a board column, with the issues that are left out.
func (p page) Total(c column) int { return len(c.Rows) + c.More }
