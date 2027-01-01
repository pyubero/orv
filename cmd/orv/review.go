package main

import (
	"fmt"
	"slices"
	"time"
)

// closing is how an agent finished an issue.
type closing struct {
	By, Note string
	At       time.Time
}

// Seen tells a page's closing from a later one of the same issue.
func (c *closing) Seen() string { return c.At.Format(time.RFC3339Nano) }

// toReview lists the finished issues that the owner hasn't looked at, newest first.
func (st *State) toReview() []*Issue {
	var found []*Issue
	for _, is := range st.Issues {
		if is.ToReview != nil {
			found = append(found, is)
		}
	}
	slices.SortStableFunc(found, func(a, b *Issue) int { return b.ToReview.At.Compare(a.ToReview.At) })
	return found
}

// acceptIssue takes a finished issue off the owner's list. seen is the closing
// that the owner saw, if known, because the page may be older.
func acceptIssue(who string, id ID, text, seen string) (*State, error) {
	return change(who, "issue.accepted", func(st *State, _ string) (any, error) {
		is, err := st.issue(id)
		switch {
		case err != nil:
			return nil, err
		case is.ToReview == nil:
			return nil, fmt.Errorf("%s isn't waiting for a review", id)
		case who == is.ToReview.By:
			return nil, fmt.Errorf("you closed %s yourself, so someone else has to review it", id)
		case seen != "" && seen != is.ToReview.Seen():
			return nil, fmt.Errorf("%s changed in the meantime: %s closed it again", id, is.ToReview.By)
		}
		return issueChange{ID: id, Note: text}, nil
	})
}
