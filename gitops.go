package main

import (
	"bytes"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

// Commit represents a single git commit with author/committer info.
type Commit struct {
	Hash           string   `json:"hash"`
	ShortHash      string   `json:"shortHash"`
	ParentHashes   []string `json:"parentHashes"`
	Tree           string   `json:"-"`
	AuthorName     string   `json:"authorName"`
	AuthorEmail    string   `json:"authorEmail"`
	AuthorDate     string   `json:"authorDate"` // RFC3339 with offset
	CommitterName  string   `json:"committerName"`
	CommitterEmail string   `json:"committerEmail"`
	CommitterDate  string   `json:"committerDate"` // RFC3339 with offset
	Subject        string   `json:"subject"`
	IsMerge        bool     `json:"isMerge"`
}

const (
	fieldSep  = "\x1f"
	recordSep = "\x1e"
)

// runGit executes a git command in the given repo directory and returns stdout.
func runGit(repoPath string, args ...string) (string, error) {
	fullArgs := append([]string{"-C", repoPath}, args...)
	cmd := exec.Command("git", fullArgs...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	if err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		return "", fmt.Errorf("git %s: %s", strings.Join(args, " "), msg)
	}
	return stdout.String(), nil
}

// checkGitInstalled verifies that the git executable is available.
func checkGitInstalled() error {
	_, err := exec.LookPath("git")
	if err != nil {
		return fmt.Errorf("git executable not found in PATH; please install git")
	}
	return nil
}

// IsGitRepo checks whether the given path is inside a git working tree.
func IsGitRepo(path string) bool {
	out, err := runGit(path, "rev-parse", "--is-inside-work-tree")
	return err == nil && strings.TrimSpace(out) == "true"
}

// CurrentBranch returns the checked-out branch name, or an error if detached.
func CurrentBranch(path string) (string, error) {
	out, err := runGit(path, "symbolic-ref", "--short", "HEAD")
	if err != nil {
		return "", fmt.Errorf("repository is in a detached HEAD state; please checkout a branch first")
	}
	return strings.TrimSpace(out), nil
}

// IsDirty reports whether the working tree has uncommitted changes.
func IsDirty(path string) (bool, error) {
	out, err := runGit(path, "status", "--porcelain")
	if err != nil {
		return false, err
	}
	return strings.TrimSpace(out) != "", nil
}

// RepoStatus is a summary of the repository state, used by the UI.
type RepoStatus struct {
	Valid       bool   `json:"valid"`
	Error       string `json:"error,omitempty"`
	Branch      string `json:"branch,omitempty"`
	Head        string `json:"head,omitempty"`
	Dirty       bool   `json:"dirty"`
	CommitCount int    `json:"commitCount"`
}

// GetRepoStatus gathers a status summary for the given repo path.
func GetRepoStatus(path string) RepoStatus {
	if err := checkGitInstalled(); err != nil {
		return RepoStatus{Valid: false, Error: err.Error()}
	}
	if !IsGitRepo(path) {
		return RepoStatus{Valid: false, Error: "This folder is not a git repository (no .git found)."}
	}
	branch, err := CurrentBranch(path)
	if err != nil {
		return RepoStatus{Valid: false, Error: err.Error()}
	}
	head, err := runGit(path, "rev-parse", "HEAD")
	if err != nil {
		return RepoStatus{Valid: false, Error: "Repository has no commits yet."}
	}
	dirty, _ := IsDirty(path)
	countOut, err := runGit(path, "rev-list", "--count", "HEAD")
	count := 0
	if err == nil {
		count, _ = strconv.Atoi(strings.TrimSpace(countOut))
	}
	return RepoStatus{
		Valid:       true,
		Branch:      branch,
		Head:        strings.TrimSpace(head),
		Dirty:       dirty,
		CommitCount: count,
	}
}

// ListCommits returns commits reachable from the branch HEAD, newest first, up to limit.
func ListCommits(path, branch string, limit int) ([]Commit, error) {
	if limit <= 0 {
		limit = 500
	}
	format := strings.Join([]string{
		"%H", "%h", "%P", "%T", "%an", "%ae", "%aI", "%cn", "%ce", "%cI", "%s",
	}, fieldSep) + recordSep

	out, err := runGit(path, "log", branch, "-n", strconv.Itoa(limit), "--pretty=format:"+format)
	if err != nil {
		return nil, err
	}
	return parseCommitLog(out), nil
}

func parseCommitLog(out string) []Commit {
	records := strings.Split(out, recordSep)
	commits := make([]Commit, 0, len(records))
	for _, rec := range records {
		rec = strings.TrimLeft(rec, "\n")
		if strings.TrimSpace(rec) == "" {
			continue
		}
		fields := strings.Split(rec, fieldSep)
		if len(fields) < 11 {
			continue
		}
		var parents []string
		if strings.TrimSpace(fields[2]) != "" {
			parents = strings.Fields(fields[2])
		}
		commits = append(commits, Commit{
			Hash:           fields[0],
			ShortHash:      fields[1],
			ParentHashes:   parents,
			Tree:           fields[3],
			AuthorName:     fields[4],
			AuthorEmail:    fields[5],
			AuthorDate:     fields[6],
			CommitterName:  fields[7],
			CommitterEmail: fields[8],
			CommitterDate:  fields[9],
			Subject:        fields[10],
			IsMerge:        len(parents) > 1,
		})
	}
	return commits
}

// getFullCommit fetches complete info (incl. message body) for a single commit hash.
func getFullCommit(path, hash string) (Commit, string, error) {
	format := strings.Join([]string{
		"%H", "%h", "%P", "%T", "%an", "%ae", "%aI", "%cn", "%ce", "%cI", "%s",
	}, fieldSep)
	out, err := runGit(path, "show", "-s", "--pretty=format:"+format, hash)
	if err != nil {
		return Commit{}, "", err
	}
	list := parseCommitLog(out + recordSep)
	if len(list) == 0 {
		return Commit{}, "", fmt.Errorf("could not read commit %s", hash)
	}
	body, err := runGit(path, "show", "-s", "--pretty=format:%B", hash)
	if err != nil {
		return Commit{}, "", err
	}
	return list[0], body, nil
}

// LineStat summarizes how many lines a single commit changed relative to its
// first parent (insertions + deletions), used to weight time distribution.
type LineStat struct {
	Hash       string `json:"hash"`
	Insertions int    `json:"insertions"`
	Deletions  int    `json:"deletions"`
	Total      int    `json:"total"`
}

// GetLineStats returns line-change stats for each of the given commit hashes.
func GetLineStats(path string, hashes []string) ([]LineStat, error) {
	stats := make([]LineStat, 0, len(hashes))
	for _, h := range hashes {
		out, err := runGit(path, "show", "--numstat", "--format=", h)
		if err != nil {
			return nil, fmt.Errorf("failed to read diff stats for %s: %w", h, err)
		}
		ins, del := 0, 0
		for _, line := range strings.Split(out, "\n") {
			line = strings.TrimSpace(line)
			if line == "" {
				continue
			}
			fields := strings.SplitN(line, "\t", 3)
			if len(fields) < 2 {
				continue
			}
			// Binary files report "-" instead of a number; skip those.
			if n, err := strconv.Atoi(fields[0]); err == nil {
				ins += n
			}
			if n, err := strconv.Atoi(fields[1]); err == nil {
				del += n
			}
		}
		stats = append(stats, LineStat{Hash: h, Insertions: ins, Deletions: del, Total: ins + del})
	}
	return stats, nil
}

// DateEdit specifies new dates for a commit. Nil fields mean "keep original".
type DateEdit struct {
	Hash          string `json:"hash"`
	AuthorDate    string `json:"authorDate,omitempty"`
	CommitterDate string `json:"committerDate,omitempty"`
}

// RewriteResult summarizes the outcome of a history rewrite.
type RewriteResult struct {
	OldHead        string `json:"oldHead"`
	NewHead        string `json:"newHead"`
	Branch         string `json:"branch"`
	BackupBranch   string `json:"backupBranch"`
	BackupBundle   string `json:"backupBundle"`
	RewrittenCount int    `json:"rewrittenCount"`
	TotalCount     int    `json:"totalCount"`
}

// gitDateArg converts an RFC3339 timestamp into the "seconds tz" form git expects
// for GIT_AUTHOR_DATE / GIT_COMMITTER_DATE.
func gitDateArg(rfc3339 string) (string, error) {
	t, err := time.Parse(time.RFC3339, rfc3339)
	if err != nil {
		return "", fmt.Errorf("invalid date %q: %w", rfc3339, err)
	}
	return fmt.Sprintf("%d %s", t.Unix(), t.Format("-0700")), nil
}

// PreviewItem describes a single planned change for the UI preview table.
type PreviewItem struct {
	Hash             string `json:"hash"`
	ShortHash        string `json:"shortHash"`
	Subject          string `json:"subject"`
	OldAuthorDate    string `json:"oldAuthorDate"`
	NewAuthorDate    string `json:"newAuthorDate"`
	OldCommitterDate string `json:"oldCommitterDate"`
	NewCommitterDate string `json:"newCommitterDate"`
	DirectlyEdited   bool   `json:"directlyEdited"`
}

// PreviewResult is returned by the preview endpoint.
type PreviewResult struct {
	Items          []PreviewItem `json:"items"`
	DirectEdits    int           `json:"directEdits"`
	DownstreamOnly int           `json:"downstreamOnly"`
	TotalOnBranch  int           `json:"totalOnBranch"`
}

// BuildPreview computes which commits change and shows old vs new dates.
// It does not touch the repository.
func BuildPreview(path, branch string, edits []DateEdit) (*PreviewResult, error) {
	editMap := make(map[string]DateEdit, len(edits))
	for _, e := range edits {
		editMap[e.Hash] = e
	}

	order, err := runGit(path, "rev-list", "--reverse", "--topo-order", branch)
	if err != nil {
		return nil, err
	}
	hashes := strings.Fields(order)

	changed := make(map[string]bool)
	items := make([]PreviewItem, 0, len(edits))
	directCount := 0
	downstreamCount := 0

	for _, h := range hashes {
		out, err := runGit(path, "show", "-s", "--pretty=format:%P", h)
		if err != nil {
			return nil, err
		}
		parents := strings.Fields(out)
		parentChanged := false
		for _, p := range parents {
			if changed[p] {
				parentChanged = true
				break
			}
		}
		edit, isDirect := editMap[h]
		if !isDirect && !parentChanged {
			continue
		}
		changed[h] = true

		c, _, err := getFullCommit(path, h)
		if err != nil {
			return nil, err
		}
		item := PreviewItem{
			Hash:             c.Hash,
			ShortHash:        c.ShortHash,
			Subject:          c.Subject,
			OldAuthorDate:    c.AuthorDate,
			NewAuthorDate:    c.AuthorDate,
			OldCommitterDate: c.CommitterDate,
			NewCommitterDate: c.CommitterDate,
			DirectlyEdited:   isDirect,
		}
		if isDirect {
			directCount++
			if edit.AuthorDate != "" {
				item.NewAuthorDate = edit.AuthorDate
			}
			if edit.CommitterDate != "" {
				item.NewCommitterDate = edit.CommitterDate
			}
		} else {
			downstreamCount++
		}
		items = append(items, item)
	}

	return &PreviewResult{
		Items:          items,
		DirectEdits:    directCount,
		DownstreamOnly: downstreamCount,
		TotalOnBranch:  len(hashes),
	}, nil
}

// RewriteDates rewrites commit metadata (author/committer dates) for the given
// edits, plus every downstream descendant (since their parent hash changes).
// A backup branch and bundle are created automatically before any ref is moved.
func RewriteDates(path, branch string, edits []DateEdit) (*RewriteResult, error) {
	if err := checkGitInstalled(); err != nil {
		return nil, err
	}
	if !IsGitRepo(path) {
		return nil, fmt.Errorf("not a git repository: %s", path)
	}
	actualBranch, err := CurrentBranch(path)
	if err != nil {
		return nil, err
	}
	if actualBranch != branch {
		return nil, fmt.Errorf("checked-out branch is %q, expected %q; please checkout %q first", actualBranch, branch, branch)
	}

	oldHead, err := runGit(path, "rev-parse", "HEAD")
	if err != nil {
		return nil, err
	}
	oldHead = strings.TrimSpace(oldHead)

	editMap := make(map[string]DateEdit, len(edits))
	for _, e := range edits {
		editMap[e.Hash] = e
	}
	if len(editMap) == 0 {
		return nil, fmt.Errorf("no edits provided")
	}

	order, err := runGit(path, "rev-list", "--reverse", "--topo-order", branch)
	if err != nil {
		return nil, err
	}
	hashes := strings.Fields(order)

	// --- create backups before touching anything ---
	ts := time.Now().Format("20060102-150405")
	backupBranch := fmt.Sprintf("backup/%s-%s", branch, ts)
	if _, err := runGit(path, "branch", backupBranch, oldHead); err != nil {
		return nil, fmt.Errorf("failed to create backup branch: %w", err)
	}
	backupBundle := fmt.Sprintf(".git/gitdateeditor-backup-%s-%s.bundle", branch, ts)
	if _, err := runGit(path, "bundle", "create", backupBundle, branch); err != nil {
		// Not fatal: the backup branch + reflog still protect the user.
		backupBundle = ""
	}

	mapping := make(map[string]string, len(hashes))
	rewrittenCount := 0

	for _, h := range hashes {
		c, body, err := getFullCommit(path, h)
		if err != nil {
			return nil, fmt.Errorf("failed reading commit %s: %w", h, err)
		}

		newParents := make([]string, len(c.ParentHashes))
		parentChanged := false
		for i, p := range c.ParentHashes {
			if np, ok := mapping[p]; ok {
				newParents[i] = np
				if np != p {
					parentChanged = true
				}
			} else {
				newParents[i] = p
			}
		}

		edit, isDirect := editMap[h]
		if !isDirect && !parentChanged {
			mapping[h] = h
			continue
		}

		authorDate := c.AuthorDate
		committerDate := c.CommitterDate
		if isDirect {
			if edit.AuthorDate != "" {
				authorDate = edit.AuthorDate
			}
			if edit.CommitterDate != "" {
				committerDate = edit.CommitterDate
			}
		}
		authorDateArg, err := gitDateArg(authorDate)
		if err != nil {
			return nil, err
		}
		committerDateArg, err := gitDateArg(committerDate)
		if err != nil {
			return nil, err
		}

		args := []string{"commit-tree", c.Tree}
		for _, np := range newParents {
			args = append(args, "-p", np)
		}
		args = append(args, "-m", body)

		cmd := exec.Command("git", append([]string{"-C", path}, args...)...)
		cmd.Env = append(cmd.Environ(),
			"GIT_AUTHOR_NAME="+c.AuthorName,
			"GIT_AUTHOR_EMAIL="+c.AuthorEmail,
			"GIT_AUTHOR_DATE="+authorDateArg,
			"GIT_COMMITTER_NAME="+c.CommitterName,
			"GIT_COMMITTER_EMAIL="+c.CommitterEmail,
			"GIT_COMMITTER_DATE="+committerDateArg,
		)
		var stdout, stderr bytes.Buffer
		cmd.Stdout = &stdout
		cmd.Stderr = &stderr
		if err := cmd.Run(); err != nil {
			return nil, fmt.Errorf("commit-tree failed for %s: %s", h, strings.TrimSpace(stderr.String()))
		}
		newHash := strings.TrimSpace(stdout.String())
		mapping[h] = newHash
		rewrittenCount++
	}

	newHead, ok := mapping[oldHead]
	if !ok {
		return nil, fmt.Errorf("internal error: new HEAD not found in mapping")
	}
	if newHead == oldHead {
		return nil, fmt.Errorf("no changes were necessary (dates already match)")
	}

	refName := "refs/heads/" + branch
	if _, err := runGit(path, "update-ref", "-m", "GitDateEditor: rewrite commit dates", refName, newHead, oldHead); err != nil {
		return nil, fmt.Errorf("failed to update branch ref (backup branch %q is safe): %w", backupBranch, err)
	}

	return &RewriteResult{
		OldHead:        oldHead,
		NewHead:        newHead,
		Branch:         branch,
		BackupBranch:   backupBranch,
		BackupBundle:   backupBundle,
		RewrittenCount: rewrittenCount,
		TotalCount:     len(hashes),
	}, nil
}
