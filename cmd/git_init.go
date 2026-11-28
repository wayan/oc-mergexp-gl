package cmd

import (
	"fmt"

	"github.com/wayan/mergeexp/gitdir"
)

// gitInit initializes git repo in the dir if it is not a repo yet.
// Unlike gitdir.Dir.GitInit it doesn't print "fatal: not a git repository"
// nor the hint about the initial branch name.
func gitInit(gd *gitdir.Dir) error {
	check := gd.Command("git", "rev-parse", "--git-dir")
	check.Stderr = nil
	if check.Run() == nil {
		return nil
	}
	// setting init.defaultBranch suppresses the hint
	if err := gd.Command("git", "-c", "init.defaultBranch=master", "init", "-q").Run(); err != nil {
		return fmt.Errorf("command: 'git init' failed: %w", err)
	}
	return nil
}
