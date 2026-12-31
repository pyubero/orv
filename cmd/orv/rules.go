package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
)

// A rule is an answer that counts for the whole project. orv tells agents about
// it but doesn't enforce it.

func (st *State) rules() []*Question {
	return st.questionsWhere(func(q *Question) bool { return q.Rule })
}

func (q *Question) ruleLine() string {
	text := fmt.Sprintf("%s  %s %s", q.ID, q.Text, q.Answer.Text)
	if q.Answer.Note != "" {
		text += "\n" + indent(q.Answer.Note)
	}
	return text
}

func mayChangeRules(who string) error {
	if who != ownerName() {
		return errors.New("only the owner makes, changes and ends rules; ask them to do it, in the terminal or on the dashboard")
	}
	return nil
}

// startRule makes the answer that a question has a rule.
func startRule(who string, id QID) (*State, error) {
	st, _, err := answerQuestion(who, id, "", true, func(q *Question) (Answer, error) {
		switch {
		case q.Rule:
			return Answer{}, fmt.Errorf("%s is a rule already", id)
		case q.Answer == nil:
			return Answer{}, fmt.Errorf("%s has no answer yet; `orv answer` with --rule gives one that is a rule", id)
		case q.Unreviewed:
			return Answer{}, fmt.Errorf("%s isn't reviewed yet; use `orv keep` or `orv answer` first", id)
		}
		return *q.Answer, nil
	})
	return st, err
}

func endRule(who string, id QID) (*State, error) {
	if err := mayChangeRules(who); err != nil {
		return nil, err
	}
	return change(who, "question.unruled", func(st *State, _ string) (any, error) {
		q, err := st.question(id)
		if err != nil {
			return nil, err
		}
		if !q.Rule {
			return nil, fmt.Errorf("%s isn't a rule", id)
		}
		return struct {
			ID QID `json:"id"`
		}{id}, nil
	})
}

func cmdRule(args []string) error {
	if len(args) == 0 {
		st, err := load()
		if err != nil {
			return err
		}
		for _, q := range st.rules() {
			say("%s\n", q.ruleLine())
		}
		return nil
	}
	fs := newFlags("rule")
	end := fs.Bool("end", false, "it is no longer a rule; the answer stays")
	pos, err := parse(fs, args, "rule [<question> [--end]]", 1)
	if err != nil {
		return err
	}
	var id QID
	if err := id.UnmarshalText([]byte(pos[0])); err != nil {
		return err
	}
	do := startRule
	if *end {
		do = endRule
	}
	st, err := do(actor(), id)
	if err != nil {
		return err
	}
	sayQuestions(st.Questions[id-1 : id])
	return nil
}

// noteRules tells an agent which rules changed since its previous entry, on any
// issue. The entry it just made is the last event. Only entries that call this
// count, so that no change is missed.
func (st *State) noteRules(who string) {
	tells := []string{"issue.started", "issue.noted", "issue.closed", "question.asked", "question.assumed"}
	changed := map[QID]bool{}
	for _, e := range st.Events[:len(st.Events)-1] {
		if e.Actor == who {
			if slices.Contains(tells, e.Type) {
				clear(changed)
			}
			continue
		}
		var about struct{ ID QID }
		switch e.Type {
		case "question.ruled", "question.unruled", "question.answered":
			json.Unmarshal(e.Data, &about) // already read once by rebuild
			// An answer only matters here if it is a rule.
			if e.Type != "question.answered" || st.Questions[about.ID-1].Rule {
				changed[about.ID] = true
			}
		}
	}
	var news strings.Builder
	for _, q := range st.Questions {
		if !changed[q.ID] {
			continue
		}
		text := q.ruleLine()
		if !q.Rule {
			text = q.ID.String() + "  is no longer a rule: " + q.Text
		}
		news.WriteString("\n" + indent(text))
	}
	if news.Len() > 0 {
		note("the rules for all work in this project changed since your last entry:%s", news.String())
	}
}
