package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
)

// reliance is the finished work that may have relied on an answer before it changed.
type reliance struct {
	Old         *Answer // the one before the latest change; nil if it never changed
	Work        []reliedWork
	CommitError string
	Check       *Issue // the issue made to look at the work, if there is one
}

type reliedWork struct {
	*Issue
	Commits []Commit
}

// reliedOn finds the issues that were closed between the first answer to q and
// its latest change: the question's own, and those that waited for that one.
// orv can't know which of them really used the answer.
func (st *State) reliedOn(q *Question) (reliance, error) {
	var r reliance
	var first, changed int // positions in the history
	var now *Answer
	closed := map[ID]int{}
	for i, e := range st.Events {
		switch e.Type {
		case "issue.closed":
			var c struct{ ID ID }
			json.Unmarshal(e.Data, &c) // already read once by rebuild
			closed[c.ID] = i
		case "question.assumed", "question.answered", "question.ruled":
			var a Answer
			json.Unmarshal(e.Data, &a)
			if a.ID != q.ID {
				continue
			}
			if e.Type == "question.assumed" {
				a, _ = q.choose(q.Recommend)
			}
			if now == nil {
				first = i
			} else if now.Text != a.Text || now.Note != a.Note {
				r.Old, changed = now, i
			}
			now = &a
		}
	}
	if r.Old == nil || q.Issue == 0 {
		return r, nil
	}
	waited := st.waitedFor(q.Issue)
	for _, is := range st.Issues {
		if at := closed[is.ID]; waited[is.ID] && is.Status == statusClosed && first < at && at < changed {
			r.Work = append(r.Work, reliedWork{Issue: is})
		}
	}
	if len(r.Work) == 0 {
		return r, nil
	}
	title := recheckTitle(q)
	if i := slices.IndexFunc(st.Issues, func(is *Issue) bool { return is.Title == title }); i >= 0 {
		r.Check = st.Issues[i]
	}

	path, err := projectLog()
	if err != nil {
		return r, err
	}
	commits, err := allCommits(projectDir(path))
	if err != nil {
		r.CommitError = err.Error()
	}
	from := st.Events[first].Time.Truncate(time.Second) // Git keeps whole seconds
	for i := range r.Work {
		for _, c := range commits[r.Work[i].ID] {
			if !c.Date.Before(from) && !c.Date.After(st.Events[changed].Time) {
				r.Work[i].Commits = append(r.Work[i].Commits, c)
			}
		}
	}
	return r, nil
}

// waitedFor returns id and every issue that waited for it, also through others.
func (st *State) waitedFor(id ID) map[ID]bool {
	found := map[ID]bool{id: true}
	for before := 0; before < len(found); {
		before = len(found)
		for _, is := range st.Issues {
			if slices.ContainsFunc(is.After, func(other ID) bool { return found[other] }) {
				found[is.ID] = true
			}
			if found[is.ID] && is.Parent != 0 {
				found[is.Parent] = true
			}
		}
	}
	return found
}

// recheckTitle also tells whether the issue exists already.
func recheckTitle(q *Question) string {
	answer, _, _ := strings.Cut(q.Answer.Text, ":") // options explain themselves after it
	if long := []rune(answer); len(long) > 60 {
		answer = string(long[:59]) + "…"
	}
	return fmt.Sprintf("Check the work done before %s changed to %q", q.ID, answer)
}

func (r reliance) list(bullet string) string {
	var b strings.Builder
	for _, w := range r.Work {
		fmt.Fprintf(&b, "%s%s  %s\n", bullet, w.ID, w.Title)
		for _, c := range w.Commits {
			fmt.Fprintf(&b, "  %s%.10s  %s\n", bullet, c.Hash, c.Subject)
		}
	}
	return b.String()
}

// sayReliedOn lists the work after an answer changed, or nothing.
func (st *State) sayReliedOn(q *Question) error {
	r, err := st.reliedOn(q)
	if err != nil || len(r.Work) == 0 {
		return err
	}
	if r.CommitError != "" {
		note("couldn't look for commits: %s", r.CommitError)
	}
	say("\nFinished before the answer changed from %q, so it may not fit any more\n%s", r.Old.Text, r.list("  "))
	if r.Check != nil {
		say("%s is there to check this\n", r.Check.ID)
	} else {
		say("To create an issue for checking this: orv recheck %s\n", q.ID)
	}
	return nil
}

// addRecheck creates an issue that lists the work to look at again.
func addRecheck(who string, id QID) (*State, ID, error) {
	st, err := load()
	if err != nil {
		return nil, 0, err
	}
	q, err := st.question(id)
	if err != nil {
		return nil, 0, err
	}
	r, err := st.reliedOn(q)
	switch {
	case err != nil:
		return nil, 0, err
	case r.Check != nil:
		return nil, 0, fmt.Errorf("%s is there to check this already", r.Check.ID)
	case len(r.Work) == 0:
		return nil, 0, fmt.Errorf("no finished issue may have relied on an earlier answer to %s", id)
	case r.CommitError != "":
		return nil, 0, errors.New("couldn't look for commits: " + r.CommitError)
	}
	title, now := recheckTitle(q), q.Answer.Text
	if q.Answer.Note != "" {
		now += "\n" + q.Answer.Note
	}
	text := fmt.Sprintf(`The answer to %s changed after this work was finished, so it may not fit any more.

%s
Before: %s
Now: %s

To check:
%s
Done when: all of it fits the new answer.`, id, q.Text, r.Old.Text, now, r.list("- "))
	st, issue, _, err := addIssue(who, issueChange{Title: &title, Text: &text})
	return st, issue, err
}

func cmdRecheck(args []string) error {
	pos, err := parse(newFlags("recheck"), args, "recheck <question>", 1)
	if err != nil {
		return err
	}
	var id QID
	if err := id.UnmarshalText([]byte(pos[0])); err != nil {
		return err
	}
	st, issue, err := addRecheck(actor(), id)
	if err != nil {
		return err
	}
	say("%s\n", st.line(st.Issues[issue-1]))
	return nil
}
