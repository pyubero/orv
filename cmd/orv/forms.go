package main

import (
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
)

const maxForm = 1 << 20 // bytes

// issueFields are the parts of an issue that the dashboard's form can set.
var issueFields = []string{"title", "text", "labels", "milestone", "parent", "after"}

// fieldText is a field as the form shows it.
func fieldText(is *Issue, field string) string {
	switch field {
	case "title":
		return is.Title
	case "text":
		return is.Text
	case "labels":
		return strings.Join(is.Labels, ", ")
	case "milestone":
		return is.Milestone
	case "parent":
		if is.Parent != 0 {
			return is.Parent.String()
		}
	case "after":
		return joinIDs(is.After)
	}
	return ""
}

// setField reads a field back from the form.
func (c *issueChange) setField(field, value string) (err error) {
	switch field {
	case "title":
		c.Title = new(string)
		*c.Title, err = oneLine("title", value)
	case "text":
		c.Text = &value
	case "labels":
		var labels []string
		for part := range strings.SplitSeq(value, ",") {
			if strings.TrimSpace(part) == "" {
				continue
			}
			label, err := oneLine("label", part)
			if err != nil {
				return err
			}
			labels = append(labels, label)
		}
		c.Labels = merge(nil, labels, nil)
	case "milestone":
		c.Milestone = new(string)
		if value != "" && value != "none" {
			*c.Milestone, err = oneLine("milestone", value)
		}
	case "parent":
		c.Parent = new(ID)
		if value != "" {
			err = c.Parent.UnmarshalText([]byte(value))
		}
	case "after":
		var ids []ID
		for _, part := range strings.FieldsFunc(value, func(r rune) bool { return r == ',' || r == ' ' }) {
			id, err := parseID(part)
			if err != nil {
				return err
			}
			ids = append(ids, id)
		}
		c.After = merge(nil, ids, nil)
	}
	return err
}

var lineBreaks = strings.NewReplacer("\r\n", "\n", "\r", "\n")

// tidy undoes what browsers do to line breaks, so that an untouched field
// compares equal to what is saved.
func tidy(text string) string { return strings.TrimSpace(lineBreaks.Replace(text)) }

func formValue(form url.Values, field string) string { return tidy(form.Get(field)) }

func createFromForm(who string, r *http.Request) (string, error) {
	var c issueChange
	for _, field := range issueFields {
		value := formValue(r.PostForm, field)
		if value == "" && field != "title" {
			continue
		}
		if err := c.setField(field, value); err != nil {
			return "", err
		}
	}
	_, id, _, err := addIssue(who, c)
	return "/issues/" + id.String(), err
}

// editFromForm changes only the fields that differ from what the form showed,
// so saving one can't undo what an agent changed in the meantime.
func editFromForm(who string, r *http.Request) (string, error) {
	id, err := parseID(r.PathValue("id"))
	if err != nil {
		return "", errNotFound
	}
	_, _, err = editIssue(who, id, func(is *Issue) (issueChange, error) {
		var c issueChange
		var edited, conflicts []string
		for _, field := range issueFields {
			was := formValue(r.PostForm, "was_"+field)
			if formValue(r.PostForm, field) == was {
				continue
			}
			edited = append(edited, field)
			if now := tidy(fieldText(is, field)); now != was {
				conflicts = append(conflicts, fmt.Sprintf("%s (now %q)", field, now))
			}
		}
		if len(edited) == 0 {
			return c, errNoChange
		}
		// All at once and before anything else is refused, because saving again
		// replaces them all.
		if len(conflicts) > 0 {
			return c, fmt.Errorf("changed while you were editing: %s. Save again to use yours instead", strings.Join(conflicts, ", "))
		}
		for _, field := range edited {
			if err := c.setField(field, formValue(r.PostForm, field)); err != nil {
				return c, err
			}
		}
		return c, nil
	})
	return "/issues/" + id.String(), err
}

// issueAction handles the small forms on an issue's own page.
func issueAction(do func(who string, id ID, text string) error) func(string, *http.Request) (string, error) {
	return func(who string, r *http.Request) (string, error) {
		id, err := parseID(r.PathValue("id"))
		if err != nil {
			return "", errNotFound
		}
		return "/issues/" + id.String(), do(who, id, formValue(r.PostForm, "note"))
	}
}

// reopenFromForm also releases a claim. The button names whose it is, because
// the page may be older than the claim.
func reopenFromForm(who string, r *http.Request) (string, error) {
	return issueAction(func(who string, id ID, text string) error {
		return reopenHeldBy(who, id, text, r.PostForm.Get("release"))
	})(who, r)
}

// holdFromForm takes the note as the reason.
func holdFromForm(who string, r *http.Request) (string, error) {
	do := holdIssue
	if r.PostForm.Has("end") {
		do = endHold
	}
	return issueAction(func(who string, id ID, text string) error {
		_, _, err := do(who, id, text)
		return err
	})(who, r)
}

func answerFromForm(who string, r *http.Request) (string, error) {
	var id QID
	if err := id.UnmarshalText([]byte(r.PathValue("id"))); err != nil {
		return "", errNotFound
	}
	picked, typed := formValue(r.PostForm, "choice"), formValue(r.PostForm, "answer")
	note := formValue(r.PostForm, "note") // only from a page opened before there was one text box
	if picked != "" {
		note = tidy(typed + "\n" + note)
	}
	answer := func() error {
		_, _, err := answerQuestion(who, id, note, r.PostForm.Has("rule"), func(q *Question) (Answer, error) {
			if picked == "" {
				return q.reply(typed)
			}
			n, _ := strconv.Atoi(picked) // the page only sends numbers, and choose refuses 0
			return q.choose(n)
		})
		return err
	}
	if holder := r.PostForm.Get("release"); holder != "" {
		gone, err := answerAndRelease(who, id, holder, answer)
		if err != nil {
			return "", err
		}
		return "/issues/" + gone.Issue.String(), nil
	}
	return "/questions/" + id.String(), answer()
}

func withdrawFromForm(who string, r *http.Request) (string, error) {
	var id QID
	if err := id.UnmarshalText([]byte(r.PathValue("id"))); err != nil {
		return "", errNotFound
	}
	_, _, err := withdrawQuestion(who, id, formValue(r.PostForm, "note"))
	return "/questions/" + id.String(), err
}

// keepFromForm goes back to the overview, where the other choices to review are.
func keepFromForm(who string, r *http.Request) (string, error) {
	var id QID
	if err := id.UnmarshalText([]byte(r.PathValue("id"))); err != nil {
		return "", errNotFound
	}
	_, err := keepAnswer(who, id, formValue(r.PostForm, "keep"))
	return "/", err
}

// acceptFromForm goes back to the overview too.
func acceptFromForm(who string, r *http.Request) (string, error) {
	_, err := issueAction(func(who string, id ID, text string) error {
		_, err := acceptIssue(who, id, text, r.PostForm.Get("seen"))
		return err
	})(who, r)
	return "/", err
}

func recheckFromForm(who string, r *http.Request) (string, error) {
	var id QID
	if err := id.UnmarshalText([]byte(r.PathValue("id"))); err != nil {
		return "", errNotFound
	}
	_, issue, err := addRecheck(who, id)
	return "/issues/" + issue.String(), err
}

func ruleFromForm(who string, r *http.Request) (string, error) {
	var id QID
	if err := id.UnmarshalText([]byte(r.PathValue("id"))); err != nil {
		return "", errNotFound
	}
	do := startRule
	if r.PostForm.Get("rule") == "off" {
		do = endRule
	}
	_, err := do(who, id)
	return "/questions/" + id.String(), err
}

func milestoneFromForm(who string, r *http.Request) (string, error) {
	action := r.PathValue("action")
	if !slices.Contains([]string{"created", "closed", "reopened"}, action) {
		return "", errNotFound
	}
	return "/milestones", changeMilestone(who, action, formValue(r.PostForm, "name"), formValue(r.PostForm, "tag"))
}

// Field is what a form field should hold: what was typed if the form was
// refused, and otherwise what is saved now.
func (p page) Field(field, saved string) string {
	typed := formValue(p.Form, field)
	if p.Form == nil || p.Form.Has("was_"+field) && typed == formValue(p.Form, "was_"+field) {
		return saved
	}
	return typed
}

func (p page) IssueField(is *Issue, field string) string {
	if is == nil {
		return ""
	}
	return fieldText(is, field)
}

func (p page) IssueFields() []string { return issueFields }
