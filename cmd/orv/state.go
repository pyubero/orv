package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// ID is an issue number, written orv-1. Zero means "no issue", written none.
type ID int

func (id ID) String() string {
	if id == 0 {
		return "none"
	}
	return fmt.Sprintf("orv-%d", int(id))
}

func (id ID) MarshalText() ([]byte, error) { return []byte(id.String()), nil }

// UnmarshalText also accepts a bare number, for typing.
func (id *ID) UnmarshalText(text []byte) error {
	if string(text) == "none" {
		*id = 0
		return nil
	}
	n, err := strconv.Atoi(strings.TrimPrefix(string(text), "orv-"))
	if err != nil || n < 1 {
		return fmt.Errorf("%q is not an issue; write it like orv-1", text)
	}
	*id = ID(n)
	return nil
}

const (
	statusOpen       = "open"
	statusInProgress = "in-progress"
	statusClosed     = "closed"
)

type Issue struct {
	ID        ID
	Title     string
	Text      string
	Labels    []string
	Milestone string
	Parent    ID
	After     []ID
	Status    string
	Owner     string   // who claimed it; empty unless in progress
	Hold      string   // why it is on hold; empty unless it is
	ToReview  *closing // by an agent, until the owner has looked at it
}

type Milestone struct {
	Name   string
	Closed bool
	Tag    string // the Git tag it shipped as
}

// issueChange is the data of every issue event. In an edit, nil means unchanged.
type issueChange struct {
	ID        ID        `json:"id"`
	Title     *string   `json:"title,omitempty"`
	Text      *string   `json:"text,omitempty"`
	Labels    *[]string `json:"labels,omitempty"`
	Milestone *string   `json:"milestone,omitempty"`
	Parent    *ID       `json:"parent,omitempty"`
	After     *[]ID     `json:"after,omitempty"`
	Note      string    `json:"note,omitempty"`
	Review    bool      `json:"review,omitempty"` // closed by an agent, so the owner should look at it
}

type nameData struct {
	Name string `json:"name"`
	Tag  string `json:"tag,omitempty"`
}

type projectData struct {
	Name      string `json:"name,omitempty"`
	Proactive string `json:"proactive,omitempty"`
	AutoView  *bool  `json:"auto_view,omitempty"`
}

// State is the project as it stands after all events in the log.
type State struct {
	Name       string
	Proactive  string   // one of levels
	AutoView   bool     // whether agents open the dashboard by themselves
	Issues     []*Issue // in number order: Issues[0] is orv-1
	Milestones []*Milestone
	Questions  []*Question // in number order
	Events     []Event
}

func rebuild(events []Event) (*State, error) {
	st := &State{}
	for i, e := range events {
		if err := st.apply(e); err != nil {
			return nil, fmt.Errorf("log line %d: %w", i+1, err)
		}
	}
	// Only a log edited by hand can fail this.
	if err := st.check(); err != nil {
		return nil, fmt.Errorf("the log doesn't add up: %w", err)
	}
	return st, nil
}

func (st *State) issue(id ID) (*Issue, error) {
	if id < 1 || int(id) > len(st.Issues) {
		return nil, fmt.Errorf("there is no issue %s", id)
	}
	return st.Issues[id-1], nil
}

func (st *State) milestone(name string) *Milestone {
	for _, m := range st.Milestones {
		if m.Name == name {
			return m
		}
	}
	return nil
}

func (st *State) apply(e Event) error {
	st.Events = append(st.Events, e)
	kind, action, _ := strings.Cut(e.Type, ".")
	switch kind {
	case "project":
		var d projectData
		if err := json.Unmarshal(e.Data, &d); err != nil {
			return err
		}
		return st.applyProject(e.Type, action, d)
	case "milestone":
		var d nameData
		if err := json.Unmarshal(e.Data, &d); err != nil {
			return err
		}
		return st.applyMilestone(e.Type, action, d)
	case "issue":
		var c issueChange
		if err := json.Unmarshal(e.Data, &c); err != nil {
			return err
		}
		return st.applyIssue(e, action, c)
	case "question":
		return st.applyQuestion(e, action)
	}
	return unknownEvent(e.Type)
}

func unknownEvent(kind string) error {
	return fmt.Errorf("unknown entry %q; it may come from a newer version of orv", kind)
}

func (st *State) applyProject(kind, action string, d projectData) error {
	switch action {
	case "created":
		// For what wasn't asked: set up without a terminal, or by an older version.
		st.Proactive, st.AutoView = defaultLevel, true
	case "edited":
	default:
		return unknownEvent(kind)
	}
	if d.Name != "" {
		st.Name = d.Name
	}
	if d.Proactive != "" {
		if !isLevel(d.Proactive) {
			return unknownLevel(d.Proactive)
		}
		st.Proactive = d.Proactive
	}
	if d.AutoView != nil {
		st.AutoView = *d.AutoView
	}
	return nil
}

func (st *State) applyMilestone(kind, action string, d nameData) error {
	name := d.Name
	m := st.milestone(name)
	if action == "created" {
		if m != nil {
			return fmt.Errorf("there is already a milestone %q", name)
		}
		st.Milestones = append(st.Milestones, &Milestone{Name: name})
		return nil
	}
	if m == nil {
		return fmt.Errorf("there is no milestone %q", name)
	}
	switch action {
	case "closed":
		m.Closed, m.Tag = true, d.Tag
	case "reopened":
		m.Closed, m.Tag = false, ""
	default:
		return unknownEvent(kind)
	}
	return nil
}

func (st *State) applyIssue(e Event, action string, c issueChange) error {
	if action == "created" {
		if int(c.ID) != len(st.Issues)+1 {
			return fmt.Errorf("issue %s is out of order", c.ID)
		}
		st.Issues = append(st.Issues, &Issue{ID: c.ID, Status: statusOpen})
	}
	is, err := st.issue(c.ID)
	if err != nil {
		return err
	}
	switch action {
	case "created", "edited":
		set(&is.Title, c.Title)
		set(&is.Text, c.Text)
		set(&is.Labels, c.Labels)
		set(&is.Milestone, c.Milestone)
		set(&is.Parent, c.Parent)
		set(&is.After, c.After)
		// Naming a milestone for the first time creates it.
		if is.Milestone != "" && st.milestone(is.Milestone) == nil {
			st.Milestones = append(st.Milestones, &Milestone{Name: is.Milestone})
		}
	case "started":
		is.Status, is.Owner = statusInProgress, e.Actor
	case "noted":
	case "closed":
		is.Status, is.Owner, is.Hold = statusClosed, "", ""
		if c.Review { // older versions don't mark it, so what was finished with them isn't listed
			is.ToReview = &closing{e.Actor, c.Note, e.Time}
		}
	case "accepted":
		is.ToReview = nil
	case "reopened":
		is.Status, is.Owner, is.ToReview = statusOpen, "", nil
	case "held":
		is.Status, is.Owner, is.Hold = statusOpen, "", c.Note
	case "unheld":
		is.Hold = ""
	default:
		return unknownEvent(e.Type)
	}
	return nil
}

func set[T any](field *T, value *T) {
	if value != nil {
		*field = *value
	}
}

// children lists the sub-issues of an issue.
func (st *State) children(id ID) []*Issue {
	var found []*Issue
	for _, is := range st.Issues {
		if is.Parent == id {
			found = append(found, is)
		}
	}
	return found
}

func (st *State) openChildren(id ID) []ID {
	var ids []ID
	for _, is := range st.children(id) {
		if is.Status != statusClosed {
			ids = append(ids, is.ID)
		}
	}
	return ids
}

// blockedBy lists what holds this issue up: open issues it waits for, its own
// open sub-issues, and blocking questions still waiting for an answer.
func (st *State) blockedBy(is *Issue) []string {
	var ids []ID
	for _, id := range is.After {
		if st.Issues[id-1].Status != statusClosed {
			ids = append(ids, id)
		}
	}
	var names []string
	for _, id := range *merge(ids, st.openChildren(is.ID), nil) {
		names = append(names, id.String())
	}
	for _, q := range st.Questions {
		if q.Issue == is.ID && q.Blocking && q.Open() {
			names = append(names, q.ID.String())
		}
	}
	return names
}

func (st *State) ready(is *Issue) bool {
	return is.Status == statusOpen && len(st.blockedBy(is)) == 0 && st.heldBy(is) == nil
}

// groups holds issues by where they stand, each in exactly one group. Blocked
// has only those that nobody has started, and Held also those that are blocked
// as well.
type groups struct{ Ready, Blocked, Held, Started, Closed []*Issue }

func (st *State) group(issues []*Issue) groups {
	var by groups
	for _, is := range issues {
		switch {
		case is.Status == statusClosed:
			by.Closed = append(by.Closed, is)
		case is.Status == statusInProgress:
			by.Started = append(by.Started, is)
		case st.heldBy(is) != nil:
			by.Held = append(by.Held, is)
		case st.ready(is):
			by.Ready = append(by.Ready, is)
		default:
			by.Blocked = append(by.Blocked, is)
		}
	}
	return by
}

func (st *State) next() (*Issue, error) {
	for _, is := range st.Issues {
		if st.ready(is) {
			return is, nil
		}
	}
	return nil, errors.New("no issue is ready to start")
}

// check refuses states that must never be saved. It runs on the result of
// each change, so every command follows the same rules.
func (st *State) check() error {
	for _, is := range st.Issues {
		if is.Parent != 0 {
			if _, err := st.issue(is.Parent); err != nil {
				return err
			}
		}
		for _, id := range is.After {
			if _, err := st.issue(id); err != nil {
				return err
			}
		}
	}
	// The change may have closed the one or opened the other, so say both ways out.
	for _, is := range st.Issues {
		if is.Status == statusClosed {
			if open := st.openChildren(is.ID); len(open) > 0 {
				return fmt.Errorf("%s would be closed with open sub-issues: %s; close those first, or reopen %s", is.ID, joinIDs(open), is.ID)
			}
		} else if m := st.milestone(is.Milestone); m != nil && m.Closed {
			return fmt.Errorf("milestone %q would be closed with %s still open; close the issue first, or reopen the milestone", m.Name, is.ID)
		}
	}
	return st.checkLoops()
}

// checkLoops treats a parent as waiting for its sub-issues, because it can't
// be closed before them. That also catches a sub-issue waiting for its parent.
func (st *State) checkLoops() error {
	waits := make(map[ID][]ID)
	for _, is := range st.Issues {
		waits[is.ID] = append(waits[is.ID], is.After...)
		if is.Parent != 0 {
			waits[is.Parent] = append(waits[is.Parent], is.ID)
		}
	}
	done := make(map[ID]bool)
	var path []ID
	var visit func(ID) error
	visit = func(id ID) error {
		if i := slices.Index(path, id); i >= 0 {
			return fmt.Errorf("these issues would wait for each other forever: %s", joinIDs(append(path[i:], id)))
		}
		if done[id] {
			return nil
		}
		path = append(path, id)
		for _, other := range waits[id] {
			if err := visit(other); err != nil {
				return err
			}
		}
		path = path[:len(path)-1]
		done[id] = true
		return nil
	}
	for _, is := range st.Issues {
		if err := visit(is.ID); err != nil {
			return err
		}
	}
	return nil
}

func joinIDs(ids []ID) string {
	var names []string
	for _, id := range ids {
		names = append(names, id.String())
	}
	return strings.Join(names, ", ")
}
