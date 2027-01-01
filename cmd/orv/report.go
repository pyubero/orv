package main

import (
	"fmt"
	"regexp"
	"strings"
	"time"
)

const recentDays = 7

func cmdReport(args []string) error {
	fs := newFlags("report")
	detailed := fs.Bool("detailed", false, "every issue with its questions, commits and history")
	if _, err := parse(fs, args, "report [--detailed]\nTo save it: orv report > report.md", 0); err != nil {
		return err
	}
	st, err := load()
	if err != nil {
		return err
	}
	var out strings.Builder
	now := time.Now()
	st.writeSummary(&out, now)
	if *detailed {
		path, err := projectLog()
		if err != nil {
			return err
		}
		commits, err := allCommits(projectDir(path))
		if err != nil {
			note("couldn't look for commits: %v", err)
		}
		st.writeDetails(&out, commits)
	}
	say("%s", out.String())
	return nil
}

var (
	markdownSigns = regexp.MustCompile("[\\\\`*_\\[\\]<>|~&]")
	markdownStart = regexp.MustCompile(`(?m)^([ \t]*)(#|[-+=]|[0-9]+[.)])`)
)

// md makes text written by people and agents show as it is, not as Markdown.
func md(text string) string {
	text = markdownSigns.ReplaceAllString(text, `\$0`)
	return markdownStart.ReplaceAllStringFunc(text, func(start string) string {
		return start[:len(start)-1] + `\` + start[len(start)-1:]
	})
}

// quote shows longer text as a block of its own, keeping its line breaks.
func quote(text string) string {
	text = strings.TrimSpace(lineBreaks.Replace(text))
	return "> " + strings.ReplaceAll(md(text), "\n", "  \n> ") + "\n"
}

func (st *State) item(is *Issue) string {
	text := fmt.Sprintf("- **%s** %s", is.ID, md(is.Title))
	if state := st.stateText(is); state != "" && is.Status != statusClosed {
		text += " (" + md(state) + ")"
	} else if is.ToReview != nil {
		text += " (not reviewed yet)"
	}
	return text + "\n"
}

func (st *State) writeSummary(out *strings.Builder, now time.Time) {
	by := st.group(st.Issues)
	fmt.Fprintf(out, "# %s\n\n%d of %d issues closed, as of %s.\n", md(st.Name), len(by.Closed), len(st.Issues), now.Local().Format(timeFormat))

	if waiting := st.unanswered(); len(waiting) > 0 {
		fmt.Fprint(out, "\n## Waiting for an answer\n\n")
		for _, q := range waiting {
			fmt.Fprintf(out, "- %s\n", md(q.line()))
		}
	}

	if review := st.unreviewed(); len(review) > 0 {
		fmt.Fprint(out, "\n## Decided without the owner\n\n")
		for _, q := range review {
			fmt.Fprintf(out, "- %s  \n  %s\n", md(q.line()), strings.ReplaceAll(md(q.answerLine()), "\n", "  \n  "))
		}
	}

	if recorded := st.unconfirmed(); len(recorded) > 0 {
		fmt.Fprint(out, "\n## Answered for the owner, not confirmed yet\n\n")
		for _, q := range recorded {
			fmt.Fprintf(out, "- %s  \n  %s\n", md(q.line()), strings.ReplaceAll(md(q.answerLine()), "\n", "  \n  "))
		}
	}

	// The last closing counts, and only if the issue is still closed.
	closings := map[ID]Event{}
	for _, e := range st.Events {
		if e.Type == "issue.closed" {
			closings[st.eventIssue(e)] = e
		}
	}
	heading := fmt.Sprintf("\n## Closed in the last %d days\n\n", recentDays)
	for _, is := range st.Issues {
		e := closings[is.ID]
		if is.Status != statusClosed || now.Sub(e.Time) > recentDays*24*time.Hour {
			continue
		}
		fmt.Fprint(out, heading)
		heading = ""
		fmt.Fprint(out, st.item(is))
		if text := eventNote(e); text != "" {
			fmt.Fprintf(out, "  %s", strings.ReplaceAll(quote(text), "\n>", "\n  >"))
		}
	}

	for _, section := range []struct {
		name   string
		issues []*Issue
	}{{"In progress", by.Started}, {"Ready to start", by.Ready}, {"Blocked", by.Blocked}, {"On hold", by.Held}} {
		if len(section.issues) > 0 {
			fmt.Fprintf(out, "\n## %s\n\n", section.name)
			for _, is := range section.issues {
				fmt.Fprint(out, st.item(is))
			}
		}
	}
	if views := st.milestoneViews(); len(views) > 0 {
		fmt.Fprint(out, "\n## Milestones\n\n")
		for _, v := range views {
			fmt.Fprintf(out, "- **%s**: %d of %d issues closed", md(v.Name), v.Done, v.Issues)
			if v.Closed {
				fmt.Fprint(out, ", milestone closed")
			}
			if v.Tag != "" {
				fmt.Fprintf(out, ", shipped as %s", md(v.Tag))
			}
			fmt.Fprintln(out)
		}
	}
}

func (st *State) writeDetails(out *strings.Builder, commits map[ID][]Commit) {
	history := map[ID][]Event{}
	for _, e := range st.Events {
		id := st.eventIssue(e)
		history[id] = append(history[id], e)
	}
	if len(st.Issues) > 0 {
		fmt.Fprint(out, "\n# Issues\n")
	}
	for _, is := range st.Issues {
		state := st.stateText(is)
		if state == "" {
			state = "ready to start"
		}
		fmt.Fprintf(out, "\n## %s %s\n\n- Status: %s\n", is.ID, md(is.Title), md(state))
		if len(is.Labels) > 0 {
			fmt.Fprintf(out, "- Labels: %s\n", md(strings.Join(is.Labels, ", ")))
		}
		if is.Milestone != "" {
			fmt.Fprintf(out, "- Milestone: %s\n", md(is.Milestone))
		}
		if is.Parent != 0 {
			fmt.Fprintf(out, "- Part of: %s\n", is.Parent)
		}
		if len(is.After) > 0 {
			fmt.Fprintf(out, "- Waits for: %s\n", joinIDs(is.After))
		}
		if strings.TrimSpace(is.Text) != "" {
			fmt.Fprintf(out, "\n%s", quote(is.Text))
		}
		writeQuestions(out, "### Questions", st.questionsOn(is.ID))
		if len(commits[is.ID]) > 0 {
			fmt.Fprint(out, "\n### Commits found in Git\n\n")
			for _, c := range commits[is.ID] {
				fmt.Fprintf(out, "- `%.10s` %s (%s, %s)\n", c.Hash, md(c.Subject), md(c.Author), c.Date.Local().Format(timeFormat))
			}
		}
		fmt.Fprint(out, "\n### History\n\n")
		for _, e := range history[is.ID] {
			text := strings.ReplaceAll(md(describe(e)), "\n", "  \n  ")
			fmt.Fprintf(out, "- %s\n", text)
		}
	}
	writeQuestions(out, "# Other questions", st.questionsOn(0))
}

func writeQuestions(out *strings.Builder, heading string, questions []*Question) {
	if len(questions) == 0 {
		return
	}
	fmt.Fprintf(out, "\n%s\n", heading)
	for _, q := range questions {
		fmt.Fprintf(out, "\n**%s** %s\n", q.ID, md(q.Text))
		if q.Why != "" {
			fmt.Fprintf(out, "\n%s", quote(q.Why))
		}
		if len(q.Files) > 0 {
			fmt.Fprintf(out, "\nFiles: %s\n", md(strings.Join(q.Files, ", ")))
		}
		if len(q.Options) > 0 {
			fmt.Fprintln(out)
		}
		for i, option := range q.Options {
			fmt.Fprintf(out, "%d. %s", i+1, md(option))
			if i+1 == q.Recommend {
				fmt.Fprintf(out, " (recommended by %s)", md(q.AskedBy))
			}
			fmt.Fprintln(out)
		}
		fmt.Fprintf(out, "\n%s\n", strings.ReplaceAll(md(q.answerLine()), "\n", "  \n"))
	}
}
