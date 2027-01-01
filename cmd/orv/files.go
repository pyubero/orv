package main

import (
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// The kinds of file that the dashboard opens. Agents write these files, and
// opening some other kinds runs a program.
var openable = []string{
	".html", ".htm", ".png", ".jpg", ".jpeg", ".gif", ".webp", ".svg", ".pdf", ".txt", ".md", ".markdown",
}

func opens(file string) bool {
	return slices.Contains(openable, strings.ToLower(filepath.Ext(file)))
}

// projectFile finds a file, which has to be inside the project or an extra
// worktree of it, also after following links. name is its path from the
// project's folder.
func projectFile(log, path string) (real, name string, err error) {
	if real, err = filepath.EvalSymlinks(path); err != nil {
		return "", "", fmt.Errorf("there is no file %s", path)
	}
	if info, err := os.Stat(real); err != nil || !info.Mode().IsRegular() {
		return "", "", fmt.Errorf("%s isn't a file", path)
	}
	dir, err := filepath.EvalSymlinks(projectDir(log))
	if err != nil {
		return "", "", err
	}
	for _, root := range append([]string{dir}, extraWorktrees(dir)...) {
		if below, err := filepath.Rel(root, real); err != nil || !filepath.IsLocal(below) {
			continue
		}
		name, err = filepath.Rel(dir, real)
		return real, name, err
	}
	return "", "", fmt.Errorf("%s is outside the project in %s", path, dir)
}

// nameFiles checks the files of a new question, given from the current folder.
func nameFiles(files []string) ([]string, error) {
	if len(files) == 0 {
		return nil, nil
	}
	log, err := projectLog()
	if err != nil {
		return nil, err
	}
	var names []string
	for _, file := range files {
		path, err := filepath.Abs(file)
		if err != nil {
			return nil, err
		}
		_, name, err := projectFile(log, path)
		if err != nil {
			return nil, err
		}
		if name, err = oneLine("file's name", name); err != nil {
			return nil, err
		}
		names = append(names, name)
	}
	return names, nil
}

// openFromForm shows a question's file in the computer's own program for it.
// It checks the file again, because that may have changed since the question.
func openFromForm(_ string, r *http.Request) (string, error) {
	var id QID
	if err := id.UnmarshalText([]byte(r.PathValue("id"))); err != nil {
		return "", errNotFound
	}
	st, err := load()
	if err != nil {
		return "", err
	}
	q, err := st.question(id)
	if err != nil {
		return "", errNotFound
	}
	name := r.PostForm.Get("file")
	if !slices.Contains(q.Files, name) {
		return "", fmt.Errorf("%s doesn't name this file", id)
	}
	log, err := projectLog()
	if err != nil {
		return "", err
	}
	file, _, err := projectFile(log, filepath.Join(projectDir(log), name))
	switch {
	case err != nil:
		return "", err
	case !opens(file):
		return "", fmt.Errorf("orv doesn't open this kind of file; it is %s", file)
	case !hasDesktop() || !xdgOpen(file):
		return "", errors.New("couldn't open it from here; the file is " + file)
	}
	return "", nil // stays on the page, so that a half-written answer isn't lost
}
