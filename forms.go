package main

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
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
		changed := false
		for _, field := range issueFields {
			value, was := formValue(r.PostForm, field), formValue(r.PostForm, "was_"+field)
			if value == was {
				continue
			}
			if now := tidy(fieldText(is, field)); now != was {
				return c, fmt.Errorf("the %s changed while you were editing; it is now %q. Save again to replace it", field, now)
			}
			if err := c.setField(field, value); err != nil {
				return c, err
			}
			changed = true
		}
		if !changed {
			return c, errNoChange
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

func answerFromForm(who string, r *http.Request) (string, error) {
	var id QID
	if err := id.UnmarshalText([]byte(r.PathValue("id"))); err != nil {
		return "", errNotFound
	}
	picked, typed := formValue(r.PostForm, "choice"), formValue(r.PostForm, "answer")
	if picked != "" && typed != "" {
		return "", errors.New("pick an option or write your own answer, not both")
	}
	if picked == "" {
		picked = typed
	}
	_, _, err := answerQuestion(who, id, picked, formValue(r.PostForm, "note"))
	return "/questions/" + id.String(), err
}

func withdrawFromForm(who string, r *http.Request) (string, error) {
	var id QID
	if err := id.UnmarshalText([]byte(r.PathValue("id"))); err != nil {
		return "", errNotFound
	}
	_, _, err := withdrawQuestion(who, id, formValue(r.PostForm, "note"))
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
