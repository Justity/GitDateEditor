package repo

import (
	"fmt"
	"strings"
	"time"

	"gitdateeditor/internal/gitcli"
)

// Rewrite rewrites commit metadata (author/committer dates) for the given
// edits, plus every downstream descendant (since their parent hash changes
// as a direct consequence). A backup branch and bundle are created
// automatically before any ref is moved, in addition to git's own reflog.
//
// Rewrite refuses to run unless branch is the currently checked-out branch,
// since git-commit-tree operates independently of the working tree and it
// would be easy to silently rewrite a branch the user isn't looking at.
func (r *Repo) Rewrite(branch string, edits []DateEdit) (*RewriteResult, error) {
	if err := gitcli.Available(); err != nil {
		return nil, err
	}
	if !r.IsRepo() {
		return nil, fmt.Errorf("not a git repository: %s", r.Path)
	}
	actualBranch, err := r.CurrentBranch()
	if err != nil {
		return nil, err
	}
	if actualBranch != branch {
		return nil, fmt.Errorf("checked-out branch is %q, expected %q; please checkout %q first", actualBranch, branch, branch)
	}

	oldHeadOut, err := r.git("rev-parse", "HEAD")
	if err != nil {
		return nil, err
	}
	oldHead := strings.TrimSpace(oldHeadOut)

	edited := editMap(edits)
	if len(edited) == 0 {
		return nil, fmt.Errorf("no edits provided")
	}

	hashes, err := r.orderedHashes(branch)
	if err != nil {
		return nil, err
	}

	backupBranch, backupBundle, err := r.createBackup(branch, oldHead)
	if err != nil {
		return nil, err
	}

	mapping := make(map[string]string, len(hashes))
	rewrittenCount := 0

	for _, h := range hashes {
		newHash, rewritten, err := r.rewriteOne(h, edited, mapping)
		if err != nil {
			return nil, err
		}
		mapping[h] = newHash
		if rewritten {
			rewrittenCount++
		}
	}

	newHead, ok := mapping[oldHead]
	if !ok {
		return nil, fmt.Errorf("internal error: new HEAD not found in mapping")
	}
	if newHead == oldHead {
		return nil, fmt.Errorf("no changes were necessary (dates already match)")
	}

	refName := "refs/heads/" + branch
	if _, err := r.git("update-ref", "-m", "GitDateEditor: rewrite commit dates", refName, newHead, oldHead); err != nil {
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

// createBackup snapshots the branch before any ref is touched: a plain
// branch pointer (cheap, always succeeds) plus a bundle file (best-effort -
// its failure isn't fatal since the backup branch and reflog already
// protect the user).
func (r *Repo) createBackup(branch, oldHead string) (backupBranch, backupBundle string, err error) {
	ts := time.Now().Format("20060102-150405")
	backupBranch = fmt.Sprintf("backup/%s-%s", branch, ts)
	if _, err := r.git("branch", backupBranch, oldHead); err != nil {
		return "", "", fmt.Errorf("failed to create backup branch: %w", err)
	}
	backupBundle = fmt.Sprintf(".git/gitdateeditor-backup-%s-%s.bundle", branch, ts)
	if _, err := r.git("bundle", "create", backupBundle, branch); err != nil {
		backupBundle = ""
	}
	return backupBranch, backupBundle, nil
}

// rewriteOne recreates a single commit object with its (possibly) new dates
// and (possibly) remapped parents. If the commit is untouched - not directly
// edited and none of its parents remapped - it is left as-is and its hash
// is returned unchanged.
func (r *Repo) rewriteOne(hash string, edited map[string]DateEdit, mapping map[string]string) (newHash string, rewritten bool, err error) {
	c, body, err := r.fullCommit(hash)
	if err != nil {
		return "", false, fmt.Errorf("failed reading commit %s: %w", hash, err)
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

	edit, isDirect := edited[hash]
	if !isDirect && !parentChanged {
		return hash, false, nil
	}

	authorDate, committerDate := c.AuthorDate, c.CommitterDate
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
		return "", false, err
	}
	committerDateArg, err := gitDateArg(committerDate)
	if err != nil {
		return "", false, err
	}

	env := []string{
		"GIT_AUTHOR_NAME=" + c.AuthorName,
		"GIT_AUTHOR_EMAIL=" + c.AuthorEmail,
		"GIT_AUTHOR_DATE=" + authorDateArg,
		"GIT_COMMITTER_NAME=" + c.CommitterName,
		"GIT_COMMITTER_EMAIL=" + c.CommitterEmail,
		"GIT_COMMITTER_DATE=" + committerDateArg,
	}
	newHash, err = gitcli.CommitTree(r.Path, c.Tree, newParents, body, env)
	if err != nil {
		return "", false, fmt.Errorf("%s (commit %s)", err.Error(), hash)
	}
	return newHash, true, nil
}
