package main

import (
	"encoding/json"
	"errors"
	"flag"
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
	// An assumption is a question that an agent answered itself with orv assume.
	kindAssumption = "assumption"
)

// Question is both the data of a question.asked or question.assumed event and
// what --json shows.
type Question struct {
	ID          QID         `json:"id"`
	Kind        string      `json:"kind"`
	Text        string      `json:"text"`
	Why         string      `json:"why,omitempty"`
	Issue       ID          `json:"issue,omitempty"`
	Blocking    bool        `json:"blocking"`
	Files       []string    `json:"files,omitempty"` // what to look at, as paths from the project's folder
	Options     []string    `json:"options"`
	Recommend   int         `json:"recommend,omitempty"`   // counts from 1; what an assumption goes ahead with
	AskedBy     string      `json:"asked_by,omitempty"`    // filled in from the event
	Answer      *Answer     `json:"answer,omitempty"`      // the latest one
	Unreviewed  bool        `json:"unreviewed,omitempty"`  // an assumption that only its own agent has answered
	Unconfirmed bool        `json:"unconfirmed,omitempty"` // an agent recorded the answer, and the owner hasn't confirmed it
	Rule        bool        `json:"rule,omitempty"`        // the answer counts for the whole project
	Withdrawn   *Withdrawal `json:"withdrawn,omitempty"`
}

type Answer struct {
	ID     QID    `json:"id"`
	Choice int    `json:"choice,omitempty"` // the option picked, counting from 1
	Text   string `json:"text"`
	Note   string `json:"note,omitempty"`
	By     string `json:"by,omitempty"`     // filled in from the event
	Review bool   `json:"review,omitempty"` // in the log only: an agent recorded it, so the owner should confirm it
}

// Withdrawal says that a question no longer matters.
type Withdrawal struct {
	ID   QID    `json:"id"`
	Note string `json:"note,omitempty"`
	By   string `json:"by,omitempty"` // filled in from the event
}

// Open tells whether the question still waits for an answer.
func (q *Question) Open() bool { return q.Answer == nil && q.Withdrawn == nil }

// ToReview tells whether an agent answered it and the owner hasn't looked yet.
func (q *Question) ToReview() bool { return q.Unreviewed || q.Unconfirmed }

func (st *State) question(id QID) (*Question, error) {
	if id < 1 || int(id) > len(st.Questions) {
		return nil, fmt.Errorf("there is no question %s", id)
	}
	return st.Questions[id-1], nil
}

func (st *State) applyQuestion(e Event, action string) error {
	switch action {
	case "asked", "assumed":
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
		q.AskedBy, q.Answer, q.Withdrawn, q.Unreviewed, q.Unconfirmed, q.Rule = e.Actor, nil, nil, false, false, false
		if action == "assumed" {
			a, err := q.choose(q.Recommend)
			if err != nil {
				return err
			}
			a.By = e.Actor
			q.Answer, q.Unreviewed = &a, true
		}
		st.Questions = append(st.Questions, &q)
	case "answered", "ruled": // a rule holds its answer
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
		q.Unreviewed = q.Unreviewed && e.Actor == q.AskedBy
		q.Unconfirmed = a.Review && !q.Unreviewed
		a.Review = false // or keeping the answer would repeat it
		q.Rule = q.Rule || action == "ruled"
	case "unruled":
		var d struct{ ID QID }
		if err := json.Unmarshal(e.Data, &d); err != nil {
			return err
		}
		q, err := st.question(d.ID)
		if err != nil {
			return err
		}
		q.Rule = false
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

func (st *State) questionsWhere(match func(*Question) bool) []*Question {
	var found []*Question
	for _, q := range st.Questions {
		if match(q) {
			found = append(found, q)
		}
	}
	return found
}

func (st *State) questionsOn(id ID) []*Question {
	return st.questionsWhere(func(q *Question) bool { return q.Issue == id })
}

func (st *State) unanswered() []*Question { return st.questionsWhere((*Question).Open) }

func (st *State) unreviewed() []*Question {
	return st.questionsWhere(func(q *Question) bool { return q.Unreviewed })
}

func (st *State) unconfirmed() []*Question {
	return st.questionsWhere(func(q *Question) bool { return q.Unconfirmed })
}

// Others lists the options that weren't chosen.
func (q *Question) Others() string {
	var others []string
	for i, option := range q.Options {
		if i+1 != q.Answer.Choice {
			others = append(others, option)
		}
	}
	return strings.Join(others, " · ")
}

// line shows a question in a list.
func (q *Question) line() string {
	about := []string{q.AskedBy}
	if q.Kind != kindQuestion {
		about = append(about, q.Kind)
	}
	if q.Rule {
		about = append(about, "rule")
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
	what, by := "Answer", q.Answer.By
	if q.Unreviewed {
		what, by = "Assumed", by+", not reviewed yet"
	} else if by == q.AskedBy {
		by += ", who also asked"
	}
	text := fmt.Sprintf("%s: %s  (by %s)", what, q.Answer.Text, by)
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
	if len(q.Files) > 0 {
		say("\nFiles\n%s\n", indent(strings.Join(q.Files, "\n")))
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
	if q.Answer == nil || q.ToReview() {
		to := "answer"
		if q.Withdrawn != nil {
			to = "answer it anyway"
		} else if q.ToReview() {
			say("To keep it: orv keep %s\n", q.ID)
			to = "change it"
		}
		how := `"your answer"`
		if len(q.Options) > 0 {
			how = `<option number or "your own answer">`
		}
		say("To %s: orv answer %s %s\n", to, q.ID, how)
	}
}

// questionFlags adds the flags that ask and assume share.
func questionFlags(fs *flag.FlagSet, q *Question) {
	q.Options = []string{}
	fs.StringVar(&q.Why, "why", "", "the background, and `reasons` for the option you prefer")
	fs.Func("issue", "the `issue` this is about", func(s string) (err error) {
		q.Issue, err = parseID(s)
		return err
	})
	fs.Func("file", "a `path` in the project that the owner should look at; can be repeated", func(s string) error {
		q.Files = append(q.Files, s)
		return nil
	})
	fs.Func("option", "a possible `answer`; can be repeated", func(s string) error {
		s, err := oneLine("option", s)
		q.Options = append(q.Options, s)
		return err
	})
}

func parseQuestion(fs *flag.FlagSet, args []string, synopsis string, q *Question) error {
	pos, err := parse(fs, args, synopsis, 1)
	if err != nil {
		return err
	}
	if q.Text, err = oneLine("question", pos[0]); err != nil {
		return fmt.Errorf("%w; put background in --why", err)
	}
	q.Files, err = nameFiles(q.Files)
	return err
}

// addQuestion numbers q, saves it and tells the agent what else is new on its issue.
func addQuestion(kind string, q *Question) (*State, error) {
	st, err := change(actor(), kind, func(st *State, _ string) (any, error) {
		q.ID = QID(len(st.Questions) + 1)
		return q, nil
	})
	if err == nil && q.Issue != 0 {
		st.noteNews(actor(), q.Issue)
	}
	return st, err
}

func cmdAsk(args []string) error {
	var q Question
	fs := newFlags("ask")
	questionFlags(fs, &q)
	fs.StringVar(&q.Kind, "kind", kindQuestion, "`kind`: question, decision or approval")
	fs.BoolVar(&q.Blocking, "blocking", false, "work on the issue can't go on without an answer")
	fs.IntVar(&q.Recommend, "recommend", 0, "the `number` of the option you would pick")
	asJSON := jsonFlag(fs)
	if err := parseQuestion(fs, args, `ask "question" [flags]`, &q); err != nil {
		return err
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
	st, err := addQuestion("question.asked", &q)
	if err != nil {
		return err
	}
	if *asJSON {
		return sayJSON(st.Questions[q.ID-1])
	}
	say("%s  waiting for an answer\n", q.ID)
	return nil
}

// cmdAssume records a choice that an agent made itself. The owner reads it
// later, so it has to say what else was possible and why.
func cmdAssume(args []string) error {
	q := Question{Kind: kindAssumption}
	fs := newFlags("assume")
	questionFlags(fs, &q)
	fs.IntVar(&q.Recommend, "choose", 0, "the `number` of the option you go ahead with")
	asJSON := jsonFlag(fs)
	if err := parseQuestion(fs, args, `assume "question" --issue <issue> --option "..." --option "..." --choose <number> --why "..."`, &q); err != nil {
		return err
	}
	switch {
	case actor() == ownerName():
		return errors.New("this is for agents, which set ORV_AGENT to their name; you can write down your own choice with `orv note`")
	case q.Issue == 0:
		return errors.New("--issue is needed, to say which work this affects")
	case len(q.Options) < 2:
		return errors.New("at least two --option flags are needed, to show what else was possible")
	case q.Recommend < 1 || q.Recommend > len(q.Options):
		return fmt.Errorf("--choose is needed, with the number of the option you go ahead with, from 1 to %d", len(q.Options))
	case strings.TrimSpace(q.Why) == "":
		return errors.New("--why is needed, for the owner who reviews this later")
	}
	st, err := addQuestion("question.assumed", &q)
	if err != nil {
		return err
	}
	if st.Proactive == levels[0].Name {
		note("this project's proactiveness is %s, so use `orv ask` for the next choice, and wait for the answer", st.Proactive)
	}
	if *asJSON {
		return sayJSON(st.Questions[q.ID-1])
	}
	say("%s  saved for the owner to review; go on\n", q.ID)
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
	rule := fs.Bool("rule", false, "make the answer a rule for the whole project")
	release := fs.Bool("release", false, "let another agent take the issue that waits for this, if its own agent is gone")
	pos, err := parse(fs, args, `answer <question> <option number or "text"> [--note "text"] [--rule] [--release]`, 2)
	if err != nil {
		return err
	}
	var id QID
	if err := id.UnmarshalText([]byte(pos[0])); err != nil {
		return err
	}
	var st *State
	var before []ID
	answer := func() (err error) {
		st, before, err = answerQuestion(actor(), id, *text, *rule, func(q *Question) (Answer, error) {
			a, err := q.pick(pos[1])
			a.Review = actor() != ownerName()
			return a, err
		})
		return err
	}
	var gone *absence
	if *release {
		gone, err = answerAndRelease(actor(), id, "", answer)
	} else {
		// Before the answer, which ends the waiting.
		if st, err = load(); err != nil {
			return err
		}
		if q, missing := st.question(id); missing == nil {
			if gone, err = st.absent(q, actor()); err != nil {
				return err
			}
		}
		err = answer()
	}
	if err != nil {
		return err
	}
	sayQuestions(st.Questions[id-1 : id])
	st.sayNewlyReady(before)
	if *release {
		say("Released %s from %s, so that the next agent can take it\n", gone.Issue, gone.Holder)
	} else if gone != nil {
		note("no agent was waiting for this answer. %s has %s, and last wrote something on %s. If that session has ended, let the next agent take the issue: orv reopen %s",
			gone.Holder, gone.Issue, gone.Last.Local().Format(timeFormat), gone.Issue)
	}
	return st.sayReliedOn(st.Questions[id-1])
}

func cmdKeep(args []string) error {
	pos, err := parse(newFlags("keep"), args, "keep <question or issue>", 1)
	if err != nil {
		return err
	}
	if strings.HasPrefix(pos[0], "orv-") {
		id, err := parseID(pos[0])
		if err != nil {
			return err
		}
		st, err := acceptIssue(actor(), id, "", "")
		if err != nil {
			return err
		}
		say("%s\n", st.line(st.Issues[id-1]))
		return nil
	}
	var id QID
	if err := id.UnmarshalText([]byte(pos[0])); err != nil {
		return err
	}
	st, err := keepAnswer(actor(), id, "")
	if err != nil {
		return err
	}
	sayQuestions(st.Questions[id-1 : id])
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
	if mark, err := markWaiting(path, id); err != nil {
		note("others can't see that you are waiting: %v", err)
	} else {
		defer mark.Close()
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
