package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"time"
	"unicode"
)

const timeFormat = "2006-01-02 15:04"

var errNoChange = errors.New("nothing to change")

// parse reads flags placed before or after the other arguments, and checks
// how many of those there are. Everything after "--" is taken literally.
func parse(fs *flag.FlagSet, args []string, synopsis string, want int) ([]string, error) {
	fs.SetOutput(io.Discard)
	var literal, found []string
	if i := slices.Index(args, "--"); i >= 0 {
		args, literal = args[:i], args[i+1:]
	}
	for {
		if err := fs.Parse(args); err != nil {
			if errors.Is(err, flag.ErrHelp) {
				fmt.Printf("Usage: orv %s\n", synopsis)
				fs.SetOutput(os.Stdout)
				fs.PrintDefaults()
			} else if strings.Contains(err.Error(), "not defined: -") || strings.Contains(err.Error(), "bad flag syntax: -") {
				err = fmt.Errorf("%w\n(if this is text, put -- before it, after any flags)", err)
			}
			return nil, err
		}
		if fs.NArg() == 0 {
			break
		}
		found = append(found, fs.Arg(0))
		args = fs.Args()[1:]
	}
	found = append(found, literal...)
	if len(found) != want {
		return nil, fmt.Errorf("usage: orv %s\n(put quotes around text with spaces)", synopsis)
	}
	return found, nil
}

func newFlags(name string) *flag.FlagSet { return flag.NewFlagSet(name, flag.ContinueOnError) }

func parseID(text string) (ID, error) {
	var id ID
	if err := id.UnmarshalText([]byte(text)); err != nil {
		return 0, err
	}
	if id == 0 {
		return 0, errors.New("an issue is needed here, like orv-1")
	}
	return id, nil
}

// oneLine checks names and titles, which are shown in lists.
func oneLine(what, text string) (string, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return "", fmt.Errorf("the %s can't be empty", what)
	}
	if strings.ContainsFunc(text, unicode.IsControl) {
		return "", fmt.Errorf("the %s must be a single line of plain text", what)
	}
	return text, nil
}

// clean drops control characters, so text written by an agent can't move the
// cursor or restyle the owner's terminal.
func clean(text string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) && r != '\n' && r != '\t' {
			return -1
		}
		return r
	}, text)
}

func say(format string, args ...any) { fmt.Print(clean(fmt.Sprintf(format, args...))) }

func note(format string, args ...any) {
	fmt.Fprint(os.Stderr, clean("Note: "+fmt.Sprintf(format, args...)+"\n"))
}

func projectLog() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	return findLog(dir)
}

func load() (*State, error) {
	path, err := projectLog()
	if err != nil {
		return nil, err
	}
	events, err := readLog(path)
	if err != nil {
		return nil, err
	}
	return rebuild(events)
}

// change saves the event that decide returns, if the project still follows
// the rules with it, and returns the new state. decide runs under the lock.
func change(who, kind string, decide func(st *State, who string) (data any, err error)) (*State, error) {
	path, err := projectLog()
	if err != nil {
		return nil, err
	}
	who, err = oneLine("name of whoever makes the change", who)
	if err != nil {
		return nil, err
	}
	var st *State
	err = updateLog(path, func(events []Event) (Event, error) {
		if len(events) == 0 {
			return Event{}, errNoProject
		}
		var err error
		if st, err = rebuild(events); err != nil {
			return Event{}, err
		}
		data, err := decide(st, who)
		if err != nil {
			return Event{}, err
		}
		raw, err := json.Marshal(data)
		if err != nil {
			return Event{}, err
		}
		// updateLog sets the time that is saved, a moment later.
		e := Event{Time: time.Now().UTC(), Actor: who, Type: kind, Data: raw}
		if err := st.apply(e); err != nil {
			return Event{}, err
		}
		return e, st.check()
	})
	if err != nil && !errors.Is(err, errNoChange) {
		return nil, err
	}
	return st, nil
}

// line shows an issue in a list.
func (st *State) line(is *Issue) string {
	text := fmt.Sprintf("%s  %s", is.ID, is.Title)
	if len(is.Labels) > 0 {
		text += "  [" + strings.Join(is.Labels, ", ") + "]"
	}
	if state := st.stateText(is); state != "" {
		text += "  (" + state + ")"
	}
	return text
}

// stateText says in words where an issue stands. It is empty for one that is
// ready to start.
func (st *State) stateText(is *Issue) string {
	if is.Status == statusClosed {
		return "closed"
	}
	var parts []string
	if is.Status == statusInProgress {
		parts = append(parts, "in progress: "+is.Owner)
	}
	if blocked := st.blockedBy(is); len(blocked) > 0 {
		parts = append(parts, "blocked by "+strings.Join(blocked, ", "))
	}
	if hold := st.holdText(is); hold != "" {
		parts = append(parts, hold)
	}
	return strings.Join(parts, ", ")
}

func cmdStatus(args []string) error {
	fs := newFlags("orv")
	asJSON := jsonFlag(fs)
	if _, err := parse(fs, args, "[--json]", 0); err != nil {
		return err
	}
	st, err := load()
	if err != nil {
		return err
	}
	by := st.group(st.Issues)
	waiting := st.unanswered()
	if *asJSON {
		return sayJSON(struct {
			Name       string      `json:"name"`
			Questions  []*Question `json:"questions"`
			Review     []*Question `json:"to_review"`
			Issues     int         `json:"issues"`
			Closed     int         `json:"issues_closed"`
			InProgress []issueView `json:"in_progress"`
			Ready      []issueView `json:"ready"`
			Finished   []issueView `json:"issues_to_review"`
		}{st.Name, list(waiting), list(st.questionsWhere((*Question).ToReview)), len(st.Issues), len(by.Closed), st.views(by.Started), st.views(by.Ready), st.views(st.toReview())})
	}
	if len(waiting) == 1 {
		say("1 question needs you\n")
	} else if len(waiting) > 1 {
		say("%d questions need you\n", len(waiting))
	}
	for _, q := range waiting {
		say("  %s\n", q.line())
	}
	if len(waiting) > 0 {
		say("\n")
	}
	if review := st.unreviewed(); len(review) > 0 {
		say("Decided without you; `orv keep` or `orv answer` settles it\n")
		for _, q := range review {
			say("%s\n", indent(q.line()+"\n"+indent(q.answerLine())))
		}
		say("\n")
	}
	if recorded := st.unconfirmed(); len(recorded) > 0 {
		say("Answered for you; `orv keep` confirms it, and `orv answer` changes it\n")
		for _, q := range recorded {
			say("%s\n", indent(q.line()+"\n"+indent(q.answerLine())))
		}
		say("\n")
	}
	if finished := st.toReview(); len(finished) > 0 {
		say("Finished, not reviewed yet; `orv keep` accepts it, and `orv reopen` sends it back\n")
		for _, is := range finished[:min(len(finished), 8)] {
			say("  %s  %s  (by %s)\n", is.ID, is.Title, is.ToReview.By)
		}
		if len(finished) > 8 {
			say("  All %d: orv list --status to-review\n", len(finished))
		}
		say("\n")
	}
	say("%s: %d of %d issues closed\n", st.Name, len(by.Closed), len(st.Issues))
	for _, group := range []struct {
		name   string
		issues []*Issue
	}{{"In progress", by.Started}, {"Ready to start", by.Ready}} {
		if len(group.issues) == 0 {
			continue
		}
		say("\n%s\n", group.name)
		for _, is := range group.issues {
			say("  %s\n", st.line(is))
		}
	}
	return nil
}

// issueFlags adds the flags that new and edit share.
func issueFlags(fs *flag.FlagSet, c *issueChange, labels *[]string, after *[]ID) {
	fs.Func("text", "a longer `description`", func(s string) error { c.Text = &s; return nil })
	fs.Func("label", "add a `label`; can be repeated", func(s string) error {
		s, err := oneLine("label", s)
		if strings.Contains(s, ",") { // the dashboard separates labels with commas
			err = errors.New("a label can't contain a comma; repeat --label for each one")
		}
		*labels = append(*labels, s)
		return err
	})
	fs.Func("milestone", "the milestone's `name`; created if it's new", func(s string) error {
		s, err := oneLine("milestone", s)
		if s == "none" {
			s = ""
		}
		c.Milestone = &s
		return err
	})
	fs.Func("parent", "the `issue` this is part of", func(s string) error {
		c.Parent = new(ID)
		return c.Parent.UnmarshalText([]byte(s))
	})
	fs.Func("after", "an `issue` to wait for; can be repeated", func(s string) error {
		id, err := parseID(s)
		*after = append(*after, id)
		return err
	})
}

// merge adds and removes values, leaving a sorted list without repeats.
func merge[T ~int | ~string](current, add, remove []T) *[]T {
	out := slices.Concat(current, add)
	out = slices.DeleteFunc(out, func(v T) bool { return slices.Contains(remove, v) })
	slices.Sort(out)
	out = list(slices.Compact(out)) // null in the log would mean "unchanged"
	return &out
}

// isNewMilestone tells whether a change names a milestone that doesn't exist
// yet, so a typing mistake doesn't create one unnoticed.
func (st *State) isNewMilestone(c issueChange) bool {
	return c.Milestone != nil && *c.Milestone != "" && st.milestone(*c.Milestone) == nil
}

func cmdNew(args []string) error {
	var c issueChange
	var labels []string
	var after []ID
	fs := newFlags("new")
	issueFlags(fs, &c, &labels, &after)
	pos, err := parse(fs, args, `new "title" [flags]`, 1)
	if err != nil {
		return err
	}
	title, err := oneLine("title", pos[0])
	if err != nil {
		return err
	}
	c.Title = &title
	if len(labels) > 0 {
		c.Labels = merge(nil, labels, nil)
	}
	if len(after) > 0 {
		c.After = merge(nil, after, nil)
	}
	st, id, newMilestone, err := addIssue(actor(), c)
	if err != nil {
		return err
	}
	if newMilestone {
		note("created milestone %s", *c.Milestone)
	}
	say("%s\n", st.line(st.Issues[id-1]))
	return nil
}

func cmdEdit(args []string) error {
	var c issueChange
	var labels, unlabel []string
	var after, notAfter []ID
	fs := newFlags("edit")
	issueFlags(fs, &c, &labels, &after)
	fs.Func("title", "a new `title`", func(s string) error {
		s, err := oneLine("title", s)
		c.Title = &s
		return err
	})
	fs.Func("unlabel", "remove a `label`; can be repeated", func(s string) error {
		unlabel = append(unlabel, strings.TrimSpace(s))
		return nil
	})
	fs.Func("not-after", "stop waiting for an `issue`; can be repeated", func(s string) error {
		id, err := parseID(s)
		notAfter = append(notAfter, id)
		return err
	})
	pos, err := parse(fs, args, "edit <issue> [flags]\nUse --milestone none or --parent none to clear them.", 1)
	if err != nil {
		return err
	}
	if fs.NFlag() == 0 {
		return errors.New("nothing to change; see `orv edit -h`")
	}
	id, err := parseID(pos[0])
	if err != nil {
		return err
	}
	st, newMilestone, err := editIssue(actor(), id, func(is *Issue) (issueChange, error) {
		if len(labels)+len(unlabel) > 0 {
			c.Labels = merge(is.Labels, labels, unlabel)
		}
		if len(after)+len(notAfter) > 0 {
			c.After = merge(is.After, after, notAfter)
		}
		return c, nil
	})
	if err != nil {
		return err
	}
	if newMilestone {
		note("created milestone %s", *c.Milestone)
	}
	say("%s\n", st.line(st.Issues[id-1]))
	return nil
}

type issueFilter struct{ Status, Label, Milestone string }

// issueStatuses are the values a filter accepts. An empty one means not closed.
var issueStatuses = []string{statusOpen, statusInProgress, "ready", "blocked", "on-hold", statusClosed, "to-review", "all"}

func (st *State) filter(f issueFilter) ([]*Issue, error) {
	if f.Status != "" && !slices.Contains(issueStatuses, f.Status) {
		return nil, fmt.Errorf("unknown status %q; use one of: %s", f.Status, strings.Join(issueStatuses, ", "))
	}
	var found []*Issue
	for _, is := range st.Issues {
		var match bool
		switch f.Status {
		case "":
			match = is.Status != statusClosed
		case "all":
			match = true
		case "ready":
			match = st.ready(is)
		case "blocked":
			match = is.Status != statusClosed && len(st.blockedBy(is)) > 0
		case "on-hold":
			match = st.heldBy(is) != nil
		case "to-review":
			match = is.ToReview != nil
		default:
			match = is.Status == f.Status
		}
		if match && (f.Label == "" || slices.Contains(is.Labels, f.Label)) &&
			(f.Milestone == "" || is.Milestone == f.Milestone) {
			found = append(found, is)
		}
	}
	return found, nil
}

func cmdList(args []string) error {
	var f issueFilter
	fs := newFlags("list")
	fs.StringVar(&f.Status, "status", "", "only `status`: "+strings.Join(issueStatuses, ", "))
	fs.StringVar(&f.Label, "label", "", "only issues with this `label`")
	fs.StringVar(&f.Milestone, "milestone", "", "only issues in this milestone (`name`)")
	all := fs.Bool("all", false, "include closed issues")
	asJSON := jsonFlag(fs)
	if _, err := parse(fs, args, "list [flags]", 0); err != nil {
		return err
	}
	if *all && f.Status == "" {
		f.Status = "all"
	}
	st, err := load()
	if err != nil {
		return err
	}
	found, err := st.filter(f)
	if err != nil {
		return err
	}
	if *asJSON {
		return sayJSON(st.views(found))
	}
	for _, is := range found {
		say("%s\n", st.line(is))
	}
	return nil
}

func showQuestion(name string, asJSON bool) error {
	var id QID
	if err := id.UnmarshalText([]byte(name)); err != nil {
		return err
	}
	st, err := load()
	if err != nil {
		return err
	}
	q, err := st.question(id)
	if err != nil {
		return err
	}
	if asJSON {
		return sayJSON(q)
	}
	q.sayFull()
	return st.sayReliedOn(q)
}

func cmdShow(args []string) error {
	fs := newFlags("show")
	asJSON := jsonFlag(fs)
	pos, err := parse(fs, args, "show <issue or question> [--json]", 1)
	if err != nil {
		return err
	}
	if strings.HasPrefix(pos[0], "q-") {
		return showQuestion(pos[0], *asJSON)
	}
	id, err := parseID(pos[0])
	if err != nil {
		return err
	}
	st, err := load()
	if err != nil {
		return err
	}
	is, err := st.issue(id)
	if err != nil {
		return err
	}
	children, history := st.children(id), st.history(id)
	childIDs := []ID{}
	for _, child := range children {
		childIDs = append(childIDs, child.ID)
	}
	path, err := projectLog()
	if err != nil {
		return err
	}
	commits, err := commitsFor(projectDir(path), id)
	if err != nil {
		note("couldn't look for commits: %v", err)
	}
	if *asJSON {
		return sayJSON(struct {
			issueView
			SubIssues []ID        `json:"sub_issues"`
			Questions []*Question `json:"questions"`
			Commits   []Commit    `json:"commits"`
			History   []Event     `json:"history"`
		}{st.view(is), childIDs, list(st.questionsOn(id)), list(commits), history})
	}
	say("%s\n", st.line(is))
	if is.Milestone != "" {
		say("Milestone: %s\n", is.Milestone)
	}
	if is.Parent != 0 {
		say("Part of:   %s\n", st.line(st.Issues[is.Parent-1]))
	}
	if is.Text != "" {
		say("\n%s\n", is.Text)
	}
	if len(children) > 0 {
		say("\nSub-issues\n")
		for _, child := range children {
			say("  %s\n", st.line(child))
		}
	}
	if len(is.After) > 0 {
		say("\nWaits for\n")
		for _, other := range is.After {
			say("  %s\n", st.line(st.Issues[other-1]))
		}
	}
	st.sayIssueQuestions(id)
	if len(commits) > 0 {
		say("\nCommits found in Git\n")
		for _, c := range commits {
			say("  %.10s  %s  %s  %s\n", c.Hash, c.Date.Local().Format(timeFormat), c.Author, c.Subject)
		}
	}
	say("\nHistory\n")
	for _, e := range history {
		say("  %s\n", describe(e))
	}
	return nil
}

func cmdNext(args []string) error {
	fs := newFlags("next")
	start := fs.Bool("start", false, "claim it as well")
	asJSON := jsonFlag(fs)
	if _, err := parse(fs, args, "next [--start] [--json]", 0); err != nil {
		return err
	}
	if !*start {
		st, err := load()
		if err != nil {
			return err
		}
		if who := actor(); who != unknownAgent {
			st.noteUnfinished(who)
		}
		is, err := st.next()
		if err != nil {
			return err
		}
		if *asJSON {
			return sayJSON(st.nextView(is))
		}
		say("%s\n", st.line(is))
		st.sayIssueQuestions(is.ID)
		return nil
	}
	var is *Issue
	st, err := change(actor(), "issue.started", func(st *State, who string) (any, error) {
		if who != unknownAgent {
			st.noteUnfinished(who)
		}
		var err error
		if is, err = st.next(); err != nil {
			return nil, err
		}
		return issueChange{ID: is.ID}, nil
	})
	if err != nil {
		return err
	}
	noteRefs(is.ID)
	st.noteRules(actor())
	if *asJSON {
		return sayJSON(st.nextView(is))
	}
	say("%s  %s\n", is.ID, is.Title)
	st.sayIssueQuestions(is.ID)
	return nil
}

func cmdStart(args []string) error {
	fs := newFlags("start")
	take := fs.Bool("take", false, "take it over from whoever has it")
	pos, err := parse(fs, args, "start <issue> [--take]", 1)
	if err != nil {
		return err
	}
	id, err := parseID(pos[0])
	if err != nil {
		return err
	}
	st, err := change(actor(), "issue.started", func(st *State, who string) (any, error) {
		is, err := st.issue(id)
		if err != nil {
			return nil, err
		}
		if is.Status == statusClosed {
			return nil, fmt.Errorf("%s is closed; reopen it first", id)
		}
		if held := st.heldBy(is); held != nil {
			return nil, fmt.Errorf("%s is %s\n(if the owner says to go on, end the hold first: orv hold %s --end)", id, st.holdText(is), held.ID)
		}
		if is.Status == statusInProgress {
			// Two unnamed agents share a name, so it doesn't prove a claim.
			if is.Owner == who && who != unknownAgent {
				return nil, errNoChange
			}
			if !*take {
				return nil, fmt.Errorf("%s is already being worked on by %s; use --take to take it over", id, is.Owner)
			}
		}
		return issueChange{ID: id}, nil
	})
	if err != nil {
		return err
	}
	noteRefs(id)
	st.noteRules(actor())
	say("%s\n", st.line(st.Issues[id-1]))
	st.sayIssueQuestions(id)
	return nil
}

func cmdNote(args []string) error {
	pos, err := parse(newFlags("note"), args, `note <issue> "text"`, 2)
	if err != nil {
		return err
	}
	id, err := parseID(pos[0])
	if err != nil {
		return err
	}
	st, err := addNote(actor(), id, pos[1])
	if err != nil {
		return err
	}
	say("Noted on %s\n", id)
	st.noteNews(actor(), id)
	return nil
}

func cmdClose(args []string) error {
	return closeOrReopen(args, "close", "what was done", closeIssue)
}

func cmdReopen(args []string) error {
	return closeOrReopen(args, "reopen", "why it's open again", reopenIssue)
}

func closeOrReopen(args []string, name, noteHelp string, do func(who string, id ID, text string) (*State, []ID, error)) error {
	fs := newFlags(name)
	text := fs.String("note", "", "`text` saying "+noteHelp)
	pos, err := parse(fs, args, name+` <issue> [--note "text"]`, 1)
	if err != nil {
		return err
	}
	id, err := parseID(pos[0])
	if err != nil {
		return err
	}
	st, before, err := do(actor(), id, *text)
	if err != nil {
		return err
	}
	say("%s\n", st.line(st.Issues[id-1]))
	if st.Issues[id-1].Status == statusClosed {
		st.noteNews(actor(), id)
		for _, q := range st.questionsOn(id) {
			if q.Open() {
				note("%s was closed with %s unanswered", id, q.ID)
			}
		}
		st.sayNewlyReady(before)
		st.noteNext()
	}
	return nil
}

// noteNext reminds an agent that closed an issue how far to go on by itself.
// The level may have changed since it read the guide.
func (st *State) noteNext() {
	if len(st.readyIDs()) == 0 || actor() == ownerName() {
		return
	}
	for _, l := range levels {
		if l.Name == st.Proactive {
			note("this project's proactiveness is %s: %s", l.Name, l.Next)
		}
	}
}

func (st *State) sayNewlyReady(before []ID) {
	for _, id := range st.readyIDs() {
		if !slices.Contains(before, id) {
			say("Now ready: %s\n", st.line(st.Issues[id-1]))
		}
	}
}

func (st *State) sayIssueQuestions(id ID) {
	if questions := st.questionsOn(id); len(questions) > 0 {
		say("\nQuestions\n")
		sayQuestions(questions)
	}
}

// noteUnfinished reminds an agent of issues it claimed, perhaps in an earlier
// session, that it can go on with.
func (st *State) noteUnfinished(who string) {
	for _, is := range st.Issues {
		if is.Status == statusInProgress && is.Owner == who && len(st.blockedBy(is)) == 0 {
			note("you already have %s in progress; `orv show %s` has the details and any answers", is.ID, is.ID)
		}
	}
}

func (st *State) readyIDs() []ID {
	var ids []ID
	for _, is := range st.Issues {
		if st.ready(is) {
			ids = append(ids, is.ID)
		}
	}
	return ids
}

func cmdMilestone(args []string) error {
	const synopsis = "milestone [--json]\n       orv milestone new|close|reopen <name> [--tag <tag>]"
	if len(args) == 0 || strings.HasPrefix(args[0], "-") {
		fs := newFlags("milestone")
		asJSON := jsonFlag(fs)
		if _, err := parse(fs, args, synopsis, 0); err != nil {
			return err
		}
		st, err := load()
		if err != nil {
			return err
		}
		views := st.milestoneViews()
		if *asJSON {
			return sayJSON(views)
		}
		for _, v := range views {
			state := ""
			if v.Closed {
				state = "  (closed)"
				if v.Tag != "" {
					state = fmt.Sprintf("  (closed, shipped as %s)", v.Tag)
				}
			}
			say("%s  %d of %d issues closed%s\n", v.Name, v.Done, v.Issues, state)
		}
		return nil
	}
	fs := newFlags("milestone")
	tag := fs.String("tag", "", "the Git `tag` it shipped as, when closing")
	pos, err := parse(fs, args, synopsis, 2)
	if err != nil {
		return err
	}
	action, ok := map[string]string{"new": "created", "close": "closed", "reopen": "reopened"}[pos[0]]
	if !ok {
		return errors.New("usage: orv " + synopsis)
	}
	if *tag != "" && action != "closed" {
		return errors.New("--tag only goes with `orv milestone close`")
	}
	if err := changeMilestone(actor(), action, pos[1], *tag); err != nil {
		return err
	}
	if *tag != "" && inGit(".") {
		if _, err := git(".", "rev-parse", "--verify", "--quiet", "refs/tags/"+*tag); err != nil {
			note("Git has no tag %s yet", *tag)
		}
	}
	say("Milestone %s %s\n", strings.TrimSpace(pos[1]), action)
	return nil
}

func cmdLog(args []string) error {
	fs := newFlags("log")
	asJSON := jsonFlag(fs)
	if _, err := parse(fs, args, "log [--json]", 0); err != nil {
		return err
	}
	st, err := load()
	if err != nil {
		return err
	}
	if *asJSON {
		return sayJSON(st.Events)
	}
	for _, e := range st.Events {
		say("%s\n", describe(e))
	}
	return nil
}

func (st *State) eventIssue(e Event) ID {
	if strings.HasPrefix(e.Type, "question.") {
		var d struct{ ID QID }
		json.Unmarshal(e.Data, &d) // already read once by rebuild
		return st.Questions[d.ID-1].Issue
	}
	var c issueChange
	if strings.HasPrefix(e.Type, "issue.") {
		json.Unmarshal(e.Data, &c) // already read once by rebuild
	}
	return c.ID
}

func (st *State) history(id ID) []Event {
	var found []Event
	for _, e := range st.Events {
		if st.eventIssue(e) == id {
			found = append(found, e)
		}
	}
	return found
}

// noteNews tells an agent what others added to an issue since its previous
// entry there, if it ever started the issue. The entry it just made is the
// last one in the history.
func (st *State) noteNews(who string, id ID) {
	st.noteRules(who)
	history := st.history(id)
	news, started := "", false
	for _, e := range history[:len(history)-1] {
		if e.Actor != who {
			news += "\n  " + describe(e)
			continue
		}
		news = ""
		started = started || e.Type == "issue.started"
	}
	if started && news != "" {
		note("new on %s since your last entry; `orv show %s` has the details:%s", id, id, news)
	}
}

func eventNote(e Event) string {
	var c issueChange
	json.Unmarshal(e.Data, &c) // already read once by rebuild
	return c.Note
}

// describe shows an event on one line, followed by its note if it has one.
func describe(e Event) string {
	return fmt.Sprintf("%s  %s  %s", e.Time.Local().Format(timeFormat), e.Actor, summary(e))
}

// summary says what an event did, without who and when, for the terminal and
// reports.
func summary(e Event) string {
	what, note := headline(e)
	if note == "" {
		return what
	}
	if e.Type == "question.answered" || e.Type == "question.ruled" {
		return what + "\n      " + note
	}
	return what + ": " + strings.ReplaceAll(note, "\n", "\n      ")
}

// headline says what an event did, and gives the note that came with it.
func headline(e Event) (what, note string) {
	kind, action, _ := strings.Cut(e.Type, ".")
	what = action + " "
	switch e.Type {
	case "question.asked", "question.assumed":
		var q Question
		json.Unmarshal(e.Data, &q) // already read once by rebuild
		if action == "assumed" {
			q.Text += " " + q.Options[q.Recommend-1]
		}
		if q.Issue != 0 {
			return fmt.Sprintf("%s%s on %s: %s", what, q.ID, q.Issue, q.Text), ""
		}
		return fmt.Sprintf("%s%s: %s", what, q.ID, q.Text), ""
	case "question.answered", "question.ruled":
		var a Answer
		json.Unmarshal(e.Data, &a) // already read once by rebuild
		if action == "ruled" {
			what = "made a rule of "
		}
		return what + a.ID.String() + ": " + a.Text, a.Note
	case "question.unruled":
		var d struct{ ID QID }
		json.Unmarshal(e.Data, &d) // already read once by rebuild
		return "ended the rule " + d.ID.String(), ""
	case "question.withdrawn":
		var w Withdrawal
		json.Unmarshal(e.Data, &w) // already read once by rebuild
		return "withdrew " + w.ID.String(), w.Note
	case "issue.held", "issue.unheld":
		var c issueChange
		json.Unmarshal(e.Data, &c) // already read once by rebuild
		if action == "held" {
			return "put " + c.ID.String() + " on hold", c.Note
		}
		return "ended the hold on " + c.ID.String(), c.Note
	}
	switch kind {
	case "project":
		var d projectData
		json.Unmarshal(e.Data, &d) // already read once by rebuild
		var parts []string
		if action == "edited" {
			if d.Name != "" {
				parts = append(parts, "renamed the project to "+d.Name)
			}
			if d.Proactive != "" {
				parts = append(parts, "set the proactiveness of agents to "+d.Proactive)
			}
		} else {
			what += "project " + d.Name
			if d.Proactive != "" {
				what += ", with " + d.Proactive + " proactiveness"
			}
			parts = append(parts, what)
		}
		if d.AutoView != nil {
			parts = append(parts, "told agents "+map[bool]string{true: "to open", false: "not to open"}[*d.AutoView]+" the dashboard")
		}
		return strings.Join(parts, "; "), ""
	case "milestone":
		var d nameData
		json.Unmarshal(e.Data, &d) // already read once by rebuild
		return what + kind + " " + d.Name, ""
	}
	var c issueChange
	json.Unmarshal(e.Data, &c) // already read once by rebuild
	what += c.ID.String()
	var parts []string
	if c.Title != nil {
		parts = append(parts, fmt.Sprintf("title %q", *c.Title))
	}
	if c.Text != nil {
		parts = append(parts, "description")
	}
	if c.Labels != nil {
		parts = append(parts, "labels ["+strings.Join(*c.Labels, ", ")+"]")
	}
	if c.Milestone != nil {
		parts = append(parts, fmt.Sprintf("milestone %q", *c.Milestone))
	}
	if c.Parent != nil {
		parts = append(parts, "parent "+c.Parent.String())
	}
	if c.After != nil {
		parts = append(parts, "waits for ["+joinIDs(*c.After)+"]")
	}
	if len(parts) > 0 {
		what += ": " + strings.Join(parts, ", ")
	}
	return what, c.Note
}
