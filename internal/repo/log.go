package repo

import (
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

// logFormatWithBody appends the raw message body (%B) as a final field, so a
// single `git log` can supply everything Preview and Rewrite need to recreate
// a commit. Body must come last because it is the only field containing
// newlines; it still cannot contain fieldSep/recordSep (ASCII control chars).
const logFormatWithBody = logFormat + fieldSep + "%B"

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

// commitData bundles a commit with its raw message body. Both are needed to
// recreate a commit object, and both come from the single loadHistory call.
type commitData struct {
	commit Commit
	body   string
}

// loadHistory reads every commit reachable from branch in one `git log` call,
// oldest first (topological order, so a commit's parents always precede it).
// It returns the ordered hash list plus a lookup from hash to full commit
// data including message body. This replaces the old per-commit `git show`
// calls, which spawned two or three git processes for every commit in history
// - the dominant cost of Preview and Rewrite on large repositories.
func (r *Repo) loadHistory(branch string) ([]string, map[string]commitData, error) {
	ref := "HEAD"
	if branch != "" {
		ref = "refs/heads/" + branch
	}

	out, err := r.git(
		"log", ref,
		"--reverse", "--topo-order",
		"--pretty=format:"+logFormatWithBody+recordSep,
	)
	if err != nil {
		return nil, nil, err
	}

	records := strings.Split(out, recordSep)
	order := make([]string, 0, len(records))
	byHash := make(map[string]commitData, len(records))
	for _, rec := range records {
		rec = strings.TrimLeft(rec, "\n")
		if strings.TrimSpace(rec) == "" {
			continue
		}
		// SplitN keeps the body intact as the final field even though it
		// contains newlines (and, in theory, could contain anything but our
		// control-char separators).
		fields := strings.SplitN(rec, fieldSep, 12)
		if len(fields) < 12 {
			continue
		}
		c := commitFromFields(fields)
		order = append(order, c.Hash)
		byHash[c.Hash] = commitData{commit: c, body: fields[11]}
	}
	return order, byHash, nil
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
		commits = append(commits, commitFromFields(fields))
	}
	return commits
}

// commitFromFields builds a Commit from the fieldSep-split fields produced by
// logFormat (fields[0:11]). Callers using logFormatWithBody pass a longer
// slice; the extra body field is simply ignored here.
func commitFromFields(fields []string) Commit {
	var parents []string
	if strings.TrimSpace(fields[2]) != "" {
		parents = strings.Fields(fields[2])
	}
	return Commit{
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
	}
}
