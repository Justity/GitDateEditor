package repo

import (
	"fmt"
	"strconv"
	"strings"
)

// Field and record separators chosen from the ASCII control range so they
// can never collide with real commit data (author names, subjects, ...).
const (
	fieldSep  = "\x1f"
	recordSep = "\x1e"
)

// logFormat is the `git log --pretty=format:` string shared by every place
// that reads commit metadata, so the field order only has to be kept in
// sync with parseCommitLog in one place.
const logFormat = "%H" + fieldSep + "%h" + fieldSep + "%P" + fieldSep + "%T" + fieldSep +
	"%an" + fieldSep + "%ae" + fieldSep + "%aI" + fieldSep +
	"%cn" + fieldSep + "%ce" + fieldSep + "%cI" + fieldSep + "%s"

// Log returns commits reachable from branch's HEAD, newest first, up to limit.
func (r *Repo) Log(branch string, limit int) ([]Commit, error) {
	if limit <= 0 {
		limit = 500
	}

	ref := "HEAD"
	if branch != "" {
		ref = "refs/heads/" + branch
	}

	out, err := r.git(
		"log",
		ref,
		"-n", strconv.Itoa(limit),
		"--pretty=format:"+logFormat+recordSep,
	)
	if err != nil {
		return nil, err
	}
	return parseCommitLog(out), nil
}

// fullCommit fetches complete info (including the message body) for a single
// commit hash - used by Preview and Rewrite, which need the body to recreate
// the commit object.
func (r *Repo) fullCommit(hash string) (Commit, string, error) {
	out, err := r.git("show", "-s", "--pretty=format:"+logFormat, hash)
	if err != nil {
		return Commit{}, "", err
	}
	list := parseCommitLog(out + recordSep)
	if len(list) == 0 {
		return Commit{}, "", fmt.Errorf("could not read commit %s", hash)
	}
	body, err := r.git("show", "-s", "--pretty=format:%B", hash)
	if err != nil {
		return Commit{}, "", err
	}
	return list[0], body, nil
}

// orderedHashes returns every commit hash reachable from branch, oldest
// first, which is the order Preview and Rewrite need to walk history in so
// that a commit's parents are always processed before it is.
func (r *Repo) orderedHashes(branch string) ([]string, error) {
	ref := "HEAD"
	if branch != "" {
		ref = "refs/heads/" + branch
	}

	out, err := r.git("rev-list", "--reverse", "--topo-order", ref)
	if err != nil {
		return nil, err
	}
	return strings.Fields(out), nil
}

// parseCommitLog parses output produced with logFormat+recordSep.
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
