package repo

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"gitdateeditor/internal/gitcli"
)

// newTestRepo creates a throwaway git repository with two commits and
// returns a Repo handle plus the branch name and the two commit hashes
// (oldest first). It skips the test if git isn't available in this
// environment, rather than failing.
func newTestRepo(t *testing.T) (r *Repo, branch string, hashes []string) {
	t.Helper()
	if err := exec.Command("git", "--version").Run(); err != nil {
		t.Skip("git not available in this environment")
	}

	dir := t.TempDir()
	run := func(args ...string) string {
		t.Helper()
		out, err := gitcli.Run(dir, args...)
		if err != nil {
			t.Fatalf("git %v: %v", args, err)
		}
		return out
	}

	run("init", "-q", "-b", "main")
	run("config", "user.name", "Test User")
	run("config", "user.email", "test@example.com")

	write := func(name, content string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}

	write("a.txt", "hello\n")
	run("add", "a.txt")
	run("commit", "-q", "-m", "first commit")

	write("a.txt", "hello\nworld\n")
	run("add", "a.txt")
	run("commit", "-q", "-m", "second commit")

	logOut := run("log", "--reverse", "--pretty=format:%H")
	for _, h := range splitNonEmptyLines(logOut) {
		hashes = append(hashes, h)
	}

	return Open(dir), "main", hashes
}

func TestRepoStatus(t *testing.T) {
	r, branch, hashes := newTestRepo(t)

	status := r.Status()
	if !status.Valid {
		t.Fatalf("expected a valid repo, got error: %s", status.Error)
	}
	if status.Branch != branch {
		t.Errorf("branch = %q, want %q", status.Branch, branch)
	}
	if status.CommitCount != len(hashes) {
		t.Errorf("commitCount = %d, want %d", status.CommitCount, len(hashes))
	}
	if status.Dirty {
		t.Errorf("freshly committed repo should not be dirty")
	}
}

func TestRepoStatusRejectsNonRepo(t *testing.T) {
	status := Open(t.TempDir()).Status()
	if status.Valid {
		t.Fatalf("an empty directory must not report as a valid repo")
	}
}

func TestRepoLogReturnsNewestFirst(t *testing.T) {
	r, branch, hashes := newTestRepo(t)

	commits, err := r.Log(branch, 0)
	if err != nil {
		t.Fatalf("Log: %v", err)
	}
	if len(commits) != 2 {
		t.Fatalf("got %d commits, want 2", len(commits))
	}
	if commits[0].Hash != hashes[1] {
		t.Errorf("Log must return newest-first; got oldest commit first")
	}
}

func TestRepoPreviewAndRewrite(t *testing.T) {
	r, branch, hashes := newTestRepo(t)
	firstCommit := hashes[0]

	edit := DateEdit{Hash: firstCommit, AuthorDate: "2020-01-01T08:00:00+00:00", CommitterDate: "2020-01-01T08:00:00+00:00"}

	preview, err := r.Preview(branch, []DateEdit{edit})
	if err != nil {
		t.Fatalf("Preview: %v", err)
	}
	// Rewriting the root commit's date also changes the hash of every
	// commit after it (the second commit here), even though it wasn't
	// edited directly.
	if preview.DirectEdits != 1 || preview.DownstreamOnly != 1 {
		t.Errorf("preview = %+v, want 1 direct edit and 1 downstream-only commit", preview)
	}

	result, err := r.Rewrite(branch, []DateEdit{edit})
	if err != nil {
		t.Fatalf("Rewrite: %v", err)
	}
	if result.RewrittenCount != 2 {
		t.Errorf("rewrittenCount = %d, want 2 (both commits get new hashes)", result.RewrittenCount)
	}
	if result.NewHead == result.OldHead {
		t.Errorf("NewHead must differ from OldHead after a successful rewrite")
	}
	if result.BackupBranch == "" {
		t.Errorf("Rewrite must always create a backup branch")
	}

	commits, err := r.Log(branch, 0)
	if err != nil {
		t.Fatalf("Log after rewrite: %v", err)
	}
	oldest := commits[len(commits)-1]
	if oldest.AuthorDate[:10] != "2020-01-01" {
		t.Errorf("author date after rewrite = %q, want date starting 2020-01-01", oldest.AuthorDate)
	}
}

func TestRepoRewriteRejectsWrongBranch(t *testing.T) {
	r, _, _ := newTestRepo(t)
	_, err := r.Rewrite("some-other-branch", []DateEdit{{Hash: "deadbeef", AuthorDate: "2020-01-01T00:00:00Z"}})
	if err == nil {
		t.Fatalf("expected an error when the requested branch isn't checked out")
	}
}

func splitNonEmptyLines(s string) []string {
	var out []string
	start := 0
	for i := 0; i <= len(s); i++ {
		if i == len(s) || s[i] == '\n' {
			if i > start {
				out = append(out, s[start:i])
			}
			start = i + 1
		}
	}
	return out
}
