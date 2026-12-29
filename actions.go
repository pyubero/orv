package main

import (
	"errors"
	"fmt"
	"strings"
)

// These are the changes that both the terminal and the dashboard can make.

func addIssue(who string, c issueChange) (st *State, id ID, newMilestone bool, err error) {
	st, err = change(who, "issue.created", func(st *State, _ string) (any, error) {
		c.ID = ID(len(st.Issues) + 1)
		id, newMilestone = c.ID, st.isNewMilestone(c)
		return c, nil
	})
	return st, id, newMilestone, err
}

// editIssue lets build work out the change from the issue as it is now.
func editIssue(who string, id ID, build func(*Issue) (issueChange, error)) (st *State, newMilestone bool, err error) {
	st, err = change(who, "issue.edited", func(st *State, _ string) (any, error) {
		is, err := st.issue(id)
		if err != nil {
			return nil, err
		}
		c, err := build(is)
		c.ID = id
		newMilestone = st.isNewMilestone(c)
		return c, err
	})
	return st, newMilestone, err
}

func addNote(who string, id ID, text string) error {
	if strings.TrimSpace(text) == "" {
		return errors.New("the note can't be empty")
	}
	_, err := change(who, "issue.noted", func(*State, string) (any, error) {
		return issueChange{ID: id, Note: text}, nil
	})
	return err
}

// closeIssue also returns the issues that were ready before.
func closeIssue(who string, id ID, text string) (*State, []ID, error) {
	return setClosed(who, id, text, "issue.closed", statusClosed)
}

// reopenIssue also gives up the claim on an issue in progress.
func reopenIssue(who string, id ID, text string) (*State, []ID, error) {
	return setClosed(who, id, text, "issue.reopened", statusOpen)
}

func setClosed(who string, id ID, text, kind, status string) (st *State, before []ID, err error) {
	st, err = change(who, kind, func(st *State, _ string) (any, error) {
		is, err := st.issue(id)
		if err != nil {
			return nil, err
		}
		if is.Status == status {
			return nil, fmt.Errorf("%s is %s already", id, status)
		}
		before = st.readyIDs()
		return issueChange{ID: id, Note: text}, nil
	})
	return st, before, err
}

// answerQuestion also returns the issues that were ready before.
func answerQuestion(who string, id QID, typed, text string) (st *State, before []ID, err error) {
	st, err = change(who, "question.answered", func(st *State, _ string) (any, error) {
		q, err := st.question(id)
		if err != nil {
			return nil, err
		}
		before = st.readyIDs()
		a, err := q.pick(typed)
		a.Note = text
		return a, err
	})
	return st, before, err
}

// withdrawQuestion also returns the issues that were ready before.
func withdrawQuestion(who string, id QID, text string) (st *State, before []ID, err error) {
	st, err = change(who, "question.withdrawn", func(st *State, _ string) (any, error) {
		q, err := st.question(id)
		if err != nil {
			return nil, err
		}
		if q.Withdrawn != nil {
			return nil, fmt.Errorf("%s is withdrawn already", id)
		}
		if q.Answer != nil {
			return nil, fmt.Errorf("%s has an answer already, so it isn't waiting for anyone", id)
		}
		before = st.readyIDs()
		return Withdrawal{ID: id, Note: strings.TrimSpace(text)}, nil
	})
	return st, before, err
}

// changeMilestone takes created, closed or reopened as its action.
func changeMilestone(who, action, name, tag string) error {
	name, err := oneLine("milestone", name)
	if err != nil {
		return err
	}
	if name == "none" {
		return errors.New(`"none" can't be a milestone; it means "no milestone"`)
	}
	if tag != "" {
		if tag, err = oneLine("tag", tag); err != nil {
			return err
		}
	}
	_, err = change(who, "milestone."+action, func(st *State, _ string) (any, error) {
		// Closing it again is how to record a tag afterwards.
		if m := st.milestone(name); m != nil && action != "created" && m.Closed == (action == "closed") && tag == "" {
			return nil, fmt.Errorf("milestone %s is %s already", name, map[bool]string{true: "closed", false: "open"}[m.Closed])
		}
		return nameData{Name: name, Tag: tag}, nil
	})
	return err
}
