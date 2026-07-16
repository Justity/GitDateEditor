// Package repo contains the domain logic of GitDateEditor: reading commit
// history, computing per-commit line-change stats, previewing a date
// rewrite, and performing the rewrite itself. It knows nothing about HTTP or
// the UI - it only talks to git, via internal/gitcli.
package repo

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

// LineStat summarizes how many lines a single commit changed relative to its
// first parent (insertions + deletions), used to weight time distribution.
type LineStat struct {
	Hash       string `json:"hash"`
	Insertions int    `json:"insertions"`
	Deletions  int    `json:"deletions"`
	Total      int    `json:"total"`
}

// DateEdit specifies new dates for a commit. Empty fields mean "keep original".
type DateEdit struct {
	Hash          string `json:"hash"`
	AuthorDate    string `json:"authorDate,omitempty"`
	CommitterDate string `json:"committerDate,omitempty"`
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

// PreviewResult is returned by Repo.Preview.
type PreviewResult struct {
	Items          []PreviewItem `json:"items"`
	DirectEdits    int           `json:"directEdits"`
	DownstreamOnly int           `json:"downstreamOnly"`
	TotalOnBranch  int           `json:"totalOnBranch"`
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

// Status is a summary of the repository state, used by the UI.
type Status struct {
	Valid       bool   `json:"valid"`
	Error       string `json:"error,omitempty"`
	Branch      string `json:"branch,omitempty"`
	Head        string `json:"head,omitempty"`
	Dirty       bool   `json:"dirty"`
	CommitCount int    `json:"commitCount"`
}

// editMap indexes a slice of DateEdit by commit hash for O(1) lookups.
func editMap(edits []DateEdit) map[string]DateEdit {
	m := make(map[string]DateEdit, len(edits))
	for _, e := range edits {
		m[e.Hash] = e
	}
	return m
}
