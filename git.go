package main

import (
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

type Commit struct {
	Hash    string    `json:"hash"`
	Author  string    `json:"author"`
	Date    time.Time `json:"date"`
	Subject string    `json:"subject"`
}

func git(dir string, args ...string) (string, error) {
	out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).Output()
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		err = fmt.Errorf("git %s: %s", args[0], strings.TrimSpace(string(exit.Stderr)))
	}
	return strings.TrimSpace(string(out)), err
}

func inGit(dir string) bool {
	_, err := git(dir, "rev-parse", "--git-dir")
	return err == nil
}

// mainCheckout returns the folder that dir's worktree was made from. It is
// empty when dir isn't in an extra worktree.
func mainCheckout(dir string) string {
	out, err := git(dir, "rev-parse", "--path-format=absolute", "--git-dir", "--git-common-dir")
	gitDir, common, ok := strings.Cut(out, "\n")
	if err != nil || !ok || gitDir == common {
		return ""
	}
	return filepath.Dir(common)
}

var refsLine = regexp.MustCompile(`(?mi)^Refs:(.*)$`)

// commitsFor finds the commits with a "Refs: orv-N" line, newest first. It
// takes the line from anywhere in the message, because squash merges and
// added sign-offs move it out of the block that Git treats as trailers.
func commitsFor(dir string, id ID) ([]Commit, error) {
	if !inGit(dir) {
		return nil, nil
	}
	// --all includes what other worktrees have checked out. Remote branches,
	// tags and stashes can hold old copies of rebased commits.
	out, err := git(dir, "-c", "log.showSignature=false", "log",
		"--exclude=refs/remotes/*", "--exclude=refs/tags/*", "--exclude=refs/stash", "--all",
		"-i", "-E", fmt.Sprintf("--grep=^Refs:.*%s", id),
		"--format=%H%x1f%an%x1f%aI%x1f%s%x1f%B%x1e")
	if err != nil {
		return nil, err
	}
	var commits []Commit
	for record := range strings.SplitSeq(out, "\x1e") {
		parts := strings.SplitN(strings.TrimSpace(record), "\x1f", 5)
		if len(parts) != 5 || !mentions(parts[4], id) {
			continue
		}
		date, err := time.Parse(time.RFC3339, parts[2])
		if err != nil {
			return nil, err
		}
		commits = append(commits, Commit{Hash: parts[0], Author: parts[1], Date: date, Subject: parts[3]})
	}
	return commits, nil
}

func mentions(message string, id ID) bool {
	for _, line := range refsLine.FindAllStringSubmatch(message, -1) {
		for _, word := range strings.FieldsFunc(line[1], func(r rune) bool { return strings.ContainsRune(", \t\r", r) }) {
			if strings.EqualFold(word, id.String()) {
				return true
			}
		}
	}
	return false
}

// noteRefs tells whoever starts an issue how to link commits to it.
func noteRefs(id ID) {
	if inGit(".") {
		note("add the line `Refs: %s` to your commit messages, so orv can find them", id)
	}
}
