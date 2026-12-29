package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"
)

// QID is a question number, written q-1.
type QID int

func (id QID) String() string { return fmt.Sprintf("q-%d", int(id)) }

func (id QID) MarshalText() ([]byte, error) { return []byte(id.String()), nil }

func (id *QID) UnmarshalText(text []byte) error {
	n, err := strconv.Atoi(strings.TrimPrefix(string(text), "q-"))
	if err != nil || n < 1 {
		return fmt.Errorf("%q is not a question; write it like q-1", text)
	}
	*id = QID(n)
	return nil
}

const (
	kindQuestion = "question"
	kindDecision = "decision"
	kindApproval = "approval"
)

// Question is both the data of a question.asked event and what --json shows.
type Question struct {
	ID        QID         `json:"id"`
	Kind      string      `json:"kind"`
	Text      string      `json:"text"`
	Why       string      `json:"why,omitempty"`
	Issue     ID          `json:"issue,omitempty"`
	Blocking  bool        `json:"blocking"`
	Options   []string    `json:"options"`
	Recommend int         `json:"recommend,omitempty"` // counts from 1
	AskedBy   string      `json:"asked_by,omitempty"`  // filled in from the event
	Answer    *Answer     `json:"answer,omitempty"`    // the latest one
	Withdrawn *Withdrawal `json:"withdrawn,omitempty"`
}

type Answer struct {
	ID     QID    `json:"id"`
	Choice int    `json:"choice,omitempty"` // the option picked, counting from 1
	Text   string `json:"text"`
	Note   string `json:"note,omitempty"`
	By     string `json:"by,omitempty"` // filled in from the event
}

// Withdrawal says that a question no longer matters.
type Withdrawal struct {
	ID   QID    `json:"id"`
	Note string `json:"note,omitempty"`
	By   string `json:"by,omitempty"` // filled in from the event
}

// Open tells whether the question still waits for an answer.
func (q *Question) Open() bool { return q.Answer == nil && q.Withdrawn == nil }

func (st *State) question(id QID) (*Question, error) {
	if id < 1 || int(id) > len(st.Questions) {
		return nil, fmt.Errorf("there is no question %s", id)
	}
	return st.Questions[id-1], nil
}

func (st *State) applyQuestion(e Event, action string) error {
	switch action {
	case "asked":
		var q Question
		if err := json.Unmarshal(e.Data, &q); err != nil {
			return err
		}
		if int(q.ID) != len(st.Questions)+1 {
			return fmt.Errorf("question %s is out of order", q.ID)
		}
		if q.Issue != 0 {
			if _, err := st.issue(q.Issue); err != nil {
				return err
			}
		}
		q.AskedBy, q.Answer, q.Withdrawn = e.Actor, nil, nil
		st.Questions = append(st.Questions, &q)
	case "answered":
		var a Answer
		if err := json.Unmarshal(e.Data, &a); err != nil {
			return err
		}
		q, err := st.question(a.ID)
		if err != nil {
			return err
		}
		a.By = e.Actor
		q.Answer, q.Withdrawn = &a, nil
	case "withdrawn":
		var w Withdrawal
		if err := json.Unmarshal(e.Data, &w); err != nil {
			return err
		}
		q, err := st.question(w.ID)
		if err != nil {
			return err
		}
		w.By = e.Actor
		q.Withdrawn = &w
	default:
		return unknownEvent(e.Type)
	}
	return nil
}

func (st *State) questionsOn(id ID) []*Question {
	var found []*Question
	for _, q := range st.Questions {
		if q.Issue == id {
			found = append(found, q)
		}
	}
	return found
}

func (st *State) unanswered() []*Question {
	var found []*Question
	for _, q := range st.Questions {
		if q.Open() {
			found = append(found, q)
		}
	}
	return found
}

// line shows a question in a list.
func (q *Question) line() string {
	about := []string{q.AskedBy}
	if q.Kind != kindQuestion {
		about = append(about, q.Kind)
	}
	if q.Blocking && q.Open() {
		about = append(about, "blocks "+q.Issue.String())
	} else if q.Issue != 0 {
		about = append(about, "on "+q.Issue.String())
	}
	return fmt.Sprintf("%s  %s  (%s)", q.ID, q.Text, strings.Join(about, ", "))
}

func (q *Question) answerLine() string {
	if q.Withdrawn != nil {
		text := "Withdrawn by " + q.Withdrawn.By
		if q.Withdrawn.Note != "" {
			text += "\nNote: " + q.Withdrawn.Note
		}
		return text
	}
	if q.Answer == nil {
		return "Not answered yet"
	}
	by := q.Answer.By
	if by == q.AskedBy {
		by += ", who also asked"
	}
	text := fmt.Sprintf("Answer: %s  (by %s)", q.Answer.Text, by)
	if q.Answer.Note != "" {
		text += "\nNote: " + q.Answer.Note
	}
	return text
}

func indent(text string) string {
	return "  " + strings.ReplaceAll(text, "\n", "\n  ")
}

// sayQuestions lists questions with their answers under them.
func sayQuestions(questions []*Question) {
	for _, q := range questions {
		say("%s\n%s\n", q.line(), indent(q.answerLine()))
	}
}

func (q *Question) sayFull() {
	say("%s\n", q.line())
	if q.Why != "" {
		say("\n%s\n", q.Why)
	}
	if len(q.Options) > 0 {
		say("\nOptions\n")
		for i, option := range q.Options {
			mark := ""
			if i+1 == q.Recommend {
				mark = "  (recommended)"
			}
			say("  %d. %s%s\n", i+1, option, mark)
		}
	}
	say("\n%s\n", q.answerLine())
	if q.Answer == nil {
		anyway := ""
		if q.Withdrawn != nil {
			anyway = " it anyway"
		}
		how := `"your answer"`
		if len(q.Options) > 0 {
			how = `<option number or "your own answer">`
		}
		say("To answer%s: orv answer %s %s\n", anyway, q.ID, how)
	}
}

func cmdAsk(args []string) error {
	q := Question{Options: []string{}}
	fs := newFlags("ask")
	fs.StringVar(&q.Kind, "kind", kindQuestion, "`kind`: question, decision or approval")
	fs.StringVar(&q.Why, "why", "", "the background, and `reasons` for the recommendation")
	fs.BoolVar(&q.Blocking, "blocking", false, "work on the issue can't go on without an answer")
	fs.IntVar(&q.Recommend, "recommend", 0, "the `number` of the option you would pick")
	fs.Func("issue", "the `issue` this is about", func(s string) (err error) {
		q.Issue, err = parseID(s)
		return err
	})
	fs.Func("option", "a possible `answer`; can be repeated", func(s string) error {
		s, err := oneLine("option", s)
		q.Options = append(q.Options, s)
		return err
	})
	asJSON := jsonFlag(fs)
	pos, err := parse(fs, args, `ask "question" [flags]`, 1)
	if err != nil {
		return err
	}
	if q.Text, err = oneLine("question", pos[0]); err != nil {
		return fmt.Errorf("%w; put background in --why", err)
	}
	switch q.Kind {
	case kindQuestion:
	case kindDecision:
		if len(q.Options) < 2 {
			return errors.New("a decision needs at least two --option flags to choose from")
		}
	case kindApproval:
		if len(q.Options) == 0 {
			q.Options = []string{"Approve", "Reject"}
		}
	default:
		return fmt.Errorf("unknown kind %q; use question, decision or approval", q.Kind)
	}
	if q.Recommend < 0 || q.Recommend > len(q.Options) {
		return fmt.Errorf("--recommend %d doesn't match an option", q.Recommend)
	}
	if q.Blocking && q.Issue == 0 {
		return errors.New("--blocking needs --issue, to say what is blocked")
	}
	st, err := change(actor(), "question.asked", func(st *State, _ string) (any, error) {
		q.ID = QID(len(st.Questions) + 1)
		return q, nil
	})
	if err != nil {
		return err
	}
	if q.Issue != 0 {
		st.noteNews(actor(), q.Issue)
	}
	if *asJSON {
		return sayJSON(st.Questions[q.ID-1])
	}
	say("%s  waiting for an answer\n", q.ID)
	return nil
}

func cmdQuestions(args []string) error {
	fs := newFlags("questions")
	open := fs.Bool("open", false, "only questions still waiting for an answer")
	asJSON := jsonFlag(fs)
	if _, err := parse(fs, args, "questions [--open] [--json]", 0); err != nil {
		return err
	}
	st, err := load()
	if err != nil {
		return err
	}
	found := st.Questions
	if *open {
		found = st.unanswered()
	}
	if *asJSON {
		return sayJSON(list(found))
	}
	sayQuestions(found)
	return nil
}

// named finds the option with this text or name (the part before any colon).
// It counts from 1, and 0 means there is none.
func (q *Question) named(typed string) int {
	return 1 + slices.IndexFunc(q.Options, func(option string) bool {
		name, _, _ := strings.Cut(option, ":")
		return strings.EqualFold(typed, option) || strings.EqualFold(typed, name)
	})
}

// choose answers with an option's position, counting from 1.
func (q *Question) choose(n int) (Answer, error) {
	if n < 1 || n > len(q.Options) {
		return Answer{}, fmt.Errorf("%s has options 1 to %d", q.ID, len(q.Options))
	}
	return Answer{ID: q.ID, Choice: n, Text: q.Options[n-1]}, nil
}

// reply answers with an option's name or free text. A number is just text.
func (q *Question) reply(typed string) (Answer, error) {
	typed = strings.TrimSpace(typed)
	if typed == "" {
		return Answer{}, errors.New("the answer can't be empty")
	}
	if n := q.named(typed); n > 0 {
		return q.choose(n)
	}
	return Answer{ID: q.ID, Text: typed}, nil
}

// pick is reply for the terminal, where options are numbered, so a number is
// an option's position as well.
func (q *Question) pick(typed string) (Answer, error) {
	typed = strings.TrimSpace(typed)
	n, err := strconv.Atoi(typed)
	named := q.named(typed)
	if err != nil || len(q.Options) == 0 || named > 0 && (n < 1 || n > len(q.Options)) {
		return q.reply(typed)
	}
	if named > 0 && named != n {
		return Answer{}, fmt.Errorf("%s is option %d (%s), but also the name of option %d (%s); pick one in the dashboard, or type its whole text if that is longer",
			typed, n, q.Options[n-1], named, q.Options[named-1])
	}
	return q.choose(n)
}

func cmdAnswer(args []string) error {
	fs := newFlags("answer")
	text := fs.String("note", "", "`text` to add to the answer")
	pos, err := parse(fs, args, `answer <question> <option number or "text"> [--note "text"]`, 2)
	if err != nil {
		return err
	}
	var id QID
	if err := id.UnmarshalText([]byte(pos[0])); err != nil {
		return err
	}
	st, before, err := answerQuestion(actor(), id, *text, func(q *Question) (Answer, error) { return q.pick(pos[1]) })
	if err != nil {
		return err
	}
	sayQuestions(st.Questions[id-1 : id])
	st.sayNewlyReady(before)
	return nil
}

func cmdWithdraw(args []string) error {
	fs := newFlags("withdraw")
	text := fs.String("note", "", "`text` saying why it no longer matters")
	pos, err := parse(fs, args, `withdraw <question> [--note "text"]`, 1)
	if err != nil {
		return err
	}
	var id QID
	if err := id.UnmarshalText([]byte(pos[0])); err != nil {
		return err
	}
	st, before, err := withdrawQuestion(actor(), id, *text)
	if err != nil {
		return err
	}
	sayQuestions(st.Questions[id-1 : id])
	st.sayNewlyReady(before)
	return nil
}

func cmdWait(args []string) error {
	fs := newFlags("wait")
	timeout := fs.Duration("timeout", 0, "give up after this `long`, such as 90s or 10m (default: never)")
	asJSON := jsonFlag(fs)
	pos, err := parse(fs, args, "wait <question> [--timeout 10m] [--json]", 1)
	if err != nil {
		return err
	}
	var id QID
	if err := id.UnmarshalText([]byte(pos[0])); err != nil {
		return err
	}
	path, err := projectLog()
	if err != nil {
		return err
	}
	started := time.Now()
	var seen os.FileInfo
	for {
		info, err := os.Stat(path)
		if err != nil {
			return err
		}
		if seen == nil || info.Size() != seen.Size() || !info.ModTime().Equal(seen.ModTime()) {
			seen = info
			st, err := load()
			if err != nil {
				return err
			}
			q, err := st.question(id)
			if err != nil {
				return err
			}
			if !q.Open() {
				if *asJSON {
					return sayJSON(q)
				}
				sayQuestions([]*Question{q})
				return nil
			}
		}
		if *timeout > 0 && time.Since(started) >= *timeout {
			return fmt.Errorf("%s has no answer yet; the answer will also show in `orv show %s`", id, id)
		}
		time.Sleep(250 * time.Millisecond)
	}
}
