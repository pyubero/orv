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

func addNote(who string, id ID, text string) (*State, error) {
	if strings.TrimSpace(text) == "" {
		return nil, errors.New("the note can't be empty")
	}
	return change(who, "issue.noted", func(*State, string) (any, error) {
		return issueChange{ID: id, Note: text}, nil
	})
}

// closeIssue also returns the issues that were ready before.
func closeIssue(who string, id ID, text string) (*State, []ID, error) {
	return setClosed(who, id, text, "issue.closed", statusClosed, nil)
}

// reopenIssue also gives up the claim on an issue in progress.
func reopenIssue(who string, id ID, text string) (*State, []ID, error) {
	return setClosed(who, id, text, "issue.reopened", statusOpen, nil)
}

// reopenHeldBy reopens an issue only if holder still has it, or nobody does
// when holder is empty.
func reopenHeldBy(who string, id ID, text, holder string) error {
	_, _, err := setClosed(who, id, text, "issue.reopened", statusOpen, func(is *Issue) error {
		if is.Owner == holder {
			return nil
		}
		now := "claimed by " + is.Owner
		if is.Owner == "" {
			now = "closed"
		}
		return fmt.Errorf("%s changed in the meantime: it is %s now", id, now)
	})
	return err
}

// setClosed runs check, if there is one, on the issue as it is now.
func setClosed(who string, id ID, text, kind, status string, check func(*Issue) error) (st *State, before []ID, err error) {
	st, err = change(who, kind, func(st *State, _ string) (any, error) {
		is, err := st.issue(id)
		if err != nil {
			return nil, err
		}
		if is.Status == status {
			return nil, fmt.Errorf("%s is %s already", id, status)
		}
		if check != nil {
			if err := check(is); err != nil {
				return nil, err
			}
		}
		before = st.readyIDs()
		return issueChange{ID: id, Note: text, Review: status == statusClosed && who != ownerName()}, nil
	})
	return st, before, err
}

// answerQuestion also returns the issues that were ready before.
// An answer to a rule changes the rule.
func answerQuestion(who string, id QID, text string, rule bool, pick func(*Question) (Answer, error)) (st *State, before []ID, err error) {
	kind := map[bool]string{true: "question.ruled", false: "question.answered"}[rule]
	st, err = change(who, kind, func(st *State, _ string) (any, error) {
		q, err := st.question(id)
		if err != nil {
			return nil, err
		}
		if rule || q.Rule {
			if err := mayChangeRules(who); err != nil {
				return nil, err
			}
		}
		before = st.readyIDs()
		a, err := pick(q)
		if text != "" {
			a.Note = text
		}
		return a, err
	})
	return st, before, err
}

// keepAnswer agrees with what an agent chose itself or answered for the owner.
// seen is that answer as the owner saw it, if known, because the page may be older.
func keepAnswer(who string, id QID, seen string) (*State, error) {
	st, _, err := answerQuestion(who, id, "", false, func(q *Question) (Answer, error) {
		switch {
		case !q.ToReview():
			return Answer{}, fmt.Errorf("%s isn't waiting for a review", id)
		case who == q.Answer.By:
			return Answer{}, fmt.Errorf("%s is your own choice or answer, so someone else has to review it", id)
		case seen != "" && seen != tidy(q.Answer.Text):
			return Answer{}, fmt.Errorf("%s changed in the meantime: it is %q now", id, q.Answer.Text)
		}
		return *q.Answer, nil
	})
	return st, err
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

func setProactive(who, level string) (*State, error) {
	if !isLevel(level) {
		return nil, unknownLevel(level)
	}
	return editProject(who, projectData{Proactive: level})
}

// editProject changes the settings that d has.
func editProject(who string, d projectData) (*State, error) {
	return change(who, "project.edited", func(st *State, _ string) (any, error) {
		d := d.changes(st)
		if d == (projectData{}) {
			return nil, errNoChange
		}
		return d, nil
	})
}

// changes leaves out the settings that st has already.
func (d projectData) changes(st *State) projectData {
	if d.Name == st.Name {
		d.Name = ""
	}
	if d.Proactive == st.Proactive {
		d.Proactive = ""
	}
	if d.AutoView != nil && *d.AutoView == st.AutoView {
		d.AutoView = nil
	}
	return d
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
