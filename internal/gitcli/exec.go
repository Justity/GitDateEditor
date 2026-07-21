// Package gitcli is the only place in this program that shells out to the
// git binary. Every other package talks to git through Run and Available,
// never through os/exec directly - this keeps the process-execution and
// error-formatting concerns in one spot, and makes the higher-level repo
// package trivial to read (and to test with a fake runner, if needed).
package gitcli

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
)

// Run executes `git <args...>` with its working tree set to dir and returns
// trimmed-of-nothing stdout. On failure it returns an error carrying git's
// own stderr message, which is normally far more useful to a user than the
// generic *exec.ExitError.
func Run(dir string, args ...string) (string, error) {
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	hideWindow(cmd)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		return "", fmt.Errorf("git %s: %s", strings.Join(args, " "), msg)
	}
	return stdout.String(), nil
}

// CommitTree runs `git commit-tree` with an explicit environment (needed to
// stamp author/committer identity and dates) and returns the new commit hash.
// It is split out from Run because commit-tree is the one git invocation in
// this program that needs a custom process environment.
func CommitTree(dir, tree string, parents []string, message string, env []string) (string, error) {
	args := []string{"-C", dir, "commit-tree", tree}
	for _, p := range parents {
		args = append(args, "-p", p)
	}
	args = append(args, "-m", message)

	cmd := exec.Command("git", args...)
	hideWindow(cmd)
	cmd.Env = append(cmd.Environ(), env...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("commit-tree failed: %s", strings.TrimSpace(stderr.String()))
	}
	return strings.TrimSpace(stdout.String()), nil
}

// Available reports whether the git executable can be found on PATH.
func Available() error {
	if _, err := exec.LookPath("git"); err != nil {
		return fmt.Errorf("git executable not found in PATH; please install git")
	}
	return nil
}
