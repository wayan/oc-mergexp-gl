package cmd

import (
	"errors"
	"fmt"
	"log/slog"
	"os/exec"

	"github.com/wayan/mergeexp/gitdir"
)

// resetWorkdirOnBranch cleans the working dir from residua of previous run
// (unfinished merge, conflicting files, untracked files),
// but only if the working dir is on given branch.
func resetWorkdirOnBranch(gd *gitdir.Dir, branch string) error {
	// on unborn branch (fresh repo) symbolic-ref still returns the branch name
	// on detached HEAD it fails with exit code 1
	current, err := cmdLine(gd.Command("git", "symbolic-ref", "-q", "--short", "HEAD"))
	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) && exitErr.ExitCode() == 1 {
			// detached HEAD, not on any branch
			return nil
		}
		return err
	}
	if current != branch {
		return nil
	}

	slog.Info("working dir is on branch, resetting it", "branch", branch)
	if err := gd.Command("git", "reset", "-q", "--hard").Run(); err != nil {
		return fmt.Errorf("command: 'git reset --hard' failed: %w", err)
	}
	if err := gd.Command("git", "clean", "-q", "-f", "-d").Run(); err != nil {
		return fmt.Errorf("command: 'git clean -f -d' failed: %w", err)
	}
	return nil
}
