package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"strings"
	"unicode"
)

// issueView is an issue as --json shows it. Lists are always present, even
// when empty; other fields are left out when there is nothing to say.
type issueView struct {
	ID        ID       `json:"id"`
	Title     string   `json:"title"`
	Text      string   `json:"text,omitempty"`
	Status    string   `json:"status"`
	Owner     string   `json:"owner,omitempty"`
	Ready     bool     `json:"ready"`
	BlockedBy []string `json:"blocked_by"`
	OnHold    string   `json:"on_hold,omitempty"`
	ToReview  bool     `json:"to_review,omitempty"`
	Labels    []string `json:"labels"`
	Milestone string   `json:"milestone,omitempty"`
	Parent    ID       `json:"parent,omitempty"`
	After     []ID     `json:"after"`
}

type milestoneView struct {
	Name   string `json:"name"`
	Closed bool   `json:"closed"`
	Tag    string `json:"tag,omitempty"`
	Issues int    `json:"issues"`
	Done   int    `json:"issues_closed"`
}

func (st *State) view(is *Issue) issueView {
	v := issueView{
		ID: is.ID, Title: is.Title, Text: is.Text, Status: is.Status, Owner: is.Owner,
		Ready: st.ready(is), Labels: list(is.Labels), Milestone: is.Milestone,
		Parent: is.Parent, After: list(is.After), BlockedBy: []string{}, ToReview: is.ToReview != nil,
	}
	if is.Status != statusClosed {
		v.BlockedBy = list(st.blockedBy(is))
	}
	if held := st.heldBy(is); held != nil {
		v.OnHold = held.Hold
	}
	return v
}

// nextView adds the questions, so that whoever starts an issue sees the answers.
func (st *State) nextView(is *Issue) any {
	return struct {
		issueView
		Questions []*Question `json:"questions"`
	}{st.view(is), list(st.questionsOn(is.ID))}
}

func (st *State) views(issues []*Issue) []issueView {
	out := []issueView{}
	for _, is := range issues {
		out = append(out, st.view(is))
	}
	return out
}

// list makes an empty list print as [] rather than null.
func list[T any](values []T) []T {
	if values == nil {
		return []T{}
	}
	return values
}

func jsonFlag(fs *flag.FlagSet) *bool {
	return fs.Bool("json", false, "print JSON")
}

func sayJSON(v any) error {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		return err
	}
	// JSON allows some control characters as they are; escaping them keeps the
	// value intact and the terminal safe.
	var out strings.Builder
	for _, r := range buf.String() {
		if unicode.IsControl(r) && r != '\n' {
			fmt.Fprintf(&out, `\u%04x`, r)
		} else {
			out.WriteRune(r)
		}
	}
	fmt.Print(out.String())
	return nil
}
