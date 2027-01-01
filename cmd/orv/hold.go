package main

import (
	"errors"
	"fmt"
	"strings"
)

// heldBy is the issue whose hold keeps this one from being started: itself, or
// one that it is part of. Work that somebody has started already goes on.
func (st *State) heldBy(is *Issue) *Issue {
	if is.Status != statusOpen {
		return nil
	}
	for is.Hold == "" {
		if is.Parent == 0 {
			return nil
		}
		is = st.Issues[is.Parent-1]
	}
	return is
}

// holdText says why an issue is on hold, and is empty for one that isn't.
func (st *State) holdText(is *Issue) string {
	held := st.heldBy(is)
	if held == nil {
		return ""
	}
	if held != is {
		return fmt.Sprintf("on hold with %s: %s", held.ID, held.Hold)
	}
	return "on hold: " + held.Hold
}

// holdIssue also gives up the claim on an issue in progress, so that it is
// ready for anyone once the hold ends.
func holdIssue(who string, id ID, why string) (st *State, before []ID, err error) {
	if strings.TrimSpace(why) == "" {
		return nil, nil, errors.New("say why it goes on hold, so that others know when it can go on")
	}
	if why, err = oneLine("reason", why); err != nil {
		return nil, nil, err
	}
	st, err = change(who, "issue.held", func(st *State, _ string) (any, error) {
		is, err := st.issue(id)
		if err != nil {
			return nil, err
		}
		if is.Status == statusClosed {
			return nil, fmt.Errorf("%s is closed, so there is nothing to put on hold", id)
		}
		before = st.readyIDs()
		return issueChange{ID: id, Note: why}, nil
	})
	return st, before, err
}

// endHold also returns the issues that were ready before.
func endHold(who string, id ID, why string) (st *State, before []ID, err error) {
	st, err = change(who, "issue.unheld", func(st *State, _ string) (any, error) {
		is, err := st.issue(id)
		if err != nil {
			return nil, err
		}
		if is.Hold == "" {
			if held := st.heldBy(is); held != nil {
				return nil, fmt.Errorf("%s is part of %s, which is on hold; end that hold instead", id, held.ID)
			}
			return nil, fmt.Errorf("%s isn't on hold", id)
		}
		before = st.readyIDs()
		return issueChange{ID: id, Note: strings.TrimSpace(why)}, nil
	})
	return st, before, err
}

func cmdHold(args []string) error {
	fs := newFlags("hold")
	why := fs.String("why", "", "the `reason`, such as \"not before the launch\" or \"the owner does this\"")
	end := fs.Bool("end", false, "end the hold, so that the issue can be started")
	pos, err := parse(fs, args, "hold <issue> --why \"reason\"\n       orv hold <issue> --end", 1)
	if err != nil {
		return err
	}
	id, err := parseID(pos[0])
	if err != nil {
		return err
	}
	do := holdIssue
	if *end {
		do = endHold
	}
	st, before, err := do(actor(), id, *why)
	if err != nil {
		return err
	}
	say("%s\n", st.line(st.Issues[id-1]))
	st.sayNewlyReady(append(before, id)) // its own line says so already
	return nil
}
