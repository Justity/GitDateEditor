package repo

import (
	"fmt"
	"strconv"
	"strings"

	"gitdateeditor/internal/gitcli"
)

// Repo is a handle to a git working tree on disk. All repo package
// operations are methods on it, so call sites read as r.Log(...),
// r.Preview(...), r.Rewrite(...) instead of passing a path string around.
type Repo struct {
	Path string
}

// Open returns a handle to the git repository at path. It performs no I/O;
// use Status to validate it.
func Open(path string) *Repo {
	return &Repo{Path: path}
}

func (r *Repo) git(args ...string) (string, error) {
	return gitcli.Run(r.Path, args...)
}

// IsRepo reports whether the path is inside a git working tree.
func (r *Repo) IsRepo() bool {
	out, err := r.git("rev-parse", "--is-inside-work-tree")
	return err == nil && strings.TrimSpace(out) == "true"
}

// CurrentBranch returns the checked-out branch name, or an error if detached.
func (r *Repo) CurrentBranch() (string, error) {
	out, err := r.git("symbolic-ref", "--short", "HEAD")
	if err != nil {
		return "", fmt.Errorf("repository is in a detached HEAD state; please checkout a branch first")
	}
	return strings.TrimSpace(out), nil
}

// IsDirty reports whether the working tree has uncommitted changes.
func (r *Repo) IsDirty() (bool, error) {
	out, err := r.git("status", "--porcelain")
	if err != nil {
		return false, err
	}
	return strings.TrimSpace(out) != "", nil
}

// Status gathers a status summary for the repository, suitable for the UI.
// Unlike most methods here it never returns an error itself - a repo that
// can't be read is a perfectly normal UI state, reported via Status.Error.
func (r *Repo) Status() Status {
	if err := gitcli.Available(); err != nil {
		return Status{Valid: false, Error: err.Error()}
	}
	if !r.IsRepo() {
		return Status{Valid: false, Error: "This folder is not a git repository (no .git found)."}
	}
	branch, err := r.CurrentBranch()
	if err != nil {
		return Status{Valid: false, Error: err.Error()}
	}
	head, err := r.git("rev-parse", "HEAD")
	if err != nil {
		return Status{Valid: false, Error: "Repository has no commits yet."}
	}
	dirty, _ := r.IsDirty()
	count := 0
	if countOut, err := r.git("rev-list", "--count", "HEAD"); err == nil {
		count, _ = strconv.Atoi(strings.TrimSpace(countOut))
	}
	return Status{
		Valid:       true,
		Branch:      branch,
		Head:        strings.TrimSpace(head),
		Dirty:       dirty,
		CommitCount: count,
	}
}
