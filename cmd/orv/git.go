package main

import (
	"errors"
	"fmt"
	"hash/fnv"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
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

// mainCheckout tells whether dir is in an extra worktree, and returns the folder
// that worktree was made from. That is empty if there is none, as with a bare
// repository like app.git.
func mainCheckout(dir string) (checkout string, extra bool) {
	out, err := git(dir, "rev-parse", "--path-format=absolute", "--git-dir", "--git-common-dir")
	gitDir, common, ok := strings.Cut(out, "\n")
	if err != nil || !ok || gitDir == common {
		return "", false
	}
	if filepath.Base(common) != ".git" {
		return "", true
	}
	return filepath.Dir(common), true
}

// extraWorktrees lists the folders of a repository's worktrees, without its main
// checkout or bare repository, which Git names first.
func extraWorktrees(dir string) []string {
	out, _ := git(dir, "worktree", "list", "--porcelain") // none outside Git
	var found []string
	for line := range strings.Lines(out) {
		if path, ok := strings.CutPrefix(strings.TrimSpace(line), "worktree "); ok {
			found = append(found, path)
		}
	}
	return found[min(1, len(found)):]
}

// commonGitDir returns the folder that all worktrees of a repository share, or
// nothing when dir isn't in Git.
func commonGitDir(dir string) string {
	out, _ := git(dir, "rev-parse", "--path-format=absolute", "--git-common-dir")
	return out
}

// refsVersion differs after every commit that findCommits could find. It only
// looks at times, so it is cheap enough to call often. Git replaces a file to
// move a branch, which changes the time of the folder the file is in.
func refsVersion(gitDir string) string {
	if gitDir == "" {
		return ""
	}
	sum := fnv.New64a()
	add := func(path string) {
		if info, err := os.Stat(path); err == nil {
			fmt.Fprintln(sum, path, info.ModTime().UnixNano())
		}
	}
	for _, top := range []string{"refs", "reftable"} {
		filepath.WalkDir(filepath.Join(gitDir, top), func(path string, d fs.DirEntry, err error) error {
			if err != nil || !d.IsDir() {
				return nil // a branch may be deleted while we look
			}
			if path == filepath.Join(gitDir, "refs", "remotes") || path == filepath.Join(gitDir, "refs", "tags") {
				return fs.SkipDir
			}
			add(path)
			return nil
		})
	}
	// Commits made without a branch only move HEAD.
	heads, _ := filepath.Glob(filepath.Join(gitDir, "worktrees", "*", "HEAD"))
	for _, path := range append(heads, filepath.Join(gitDir, "HEAD"), filepath.Join(gitDir, "packed-refs")) {
		add(path)
	}
	return fmt.Sprintf("-%x", sum.Sum64())
}

var refsLine = regexp.MustCompile(`(?mi)^Refs:(.*)$`)

// commitsFor finds the commits that mention an issue, newest first.
func commitsFor(dir string, id ID) ([]Commit, error) {
	found, err := findCommits(dir, id.String())
	return found[id], err
}

// allCommits finds the commits of every issue in one go.
func allCommits(dir string) (map[ID][]Commit, error) { return findCommits(dir, "orv-") }

// findCommits collects commits with a "Refs: orv-N" line that contains text.
// It takes the line from anywhere in the message, because squash merges and
// added sign-offs move it out of the block that Git treats as trailers.
func findCommits(dir, text string) (map[ID][]Commit, error) {
	if !inGit(dir) {
		return nil, nil
	}
	// --all includes what other worktrees have checked out. Remote branches,
	// tags and stashes can hold old copies of rebased commits.
	out, err := git(dir, "-c", "log.showSignature=false", "log",
		"--exclude=refs/remotes/*", "--exclude=refs/tags/*", "--exclude=refs/stash", "--all",
		"-i", "-E", "--grep=^Refs:.*"+text,
		"--format=%H%x1f%an%x1f%aI%x1f%s%x1f%B%x1e")
	if err != nil {
		return nil, err
	}
	found := map[ID][]Commit{}
	for record := range strings.SplitSeq(out, "\x1e") {
		parts := strings.SplitN(strings.TrimSpace(record), "\x1f", 5)
		if len(parts) != 5 {
			continue
		}
		date, err := time.Parse(time.RFC3339, parts[2])
		if err != nil {
			return nil, err
		}
		for _, id := range mentioned(parts[4]) {
			found[id] = append(found[id], Commit{Hash: parts[0], Author: parts[1], Date: date, Subject: parts[3]})
		}
	}
	return found, nil
}

// mentioned lists the issues on a message's Refs lines, each one once.
func mentioned(message string) []ID {
	var ids []ID
	for _, line := range refsLine.FindAllStringSubmatch(message, -1) {
		for _, word := range strings.FieldsFunc(line[1], func(r rune) bool { return strings.ContainsRune(", \t\r", r) }) {
			word = strings.ToLower(word)
			var id ID
			if strings.HasPrefix(word, "orv-") && id.UnmarshalText([]byte(word)) == nil && !slices.Contains(ids, id) {
				ids = append(ids, id)
			}
		}
	}
	return ids
}

// noteRefs tells whoever starts an issue how to link commits to it.
func noteRefs(id ID) {
	if inGit(".") {
		note("add the line `Refs: %s` to your commit messages, so orv can find them", id)
	}
}
