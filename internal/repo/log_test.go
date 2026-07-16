package repo

import "testing"

func TestParseCommitLog(t *testing.T) {
	rec := []string{
		"aaaa1111", "aaaa111", "", "tree1",
		"Ada Lovelace", "ada@example.com", "2024-01-01T10:00:00+00:00",
		"Ada Lovelace", "ada@example.com", "2024-01-01T10:00:00+00:00",
		"Initial commit",
	}
	out := join(rec, fieldSep) + recordSep

	commits := parseCommitLog(out)
	if len(commits) != 1 {
		t.Fatalf("got %d commits, want 1", len(commits))
	}
	c := commits[0]
	if c.Hash != "aaaa1111" || c.ShortHash != "aaaa111" {
		t.Errorf("unexpected hash fields: %+v", c)
	}
	if c.IsMerge {
		t.Errorf("root commit with no parents must not be flagged as a merge")
	}
	if c.Subject != "Initial commit" {
		t.Errorf("subject = %q, want %q", c.Subject, "Initial commit")
	}
}

func TestParseCommitLogMerge(t *testing.T) {
	rec := []string{
		"bbbb2222", "bbbb222", "aaaa1111 cccc3333", "tree2",
		"Ada Lovelace", "ada@example.com", "2024-01-02T10:00:00+00:00",
		"Ada Lovelace", "ada@example.com", "2024-01-02T10:00:00+00:00",
		"Merge branch 'feature'",
	}
	out := join(rec, fieldSep) + recordSep

	commits := parseCommitLog(out)
	if len(commits) != 1 {
		t.Fatalf("got %d commits, want 1", len(commits))
	}
	c := commits[0]
	if !c.IsMerge {
		t.Errorf("commit with two parents must be flagged as a merge")
	}
	if len(c.ParentHashes) != 2 {
		t.Errorf("got %d parents, want 2", len(c.ParentHashes))
	}
}

func TestParseCommitLogSkipsMalformedRecords(t *testing.T) {
	// A record with too few fields (e.g. a stray separator) must be
	// dropped rather than panicking or producing a half-populated Commit.
	out := "only" + fieldSep + "two-fields" + recordSep
	if commits := parseCommitLog(out); len(commits) != 0 {
		t.Errorf("got %d commits from a malformed record, want 0", len(commits))
	}
}

// join avoids importing strings.Join just for test fixtures spread across
// this file for readability.
func join(fields []string, sep string) string {
	out := ""
	for i, f := range fields {
		if i > 0 {
			out += sep
		}
		out += f
	}
	return out
}
